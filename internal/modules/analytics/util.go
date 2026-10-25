package analytics

import (
	"time"
)

const (
	defaultTrendDays = 14
	maxTrendDays     = 90
)

// clampDays 限制趋势查询窗口。
func clampDays(d int) int {
	if d <= 0 {
		return defaultTrendDays
	}
	if d > maxTrendDays {
		return maxTrendDays
	}
	return d
}

// dayKeys 返回最近 days 天的日期键（升序，UTC）。
func dayKeys(days int, now time.Time) []string {
	out := make([]string, 0, days)
	base := now.UTC().Truncate(24 * time.Hour)
	for i := days - 1; i >= 0; i-- {
		out = append(out, base.AddDate(0, 0, -i).Format("2006-01-02"))
	}
	return out
}
