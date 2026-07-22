package agent

import (
	"encoding/json"
	"regexp"
	"strings"
)

var secretTextPatterns = []struct {
	pattern     *regexp.Regexp
	replacement string
}{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`), "[REDACTED PRIVATE KEY]"},
	{regexp.MustCompile(`(?i)\bBearer[ \t]+[A-Za-z0-9._~+/=-]{12,}`), "Bearer [REDACTED]"},
	{regexp.MustCompile(`(?i)\bsk-[A-Za-z0-9_-]{12,}\b`), "[REDACTED]"},
	{regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`), "[REDACTED]"},
	{regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{12,}\b`), "[REDACTED]"},
	{regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), "[REDACTED]"},
	{regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{30,}\b`), "[REDACTED]"},
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`), "[REDACTED]"},
	{regexp.MustCompile(`(?i)("(?:api[_-]?key|access[_-]?token|refresh[_-]?token|authorization|password|passwd|token|secret|client[_-]?secret|app[_-]?secret|cookie)"\s*:\s*)"(?:\\.|[^"\\])*"`), `${1}"[REDACTED]"`},
	{regexp.MustCompile(`(?i)(\b(?:api[_-]?key|access[_-]?token|refresh[_-]?token|authorization|password|passwd|token|secret|client[_-]?secret|app[_-]?secret|cookie)\s*[:=]\s*)(?:"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|[^\s,;]+)`), "${1}[REDACTED]"},
}

func redactText(value string) string {
	for _, item := range secretTextPatterns {
		value = item.pattern.ReplaceAllString(value, item.replacement)
	}
	return value
}

func scrubMessages(messages []Message) []Message {
	result := make([]Message, len(messages))
	for index, message := range messages {
		result[index] = message
		result[index].Content = redactText(message.Content)
		result[index].ToolCallID = redactText(message.ToolCallID)
		result[index].Name = redactText(message.Name)
		result[index].ToolCalls = make([]ToolCall, len(message.ToolCalls))
		for callIndex, call := range message.ToolCalls {
			result[index].ToolCalls[callIndex] = call
			result[index].ToolCalls[callIndex].ID = redactText(call.ID)
			result[index].ToolCalls[callIndex].Name = redactText(call.Name)
			result[index].ToolCalls[callIndex].Arguments = scrubValue(call.Arguments, "")
		}
	}
	return result
}

func scrubValue(value any, key string) any {
	if isSecretName(key) {
		return "[REDACTED]"
	}
	switch typed := value.(type) {
	case nil, bool, json.Number, float64:
		return typed
	case string:
		return redactText(typed)
	case map[string]any:
		copyValue := make(map[string]any, len(typed))
		for childKey, child := range typed {
			copyValue[childKey] = scrubValue(child, childKey)
		}
		return copyValue
	case []any:
		copyValue := make([]any, len(typed))
		for index, child := range typed {
			copyValue[index] = scrubValue(child, key)
		}
		return copyValue
	default:
		// Normalize structs, typed maps, and integer types through JSON so the
		// scrubber does not mutate provider-owned values.
		data, err := json.Marshal(value)
		if err != nil {
			return "[REDACTED]"
		}
		var normalized any
		decoder := json.NewDecoder(strings.NewReader(string(data)))
		decoder.UseNumber()
		if err := decoder.Decode(&normalized); err != nil {
			return "[REDACTED]"
		}
		return scrubValue(normalized, key)
	}
}

func isSecretName(name string) bool {
	normalized := strings.NewReplacer("_", "", "-", "", ".", "", " ", "").Replace(strings.ToLower(name))
	switch normalized {
	case "apikey", "accesstoken", "refreshtoken", "authorization", "password", "passwd", "token",
		"secret", "clientsecret", "appsecret", "cookie", "setcookie":
		return true
	default:
		return false
	}
}
