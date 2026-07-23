package modelsettings

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/niqinggood/openkitty-light/internal/agent"
	appconfig "github.com/niqinggood/openkitty-light/internal/config"
	"github.com/niqinggood/openkitty-light/internal/provider"
)

type Preset struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	BaseURL        string `json:"base_url,omitempty"`
	ModelName      string `json:"model_name,omitempty"`
	RequiresAPIKey bool   `json:"requires_api_key"`
}

var presets = []Preset{
	{ID: "demo", Name: "Demo（免密钥）", ModelName: "demo"},
	{ID: "deepseek", Name: "DeepSeek", BaseURL: "https://api.deepseek.com", ModelName: "deepseek-v4-flash", RequiresAPIKey: true},
	{ID: "minimax", Name: "MiniMax", BaseURL: "https://api.minimaxi.com/v1", ModelName: "MiniMax-M2.7", RequiresAPIKey: true},
	{ID: "openai", Name: "OpenAI", BaseURL: "https://api.openai.com/v1", ModelName: "gpt-5-mini", RequiresAPIKey: true},
	{ID: "qwen", Name: "阿里云百炼 / Qwen", BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1", ModelName: "qwen-plus", RequiresAPIKey: true},
	{ID: "kimi", Name: "Kimi", BaseURL: "https://api.moonshot.cn/v1", ModelName: "kimi-k3", RequiresAPIKey: true},
	{ID: "ollama", Name: "Ollama（本地）", BaseURL: "http://127.0.0.1:11434/v1", ModelName: "qwen3:8b"},
	{ID: "custom", Name: "自定义 OpenAI 兼容接口", RequiresAPIKey: true},
}

type Settings struct {
	Provider       string  `json:"provider"`
	Demo           bool    `json:"demo"`
	BaseURL        string  `json:"base_url"`
	ModelName      string  `json:"model_name"`
	Temperature    float64 `json:"temperature"`
	TimeoutSeconds int     `json:"timeout_seconds"`
	MaxRetries     int     `json:"max_retries"`
	HasAPIKey      bool    `json:"has_api_key"`
	SettingsFile   string  `json:"settings_file"`
}

type Input struct {
	Provider       string  `json:"provider"`
	Demo           bool    `json:"demo"`
	BaseURL        string  `json:"base_url"`
	ModelName      string  `json:"model_name"`
	APIKey         string  `json:"api_key"`
	ClearAPIKey    bool    `json:"clear_api_key"`
	Temperature    float64 `json:"temperature"`
	TimeoutSeconds int     `json:"timeout_seconds"`
	MaxRetries     int     `json:"max_retries"`
}

type Controller struct {
	runner       *agent.Agent
	settingsPath string
	applyMu      sync.Mutex
	configMu     sync.RWMutex
	config       appconfig.Config
}

func New(runner *agent.Agent, current appconfig.Config, settingsPath string) *Controller {
	return &Controller{runner: runner, config: current, settingsPath: settingsPath}
}

func Presets() []Preset {
	return append([]Preset(nil), presets...)
}

func (c *Controller) Current() Settings {
	c.configMu.RLock()
	current := c.config
	c.configMu.RUnlock()
	return settingsFromConfig(current, c.settingsPath)
}

func (c *Controller) ModeAndModel() (string, string) {
	current := c.Current()
	if current.Demo {
		return "demo", "demo"
	}
	return "compatible", current.ModelName
}

func (c *Controller) Test(ctx context.Context, input Input) error {
	next, model, err := c.resolve(input)
	if err != nil {
		return err
	}
	if next.Agent.Demo {
		return nil
	}
	return testModel(ctx, model)
}

func (c *Controller) Apply(ctx context.Context, input Input) (Settings, error) {
	c.applyMu.Lock()
	defer c.applyMu.Unlock()

	next, model, err := c.resolve(input)
	if err != nil {
		return Settings{}, err
	}
	if !next.Agent.Demo {
		if err := testModel(ctx, model); err != nil {
			return Settings{}, fmt.Errorf("connection test failed: %w", err)
		}
	}
	previousSettings, err := captureSettingsFile(c.settingsPath)
	if err != nil {
		return Settings{}, err
	}
	if err := appconfig.SaveModelSettings(c.settingsPath, next.Agent.Demo, next.Model); err != nil {
		return Settings{}, err
	}
	if c.runner != nil {
		runtimeModelName := next.Model.ModelName
		if next.Agent.Demo {
			runtimeModelName = "demo"
		}
		if err := c.runner.SetModel(model, runtimeModelName); err != nil {
			switchErr := fmt.Errorf("switch model: %w", err)
			if rollbackErr := previousSettings.restore(c.settingsPath); rollbackErr != nil {
				return Settings{}, errors.Join(switchErr, fmt.Errorf("restore previous model settings: %w", rollbackErr))
			}
			return Settings{}, switchErr
		}
	}
	c.configMu.Lock()
	c.config = next
	c.configMu.Unlock()
	return settingsFromConfig(next, c.settingsPath), nil
}

type settingsFileSnapshot struct {
	exists bool
	data   []byte
}

func captureSettingsFile(path string) (settingsFileSnapshot, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return settingsFileSnapshot{}, nil
	}
	if err != nil {
		return settingsFileSnapshot{}, fmt.Errorf("read previous model settings: %w", err)
	}
	return settingsFileSnapshot{exists: true, data: data}, nil
}

