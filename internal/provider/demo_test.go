package provider

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/niqinggood/openkitty-light/internal/agent"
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

func TestDemoInvestmentAdvisorAsksForMissingProfile(t *testing.T) {
	reply, err := (DemoModel{}).Chat(context.Background(), []agent.Message{{Role: "user", Content: "我想试试投资顾问"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.ToolCalls) != 0 || !strings.Contains(reply.Content, "可投资金额与币种") ||
		!strings.Contains(reply.Content, "请勿发送账户") || strings.Contains(reply.Content, "示例配置") {
		t.Fatalf("reply = %#v", reply)
	}
}

func TestDemoInvestmentAdvisorReturnsBoundedEducationalExample(t *testing.T) {
	reply, err := (DemoModel{}).Chat(context.Background(), []agent.Message{{Role: "user", Content: "我有 10 万元，计划投资 3 年，风险偏好稳健，请给我一份教学型资产配置示例。"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, wanted := range []string{"不是个性化投资建议", "稳健型", "现金及货币类：20%", "固定收益类：45%", "宽基权益类：25%", "分散资产：10%", "不使用实时行情"} {
		if !strings.Contains(reply.Content, wanted) {
			t.Fatalf("reply is missing %q: %s", wanted, reply.Content)
		}
	}
	if len(reply.ToolCalls) != 0 || strings.Contains(reply.Content, "保证收益") {
		t.Fatalf("unsafe investment reply = %#v", reply)
	}
}

func TestDemoInvestmentAdvisorRepliesInEnglish(t *testing.T) {
	reply, err := (DemoModel{}).Chat(context.Background(), []agent.Message{{Role: "user", Content: "I have $20,000, a 5-year horizon, and moderate risk tolerance. Give me an educational asset-allocation example."}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply.Content, "Educational example only") || !strings.Contains(reply.Content, "balanced") ||
		!strings.Contains(reply.Content, "broad-market equities") || !strings.Contains(reply.Content, "qualified local professional") {
		t.Fatalf("reply = %q", reply.Content)
	}
}

func TestDemoInvestmentAllocationAlwaysTotalsOneHundredPercent(t *testing.T) {
	percentage := regexp.MustCompile(`(\d+)%`)
	for _, input := range []string{
		"请按保守型给我一份资产配置示例",
		"请按稳健型给我一份资产配置示例",
		"Give me an aggressive asset allocation example",
	} {
		reply, err := (DemoModel{}).Chat(context.Background(), []agent.Message{{Role: "user", Content: input}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		matches := percentage.FindAllStringSubmatch(reply.Content, -1)
		total := 0
		for _, match := range matches {
			value, convertErr := strconv.Atoi(match[1])
			if convertErr != nil {
				t.Fatal(convertErr)
			}
			total += value
		}
		if len(matches) != 4 || total != 100 {
			t.Fatalf("input=%q percentages=%v total=%d reply=%q", input, matches, total, reply.Content)
		}
	}
}
