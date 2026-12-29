// 本文件负责将 Tokens.ci /api/v1/users/{username}/daily?period=all 原始 JSON
// 纯函数映射为 Dataset 与「月 / 年 / 全部」聚合视图，不触碰时钟、文件或网络。
package tokensci

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	contract "boku/internal/contract/tokensci"
	"boku/internal/domain"
)

type wireDailyResponse struct {
	Username string           `json:"username"`
	Period   string           `json:"period"`
	Daily    *[]wireDailyItem `json:"daily"`
}

type wireDailyItem struct {
	Date           string              `json:"date"`
	Tokens         *float64            `json:"tokens"`
	Cost           *float64            `json:"cost"`
	TokenBreakdown *wireTokenBreakdown `json:"tokenBreakdown"`
}

type wireTokenBreakdown struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead"`
	CacheWrite float64 `json:"cacheWrite"`
	Reasoning  float64 `json:"reasoning"`
}

type wireModelsResponse struct {
	Username string            `json:"username"`
	Period   string            `json:"period"`
	Models   *[]wireModelEntry `json:"models"`
}

type wireModelEntry struct {
	Model  string   `json:"model"`
	Tokens *float64 `json:"tokens"`
	Cost   *float64 `json:"cost"`
}

// ParseDailyResponse 校验并解析 Tokens.ci 日级用量 JSON；畸形响应返回 ErrProviderBadResponse 而非 0。
func ParseDailyResponse(payload []byte, endpoint string, httpStatus int, fetchedAt time.Time) (Dataset, error) {
	var raw wireDailyResponse
	if err := json.Unmarshal(payload, &raw); err != nil {
		return Dataset{}, badResponse(endpoint, httpStatus, payload, "invalid tokens.ci json: %v", err)
	}
	username := strings.TrimSpace(raw.Username)
	if username == "" {
		return Dataset{}, badResponse(endpoint, httpStatus, payload, "missing username field")
	}
	if raw.Daily == nil {
		return Dataset{}, badResponse(endpoint, httpStatus, payload, "missing daily array")
	}

	days := make([]DailyRecord, 0, len(*raw.Daily))
	for i, item := range *raw.Daily {
		dateStr := strings.TrimSpace(item.Date)
		if _, err := time.Parse("2006-01-02", dateStr); err != nil {
			return Dataset{}, badResponse(endpoint, httpStatus, payload, "invalid date at daily[%d]: %q", i, item.Date)
		}
		if item.Tokens == nil || math.IsNaN(*item.Tokens) || math.IsInf(*item.Tokens, 0) || *item.Tokens < 0 {
			return Dataset{}, badResponse(endpoint, httpStatus, payload, "invalid tokens at daily[%d]", i)
		}
		var costVal float64
		if item.Cost != nil {
			if math.IsNaN(*item.Cost) || math.IsInf(*item.Cost, 0) || *item.Cost < 0 {
				return Dataset{}, badResponse(endpoint, httpStatus, payload, "invalid cost at daily[%d]", i)
			}
			costVal = *item.Cost
		}
		var bd Breakdown
		if item.TokenBreakdown != nil {
			if err := validateBreakdown(*item.TokenBreakdown); err != nil {
				return Dataset{}, badResponse(endpoint, httpStatus, payload, "invalid breakdown at daily[%d]: %v", i, err)
			}
			bd = Breakdown{
				Input:      int64(math.Round(item.TokenBreakdown.Input)),
				Output:     int64(math.Round(item.TokenBreakdown.Output)),
				CacheRead:  int64(math.Round(item.TokenBreakdown.CacheRead)),
				CacheWrite: int64(math.Round(item.TokenBreakdown.CacheWrite)),
				Reasoning:  int64(math.Round(item.TokenBreakdown.Reasoning)),
			}
		}
		days = append(days, DailyRecord{
			Date:      dateStr,
			Tokens:    int64(math.Round(*item.Tokens)),
			CostMinor: int64(math.Round(costVal * 100)),
			Breakdown: bd,
		})
	}

	sort.Slice(days, func(i, j int) bool { return days[i].Date < days[j].Date })
	return Dataset{
		Username:  username,
		FetchedAt: fetchedAt.UTC(),
		Days:      days,
	}, nil
}

