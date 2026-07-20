package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/openkitty-project/openkitty-light/internal/agent"
)

type DateTime struct {
	now func() time.Time
}

func NewDateTime(now func() time.Time) *DateTime {
	if now == nil {
		now = time.Now
	}
	return &DateTime{now: now}
}

func (d *DateTime) Spec() agent.ToolSpec {
	return agent.ToolSpec{
		Name:        "datetime",
		Description: "查询当前日期时间、星期或转换时区 / Get current date and time or convert an RFC3339 timestamp to an IANA timezone.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"timezone": map[string]any{
					"type":        "string",
					"description": "IANA 时区，例如 Asia/Shanghai、America/New_York；默认 Asia/Shanghai",
				},
				"time": map[string]any{
					"type":        "string",
					"description": "可选 RFC3339 时间；不填表示查询当前时间",
				},
			},
		},
	}
}

func (d *DateTime) Run(ctx context.Context, arguments map[string]any) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	zone := normalizeTimezone(stringArgument(arguments, "timezone"))
	location, err := time.LoadLocation(zone)
	if err != nil {
		return "", fmt.Errorf("invalid IANA timezone %q", zone)
	}
	value := d.now()
	if raw := stringArgument(arguments, "time"); raw != "" {
		value, err = time.Parse(time.RFC3339, raw)
		if err != nil {
			return "", fmt.Errorf("time must be RFC3339: %w", err)
		}
	}
	value = value.In(location)
	_, offsetSeconds := value.Zone()
	payload := map[string]any{
		"timezone":   zone,
		"datetime":   value.Format(time.RFC3339),
		"date":       value.Format("2006-01-02"),
		"time":       value.Format("15:04:05"),
		"weekday":    value.Weekday().String(),
		"weekday_zh": chineseWeekday(value.Weekday()),
		"utc_offset": formatUTCOffset(offsetSeconds),
	}
	body, _ := json.Marshal(payload)
	return string(body), nil
}

func normalizeTimezone(value string) string {
	if value == "" {
		return "Asia/Shanghai"
	}
	aliases := map[string]string{
		"beijing": "Asia/Shanghai", "shanghai": "Asia/Shanghai", "北京时间": "Asia/Shanghai", "北京": "Asia/Shanghai", "上海": "Asia/Shanghai",
		"tokyo": "Asia/Tokyo", "东京": "Asia/Tokyo",
		"new york": "America/New_York", "纽约": "America/New_York",
		"london": "Europe/London", "伦敦": "Europe/London",
		"utc": "UTC", "gmt": "UTC",
	}
	if resolved, ok := aliases[strings.ToLower(strings.TrimSpace(value))]; ok {
		return resolved
	}
	return strings.TrimSpace(value)
}

func chineseWeekday(day time.Weekday) string {
	return [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}[day]
}

func formatUTCOffset(seconds int) string {
	sign := "+"
	if seconds < 0 {
		sign = "-"
		seconds = -seconds
	}
	return fmt.Sprintf("%s%02d:%02d", sign, seconds/3600, seconds%3600/60)
}
