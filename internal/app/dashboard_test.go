package app

import (
	"testing"

	"boku/internal/preferences"
)

func TestDashboardClipboardLimitAdaptsToCardHeight(t *testing.T) {
	cases := []struct {
		name string
		h    float32
		want int
	}{
		{name: "fallback_zero", h: 0, want: bentoClipFallback},
		{name: "fallback_negative", h: -20, want: bentoClipFallback},
		{name: "tiny_clamps_to_one", h: 64, want: 1},
		{name: "row_span_2", h: 2*bentoCellHeight + bentoGap, want: 2},
		{name: "row_span_3", h: 3*bentoCellHeight + 2*bentoGap, want: 5},
		{name: "row_span_4", h: 4*bentoCellHeight + 3*bentoGap, want: 7},
		{name: "row_span_5", h: 5*bentoCellHeight + 4*bentoGap, want: 9},
		{name: "row_span_6", h: 6*bentoCellHeight + 5*bentoGap, want: 12},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := dashboardClipboardLimit(tc.h); got != tc.want {
				t.Fatalf("dashboardClipboardLimit(%v) = %d, want %d", tc.h, got, tc.want)
			}
		})
	}
}

func TestSnapDashboardResizeClampsAxesAndBounds(t *testing.T) {
	cellW := float32(69.33)
	stepX := cellW + bentoGap
	stepY := bentoCellHeight + bentoGap

	item := preferences.DashboardItem{ID: preferences.DashboardBlockClipboard, Col: 2, Row: 0, ColSpan: 6, RowSpan: 3}

	// 仅拖右边缘：宽度 +2 列，高度不变。
	c, r := snapDashboardResize(item, resizeAxisE, 2*stepX, 3*stepY, cellW)
	if c != 8 || r != 3 {
		t.Fatalf("axis E got %d×%d, want 3×8", r, c)
	}
	// 仅拖下边缘：高度 -1 行（允许缩至 2 行），宽度不变。
	c, r = snapDashboardResize(item, resizeAxisS, 3*stepX, -1*stepY, cellW)
	if c != 6 || r != 2 {
		t.Fatalf("axis S got %d×%d, want 2×6", r, c)
	}
	// 拖右下角超右边界：Col=2 时最大列跨度为 12-2=10。
	c, r = snapDashboardResize(item, resizeAxisSE, 9*stepX, 2*stepY, cellW)
	if c != 10 || r != 5 {
		t.Fatalf("axis SE clamp right edge got %d×%d, want 5×10", r, c)
	}
	// 拖到极小值：钳制到模块最小宽高（剪贴板 2×3）。
	c, r = snapDashboardResize(item, resizeAxisSE, -10*stepX, -10*stepY, cellW)
	if c != 3 || r != 2 {
		t.Fatalf("axis SE clamp min got %d×%d, want 2×3", r, c)
	}
}

func TestApplyLockedScrollBoundsAndCoalescing(t *testing.T) {
	// 无溢出内容时放行，不拦截外层看板滚动。
	flat := &dashboardCardScroll{}
	if applyLockedScroll(flat, 40, false) {
		t.Fatal("expected non-overflowing card to pass scroll through")
	}
	if applyLockedScroll(nil, 40, false) {
		t.Fatal("expected nil scroll to return false")
	}

	// 有溢出内容时消费事件，并将目标位置钳制在 [0, MaxY] 内（触顶/触底仍返回 true 防止滚动穿透）。
	scroll := &dashboardCardScroll{}
	scroll.state.MaxY = 120
	if applyLockedScroll(scroll, 0, true) {
		t.Fatal("expected zero delta to return false")
	}
	if !applyLockedScroll(scroll, 50, false) {
		t.Fatal("expected wheel scroll to be consumed")
	}
	if scroll.targetY != 50 {
		t.Fatalf("targetY = %v, want 50", scroll.targetY)
	}
	// 连续滚轮事件在滑行期间累加目标位置，而不是覆盖丢帧。
	if !applyLockedScroll(scroll, 100, false) {
		t.Fatal("expected second wheel scroll to be consumed")
	}
	if scroll.targetY != 120 {
		t.Fatalf("clamped bottom targetY = %v, want 120", scroll.targetY)
	}
	// 触底继续向下滚仍消费事件，阻断外层看板滚动。
	if !applyLockedScroll(scroll, 40, true) {
		t.Fatal("expected overscroll at bottom to stay locked")
	}
	if scroll.targetY != 120 {
		t.Fatalf("overscroll bottom targetY = %v, want 120", scroll.targetY)
	}
	// 向上回滚至顶部并超界，目标钳制在 0 且继续消费。
	if !applyLockedScroll(scroll, -200, true) {
		t.Fatal("expected overscroll at top to stay locked")
	}
	if scroll.targetY != 0 {
		t.Fatalf("clamped top targetY = %v, want 0", scroll.targetY)
	}
}
