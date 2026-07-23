package server

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/niqinggood/openkitty-light/internal/agent"
	"github.com/niqinggood/openkitty-light/internal/modelsettings"
	"github.com/niqinggood/openkitty-light/internal/skillsettings"
)

//go:embed static/*
var staticFiles embed.FS

type Config struct {
	Mode          string
	ModelName     string
	ModelSettings *modelsettings.Controller
	SkillSettings *skillsettings.Controller
}

type Server struct {
	agent  *agent.Agent
	config Config
}

func New(runner *agent.Agent, config Config) *Server {
	return &Server{agent: runner, config: config}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/chat", s.handleChat)
	mux.HandleFunc("/api/chat/sync", s.handleChatSync)
	mux.HandleFunc("/api/session", s.handleSession)
	mux.HandleFunc("/api/reset", s.handleReset)
	mux.HandleFunc("/api/model-settings", s.handleModelSettings)
	mux.HandleFunc("/api/model-settings/test", s.handleModelSettingsTest)
	mux.HandleFunc("/api/skills", s.handleSkills)
	mux.HandleFunc("/api/skills/search", s.handleSkillSearch)
	mux.HandleFunc("/api/skills/install", s.handleSkillInstall)
	assets, _ := fs.Sub(staticFiles, "static")
	mux.Handle("/", http.FileServer(http.FS(assets)))
	return securityHeaders(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if s.agent == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "agent is not ready"})
		return
	}
	status := s.agent.Status()
	mode := s.config.Mode
	modelName := s.config.ModelName
	if s.config.ModelSettings != nil {
		mode, modelName = s.config.ModelSettings.ModeAndModel()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"mode":   mode,
		"model":  modelName,
		"tools":  status.Tools,
		"skills": status.Skills,
		"agent":  status,
	})
}

type chatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

type streamEvent struct {
	Type      string            `json:"type"`
	SessionID string            `json:"session_id,omitempty"`
	Trace     *agent.TraceEvent `json:"trace,omitempty"`
	Reply     string            `json:"reply,omitempty"`
	Error     string            `json:"error,omitempty"`
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	if s.agent == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "agent is not ready"})
		return
	}

	request, ok := readChatRequest(w, r)
	if !ok {
		return
	}

	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	encoder := json.NewEncoder(w)
	flusher, _ := w.(http.Flusher)
	send := func(event streamEvent) {
		_ = encoder.Encode(event)
		if flusher != nil {
			flusher.Flush()
		}
	}
	send(streamEvent{Type: "session", SessionID: request.SessionID})

	reply, err := s.agent.Run(r.Context(), request.SessionID, request.Message, func(event agent.TraceEvent) {
		eventCopy := event
		send(streamEvent{Type: "trace", Trace: &eventCopy})
	})
	if err != nil {
		send(streamEvent{Type: "error", Error: err.Error()})
		return
	}
	send(streamEvent{Type: "reply", Reply: reply})
}

func (s *Server) handleChatSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	if s.agent == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "agent is not ready"})
		return
	}
	request, ok := readChatRequest(w, r)
	if !ok {
		return
	}

	traces := make([]agent.TraceEvent, 0, 8)
	reply, err := s.agent.Run(r.Context(), request.SessionID, request.Message, func(event agent.TraceEvent) {
		traces = append(traces, event)
	})
	w.Header().Set("Cache-Control", "no-store")
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"error":      err.Error(),
			"session_id": request.SessionID,
			"trace":      traces,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"session_id": request.SessionID,
		"reply":      reply,
		"trace":      traces,
	})
}

