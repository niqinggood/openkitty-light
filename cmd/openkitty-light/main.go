package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/niqinggood/openkitty-light/internal/agent"
	"github.com/niqinggood/openkitty-light/internal/channel"
	"github.com/niqinggood/openkitty-light/internal/config"
	"github.com/niqinggood/openkitty-light/internal/modelsettings"
	"github.com/niqinggood/openkitty-light/internal/provider"
	"github.com/niqinggood/openkitty-light/internal/server"
	"github.com/niqinggood/openkitty-light/internal/skillsettings"
	toolkit "github.com/niqinggood/openkitty-light/internal/tools"
	skillcatalog "github.com/niqinggood/openkitty-light/skills"
)

func main() {
	configPath := config.DefaultPath
	flag.StringVar(&configPath, "config", config.DefaultPath, "YAML config path")
	flag.StringVar(&configPath, "c", config.DefaultPath, "YAML config path (shorthand)")
	mode := flag.String("mode", "", "override run mode: web or cli")
	addr := flag.String("addr", "", "web listen address, for example 127.0.0.1:8090")
	message := flag.String("message", "", "send one message, print the reply, and exit")
	flag.Parse()
	if flag.NArg() > 0 {
		configPath = flag.Arg(0)
	}

	loadedConfig, err := config.LoadWithSource(configPath)
	if err != nil {
		log.Fatal(err)
	}
	cfg := loadedConfig.Config
	configPath = loadedConfig.BasePath
	if loadedConfig.UsedLegacy {
		log.Printf("Deprecated config filename %s detected; rename it to %s", config.LegacyDefaultPath, config.DefaultPath)
	}
	runMode := cfg.Mode()
	if *mode != "" {
		runMode = *mode
	}
	if *addr != "" {
		cfg.Gateway.ListenAddr = *addr
	}
	if runMode != "web" && runMode != "cli" {
		log.Fatalf("unknown mode %q; use web or cli", runMode)
	}

	var model agent.Model
	modelMode := "compatible"
	modelName := cfg.Model.ModelName
	if cfg.Agent.Demo {
		model = provider.DemoModel{}
		modelMode = "demo"
		modelName = "demo"
	} else {
		model = provider.NewCompatible(provider.CompatibleConfig{
			BaseURL:     cfg.Model.BaseURL,
			APIKey:      cfg.Model.APIKey,
			Model:       cfg.Model.ModelName,
			Temperature: cfg.Model.Temperature,
			Timeout:     cfg.Model.Timeout(),
			MaxRetries:  cfg.Model.MaxRetries,
		})
	}

	builtInSkills, err := skillcatalog.Load(cfg.Agent.EnabledSkills)
	if err != nil {
		log.Fatal(err)
	}
	basePrompt := cfg.Agent.SystemPrompt
	if strings.TrimSpace(basePrompt) == "" {
		basePrompt = agent.DefaultSystemPrompt
	}
	skillDirectory := filepath.Join(filepath.Dir(configPath), ".openkitty-light", "skills")
	skillController, err := skillsettings.New(skillDirectory, basePrompt, builtInSkills)
	if err != nil {
		log.Fatal(err)
	}
	loadedSkills := skillController.Definitions()
	registeredTools := make([]agent.Tool, 0, 4)
	if cfg.ToolEnabled("search") {
		registeredTools = append(registeredTools, toolkit.NewSearch(nil))
	}
	if cfg.ToolEnabled("weather") {
		registeredTools = append(registeredTools, toolkit.NewWeather(nil))
	}
	if cfg.ToolEnabled("datetime") {
		registeredTools = append(registeredTools, toolkit.NewDateTime(nil))
	}
	if cfg.ToolEnabled("calculator") {
		registeredTools = append(registeredTools, toolkit.NewCalculator())
	}
	registry := agent.NewRegistry(registeredTools...)
	sessionDir := strings.TrimSpace(cfg.Agent.SessionDir)
	if sessionDir != "" && !filepath.IsAbs(sessionDir) {
		sessionDir = filepath.Join(filepath.Dir(configPath), sessionDir)
	}
	runner := agent.New(model, registry, agent.Options{
		SystemPrompt:       skillcatalog.AppendToPrompt(basePrompt, loadedSkills),
		ModelName:          modelName,
		Skills:             skillcatalog.Names(loadedSkills),
		MaxSteps:           cfg.Agent.MaxSteps,
		MaxHistory:         cfg.Agent.MemoryWindow,
		MaxToolResultChars: cfg.Agent.MaxToolResultChars,
		SessionDir:         sessionDir,
	})
	skillController.Bind(runner)
	modelController := modelsettings.New(runner, cfg, loadedConfig.SettingsPath)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("OpenKitty Light config=%s mode=%s model=%s tools=%s skills=%s", configPath, modelMode, modelName, strings.Join(runner.ToolNames(), ","), strings.Join(runner.SkillNames(), ","))
	if input := strings.TrimSpace(*message); input != "" {
		reply, runErr := runner.Run(ctx, "cli-once", input, nil)
		if runErr != nil {
			log.Fatal(runErr)
		}
		fmt.Println(reply)
		return
	}

	startChannels(ctx, cfg, runner)
	if runMode == "cli" {
		if err := runCLI(ctx, runner); err != nil && !errors.Is(err, context.Canceled) {
			log.Fatal(err)
		}
		return
	}
	if err := runWeb(ctx, cfg.Gateway.ListenAddr, runner, modelController, skillController, modelMode, modelName); err != nil {
		log.Fatal(err)
	}
}

