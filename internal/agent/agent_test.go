package agent

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

type modelFunc func(context.Context, []Message, []ToolSpec) (ModelReply, error)

func (f modelFunc) Chat(ctx context.Context, messages []Message, tools []ToolSpec) (ModelReply, error) {
	return f(ctx, messages, tools)
}

type toolFunc struct {
	spec ToolSpec
	run  func(map[string]any) (string, error)
}

func (t toolFunc) Spec() ToolSpec { return t.spec }
func (t toolFunc) Run(_ context.Context, arguments map[string]any) (string, error) {
	return t.run(arguments)
}

func TestAgentRunsToolAndReturnsFinalReply(t *testing.T) {
	callCount := 0
	model := modelFunc(func(_ context.Context, messages []Message, specs []ToolSpec) (ModelReply, error) {
		callCount++
		if len(specs) != 1 || specs[0].Name != "weather" {
			t.Fatalf("unexpected specs: %#v", specs)
		}
		if callCount == 1 {
			return ModelReply{ToolCalls: []ToolCall{{ID: "call-1", Name: "weather", Arguments: map[string]any{"city": "杭州"}}}}, nil
		}
		last := messages[len(messages)-1]
		if last.Role != "tool" || last.ToolCallID != "call-1" || last.Content != `{"temperature":28}` {
			t.Fatalf("tool result was not fed back: %#v", last)
		}
		return ModelReply{Content: "杭州当前 28°C。"}, nil
	})
	weather := toolFunc{
		spec: ToolSpec{Name: "weather", Parameters: map[string]any{"type": "object"}},
		run: func(arguments map[string]any) (string, error) {
			if arguments["city"] != "杭州" {
				return "", fmt.Errorf("wrong city")
			}
			return `{"temperature":28}`, nil
		},
	}
	runner := New(model, NewRegistry(weather), Options{MaxSteps: 3})
	var traces []TraceEvent
	reply, err := runner.Run(context.Background(), "test", "杭州天气？", func(event TraceEvent) {
		traces = append(traces, event)
	})
	if err != nil {
		t.Fatal(err)
	}
	if reply != "杭州当前 28°C。" {
		t.Fatalf("unexpected reply: %q", reply)
	}
	if callCount != 2 {
		t.Fatalf("expected two model calls, got %d", callCount)
	}
	if len(traces) < 6 || traces[0].Stage != "input" || traces[len(traces)-1].Stage != "reply" {
		t.Fatalf("unexpected trace: %#v", traces)
	}
}

