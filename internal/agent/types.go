package agent

import "context"

// Message is the provider-neutral conversation format used by the agent loop.
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

// ToolCall is a model request to execute one registered tool.
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments any    `json:"arguments,omitempty"`
}

// SessionMessage is the safe, display-only history returned to local clients.
type SessionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ModelReply is one assistant turn returned by a model.
type ModelReply struct {
	Content   string
	ToolCalls []ToolCall
}

// ToolSpec is the small JSON-schema subset sent to the model.
type ToolSpec struct {
	Name        string
	Description string
	Parameters  map[string]any
}

// Model hides provider-specific HTTP details from the agent loop.
type Model interface {
	Chat(ctx context.Context, messages []Message, tools []ToolSpec) (ModelReply, error)
}

// Tool is intentionally tiny: describe yourself, then run with JSON arguments.
type Tool interface {
	Spec() ToolSpec
	Run(ctx context.Context, arguments map[string]any) (string, error)
}

// TraceEvent exposes orchestration progress without exposing hidden reasoning.
type TraceEvent struct {
	Stage  string `json:"stage"`
	Status string `json:"status"`
	Tool   string `json:"tool,omitempty"`
	Detail string `json:"detail,omitempty"`
}

type TraceFunc func(TraceEvent)

// RuntimeStatus is a read-only snapshot for health endpoints and CLI commands.
// It intentionally exposes limits and counts, never prompts or message content.
type RuntimeStatus struct {
	Sessions           int      `json:"sessions"`
	PersistentSessions bool     `json:"persistent_sessions"`
	Tools              []string `json:"tools"`
	Skills             []string `json:"skills"`
	MaxSteps           int      `json:"max_steps"`
	MemoryWindow       int      `json:"memory_window"`
	MaxToolResultChars int      `json:"max_tool_result_chars"`
}
