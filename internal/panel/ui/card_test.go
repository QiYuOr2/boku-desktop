package ui

import (
	"strings"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/panel"
	panelgithubactions "boku/internal/panel/githubactions"
)

func TestBalancePrimaryShare(t *testing.T) {
	// 按 DeepSeek 真实指标顺序（grantedMinor 在前、toppedUpMinor 在后）构造，确保充值始终为主段。
	metrics := []domain.Metric{
		{Key: "balanceMinor", Label: "总余额"},
		{Key: "grantedMinor", Label: "赠送余额"},
		{Key: "toppedUpMinor", Label: "充值余额"},
	}

	makeView := func(obs ...domain.Observation) panel.View {
		return panel.View{
			Metrics:  metrics,
			Snapshot: domain.Snapshot{Observations: obs},
		}
	}

	// happy path: toppedUp 4000 / total 4820 -> 83%（即使 grantedMinor 排在 Metrics[1]）
	if pct, ok := balancePrimaryShare(makeView(
		domain.Observation{MetricKey: "balanceMinor", Value: domain.NumberValue(4820)},
		domain.Observation{MetricKey: "grantedMinor", Value: domain.NumberValue(820)},
		domain.Observation{MetricKey: "toppedUpMinor", Value: domain.NumberValue(4000)},
	)); !ok || pct != 83 {
		t.Fatalf("happy path = (%d, %v), want (83, true)", pct, ok)
	}

	// 全充值余额（赠送为 0）应为 100% 实色，而不是 0% 浅色。
	if pct, ok := balancePrimaryShare(makeView(
		domain.Observation{MetricKey: "balanceMinor", Value: domain.NumberValue(1949)},
		domain.Observation{MetricKey: "grantedMinor", Value: domain.NumberValue(0)},
		domain.Observation{MetricKey: "toppedUpMinor", Value: domain.NumberValue(1949)},
	)); !ok || pct != 100 {
		t.Fatalf("all topped-up = (%d, %v), want (100, true)", pct, ok)
	}

	// invalid input: zero total or missing observations
	if _, ok := balancePrimaryShare(makeView(
		domain.Observation{MetricKey: "balanceMinor", Value: domain.NumberValue(0)},
		domain.Observation{MetricKey: "toppedUpMinor", Value: domain.NumberValue(0)},
	)); ok {
		t.Fatal("zero total should not produce a ratio")
	}
	if _, ok := balancePrimaryShare(makeView(
		domain.Observation{MetricKey: "balanceMinor", Value: domain.NumberValue(1000)},
	)); ok {
		t.Fatal("missing primary observation should not produce a ratio")
	}

	// edge case: clamping negative / >100%
	if pct, ok := balancePrimaryShare(makeView(
		domain.Observation{MetricKey: "balanceMinor", Value: domain.NumberValue(100)},
		domain.Observation{MetricKey: "toppedUpMinor", Value: domain.NumberValue(150)},
	)); !ok || pct != 100 {
		t.Fatalf("overflow clamp = (%d, %v), want (100, true)", pct, ok)
	}
	if pct, ok := balancePrimaryShare(makeView(
		domain.Observation{MetricKey: "balanceMinor", Value: domain.NumberValue(100)},
		domain.Observation{MetricKey: "toppedUpMinor", Value: domain.NumberValue(-20)},
	)); !ok || pct != 0 {
		t.Fatalf("negative clamp = (%d, %v), want (0, true)", pct, ok)
	}
}

