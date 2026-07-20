package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWeather(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/geo":
			_, _ = w.Write([]byte(`{"results":[{"name":"杭州","latitude":30.2,"longitude":120.2,"country":"中国","admin1":"浙江","timezone":"Asia/Shanghai"}]}`))
		case "/forecast":
			_, _ = w.Write([]byte(`{"current":{"time":"2026-07-20T12:00","temperature_2m":28,"apparent_temperature":30,"relative_humidity_2m":70,"weather_code":2,"wind_speed_10m":8}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	tool := NewWeather(server.Client())
	tool.geocodeURL = server.URL + "/geo"
	tool.forecastURL = server.URL + "/forecast"
	result, err := tool.Run(context.Background(), map[string]any{"city": "杭州"})
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(result), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["weather"] != "多云" || decoded["weather_en"] != "partly cloudy" || decoded["temperature_c"] != float64(28) {
		t.Fatalf("unexpected weather: %#v", decoded)
	}
}

func TestCalculator(t *testing.T) {
	result, err := NewCalculator().Run(context.Background(), map[string]any{"expression": "(12.5 + 7.5) * 3"})
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Result    float64 `json:"result"`
		Formatted string  `json:"formatted"`
	}
	if err := json.Unmarshal([]byte(result), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Result != 60 || decoded.Formatted != "60" {
		t.Fatalf("unexpected calculation: %#v", decoded)
	}

	for _, expression := range []string{"1 / 0", "danger()", "2 << 3"} {
		if _, err := NewCalculator().Run(context.Background(), map[string]any{"expression": expression}); err == nil {
			t.Fatalf("expected %q to be rejected", expression)
		}
	}
}

func TestDateTime(t *testing.T) {
	fixed := func() time.Time { return time.Date(2026, 7, 20, 12, 30, 0, 0, time.UTC) }
	result, err := NewDateTime(fixed).Run(context.Background(), map[string]any{"timezone": "New York"})
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Timezone string `json:"timezone"`
		DateTime string `json:"datetime"`
		Weekday  string `json:"weekday"`
	}
	if err := json.Unmarshal([]byte(result), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Timezone != "America/New_York" || decoded.DateTime != "2026-07-20T08:30:00-04:00" || decoded.Weekday != "Monday" {
		t.Fatalf("unexpected datetime: %#v", decoded)
	}
}

func TestSearch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		_, _ = w.Write([]byte(`<?xml version="1.0"?><rss><channel><item><title>Go</title><link>https://go.dev/</link><description>A programming language.</description></item></channel></rss>`))
	}))
	defer server.Close()

	tool := NewSearch(server.Client())
	tool.endpoint = server.URL
	result, err := tool.Run(context.Background(), map[string]any{"query": "Go", "max_results": 3})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "https://go.dev/") {
		t.Fatalf("unexpected result: %s", result)
	}
}
