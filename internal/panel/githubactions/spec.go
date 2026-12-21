// Package githubactions 提供 GitHub Actions 月度额度：展示它的面板、请求 GitHub
// Enhanced Billing Platform 明细接口的客户端，以及纯函数映射。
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
	// RefreshEverySeconds 是读数新鲜时长：GitHub 账单按小时聚合，10 分钟刷新一次即可。
	RefreshEverySeconds = 600
	UsageURL            = "https://github.com/settings/billing"
)

const (
	MetricActionsRemainingPercent        = "actionsRemainingPercent"
	MetricActionsResetsInSeconds         = "actionsResetsInSeconds"
	MetricActionsWindowSeconds           = "actionsWindowSeconds"
	MetricPlanName                       = "planName"
	MetricActionsComputeUsedMinor        = "actionsComputeUsedMinor"
	MetricActionsComputeIncludedMinor    = "actionsComputeIncludedMinor"
	MetricActionsStorageRemainingPercent = "actionsStorageRemainingPercent"
	MetricActionsStorageUsedBytes        = "actionsStorageUsedBytes"
	MetricActionsStorageIncludedBytes    = "actionsStorageIncludedBytes"
)

// OptionalMetricKeys 列出面板可选指标。顺序与额度卡读取顺序一致：
// 第一段为 Compute（倒计时、周期、套餐、美元已用/包含），第二段为 Actions 存储（百分比、字节已用/包含）。
func OptionalMetricKeys() []string {
	return []string{
		MetricActionsResetsInSeconds,
		MetricActionsWindowSeconds,
		MetricPlanName,
		MetricActionsComputeUsedMinor,
		MetricActionsComputeIncludedMinor,
		MetricActionsStorageRemainingPercent,
		MetricActionsStorageUsedBytes,
		MetricActionsStorageIncludedBytes,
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
			Label:      "Compute",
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
			Key:        MetricActionsComputeUsedMinor,
			Label:      "算力已用",
			Unit:       domain.UnitCurrency,
			Currency:   "USD",
			Precision:  2,
			ValueType:  domain.ValueTypeNumber,
			Comparison: domain.ComparisonLowerIsBetter,
		},
		{
			Key:        MetricActionsComputeIncludedMinor,
			Label:      "算力包含",
			Unit:       domain.UnitCurrency,
			Currency:   "USD",
			Precision:  2,
			ValueType:  domain.ValueTypeNumber,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricActionsStorageRemainingPercent,
			Label:      "存储",
			Unit:       domain.UnitPercent,
			ValueType:  domain.ValueTypeNumber,
			Comparison: domain.ComparisonHigherIsBetter,
		},
		{
			Key:        MetricActionsStorageUsedBytes,
			Label:      "存储已用",
			Unit:       domain.UnitBytes,
			ValueType:  domain.ValueTypeNumber,
			Comparison: domain.ComparisonLowerIsBetter,
		},
		{
			Key:        MetricActionsStorageIncludedBytes,
			Label:      "存储包含",
			Unit:       domain.UnitBytes,
			ValueType:  domain.ValueTypeNumber,
			Comparison: domain.ComparisonNone,
		},
	}
}

// Metric 按键名查找指标定义。
func Metric(key string) (domain.Metric, bool) {
	for _, metric := range Metrics() {
		if metric.Key == key {
			return metric, true
		}
	}
	return domain.Metric{}, false
}
