// Package skillsettings manages user-installed, text-only SKILL.md modules.
// It deliberately does not download or execute scripts, binaries, or package
// installers from third-party skill registries.
package skillsettings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/niqinggood/openkitty-light/internal/agent"
	skillcatalog "github.com/niqinggood/openkitty-light/skills"
)

const (
	SourceTencent = "tencent"
	SourceClawHub = "clawhub"

	defaultTencentAPI  = "https://api.skillhub.cn"
	defaultClawHubAPI  = "https://clawhub.ai"
	maxSkillBytes      = 128 << 10
	maxCatalogBytes    = 2 << 20
	maxInstalledSkills = 32
)

var (
	ErrInvalidInput     = errors.New("invalid skill request")
	ErrAlreadyInstalled = errors.New("skill is already installed")
	ErrUnsafeSkill      = errors.New("skill was flagged by its source")
	ErrUpstream         = errors.New("skill source request failed")

	validSlug    = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,62}[a-z0-9])?$`)
	validOwner   = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9_-]{0,62}[A-Za-z0-9])?$`)
	validVersion = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+\-]{0,63}$`)
)

type SourceInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Homepage    string `json:"homepage"`
	Recommended bool   `json:"recommended"`
}

type SkillInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Source      string `json:"source"`
	Slug        string `json:"slug,omitempty"`
	Owner       string `json:"owner,omitempty"`
	Version     string `json:"version,omitempty"`
	URL         string `json:"url,omitempty"`
	Builtin     bool   `json:"builtin"`
	InstalledAt string `json:"installed_at,omitempty"`
}

type SearchResult struct {
	Source    string `json:"source"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Summary   string `json:"summary"`
	SummaryZH string `json:"summary_zh,omitempty"`
	Owner     string `json:"owner,omitempty"`
	Version   string `json:"version,omitempty"`
	URL       string `json:"url"`
	Downloads int64  `json:"downloads,omitempty"`
	Verified  bool   `json:"verified,omitempty"`
	Installed bool   `json:"installed"`
}

type InstallInput struct {
	Source  string `json:"source"`
	Slug    string `json:"slug"`
	Owner   string `json:"owner,omitempty"`
	Version string `json:"version,omitempty"`
}

type InstallResult struct {
	Skill        SkillInfo `json:"skill"`
	SessionReset bool      `json:"session_reset"`
	TextOnly     bool      `json:"text_only"`
}

type Options struct {
	Client         *http.Client
	TencentAPIBase string
	ClawHubAPIBase string
}

type origin struct {
	Source      string    `json:"source"`
	Slug        string    `json:"slug"`
	Owner       string    `json:"owner,omitempty"`
	Version     string    `json:"version,omitempty"`
	URL         string    `json:"url,omitempty"`
	InstalledAt time.Time `json:"installed_at"`
}

type installedRecord struct {
	Definition skillcatalog.Definition
	Origin     origin
}

type Controller struct {
	mu          sync.RWMutex
	installMu   sync.Mutex
	runner      *agent.Agent
	directory   string
	basePrompt  string
	builtins    []skillcatalog.Definition
	installed   []installedRecord
	definitions []skillcatalog.Definition
	client      *http.Client
	tencentAPI  string
	clawHubAPI  string
}

func New(directory, basePrompt string, builtins []skillcatalog.Definition, options ...Options) (*Controller, error) {
	directory = strings.TrimSpace(directory)
	basePrompt = strings.TrimSpace(basePrompt)
	if directory == "" || basePrompt == "" {
		return nil, fmt.Errorf("%w: skill directory and base prompt are required", ErrInvalidInput)
	}
	option := Options{}
	if len(options) > 0 {
		option = options[0]
	}
	if option.Client == nil {
		option.Client = secureHTTPClient()
	}
	if strings.TrimSpace(option.TencentAPIBase) == "" {
		option.TencentAPIBase = defaultTencentAPI
	}
	if strings.TrimSpace(option.ClawHubAPIBase) == "" {
		option.ClawHubAPIBase = defaultClawHubAPI
	}
	loaded, err := loadInstalled(directory)
	if err != nil {
		return nil, err
	}
	c := &Controller{
		directory:  filepath.Clean(directory),
		basePrompt: basePrompt,
		builtins:   append([]skillcatalog.Definition(nil), builtins...),
		installed:  loaded,
		client:     option.Client,
		tencentAPI: strings.TrimRight(option.TencentAPIBase, "/"),
		clawHubAPI: strings.TrimRight(option.ClawHubAPIBase, "/"),
	}
	definitions, err := mergeDefinitions(c.builtins, c.installed)
	if err != nil {
		return nil, err
	}
	c.definitions = definitions
	return c, nil
}

