package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/openkitty-project/openkitty-light/internal/agent"
)

func TestCompatibleClientDecodesToolCall(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Fatalf("authorization header missing")
		}
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request["model"] != "test-model" {
			t.Fatalf("model = %#v", request["model"])
		}
		if request["temperature"] != 0.3 {
			t.Fatalf("temperature = %#v", request["temperature"])
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"","tool_calls":[{"id":"abc","type":"function","function":{"name":"weather","arguments":"{\"city\":\"杭州\"}"}}]}}]}`))
	}))
	defer server.Close()

	client := NewCompatible(CompatibleConfig{
		BaseURL:     server.URL,
		APIKey:      "secret",
		Model:       "test-model",
		Temperature: 0.3,
	})
	reply, err := client.Chat(context.Background(), []agent.Message{{Role: "user", Content: "weather"}}, []agent.ToolSpec{{Name: "weather", Parameters: map[string]any{"type": "object"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.ToolCalls) != 1 {
		t.Fatalf("unexpected reply: %#v", reply)
	}
	arguments, ok := reply.ToolCalls[0].Arguments.(map[string]any)
	if !ok || reply.ToolCalls[0].Name != "weather" || arguments["city"] != "杭州" {
		t.Fatalf("unexpected reply: %#v", reply)
	}
}

func TestCompatibleClientPreservesMalformedToolArguments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"tool_calls":[{"id":"abc","type":"function","function":{"name":"weather","arguments":"not-json"}}]}}]}`))
	}))
	defer server.Close()

	client := NewCompatible(CompatibleConfig{BaseURL: server.URL, Model: "test-model"})
	reply, err := client.Chat(context.Background(), []agent.Message{{Role: "user", Content: "weather"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.ToolCalls) != 1 || reply.ToolCalls[0].Arguments != "not-json" {
		t.Fatalf("unexpected tool call: %#v", reply.ToolCalls)
	}
}

func TestCompatibleClientHidesLeadingThinkBlock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"<think>internal reasoning</think>\n\nvisible answer"}}]}`))
	}))
	defer server.Close()

	client := NewCompatible(CompatibleConfig{BaseURL: server.URL, Model: "test-model"})
	reply, err := client.Chat(context.Background(), []agent.Message{{Role: "user", Content: "hello"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if reply.Content != "visible answer" {
		t.Fatalf("content = %q", reply.Content)
	}
}

func TestVisibleContentPreservesMalformedOrEmbeddedTags(t *testing.T) {
	tests := map[string]string{
		"malformed": "<think>unfinished",
		"embedded":  "Show <think> as markup",
		"plain":     "answer",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if got := visibleContent(input); got != input {
				t.Fatalf("visibleContent(%q) = %q", input, got)
			}
		})
	}
}

func TestCompatibleClientRetriesTransientStatus(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer server.Close()

	client := NewCompatible(CompatibleConfig{
		BaseURL:    server.URL,
		Model:      "test-model",
		MaxRetries: 1,
	})
	reply, err := client.Chat(context.Background(), []agent.Message{{Role: "user", Content: "hello"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if reply.Content != "ok" || attempts.Load() != 2 {
		t.Fatalf("reply = %#v, attempts = %d", reply, attempts.Load())
	}
}

func TestCompatibleClientDoesNotRetryBadRequest(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		http.Error(w, "bad input", http.StatusBadRequest)
	}))
	defer server.Close()

	client := NewCompatible(CompatibleConfig{BaseURL: server.URL, Model: "test-model", MaxRetries: 2})
	_, err := client.Chat(context.Background(), []agent.Message{{Role: "user", Content: "hello"}}, nil)
	if err == nil || !strings.Contains(err.Error(), "400 Bad Request") {
		t.Fatalf("error = %v", err)
	}
	if attempts.Load() != 1 {
		t.Fatalf("attempts = %d", attempts.Load())
	}
}
