package agent

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"unicode"
)

// Registry owns the small set of tools available to the model.
type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

func NewRegistry(tools ...Tool) *Registry {
	r := &Registry{tools: make(map[string]Tool)}
	for _, tool := range tools {
		r.Register(tool)
	}
	return r
}

func (r *Registry) Register(tool Tool) {
	if tool == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[tool.Spec().Name] = tool
}

func (r *Registry) Specs() []ToolSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	specs := make([]ToolSpec, 0, len(r.tools))
	for _, tool := range r.tools {
		specs = append(specs, tool.Spec())
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].Name < specs[j].Name })
	return specs
}

func (r *Registry) Names() []string {
	specs := r.Specs()
	names := make([]string, len(specs))
	for i, spec := range specs {
		names[i] = spec.Name
	}
	return names
}

func (r *Registry) Run(ctx context.Context, call ToolCall) (string, error) {
	if strings.TrimSpace(call.Name) == "" {
		return "", fmt.Errorf("tool name is empty")
	}
	r.mu.RLock()
	tool, ok := r.tools[call.Name]
	r.mu.RUnlock()
	if !ok {
		message := fmt.Sprintf("unknown tool %q", call.Name)
		if suggestion := r.suggestName(call.Name); suggestion != "" {
			message += fmt.Sprintf("; did you mean %q? tool names must match exactly", suggestion)
		}
		available := r.Names()
		if len(available) > 0 {
			message += "; available tools: " + strings.Join(available, ", ")
		}
		return "", fmt.Errorf("%s", message)
	}

	arguments := call.Arguments
	if arguments == nil {
		arguments = map[string]any{}
	}
	params, ok := arguments.(map[string]any)
	if !ok {
		return "", fmt.Errorf("tool %q arguments must be a JSON object, got %T", call.Name, arguments)
	}
	return tool.Run(ctx, params)
}

func (r *Registry) suggestName(name string) string {
	wanted := toolLookupKey(name)
	if wanted == "" {
		return ""
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	match := ""
	for registered := range r.tools {
		if toolLookupKey(registered) != wanted {
			continue
		}
		if match != "" {
			return ""
		}
		match = registered
	}
	return match
}

func toolLookupKey(name string) string {
	var value strings.Builder
	for _, char := range strings.ToLower(name) {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			value.WriteRune(char)
		}
	}
	return value.String()
}
