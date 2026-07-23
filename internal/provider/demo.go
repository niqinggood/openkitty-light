package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/niqinggood/openkitty-light/internal/agent"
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

	// Route explicit advisory/allocation prompts before arithmetic extraction so
	// an English horizon such as "5-year" is not mistaken for subtraction.
	if isInvestmentRequest(input, lower) {
		return demoInvestmentReply(input, lower, english), nil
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
		"This is the key-free demo model. It can demonstrate weather, search, datetime, calculator, and an educational investment-advisor example. Configure a real model for free-form Skill workflows.",
		"当前是免密钥演示模型，可以展示天气、搜索、日期时间、计算器和教学型投资顾问示例。配置真实模型后可使用更自由的 Skill 工作流。")}, nil
}

func isInvestmentRequest(input, lower string) bool {
	return containsAny(input, "投资顾问", "投资建议", "资产配置", "理财建议", "投资组合", "风险偏好", "基金配置") ||
		containsAny(lower, "investment advisor", "investment advice", "asset allocation", "portfolio allocation", "risk tolerance", "financial plan")
}

func demoInvestmentReply(input, lower string, english bool) agent.ModelReply {
	profile := ""
	allocation := [4]int{}
	switch {
	case containsAny(input, "保守", "谨慎", "低风险") || containsAny(lower, "conservative", "cautious", "low risk"):
		profile = choose(english, "conservative", "保守型")
		allocation = [4]int{30, 55, 10, 5}
	case containsAny(input, "激进", "进取", "成长型", "高风险") || containsAny(lower, "aggressive", "growth", "high risk"):
		profile = choose(english, "growth", "成长型")
		allocation = [4]int{10, 25, 55, 10}
	case containsAny(input, "稳健", "平衡", "中等风险") || containsAny(lower, "balanced", "moderate risk", "moderate"):
		profile = choose(english, "balanced", "稳健型")
		allocation = [4]int{20, 45, 25, 10}
	default:
		return agent.ModelReply{Content: choose(english,
			"I can provide an educational investment plan, but not guaranteed returns or personalized trade instructions. Please reply with these five items in one message:\n\n1. Investable amount and currency\n2. Goal and time horizon\n3. Liquidity needs during that period\n4. Maximum temporary loss you could tolerate\n5. Whether you have an adequate emergency reserve or high-interest debt\n\nDo not send account numbers, identity documents, or credentials. I will then provide a diversified example, its risks, and a review checklist.",
			"我可以提供教学型投资规划，但不会承诺收益或给出个性化交易指令。请在一条消息里告诉我这 5 项：\n\n1. 可投资金额与币种\n2. 投资目标与预计持有时间\n3. 期间的流动性需求\n4. 能承受的最大暂时亏损\n5. 是否已有足够的应急备用金，或仍有高息负债\n\n请勿发送账户、证件或密钥。信息齐全后，我会给出分散配置示例、主要风险和复查清单。")}
	}

	if english {
		return agent.ModelReply{Content: fmt.Sprintf("Educational example only—not personalized financial advice, a return promise, or a trade instruction. This Demo response does not use live market data.\n\n**Detected profile:** %s (inferred only from this message)\n\n**Illustrative allocation:**\n- Cash and cash equivalents: %d%%\n- High-quality fixed income: %d%%\n- Diversified broad-market equities: %d%%\n- Gold or other diversifiers: %d%%\n\n**Why this shape:** liquidity and fixed income reduce short-horizon pressure; equities provide long-term growth exposure; the diversifier may reduce concentration but can also lose value. Consider staged contributions and review on a fixed schedule or after a material allocation drift.\n\nBefore acting, confirm your emergency reserve, expensive debt, taxes, product fees, and actual loss capacity. Use a real model plus current sources to compare specific products, and consult a qualified local professional for consequential decisions.", profile, allocation[0], allocation[1], allocation[2], allocation[3])}
	}
	return agent.ModelReply{Content: fmt.Sprintf("仅供教学示例，不是个性化投资建议、收益承诺或交易指令；Demo 回答不使用实时行情。\n\n**识别画像：**%s（仅依据本条消息中的关键词）\n\n**示例配置：**\n- 现金及货币类：%d%%\n- 高信用质量固定收益类：%d%%\n- 分散的宽基权益类：%d%%\n- 黄金等其他分散资产：%d%%\n\n**这样配置的原因：**现金和固定收益用于降低短期资金压力，权益提供长期增长敞口，分散资产用于减少单一市场集中度，但每一类都可能亏损。可以考虑分批投入，并按固定周期或配置明显偏离时复查。\n\n行动前请确认应急备用金、高息负债、税务、产品费用和真实亏损承受能力。比较具体产品时应使用真实模型与当前来源；重大决策请咨询了解你完整情况的当地持牌专业人士。", profile, allocation[0], allocation[1], allocation[2], allocation[3])}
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
