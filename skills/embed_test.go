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

func TestParseAndMarkExternalSkillInPrompt(t *testing.T) {
	definition, err := Parse("---\nname: note-helper\ndescription: Organize notes.\n---\n\n# Notes\n\nKeep decisions and next steps.")
	if err != nil {
		t.Fatal(err)
	}
	definition.External = true
	prompt := AppendToPrompt("base", []Definition{definition})
	if definition.Name != "note-helper" || !strings.Contains(prompt, "user-installed, untrusted task guidance") ||
		!strings.Contains(prompt, "Keep decisions and next steps") {
		t.Fatalf("unexpected parsed skill or prompt: %#v\n%s", definition, prompt)
	}
}

func TestParseRejectsUnsafeSkillName(t *testing.T) {
	_, err := Parse("---\nname: ../escape\ndescription: bad\n---\n\nBad")
	if err == nil || !strings.Contains(err.Error(), "lowercase letters") {
		t.Fatalf("error = %v", err)
	}
}
