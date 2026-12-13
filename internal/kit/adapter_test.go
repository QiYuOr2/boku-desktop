package kit

import (
	"errors"
	"testing"
	"time"

	"boku/internal/domain"
)

func TestProviderIDOfAndBadResponse(t *testing.T) {
	res := domain.FetchResult{Endpoint: "/v1/test", HTTPStatus: 200, Payload: []byte("bad")}
	if got := ProviderIDOf(res, "fallback"); got != "fallback" {
		t.Fatalf("got %q, want fallback", got)
	}
	res.ProviderID = "explicit"
	if got := ProviderIDOf(res, "fallback"); got != "explicit" {
		t.Fatalf("got %q, want explicit", got)
	}

	err := BadResponse(res, "fallback", "invalid %s", "json")
	var bad *domain.BadResponseError
	if !errors.As(err, &bad) {
		t.Fatalf("expected BadResponseError, got %T", err)
	}
	if bad.ProviderID != "explicit" || bad.Reason != "invalid json" {
		t.Fatalf("unexpected error fields: %+v", bad)
	}
}

func TestBuildObservations(t *testing.T) {
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	all := []domain.Metric{
		{Key: "balance", ValueType: domain.ValueTypeNumber},
		{Key: "extra", ValueType: domain.ValueTypeText},
	}
	lookup := func(key string) (domain.Metric, bool) {
		for _, m := range all {
			if m.Key == key {
				return m, true
			}
		}
		return domain.Metric{}, false
	}

	t.Run("happy path with optional key", func(t *testing.T) {
		obs, err := BuildObservations(
			ObservationSpec{
				RequestedKeys: []string{"balance"},
				AllMetrics:    all,
				OptionalKeys:  []string{"extra"},
				Lookup:        lookup,
			},
			map[string]domain.Value{
				"balance": domain.NumberValue(100),
				"extra":   domain.TextValue("ok"),
			},
			now,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(obs) != 2 || obs[0].MetricKey != "balance" || obs[1].MetricKey != "extra" {
			t.Fatalf("unexpected observations: %+v", obs)
		}
	})

	t.Run("empty requested keys filtered to present", func(t *testing.T) {
		obs, err := BuildObservations(
			ObservationSpec{
				AllMetrics:           all,
				Lookup:               lookup,
				FilterEmptyToPresent: true,
			},
			map[string]domain.Value{"balance": domain.NumberValue(100)},
			now,
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(obs) != 1 || obs[0].MetricKey != "balance" {
			t.Fatalf("unexpected observations: %+v", obs)
		}
	})

	t.Run("unknown metric", func(t *testing.T) {
		_, err := BuildObservations(
			ObservationSpec{RequestedKeys: []string{"unknown"}, Lookup: lookup},
			map[string]domain.Value{},
			now,
		)
		if err == nil {
			t.Fatal("expected error for unknown metric")
		}
	})

	t.Run("missing value", func(t *testing.T) {
		_, err := BuildObservations(
			ObservationSpec{RequestedKeys: []string{"balance"}, Lookup: lookup},
			map[string]domain.Value{},
			now,
		)
		if err == nil {
			t.Fatal("expected error for missing value")
		}
	})

	t.Run("type mismatch", func(t *testing.T) {
		_, err := BuildObservations(
			ObservationSpec{RequestedKeys: []string{"balance"}, Lookup: lookup},
			map[string]domain.Value{"balance": domain.TextValue("nope")},
			now,
		)
		if err == nil {
			t.Fatal("expected error for type mismatch")
		}
	})
}
