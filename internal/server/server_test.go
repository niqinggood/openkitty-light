package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/niqinggood/openkitty-light/internal/agent"
	appconfig "github.com/niqinggood/openkitty-light/internal/config"
	"github.com/niqinggood/openkitty-light/internal/modelsettings"
	"github.com/niqinggood/openkitty-light/internal/provider"
	toolkit "github.com/niqinggood/openkitty-light/internal/tools"
)

func TestWebUIContainsBilingualControls(t *testing.T) {
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	New(runner, Config{Mode: "demo", ModelName: "demo"}).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	body := response.Body.String()
	for _, wanted := range []string{
		"language-toggle",
		`data-i18n="newChat"`,
		"settings-button",
		"model-settings-dialog",
		`id="chat-tab"`,
		`id="capabilities-tab"`,
		`id="tools-grid"`,
		`id="skills-grid"`,
		`<option value="demo">`,
		`<option value="custom">`,
		`data-i18n="providerHint"`,
		"OpenKitty Light",
	} {
		if !strings.Contains(body, wanted) {
			t.Fatalf("index is missing %q", wanted)
		}
	}
}

func TestWebUIRestoresStoredSession(t *testing.T) {
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{})
	request := httptest.NewRequest(http.MethodGet, "/app.js", nil)
	response := httptest.NewRecorder()
	New(runner, Config{Mode: "demo", ModelName: "demo"}).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	if got := response.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("Cache-Control = %q, want no-cache", got)
	}
	body := response.Body.String()
	for _, wanted := range []string{
		"openkitty-light-session-id",
		"/api/session?session_id=",
		"restoreSession()",
		"renderAssistantContent",
		"renderCapabilities",
		"health.tools",
		"health.skills",
	} {
		if !strings.Contains(body, wanted) {
			t.Fatalf("app.js is missing %q", wanted)
		}
	}
}

func TestModelSettingsAPINeverReturnsAPIKey(t *testing.T) {
	cfg := appconfig.Default()
	cfg.Model.APIKey = "do-not-return-this-secret"
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{})
	controller := modelsettings.New(runner, cfg, filepath.Join(t.TempDir(), appconfig.SettingsFileName))
	request := httptest.NewRequest(http.MethodGet, "/api/model-settings", nil)
	response := httptest.NewRecorder()
	New(runner, Config{Mode: "demo", ModelName: "demo", ModelSettings: controller}).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	body := response.Body.String()
	if strings.Contains(body, cfg.Model.APIKey) || strings.Contains(body, `"api_key"`) {
		t.Fatalf("model settings response leaked a key field: %s", body)
	}
	if !strings.Contains(body, `"has_api_key":true`) {
		t.Fatalf("model settings response omitted key presence: %s", body)
	}
	if !strings.Contains(body, `"id":"custom"`) {
		t.Fatalf("model settings response omitted custom preset: %s", body)
	}
}

func TestChatStreamsTraceAndReply(t *testing.T) {
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{})
	app := httptest.NewServer(New(runner, Config{Mode: "demo", ModelName: "demo"}).Handler())
	defer app.Close()

	body, _ := json.Marshal(map[string]string{"session_id": "test", "message": "你好"})
	response, err := http.Post(app.URL+"/api/chat", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}
	var types []string
	scanner := bufio.NewScanner(response.Body)
	for scanner.Scan() {
		var event streamEvent
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			t.Fatal(err)
		}
		types = append(types, event.Type)
	}
	if len(types) < 4 || types[0] != "session" || types[len(types)-1] != "reply" {
		t.Fatalf("event types = %v", types)
	}
}

func TestChatSyncReturnsReplyTraceAndSession(t *testing.T) {
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{})
	app := httptest.NewServer(New(runner, Config{Mode: "demo", ModelName: "demo"}).Handler())
	defer app.Close()

	body, _ := json.Marshal(map[string]string{"message": "你好"})
	response, err := http.Post(app.URL+"/api/chat/sync", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}
	var payload struct {
		SessionID string             `json:"session_id"`
		Reply     string             `json:"reply"`
		Trace     []agent.TraceEvent `json:"trace"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.SessionID == "" || payload.Reply == "" || len(payload.Trace) < 3 {
		t.Fatalf("unexpected response: %#v", payload)
	}
}

func TestSessionHistoryRestoresFromDisk(t *testing.T) {
	directory := t.TempDir()
	first := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{SessionDir: directory})
	if _, err := first.Run(context.Background(), "browser-session", "hello", nil); err != nil {
		t.Fatal(err)
	}

	restarted := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{SessionDir: directory})
	request := httptest.NewRequest(http.MethodGet, "/api/session?session_id=browser-session", nil)
	response := httptest.NewRecorder()
	New(restarted, Config{Mode: "demo", ModelName: "demo"}).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var payload struct {
		SessionID string                 `json:"session_id"`
		Messages  []agent.SessionMessage `json:"messages"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.SessionID != "browser-session" || len(payload.Messages) != 2 ||
		payload.Messages[0].Role != "user" || payload.Messages[0].Content != "hello" ||
		payload.Messages[1].Role != "assistant" {
		t.Fatalf("unexpected history: %#v", payload)
	}
}

func TestSessionHistoryValidatesSessionID(t *testing.T) {
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{})
	request := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	response := httptest.NewRecorder()
	New(runner, Config{Mode: "demo", ModelName: "demo"}).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "session_id is required") {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestHealthReturnsSafeAgentStatus(t *testing.T) {
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(toolkit.NewCalculator()), agent.Options{MaxSteps: 3, Skills: []string{"daily-assistant"}})
	request := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	response := httptest.NewRecorder()
	New(runner, Config{Mode: "demo", ModelName: "demo"}).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	var payload struct {
		Agent  agent.RuntimeStatus `json:"agent"`
		Tools  []string            `json:"tools"`
		Skills []string            `json:"skills"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if response.Header().Get("Cache-Control") != "no-store" || payload.Agent.MaxSteps != 3 || payload.Agent.Sessions != 0 ||
		len(payload.Agent.Skills) != 1 || len(payload.Tools) != 1 || payload.Tools[0] != "calculator" || len(payload.Skills) != 1 {
		t.Fatalf("unexpected health payload: %#v", payload)
	}
}
