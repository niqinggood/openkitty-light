package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/openkitty-project/openkitty-light/internal/agent"
)

type Weather struct {
	client      *http.Client
	geocodeURL  string
	forecastURL string
}

func NewWeather(client *http.Client) *Weather {
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}
	return &Weather{
		client:      client,
		geocodeURL:  "https://geocoding-api.open-meteo.com/v1/search",
		forecastURL: "https://api.open-meteo.com/v1/forecast",
	}
}

func (w *Weather) Spec() agent.ToolSpec {
	return agent.ToolSpec{
		Name:        "weather",
		Description: "查询城市实时天气 / Get current city weather, temperature, humidity, and wind.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"city": map[string]any{
					"type":        "string",
					"description": "城市名 / city name，例如杭州、北京、Shanghai",
				},
			},
			"required": []string{"city"},
		},
	}
}

func (w *Weather) Run(ctx context.Context, arguments map[string]any) (string, error) {
	city := stringArgument(arguments, "city")
	if city == "" {
		return "", fmt.Errorf("city is required")
	}

	location, err := w.findLocation(ctx, city)
	if err != nil {
		return "", err
	}
	current, err := w.currentWeather(ctx, location)
	if err != nil {
		return "", err
	}

	place := location.Name
	if location.Admin1 != "" && location.Admin1 != location.Name {
		place += "，" + location.Admin1
	}
	result := map[string]any{
		"location":          place,
		"country":           location.Country,
		"observed_at":       current.Time,
		"temperature_c":     current.Temperature,
		"apparent_c":        current.ApparentTemperature,
		"relative_humidity": current.RelativeHumidity,
		"weather":           weatherText(current.WeatherCode),
		"weather_en":        weatherTextEN(current.WeatherCode),
		"weather_code":      current.WeatherCode,
		"wind_speed_kmh":    current.WindSpeed,
	}
	body, _ := json.Marshal(result)
	return string(body), nil
}

type geoResult struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Country   string  `json:"country"`
		Admin1    string  `json:"admin1"`
		Timezone  string  `json:"timezone"`
	} `json:"results"`
}

type location struct {
	Name, Country, Admin1, Timezone string
	Latitude, Longitude             float64
}

func (w *Weather) findLocation(ctx context.Context, city string) (location, error) {
	values := url.Values{
		"name":     {city},
		"count":    {"1"},
		"language": {geocodeLanguage(city)},
		"format":   {"json"},
	}
	var decoded geoResult
	if err := getJSON(ctx, w.client, w.geocodeURL+"?"+values.Encode(), &decoded); err != nil {
		return location{}, fmt.Errorf("geocode %q: %w", city, err)
	}
	if len(decoded.Results) == 0 {
		return location{}, fmt.Errorf("city %q was not found", city)
	}
	item := decoded.Results[0]
	return location{
		Name: item.Name, Country: item.Country, Admin1: item.Admin1,
		Timezone: item.Timezone, Latitude: item.Latitude, Longitude: item.Longitude,
	}, nil
}

func weatherTextEN(code int) string {
	switch {
	case code == 0:
		return "clear sky"
	case code == 1:
		return "mainly clear"
	case code == 2:
		return "partly cloudy"
	case code == 3:
		return "overcast"
	case code == 45 || code == 48:
		return "fog"
	case code >= 51 && code <= 57:
		return "drizzle"
	case code >= 61 && code <= 67:
		return "rain"
	case code >= 71 && code <= 77:
		return "snow"
	case code >= 80 && code <= 82:
		return "rain showers"
	case code >= 85 && code <= 86:
		return "snow showers"
	case code >= 95:
		return "thunderstorm"
	default:
		return "unknown"
	}
}

func geocodeLanguage(city string) string {
	for _, char := range city {
		if char >= '\u4e00' && char <= '\u9fff' {
			return "zh"
		}
	}
	return "en"
}

type currentResult struct {
	Current struct {
		Time                string  `json:"time"`
		Temperature         float64 `json:"temperature_2m"`
		ApparentTemperature float64 `json:"apparent_temperature"`
		RelativeHumidity    float64 `json:"relative_humidity_2m"`
		WeatherCode         int     `json:"weather_code"`
		WindSpeed           float64 `json:"wind_speed_10m"`
	} `json:"current"`
}

type currentWeather struct {
	Time                string
	Temperature         float64
	ApparentTemperature float64
	RelativeHumidity    float64
	WeatherCode         int
	WindSpeed           float64
}

func (w *Weather) currentWeather(ctx context.Context, item location) (currentWeather, error) {
	values := url.Values{
		"latitude":         {fmt.Sprintf("%f", item.Latitude)},
		"longitude":        {fmt.Sprintf("%f", item.Longitude)},
		"current":          {"temperature_2m,apparent_temperature,relative_humidity_2m,weather_code,wind_speed_10m"},
		"temperature_unit": {"celsius"},
		"wind_speed_unit":  {"kmh"},
		"timezone":         {"auto"},
	}
	var decoded currentResult
	if err := getJSON(ctx, w.client, w.forecastURL+"?"+values.Encode(), &decoded); err != nil {
		return currentWeather{}, fmt.Errorf("fetch weather: %w", err)
	}
	return currentWeather{
		Time: decoded.Current.Time, Temperature: decoded.Current.Temperature,
		ApparentTemperature: decoded.Current.ApparentTemperature,
		RelativeHumidity:    decoded.Current.RelativeHumidity,
		WeatherCode:         decoded.Current.WeatherCode, WindSpeed: decoded.Current.WindSpeed,
	}, nil
}

func weatherText(code int) string {
	switch {
	case code == 0:
		return "晴"
	case code == 1:
		return "大部晴朗"
	case code == 2:
		return "多云"
	case code == 3:
		return "阴"
	case code == 45 || code == 48:
		return "雾"
	case code >= 51 && code <= 57:
		return "毛毛雨"
	case code >= 61 && code <= 67:
		return "雨"
	case code >= 71 && code <= 77:
		return "雪"
	case code >= 80 && code <= 82:
		return "阵雨"
	case code >= 85 && code <= 86:
		return "阵雪"
	case code >= 95:
		return "雷暴"
	default:
		return "未知"
	}
}

func getJSON(ctx context.Context, client *http.Client, rawURL string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "OpenKitty-Light/0.1")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("remote returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(target)
}

func stringArgument(arguments map[string]any, key string) string {
	value, ok := arguments[key]
	if !ok || value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text)
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
