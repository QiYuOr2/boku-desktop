// 本文件把 `agy --output-format json --print /usage` 的 JSON 报告纯函数映射为 Boku Snapshot。
// 不触碰时钟、文件或进程，完全离线可测。
package antigravity

import (
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"boku/internal/domain"
	"boku/internal/kit"
)

const maxWindowSeconds = 527040 * 60 // 1 闰年，与 agy/cindy 窗口上限一致

type usageReport struct {
	Status   string        `json:"status"`
	NumTurns *int          `json:"num_turns"`
	Error    string        `json:"error"`
	Command  *usageCommand `json:"command"`
}

type usageCommand struct {
	Name string     `json:"name"`
	Data *usageData `json:"data"`
}

type usageData struct {
	Plan   string       `json:"plan"`
	Tier   string       `json:"tier"`
	Groups []usageGroup `json:"groups"`
}

type usageGroup struct {
	Name    string        `json:"name"`
	Buckets []usageBucket `json:"buckets"`
}

type usageBucket struct {
	Window            string   `json:"window"`
	Name              string   `json:"name"`
	RemainingFraction *float64 `json:"remaining_fraction"`
	ResetTime         string   `json:"reset_time"`
	Disabled          bool     `json:"disabled"`
}

type parsedBucket struct {
	remainingPercent int64
	hasReset         bool
	resetsInSeconds  int64
	windowSeconds    int64
	index            int
}

type Adapter struct{}

func NewAdapter() *Adapter { return &Adapter{} }

func (a *Adapter) ProviderID() string { return ProviderID }

func (a *Adapter) Normalize(result domain.FetchResult, panel domain.Panel) (domain.Snapshot, error) {
	var report usageReport
	if err := json.Unmarshal(result.Payload, &report); err != nil {
		return domain.Snapshot{}, badResponse(result, "the response is not a usage JSON report: %v", err)
	}
	if strings.ToUpper(strings.TrimSpace(report.Status)) != "SUCCESS" {
		reason := strings.TrimSpace(report.Error)
		if reason == "" {
			reason = "status=" + strings.TrimSpace(report.Status)
		}
		return domain.Snapshot{}, badResponse(result, "usage report was not successful (%s)", reason)
	}
	if report.NumTurns == nil || *report.NumTurns != 0 {
		return domain.Snapshot{}, badResponse(result, "usage report did not come from a zero-turn CLI command")
	}
	if report.Command == nil || strings.ToLower(strings.TrimSpace(report.Command.Name)) != "usage" || report.Command.Data == nil {
		return domain.Snapshot{}, badResponse(result, "usage report carries no usage command data")
	}

	var primaryBuckets []parsedBucket
	var thirdPartyBuckets []parsedBucket
	var fallbackBuckets []parsedBucket

	for _, group := range report.Command.Data.Groups {
		buckets := parseGroupBuckets(group.Buckets, result.FetchedAt)
		if len(buckets) == 0 {
			continue
		}
		switch classifyGroup(group.Name) {
		case groupGemini:
			if len(primaryBuckets) == 0 {
				primaryBuckets = buckets
			}
		case groupThirdParty:
			if len(thirdPartyBuckets) == 0 {
				thirdPartyBuckets = buckets
			}
		default:
			if len(fallbackBuckets) == 0 {
				fallbackBuckets = buckets
			}
		}
	}

	if len(primaryBuckets) == 0 {
		primaryBuckets = fallbackBuckets
	}
	if len(primaryBuckets) == 0 && len(thirdPartyBuckets) > 0 {
		primaryBuckets = thirdPartyBuckets
		thirdPartyBuckets = nil
	}
	if len(primaryBuckets) == 0 {
		return domain.Snapshot{}, badResponse(result, "usage report carries no active quota buckets")
	}

	values := make(map[string]domain.Value, 10)
	first := primaryBuckets[0]
	values[MetricSessionRemainingPercent] = domain.NumberValue(first.remainingPercent)
	if first.hasReset {
		values[MetricSessionResetsInSeconds] = domain.DurationValue(first.resetsInSeconds)
	}
	if first.windowSeconds > 0 {
		values[MetricSessionWindowSeconds] = domain.DurationValue(first.windowSeconds)
	}

	if len(primaryBuckets) > 1 {
		second := primaryBuckets[1]
		values[MetricLongWindowRemainingPercent] = domain.NumberValue(second.remainingPercent)
		if second.hasReset {
			values[MetricLongWindowResetsInSeconds] = domain.DurationValue(second.resetsInSeconds)
		}
		if second.windowSeconds > 0 {
			values[MetricLongWindowSeconds] = domain.DurationValue(second.windowSeconds)
		}
	}

	if len(thirdPartyBuckets) > 0 {
		tp := thirdPartyBuckets[0]
		values[MetricThirdPartyRemainingPercent] = domain.NumberValue(tp.remainingPercent)
		if tp.hasReset {
			values[MetricThirdPartyResetsInSeconds] = domain.DurationValue(tp.resetsInSeconds)
		}
		if tp.windowSeconds > 0 {
			values[MetricThirdPartyWindowSeconds] = domain.DurationValue(tp.windowSeconds)
		}
	}

	if plan := firstNonEmpty(report.Command.Data.Plan, report.Command.Data.Tier); plan != "" {
		values[MetricPlanName] = domain.TextValue(plan)
	}

	observations, err := kit.BuildObservations(kit.ObservationSpec{
		RequestedKeys:        panel.MetricKeys,
		AllMetrics:           Metrics(),
		OptionalKeys:         OptionalMetricKeys(),
		Lookup:               Metric,
		FilterEmptyToPresent: true,
	}, values, result.FetchedAt)
	if err != nil {
		return domain.Snapshot{}, badResponse(result, "%v", err)
	}

	snapshot := domain.Snapshot{
		PanelID:      panel.ID,
		ProviderID:   kit.ProviderIDOf(result, ProviderID),
		ObservedAt:   result.FetchedAt,
		Status:       domain.StatusOK,
		Observations: observations,
	}
	if err := snapshot.Validate(); err != nil {
		return domain.Snapshot{}, badResponse(result, "%v", err)
	}
	return snapshot, nil
}

