// Package smartenergy 定义桌面端只读云同步的智慧用电面板。
// 原始电费取数由 Apple 端完成并经 Boku 同步服务上传快照，桌面端不保存电费账号密码、不直接请求电费接口。
package smartenergy

import (
	"context"
	"fmt"

	contract "boku/internal/contract/smartenergy"
	"boku/internal/domain"
)

const ProviderID = contract.ProviderID

// Panel 返回跨端统一的智慧用电面板定义（PanelID 与 Apple 端一致）。
func Panel() domain.Panel {
	return domain.Panel{
		ID:         contract.PanelID,
		Kind:       domain.PanelKindProvider,
		Title:      "智慧用电",
		ProviderID: ProviderID,
		MetricKeys: []string{
			contract.MetricRemainingKwhHundredths,
			contract.MetricMeterName,
			contract.MetricMeterNumber,
			contract.MetricRelayStatus,
		},
		RefreshEvery: 0,
		SortOrder:    50,
		Enabled:      true,
	}
}

// Metrics 返回智慧用电面板的全部指标（含可选累计表码 totalKwhHundredths）。
func Metrics() []domain.Metric {
	return []domain.Metric{
		{
			Key:        contract.MetricRemainingKwhHundredths,
			Label:      "剩余电量",
			Unit:       domain.UnitCount,
			ValueType:  domain.ValueTypeNumber,
			Precision:  2,
			Comparison: domain.ComparisonHigherIsBetter,
		},
		{
			Key:        contract.MetricMeterName,
			Label:      "电表",
			Unit:       domain.UnitText,
			ValueType:  domain.ValueTypeText,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        contract.MetricMeterNumber,
			Label:      "表号",
			Unit:       domain.UnitText,
			ValueType:  domain.ValueTypeText,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        contract.MetricRelayStatus,
			Label:      "状态",
			Unit:       domain.UnitText,
			ValueType:  domain.ValueTypeText,
			Comparison: domain.ComparisonNone,
		},
		{
			Key:        contract.MetricTotalKwhHundredths,
			Label:      "总表码",
			Unit:       domain.UnitCount,
			ValueType:  domain.ValueTypeNumber,
			Precision:  2,
			Comparison: domain.ComparisonNone,
		},
	}
}

func OptionalMetricKeys() []string {
	return []string{contract.MetricTotalKwhHundredths}
}

// Provider 是只读云同步占位实现：桌面端仅通过云同步接收 Apple 端上传的电费快照。
type Provider struct{}

func New() *Provider { return &Provider{} }

func (*Provider) ID() string { return ProviderID }

func (*Provider) Descriptor() domain.ProviderDescriptor {
	return domain.ProviderDescriptor{
		ID:                ProviderID,
		DisplayName:       "智慧用电",
		CredentialKeys:    []string{"sync"},
		DocsURL:           "https://github.com/QiYuOr2/boku",
		Endpoint:          "https://sync.boku.invalid/v1/snapshots",
		MinRefreshSeconds: 60,
	}
}

func (*Provider) Fetch(context.Context, domain.Credentials) (domain.FetchResult, error) {
	return domain.FetchResult{}, fmt.Errorf("%w: smartenergy is synced from Apple", domain.ErrProviderUnavailable)
}

// Adapter 满足注册表配对要求；桌面端实际快照直接来自云同步解码与校验。
type Adapter struct{}

func NewAdapter() *Adapter { return &Adapter{} }

func (*Adapter) ProviderID() string { return ProviderID }

func (*Adapter) Normalize(domain.FetchResult, domain.Panel) (domain.Snapshot, error) {
	return domain.Snapshot{}, fmt.Errorf("%w: smartenergy is synced from Apple", domain.ErrProviderBadResponse)
}