// ParseModelsResponse 校验并解析 Tokens.ci 模型分布 JSON；畸形响应返回 ErrProviderBadResponse。
func ParseModelsResponse(payload []byte, endpoint string, httpStatus int) ([]ModelUsage, error) {
	var raw wireModelsResponse
	if err := json.Unmarshal(payload, &raw); err != nil {
		return nil, badResponse(endpoint, httpStatus, payload, "invalid tokens.ci models json: %v", err)
	}
	if strings.TrimSpace(raw.Username) == "" {
		return nil, badResponse(endpoint, httpStatus, payload, "missing username field")
	}
	if raw.Models == nil {
		return nil, badResponse(endpoint, httpStatus, payload, "missing models array")
	}

	models := make([]ModelUsage, 0, len(*raw.Models))
	for i, item := range *raw.Models {
		name := strings.TrimSpace(item.Model)
		if name == "" {
			return nil, badResponse(endpoint, httpStatus, payload, "empty model name at models[%d]", i)
		}
		if item.Tokens == nil || math.IsNaN(*item.Tokens) || math.IsInf(*item.Tokens, 0) || *item.Tokens < 0 {
			return nil, badResponse(endpoint, httpStatus, payload, "invalid tokens at models[%d]", i)
		}
		var costVal float64
		if item.Cost != nil {
			if math.IsNaN(*item.Cost) || math.IsInf(*item.Cost, 0) || *item.Cost < 0 {
				return nil, badResponse(endpoint, httpStatus, payload, "invalid cost at models[%d]", i)
			}
			costVal = *item.Cost
		}
		models = append(models, ModelUsage{
			Model:     name,
			Tokens:    int64(math.Round(*item.Tokens)),
			CostMinor: int64(math.Round(costVal * 100)),
		})
	}

	sort.Slice(models, func(i, j int) bool {
		if models[i].Tokens != models[j].Tokens {
			return models[i].Tokens > models[j].Tokens
		}
		if models[i].CostMinor != models[j].CostMinor {
			return models[i].CostMinor > models[j].CostMinor
		}
		return models[i].Model < models[j].Model
	})
	return models, nil
}

func validateBreakdown(b wireTokenBreakdown) error {
	for _, v := range []float64{b.Input, b.Output, b.CacheRead, b.CacheWrite, b.Reasoning} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return fmt.Errorf("negative or non-finite count")
		}
	}
	return nil
}

func badResponse(endpoint string, httpStatus int, payload []byte, format string, args ...any) error {
	return &domain.BadResponseError{
		ProviderID: contract.ProviderID,
		Endpoint:   endpoint,
		HTTPStatus: httpStatus,
		Reason:     fmt.Sprintf(format, args...),
		Snippet:    domain.Snippet(payload),
	}
}

// Summarize 按「月（近 30 天柱图）/ 年（近 52 周热力图）/ 全部（总量与模型排名）」聚合为卡片视图摘要。
func Summarize(data Dataset, period Period, now time.Time) PeriodSummary {
	if !period.Valid() {
		period = PeriodMonth
	}
	localNow := now.Local()
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, time.UTC)

	switch period {
	case PeriodYear:
		return summarizeYear(data.Days, today)
	case PeriodAll:
		return summarizeAll(data.Days, data.Models, today)
	default:
		return summarizeMonth(data.Days, today)
	}
}

func summarizeMonth(days []DailyRecord, today time.Time) PeriodSummary {
	const span = 30
	start := today.AddDate(0, 0, -(span - 1))
	byDate := make(map[string]DailyRecord, len(days))
	for _, d := range days {
		byDate[d.Date] = d
	}

	summary := PeriodSummary{
		Period:    PeriodMonth,
		StartDate: start.Format("2006-01-02"),
		EndDate:   today.Format("2006-01-02"),
		Bars:      make([]BarPoint, span),
	}
	var maxTokens int64
	for i := 0; i < span; i++ {
		day := start.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		rec, ok := byDate[key]
		if ok && rec.Tokens > 0 {
			summary.TotalTokens += rec.Tokens
			summary.TotalCostMinor += rec.CostMinor
			summary.ActiveDays++
			addBreakdown(&summary.Breakdown, rec.Breakdown)
			if rec.Tokens > maxTokens {
				maxTokens = rec.Tokens
			}
		}
		summary.Bars[i] = BarPoint{
			Label:      day.Format("01-02"),
			Tokens:     rec.Tokens,
			CostMinor:  rec.CostMinor,
			ActiveDays: boolToInt(ok && rec.Tokens > 0),
			Tooltip:    formatDayTooltip(day.Format("01-02"), rec.Tokens, rec.CostMinor),
		}
	}
	if summary.ActiveDays > 0 {
		summary.DailyAverage = summary.TotalTokens / int64(summary.ActiveDays)
	}
	for i := range summary.Bars {
		isToday := i == span-1 && summary.Bars[i].Tokens > 0
		isPeak := maxTokens > 0 && summary.Bars[i].Tokens == maxTokens
		summary.Bars[i].Highlight = isToday || isPeak
	}
	return summary
}

