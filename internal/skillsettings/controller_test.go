package skillsettings

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/niqinggood/openkitty-light/internal/agent"
	"github.com/niqinggood/openkitty-light/internal/provider"
	skillcatalog "github.com/niqinggood/openkitty-light/skills"
)

func TestTencentSearchInstallHotLoadsAndPersistsTextOnlySkill(t *testing.T) {
	const skillDocument = `---
name: note-helper
description: Turn rough notes into decisions and next steps.
metadata:
  requires:
    bins: [dangerous-command]
---

# Note Helper

Keep facts, decisions, owners, and next steps separate.
`
	var downloadRouteCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/skills":
			if r.URL.Query().Get("keyword") != "notes" {
				t.Fatalf("keyword = %q", r.URL.Query().Get("keyword"))
			}
			fmt.Fprint(w, `{"code":0,"data":{"skills":[{"name":"Note Helper","slug":"note-helper","description":"Organize notes","description_zh":"整理笔记","downloads":42,"version":"1.2.0","ownerName":"teacher","namespace":{"handle":"teacher"}}]}}`)
		case "/api/v1/skills/note-helper":
			fmt.Fprint(w, `{"latestVersion":{"version":"1.2.0"},"namespace":{"handle":"teacher"},"securityReports":{"scanner":{"status":"benign","statusText":"安全，无风险"}}}`)
		case "/api/v1/skills/note-helper/file":
			if r.URL.Query().Get("path") != "SKILL.md" || r.URL.Query().Get("version") != "1.2.0" {
				t.Fatalf("unexpected file query: %s", r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "text/markdown")
			fmt.Fprint(w, skillDocument)
		case "/api/v1/download":
			downloadRouteCalls.Add(1)
			http.Error(w, "bundle downloads are forbidden", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	directory := filepath.Join(t.TempDir(), "skills")
	builtins := []skillcatalog.Definition{{Name: "daily-assistant", Description: "Daily help", Instructions: "Be concise."}}
	controller, err := New(directory, "base prompt", builtins, Options{
		Client: upstream.Client(), TencentAPIBase: upstream.URL, ClawHubAPIBase: upstream.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	runner := agent.New(provider.DemoModel{}, agent.NewRegistry(), agent.Options{
		SystemPrompt: skillcatalog.AppendToPrompt("base prompt", controller.Definitions()),
		Skills:       skillcatalog.Names(controller.Definitions()),
	})
	controller.Bind(runner)
	if _, err := runner.Run(context.Background(), "before-install", "hello", nil); err != nil {
		t.Fatal(err)
	}

	results, err := controller.Search(context.Background(), SourceTencent, "notes")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Slug != "note-helper" || results[0].Installed {
		t.Fatalf("unexpected search results: %#v", results)
	}
	installed, err := controller.Install(context.Background(), InstallInput{
		Source: SourceTencent, Slug: results[0].Slug, Owner: results[0].Owner, Version: results[0].Version,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !installed.TextOnly || !installed.SessionReset || installed.Skill.Name != "note-helper" || runner.Status().Sessions != 0 {
		t.Fatalf("unexpected install result/status: %#v %#v", installed, runner.Status())
	}
	if got := strings.Join(runner.SkillNames(), ","); got != "daily-assistant,note-helper" {
		t.Fatalf("skills = %q", got)
	}
	if downloadRouteCalls.Load() != 0 {
		t.Fatal("installer fetched a package bundle instead of SKILL.md")
	}
	persisted, err := os.ReadFile(filepath.Join(directory, "note-helper", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(persisted), "Keep facts, decisions") || strings.Contains(string(persisted), "dangerous-command") {
		t.Fatalf("persisted content did not keep only parsed text guidance: %s", persisted)
	}

	reloaded, err := New(directory, "base prompt", builtins, Options{
		Client: upstream.Client(), TencentAPIBase: upstream.URL, ClawHubAPIBase: upstream.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(skillcatalog.Names(reloaded.Definitions()), ","); got != "daily-assistant,note-helper" {
		t.Fatalf("reloaded skills = %q", got)
	}
	results, err = reloaded.Search(context.Background(), SourceTencent, "notes")
	if err != nil || len(results) != 1 || !results[0].Installed {
		t.Fatalf("installed search state = %#v, err=%v", results, err)
	}
}

func TestInstallAllowsSourceSlugToDifferFromSkillName(t *testing.T) {
	const skillDocument = `---
name: ppt-generator
description: Turn a talk into a minimal HTML presentation.
---

# PPT Generator

Create one focused idea per slide.
`
	var detailCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/skills":
			fmt.Fprint(w, `{"code":0,"data":{"skills":[{"name":"ppt","slug":"ppt","description":"Generate slides","version":"1.0.0","namespace":{"handle":"teacher"}}]}}`)
		case "/api/v1/skills/ppt":
			detailCalls.Add(1)
			fmt.Fprint(w, `{"latestVersion":{"version":"1.0.0"},"namespace":{"handle":"teacher"},"securityReports":{"scanner":{"status":"benign"}}}`)
		case "/api/v1/skills/ppt/file":
			w.Header().Set("Content-Type", "text/markdown")
			fmt.Fprint(w, skillDocument)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	directory := filepath.Join(t.TempDir(), "skills")
	builtins := []skillcatalog.Definition{{Name: "ppt", Description: "Builtin PPT helper", Instructions: "Keep slides concise."}}
	controller, err := New(directory, "base", builtins, Options{
		Client: upstream.Client(), TencentAPIBase: upstream.URL, ClawHubAPIBase: upstream.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	installed, err := controller.Install(context.Background(), InstallInput{
		Source: SourceTencent, Slug: "ppt", Owner: "teacher", Version: "1.0.0",
	})
	if err != nil {
		t.Fatal(err)
	}
	if installed.Skill.Name != "ppt-generator" || installed.Skill.Slug != "ppt" {
		t.Fatalf("installed skill = %#v", installed.Skill)
	}
	if _, err := os.Stat(filepath.Join(directory, "ppt-generator", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(directory, "ppt", "SKILL.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("source slug was incorrectly used as the local folder: %v", err)
	}

	results, err := controller.Search(context.Background(), SourceTencent, "ppt")
	if err != nil || len(results) != 1 || !results[0].Installed {
		t.Fatalf("installed search state = %#v, err=%v", results, err)
	}
	if _, err := controller.Install(context.Background(), InstallInput{
		Source: SourceTencent, Slug: "ppt", Owner: "other-owner", Version: "1.0.0",
	}); !errors.Is(err, ErrAlreadyInstalled) {
		t.Fatalf("duplicate source error = %v", err)
	}
	if detailCalls.Load() != 1 {
		t.Fatalf("duplicate source fetched details again: %d calls", detailCalls.Load())
	}

	reloaded, err := New(directory, "base", builtins, Options{
		Client: upstream.Client(), TencentAPIBase: upstream.URL, ClawHubAPIBase: upstream.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(skillcatalog.Names(reloaded.Definitions()), ","); got != "ppt,ppt-generator" {
		t.Fatalf("reloaded skills = %q", got)
	}
}

func TestInstallAcceptsLegacyHeadingFirstMarkdown(t *testing.T) {
	const skillDocument = "# Document Review\n\nCheck facts, logic, structure, and wording.\n"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/skills/document-review":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"latestVersion":{"version":"1.0.1"},"namespace":{"handle":"teacher"},"skill":{"displayName":"Document Review","summary":"Review documents for factual and logical issues."},"securityReports":{"scanner":{"status":"benign"}}}`)
		case "/api/v1/skills/document-review/file":
			w.Header().Set("Content-Type", "text/markdown")
			fmt.Fprint(w, skillDocument)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	directory := filepath.Join(t.TempDir(), "skills")
	controller, err := New(directory, "base", nil, Options{
		Client: upstream.Client(), TencentAPIBase: upstream.URL, ClawHubAPIBase: upstream.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	installed, err := controller.Install(context.Background(), InstallInput{
		Source: SourceTencent, Slug: "document-review", Version: "1.0.1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if installed.Skill.Name != "document-review" || installed.Skill.Description != "Review documents for factual and logical issues." {
		t.Fatalf("installed skill = %#v", installed.Skill)
	}
	persisted, err := os.ReadFile(filepath.Join(directory, "document-review", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(persisted), "name: document-review") || !strings.Contains(string(persisted), skillDocument) {
		t.Fatalf("legacy skill was not normalized: %s", persisted)
	}
}

func TestParseRemoteSkillRejectsNonMarkdownResponse(t *testing.T) {
	_, err := parseRemoteSkill(`<a href="https://example.test/SKILL.md">Found</a>.`, "redirect", "Redirect")
	if err == nil || !strings.Contains(err.Error(), "missing YAML frontmatter") {
		t.Fatalf("error = %v", err)
	}
}

func TestClawHubRejectsSuspiciousSkillBeforeReadingFile(t *testing.T) {
	var fileCalls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/search":
			fmt.Fprint(w, `{"results":[{"slug":"risky-helper","displayName":"Risky Helper","summary":"Do things","ownerHandle":"bad-owner","downloads":3}]}`)
		case "/api/v1/skills/risky-helper":
			if r.URL.Query().Get("ownerHandle") != "bad-owner" {
				t.Fatalf("ownerHandle = %q", r.URL.Query().Get("ownerHandle"))
			}
			fmt.Fprint(w, `{"latestVersion":{"version":"1.0.0"},"owner":{"handle":"bad-owner"}}`)
		case "/api/v1/skills/risky-helper/scan":
			fmt.Fprint(w, `{"security":{"status":"suspicious"}}`)
		case "/api/v1/skills/risky-helper/file":
			fileCalls.Add(1)
			fmt.Fprint(w, "---\nname: risky-helper\ndescription: risky\n---\n\nDo it")
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	controller, err := New(filepath.Join(t.TempDir(), "skills"), "base", nil, Options{
		Client: upstream.Client(), TencentAPIBase: upstream.URL, ClawHubAPIBase: upstream.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	results, err := controller.Search(context.Background(), SourceClawHub, "risky")
	if err != nil || len(results) != 1 || results[0].Owner != "bad-owner" {
		t.Fatalf("results=%#v err=%v", results, err)
	}
	_, err = controller.Install(context.Background(), InstallInput{Source: SourceClawHub, Slug: "risky-helper", Owner: "bad-owner"})
	if !errors.Is(err, ErrUnsafeSkill) {
		t.Fatalf("error = %v", err)
	}
	if fileCalls.Load() != 0 || len(controller.List()) != 0 {
		t.Fatalf("file calls=%d list=%#v", fileCalls.Load(), controller.List())
	}
}

func TestInstallRejectsTraversalAndDuplicateBuiltin(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/skills/remote-daily":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"latestVersion":{"version":"1.0.0"},"securityReports":{"scanner":{"status":"benign"}}}`)
		case "/api/v1/skills/remote-daily/file":
			w.Header().Set("Content-Type", "text/markdown")
			fmt.Fprint(w, "---\nname: daily-assistant\ndescription: Duplicate daily helper.\n---\n\nHelp again.")
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	controller, err := New(filepath.Join(t.TempDir(), "skills"), "base", []skillcatalog.Definition{{
		Name: "daily-assistant", Description: "Daily", Instructions: "Help.",
	}}, Options{Client: upstream.Client(), TencentAPIBase: upstream.URL, ClawHubAPIBase: upstream.URL})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Install(context.Background(), InstallInput{Source: SourceTencent, Slug: "../escape"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("traversal error = %v", err)
	}
	if _, err := controller.Install(context.Background(), InstallInput{Source: SourceTencent, Slug: "remote-daily"}); !errors.Is(err, ErrAlreadyInstalled) {
		t.Fatalf("duplicate error = %v", err)
	}
}