func (c *Controller) Bind(runner *agent.Agent) {
	c.mu.Lock()
	c.runner = runner
	c.mu.Unlock()
}

func (c *Controller) Definitions() []skillcatalog.Definition {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]skillcatalog.Definition(nil), c.definitions...)
}

func (c *Controller) Sources() []SourceInfo {
	return []SourceInfo{
		{ID: SourceTencent, Name: "Tencent SkillHub", Homepage: "https://skillhub.cn", Recommended: true},
		{ID: SourceClawHub, Name: "ClawHub", Homepage: "https://clawhub.ai"},
	}
}

func (c *Controller) List() []SkillInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	items := make([]SkillInfo, 0, len(c.builtins)+len(c.installed))
	for _, definition := range c.builtins {
		items = append(items, SkillInfo{
			Name: definition.Name, Description: definition.Description,
			Source: "builtin", Slug: definition.Name, Builtin: true,
		})
	}
	for _, record := range c.installed {
		items = append(items, infoForRecord(record))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items
}

func (c *Controller) Search(ctx context.Context, source, query string) ([]SearchResult, error) {
	source = normalizeSource(source)
	query = strings.TrimSpace(query)
	if !knownSource(source) || query == "" || len([]rune(query)) > 100 {
		return nil, fmt.Errorf("%w: choose a source and enter 1-100 search characters", ErrInvalidInput)
	}
	requestCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	var (
		results []SearchResult
		err     error
	)
	if source == SourceTencent {
		results, err = c.searchTencent(requestCtx, query)
	} else {
		results, err = c.searchClawHub(requestCtx, query)
	}
	if err != nil {
		return nil, err
	}
	c.mu.RLock()
	for index := range results {
		results[index].Installed = c.matchesInstalled(results[index])
	}
	c.mu.RUnlock()
	return results, nil
}

func (c *Controller) Install(ctx context.Context, input InstallInput) (InstallResult, error) {
	input.Source = normalizeSource(input.Source)
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	input.Owner = strings.TrimPrefix(strings.TrimSpace(input.Owner), "@")
	input.Version = strings.TrimSpace(input.Version)
	if !knownSource(input.Source) || !validSlug.MatchString(input.Slug) {
		return InstallResult{}, fmt.Errorf("%w: source or slug is invalid", ErrInvalidInput)
	}
	if input.Source == SourceClawHub && !validOwner.MatchString(input.Owner) {
		return InstallResult{}, fmt.Errorf("%w: ClawHub owner is required", ErrInvalidInput)
	}
	if input.Version != "" && !validVersion.MatchString(input.Version) {
		return InstallResult{}, fmt.Errorf("%w: version is invalid", ErrInvalidInput)
	}

	c.installMu.Lock()
	defer c.installMu.Unlock()
	if c.hasOrigin(input.Source, input.Slug, input.Owner) {
		return InstallResult{}, fmt.Errorf("%w: %s", ErrAlreadyInstalled, input.Slug)
	}

	requestCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	definition, skillOrigin, err := c.fetchSkill(requestCtx, input)
	if err != nil {
		return InstallResult{}, err
	}
	if c.hasOrigin(skillOrigin.Source, skillOrigin.Slug, skillOrigin.Owner) {
		return InstallResult{}, fmt.Errorf("%w: %s", ErrAlreadyInstalled, input.Slug)
	}
	if c.hasName(definition.Name) {
		return InstallResult{}, fmt.Errorf("%w: local skill name %s", ErrAlreadyInstalled, definition.Name)
	}
	if len([]rune(definition.Description)) > 2000 {
		return InstallResult{}, fmt.Errorf("%w: skill description is too long", ErrInvalidInput)
	}
	definition.External = true
	definition.Source = input.Source
	record := installedRecord{Definition: definition, Origin: skillOrigin}

	if err := persistRecord(c.directory, record); err != nil {
		return InstallResult{}, fmt.Errorf("save installed skill: %w", err)
	}

	c.mu.RLock()
	candidate := append([]installedRecord(nil), c.installed...)
	runner := c.runner
	c.mu.RUnlock()
	candidate = append(candidate, record)
	definitions, err := mergeDefinitions(c.builtins, candidate)
	if err == nil && runner != nil {
		err = runner.SetSkills(skillcatalog.AppendToPrompt(c.basePrompt, definitions), skillcatalog.Names(definitions))
	}
	if err != nil {
		removePersistedRecord(c.directory, definition.Name)
		return InstallResult{}, fmt.Errorf("activate installed skill: %w", err)
	}

	c.mu.Lock()
	c.installed = candidate
	c.definitions = definitions
	c.mu.Unlock()
	return InstallResult{Skill: infoForRecord(record), SessionReset: runner != nil, TextOnly: true}, nil
}

