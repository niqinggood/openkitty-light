package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
)

type Agent struct {
	modelMu            sync.RWMutex
	model              Model
	modelName          string
	tools              *Registry
	sessions           *sessionStore
	systemPrompt       string
	skills             []string
	maxSteps           int
	maxHistory         int
	maxToolResultChars int
}

type Options struct {
	SystemPrompt       string
	ModelName          string
	Skills             []string
	MaxSteps           int
	MaxHistory         int
	MaxToolResultChars int
	SessionDir         string
}

func New(model Model, tools *Registry, options Options) *Agent {
	if tools == nil {
		tools = NewRegistry()
	}
	if strings.TrimSpace(options.SystemPrompt) == "" {
		options.SystemPrompt = DefaultSystemPrompt
	}
	if options.MaxSteps <= 0 {
		options.MaxSteps = 4
	}
	if options.MaxHistory <= 0 {
		options.MaxHistory = 24
	}
	if options.MaxToolResultChars <= 0 {
		options.MaxToolResultChars = 12000
	}
	return &Agent{
		model:              model,
		modelName:          strings.TrimSpace(options.ModelName),
		tools:              tools,
		sessions:           newSessionStore(options.SessionDir, options.MaxHistory),
		systemPrompt:       options.SystemPrompt,
		skills:             append([]string(nil), options.Skills...),
		maxSteps:           options.MaxSteps,
		maxHistory:         options.MaxHistory,
		maxToolResultChars: options.MaxToolResultChars,
	}
}

func (a *Agent) ToolNames() []string { return a.tools.Names() }

func (a *Agent) SkillNames() []string {
	a.modelMu.RLock()
	defer a.modelMu.RUnlock()
	return append([]string(nil), a.skills...)
}

func (a *Agent) Status() RuntimeStatus {
	return RuntimeStatus{
		Sessions:           a.sessions.count(),
		PersistentSessions: a.sessions.persistent(),
		Tools:              a.ToolNames(),
		Skills:             a.SkillNames(),
		MaxSteps:           a.maxSteps,
		MemoryWindow:       a.maxHistory,
		MaxToolResultChars: a.maxToolResultChars,
	}
}

func (a *Agent) Reset(sessionID string) error {
	return a.sessions.reset(normalizeSessionID(sessionID))
}

// SetModel switches future turns to a new model and clears existing sessions so
// conversation history from one provider is never continued by another.
// Turns already in progress keep the model snapshot they started with.
func (a *Agent) SetModel(model Model, modelName ...string) error {
	if model == nil {
		return errors.New("model is not configured")
	}
	a.modelMu.Lock()
	defer a.modelMu.Unlock()
	if err := a.sessions.resetAll(); err != nil {
		return fmt.Errorf("clear sessions before model switch: %w", err)
	}
	a.model = model
	if len(modelName) > 0 {
		a.modelName = strings.TrimSpace(modelName[0])
	}
	return nil
}

// SetSkills replaces the prompt modules used by future turns. Existing
// sessions are cleared so a conversation never silently changes its system
// instructions halfway through its history.
func (a *Agent) SetSkills(systemPrompt string, names []string) error {
	systemPrompt = strings.TrimSpace(systemPrompt)
	if systemPrompt == "" {
		return errors.New("system prompt is required")
	}
	a.modelMu.Lock()
	defer a.modelMu.Unlock()
	if err := a.sessions.resetAll(); err != nil {
		return fmt.Errorf("clear sessions before skill switch: %w", err)
	}
	a.systemPrompt = systemPrompt
	a.skills = append([]string(nil), names...)
	return nil
}

// Run is the complete agent loop: add input, ask the model, execute requested
// tools, feed results back to the model, and stop at a normal assistant reply.
func (a *Agent) Run(ctx context.Context, sessionID, input string, trace TraceFunc) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("message is empty")
	}
	sessionID = normalizeSessionID(sessionID)
	a.modelMu.RLock()
	model := a.model
	if model == nil {
		a.modelMu.RUnlock()
		return "", errors.New("model is not configured")
	}
	s, release, err := a.sessions.acquire(sessionID)
	if err != nil {
		a.modelMu.RUnlock()
		return "", fmt.Errorf("load session: %w", err)
	}
	defer func() {
		release()
		a.modelMu.RUnlock()
	}()

	emit(trace, TraceEvent{Stage: "input", Status: "done", Detail: input})
	baseLen := len(s.messages)
	working := append([]Message(nil), s.messages...)
	working = append(working, Message{Role: "user", Content: input})

	for step := 0; step < a.maxSteps; step++ {
		emit(trace, TraceEvent{Stage: "model", Status: "running", Detail: "模型正在判断"})
		reply, err := model.Chat(ctx, a.requestMessages(working, false), a.tools.Specs())
		if err != nil {
			emit(trace, TraceEvent{Stage: "model", Status: "error", Detail: err.Error()})
			return "", fmt.Errorf("model call: %w", err)
		}

		assistantMessage := Message{Role: "assistant", Content: reply.Content, ToolCalls: reply.ToolCalls}
		working = append(working, assistantMessage)
		if len(reply.ToolCalls) == 0 {
			answer := strings.TrimSpace(reply.Content)
			if answer == "" {
				return "", errors.New("model returned an empty reply")
			}
			emit(trace, TraceEvent{Stage: "model", Status: "done", Detail: "已生成回复"})
			if err := a.commitSessionTurn(sessionID, s, working, baseLen); err != nil {
				wrapped := fmt.Errorf("persist session: %w", err)
				emit(trace, TraceEvent{Stage: "reply", Status: "error", Detail: wrapped.Error()})
				return "", wrapped
			}
			emit(trace, TraceEvent{Stage: "reply", Status: "done", Detail: answer})
			return answer, nil
		}

		emit(trace, TraceEvent{
			Stage:  "model",
			Status: "done",
			Detail: fmt.Sprintf("请求调用 %d 个工具", len(reply.ToolCalls)),
		})

		for _, call := range reply.ToolCalls {
			emit(trace, TraceEvent{Stage: "tool", Status: "running", Tool: call.Name, Detail: "调用中"})
			result, runErr := a.tools.Run(ctx, call)
			if runErr != nil {
				payload, _ := json.Marshal(map[string]string{"error": runErr.Error()})
				result = string(payload)
			}
			var truncated bool
			result, truncated = limitToolResult(result, a.maxToolResultChars)
			if runErr != nil {
				emit(trace, TraceEvent{Stage: "tool", Status: "error", Tool: call.Name, Detail: runErr.Error()})
			} else {
				detail := "查询完成"
				if truncated {
					detail = "查询完成，结果已截断"
				}
				emit(trace, TraceEvent{Stage: "tool", Status: "done", Tool: call.Name, Detail: detail})
			}
			working = append(working, Message{
				Role:       "tool",
				Content:    result,
				ToolCallID: call.ID,
				Name:       call.Name,
			})
		}
	}

	return a.finalizeAfterLimit(ctx, model, sessionID, s, working, baseLen, trace)
}

