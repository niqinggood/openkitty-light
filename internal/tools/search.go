package tools

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/openkitty-project/openkitty-light/internal/agent"
)

// Search uses Bing's key-free RSS endpoint. It is deliberately modest: enough
// to demonstrate a search tool without adding a crawler or search SDK.
type Search struct {
	client   *http.Client
	endpoint string
}

func NewSearch(client *http.Client) *Search {
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}
	return &Search{client: client, endpoint: "https://cn.bing.com/search"}
}

func (s *Search) Spec() agent.ToolSpec {
	return agent.ToolSpec{
		Name:        "search",
		Description: "轻量搜索公开网页和即时答案 / Search public web summaries and instant answers.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "搜索关键词 / search query"},
				"max_results": map[string]any{
					"type": "integer", "description": "返回条数，1 到 8", "minimum": 1, "maximum": 8,
				},
			},
			"required": []string{"query"},
		},
	}
}

type searchFeed struct {
	Channel struct {
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Description string `xml:"description"`
		} `xml:"item"`
	} `xml:"channel"`
}

type searchItem struct {
	Title   string `json:"title"`
	Snippet string `json:"snippet,omitempty"`
	URL     string `json:"url,omitempty"`
}

func (s *Search) Run(ctx context.Context, arguments map[string]any) (string, error) {
	query := stringArgument(arguments, "query")
	if query == "" {
		return "", fmt.Errorf("query is required")
	}
	limit := intArgument(arguments, "max_results", 5)
	if limit < 1 {
		limit = 1
	}
	if limit > 8 {
		limit = 8
	}

	values := url.Values{
		"q":      {query},
		"format": {"rss"},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.endpoint+"?"+values.Encode(), nil)
	if err != nil {
		return "", fmt.Errorf("search: %w", err)
	}
	request.Header.Set("User-Agent", "OpenKitty-Light/0.1")
	response, err := s.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("search: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		return "", fmt.Errorf("search: remote returned %s: %s", response.Status, string(body))
	}

	var decoded searchFeed
	if err := xml.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&decoded); err != nil {
		return "", fmt.Errorf("search: decode RSS: %w", err)
	}

	items := make([]searchItem, 0, limit)
	for _, item := range decoded.Channel.Items {
		if len(items) >= limit {
			break
		}
		if item.Title == "" && item.Link == "" {
			continue
		}
		items = append(items, searchItem{Title: item.Title, Snippet: item.Description, URL: item.Link})
	}

	result := map[string]any{
		"query":   query,
		"results": items,
		"source":  "Bing RSS",
	}
	body, _ := json.Marshal(result)
	return string(body), nil
}

func intArgument(arguments map[string]any, key string, fallback int) int {
	value, ok := arguments[key]
	if !ok {
		return fallback
	}
	switch typed := value.(type) {
	case int:
		return typed
	case float64:
		return int(typed)
	case json.Number:
		parsed, err := strconv.Atoi(typed.String())
		if err == nil {
			return parsed
		}
	case string:
		parsed, err := strconv.Atoi(typed)
		if err == nil {
			return parsed
		}
	}
	return fallback
}
