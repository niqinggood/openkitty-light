package server

import (
	"bufio"
	"bytes"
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
	for _, wanted := range []string{"language-toggle", `data-i18n="newChat"`, "settings-button", "model-settings-dialog", "OpenKitty Light"} {
		if !strings.Contains(body, wanted) {
			t.Fatalf("index is missing %q", wanted)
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

func TestHealthReturnsSafeAgentStatus(t *testing.T) {
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{MaxSteps: 3, Skills: []string{"daily-assistant"}})
	request := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	response := httptest.NewRecorder()
	New(runner, Config{Mode: "demo", ModelName: "demo"}).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	var payload struct {
		Agent  agent.RuntimeStatus `json:"agent"`
		Skills []string            `json:"skills"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Agent.MaxSteps != 3 || payload.Agent.Sessions != 0 || len(payload.Agent.Skills) != 1 || len(payload.Skills) != 1 {
		t.Fatalf("unexpected health payload: %#v", payload)
	}
}
