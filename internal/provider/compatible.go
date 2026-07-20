package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/openkitty-project/openkitty-light/internal/agent"
)

type CompatibleConfig struct {
	BaseURL     string
	APIKey      string
	Model       string
	Temperature float64
	Timeout     time.Duration
	MaxRetries  int
}

// CompatibleClient speaks the widely supported /chat/completions protocol.
// Keeping this adapter small makes it easy to swap for another provider.
type CompatibleClient struct {
	baseURL     string
	apiKey      string
	model       string
	temperature float64
	maxRetries  int
	http        *http.Client
}

func NewCompatible(config CompatibleConfig) *CompatibleClient {
	timeout := config.Timeout
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	maxRetries := config.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}
	if maxRetries > 3 {
		maxRetries = 3
	}
	return &CompatibleClient{
		baseURL:     strings.TrimRight(config.BaseURL, "/"),
		apiKey:      strings.TrimSpace(config.APIKey),
		model:       strings.TrimSpace(config.Model),
		temperature: config.Temperature,
		maxRetries:  maxRetries,
		http:        &http.Client{Timeout: timeout},
	}
}

type requestMessage struct {
	Role       string        `json:"role"`
	Content    string        `json:"content,omitempty"`
	ToolCalls  []requestCall `json:"tool_calls,omitempty"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
	Name       string        `json:"name,omitempty"`
}

type requestCall struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Function requestFunction `json:"function"`
}

type requestFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type requestTool struct {
	Type     string         `json:"type"`
	Function map[string]any `json:"function"`
}

type chatRequest struct {
	Model       string           `json:"model"`
	Messages    []requestMessage `json:"messages"`
	Tools       []requestTool    `json:"tools,omitempty"`
	Temperature float64          `json:"temperature"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content   string        `json:"content"`
			ToolCalls []requestCall `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *CompatibleClient) Chat(ctx context.Context, messages []agent.Message, tools []agent.ToolSpec) (agent.ModelReply, error) {
	if c.baseURL == "" || c.model == "" {
		return agent.ModelReply{}, fmt.Errorf("model.base_url and model.model_name are required")
	}

	payload := chatRequest{Model: c.model, Temperature: c.temperature}
	for _, message := range messages {
		item := requestMessage{
			Role:       message.Role,
			Content:    message.Content,
			ToolCallID: message.ToolCallID,
			Name:       message.Name,
		}
		for _, call := range message.ToolCalls {
			arguments, err := json.Marshal(call.Arguments)
			if err != nil {
				return agent.ModelReply{}, fmt.Errorf("encode tool arguments: %w", err)
			}
			item.ToolCalls = append(item.ToolCalls, requestCall{
				ID:   call.ID,
				Type: "function",
				Function: requestFunction{
					Name:      call.Name,
					Arguments: string(arguments),
				},
			})
		}
		payload.Messages = append(payload.Messages, item)
	}
	for _, spec := range tools {
		payload.Tools = append(payload.Tools, requestTool{
			Type: "function",
			Function: map[string]any{
				"name":        spec.Name,
				"description": spec.Description,
				"parameters":  spec.Parameters,
			},
		})
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return agent.ModelReply{}, fmt.Errorf("encode chat request: %w", err)
	}
	responseBody, err := c.doChatRequest(ctx, body)
	if err != nil {
		return agent.ModelReply{}, err
	}

	var decoded chatResponse
	if err := json.Unmarshal(responseBody, &decoded); err != nil {
		return agent.ModelReply{}, fmt.Errorf("decode provider response: %w", err)
	}
	if decoded.Error != nil {
		return agent.ModelReply{}, fmt.Errorf("provider: %s", decoded.Error.Message)
	}
	if len(decoded.Choices) == 0 {
		return agent.ModelReply{}, fmt.Errorf("provider returned no choices")
	}

	message := decoded.Choices[0].Message
	reply := agent.ModelReply{Content: visibleContent(message.Content)}
	for index, call := range message.ToolCalls {
		if strings.TrimSpace(call.Function.Name) == "" {
			return agent.ModelReply{}, fmt.Errorf("provider returned tool call %d without a name", index+1)
		}
		arguments := any(map[string]any{})
		rawArguments := strings.TrimSpace(call.Function.Arguments)
		if rawArguments != "" {
			if err := json.Unmarshal([]byte(rawArguments), &arguments); err != nil || arguments == nil {
				arguments = call.Function.Arguments
			}
		}
		callID := strings.TrimSpace(call.ID)
		if callID == "" {
			callID = fmt.Sprintf("tool-call-%d", index+1)
		}
		reply.ToolCalls = append(reply.ToolCalls, agent.ToolCall{
			ID:        callID,
			Name:      call.Function.Name,
			Arguments: arguments,
		})
	}
	return reply, nil
}

// Some OpenAI-compatible reasoning models put a leading <think> block in the
// normal content field instead of a separate reasoning field. Keep that
// provider detail out of the user-visible reply and conversation history.
func visibleContent(value string) string {
	text := strings.TrimSpace(value)
	for strings.HasPrefix(strings.ToLower(text), "<think>") {
		lower := strings.ToLower(text)
		end := strings.Index(lower, "</think>")
		if end < 0 {
			return text
		}
		text = strings.TrimSpace(text[end+len("</think>"):])
	}
	return text
}

func (c *CompatibleClient) doChatRequest(ctx context.Context, body []byte) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		if c.apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			if attempt < c.maxRetries && ctx.Err() == nil {
				if waitErr := waitForRetry(ctx, retryDelay(nil, attempt)); waitErr != nil {
					return nil, waitErr
				}
				continue
			}
			return nil, err
		}
		responseBody, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return responseBody, nil
		}
		if attempt < c.maxRetries && retryableStatus(resp.StatusCode) {
			if waitErr := waitForRetry(ctx, retryDelay(resp.Header, attempt)); waitErr != nil {
				return nil, waitErr
			}
			continue
		}
		return nil, fmt.Errorf("provider returned %s: %s", resp.Status, compact(responseBody, 500))
	}
}

func retryableStatus(status int) bool {
	switch status {
	case http.StatusRequestTimeout, http.StatusTooManyRequests,
		http.StatusInternalServerError, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func retryDelay(headers http.Header, attempt int) time.Duration {
	if headers != nil {
		if seconds, err := strconv.ParseFloat(strings.TrimSpace(headers.Get("Retry-After")), 64); err == nil && seconds >= 0 {
			delay := time.Duration(seconds * float64(time.Second))
			if delay > 2*time.Second {
				return 2 * time.Second
			}
			return delay
		}
	}
	delay := 250 * time.Millisecond * time.Duration(1<<min(attempt, 3))
	if delay > 2*time.Second {
		return 2 * time.Second
	}
	return delay
}

func waitForRetry(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func compact(value []byte, limit int) string {
	text := strings.TrimSpace(string(value))
	if len(text) <= limit {
		return text
	}
	return text[:limit] + "..."
}
