package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	DefaultPath       = "openkitty-light-config.yaml"
	LegacyDefaultPath = "opnkitty-light-config.yaml"
	SettingsFileName  = "openkitty-light-settings.local.yaml"
)

// Loaded includes the resolved paths so the Web settings page can persist a
// small local override without rewriting the checked-in configuration file.
type Loaded struct {
	Config       Config
	BasePath     string
	SettingsPath string
	UsedLegacy   bool
}

// Config keeps a readable YAML shape while exposing only one agent and model.
type Config struct {
	Gateway  GatewayConfig   `yaml:"gateway"`
	Agent    AgentConfig     `yaml:"agent"`
	Model    ModelConfig     `yaml:"model"`
	Channels []ChannelConfig `yaml:"channels,omitempty"`
}

type GatewayConfig struct {
	Enabled    bool   `yaml:"enabled"`
	ListenAddr string `yaml:"listen_addr"`
}

type AgentConfig struct {
	Demo               bool     `yaml:"demo"`
	SystemPrompt       string   `yaml:"system_prompt"`
	MaxSteps           int      `yaml:"max_steps"`
	MemoryWindow       int      `yaml:"memory_window"`
	MaxToolResultChars int      `yaml:"max_tool_result_chars"`
	SessionDir         string   `yaml:"session_dir"`
	EnabledTools       []string `yaml:"enabled_tools"`
	EnabledSkills      []string `yaml:"enabled_skills"`
}

type ModelConfig struct {
	Type           string  `yaml:"type"`
	Provider       string  `yaml:"provider,omitempty"`
	APIKey         string  `yaml:"api_key"`
	ModelName      string  `yaml:"model_name"`
	BaseURL        string  `yaml:"base_url"`
	Temperature    float64 `yaml:"temperature"`
	TimeoutSeconds int     `yaml:"timeout_seconds"`
	MaxRetries     int     `yaml:"max_retries"`
}

// ChannelConfig keeps the original name/type/enabled/config shape. The small
// string map is sufficient for the two text-only channel adapters.
type ChannelConfig struct {
	Name    string            `yaml:"name"`
	Type    string            `yaml:"type"`
	Enabled bool              `yaml:"enabled"`
	Config  map[string]string `yaml:"config,omitempty"`
}

func Default() Config {
	return Config{
		Gateway: GatewayConfig{Enabled: true, ListenAddr: "127.0.0.1:8090"},
		Agent: AgentConfig{
			Demo:               true,
			MaxSteps:           4,
			MemoryWindow:       24,
			MaxToolResultChars: 12000,
			SessionDir:         ".openkitty-light/sessions",
			EnabledTools:       []string{"weather", "search", "datetime", "calculator"},
			EnabledSkills:      []string{"daily-assistant", "investment-advisor"},
		},
		Model: ModelConfig{
			Type:           "openai_compatible",
			Provider:       "deepseek",
			ModelName:      "deepseek-v4-flash",
			BaseURL:        "https://api.deepseek.com",
			Temperature:    0.2,
			TimeoutSeconds: 90,
			MaxRetries:     1,
		},
	}
}

// Load reads the requested configuration plus the optional Web settings
// override. ${NAME} placeholders are expanded before decoding.
func Load(path string) (Config, error) {
	loaded, err := LoadWithSource(path)
	return loaded.Config, err
}

// LoadWithSource resolves the corrected default filename, falls back to the
// original misspelling for existing installations, and applies Web-saved model
// settings last.
func LoadWithSource(path string) (Loaded, error) {
	if strings.TrimSpace(path) == "" {
		path = DefaultPath
	}
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".yaml" && ext != ".yml" {
		return Loaded{}, fmt.Errorf("config must be a .yaml or .yml file: %s", path)
	}

	basePath, usedLegacy := resolveBasePath(filepath.Clean(path))
	config := Default()
	if err := decodeFile(basePath, &config); err != nil {
		return Loaded{}, err
	}

	settingsPath := SettingsPathFor(basePath)
	if fileExists(settingsPath) {
		if err := decodeFile(settingsPath, &config); err != nil {
			return Loaded{}, err
		}
	}
	if err := config.Validate(); err != nil {
		return Loaded{}, fmt.Errorf("validate config %s: %w", basePath, err)
	}
	return Loaded{
		Config:       config,
		BasePath:     basePath,
		SettingsPath: settingsPath,
		UsedLegacy:   usedLegacy,
	}, nil
}

func resolveBasePath(path string) (string, bool) {
	if fileExists(path) || filepath.Base(path) != DefaultPath {
		return path, false
	}
	legacyPath := filepath.Join(filepath.Dir(path), LegacyDefaultPath)
	if fileExists(legacyPath) {
		return legacyPath, true
	}
	return path, false
}

// SettingsPathFor returns the ignored local file used by the Web settings
// page. It lives next to the main YAML so relative deployments remain portable.
func SettingsPathFor(configPath string) string {
	directory := filepath.Dir(filepath.Clean(configPath))
	return filepath.Join(directory, SettingsFileName)
}