func summarizeYear(days []DailyRecord, today time.Time) PeriodSummary {
	const weeks = 52
	weekdayOffset := (int(today.Weekday()) + 6) % 7
	currentMonday := today.AddDate(0, 0, -weekdayOffset)
	startMonday := currentMonday.AddDate(0, 0, -(weeks-1)*7)
	startKey := startMonday.Format("2006-01-02")
	endKey := today.Format("2006-01-02")

	summary := PeriodSummary{
		Period:    PeriodYear,
		StartDate: startKey,
		EndDate:   endKey,
	}
	byDate := make(map[string]DailyRecord, len(days))
	activeVals := make([]int64, 0, len(days))
	for _, d := range days {
		if d.Tokens <= 0 || d.Date < startKey || d.Date > endKey {
			continue
		}
		summary.TotalTokens += d.Tokens
		summary.TotalCostMinor += d.CostMinor
		summary.ActiveDays++
		addBreakdown(&summary.Breakdown, d.Breakdown)
		byDate[d.Date] = d
		activeVals = append(activeVals, d.Tokens)
	}
	if summary.ActiveDays > 0 {
		summary.DailyAverage = summary.TotalTokens / int64(summary.ActiveDays)
	}
	summary.HeatWeeks = buildHeatWeeks(byDate, activeVals, today, weeks)
	return summary
}

func summarizeAll(days []DailyRecord, models []ModelUsage, _ time.Time) PeriodSummary {
	summary := PeriodSummary{Period: PeriodAll}
	for _, d := range days {
		if d.Tokens <= 0 {
			continue
		}
		if summary.StartDate == "" || d.Date < summary.StartDate {
			summary.StartDate = d.Date
		}
		if d.Date > summary.EndDate {
			summary.EndDate = d.Date
		}
		summary.TotalTokens += d.Tokens
		summary.TotalCostMinor += d.CostMinor
		summary.ActiveDays++
		addBreakdown(&summary.Breakdown, d.Breakdown)
	}
	if summary.ActiveDays > 0 {
		summary.DailyAverage = summary.TotalTokens / int64(summary.ActiveDays)
	}
	summary.Models = buildModelRanks(models, summary.TotalTokens)
	return summary
}

func buildModelRanks(models []ModelUsage, fallbackTotal int64) []ModelRank {
	if len(models) == 0 {
		return nil
	}
	sorted := make([]ModelUsage, 0, len(models))
	var modelTotal int64
	for _, m := range models {
		if m.Tokens <= 0 || strings.TrimSpace(m.Model) == "" {
			continue
		}
		sorted = append(sorted, m)
		modelTotal += m.Tokens
	}
	if len(sorted) == 0 {
		return nil
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Tokens != sorted[j].Tokens {
			return sorted[i].Tokens > sorted[j].Tokens
		}
		if sorted[i].CostMinor != sorted[j].CostMinor {
			return sorted[i].CostMinor > sorted[j].CostMinor
		}
		return sorted[i].Model < sorted[j].Model
	})
	denom := modelTotal
	if denom <= 0 {
		denom = fallbackTotal
	}
	ranks := make([]ModelRank, 0, len(sorted))
	for _, m := range sorted {
		pct := 0
		if denom > 0 {
			pct = int((m.Tokens*100 + denom/2) / denom)
			if pct > 100 {
				pct = 100
			}
		}
		ranks = append(ranks, ModelRank{
			Model:     m.Model,
			Tokens:    m.Tokens,
			CostMinor: m.CostMinor,
			SharePct:  pct,
			Tooltip:   fmt.Sprintf("%s  %s  %s  %d%%", m.Model, FormatTokens(m.Tokens), FormatUSDMinor(m.CostMinor), pct),
		})
	}
	return ranks
}

