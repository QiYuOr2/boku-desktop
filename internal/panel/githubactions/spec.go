// Package githubactions 提供 GitHub Actions 月度额度：展示它的面板、请求 GitHub
// Enhanced Billing Platform 汇总接口的客户端，以及纯函数映射。
//
// 包内按代码性质分文件：spec.go 是配置，client.go 出网并做错误翻译，adapter.go 是
// 响应的纯函数（不得读时钟、开文件或发请求）。
package githubactions

import (
	contract "boku/internal/contract/githubactions"
	"boku/internal/domain"
)

const (
	ProviderID      = contract.ProviderID
	TokenCredential = contract.TokenCredential
	PanelID         = "0198a1b2-0000-7000-8000-000000000005"
	// RefreshEverySeconds 是读数新鲜时长：GitHub 账单汇总按月聚合，10 分钟刷新一次即可。
	RefreshEverySeconds = 600
	UsageURL            = "https://github.com/settings/billing"
)

const (
	MetricActionsRemainingPercent = "actionsRemainingPercent"
	MetricActionsResetsInSeconds  = "actionsResetsInSeconds"
	MetricActionsWindowSeconds    = "actionsWindowSeconds"
	MetricPlanName                = "planName"
	MetricActionsUsedSeconds      = "actionsUsedSeconds"
	MetricActionsIncludedSeconds  = "actionsIncludedSeconds"
)

// OptionalMetricKeys 列出端点或账号套餐可能省略的观测。顺序与额度卡读取顺序一致：
// 先重置倒计时与周期，再套餐名，最后已用与包含时长。
func OptionalMetricKeys() []string {
	return []string{
		MetricActionsResetsInSeconds,
		MetricActionsWindowSeconds,
		MetricPlanName,
		MetricActionsUsedSeconds,
		MetricActionsIncludedSeconds,
	}
}

// Panel 返回 GitHub Actions 额度面板定义。
func Panel() domain.Panel {
	return domain.Panel{
		ID:           PanelID,
		Kind:         domain.PanelKindProvider,
		Title:        "GitHub Actions 额度",
		ProviderID:   ProviderID,
		MetricKeys:   []string{MetricActionsRemainingPercent},
		RefreshEvery: RefreshEverySeconds,
		SortOrder:    40,
		Enabled:      true,
	}
}

// Metrics 按卡片读取顺序返回面板指标定义。
func Metrics() []domain.Metric {
	return []domain.Metric{
		{
			Key:        MetricActionsRemainingPercent,
			Label:      "剩余额度",
			Unit:       domain.UnitPercent,
			ValueType:  domain.ValueTypeNumber,
			Comparison: domain.ComparisonHigherIsBetter,
		},
		{
			Key:        MetricActionsResetsInSeconds,
			Label:      "下次重置",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricActionsWindowSeconds,
			Label:      "周期",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricPlanName,
			Label:      "套餐",
			Unit:       domain.UnitText,
			ValueType:  domain.ValueTypeText,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricActionsUsedSeconds,
			Label:      "已用时长",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonLowerIsBetter,
		},
		{
			Key:        MetricActionsIncludedSeconds,
			Label:      "月度包含",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonNone,
		},
	}
}

// Metric 按 key 返回指标定义，以及它是否属于本面板。
func Metric(key string) (domain.Metric, bool) {
	for _, metric := range Metrics() {
		if metric.Key == key {
			return metric, true
		}
	}
	return domain.Metric{}, false
}
