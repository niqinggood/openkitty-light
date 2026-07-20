package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/openkitty-project/openkitty-light/internal/agent"
)

func demoSpecs(names ...string) []agent.ToolSpec {
	result := make([]agent.ToolSpec, len(names))
	for index, name := range names {
		result[index] = agent.ToolSpec{Name: name}
	}
	return result
}

func TestDemoRoutesChineseWeather(t *testing.T) {
	reply, err := (DemoModel{}).Chat(context.Background(), []agent.Message{{Role: "user", Content: "杭州今天天气怎么样？"}}, demoSpecs("weather"))
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.ToolCalls) != 1 || reply.ToolCalls[0].Name != "weather" {
		t.Fatalf("reply = %#v", reply)
	}
	arguments := reply.ToolCalls[0].Arguments.(map[string]any)
	if arguments["city"] != "杭州" {
		t.Fatalf("arguments = %#v", arguments)
	}
}

func TestDemoRoutesEnglishCalculatorAndDatetime(t *testing.T) {
	calculator, err := (DemoModel{}).Chat(context.Background(), []agent.Message{{Role: "user", Content: "What is 15% of 200?"}}, demoSpecs("calculator"))
	if err != nil {
		t.Fatal(err)
	}
	if len(calculator.ToolCalls) != 1 || calculator.ToolCalls[0].Name != "calculator" {
		t.Fatalf("calculator = %#v", calculator)
	}
	arguments := calculator.ToolCalls[0].Arguments.(map[string]any)
	if arguments["expression"] != "(15/100)*200" {
		t.Fatalf("arguments = %#v", arguments)
	}

	datetimeReply, err := (DemoModel{}).Chat(context.Background(), []agent.Message{{Role: "user", Content: "What time is it in New York?"}}, demoSpecs("datetime"))
	if err != nil {
		t.Fatal(err)
	}
	if len(datetimeReply.ToolCalls) != 1 || datetimeReply.ToolCalls[0].Arguments.(map[string]any)["timezone"] != "America/New_York" {
		t.Fatalf("datetime = %#v", datetimeReply)
	}
}

func TestDemoRoutesMixedLanguageSearch(t *testing.T) {
	reply, err := (DemoModel{}).Chat(context.Background(), []agent.Message{{Role: "user", Content: "搜索 Go programming language"}}, demoSpecs("search"))
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.ToolCalls) != 1 || reply.ToolCalls[0].Name != "search" {
		t.Fatalf("reply = %#v", reply)
	}
	arguments := reply.ToolCalls[0].Arguments.(map[string]any)
	if arguments["query"] != "Go programming language" {
		t.Fatalf("arguments = %#v", arguments)
	}
}

func TestDemoRepliesInEnglishAfterWeatherTool(t *testing.T) {
	messages := []agent.Message{
		{Role: "user", Content: "What's the weather in Hangzhou?"},
		{Role: "assistant", ToolCalls: []agent.ToolCall{{ID: "one", Name: "weather"}}},
		{Role: "tool", Name: "weather", ToolCallID: "one", Content: `{"location":"Hangzhou","temperature_c":28,"weather":"多云","weather_en":"partly cloudy","wind_speed_kmh":8,"observed_at":"12:00"}`},
	}
	reply, err := (DemoModel{}).Chat(context.Background(), messages, demoSpecs("weather"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply.Content, "Hangzhou") || !strings.Contains(reply.Content, "partly cloudy") {
		t.Fatalf("reply = %q", reply.Content)
	}
}

func TestDemoDoesNotCallDisabledTool(t *testing.T) {
	reply, err := (DemoModel{}).Chat(context.Background(), []agent.Message{{Role: "user", Content: "What time is it?"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.ToolCalls) != 0 || !strings.Contains(reply.Content, "disabled") {
		t.Fatalf("reply = %#v", reply)
	}
}
