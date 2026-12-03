package ui

import (
	"testing"
	"time"
)

func TestComputeDashboardMetricsAdaptsWidthAndHeight(t *testing.T) {
	narrow := computeDashboardMetrics(458, 292)
	if !narrow.narrow {
		t.Fatal("458×292 should be narrow")
	}
	if narrow.monthCell < 22 || narrow.monthCell > 26 {
		t.Fatalf("narrow 3×4 monthCell = %v, want 22..26", narrow.monthCell)
	}
	if narrow.weekPlotH < 130 {
		t.Fatalf("narrow 3×4 weekPlotH = %v, want >= 130 to avoid bottom blank gap", narrow.weekPlotH)
	}
	if narrow.rankLimit < 4 {
		t.Fatalf("narrow 3×4 rankLimit = %d, want >= 4", narrow.rankLimit)
	}

	wide4 := computeDashboardMetrics(928, 292)
	if wide4.narrow {
		t.Fatal("928×292 should not be narrow")
	}
	if wide4.monthCell != 26 {
		t.Fatalf("wide 6×4 monthCell = %v, want 26", wide4.monthCell)
	}

	wide5 := computeDashboardMetrics(928, 368)
	if wide5.weekPlotH <= wide4.weekPlotH {
		t.Fatalf("6×5 weekPlotH (%v) should exceed 6×4 (%v)", wide5.weekPlotH, wide4.weekPlotH)
	}
	if wide5.monthCell <= wide4.monthCell {
		t.Fatalf("6×5 monthCell (%v) should exceed 6×4 (%v)", wide5.monthCell, wide4.monthCell)
	}
	if wide5.rankLimit <= wide4.rankLimit {
		t.Fatalf("6×5 rankLimit (%d) should exceed 6×4 (%d)", wide5.rankLimit, wide4.rankLimit)
	}
}

func TestFormatDashboardWeekRangeNarrowAndWide(t *testing.T) {
	start := time.Date(2026, 11, 29, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 12, 5, 0, 0, 0, 0, time.Local)
	if got := formatDashboardWeekRange(start, end, true); got != "11/29–12/5" {
		t.Fatalf("narrow week range = %q, want 11/29–12/5", got)
	}
	if got := formatDashboardWeekRange(start, end, false); got != "11月29日 – 12月5日" {
		t.Fatalf("wide week range = %q, want 11月29日 – 12月5日", got)
	}
}
