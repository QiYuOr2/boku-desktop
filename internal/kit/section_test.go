package kit

import (
	"encoding/json"
	"testing"
)

func TestDecodeSectionKey(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		var got int
		values := map[string]json.RawMessage{"count": json.RawMessage(`42`)}
		if err := DecodeSectionKey(values, "count", &got); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 42 {
			t.Fatalf("got %d, want 42", got)
		}
	})

	t.Run("missing key preserves default", func(t *testing.T) {
		got := 99
		if err := DecodeSectionKey(map[string]json.RawMessage{}, "count", &got); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 99 {
			t.Fatalf("got %d, want 99", got)
		}
	})

	t.Run("invalid json returns keyed error", func(t *testing.T) {
		var got int
		values := map[string]json.RawMessage{"count": json.RawMessage(`"bad"`)}
		if err := DecodeSectionKey(values, "count", &got); err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}