// buildHeatWeeks 生成以 today 所在周结尾的最近 weeks 周热力图矩阵（每列周一到周日 7 格），
// 采用活跃日分位数分档（1..4），避免单日极端峰值把其余日期压成同一淡色。
func buildHeatWeeks(byDate map[string]DailyRecord, activeVals []int64, today time.Time, weeks int) [][]HeatCell {
	if weeks <= 0 {
		return nil
	}
	sorted := append([]int64(nil), activeVals...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	var q1, q2, q3 int64
	if n := len(sorted); n > 0 {
		q1 = sorted[n/4]
		q2 = sorted[n/2]
		q3 = sorted[(n*3)/4]
	}

	// 将今天对齐到所在周的周一（Monday=0 .. Sunday=6）。
	weekdayOffset := (int(today.Weekday()) + 6) % 7
	currentMonday := today.AddDate(0, 0, -weekdayOffset)
	startMonday := currentMonday.AddDate(0, 0, -(weeks-1)*7)

	cols := make([][]HeatCell, weeks)
	for w := 0; w < weeks; w++ {
		col := make([]HeatCell, 7)
		for d := 0; d < 7; d++ {
			day := startMonday.AddDate(0, 0, w*7+d)
			if day.After(today) {
				col[d] = HeatCell{Future: true}
				continue
			}
			key := day.Format("2006-01-02")
			rec := byDate[key]
			lvl := heatLevel(rec.Tokens, q1, q2, q3)
			col[d] = HeatCell{
				Date:      key,
				Tokens:    rec.Tokens,
				CostMinor: rec.CostMinor,
				Level:     lvl,
				Tooltip:   formatDayTooltip(key, rec.Tokens, rec.CostMinor),
			}
		}
		cols[w] = col
	}
	return cols
}

func heatLevel(tokens, q1, q2, q3 int64) int {
	if tokens <= 0 {
		return 0
	}
	switch {
	case tokens >= q3 && q3 > 0:
		return 4
	case tokens >= q2 && q2 > 0:
		return 3
	case tokens >= q1 && q1 > 0:
		return 2
	default:
		return 1
	}
}

func addBreakdown(dst *Breakdown, src Breakdown) {
	dst.Input += src.Input
	dst.Output += src.Output
	dst.CacheRead += src.CacheRead
	dst.CacheWrite += src.CacheWrite
	dst.Reasoning += src.Reasoning
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func formatDayTooltip(label string, tokens, costMinor int64) string {
	if tokens <= 0 {
		return label + "  无记录"
	}
	return fmt.Sprintf("%s  %s  %s", label, FormatTokens(tokens), FormatUSDMinor(costMinor))
}

// FormatTokens 将整数 Token 总量格式化为简洁可读缩写（如 42.3B、856.2M、12.4K、850）。
func FormatTokens(n int64) string {
	if n < 0 {
		return "0"
	}
	switch {
	case n >= 1_000_000_000_000:
		return formatScaled(float64(n)/1e12, "T")
	case n >= 1_000_000_000:
		return formatScaled(float64(n)/1e9, "B")
	case n >= 1_000_000:
		return formatScaled(float64(n)/1e6, "M")
	case n >= 1_000:
		return formatScaled(float64(n)/1e3, "K")
	default:
		return fmt.Sprintf("%d", n)
	}
}

func formatScaled(v float64, unit string) string {
	switch {
	case v >= 100:
		return fmt.Sprintf("%.0f%s", v, unit)
	case v >= 10:
		return fmt.Sprintf("%.1f%s", v, unit)
	default:
		return fmt.Sprintf("%.2f%s", v, unit)
	}
}

// FormatUSDMinor 将美元分（整数最小单位）格式化为带千分位的美元文本（如 $17,204.65）。
func FormatUSDMinor(minor int64) string {
	if minor < 0 {
		minor = 0
	}
	dollars := minor / 100
	cents := minor % 100
	return "$" + formatWithCommas(dollars) + fmt.Sprintf(".%02d", cents)
}

func formatWithCommas(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}