func readChatRequest(w http.ResponseWriter, r *http.Request) (chatRequest, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var request chatRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request"})
		return chatRequest{}, false
	}
	request.Message = strings.TrimSpace(request.Message)
	if request.Message == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "message is required"})
		return chatRequest{}, false
	}
	if len([]rune(request.Message)) > 4000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "message is too long (max 4000 characters)"})
		return chatRequest{}, false
	}
	request.SessionID = strings.TrimSpace(request.SessionID)
	if request.SessionID == "" {
		request.SessionID = newSessionID()
	}
	if len([]rune(request.SessionID)) > 256 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "session_id is too long (max 256 characters)"})
		return chatRequest{}, false
	}
	return request, true
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	if s.agent == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "agent is not ready"})
		return
	}
	sessionID := strings.TrimSpace(r.URL.Query().Get("session_id"))
	if sessionID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "session_id is required"})
		return
	}
	if len([]rune(sessionID)) > 256 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "session_id is too long (max 256 characters)"})
		return
	}
	history, err := s.agent.History(sessionID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"session_id": sessionID,
		"messages":   history,
	})
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	if s.agent == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "agent is not ready"})
		return
	}
	var request struct {
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request"})
		return
	}
	request.SessionID = strings.TrimSpace(request.SessionID)
	if len([]rune(request.SessionID)) > 256 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "session_id is too long (max 256 characters)"})
		return
	}
	if request.SessionID != "" {
		if err := s.agent.Reset(request.SessionID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleModelSettings(w http.ResponseWriter, r *http.Request) {
	if s.config.ModelSettings == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "model settings are not available"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{
			"current": s.config.ModelSettings.Current(),
			"presets": modelsettings.Presets(),
		})
	case http.MethodPut:
		if !sameOrigin(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin settings changes are not allowed"})
			return
		}
		input, ok := readModelSettingsInput(w, r)
		if !ok {
			return
		}
		current, err := s.config.ModelSettings.Apply(r.Context(), input)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":            true,
			"current":       current,
			"session_reset": true,
		})
	default:
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodPut)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handleModelSettingsTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	if s.config.ModelSettings == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "model settings are not available"})
		return
	}
	if !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin settings changes are not allowed"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	input, ok := readModelSettingsInput(w, r)
	if !ok {
		return
	}
	if err := s.config.ModelSettings.Test(r.Context(), input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSkills(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	if s.config.SkillSettings == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "skill settings are not available"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"skills":  s.config.SkillSettings.List(),
		"sources": s.config.SkillSettings.Sources(),
		"policy": map[string]any{
			"text_only":        true,
			"executes_scripts": false,
			"max_installed":    32,
		},
	})
}

func (s *Server) handleSkillSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	if s.config.SkillSettings == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "skill settings are not available"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	results, err := s.config.SkillSettings.Search(r.Context(), r.URL.Query().Get("source"), r.URL.Query().Get("q"))
	if err != nil {
		writeSkillError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

func (s *Server) handleSkillInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	if s.config.SkillSettings == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "skill settings are not available"})
		return
	}
	if !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-origin skill installation is not allowed"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input skillsettings.InstallInput
	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid skill installation request"})
		return
	}
	result, err := s.config.SkillSettings.Install(r.Context(), input)
	if err != nil {
		writeSkillError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, result)
}

func writeSkillError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, skillsettings.ErrInvalidInput):
		status = http.StatusBadRequest
	case errors.Is(err, skillsettings.ErrAlreadyInstalled):
		status = http.StatusConflict
	case errors.Is(err, skillsettings.ErrUnsafeSkill):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, skillsettings.ErrUpstream):
		status = http.StatusBadGateway
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func readModelSettingsInput(w http.ResponseWriter, r *http.Request) (modelsettings.Input, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input modelsettings.Input
	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid model settings"})
		return modelsettings.Input{}, false
	}
	return input, true
}

func sameOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	return err == nil && strings.EqualFold(parsed.Host, r.Host) && (parsed.Scheme == "http" || parsed.Scheme == "https")
}

func newSessionID() string {
	var value [12]byte
	if _, err := rand.Read(value[:]); err == nil {
		return hex.EncodeToString(value[:])
	}
	return time.Now().UTC().Format("20060102150405.000000000")
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func methodNotAllowed(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}
