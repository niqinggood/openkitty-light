package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPersistentSessionRestoresAcrossAgentInstances(t *testing.T) {
	directory := t.TempDir()
	first := New(userCountModel("first"), NewRegistry(), Options{SessionDir: directory, MaxHistory: 20})
	if got, err := first.Run(context.Background(), "shared", "one", nil); err != nil || got != "first:1" {
		t.Fatalf("first run = %q, %v", got, err)
	}

	second := New(userCountModel("second"), NewRegistry(), Options{SessionDir: directory, MaxHistory: 20})
	if got, err := second.Run(context.Background(), "shared", "two", nil); err != nil || got != "second:2" {
		t.Fatalf("restored run = %q, %v", got, err)
	}
	history, err := second.History("shared")
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 4 || history[0].Content != "one" || history[3].Content != "second:2" {
		t.Fatalf("history = %#v", history)
	}
	if !second.Status().PersistentSessions {
		t.Fatal("persistent session status is false")
	}
}

func TestPersistentSessionRedactsSecretsAndHashesFileName(t *testing.T) {
	directory := t.TempDir()
	sessionID := `../../customer@example.test`
	secretKey := "sk-" + strings.Repeat("a", 32)
	secretPassword := "never-write-this-password"
	runner := New(modelFunc(func(context.Context, []Message, []ToolSpec) (ModelReply, error) {
		return ModelReply{Content: "saved"}, nil
	}), NewRegistry(), Options{SessionDir: directory})
	input := fmt.Sprintf(`credentials: api_key=%s password=%s`, secretKey, secretPassword)
	if _, err := runner.Run(context.Background(), sessionID, input, nil); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "session-") || filepath.Ext(entries[0].Name()) != ".jsonl" {
		t.Fatalf("session files = %#v", entries)
	}
	if strings.Contains(entries[0].Name(), "customer") || strings.Contains(entries[0].Name(), "..") {
		t.Fatalf("raw session ID leaked into filename %q", entries[0].Name())
	}
	data, err := os.ReadFile(filepath.Join(directory, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if strings.Contains(content, secretKey) || strings.Contains(content, secretPassword) {
		t.Fatalf("session file leaked a secret: %s", content)
	}
	if !strings.Contains(content, "[REDACTED]") {
		t.Fatalf("session file has no redaction marker: %s", content)
	}

	scrubbed := scrubMessages([]Message{{ToolCalls: []ToolCall{{
		Arguments: map[string]any{"api_key": secretKey, "max_tokens": 128},
	}}}})
	arguments := scrubbed[0].ToolCalls[0].Arguments.(map[string]any)
	if arguments["api_key"] != "[REDACTED]" || fmt.Sprint(arguments["max_tokens"]) != "128" {
		t.Fatalf("scrubbed arguments = %#v", arguments)
	}
}

func TestRedactTextCoversCommonSecretShapes(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "quoted password", input: `password="two secret words"`},
		{name: "JSON token", input: `{"token":"opaque-value-that-must-not-remain"}`},
		{name: "bearer", input: "Authorization: Bearer abcdefghijklmnopqrstuvwxyz"},
		{name: "GitHub", input: "ghp_" + strings.Repeat("b", 32)},
		{name: "private key", input: "-----BEGIN " + "PRIVATE KEY-----\nsecret material\n-----END PRIVATE KEY-----"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := redactText(test.input)
			if !strings.Contains(got, "[REDACTED") || got == test.input {
				t.Fatalf("redactText(%q) = %q", test.input, got)
			}
		})
	}
	if got := redactText("max_tokens=128"); got != "max_tokens=128" {
		t.Fatalf("non-secret setting was redacted: %q", got)
	}
}

func TestHistoryReturnsOnlyMessagesShownByTheChatUI(t *testing.T) {
	callCount := 0
	model := modelFunc(func(context.Context, []Message, []ToolSpec) (ModelReply, error) {
		callCount++
		if callCount == 1 {
			return ModelReply{
				Content:   "intermediate assistant text",
				ToolCalls: []ToolCall{{ID: "call-1", Name: "lookup", Arguments: map[string]any{}}},
			}, nil
		}
		return ModelReply{Content: "final answer"}, nil
	})
	lookup := toolFunc{
		spec: ToolSpec{Name: "lookup"},
		run:  func(map[string]any) (string, error) { return "raw tool result", nil },
	}
	runner := New(model, NewRegistry(lookup), Options{})
	if _, err := runner.Run(context.Background(), "visible", "question", nil); err != nil {
		t.Fatal(err)
	}
	history, err := runner.History("visible")
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].Content != "question" || history[1].Content != "final answer" {
		t.Fatalf("visible history = %#v", history)
	}
}