func decodeFile(path string, target *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config %s: %w", path, err)
	}
	decoder := yaml.NewDecoder(strings.NewReader(os.ExpandEnv(string(data))))
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("parse config %s: %w", path, err)
	}
	return nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// SaveModelSettings writes only the model-related Web override. API keys never
// need to be copied into the checked-in main configuration.
func SaveModelSettings(path string, demo bool, model ModelConfig) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("settings path is required")
	}
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".yaml" && ext != ".yml" {
		return fmt.Errorf("settings must be a .yaml or .yml file: %s", path)
	}
	payload := struct {
		Agent struct {
			Demo bool `yaml:"demo"`
		} `yaml:"agent"`
		Model ModelConfig `yaml:"model"`
	}{Model: model}
	payload.Agent.Demo = demo
	data, err := yaml.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	content := append([]byte("# Generated by the local OpenKitty Light Web settings page.\n"), data...)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("open settings %s: %w", path, err)
	}
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return fmt.Errorf("secure settings %s: %w", path, err)
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return fmt.Errorf("write settings %s: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close settings %s: %w", path, err)
	}
	return nil
}

func (c Config) Validate() error {
	if c.Gateway.Enabled && strings.TrimSpace(c.Gateway.ListenAddr) == "" {
		return fmt.Errorf("gateway.listen_addr is required when gateway is enabled")
	}
	if c.Agent.MaxSteps < 1 || c.Agent.MaxSteps > 16 {
		return fmt.Errorf("agent.max_steps must be between 1 and 16")
	}
	if c.Agent.MemoryWindow < 1 || c.Agent.MemoryWindow > 200 {
		return fmt.Errorf("agent.memory_window must be between 1 and 200")
	}
	if c.Agent.MaxToolResultChars < 256 || c.Agent.MaxToolResultChars > 100000 {
		return fmt.Errorf("agent.max_tool_result_chars must be between 256 and 100000")
	}
	for _, name := range c.Agent.EnabledTools {
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "weather", "search", "datetime", "calculator":
		default:
			return fmt.Errorf("agent.enabled_tools contains unsupported tool %q", name)
		}
	}
	for _, name := range c.Agent.EnabledSkills {
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "daily-assistant", "investment-advisor":
		default:
			return fmt.Errorf("agent.enabled_skills contains unsupported skill %q", name)
		}
	}
	if !c.Agent.Demo {
		if c.Model.Type != "openai_compatible" {
			return fmt.Errorf("model.type must be openai_compatible")
		}
		if strings.TrimSpace(c.Model.APIKey) == "" && !allowsEmptyAPIKey(c.Model) {
			return fmt.Errorf("model.api_key is required when agent.demo is false")
		}
		if strings.TrimSpace(c.Model.BaseURL) == "" || strings.TrimSpace(c.Model.ModelName) == "" {
			return fmt.Errorf("model.base_url and model.model_name are required when agent.demo is false")
		}
	}
	if c.Model.Temperature < 0 || c.Model.Temperature > 2 {
		return fmt.Errorf("model.temperature must be between 0 and 2")
	}
	if c.Model.TimeoutSeconds < 1 || c.Model.TimeoutSeconds > 600 {
		return fmt.Errorf("model.timeout_seconds must be between 1 and 600")
	}
	if c.Model.MaxRetries < 0 || c.Model.MaxRetries > 3 {
		return fmt.Errorf("model.max_retries must be between 0 and 3")
	}

	seen := make(map[string]bool)
	for index, item := range c.Channels {
		kind := strings.ToLower(strings.TrimSpace(item.Type))
		if kind != "feishu" && kind != "qq" {
			return fmt.Errorf("channels[%d].type must be feishu or qq", index)
		}
		name := strings.TrimSpace(item.Name)
		if name == "" {
			return fmt.Errorf("channels[%d].name is required", index)
		}
		if seen[name] {
			return fmt.Errorf("channel name %q is duplicated", name)
		}
		seen[name] = true
		if item.Enabled {
			if item.Value("app_id") == "" || item.Value("app_secret") == "" {
				return fmt.Errorf("channel %q requires config.app_id and config.app_secret", name)
			}
		}
	}
	return nil
}

func allowsEmptyAPIKey(model ModelConfig) bool {
	if strings.EqualFold(strings.TrimSpace(model.Provider), "ollama") {
		return true
	}
	parsed, err := url.Parse(strings.TrimSpace(model.BaseURL))
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	if strings.EqualFold(host, "localhost") || host == "::1" {
		return true
	}
	return net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback()
}

func (c Config) Mode() string {
	if c.Gateway.Enabled {
		return "web"
	}
	return "cli"
}

func (c Config) ToolEnabled(name string) bool {
	for _, enabled := range c.Agent.EnabledTools {
		if strings.EqualFold(strings.TrimSpace(enabled), name) {
			return true
		}
	}
	return false
}

func (c Config) SkillEnabled(name string) bool {
	for _, enabled := range c.Agent.EnabledSkills {
		if strings.EqualFold(strings.TrimSpace(enabled), name) {
			return true
		}
	}
	return false
}

func (c ModelConfig) Timeout() time.Duration {
	return time.Duration(c.TimeoutSeconds) * time.Second
}

func (c ChannelConfig) Value(key string) string {
	return strings.TrimSpace(c.Config[key])
}
