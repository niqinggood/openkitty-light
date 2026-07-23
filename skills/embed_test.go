package skills

import (
	"strings"
	"testing"
)

func TestLoadAndAppendBuiltInSkills(t *testing.T) {
	definitions, err := Load([]string{"investment-advisor", "daily-assistant", "DAILY-ASSISTANT"})
	if err != nil {
		t.Fatal(err)
	}
	if len(definitions) != 2 || definitions[0].Name != "daily-assistant" || definitions[1].Name != "investment-advisor" {
		t.Fatalf("definitions = %#v", definitions)
	}
	prompt := AppendToPrompt("base", definitions)
	if !strings.Contains(prompt, "# Enabled skills") || !strings.Contains(prompt, "Use `calculator`") ||
		!strings.Contains(prompt, "cannot guarantee returns") || !strings.Contains(prompt, "Never ask for account numbers") {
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