func TestPersistentSessionRepairsIncompleteTail(t *testing.T) {
	directory := t.TempDir()
	runner := New(userCountModel("first"), NewRegistry(), Options{SessionDir: directory})
	if _, err := runner.Run(context.Background(), "recover", "one", nil); err != nil {
		t.Fatal(err)
	}
	path := runner.sessions.path("recover")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(`{"version":1`); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	restarted := New(userCountModel("second"), NewRegistry(), Options{SessionDir: directory})
	if got, err := restarted.Run(context.Background(), "recover", "two", nil); err != nil || got != "second:2" {
		t.Fatalf("run after partial tail = %q, %v", got, err)
	}

	data, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	scanner := bufio.NewScanner(data)
	lineCount := 0
	for scanner.Scan() {
		lineCount++
		var record persistedTurn
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("record %d is corrupt after repair: %v", lineCount, err)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if lineCount != 2 {
		t.Fatalf("record count = %d, want 2", lineCount)
	}

	third := New(userCountModel("third"), NewRegistry(), Options{SessionDir: directory})
	if got, err := third.Run(context.Background(), "recover", "three", nil); err != nil || got != "third:3" {
		t.Fatalf("second restart = %q, %v", got, err)
	}
}

func TestPersistentSessionRepairsMissingFinalDelimiter(t *testing.T) {
	directory := t.TempDir()
	runner := New(userCountModel("first"), NewRegistry(), Options{SessionDir: directory})
	if _, err := runner.Run(context.Background(), "missing-newline", "one", nil); err != nil {
		t.Fatal(err)
	}
	path := runner.sessions.path("missing-newline")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 || data[len(data)-1] != '\n' {
		t.Fatalf("unexpected session fixture: %q", data)
	}
	if err := os.WriteFile(path, data[:len(data)-1], 0o600); err != nil {
		t.Fatal(err)
	}

	restarted := New(userCountModel("second"), NewRegistry(), Options{SessionDir: directory})
	if got, err := restarted.Run(context.Background(), "missing-newline", "two", nil); err != nil || got != "second:2" {
		t.Fatalf("run after delimiter repair = %q, %v", got, err)
	}
	repaired, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(repaired) == 0 || repaired[len(repaired)-1] != '\n' {
		t.Fatalf("session delimiter was not repaired: %q", repaired)
	}
}

func TestPersistentSessionRejectsCorruptCommittedRecord(t *testing.T) {
	directory := t.TempDir()
	runner := New(userCountModel("ok"), NewRegistry(), Options{SessionDir: directory})
	if _, err := runner.Run(context.Background(), "corrupt", "one", nil); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(runner.sessions.path("corrupt"), os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("{not-json}\n"); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	restarted := New(userCountModel("never"), NewRegistry(), Options{SessionDir: directory})
	if _, err := restarted.History("corrupt"); err == nil || !strings.Contains(err.Error(), "decode session record 2") {
		t.Fatalf("corrupt history error = %v", err)
	}
}

func TestResetDeletesPersistentSession(t *testing.T) {
	directory := t.TempDir()
	runner := New(userCountModel("before"), NewRegistry(), Options{SessionDir: directory})
	if _, err := runner.Run(context.Background(), "reset-me", "one", nil); err != nil {
		t.Fatal(err)
	}
	path := runner.sessions.path("reset-me")
	if err := runner.Reset("reset-me"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("session file still exists: %v", err)
	}

	restarted := New(userCountModel("after"), NewRegistry(), Options{SessionDir: directory})
	if got, err := restarted.Run(context.Background(), "reset-me", "two", nil); err != nil || got != "after:1" {
		t.Fatalf("run after reset = %q, %v", got, err)
	}
}

func TestModelSwitchDeletesAllPersistentSessions(t *testing.T) {
	directory := t.TempDir()
	runner := New(userCountModel("old"), NewRegistry(), Options{SessionDir: directory})
	for _, sessionID := range []string{"one", "two"} {
		if _, err := runner.Run(context.Background(), sessionID, "hello", nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := runner.SetModel(userCountModel("new")); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 || runner.Status().Sessions != 0 {
		t.Fatalf("sessions remain after model switch: files=%d status=%#v", len(entries), runner.Status())
	}
	if got, err := runner.Run(context.Background(), "one", "again", nil); err != nil || got != "new:1" {
		t.Fatalf("run after model switch = %q, %v", got, err)
	}
}

func TestPersistenceFailureDoesNotCommitTurnInMemory(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "sessions")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	var userCounts []int
	model := modelFunc(func(_ context.Context, messages []Message, _ []ToolSpec) (ModelReply, error) {
		userCounts = append(userCounts, countRole(messages, "user"))
		if len(userCounts) == 1 {
			if err := os.Remove(directory); err != nil {
				return ModelReply{}, err
			}
			if err := os.WriteFile(directory, []byte("file"), 0o600); err != nil {
				return ModelReply{}, err
			}
		}
		return ModelReply{Content: "reply"}, nil
	})
	runner := New(model, NewRegistry(), Options{SessionDir: directory})
	for attempt := 0; attempt < 2; attempt++ {
		if _, err := runner.Run(context.Background(), "failed-write", "hello", nil); err == nil || !strings.Contains(err.Error(), "persist session") {
			t.Fatalf("attempt %d error = %v", attempt+1, err)
		}
	}
	if len(userCounts) != 2 || userCounts[0] != 1 || userCounts[1] != 1 {
		t.Fatalf("failed turn leaked into memory: user counts = %v", userCounts)
	}
}

func TestFailedTurnIsNotPersisted(t *testing.T) {
	directory := t.TempDir()
	runner := New(modelFunc(func(context.Context, []Message, []ToolSpec) (ModelReply, error) {
		return ModelReply{}, errors.New("provider unavailable")
	}), NewRegistry(), Options{SessionDir: directory})
	if _, err := runner.Run(context.Background(), "failed", "do not save", nil); err == nil {
		t.Fatal("failed model call returned no error")
	}
	if _, err := os.Stat(runner.sessions.path("failed")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed turn created a session file: %v", err)
	}
}

func userCountModel(prefix string) Model {
	return modelFunc(func(_ context.Context, messages []Message, _ []ToolSpec) (ModelReply, error) {
		return ModelReply{Content: fmt.Sprintf("%s:%d", prefix, countRole(messages, "user"))}, nil
	})
}