func (s settingsFileSnapshot) restore(path string) error {
	if !s.exists {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(s.data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func (c *Controller) resolve(input Input) (appconfig.Config, agent.Model, error) {
	c.configMu.RLock()
	current := c.config
	c.configMu.RUnlock()
	next := current

	providerID := normalizeProvider(input.Provider)
	demo := input.Demo || providerID == "demo"
	next.Agent.Demo = demo
	if demo {
		next.Model.Provider = "deepseek"
		return next, provider.DemoModel{}, nil
	}

	next.Model.Type = "openai_compatible"
	next.Model.Provider = providerID
	next.Model.BaseURL = strings.TrimRight(strings.TrimSpace(input.BaseURL), "/")
	next.Model.ModelName = strings.TrimSpace(input.ModelName)
	next.Model.Temperature = input.Temperature
	next.Model.TimeoutSeconds = input.TimeoutSeconds
	next.Model.MaxRetries = input.MaxRetries

	providedKey := strings.TrimSpace(input.APIKey)
	if providedKey != "" {
		next.Model.APIKey = providedKey
	} else if input.ClearAPIKey || !strings.EqualFold(providerID, normalizeProvider(current.Model.Provider)) {
		next.Model.APIKey = ""
	}

	if err := validateBaseURL(next.Model.BaseURL); err != nil {
		return appconfig.Config{}, nil, err
	}
	if err := next.Validate(); err != nil {
		return appconfig.Config{}, nil, err
	}
	return next, buildModel(next.Model), nil
}

func settingsFromConfig(current appconfig.Config, settingsPath string) Settings {
	providerID := normalizeProvider(current.Model.Provider)
	if current.Agent.Demo {
		providerID = "demo"
	} else if providerID == "custom" {
		providerID = inferProvider(current.Model.BaseURL)
	}
	return Settings{
		Provider:       providerID,
		Demo:           current.Agent.Demo,
		BaseURL:        current.Model.BaseURL,
		ModelName:      current.Model.ModelName,
		Temperature:    current.Model.Temperature,
		TimeoutSeconds: current.Model.TimeoutSeconds,
		MaxRetries:     current.Model.MaxRetries,
		HasAPIKey:      strings.TrimSpace(current.Model.APIKey) != "",
		SettingsFile:   filepath.Base(settingsPath),
	}
}

func normalizeProvider(value string) string {
	id := strings.ToLower(strings.TrimSpace(value))
	for _, preset := range presets {
		if preset.ID == id {
			return id
		}
	}
	return "custom"
}

func inferProvider(baseURL string) string {
	normalized := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	for _, preset := range presets {
		if preset.BaseURL != "" && strings.EqualFold(normalized, strings.TrimRight(preset.BaseURL, "/")) {
			return preset.ID
		}
	}
	return "custom"
}

func validateBaseURL(value string) error {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("model.base_url must be an http or https URL")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("model.base_url cannot contain credentials, a query, or a fragment")
	}
	if strings.HasSuffix(strings.ToLower(strings.TrimRight(parsed.Path, "/")), "/chat/completions") {
		return fmt.Errorf("model.base_url must not include /chat/completions")
	}
	return nil
}

func buildModel(model appconfig.ModelConfig) agent.Model {
	return provider.NewCompatible(provider.CompatibleConfig{
		BaseURL:     model.BaseURL,
		APIKey:      model.APIKey,
		Model:       model.ModelName,
		Temperature: model.Temperature,
		Timeout:     model.Timeout(),
		MaxRetries:  model.MaxRetries,
	})
}

func testModel(ctx context.Context, model agent.Model) error {
	testCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	reply, err := model.Chat(testCtx, []agent.Message{{
		Role:    "user",
		Content: "Reply with exactly OK.",
	}}, nil)
	if err != nil {
		return err
	}
	if strings.TrimSpace(reply.Content) == "" {
		return fmt.Errorf("provider returned an empty reply")
	}
	return nil
}
