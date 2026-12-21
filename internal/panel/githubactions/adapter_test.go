package githubactions

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"boku/internal/domain"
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

func TestAdapterHappyPath(t *testing.T) {
	fetchedAt := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	result := domain.FetchResult{
		ProviderID: ProviderID,
		Endpoint:   "https://api.github.com/users/octocat/settings/billing/usage/summary",
		FetchedAt:  fetchedAt,
		Payload:    loadFixture(t, "happy.json"),
		HTTPStatus: 200,
	}

	snapshot, err := NewAdapter().Normalize(result, Panel())
	if err != nil {
		t.Fatalf("Normalize(happy): %v", err)
	}
	if snapshot.Status != domain.StatusOK {
		t.Fatalf("Status = %q, want ok", snapshot.Status)
	}
	if snapshot.Message != "" {
		t.Fatalf("Message = %q, want empty", snapshot.Message)
	}

	// 350 + 100 = 450 minutes out of 2000 free minutes = 22.5% -> rounds to 23% used -> 77% remaining.
	assertNumber(t, snapshot, MetricActionsRemainingPercent, 77)
	assertDuration(t, snapshot, MetricActionsUsedSeconds, 450*60)
	assertDuration(t, snapshot, MetricActionsIncludedSeconds, 2000*60)
	assertDuration(t, snapshot, MetricActionsWindowSeconds, 31*86400)
	// Dec 21 12:00 UTC to Jan 1 00:00 UTC = 10 days 12 hours = 907200s.
	assertDuration(t, snapshot, MetricActionsResetsInSeconds, 10*86400+12*3600)
	assertText(t, snapshot, MetricPlanName, "free")
}

func TestAdapterProZeroUsage(t *testing.T) {
	fetchedAt := time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)
	result := domain.FetchResult{
		ProviderID: ProviderID,
		Endpoint:   "https://api.github.com/users/octocat/settings/billing/usage/summary",
		FetchedAt:  fetchedAt,
		Payload:    loadFixture(t, "pro_zero.json"),
		HTTPStatus: 200,
	}

	snapshot, err := NewAdapter().Normalize(result, Panel())
	if err != nil {
		t.Fatalf("Normalize(pro_zero): %v", err)
	}
	assertNumber(t, snapshot, MetricActionsRemainingPercent, 100)
	assertDuration(t, snapshot, MetricActionsUsedSeconds, 0)
	assertDuration(t, snapshot, MetricActionsIncludedSeconds, 3000*60)
	assertDuration(t, snapshot, MetricActionsWindowSeconds, 30*86400)
	assertText(t, snapshot, MetricPlanName, "pro")
}

func TestAdapterOverageClampsAndReportsCost(t *testing.T) {
	fetchedAt := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	result := domain.FetchResult{
		ProviderID: ProviderID,
		Endpoint:   "https://api.github.com/users/octocat/settings/billing/usage/summary",
		FetchedAt:  fetchedAt,
		Payload:    loadFixture(t, "overage.json"),
		HTTPStatus: 200,
	}

	snapshot, err := NewAdapter().Normalize(result, Panel())
	if err != nil {
		t.Fatalf("Normalize(overage): %v", err)
	}
	assertNumber(t, snapshot, MetricActionsRemainingPercent, 0)
	assertDuration(t, snapshot, MetricActionsUsedSeconds, 2150*60)
	if !strings.Contains(snapshot.Message, "$1.20") {
		t.Fatalf("Message = %q, want overage cost $1.20", snapshot.Message)
	}
}

func TestAdapterMalformedFixtures(t *testing.T) {
	for _, name := range []string{"malformed.json", "negative_quantity.json"} {
		t.Run(name, func(t *testing.T) {
			result := domain.FetchResult{
				ProviderID: ProviderID,
				Endpoint:   "https://api.github.com/users/octocat/settings/billing/usage/summary",
				FetchedAt:  time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC),
				Payload:    loadFixture(t, name),
				HTTPStatus: 200,
			}
			_, err := NewAdapter().Normalize(result, Panel())
			if !errors.Is(err, domain.ErrProviderBadResponse) {
				t.Fatalf("Normalize(%s) err = %v, want ErrProviderBadResponse", name, err)
			}
		})
	}
}

func assertNumber(t *testing.T, snap domain.Snapshot, key string, want int64) {
	t.Helper()
	obs, ok := snap.Observation(key)
	if !ok {
		t.Fatalf("missing observation %s", key)
	}
	got, ok := obs.Value.Number()
	if !ok || got != want {
		t.Fatalf("%s = %d (ok=%v), want %d", key, got, ok, want)
	}
}

func assertDuration(t *testing.T, snap domain.Snapshot, key string, want int64) {
	t.Helper()
	obs, ok := snap.Observation(key)
	if !ok {
		t.Fatalf("missing observation %s", key)
	}
	got, ok := obs.Value.DurationSeconds()
	if !ok || got != want {
		t.Fatalf("%s = %d (ok=%v), want %d", key, got, ok, want)
	}
}

func assertText(t *testing.T, snap domain.Snapshot, key string, want string) {
	t.Helper()
	obs, ok := snap.Observation(key)
	if !ok {
		t.Fatalf("missing observation %s", key)
	}
	got, ok := obs.Value.Text()
	if !ok || got != want {
		t.Fatalf("%s = %q (ok=%v), want %q", key, got, ok, want)
	}
}
