package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadExpandsEnvironmentAndAppliesValues(t *testing.T) {
	t.Setenv("TEST_OPENKITTY_LIGHT_KEY", "model-secret")
	t.Setenv("TEST_FEISHU_ID", "cli_test")
	t.Setenv("TEST_FEISHU_SECRET", "feishu-secret")

	path := writeConfig(t, `
gateway:
  enabled: false
agent:
  demo: false
  max_steps: 5
  memory_window: 12
  max_tool_result_chars: 2048
  enabled_tools: [weather, calculator]
  enabled_skills: [daily-assistant]
model:
  type: openai_compatible
  base_url: http://localhost:9000/v1
  model_name: test-model
  api_key: ${TEST_OPENKITTY_LIGHT_KEY}
  temperature: 0.3
  timeout_seconds: 15
  max_retries: 2
channels:
  - name: feishu-demo
    type: feishu
    enabled: true
    config:
      app_id: ${TEST_FEISHU_ID}
      app_secret: ${TEST_FEISHU_SECRET}
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mode() != "cli" {
		t.Fatalf("mode = %q", cfg.Mode())
	}
	if cfg.Model.APIKey != "model-secret" || cfg.Model.ModelName != "test-model" {
		t.Fatalf("unexpected model config: %#v", cfg.Model)
	}
	if cfg.Model.Timeout() != 15*time.Second {
		t.Fatalf("timeout = %s", cfg.Model.Timeout())
	}
	if cfg.Model.MaxRetries != 2 || cfg.Agent.MaxToolResultChars != 2048 {
		t.Fatalf("unexpected runtime limits: model=%#v agent=%#v", cfg.Model, cfg.Agent)
	}
	if !cfg.ToolEnabled("WEATHER") || !cfg.ToolEnabled("calculator") || cfg.ToolEnabled("search") {
		t.Fatalf("unexpected tools: %#v", cfg.Agent.EnabledTools)
	}
	if !cfg.SkillEnabled("DAILY-ASSISTANT") || cfg.SkillEnabled("investment-advisor") {
		t.Fatalf("unexpected skills: %#v", cfg.Agent.EnabledSkills)
	}
	if got := cfg.Channels[0].Value("app_id"); got != "cli_test" {
		t.Fatalf("channel app_id = %q", got)
	}
}

func TestLoadRejectsUnknownField(t *testing.T) {
	path := writeConfig(t, `
gateway:
  enabled: true
  listen_addr: ":8090"
  typo_field: true
`)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "field typo_field not found") {
		t.Fatalf("error = %v", err)
	}
}

func TestLoadRejectsUnsupportedTool(t *testing.T) {
	path := writeConfig(t, `
agent:
  enabled_tools: [weather, shell]
`)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "unsupported tool") {
		t.Fatalf("error = %v", err)
	}
}

func TestLoadRejectsUnsupportedSkill(t *testing.T) {
	path := writeConfig(t, `
agent:
  enabled_skills: [daily-assistant, shell-operator]
`)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "unsupported skill") {
		t.Fatalf("error = %v", err)
	}
}

func TestLoadRejectsEnabledChannelWithoutCredentials(t *testing.T) {
	path := writeConfig(t, `
channels:
  - name: qq-demo
    type: qq
    enabled: true
    config:
      app_id: test-id
`)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "app_id and config.app_secret") {
		t.Fatalf("error = %v", err)
	}
}

func TestLoadRejectsExcessiveRetries(t *testing.T) {
	path := writeConfig(t, `
model:
  max_retries: 9
`)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "model.max_retries") {
		t.Fatalf("error = %v", err)
	}
}

func TestRepositoryConfigLoads(t *testing.T) {
	repositoryPath := filepath.Join("..", "..", DefaultPath)
	contents, err := os.ReadFile(repositoryPath)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), DefaultPath)
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Agent.Demo || !cfg.ToolEnabled("weather") || !cfg.ToolEnabled("search") ||
		!cfg.ToolEnabled("datetime") || !cfg.ToolEnabled("calculator") || !cfg.SkillEnabled("daily-assistant") ||
		!cfg.SkillEnabled("investment-advisor") {
		t.Fatalf("unexpected repository defaults: %#v", cfg.Agent)
	}
	if cfg.Gateway.ListenAddr != "127.0.0.1:8090" || cfg.Model.MaxRetries != 1 ||
		cfg.Model.Provider != "deepseek" || cfg.Model.ModelName != "deepseek-v4-flash" {
		t.Fatalf("unexpected safe defaults: gateway=%#v model=%#v", cfg.Gateway, cfg.Model)
	}
	if cfg.Agent.SessionDir != ".openkitty-light/sessions" {
		t.Fatalf("session_dir = %q", cfg.Agent.SessionDir)
	}
}

func TestLoadWithSourceFallsBackToLegacyDefaultFilename(t *testing.T) {
	directory := t.TempDir()
	legacyPath := filepath.Join(directory, LegacyDefaultPath)
	if err := os.WriteFile(legacyPath, []byte("gateway:\n  enabled: false\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadWithSource(filepath.Join(directory, DefaultPath))
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.UsedLegacy || loaded.BasePath != legacyPath {
		t.Fatalf("legacy resolution = %#v", loaded)
	}
	if loaded.Config.Gateway.Enabled {
		t.Fatal("legacy config values were not loaded")
	}
}

func TestWebModelSettingsOverrideMainConfig(t *testing.T) {
	directory := t.TempDir()
	basePath := filepath.Join(directory, DefaultPath)
	if err := os.WriteFile(basePath, []byte("gateway:\n  enabled: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	model := Default().Model
	model.Provider = "custom"
	model.BaseURL = "https://models.example.test/v1"
	model.ModelName = "example-model"
	model.APIKey = "saved-secret"
	if err := SaveModelSettings(SettingsPathFor(basePath), false, model); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadWithSource(basePath)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Config.Agent.Demo || loaded.Config.Model.APIKey != "saved-secret" ||
		loaded.Config.Model.ModelName != "example-model" || loaded.SettingsPath != SettingsPathFor(basePath) {
		t.Fatalf("settings override was not applied: %#v", loaded)
	}
	data, err := os.ReadFile(loaded.SettingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Generated by the local OpenKitty Light Web settings page") {
		t.Fatalf("unexpected saved settings: %s", data)
	}
}

func TestLocalCompatibleModelDoesNotRequireAPIKey(t *testing.T) {
	cfg := Default()
	cfg.Agent.Demo = false
	cfg.Model.Provider = "ollama"
	cfg.Model.BaseURL = "http://127.0.0.1:11434/v1"
	cfg.Model.ModelName = "qwen3:8b"
	cfg.Model.APIKey = ""
	if err := cfg.Validate(); err != nil {
		t.Fatalf("local model should allow an empty API key: %v", err)
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(strings.TrimSpace(content)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
