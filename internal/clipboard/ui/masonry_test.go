package ui

import (
	"strings"
	"testing"
	"time"

	"boku/internal/domain"
)

func TestMasonryColumnsResponsiveBreakpoints(t *testing.T) {
	if got := masonryColumns(920); got != 3 {
		t.Fatalf("920pt cols = %d, want 3", got)
	}
	if got := masonryColumns(640); got != 2 {
		t.Fatalf("640pt cols = %d, want 2", got)
	}
	if got := masonryColumns(400); got != 1 {
		t.Fatalf("400pt cols = %d, want 1", got)
	}
}

func TestMasonryPreviewHeightClampsAspectRatio(t *testing.T) {
	if got := masonryPreviewHeight(0, 0, 300); got != masonryFallbackImgH {
		t.Fatalf("zero dim height = %v, want %v", got, masonryFallbackImgH)
	}
	if got := masonryPreviewHeight(1920, 1080, 300); got <= masonryMinPreviewH || got >= masonryMaxPreviewH {
		t.Fatalf("16:9 height = %v, want inside (%v, %v)", got, masonryMinPreviewH, masonryMaxPreviewH)
	}
	if got := masonryPreviewHeight(2000, 100, 300); got != masonryMinPreviewH {
		t.Fatalf("ultra-wide height = %v, want min %v", got, masonryMinPreviewH)
	}
	if got := masonryPreviewHeight(300, 1600, 300); got != masonryMaxPreviewH {
		t.Fatalf("ultra-tall height = %v, want max %v", got, masonryMaxPreviewH)
	}
}

func TestDistributeMasonryBalancesShortestColumn(t *testing.T) {
	entries := []domain.ClipboardEntry{
		{ID: "tall", Kind: domain.ClipKindImage},
		{ID: "short-1", Kind: domain.ClipKindText},
		{ID: "short-2", Kind: domain.ClipKindText},
		{ID: "next", Kind: domain.ClipKindText},
	}
	buckets := distributeMasonry(entries, 3, func(e domain.ClipboardEntry) float32 {
		if e.ID == "tall" {
			return 240
		}
		return 70
	})
	if len(buckets) != 3 {
		t.Fatalf("buckets = %d, want 3", len(buckets))
	}
	// 前三条按顺序放进 0/1/2 列，第 4 条应补进较短的第 1 列而非较高的第 0 列。
	if len(buckets[0]) != 1 || buckets[0][0].ID != "tall" {
		t.Fatalf("col 0 = %+v, want [tall]", buckets[0])
	}
	if len(buckets[1]) != 2 || buckets[1][1].ID != "next" {
		t.Fatalf("col 1 = %+v, want [short-1, next]", buckets[1])
	}
}

func TestClipCardTextTruncatesAndFormatsFiles(t *testing.T) {
	long := strings.Repeat("你", masonryMaxTextRunes+40)
	got := clipCardText(domain.ClipboardEntry{Kind: domain.ClipKindText, Content: long})
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("expected truncated text to end with ellipsis, got len=%d", len(got))
	}

	files := clipCardText(domain.ClipboardEntry{
		Kind:  domain.ClipKindFile,
		Files: []string{"/a/1.png", "/a/2.png", "/a/3.png", "/a/4.png", "/a/5.png", "/a/6.png"},
	})
	if !strings.Contains(files, "1.png") || !strings.Contains(files, "+2 个文件") {
		t.Fatalf("unexpected file card text: %q", files)
	}
}

func TestCopiedDateTimeIncludesDate(t *testing.T) {
	now := time.Date(2026, 12, 2, 17, 30, 0, 0, time.Local)
	if got := copiedDateTime(time.Time{}, now); got != "" {
		t.Fatalf("zero time = %q, want empty", got)
	}
	sameDay := time.Date(2026, 12, 2, 15, 40, 0, 0, time.Local)
	if got := copiedDateTime(sameDay, now); got != "12-02 15:40" {
		t.Fatalf("same day = %q, want 12-02 15:40", got)
	}
	prevYear := time.Date(2025, 12, 31, 23, 55, 0, 0, time.Local)
	if got := copiedDateTime(prevYear, now); got != "2025-12-31 23:55" {
		t.Fatalf("prev year = %q, want 2025-12-31 23:55", got)
	}
}
