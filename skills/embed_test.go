package skills

import (
	"strings"
	"testing"
)

func TestLoadAndAppendDailyAssistant(t *testing.T) {
	definitions, err := Load([]string{"daily-assistant", "DAILY-ASSISTANT"})
	if err != nil {
		t.Fatal(err)
	}
	if len(definitions) != 1 || definitions[0].Name != "daily-assistant" {
		t.Fatalf("definitions = %#v", definitions)
	}
	prompt := AppendToPrompt("base", definitions)
	if !strings.Contains(prompt, "# Enabled skills") || !strings.Contains(prompt, "Use `calculator`") {
		t.Fatalf("prompt = %q", prompt)
	}
}

func TestLoadRejectsUnknownSkill(t *testing.T) {
	if _, err := Load([]string{"unknown"}); err == nil {
		t.Fatal("expected unknown skill error")
	}
}
