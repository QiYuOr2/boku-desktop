package ui

import (
	"testing"
	"time"
)

func TestComputeDashboardMetricsAdaptsWithoutOverflow(t *testing.T) {
	// 覆盖 3×6、4×6、3×12、4×12、5×12 等所有允许尺寸，保证周柱图、月热力与排行均不超 bodyH。
	sizes := []struct {
		name      string
		w, h      float32
		expectNar bool
	}{
		{"3x6", 477, 236, true},
		{"4x6", 477, 318, true},
		{"3x12", 964, 236, false},
		{"4x12", 964, 318, false},
		{"5x12", 964, 400, false},
	}
	for _, tc := range sizes {
		m := computeDashboardMetrics(tc.w, tc.h)
		if m.narrow != tc.expectNar {
			t.Fatalf("%s narrow = %v, want %v", tc.name, m.narrow, tc.expectNar)
		}
		// 周柱左栏总高：figure(46) + gap(8) + pad(8) + weekPlotH + gap(4) + label(14) = 80 + weekPlotH。
		if 80+m.weekPlotH > m.bodyH {
			t.Fatalf("%s week plot overflows bodyH: 80+%v > %v", tc.name, m.weekPlotH, m.bodyH)
		}
		// 月历左栏总高（最坏 6 周）：weekday(14) + 2*gap(8) + 6*monthCell + 5*monthGap + legend(14) = 36 + 6*monthCell + 5*monthGap。
		monthTotal := 36 + 6*m.monthCell + 5*m.monthGap
		if monthTotal > m.bodyH {
			t.Fatalf("%s month grid overflows bodyH: %v > %v", tc.name, monthTotal, m.bodyH)
		}
		if m.rankLimit < 2 {
			t.Fatalf("%s rankLimit = %d, want >= 2", tc.name, m.rankLimit)
		}
	}

	wide3 := computeDashboardMetrics(964, 236)
	wide4 := computeDashboardMetrics(964, 318)
	wide5 := computeDashboardMetrics(964, 400)
	if wide4.weekPlotH <= wide3.weekPlotH {
		t.Fatalf("4×12 weekPlotH (%v) should exceed 3×12 (%v)", wide4.weekPlotH, wide3.weekPlotH)
	}
	if wide5.weekPlotH <= wide4.weekPlotH {
		t.Fatalf("5×12 weekPlotH (%v) should exceed 4×12 (%v)", wide5.weekPlotH, wide4.weekPlotH)
	}
	if wide4.monthCell <= wide3.monthCell {
		t.Fatalf("4×12 monthCell (%v) should exceed 3×12 (%v)", wide4.monthCell, wide3.monthCell)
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
