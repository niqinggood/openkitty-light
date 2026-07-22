package modelsettings

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/niqinggood/openkitty-light/internal/agent"
	appconfig "github.com/niqinggood/openkitty-light/internal/config"
	"github.com/niqinggood/openkitty-light/internal/provider"
)

func TestApplyTestsPersistsAndSwitchesModel(t *testing.T) {
	requests := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if got := r.Header.Get("Authorization"); got != "Bearer test-secret" {
			t.Errorf("authorization = %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"content": "OK"}}},
		})
	}))
	defer upstream.Close()

	cfg := appconfig.Default()
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{})
	settingsPath := filepath.Join(t.TempDir(), appconfig.SettingsFileName)
	controller := New(runner, cfg, settingsPath)

	current, err := controller.Apply(context.Background(), Input{
		Provider:       "custom",
		BaseURL:        upstream.URL,
		ModelName:      "test-model",
		APIKey:         "test-secret",
		Temperature:    0.2,
		TimeoutSeconds: 5,
		MaxRetries:     0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if current.Demo || current.ModelName != "test-model" || !current.HasAPIKey {
		t.Fatalf("unexpected current settings: %#v", current)
	}
	if _, err := runner.Run(context.Background(), "after-switch", "hello", nil); err != nil {
		t.Fatal(err)
	}
	if requests != 2 {
		t.Fatalf("upstream requests = %d, want 2", requests)
	}
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "test-secret") || !strings.Contains(string(data), "test-model") {
		t.Fatalf("saved settings are incomplete: %s", data)
	}
}

func TestFailedConnectionDoesNotPersistOrSwitch(t *testing.T) {
	cfg := appconfig.Default()
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{})
	settingsPath := filepath.Join(t.TempDir(), appconfig.SettingsFileName)
	controller := New(runner, cfg, settingsPath)

	_, err := controller.Apply(context.Background(), Input{
		Provider:       "custom",
		BaseURL:        "http://127.0.0.1:1/v1",
		ModelName:      "unreachable",
		APIKey:         "secret",
		Temperature:    0.2,
		TimeoutSeconds: 1,
	})
	if err == nil {
		t.Fatal("expected connection test failure")
	}
	if _, statErr := os.Stat(settingsPath); !os.IsNotExist(statErr) {
		t.Fatalf("settings file was written after failure: %v", statErr)
	}
	if mode, model := controller.ModeAndModel(); mode != "demo" || model != "demo" {
		t.Fatalf("model switched after failure: mode=%s model=%s", mode, model)
	}
}

func TestFailedSessionResetRestoresPreviousSettingsFile(t *testing.T) {
	directory := t.TempDir()
	invalidSessionDir := filepath.Join(directory, "not-a-directory")
	if err := os.WriteFile(invalidSessionDir, []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(directory, appconfig.SettingsFileName)
	previous := []byte("previous settings contents\n")
	if err := os.WriteFile(settingsPath, previous, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := appconfig.Default()
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{SessionDir: invalidSessionDir})
	controller := New(runner, cfg, settingsPath)

	_, err := controller.Apply(context.Background(), Input{Provider: "demo", Demo: true})
	if err == nil || !strings.Contains(err.Error(), "clear sessions before model switch") {
		t.Fatalf("apply error = %v", err)
	}
	data, readErr := os.ReadFile(settingsPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != string(previous) {
		t.Fatalf("settings were not rolled back: %q", data)
	}
	if mode, model := controller.ModeAndModel(); mode != "demo" || model != "demo" {
		t.Fatalf("controller changed after failed switch: mode=%s model=%s", mode, model)
	}
}