const finalizationInstruction = "本轮工具调用次数已用完。请根据已有工具结果直接回答，不要再调用工具。"

func (a *Agent) requestMessages(working []Message, final bool) []Message {
	systemPrompt := a.systemPrompt
	if a.modelName != "" {
		systemPrompt += "\n\nRuntime identity metadata:\n" +
			"- Application: OpenKitty Light\n" +
			fmt.Sprintf("- Configured underlying model: %q\n", a.modelName) +
			"When asked about identity, distinguish the application name from the configured underlying model. " +
			"Repeat the configured model name exactly as written above; do not shorten, rename, or infer it."
	}
	if final {
		systemPrompt += "\n" + finalizationInstruction
	}
	messages := make([]Message, 0, len(working)+1)
	messages = append(messages, Message{Role: "system", Content: systemPrompt})
	return append(messages, working...)
}

func (a *Agent) finalizeAfterLimit(
	ctx context.Context,
	model Model,
	sessionID string,
	s *session,
	working []Message,
	baseLen int,
	trace TraceFunc,
) (string, error) {
	emit(trace, TraceEvent{Stage: "model", Status: "running", Detail: "达到步骤上限，正在生成最终回复"})
	reply, err := model.Chat(ctx, a.requestMessages(working, true), nil)
	if err == nil && len(reply.ToolCalls) > 0 {
		err = errors.New("model requested another tool during finalization")
	}
	answer := strings.TrimSpace(reply.Content)
	if err == nil && answer == "" {
		err = errors.New("model returned an empty final reply")
	}
	if err != nil {
		wrapped := fmt.Errorf("agent stopped after %d steps; finalization failed: %w", a.maxSteps, err)
		emit(trace, TraceEvent{Stage: "model", Status: "error", Detail: err.Error()})
		emit(trace, TraceEvent{Stage: "reply", Status: "error", Detail: wrapped.Error()})
		return "", wrapped
	}

	working = append(working, Message{Role: "assistant", Content: answer})
	if err := a.commitSessionTurn(sessionID, s, working, baseLen); err != nil {
		wrapped := fmt.Errorf("persist session: %w", err)
		emit(trace, TraceEvent{Stage: "reply", Status: "error", Detail: wrapped.Error()})
		return "", wrapped
	}
	emit(trace, TraceEvent{Stage: "model", Status: "done", Detail: "已生成收尾回复"})
	emit(trace, TraceEvent{Stage: "reply", Status: "done", Detail: answer})
	return answer, nil
}

func (a *Agent) commitSessionTurn(sessionID string, s *session, working []Message, baseLen int) error {
	if err := a.sessions.appendTurn(sessionID, working[baseLen:]); err != nil {
		return err
	}
	s.messages = trimHistory(working, a.maxHistory)
	return nil
}

// History returns only user-visible messages. Tool arguments, tool results,
// prompts, and secrets are intentionally excluded from this local UI API.
func (a *Agent) History(sessionID string) ([]SessionMessage, error) {
	s, release, err := a.sessions.acquire(normalizeSessionID(sessionID))
	if err != nil {
		return nil, fmt.Errorf("load session: %w", err)
	}
	defer release()
	history := make([]SessionMessage, 0, len(s.messages))
	for _, message := range s.messages {
		visible := message.Role == "user" || (message.Role == "assistant" && len(message.ToolCalls) == 0)
		if !visible || strings.TrimSpace(message.Content) == "" {
			continue
		}
		history = append(history, SessionMessage{Role: message.Role, Content: redactText(message.Content)})
	}
	return history, nil
}

func normalizeSessionID(sessionID string) string {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return "default"
	}
	return sessionID
}

func limitToolResult(value string, maxChars int) (string, bool) {
	chars := []rune(value)
	if maxChars <= 0 || len(chars) <= maxChars {
		return value, false
	}
	marker := []rune("\n...[tool result truncated]")
	if maxChars <= len(marker) {
		return string(chars[:maxChars]), true
	}
	return string(chars[:maxChars-len(marker)]) + string(marker), true
}

func emit(trace TraceFunc, event TraceEvent) {
	if trace != nil {
		trace(event)
	}
}

func trimHistory(messages []Message, limit int) []Message {
	if len(messages) <= limit {
		return append([]Message(nil), messages...)
	}
	start := len(messages) - limit
	// Never start with an orphaned tool result.
	for start < len(messages) && messages[start].Role == "tool" {
		start++
	}
	return append([]Message(nil), messages[start:]...)
}