func startChannels(ctx context.Context, cfg config.Config, runner *agent.Agent) {
	handle := func(ctx context.Context, sessionID, text string) (string, error) {
		return runner.Run(ctx, sessionID, text, nil)
	}
	channels := make([]channel.Channel, 0, len(cfg.Channels))
	for _, item := range cfg.Channels {
		if !item.Enabled {
			continue
		}
		switch strings.ToLower(item.Type) {
		case "feishu":
			channels = append(channels, channel.NewFeishu(item.Value("app_id"), item.Value("app_secret"), handle))
		case "qq":
			channels = append(channels, channel.NewQQ(item.Value("app_id"), item.Value("app_secret"), handle))
		}
	}
	for _, item := range channels {
		item := item
		go func() {
			if err := item.Start(ctx); err != nil && ctx.Err() == nil {
				log.Printf("[%s] stopped: %v", item.Name(), err)
			}
		}()
	}
}

func runWeb(
	ctx context.Context,
	addr string,
	runner *agent.Agent,
	modelController *modelsettings.Controller,
	skillController *skillsettings.Controller,
	mode string,
	modelName string,
) error {
	app := server.New(runner, server.Config{
		Mode:          mode,
		ModelName:     modelName,
		ModelSettings: modelController,
		SkillSettings: skillController,
	})
	listener, listenAddr, err := listenOnAvailablePort(addr)
	if err != nil {
		return err
	}
	httpServer := &http.Server{
		Addr:              listenAddr,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errorsCh := make(chan error, 1)
	webURL := displayURL(listenAddr)
	go func() {
		errorsCh <- httpServer.Serve(listener)
	}()
	log.Printf("Web UI: %s", webURL)
	if err := openBrowser(webURL); err != nil {
		log.Printf("Could not open the browser automatically: %v", err)
	}
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	case err := <-errorsCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func listenOnAvailablePort(addr string) (net.Listener, string, error) {
	host, portText, err := net.SplitHostPort(strings.TrimSpace(addr))
	if err != nil {
		return nil, "", fmt.Errorf("invalid web listen address %q: %w", addr, err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 0 || port > 65535 {
		return nil, "", fmt.Errorf("invalid web listen port %q", portText)
	}

	for candidatePort := port; candidatePort <= 65535; candidatePort++ {
		candidateAddr := net.JoinHostPort(host, strconv.Itoa(candidatePort))
		listener, listenErr := net.Listen("tcp", candidateAddr)
		if listenErr == nil {
			actualPort := listener.Addr().(*net.TCPAddr).Port
			return listener, net.JoinHostPort(host, strconv.Itoa(actualPort)), nil
		}
		if !isAddressInUse(listenErr) {
			return nil, "", fmt.Errorf("listen on %s: %w", candidateAddr, listenErr)
		}
		if candidatePort == 65535 {
			return nil, "", fmt.Errorf("listen on %s: no available port after %d: %w", addr, port, listenErr)
		}
		log.Printf("Port %d is already in use; trying %d", candidatePort, candidatePort+1)
	}

	return nil, "", fmt.Errorf("no available web port at or after %d", port)
}

func isAddressInUse(err error) bool {
	if errors.Is(err, syscall.EADDRINUSE) {
		return true
	}
	// Go's syscall.EADDRINUSE on Windows is not the WinSock error returned by
	// net.Listen. Keep the numeric check here so this file remains portable.
	return runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(10048))
}

func openBrowser(url string) error {
	var command string
	var args []string
	switch runtime.GOOS {
	case "windows":
		command = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		command = "open"
		args = []string{url}
	default:
		command = "xdg-open"
		args = []string{url}
	}

	cmd := exec.Command(command, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}

func runCLI(ctx context.Context, runner *agent.Agent) error {
	reader := bufio.NewScanner(os.Stdin)
	sessionID := "cli"
	language := "zh"
	printCLIHelp(language)
	for {
		if language == "en" {
			fmt.Print("\nyou> ")
		} else {
			fmt.Print("\n你> ")
		}
		if !reader.Scan() {
			return reader.Err()
		}
		text := strings.TrimSpace(reader.Text())
		command := strings.ToLower(text)
		switch command {
		case "":
			continue
		case "/exit", "/quit":
			return nil
		case "/new":
			if err := runner.Reset(sessionID); err != nil {
				return fmt.Errorf("clear conversation: %w", err)
			}
			fmt.Println(cliText(language, "Conversation cleared.", "已清空对话。"))
			continue
		case "/status":
			status := runner.Status()
			fmt.Printf("sessions=%d tools=%s skills=%s max_steps=%d memory_window=%d\n",
				status.Sessions, strings.Join(status.Tools, ","), strings.Join(status.Skills, ","), status.MaxSteps, status.MemoryWindow)
			continue
		case "/tools":
			fmt.Printf("tools: %s\n", strings.Join(runner.ToolNames(), ", "))
			continue
		case "/skills":
			fmt.Printf("skills: %s\n", strings.Join(runner.SkillNames(), ", "))
			continue
		case "/lang", "/lang zh", "/lang zh-cn", "/lang en":
			if command == "/lang en" || (command == "/lang" && language == "zh") {
				language = "en"
			} else {
				language = "zh"
			}
			fmt.Println(cliText(language, "CLI language: English.", "CLI 语言：中文。"))
			continue
		case "/help":
			printCLIHelp(language)
			continue
		}
		reply, err := runner.Run(ctx, sessionID, text, func(event agent.TraceEvent) {
			if event.Stage == "tool" {
				fmt.Printf("\n  [%s] %s: %s", event.Status, event.Tool, cliTraceDetail(language, event.Detail))
			}
		})
		if err != nil {
			fmt.Printf("\n%s> %v\n", cliText(language, "error", "错误"), err)
			continue
		}
		fmt.Printf("\nopenkitty-light> %s\n", reply)
	}
}

func printCLIHelp(language string) {
	if language == "en" {
		fmt.Println("OpenKitty Light CLI — /new conversation, /status runtime, /tools tools, /skills skills, /lang zh language, /exit quit.")
		return
	}
	fmt.Println("OpenKitty Light CLI — /new 新对话，/status 状态，/tools 工具，/skills 技能，/lang en 切换语言，/exit 退出。")
}

func cliText(language, english, chinese string) string {
	if language == "en" {
		return english
	}
	return chinese
}

func cliTraceDetail(language, detail string) string {
	if language != "en" {
		return detail
	}
	switch detail {
	case "调用中":
		return "running"
	case "查询完成":
		return "completed"
	case "查询完成，结果已截断":
		return "completed; result truncated"
	default:
		return detail
	}
}

func displayURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://" + addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, port)
}
