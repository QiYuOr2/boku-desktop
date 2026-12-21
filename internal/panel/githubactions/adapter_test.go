package githubactions_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/panel/githubactions"
)

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "..", "testdata", "providers", "github_actions", name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return raw
}

func TestAdapterHappyPathExcludesPublicReposAndMapsStorage(t *testing.T) {
	// 2026-12 有 31 天（744 小时），74.4 GB-hours = 0.1 GB。
	fetchedAt := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	result := domain.FetchResult{
		ProviderID: githubactions.ProviderID,
		Endpoint:   "https://api.github.com/users/octocat/settings/billing/usage",
		FetchedAt:  fetchedAt,
		Payload:    loadFixture(t, "happy.json"),
		HTTPStatus: 200,
	}

	snap, err := githubactions.NewAdapter().Normalize(result, githubactions.Panel())
	if err != nil {
		t.Fatalf("Normalize returned error: %v", err)
	}
	if snap.Message != "" {
		t.Errorf("unexpected message: %q", snap.Message)
	}

	// Compute: 仅计入私有仓库 boku ($10.07 / $12.00 = 83.9% -> 84% 已用 -> 16% 剩余)；排除公开仓库 boku-desktop ($6.97)。
	if obs, ok := snap.Observation(githubactions.MetricActionsRemainingPercent); !ok {
		t.Fatal("missing actionsRemainingPercent")
	} else if got, _ := obs.Value.Number(); got != 16 {
		t.Errorf("actionsRemainingPercent = %d, want 16", got)
	}
	if obs, ok := snap.Observation(githubactions.MetricActionsComputeUsedMinor); !ok {
		t.Fatal("missing actionsComputeUsedMinor")
	} else if got, _ := obs.Value.Number(); got != 1007 {
		t.Errorf("actionsComputeUsedMinor = %d, want 1007", got)
	}
	if obs, ok := snap.Observation(githubactions.MetricActionsComputeIncludedMinor); !ok {
		t.Fatal("missing actionsComputeIncludedMinor")
	} else if got, _ := obs.Value.Number(); got != 1200 {
		t.Errorf("actionsComputeIncludedMinor = %d, want 1200", got)
	}

	// Storage: 74.4 / 744 = 0.1 GB -> 100_000_000 bytes / 500_000_000 bytes = 20% 已用 -> 80% 剩余。
	if obs, ok := snap.Observation(githubactions.MetricActionsStorageRemainingPercent); !ok {
		t.Fatal("missing actionsStorageRemainingPercent")
	} else if got, _ := obs.Value.Number(); got != 80 {
		t.Errorf("actionsStorageRemainingPercent = %d, want 80", got)
	}
	if obs, ok := snap.Observation(githubactions.MetricActionsStorageUsedBytes); !ok {
		t.Fatal("missing actionsStorageUsedBytes")
	} else if got, _ := obs.Value.Number(); got != 100_000_000 {
		t.Errorf("actionsStorageUsedBytes = %d, want 100000000", got)
	}
	if obs, ok := snap.Observation(githubactions.MetricActionsStorageIncludedBytes); !ok {
		t.Fatal("missing actionsStorageIncludedBytes")
	} else if got, _ := obs.Value.Number(); got != 500_000_000 {
		t.Errorf("actionsStorageIncludedBytes = %d, want 500000000", got)
	}
	if obs, ok := snap.Observation(githubactions.MetricPlanName); !ok {
		t.Fatal("missing planName")
	} else if got, _ := obs.Value.Text(); got != "free" {
		t.Errorf("planName = %q, want free", got)
	}
	if obs, ok := snap.Observation(githubactions.MetricActionsWindowSeconds); !ok {
		t.Fatal("missing actionsWindowSeconds")
	} else if got, _ := obs.Value.DurationSeconds(); got != 31*86400 {
		t.Errorf("actionsWindowSeconds = %d, want %d", got, 31*86400)
	}
}

func TestAdapterProZeroUsage(t *testing.T) {
	result := domain.FetchResult{
		ProviderID: githubactions.ProviderID,
		FetchedAt:  time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		Payload:    loadFixture(t, "pro_zero.json"),
		HTTPStatus: 200,
	}

	snap, err := githubactions.NewAdapter().Normalize(result, githubactions.Panel())
	if err != nil {
		t.Fatalf("Normalize returned error: %v", err)
	}
	if obs, ok := snap.Observation(githubactions.MetricActionsRemainingPercent); !ok {
		t.Fatal("missing actionsRemainingPercent")
	} else if got, _ := obs.Value.Number(); got != 100 {
		t.Errorf("actionsRemainingPercent = %d, want 100", got)
	}
	if obs, ok := snap.Observation(githubactions.MetricActionsComputeIncludedMinor); !ok {
		t.Fatal("missing actionsComputeIncludedMinor")
	} else if got, _ := obs.Value.Number(); got != 1800 {
		t.Errorf("actionsComputeIncludedMinor = %d, want 1800", got)
	}
	if obs, ok := snap.Observation(githubactions.MetricActionsStorageRemainingPercent); !ok {
		t.Fatal("missing actionsStorageRemainingPercent")
	} else if got, _ := obs.Value.Number(); got != 100 {
		t.Errorf("actionsStorageRemainingPercent = %d, want 100", got)
	}
	if obs, ok := snap.Observation(githubactions.MetricActionsStorageIncludedBytes); !ok {
		t.Fatal("missing actionsStorageIncludedBytes")
	} else if got, _ := obs.Value.Number(); got != 1_000_000_000 {
		t.Errorf("actionsStorageIncludedBytes = %d, want 1000000000", got)
	}
}

func TestAdapterOverageShowsMessageAndClampsToZero(t *testing.T) {
	result := domain.FetchResult{
		ProviderID: githubactions.ProviderID,
		FetchedAt:  time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC),
		Payload:    loadFixture(t, "overage.json"),
		HTTPStatus: 200,
	}

	snap, err := githubactions.NewAdapter().Normalize(result, githubactions.Panel())
	if err != nil {
		t.Fatalf("Normalize returned error: %v", err)
	}
	if obs, _ := snap.Observation(githubactions.MetricActionsRemainingPercent); obs.Value != domain.NumberValue(0) {
		t.Errorf("actionsRemainingPercent = %+v, want 0", obs.Value)
	}
	if obs, _ := snap.Observation(githubactions.MetricActionsStorageRemainingPercent); obs.Value != domain.NumberValue(0) {
		t.Errorf("actionsStorageRemainingPercent = %+v, want 0", obs.Value)
	}
	if snap.Message != "本月超额计费 $4.00" {
		t.Errorf("message = %q, want %q", snap.Message, "本月超额计费 $4.00")
	}
}

func TestAdapterRejectsMalformedAndNegativeResponses(t *testing.T) {
	for _, name := range []string{"malformed.json", "negative_quantity.json"} {
		t.Run(name, func(t *testing.T) {
			result := domain.FetchResult{
				ProviderID: githubactions.ProviderID,
				FetchedAt:  time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
				Payload:    loadFixture(t, name),
				HTTPStatus: 200,
			}
			_, err := githubactions.NewAdapter().Normalize(result, githubactions.Panel())
			if !errors.Is(err, domain.ErrProviderBadResponse) {
				t.Fatalf("Normalize(%s) err = %v, want ErrProviderBadResponse", name, err)
			}
		})
	}
}