type groupKind uint8

const (
	groupOther groupKind = iota
	groupGemini
	groupThirdParty
)

func classifyGroup(name string) groupKind {
	n := strings.ToLower(strings.TrimSpace(name))
	switch {
	case n == "gemini" || n == "gemini models":
		return groupGemini
	case strings.Contains(n, "claude") || strings.Contains(n, "gpt"):
		return groupThirdParty
	default:
		return groupOther
	}
}

func parseGroupBuckets(raw []usageBucket, fetchedAt time.Time) []parsedBucket {
	out := make([]parsedBucket, 0, len(raw))
	for i, b := range raw {
		if b.Disabled || b.RemainingFraction == nil {
			continue
		}
		f := *b.RemainingFraction
		if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > 1 {
			continue
		}
		period := strings.TrimSpace(b.Window)
		if period == "" {
			period = strings.TrimSpace(b.Name)
		}
		if period == "" {
			continue
		}
		pct := int64(math.Round(f * 100))
		pct = max(int64(0), min(int64(100), pct))

		item := parsedBucket{
			remainingPercent: pct,
			windowSeconds:    parseWindowSeconds(period),
			index:            i,
		}
		if rawReset := strings.TrimSpace(b.ResetTime); rawReset != "" {
			if resetAt, err := time.Parse(time.RFC3339, rawReset); err == nil {
				item.hasReset = true
				item.resetsInSeconds = max(int64(0), int64(resetAt.Sub(fetchedAt).Seconds()))
			}
		}
		out = append(out, item)
	}
	// 短窗口（如 5h）优先作为主窗口，长窗口（如 weekly/7d）作为次窗口；无周期长度的排在后面保持原序。
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].windowSeconds, out[j].windowSeconds
		if a > 0 && b > 0 && a != b {
			return a < b
		}
		if (a > 0) != (b > 0) {
			return a > 0
		}
		return out[i].index < out[j].index
	})
	return out
}

func parseWindowSeconds(period string) int64 {
	key := strings.ToLower(strings.TrimSpace(period))
	switch key {
	case "hourly":
		return 3600
	case "daily":
		return 86400
	case "weekly":
		return 7 * 86400
	}
	// 解析如 "5h"、"30m"、"7d"、"2w" 等格式。
	i := 0
	for i < len(key) && key[i] >= '0' && key[i] <= '9' {
		i++
	}
	if i == 0 || i > 6 {
		return 0
	}
	n, err := strconv.ParseInt(key[:i], 10, 64)
	if err != nil || n <= 0 {
		return 0
	}
	unit := strings.TrimSpace(key[i:])
	var unitSeconds int64
	switch unit {
	case "m", "min", "mins", "minute", "minutes":
		unitSeconds = 60
	case "h", "hr", "hrs", "hour", "hours":
		unitSeconds = 3600
	case "d", "day", "days":
		unitSeconds = 86400
	case "w", "wk", "week", "weeks":
		unitSeconds = 7 * 86400
	default:
		return 0
	}
	total := n * unitSeconds
	if total < 60 || total > maxWindowSeconds {
		return 0
	}
	return total
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func badResponse(result domain.FetchResult, format string, args ...any) error {
	return kit.BadResponse(result, ProviderID, format, args...)
}

var _ domain.Adapter = (*Adapter)(nil)