func TestQuotaTitleShowsComputeAndStorageForGitHubActions(t *testing.T) {
	observed := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	view := panel.View{
		Metrics: panelgithubactions.Metrics(),
		Snapshot: domain.Snapshot{
			ObservedAt: observed,
			Observations: []domain.Observation{
				{MetricKey: panelgithubactions.MetricActionsRemainingPercent, Value: domain.NumberValue(16)},
				{MetricKey: panelgithubactions.MetricActionsResetsInSeconds, Value: domain.DurationValue(10 * 86400)},
				{MetricKey: panelgithubactions.MetricActionsWindowSeconds, Value: domain.DurationValue(31 * 86400)},
				{MetricKey: panelgithubactions.MetricPlanName, Value: domain.TextValue("free")},
				{MetricKey: panelgithubactions.MetricActionsComputeUsedMinor, Value: domain.NumberValue(1007)},
				{MetricKey: panelgithubactions.MetricActionsComputeIncludedMinor, Value: domain.NumberValue(1200)},
				{MetricKey: panelgithubactions.MetricActionsStorageRemainingPercent, Value: domain.NumberValue(80)},
				{MetricKey: panelgithubactions.MetricActionsStorageUsedBytes, Value: domain.NumberValue(100_000_000)},
				{MetricKey: panelgithubactions.MetricActionsStorageIncludedBytes, Value: domain.NumberValue(500_000_000)},
			},
		},
	}

	windows := readWindows(view)
	if len(windows) != 2 {
		t.Fatalf("len(windows) = %d, want 2", len(windows))
	}
	computeTitle := quotaTitle(windows[0], observed)
	if !strings.Contains(computeTitle, "Compute  $10.07 / $12.00") {
		t.Errorf("computeTitle = %q, want USD compute summary", computeTitle)
	}
	if !strings.Contains(computeTitle, "下次重置") {
		t.Errorf("computeTitle = %q, want reset label", computeTitle)
	}
	storageTitle := quotaTitle(windows[1], observed)
	if storageTitle != "存储  0.1 / 0.5 GB" {
		t.Errorf("storageTitle = %q, want %q", storageTitle, "存储  0.1 / 0.5 GB")
	}
	if got := Account(view); got != "Free" {
		t.Errorf("Account = %q, want Free", got)
	}
}

func TestQuotaUsedPercentLabelAndZeroRemaining(t *testing.T) {
	metrics := []domain.Metric{
		{Key: "sessionRemainingPercent", Label: "剩余额度", Unit: domain.UnitPercent, ValueType: domain.ValueTypeNumber},
	}

	makeView := func(obs ...domain.Observation) panel.View {
		return panel.View{
			Metrics:  metrics,
			Snapshot: domain.Snapshot{Observations: obs},
		}
	}

	// happy path: remaining 82% -> 已用 18%
	if used, ok := Used(makeView(domain.Observation{
		MetricKey: "sessionRemainingPercent",
		Value:     domain.NumberValue(82),
	})); !ok || used != 18 || usedPercentLabel(used, ok) != "已用 18%" {
		t.Fatalf("remaining 82 => (%d, %v, %q), want (18, true, 已用 18%%)", used, ok, usedPercentLabel(used, ok))
	}

	// edge case: remaining 0% (5h window exhausted before reset) -> 已用 100%
	if used, ok := Used(makeView(domain.Observation{
		MetricKey: "sessionRemainingPercent",
		Value:     domain.NumberValue(0),
	})); !ok || used != 100 || usedPercentLabel(used, ok) != "已用 100%" {
		t.Fatalf("remaining 0 => (%d, %v, %q), want (100, true, 已用 100%%)", used, ok, usedPercentLabel(used, ok))
	}

	// edge case: remaining 100% (just reset) -> 已用 0%
	if used, ok := Used(makeView(domain.Observation{
		MetricKey: "sessionRemainingPercent",
		Value:     domain.NumberValue(100),
	})); !ok || used != 0 || usedPercentLabel(used, ok) != "已用 0%" {
		t.Fatalf("remaining 100 => (%d, %v, %q), want (0, true, 已用 0%%)", used, ok, usedPercentLabel(used, ok))
	}

	// invalid / missing observation -> 已用 —
	if used, ok := Used(makeView()); ok || usedPercentLabel(used, ok) != "已用 —" {
		t.Fatalf("missing => (%d, %v, %q), want (0, false, 已用 —)", used, ok, usedPercentLabel(used, ok))
	}
}