func TestAgentKeepsAndResetsSessionHistory(t *testing.T) {
	var userCounts []int
	model := modelFunc(func(_ context.Context, messages []Message, _ []ToolSpec) (ModelReply, error) {
		count := 0
		for _, message := range messages {
			if message.Role == "user" {
				count++
			}
		}
		userCounts = append(userCounts, count)
		return ModelReply{Content: "ok"}, nil
	})
	runner := New(model, NewRegistry(), Options{Skills: []string{"daily-assistant"}})
	for _, input := range []string{"one", "two"} {
		if _, err := runner.Run(context.Background(), "same", input, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := runner.Reset("same"); err != nil {
		t.Fatal(err)
	}
	if _, err := runner.Run(context.Background(), "same", "three", nil); err != nil {
		t.Fatal(err)
	}
	want := []int{1, 2, 1}
	for i := range want {
		if userCounts[i] != want[i] {
			t.Fatalf("user counts = %v, want %v", userCounts, want)
		}
	}
	status := runner.Status()
	if status.Sessions != 1 || status.MaxSteps != 4 || status.MemoryWindow != 24 ||
		len(status.Skills) != 1 || status.Skills[0] != "daily-assistant" {
		t.Fatalf("unexpected runtime status: %#v", status)
	}
}

func TestSetModelSwitchesFutureTurnsAndClearsSessions(t *testing.T) {
	oldModel := modelFunc(func(_ context.Context, messages []Message, _ []ToolSpec) (ModelReply, error) {
		return ModelReply{Content: fmt.Sprintf("old:%d", countRole(messages, "user"))}, nil
	})
	newModel := modelFunc(func(_ context.Context, messages []Message, _ []ToolSpec) (ModelReply, error) {
		return ModelReply{Content: fmt.Sprintf("new:%d", countRole(messages, "user"))}, nil
	})
	runner := New(oldModel, NewRegistry(), Options{})

	for _, want := range []string{"old:1", "old:2"} {
		got, err := runner.Run(context.Background(), "same-session", "hello", nil)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("reply = %q, want %q", got, want)
		}
	}

	if err := runner.SetModel(newModel); err != nil {
		t.Fatal(err)
	}
	if sessions := runner.Status().Sessions; sessions != 0 {
		t.Fatalf("sessions after model switch = %d, want 0", sessions)
	}
	got, err := runner.Run(context.Background(), "same-session", "hello again", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "new:1" {
		t.Fatalf("reply after switch = %q, want %q", got, "new:1")
	}
}

func TestSetSkillsSwitchesPromptAndClearsSessions(t *testing.T) {
	var prompts []string
	model := modelFunc(func(_ context.Context, messages []Message, _ []ToolSpec) (ModelReply, error) {
		prompts = append(prompts, messages[0].Content)
		return ModelReply{Content: fmt.Sprintf("users:%d", countRole(messages, "user"))}, nil
	})
	runner := New(model, NewRegistry(), Options{SystemPrompt: "old prompt", Skills: []string{"old-skill"}})
	if _, err := runner.Run(context.Background(), "same", "one", nil); err != nil {
		t.Fatal(err)
	}
	if err := runner.SetSkills("new prompt with note-helper", []string{"note-helper"}); err != nil {
		t.Fatal(err)
	}
	if runner.Status().Sessions != 0 {
		t.Fatal("skill switch did not clear sessions")
	}
	reply, err := runner.Run(context.Background(), "same", "two", nil)
	if err != nil {
		t.Fatal(err)
	}
	if reply != "users:1" || len(prompts) != 2 || !strings.Contains(prompts[1], "note-helper") ||
		len(runner.SkillNames()) != 1 || runner.SkillNames()[0] != "note-helper" {
		t.Fatalf("reply=%q prompts=%#v skills=%#v", reply, prompts, runner.SkillNames())
	}
}

func TestRuntimeModelIdentityIsIncludedAndUpdated(t *testing.T) {
	var systemPrompts []string
	model := modelFunc(func(_ context.Context, messages []Message, _ []ToolSpec) (ModelReply, error) {
		systemPrompts = append(systemPrompts, messages[0].Content)
		return ModelReply{Content: "ok"}, nil
	})
	runner := New(model, NewRegistry(), Options{ModelName: "MiniMax-M2.7"})

	if _, err := runner.Run(context.Background(), "identity", "你是哪个模型", nil); err != nil {
		t.Fatal(err)
	}
	if len(systemPrompts) != 1 || !strings.Contains(systemPrompts[0], "Application: OpenKitty Light") ||
		!strings.Contains(systemPrompts[0], `Configured underlying model: "MiniMax-M2.7"`) ||
		!strings.Contains(systemPrompts[0], "Repeat the configured model name exactly") {
		t.Fatalf("runtime identity missing from system prompt: %q", systemPrompts)
	}

	if err := runner.SetModel(model, "custom-model-v2"); err != nil {
		t.Fatal(err)
	}
	if _, err := runner.Run(context.Background(), "identity", "which model", nil); err != nil {
		t.Fatal(err)
	}
	if len(systemPrompts) != 2 || !strings.Contains(systemPrompts[1], `Configured underlying model: "custom-model-v2"`) {
		t.Fatalf("updated runtime identity missing from system prompt: %q", systemPrompts)
	}
}

func countRole(messages []Message, role string) int {
	count := 0
	for _, message := range messages {
		if message.Role == role {
			count++
		}
	}
	return count
}

func TestAgentFinalizesWithoutToolsAfterStepLimit(t *testing.T) {
	callCount := 0
	model := modelFunc(func(_ context.Context, messages []Message, specs []ToolSpec) (ModelReply, error) {
		callCount++
		if callCount == 1 {
			return ModelReply{ToolCalls: []ToolCall{{
				ID: "call-1", Name: "weather", Arguments: map[string]any{"city": "杭州"},
			}}}, nil
		}
		if specs != nil {
			t.Fatalf("finalization tools = %#v, want nil", specs)
		}
		if !strings.Contains(messages[0].Content, finalizationInstruction) {
			t.Fatalf("finalization instruction missing: %q", messages[0].Content)
		}
		if last := messages[len(messages)-1]; last.Role != "tool" || last.Content != `{"temperature":28}` {
			t.Fatalf("unexpected finalization history: %#v", last)
		}
		return ModelReply{Content: "杭州当前 28°C。"}, nil
	})
	weather := toolFunc{
		spec: ToolSpec{Name: "weather", Parameters: map[string]any{"type": "object"}},
		run:  func(map[string]any) (string, error) { return `{"temperature":28}`, nil },
	}

	runner := New(model, NewRegistry(weather), Options{MaxSteps: 1})
	reply, err := runner.Run(context.Background(), "finalize", "杭州天气？", nil)
	if err != nil {
		t.Fatal(err)
	}
	if reply != "杭州当前 28°C。" || callCount != 2 {
		t.Fatalf("reply = %q, calls = %d", reply, callCount)
	}
}

func TestAgentFeedsMalformedToolArgumentsBackToModel(t *testing.T) {
	toolRan := false
	callCount := 0
	model := modelFunc(func(_ context.Context, messages []Message, _ []ToolSpec) (ModelReply, error) {
		callCount++
		if callCount == 1 {
			return ModelReply{ToolCalls: []ToolCall{{ID: "bad-1", Name: "weather", Arguments: "not-json"}}}, nil
		}
		last := messages[len(messages)-1]
		if last.Role != "tool" || !strings.Contains(last.Content, "arguments must be a JSON object") {
			t.Fatalf("tool validation error missing: %#v", last)
		}
		return ModelReply{Content: "工具参数无效，请换一种问法。"}, nil
	})
	weather := toolFunc{
		spec: ToolSpec{Name: "weather"},
		run: func(map[string]any) (string, error) {
			toolRan = true
			return "", nil
		},
	}

	runner := New(model, NewRegistry(weather), Options{MaxSteps: 3})
	if _, err := runner.Run(context.Background(), "malformed", "天气", nil); err != nil {
		t.Fatal(err)
	}
	if toolRan {
		t.Fatal("tool executed with malformed arguments")
	}
}

func TestAgentLimitsToolResultSize(t *testing.T) {
	callCount := 0
	model := modelFunc(func(_ context.Context, messages []Message, _ []ToolSpec) (ModelReply, error) {
		callCount++
		if callCount == 1 {
			return ModelReply{ToolCalls: []ToolCall{{ID: "long-1", Name: "search", Arguments: map[string]any{}}}}, nil
		}
		last := messages[len(messages)-1]
		if utf8.RuneCountInString(last.Content) > 40 || !strings.Contains(last.Content, "[tool result truncated]") {
			t.Fatalf("tool result was not limited: %q", last.Content)
		}
		return ModelReply{Content: "已读取有限结果。"}, nil
	})
	search := toolFunc{
		spec: ToolSpec{Name: "search"},
		run:  func(map[string]any) (string, error) { return strings.Repeat("结果", 50), nil },
	}

	var traces []TraceEvent
	runner := New(model, NewRegistry(search), Options{MaxSteps: 3, MaxToolResultChars: 40})
	if _, err := runner.Run(context.Background(), "limited", "搜索", func(event TraceEvent) {
		traces = append(traces, event)
	}); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, event := range traces {
		if event.Stage == "tool" && strings.Contains(event.Detail, "结果已截断") {
			found = true
		}
	}
	if !found {
		t.Fatalf("truncation trace missing: %#v", traces)
	}
}

func TestRegistrySuggestsExactToolName(t *testing.T) {
	registry := NewRegistry(toolFunc{
		spec: ToolSpec{Name: "weather"},
		run:  func(map[string]any) (string, error) { return "ok", nil },
	})
	_, err := registry.Run(context.Background(), ToolCall{Name: "Weather", Arguments: map[string]any{}})
	if err == nil || !strings.Contains(err.Error(), `did you mean "weather"`) {
		t.Fatalf("error = %v", err)
	}
}
