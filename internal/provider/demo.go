package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/openkitty-project/openkitty-light/internal/agent"
)

// DemoModel is a deterministic bilingual teaching aid. It follows the same
// tool-call protocol as a real model, but does not pretend to be an LLM.
type DemoModel struct{}

func (DemoModel) Chat(_ context.Context, messages []agent.Message, tools []agent.ToolSpec) (agent.ModelReply, error) {
	if len(messages) == 0 {
		return agent.ModelReply{}, fmt.Errorf("empty conversation")
	}
	input := latestUser(messages)
	english := prefersEnglish(input)
	last := messages[len(messages)-1]
	if last.Role == "tool" {
		return demoToolReply(last, english), nil
	}
	if input == "" {
		return agent.ModelReply{Content: choose(english, "Please enter a question first.", "请先输入一个问题。")}, nil
	}

	lower := strings.ToLower(input)
	if containsAny(input, "天气", "气温", "下雨", "温度") || containsAny(lower, "weather", "temperature", "rain", "forecast") {
		if !toolAvailable(tools, "weather") {
			return unavailableToolReply("weather", english), nil
		}
		city := extractCity(input, english)
		if city == "" {
			return agent.ModelReply{Content: choose(english, "Which city would you like to check?", "请告诉我想查询哪个城市的天气。")}, nil
		}
		return agent.ModelReply{ToolCalls: []agent.ToolCall{{
			ID: "demo-weather-1", Name: "weather", Arguments: map[string]any{"city": city},
		}}}, nil
	}

	if containsAny(input, "搜索", "搜一下", "查找", "资料") || containsAny(lower, "search", "look up", "find information") {
		if !toolAvailable(tools, "search") {
			return unavailableToolReply("search", english), nil
		}
		query := cleanSearchQuery(input, english)
		if query == "" {
			return agent.ModelReply{Content: choose(english, "What would you like to search for?", "请告诉我想搜索什么。")}, nil
		}
		return agent.ModelReply{ToolCalls: []agent.ToolCall{{
			ID: "demo-search-1", Name: "search", Arguments: map[string]any{"query": query, "max_results": 5},
		}}}, nil
	}

	if containsAny(input, "几点", "时间", "日期", "星期", "时区") || containsAny(lower, "what time", "current time", "date", "day of the week", "timezone") {
		if !toolAvailable(tools, "datetime") {
			return unavailableToolReply("datetime", english), nil
		}
		return agent.ModelReply{ToolCalls: []agent.ToolCall{{
			ID: "demo-datetime-1", Name: "datetime", Arguments: map[string]any{"timezone": extractTimezone(input)},
		}}}, nil
	}

	if expression := extractCalculation(input); expression != "" && (containsAny(input, "计算", "算一下", "等于", "多少") || containsAny(lower, "calculate", "what is", "equals") || containsMathOperator(expression)) {
		if !toolAvailable(tools, "calculator") {
			return unavailableToolReply("calculator", english), nil
		}
		return agent.ModelReply{ToolCalls: []agent.ToolCall{{
			ID: "demo-calculator-1", Name: "calculator", Arguments: map[string]any{"expression": expression},
		}}}, nil
	}

	return agent.ModelReply{Content: choose(english,
		"This is the key-free demo model. It can demonstrate weather, search, datetime, and calculator tool calls. Configure a real model to use the daily-assistant skill for free-form translation, summarization, polishing, and planning.",
		"当前是免密钥演示模型，可以展示天气、搜索、日期时间和计算器的工具调度。配置真实模型后，daily-assistant Skill 才能进行自由翻译、总结、润色和规划。")}, nil
}

func demoToolReply(message agent.Message, english bool) agent.ModelReply {
	var failure struct {
		Error string `json:"error"`
	}
	if json.Unmarshal([]byte(message.Content), &failure) == nil && failure.Error != "" {
		return agent.ModelReply{Content: choose(english, "The tool failed: "+failure.Error, "工具执行失败："+failure.Error)}
	}

	switch message.Name {
	case "weather":
		var value struct {
			Location    string  `json:"location"`
			Temperature float64 `json:"temperature_c"`
			Weather     string  `json:"weather"`
			WeatherEN   string  `json:"weather_en"`
			WindSpeed   float64 `json:"wind_speed_kmh"`
			ObservedAt  string  `json:"observed_at"`
		}
		if err := json.Unmarshal([]byte(message.Content), &value); err == nil && value.Location != "" {
			if english {
				condition := value.WeatherEN
				if condition == "" {
					condition = value.Weather
				}
				return agent.ModelReply{Content: fmt.Sprintf("It is %.1f°C in %s with %s and %.1f km/h winds (observed at %s).", value.Temperature, value.Location, condition, value.WindSpeed, value.ObservedAt)}
			}
			return agent.ModelReply{Content: fmt.Sprintf("%s当前 %.1f°C，%s，风速 %.1f km/h（%s）。", value.Location, value.Temperature, value.Weather, value.WindSpeed, value.ObservedAt)}
		}
	case "search":
		var value struct {
			Results []struct {
				Title string `json:"title"`
				URL   string `json:"url"`
			} `json:"results"`
		}
		if err := json.Unmarshal([]byte(message.Content), &value); err == nil {
			if len(value.Results) == 0 {
				return agent.ModelReply{Content: choose(english, "The lightweight search returned no results. Try a more specific query.", "这次轻量搜索没有找到结果，可以换一个更具体的关键词。")}
			}
			lines := make([]string, 0, len(value.Results))
			for index, item := range value.Results {
				lines = append(lines, fmt.Sprintf("%d. %s\n%s", index+1, item.Title, item.URL))
			}
			return agent.ModelReply{Content: choose(english, "Search results:\n\n", "搜索结果：\n\n") + strings.Join(lines, "\n\n")}
		}
	case "datetime":
		var value struct {
			Timezone  string `json:"timezone"`
			DateTime  string `json:"datetime"`
			Weekday   string `json:"weekday"`
			WeekdayZH string `json:"weekday_zh"`
		}
		if err := json.Unmarshal([]byte(message.Content), &value); err == nil && value.DateTime != "" {
			if english {
				return agent.ModelReply{Content: fmt.Sprintf("The time in %s is %s (%s).", value.Timezone, value.DateTime, value.Weekday)}
			}
			return agent.ModelReply{Content: fmt.Sprintf("%s 当前时间是 %s（%s）。", value.Timezone, value.DateTime, value.WeekdayZH)}
		}
	case "calculator":
		var value struct {
			Expression string `json:"expression"`
			Formatted  string `json:"formatted"`
		}
		if err := json.Unmarshal([]byte(message.Content), &value); err == nil && value.Formatted != "" {
			return agent.ModelReply{Content: fmt.Sprintf("%s = %s", value.Expression, value.Formatted)}
		}
	}
	return agent.ModelReply{Content: choose(english, "Tool result: ", "工具返回：") + message.Content}
}

