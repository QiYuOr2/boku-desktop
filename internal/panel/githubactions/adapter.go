// 本文件把 GitHub Enhanced Billing Platform 的个人用量明细响应映射为领域快照。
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
	// GitHub 个人账号月度包含额度（2026 Enhanced Billing 口径）：
	// Free: Compute $12.00 + Storage 0.5 GB；Pro: Compute $18.00 + Storage 1.0 GB。
	freeIncludedComputeCents int64 = 1200
	proIncludedComputeCents  int64 = 1800
	freeIncludedStorageBytes int64 = 500_000_000
	proIncludedStorageBytes  int64 = 1_000_000_000
	bytesPerDecimalGB              = 1_000_000_000.0
	defaultMonthHours              = 720.0
)

type usageReportResponse struct {
	Plan        string      `json:"plan"`
	User        string      `json:"user"`
	PublicRepos []string    `json:"publicRepos"`
	UsageItems  []usageItem `json:"usageItems"`
}

type usageItem struct {
	Date             string   `json:"date"`
	Product          string   `json:"product"`
	SKU              string   `json:"sku"`
	UnitType         string   `json:"unitType"`
	RepositoryName   string   `json:"repositoryName"`
	Quantity         *float64 `json:"quantity"`
	GrossQuantity    *float64 `json:"grossQuantity"`
	GrossAmount      *float64 `json:"grossAmount"`
	DiscountQuantity *float64 `json:"discountQuantity"`
	DiscountAmount   *float64 `json:"discountAmount"`
	NetQuantity      *float64 `json:"netQuantity"`
	NetAmount        *float64 `json:"netAmount"`
}

func (u usageItem) resolvedQuantity() *float64 {
	if u.Quantity != nil {
		return u.Quantity
	}
	return u.GrossQuantity
}

type Adapter struct{}

func NewAdapter() *Adapter { return &Adapter{} }

func (a *Adapter) ProviderID() string { return ProviderID }

func (a *Adapter) Normalize(result domain.FetchResult, panel domain.Panel) (domain.Snapshot, error) {
	var payload usageReportResponse
	if err := json.Unmarshal(result.Payload, &payload); err != nil {
		return domain.Snapshot{}, badResponse(result, "the response is not the billing usage shape: %v", err)
	}
	if payload.UsageItems == nil {
		return domain.Snapshot{}, badResponse(result, "the response has no usageItems array")
	}

	publicSet := make(map[string]struct{}, len(payload.PublicRepos))
	for _, repo := range payload.PublicRepos {
		if trimmed := strings.ToLower(strings.TrimSpace(repo)); trimmed != "" {
			publicSet[trimmed] = struct{}{}
		}
	}

	var computeUsedUSD float64
	var storageGBHours float64
	var netCents int64

	for _, item := range payload.UsageItems {
		if !strings.EqualFold(strings.TrimSpace(item.Product), "actions") {
			continue
		}
		var itemNet float64
		if item.NetAmount != nil {
			if !validNonNegative(*item.NetAmount) {
				return domain.Snapshot{}, badResponse(result, "an Actions usage item has an invalid netAmount")
			}
			itemNet = *item.NetAmount
			netCents += int64(math.Round(itemNet * 100))
		}

		switch {
		case isComputeUnit(item.UnitType):
			if item.GrossAmount == nil || !validNonNegative(*item.GrossAmount) {
				return domain.Snapshot{}, badResponse(result, "an Actions compute item has no valid grossAmount")
			}
			// 公开仓库的标准免费 runner 费用会被 100% 抵扣，不消耗个人月度包含额度；
			// 若在公开仓库使用了计费 larger runner（netAmount > 0）则仍计入。
			if isPublicRepo(item.RepositoryName, publicSet) && itemNet == 0 {
				continue
			}
			computeUsedUSD += *item.GrossAmount

		case isStorageUnit(item.UnitType):
			qty := item.resolvedQuantity()
			if qty == nil || !validNonNegative(*qty) {
				return domain.Snapshot{}, badResponse(result, "an Actions storage item has no valid quantity")
			}
			storageGBHours += *qty
		}
	}

	includedComputeCents, includedStorageBytes := includedAllowanceForPlan(payload.Plan)
	computeUsedCents := int64(math.Round(computeUsedUSD * 100))
	computeUsedPercent := 100 * computeUsedUSD / (float64(includedComputeCents) / 100.0)

	monthHours := defaultMonthHours
	var resetsIn, windowSec int64
	hasWindow := !result.FetchedAt.IsZero()
	if hasWindow {
		resetsIn, windowSec = monthWindow(result.FetchedAt.UTC())
		if windowSec > 0 {
			monthHours = float64(windowSec) / 3600.0
		}
	}

	storageUsedGB := storageGBHours / monthHours
	storageUsedBytes := int64(math.Round(storageUsedGB * bytesPerDecimalGB))
	storageUsedPercent := 100 * float64(storageUsedBytes) / float64(includedStorageBytes)

	values := map[string]domain.Value{
		MetricActionsRemainingPercent:        domain.NumberValue(remaining(computeUsedPercent)),
		MetricActionsComputeUsedMinor:        domain.NumberValue(computeUsedCents),
		MetricActionsComputeIncludedMinor:    domain.NumberValue(includedComputeCents),
		MetricActionsStorageRemainingPercent: domain.NumberValue(remaining(storageUsedPercent)),
		MetricActionsStorageUsedBytes:        domain.NumberValue(storageUsedBytes),
		MetricActionsStorageIncludedBytes:    domain.NumberValue(includedStorageBytes),
	}
	if plan := strings.TrimSpace(payload.Plan); plan != "" {
		values[MetricPlanName] = domain.TextValue(plan)
	}
	if hasWindow {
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

func includedAllowanceForPlan(plan string) (computeCents, storageBytes int64) {
	if strings.EqualFold(strings.TrimSpace(plan), "pro") {
		return proIncludedComputeCents, proIncludedStorageBytes
	}
	return freeIncludedComputeCents, freeIncludedStorageBytes
}

func isComputeUnit(unit string) bool {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "minutes", "minute":
		return true
	default:
		return false
	}
}

func isStorageUnit(unit string) bool {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "gigabyte-hours", "gigabytehours", "gb-hours", "gbhours":
		return true
	default:
		return false
	}
}

func isPublicRepo(repoName string, publicSet map[string]struct{}) bool {
	if len(publicSet) == 0 {
		return false
	}
	name := strings.ToLower(strings.TrimSpace(repoName))
	if name == "" {
		return false
	}
	_, ok := publicSet[name]
	return ok
}

func validNonNegative(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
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
