// Package antigravity 读取本机官方 Antigravity CLI（agy）的订阅额度：
// 面板声明、受限频控的官方 CLI 调用、纯函数快照映射与终端登录入口。
//
// 按代码性质分文件：spec.go 为配置，client.go 调用官方 CLI 并实施冷却/退避，
// adapter.go 为纯函数映射（不碰时钟、文件或进程），login.go 负责定位 agy 与拉起 `agy login`。
// 本包绝不读取、复制或改写 agy 的任何登录凭据文件。
package antigravity

import (
	contract "boku/internal/contract/antigravity"
	"boku/internal/domain"
)

const ProviderID = contract.ProviderID

const (
	// PanelID 跨启动稳定。
	PanelID = "0198a1b2-0000-7000-8000-000000000006"

	// MinRefreshSeconds 是底层 CLI 调用允许的最短间隔（5 分钟），避免频繁拉起子进程或触发风控。
	MinRefreshSeconds = 300

	// RefreshEverySeconds 是面板声明的默认保鲜周期（10 分钟）。
	RefreshEverySeconds = 600

	// SessionCredential 仅用于满足 ProviderDescriptor 契约；实际认证完全留在官方 agy CLI 内部，
	// Boku 不读取也不存储任何 agy 凭据。
	SessionCredential = "cliSession"
)

const (
	MetricSessionRemainingPercent    = "sessionRemainingPercent"
	MetricSessionResetsInSeconds     = "sessionResetsInSeconds"
	MetricSessionWindowSeconds       = "sessionWindowSeconds"
	MetricLongWindowRemainingPercent = "longWindowRemainingPercent"
	MetricLongWindowResetsInSeconds  = "longWindowResetsInSeconds"
	MetricLongWindowSeconds          = "longWindowSeconds"
	MetricThirdPartyRemainingPercent = "thirdPartyRemainingPercent"
	MetricThirdPartyResetsInSeconds  = "thirdPartyResetsInSeconds"
	MetricThirdPartyWindowSeconds    = "thirdPartyWindowSeconds"
	MetricPlanName                   = "planName"
)

const UsageURL = contract.UsageURL

// OptionalMetricKeys 声明可缺席的可选观测项（不同账号类型可能没有重置时间、长窗口或第三方池）。
func OptionalMetricKeys() []string {
	return []string{
		MetricSessionResetsInSeconds,
		MetricSessionWindowSeconds,
		MetricLongWindowRemainingPercent,
		MetricLongWindowResetsInSeconds,
		MetricLongWindowSeconds,
		MetricThirdPartyRemainingPercent,
		MetricThirdPartyResetsInSeconds,
		MetricThirdPartyWindowSeconds,
		MetricPlanName,
	}
}

func Panel() domain.Panel {
	return domain.Panel{
		ID:           PanelID,
		Kind:         domain.PanelKindProvider,
		Title:        "Antigravity 额度",
		ProviderID:   ProviderID,
		MetricKeys:   []string{MetricSessionRemainingPercent},
		RefreshEvery: RefreshEverySeconds,
		SortOrder:    25,
		Enabled:      true,
	}
}

// Metrics 按展示顺序返回指标：每个百分比指标后紧跟对应的重置倒计时与窗口周期。
func Metrics() []domain.Metric {
	return []domain.Metric{
		{
			Key:        MetricSessionRemainingPercent,
			Label:      "剩余额度",
			Unit:       domain.UnitPercent,
			ValueType:  domain.ValueTypeNumber,
			Precision:  0,
			Comparison: domain.ComparisonHigherIsBetter,
		},
		{
			Key:        MetricSessionResetsInSeconds,
			Label:      "下次重置",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricSessionWindowSeconds,
			Label:      "主窗口周期",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricLongWindowRemainingPercent,
			Label:      "长周期剩余额度",
			Unit:       domain.UnitPercent,
			ValueType:  domain.ValueTypeNumber,
			Comparison: domain.ComparisonHigherIsBetter,
		},
		{
			Key:        MetricLongWindowResetsInSeconds,
			Label:      "长周期重置",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricLongWindowSeconds,
			Label:      "长窗口周期",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricThirdPartyRemainingPercent,
			Label:      "Claude/GPT",
			Unit:       domain.UnitPercent,
			ValueType:  domain.ValueTypeNumber,
			Comparison: domain.ComparisonHigherIsBetter,
		},
		{
			Key:        MetricThirdPartyResetsInSeconds,
			Label:      "第三方重置",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricThirdPartyWindowSeconds,
			Label:      "第三方周期",
			Unit:       domain.UnitSeconds,
			ValueType:  domain.ValueTypeDuration,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        MetricPlanName,
			Label:      "账号等级",
			Unit:       domain.UnitText,
			ValueType:  domain.ValueTypeText,
			Comparison: domain.ComparisonNone,
		},
	}
}

func Metric(key string) (domain.Metric, bool) {
	for _, m := range Metrics() {
		if m.Key == key {
			return m, true
		}
	}
	return domain.Metric{}, false
}