func latestUser(messages []agent.Message) string {
	for index := len(messages) - 1; index >= 0; index-- {
		if messages[index].Role == "user" {
			return strings.TrimSpace(messages[index].Content)
		}
	}
	return ""
}

func toolAvailable(tools []agent.ToolSpec, name string) bool {
	for _, tool := range tools {
		if tool.Name == name {
			return true
		}
	}
	return false
}

func unavailableToolReply(name string, english bool) agent.ModelReply {
	return agent.ModelReply{Content: choose(english,
		fmt.Sprintf("The %s tool is disabled in the current configuration.", name),
		fmt.Sprintf("当前配置没有启用 %s 工具。", name))}
}

func choose(english bool, englishText, chineseText string) string {
	if english {
		return englishText
	}
	return chineseText
}

func prefersEnglish(value string) bool {
	latin, han := 0, 0
	for _, char := range value {
		switch {
		case unicode.Is(unicode.Han, char):
			han++
		case unicode.Is(unicode.Latin, char):
			latin++
		}
	}
	return latin > 0 && latin > han
}

func containsAny(value string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(value, word) {
			return true
		}
	}
	return false
}

var englishWeatherWords = regexp.MustCompile(`(?i)\b(what(?:'s| is)?|how(?:'s| is)?|the|please|tell|me|check|current|today|now|weather|temperature|forecast|in|for|like)\b`)

func extractCity(value string, english bool) string {
	if english {
		city := englishWeatherWords.ReplaceAllString(value, " ")
		city = strings.Trim(city, " \t\r\n?!.。？,，")
		city = strings.Join(strings.Fields(city), " ")
		if len([]rune(city)) > 40 {
			return ""
		}
		return city
	}
	replacer := strings.NewReplacer(
		"请帮我", "", "帮我", "", "查一下", "", "查询", "", "请问", "",
		"今天", "", "现在", "", "当前", "", "天气", "", "气温", "",
		"温度", "", "怎么样", "", "如何", "", "的", "", "？", "", "?", "", "。", "",
	)
	city := strings.TrimSpace(replacer.Replace(value))
	if len([]rune(city)) > 20 {
		return ""
	}
	return city
}

var englishSearchWords = regexp.MustCompile(`(?i)\b(please|can you|could you|search|look up|find information|find|about|for|on)\b`)

func cleanSearchQuery(value string, english bool) string {
	query := strings.NewReplacer(
		"请帮我", "", "帮我", "", "搜索", "", "搜一下", "", "查找", "", "资料", "", "：", "", ":", "",
	).Replace(value)
	if english {
		query = englishSearchWords.ReplaceAllString(query, " ")
		return strings.Trim(strings.Join(strings.Fields(query), " "), " :?!.。？")
	}
	return strings.TrimSpace(query)
}

var timezoneName = regexp.MustCompile(`[A-Za-z]+/[A-Za-z_]+`)

func extractTimezone(value string) string {
	if match := timezoneName.FindString(value); match != "" {
		return match
	}
	lower := strings.ToLower(value)
	for phrase, zone := range map[string]string{
		"new york": "America/New_York", "纽约": "America/New_York",
		"london": "Europe/London", "伦敦": "Europe/London",
		"tokyo": "Asia/Tokyo", "东京": "Asia/Tokyo",
		"beijing": "Asia/Shanghai", "shanghai": "Asia/Shanghai", "北京": "Asia/Shanghai", "上海": "Asia/Shanghai",
		"utc": "UTC", "gmt": "UTC",
	} {
		if strings.Contains(lower, phrase) {
			return zone
		}
	}
	return "Asia/Shanghai"
}

var percentOf = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*%\s*(?:of|的)\s*(\d+(?:\.\d+)?)`)
var calculationParts = regexp.MustCompile(`[0-9+\-*/%().\s]+`)

func extractCalculation(value string) string {
	if match := percentOf.FindStringSubmatch(value); len(match) == 3 {
		return "(" + match[1] + "/100)*" + match[2]
	}
	best := ""
	for _, candidate := range calculationParts.FindAllString(value, -1) {
		candidate = strings.TrimSpace(candidate)
		if len(candidate) > len(best) && containsMathOperator(candidate) {
			best = candidate
		}
	}
	return best
}

func containsMathOperator(value string) bool {
	return strings.ContainsAny(value, "+-*/%")
}