func (c *Controller) fetchSkill(ctx context.Context, input InstallInput) (skillcatalog.Definition, origin, error) {
	if input.Source == SourceTencent {
		return c.fetchTencentSkill(ctx, input)
	}
	return c.fetchClawHubSkill(ctx, input)
}

func (c *Controller) searchTencent(ctx context.Context, query string) ([]SearchResult, error) {
	values := url.Values{"page": {"1"}, "pageSize": {"12"}, "keyword": {query}}
	var payload struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Skills []struct {
				Name          string `json:"name"`
				Slug          string `json:"slug"`
				Description   string `json:"description"`
				DescriptionZH string `json:"description_zh"`
				Downloads     int64  `json:"downloads"`
				Version       string `json:"version"`
				Verified      bool   `json:"verified"`
				OwnerName     string `json:"ownerName"`
				UpstreamURL   string `json:"upstream_url"`
				Namespace     struct {
					Handle string `json:"handle"`
				} `json:"namespace"`
			} `json:"skills"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, c.tencentAPI+"/api/skills?"+values.Encode(), &payload); err != nil {
		return nil, err
	}
	if payload.Code != 0 {
		return nil, fmt.Errorf("%w: Tencent SkillHub: %s", ErrUpstream, strings.TrimSpace(payload.Message))
	}
	results := make([]SearchResult, 0, len(payload.Data.Skills))
	for _, item := range payload.Data.Skills {
		slug := strings.ToLower(strings.TrimSpace(item.Slug))
		if !validSlug.MatchString(slug) {
			continue
		}
		owner := strings.TrimSpace(item.Namespace.Handle)
		if owner == "" {
			owner = strings.TrimSpace(item.OwnerName)
		}
		name := strings.TrimSpace(item.Name)
		if name == "" {
			name = slug
		}
		pageURL := "https://skillhub.cn/skills/" + url.PathEscape(slug)
		results = append(results, SearchResult{
			Source: SourceTencent, Slug: slug, Name: name,
			Summary: strings.TrimSpace(item.Description), SummaryZH: strings.TrimSpace(item.DescriptionZH),
			Owner: owner, Version: strings.TrimSpace(item.Version), URL: pageURL,
			Downloads: item.Downloads, Verified: item.Verified,
		})
	}
	return results, nil
}

func (c *Controller) searchClawHub(ctx context.Context, query string) ([]SearchResult, error) {
	values := url.Values{"q": {query}, "nonSuspiciousOnly": {"true"}}
	var payload struct {
		Results []struct {
			Slug        string `json:"slug"`
			DisplayName string `json:"displayName"`
			Summary     string `json:"summary"`
			Version     string `json:"version"`
			Downloads   int64  `json:"downloads"`
			OwnerHandle string `json:"ownerHandle"`
		} `json:"results"`
	}
	if err := c.getJSON(ctx, c.clawHubAPI+"/api/v1/search?"+values.Encode(), &payload); err != nil {
		return nil, err
	}
	results := make([]SearchResult, 0, len(payload.Results))
	for _, item := range payload.Results {
		slug := strings.ToLower(strings.TrimSpace(item.Slug))
		owner := strings.TrimSpace(item.OwnerHandle)
		if !validSlug.MatchString(slug) || !validOwner.MatchString(owner) {
			continue
		}
		name := strings.TrimSpace(item.DisplayName)
		if name == "" {
			name = slug
		}
		results = append(results, SearchResult{
			Source: SourceClawHub, Slug: slug, Name: name, Summary: strings.TrimSpace(item.Summary),
			Owner: owner, Version: strings.TrimSpace(item.Version), Downloads: item.Downloads,
			URL: "https://clawhub.ai/" + url.PathEscape(owner) + "/skills/" + url.PathEscape(slug),
		})
	}
	return results, nil
}

func (c *Controller) fetchTencentSkill(ctx context.Context, input InstallInput) (skillcatalog.Definition, origin, error) {
	var detail struct {
		LatestVersion struct {
			Version string `json:"version"`
		} `json:"latestVersion"`
		Namespace struct {
			Handle string `json:"handle"`
		} `json:"namespace"`
		Skill struct {
			DisplayName string `json:"displayName"`
			Summary     string `json:"summary"`
			SummaryZH   string `json:"summary_zh"`
			SourceURL   string `json:"sourceUrl"`
			Upstream    string `json:"upstream_url"`
		} `json:"skill"`
		SecurityReports map[string]struct {
			Status     string `json:"status"`
			StatusText string `json:"statusText"`
		} `json:"securityReports"`
	}
	detailURL := c.tencentAPI + "/api/v1/skills/" + url.PathEscape(input.Slug)
	if err := c.getJSON(ctx, detailURL, &detail); err != nil {
		return skillcatalog.Definition{}, origin{}, err
	}
	for scanner, report := range detail.SecurityReports {
		if unsafeStatus(report.Status) || unsafeStatus(report.StatusText) {
			return skillcatalog.Definition{}, origin{}, fmt.Errorf("%w: Tencent scanner %s reported %s", ErrUnsafeSkill, scanner, strings.TrimSpace(report.StatusText))
		}
	}
	latestVersion := strings.TrimSpace(detail.LatestVersion.Version)
	if input.Version != "" && latestVersion != "" && input.Version != latestVersion {
		return skillcatalog.Definition{}, origin{}, fmt.Errorf("%w: Tencent SkillHub version changed; search again before installing", ErrInvalidInput)
	}
	version := latestVersion
	if version == "" {
		version = input.Version
	}
	values := url.Values{"path": {"SKILL.md"}}
	if version != "" {
		values.Set("version", version)
	}
	content, err := c.getSkillText(ctx, detailURL+"/file?"+values.Encode())
	if err != nil {
		return skillcatalog.Definition{}, origin{}, err
	}
	definition, err := parseRemoteSkill(content, input.Slug, firstNonEmpty(
		detail.Skill.SummaryZH,
		detail.Skill.Summary,
		detail.Skill.DisplayName,
		"Text-only guidance imported from Tencent SkillHub.",
	))
	if err != nil {
		return skillcatalog.Definition{}, origin{}, fmt.Errorf("%w: invalid SKILL.md: %v", ErrInvalidInput, err)
	}
	owner := strings.TrimSpace(detail.Namespace.Handle)
	pageURL := "https://skillhub.cn/skills/" + url.PathEscape(input.Slug)
	return definition, origin{
		Source: SourceTencent, Slug: input.Slug, Owner: owner, Version: version,
		URL: pageURL, InstalledAt: time.Now().UTC(),
	}, nil
}

func (c *Controller) fetchClawHubSkill(ctx context.Context, input InstallInput) (skillcatalog.Definition, origin, error) {
	values := url.Values{"ownerHandle": {input.Owner}}
	detailURL := c.clawHubAPI + "/api/v1/skills/" + url.PathEscape(input.Slug)
	var detail struct {
		LatestVersion struct {
			Version string `json:"version"`
		} `json:"latestVersion"`
		Owner struct {
			Handle string `json:"handle"`
		} `json:"owner"`
		Skill struct {
			DisplayName string `json:"displayName"`
			Summary     string `json:"summary"`
			Description string `json:"description"`
		} `json:"skill"`
	}
	if err := c.getJSON(ctx, detailURL+"?"+values.Encode(), &detail); err != nil {
		return skillcatalog.Definition{}, origin{}, err
	}
	version := input.Version
	if version == "" {
		version = strings.TrimSpace(detail.LatestVersion.Version)
	}
	scanValues := url.Values{"ownerHandle": {input.Owner}}
	if version != "" {
		scanValues.Set("version", version)
	}
	var scan struct {
		Security struct {
			Status string `json:"status"`
		} `json:"security"`
	}
	if err := c.getJSON(ctx, detailURL+"/scan?"+scanValues.Encode(), &scan); err != nil {
		return skillcatalog.Definition{}, origin{}, err
	}
	if unsafeStatus(scan.Security.Status) {
		return skillcatalog.Definition{}, origin{}, fmt.Errorf("%w: ClawHub scan status is %s", ErrUnsafeSkill, strings.TrimSpace(scan.Security.Status))
	}
	fileValues := url.Values{"path": {"SKILL.md"}, "ownerHandle": {input.Owner}}
	if version != "" {
		fileValues.Set("version", version)
	}
	content, err := c.getSkillText(ctx, detailURL+"/file?"+fileValues.Encode())
	if err != nil {
		return skillcatalog.Definition{}, origin{}, err
	}
	definition, err := parseRemoteSkill(content, input.Slug, firstNonEmpty(
		detail.Skill.Summary,
		detail.Skill.Description,
		detail.Skill.DisplayName,
		"Text-only guidance imported from ClawHub.",
	))
	if err != nil {
		return skillcatalog.Definition{}, origin{}, fmt.Errorf("%w: invalid SKILL.md: %v", ErrInvalidInput, err)
	}
	owner := strings.TrimSpace(detail.Owner.Handle)
	if owner == "" {
		owner = input.Owner
	}
	return definition, origin{
		Source: SourceClawHub, Slug: input.Slug, Owner: owner, Version: version,
		URL:         "https://clawhub.ai/" + url.PathEscape(owner) + "/skills/" + url.PathEscape(input.Slug),
		InstalledAt: time.Now().UTC(),
	}, nil
}

func (c *Controller) getJSON(ctx context.Context, rawURL string, target any) error {
	data, err := c.get(ctx, rawURL, maxCatalogBytes, "application/json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%w: decode catalog response: %v", ErrUpstream, err)
	}
	return nil
}

func (c *Controller) getSkillText(ctx context.Context, rawURL string) (string, error) {
	data, err := c.get(ctx, rawURL, maxSkillBytes, "text/markdown, text/plain;q=0.9")
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) || strings.IndexByte(string(data), 0) >= 0 {
		return "", fmt.Errorf("%w: SKILL.md must be UTF-8 text", ErrInvalidInput)
	}
	return string(data), nil
}

// parseRemoteSkill accepts the normal SKILL.md frontmatter format and the
// heading-first Markdown format still published by some registry entries. In
// the legacy case, the already-validated source slug becomes the local name
// and registry metadata supplies the description.
func parseRemoteSkill(content, fallbackName, fallbackDescription string) (skillcatalog.Definition, error) {
	normalized := strings.TrimPrefix(strings.ReplaceAll(content, "\r\n", "\n"), "\uFEFF")
	definition, err := skillcatalog.Parse(normalized)
	if err == nil {
		return definition, nil
	}
	if strings.HasPrefix(normalized, "---\n") {
		return skillcatalog.Definition{}, err
	}
	instructions := strings.TrimSpace(normalized)
	if !strings.HasPrefix(instructions, "#") {
		return skillcatalog.Definition{}, err
	}
	description := strings.TrimSpace(fallbackDescription)
	if description == "" {
		return skillcatalog.Definition{}, errors.New("legacy Markdown skill has no source description")
	}
	return skillcatalog.Definition{
		Name: fallbackName, Description: description, Instructions: instructions,
	}, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func (c *Controller) get(ctx context.Context, rawURL string, limit int64, accept string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: build source request: %v", ErrUpstream, err)
	}
	request.Header.Set("Accept", accept)
	request.Header.Set("User-Agent", "OpenKitty-Light/0.2 skill-importer")
	response, err := c.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		messageText := strings.Join(strings.Fields(string(message)), " ")
		if messageText == "" {
			messageText = response.Status
		}
		return nil, fmt.Errorf("%w: %s", ErrUpstream, messageText)
	}
	if response.ContentLength > limit {
		return nil, fmt.Errorf("%w: source response exceeds %d bytes", ErrUpstream, limit)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: read source response: %v", ErrUpstream, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: source response exceeds %d bytes", ErrUpstream, limit)
	}
	return data, nil
}

func (c *Controller) hasName(name string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, definition := range c.builtins {
		if definition.Name == name {
			return true
		}
	}
	for _, record := range c.installed {
		if record.Definition.Name == name {
			return true
		}
	}
	return false
}

func (c *Controller) hasOrigin(source, slug, owner string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, record := range c.installed {
		if sameOrigin(record.Origin, source, slug, owner) {
			return true
		}
	}
	return false
}

func (c *Controller) matchesInstalled(result SearchResult) bool {
	for _, record := range c.installed {
		if sameOrigin(record.Origin, result.Source, result.Slug, result.Owner) {
			return true
		}
	}
	return false
}

func sameOrigin(installed origin, source, slug, owner string) bool {
	if installed.Source != source || installed.Slug != slug {
		return false
	}
	return source != SourceClawHub || strings.EqualFold(installed.Owner, owner)
}

func loadInstalled(directory string) ([]installedRecord, error) {
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read installed skill directory %s: %w", directory, err)
	}
	if len(entries) > maxInstalledSkills {
		return nil, fmt.Errorf("installed skill directory contains more than %d entries", maxInstalledSkills)
	}
	records := make([]installedRecord, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		name := entry.Name()
		if !validSlug.MatchString(name) {
			return nil, fmt.Errorf("installed skill folder %q has an invalid name", name)
		}
		data, err := readLocalSkill(filepath.Join(directory, name, "SKILL.md"))
		if err != nil {
			return nil, err
		}
		definition, err := skillcatalog.Parse(string(data))
		if err != nil {
			return nil, fmt.Errorf("parse installed skill %q: %w", name, err)
		}
		if definition.Name != name {
			return nil, fmt.Errorf("installed skill folder %q does not match metadata name %q", name, definition.Name)
		}
		skillOrigin := origin{Source: "local", Slug: name}
		originPath := filepath.Join(directory, name, "origin.json")
		if originData, readErr := os.ReadFile(originPath); readErr == nil {
			if err := json.Unmarshal(originData, &skillOrigin); err != nil {
				return nil, fmt.Errorf("parse installed skill origin %q: %w", name, err)
			}
		} else if !errors.Is(readErr, os.ErrNotExist) {
			return nil, fmt.Errorf("read installed skill origin %q: %w", name, readErr)
		}
		definition.External = true
		definition.Source = skillOrigin.Source
		records = append(records, installedRecord{Definition: definition, Origin: skillOrigin})
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Definition.Name < records[j].Definition.Name })
	return records, nil
}

func readLocalSkill(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read installed skill %s: %w", path, err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxSkillBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read installed skill %s: %w", path, err)
	}
	if len(data) > maxSkillBytes || !utf8.Valid(data) {
		return nil, fmt.Errorf("installed skill %s must be UTF-8 and at most %d bytes", path, maxSkillBytes)
	}
	return data, nil
}

func mergeDefinitions(builtins []skillcatalog.Definition, installed []installedRecord) ([]skillcatalog.Definition, error) {
	seen := make(map[string]bool, len(builtins)+len(installed))
	definitions := make([]skillcatalog.Definition, 0, len(builtins)+len(installed))
	for _, definition := range builtins {
		if seen[definition.Name] {
			return nil, fmt.Errorf("duplicate skill %q", definition.Name)
		}
		seen[definition.Name] = true
		definitions = append(definitions, definition)
	}
	for _, record := range installed {
		if seen[record.Definition.Name] {
			return nil, fmt.Errorf("installed skill %q conflicts with another skill", record.Definition.Name)
		}
		seen[record.Definition.Name] = true
		definitions = append(definitions, record.Definition)
	}
	sort.Slice(definitions, func(i, j int) bool { return definitions[i].Name < definitions[j].Name })
	return definitions, nil
}

func persistRecord(directory string, record installedRecord) error {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	if lenMustDirectory(directory) >= maxInstalledSkills {
		return fmt.Errorf("at most %d installed skills are supported", maxInstalledSkills)
	}
	target := filepath.Join(directory, record.Definition.Name)
	if filepath.Dir(target) != filepath.Clean(directory) {
		return errors.New("resolved skill path escaped the install directory")
	}
	if err := os.Mkdir(target, 0o700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return ErrAlreadyInstalled
		}
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			removePersistedRecord(directory, record.Definition.Name)
		}
	}()
	content := "---\nname: " + record.Definition.Name + "\ndescription: " + yamlQuoted(record.Definition.Description) + "\n---\n\n" + record.Definition.Instructions + "\n"
	if err := os.WriteFile(filepath.Join(target, "SKILL.md"), []byte(content), 0o600); err != nil {
		return err
	}
	originData, err := json.MarshalIndent(record.Origin, "", "  ")
	if err != nil {
		return err
	}
	originData = append(originData, '\n')
	if err := os.WriteFile(filepath.Join(target, "origin.json"), originData, 0o600); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func removePersistedRecord(directory, name string) {
	target := filepath.Join(filepath.Clean(directory), name)
	if filepath.Dir(target) != filepath.Clean(directory) {
		return
	}
	_ = os.Remove(filepath.Join(target, "origin.json"))
	_ = os.Remove(filepath.Join(target, "SKILL.md"))
	_ = os.Remove(target)
}

func lenMustDirectory(directory string) int {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			count++
		}
	}
	return count
}

func infoForRecord(record installedRecord) SkillInfo {
	installedAt := ""
	if !record.Origin.InstalledAt.IsZero() {
		installedAt = record.Origin.InstalledAt.Format(time.RFC3339)
	}
	return SkillInfo{
		Name: record.Definition.Name, Description: record.Definition.Description,
		Source: record.Origin.Source, Slug: record.Origin.Slug, Owner: record.Origin.Owner,
		Version: record.Origin.Version, URL: record.Origin.URL, InstalledAt: installedAt,
	}
}

func yamlQuoted(value string) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func normalizeSource(source string) string {
	source = strings.ToLower(strings.TrimSpace(source))
	if source == "" {
		return SourceTencent
	}
	return source
}

func knownSource(source string) bool {
	return source == SourceTencent || source == SourceClawHub
}

func unsafeStatus(status string) bool {
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "" || status == "benign" || status == "clean" || status == "safe" || strings.Contains(status, "无风险") {
		return false
	}
	for _, marker := range []string{"suspicious", "malicious", "blocked", "danger", "unsafe", "virus", "风险", "恶意", "危险", "木马"} {
		if strings.Contains(status, marker) {
			return true
		}
	}
	return false
}

func secureHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	return &http.Client{
		Transport: transport,
		Timeout:   25 * time.Second,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			host := strings.ToLower(request.URL.Hostname())
			allowedHost := host == "api.skillhub.cn" || host == "api.skillhub.tencent.com" || host == "clawhub.ai" ||
				strings.HasSuffix(host, ".myqcloud.com") || strings.HasSuffix(host, ".tencentcos.cn")
			if request.URL.Scheme != "https" || !allowedHost {
				return fmt.Errorf("skill source redirected to an unapproved host %q", host)
			}
			return nil
		},
	}
}
