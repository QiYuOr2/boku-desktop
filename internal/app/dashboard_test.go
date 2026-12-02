package app

import "testing"

func TestDashboardClipboardLimitAdaptsToCardHeight(t *testing.T) {
	cases := []struct {
		name string
		h    float32
		want int
	}{
		{name: "fallback_zero", h: 0, want: bentoClipFallback},
		{name: "fallback_negative", h: -20, want: bentoClipFallback},
		{name: "tiny_clamps_to_one", h: 64, want: 1},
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
