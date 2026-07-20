package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const DefaultPath = "opnkitty-light-config.yaml"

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
	EnabledTools       []string `yaml:"enabled_tools"`
	EnabledSkills      []string `yaml:"enabled_skills"`
}

type ModelConfig struct {
	Type           string  `yaml:"type"`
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
			EnabledTools:       []string{"weather", "search", "datetime", "calculator"},
			EnabledSkills:      []string{"daily-assistant"},
		},
		Model: ModelConfig{
			Type:           "openai_compatible",
			ModelName:      "deepseek-chat",
			BaseURL:        "https://api.deepseek.com",
			Temperature:    0.2,
			TimeoutSeconds: 90,
			MaxRetries:     1,
		},
	}
}

// Load reads one strict YAML file. ${NAME} placeholders are expanded from the
// process environment before decoding, so secrets need not live in Git.
func Load(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		path = DefaultPath
	}
	if ext := strings.ToLower(filepath.Ext(path)); ext != ".yaml" && ext != ".yml" {
		return Config{}, fmt.Errorf("config must be a .yaml or .yml file: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}

	config := Default()
	decoder := yaml.NewDecoder(strings.NewReader(os.ExpandEnv(string(data))))
	decoder.KnownFields(true)
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	if err := config.Validate(); err != nil {
		return Config{}, fmt.Errorf("validate config %s: %w", path, err)
	}
	return config, nil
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
		case "daily-assistant":
		default:
			return fmt.Errorf("agent.enabled_skills contains unsupported skill %q", name)
		}
	}
	if !c.Agent.Demo {
		if c.Model.Type != "openai_compatible" {
			return fmt.Errorf("model.type must be openai_compatible")
		}
		if strings.TrimSpace(c.Model.APIKey) == "" {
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
