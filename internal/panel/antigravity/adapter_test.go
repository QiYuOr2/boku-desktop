package antigravity_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"boku/internal/domain"
	"boku/internal/panel/antigravity"
)

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("..", "..", "..", "testdata", "providers", "antigravity", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func TestAdapterNormalizesMultiWindowUsage(t *testing.T) {
	fetchedAt := time.Date(2026, 12, 23, 14, 0, 0, 0, time.UTC)
	result := domain.FetchResult{
		ProviderID: antigravity.ProviderID,
		FetchedAt:  fetchedAt,
		Payload:    loadFixture(t, "usage_ok.json"),
		HTTPStatus: 200,
	}
	snap, err := antigravity.NewAdapter().Normalize(result, antigravity.Panel())
	if err != nil {
		t.Fatalf("Normalize = %v", err)
	}
	assertNumber := func(key string, want int64) {
		t.Helper()
		obs, ok := snap.Observation(key)
		if !ok {
			t.Fatalf("missing metric %s", key)
		}
		got, ok := obs.Value.Number()
		if !ok || got != want {
			t.Fatalf("metric %s = %d (ok=%v), want %d", key, got, ok, want)
		}
	}
	assertDuration := func(key string, want int64) {
		t.Helper()
		obs, ok := snap.Observation(key)
		if !ok {
			t.Fatalf("missing duration metric %s", key)
		}
		got, ok := obs.Value.DurationSeconds()
		if !ok || got != want {
			t.Fatalf("duration %s = %d (ok=%v), want %d", key, got, ok, want)
		}
	}

	assertNumber(antigravity.MetricSessionRemainingPercent, 82)
	assertDuration(antigravity.MetricSessionResetsInSeconds, 3*3600)
	assertDuration(antigravity.MetricSessionWindowSeconds, 5*3600)

	assertNumber(antigravity.MetricLongWindowRemainingPercent, 64)
	assertDuration(antigravity.MetricLongWindowResetsInSeconds, int64(time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC).Sub(fetchedAt).Seconds()))
	assertDuration(antigravity.MetricLongWindowSeconds, 7*86400)

	assertNumber(antigravity.MetricThirdPartyRemainingPercent, 75)
	assertDuration(antigravity.MetricThirdPartyResetsInSeconds, 3*3600)
	assertDuration(antigravity.MetricThirdPartyWindowSeconds, 5*3600)
}

func TestAdapterHandlesSingleBucketWithoutResetTime(t *testing.T) {
	result := domain.FetchResult{
		ProviderID: antigravity.ProviderID,
		FetchedAt:  time.Date(2026, 12, 23, 14, 0, 0, 0, time.UTC),
		Payload:    loadFixture(t, "usage_single_bucket.json"),
		HTTPStatus: 200,
	}
	snap, err := antigravity.NewAdapter().Normalize(result, antigravity.Panel())
	if err != nil {
		t.Fatalf("Normalize = %v", err)
	}
	obs, ok := snap.Observation(antigravity.MetricSessionRemainingPercent)
	if !ok {
		t.Fatal("missing primary percent")
	}
	if v, _ := obs.Value.Number(); v != 100 {
		t.Fatalf("remaining = %d, want 100", v)
	}
	if _, ok := snap.Observation(antigravity.MetricSessionResetsInSeconds); ok {
		t.Fatal("unexpected reset time for bucket without reset_time")
	}
	if obs, ok := snap.Observation(antigravity.MetricSessionWindowSeconds); !ok {
		t.Fatal("missing daily window seconds")
	} else if v, _ := obs.Value.DurationSeconds(); v != 86400 {
		t.Fatalf("window = %d, want 86400", v)
	}
}

func TestAdapterPreservesZeroRemainingPrimaryBucket(t *testing.T) {
	fetchedAt := time.Date(2026, 12, 23, 7, 14, 28, 0, time.UTC)
	payload := []byte(`{
		"status":"SUCCESS",
		"num_turns":0,
		"command":{
			"name":"usage",
			"data":{
				"groups":[
					{
						"name":"Gemini Models",
						"buckets":[
							{"window":"weekly","remaining_fraction":0.52,"reset_time":"2026-12-28T05:14:02Z"},
							{"window":"5h","remaining_fraction":0,"reset_time":"2026-12-23T08:51:05Z"}
						]
					}
				]
			}
		}
	}`)
	snap, err := antigravity.NewAdapter().Normalize(domain.FetchResult{
		ProviderID: antigravity.ProviderID,
		FetchedAt:  fetchedAt,
		Payload:    payload,
		HTTPStatus: 200,
	}, antigravity.Panel())
	if err != nil {
		t.Fatalf("Normalize = %v", err)
	}
	if obs, ok := snap.Observation(antigravity.MetricSessionRemainingPercent); !ok {
		t.Fatal("missing sessionRemainingPercent")
	} else if v, _ := obs.Value.Number(); v != 0 {
		t.Fatalf("sessionRemainingPercent = %d, want 0", v)
	}
	if obs, ok := snap.Observation(antigravity.MetricSessionWindowSeconds); !ok {
		t.Fatal("missing sessionWindowSeconds")
	} else if v, _ := obs.Value.DurationSeconds(); v != 5*3600 {
		t.Fatalf("sessionWindowSeconds = %d, want %d", v, 5*3600)
	}
	if obs, ok := snap.Observation(antigravity.MetricLongWindowRemainingPercent); !ok {
		t.Fatal("missing longWindowRemainingPercent")
	} else if v, _ := obs.Value.Number(); v != 52 {
		t.Fatalf("longWindowRemainingPercent = %d, want 52", v)
	}
}

func TestAdapterRejectsMalformedAndErrorPayloads(t *testing.T) {
	fixtures := []string{
		"usage_empty_groups.json",
		"usage_error_verify.json",
		"usage_malformed.json",
	}
	for _, name := range fixtures {
		t.Run(name, func(t *testing.T) {
			result := domain.FetchResult{
				ProviderID: antigravity.ProviderID,
				FetchedAt:  time.Date(2026, 12, 23, 14, 0, 0, 0, time.UTC),
				Payload:    loadFixture(t, name),
				HTTPStatus: 200,
			}
			if _, err := antigravity.NewAdapter().Normalize(result, antigravity.Panel()); !errors.Is(err, domain.ErrProviderBadResponse) {
				t.Fatalf("fixture %s err = %v, want ErrProviderBadResponse", name, err)
			}
		})
	}

	// num_turns != 0 必须拒绝（防止把模型回复误当 /usage）。
	nonZeroTurns := []byte(`{"status":"SUCCESS","num_turns":1,"command":{"name":"usage","data":{"groups":[{"name":"Gemini","buckets":[{"window":"5h","remaining_fraction":0.5}]}]}}}`)
	if _, err := antigravity.NewAdapter().Normalize(domain.FetchResult{
		ProviderID: antigravity.ProviderID,
		FetchedAt:  time.Now().UTC(),
		Payload:    nonZeroTurns,
	}, antigravity.Panel()); !errors.Is(err, domain.ErrProviderBadResponse) {
		t.Fatalf("num_turns=1 err = %v, want ErrProviderBadResponse", err)
	}
}
