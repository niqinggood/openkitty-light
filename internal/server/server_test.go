package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/niqinggood/openkitty-light/internal/agent"
	appconfig "github.com/niqinggood/openkitty-light/internal/config"
	"github.com/niqinggood/openkitty-light/internal/modelsettings"
	"github.com/niqinggood/openkitty-light/internal/provider"
	"github.com/niqinggood/openkitty-light/internal/skillsettings"
	toolkit "github.com/niqinggood/openkitty-light/internal/tools"
	skillcatalog "github.com/niqinggood/openkitty-light/skills"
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
		`id="capabilities-button"`,
		`id="back-to-chat"`,
		`id="tools-grid"`,
		`id="skills-grid"`,
		`id="install-skill"`,
		`id="skill-installer-dialog"`,
		`id="investment-starter"`,
		`data-i18n="investmentStarterTitle"`,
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
		"investmentStarterPrompt",
		`skills.includes("investment-advisor")`,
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

func TestSkillAPISearchesAndInstallsTextOnlySkill(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/skills":
			writeJSON(w, http.StatusOK, map[string]any{"code": 0, "data": map[string]any{"skills": []map[string]any{{
				"name": "Lesson Helper", "slug": "lesson-helper", "description": "Plan a lesson", "version": "1.0.0",
			}}}})
		case "/api/v1/skills/lesson-helper":
			writeJSON(w, http.StatusOK, map[string]any{"latestVersion": map[string]string{"version": "1.0.0"}})
		case "/api/v1/skills/lesson-helper/file":
			w.Header().Set("Content-Type", "text/markdown")
			_, _ = io.WriteString(w, "---\nname: lesson-helper\ndescription: Plan a clear lesson.\n---\n\n# Lesson\n\nUse goals, examples, and a recap.")
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	builtin := skillcatalog.Definition{Name: "daily-assistant", Description: "Daily help", Instructions: "Help."}
	controller, err := skillsettings.New(filepath.Join(t.TempDir(), "skills"), "base", []skillcatalog.Definition{builtin}, skillsettings.Options{
		Client: upstream.Client(), TencentAPIBase: upstream.URL, ClawHubAPIBase: upstream.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{
		SystemPrompt: skillcatalog.AppendToPrompt("base", controller.Definitions()),
		Skills:       skillcatalog.Names(controller.Definitions()),
	})
	controller.Bind(runner)
	handler := New(runner, Config{Mode: "demo", ModelName: "demo", SkillSettings: controller}).Handler()

	searchRequest := httptest.NewRequest(http.MethodGet, "/api/skills/search?source=tencent&q=lesson", nil)
	searchResponse := httptest.NewRecorder()
	handler.ServeHTTP(searchResponse, searchRequest)
	if searchResponse.Code != http.StatusOK || !strings.Contains(searchResponse.Body.String(), `"slug":"lesson-helper"`) {
		t.Fatalf("search status=%d body=%s", searchResponse.Code, searchResponse.Body.String())
	}

	crossOriginRequest := httptest.NewRequest(http.MethodPost, "/api/skills/install", bytes.NewBufferString(`{"source":"tencent","slug":"lesson-helper"}`))
	crossOriginRequest.Header.Set("Origin", "https://attacker.example")
	crossOriginResponse := httptest.NewRecorder()
	handler.ServeHTTP(crossOriginResponse, crossOriginRequest)
	if crossOriginResponse.Code != http.StatusForbidden {
		t.Fatalf("cross-origin install status=%d body=%s", crossOriginResponse.Code, crossOriginResponse.Body.String())
	}

	body := bytes.NewBufferString(`{"source":"tencent","slug":"lesson-helper","version":"1.0.0"}`)
	installRequest := httptest.NewRequest(http.MethodPost, "/api/skills/install", body)
	installRequest.Header.Set("Content-Type", "application/json")
	installResponse := httptest.NewRecorder()
	handler.ServeHTTP(installResponse, installRequest)
	if installResponse.Code != http.StatusCreated || !strings.Contains(installResponse.Body.String(), `"text_only":true`) {
		t.Fatalf("install status=%d body=%s", installResponse.Code, installResponse.Body.String())
	}

	listRequest := httptest.NewRequest(http.MethodGet, "/api/skills", nil)
	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, listRequest)
	if listResponse.Code != http.StatusOK || !strings.Contains(listResponse.Body.String(), `"executes_scripts":false`) ||
		!strings.Contains(listResponse.Body.String(), `"name":"lesson-helper"`) {
		t.Fatalf("list status=%d body=%s", listResponse.Code, listResponse.Body.String())
	}
}
