// 本文件把 GitHub Enhanced Billing Platform 的个人用量汇总响应映射为领域快照。
// 纯函数：不碰网络、时钟，每种情况都有 fixture。缺少 usageItems 视为坏响应，绝不当作 0。
package githubactions

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"boku/internal/domain"
	"boku/internal/kit"
)

const (
	freeIncludedMinutes int64 = 2000
	proIncludedMinutes  int64 = 3000
)

type summaryResponse struct {
	Plan       string      `json:"plan"`
	User       string      `json:"user"`
	UsageItems []usageItem `json:"usageItems"`
}

type usageItem struct {
	Product          string   `json:"product"`
	SKU              string   `json:"sku"`
	UnitType         string   `json:"unitType"`
	GrossQuantity    *float64 `json:"grossQuantity"`
	DiscountQuantity *float64 `json:"discountQuantity"`
	NetQuantity      *float64 `json:"netQuantity"`
	NetAmount        *float64 `json:"netAmount"`
}

type Adapter struct{}

func NewAdapter() *Adapter { return &Adapter{} }

func (a *Adapter) ProviderID() string { return ProviderID }

func (a *Adapter) Normalize(result domain.FetchResult, panel domain.Panel) (domain.Snapshot, error) {
	var payload summaryResponse
	if err := json.Unmarshal(result.Payload, &payload); err != nil {
		return domain.Snapshot{}, badResponse(result, "the response is not the billing summary shape: %v", err)
	}
	if payload.UsageItems == nil {
		return domain.Snapshot{}, badResponse(result, "the response has no usageItems array")
	}

	var usedMinutes float64
	var netCents int64
	for _, item := range payload.UsageItems {
		if !strings.EqualFold(strings.TrimSpace(item.Product), "actions") {
			continue
		}
		if item.NetAmount != nil {
			if math.IsNaN(*item.NetAmount) || math.IsInf(*item.NetAmount, 0) || *item.NetAmount < 0 {
				return domain.Snapshot{}, badResponse(result, "an Actions usage item has an invalid netAmount")
			}
			netCents += int64(math.Round(*item.NetAmount * 100))
		}
		if !strings.EqualFold(strings.TrimSpace(item.UnitType), "minutes") {
			continue
		}
		if item.GrossQuantity == nil || math.IsNaN(*item.GrossQuantity) || math.IsInf(*item.GrossQuantity, 0) || *item.GrossQuantity < 0 {
			return domain.Snapshot{}, badResponse(result, "an Actions minutes item has no valid grossQuantity")
		}
		usedMinutes += *item.GrossQuantity
	}

	included := includedMinutesForPlan(payload.Plan)
	usedRounded := int64(math.Round(usedMinutes))
	usedPercent := 100 * usedMinutes / float64(included)

	values := map[string]domain.Value{
		MetricActionsRemainingPercent: domain.NumberValue(remaining(usedPercent)),
		MetricActionsUsedSeconds:      domain.DurationValue(usedRounded * 60),
		MetricActionsIncludedSeconds:  domain.DurationValue(included * 60),
	}
	if plan := strings.TrimSpace(payload.Plan); plan != "" {
		values[MetricPlanName] = domain.TextValue(plan)
	}
	if !result.FetchedAt.IsZero() {
		resetsIn, windowSec := monthWindow(result.FetchedAt.UTC())
		values[MetricActionsResetsInSeconds] = domain.DurationValue(resetsIn)
		values[MetricActionsWindowSeconds] = domain.DurationValue(windowSec)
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

	message := ""
	if netCents > 0 {
		message = fmt.Sprintf("本月超额计费 %s", kit.FormatMoney(netCents, "USD", 2))
	}

	snapshot := domain.Snapshot{
		PanelID:      panel.ID,
		ProviderID:   kit.ProviderIDOf(result, ProviderID),
		ObservedAt:   result.FetchedAt,
		Status:       domain.StatusOK,
		Message:      message,
		Observations: observations,
	}
	if err := snapshot.Validate(); err != nil {
		return domain.Snapshot{}, badResponse(result, "%v", err)
	}
	return snapshot, nil
}

func includedMinutesForPlan(plan string) int64 {
	if strings.EqualFold(strings.TrimSpace(plan), "pro") {
		return proIncludedMinutes
	}
	return freeIncludedMinutes
}

func remaining(used float64) int64 {
	rounded := int64(math.Round(used))
	if rounded < 0 {
		rounded = 0
	}
	if rounded > 100 {
		rounded = 100
	}
	return 100 - rounded
}

// monthWindow 计算当前 UTC 自然月的周期长度和距离下月 1 日 00:00 UTC 的秒数。
func monthWindow(at time.Time) (resetsIn, windowSec int64) {
	start := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, time.UTC)
	next := start.AddDate(0, 1, 0)
	resetsIn = int64(next.Sub(at).Seconds())
	if resetsIn < 0 {
		resetsIn = 0
	}
	windowSec = int64(next.Sub(start).Seconds())
	return resetsIn, windowSec
}

func badResponse(result domain.FetchResult, format string, args ...any) error {
	return kit.BadResponse(result, ProviderID, format, args...)
}

var _ domain.Adapter = (*Adapter)(nil)
