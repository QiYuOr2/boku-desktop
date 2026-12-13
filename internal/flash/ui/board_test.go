package ui

import (
	"testing"

	"boku/internal/flash"
)

func TestFlashMasonryColumnsAndDistribution(t *testing.T) {
	if got := flashMasonryColumns(900); got != 3 {
		t.Fatalf("width 900 cols = %d, want 3", got)
	}
	if got := flashMasonryColumns(640); got != 2 {
		t.Fatalf("width 640 cols = %d, want 2", got)
	}
	if got := flashMasonryColumns(360); got != 1 {
		t.Fatalf("width 360 cols = %d, want 1", got)
	}

	entries := []flash.Entry{
		{ID: "1", Text: "short"},
		{ID: "2", Text: "longer\nmultiline\nnote\nwith\nseveral\nlines"},
		{ID: "3", Text: "medium note"},
		{ID: "4", Text: "another short"},
	}
	buckets := distributeFlashMasonry(entries, 2, func(e flash.Entry) float32 {
		return estimateFlashCardHeight(e, 300)
	})
	if len(buckets) != 2 {
		t.Fatalf("len(buckets) = %d, want 2", len(buckets))
	}
	total := len(buckets[0]) + len(buckets[1])
	if total != len(entries) {
		t.Fatalf("distributed total = %d, want %d", total, len(entries))
	}
}
