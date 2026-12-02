package ui

import (
	"testing"
	"time"

	"boku/internal/domain"
)

func TestGroupAndEpisodeSummary(t *testing.T) {
	day0 := time.Date(2026, 12, 2, 0, 0, 0, 0, shanghaiZone)
	day7 := day0.AddDate(0, 0, 7)
	items := []domain.EpisodeRelease{
		{SubjectID: 1, SubjectName: "A", EpisodeSort: 1, EpisodeName: "first", AirDate: day0},
		{SubjectID: 1, SubjectName: "A", EpisodeSort: 2, AirDate: day0},
		{SubjectID: 2, SubjectName: "B", EpisodeSort: 1, AirDate: day0},
		{SubjectID: 1, SubjectName: "A", EpisodeSort: 3, AirDate: day7},
	}
	updates := Group(items)
	if len(updates) != 3 || len(updates[0].Episodes) != 2 || len(updates[2].Episodes) != 1 {
		t.Fatalf("grouped updates = %#v", updates)
	}
	if got, want := EpisodeSummary(updates[0].Episodes), "第 1 集 · first、第 2 集"; got != want {
		t.Fatalf("summary = %q, want %q", got, want)
	}

	todayOnly := TodayItems(items, day0.Add(10*time.Hour))
	if len(todayOnly) != 3 {
		t.Fatalf("todayOnly = %d, want 3", len(todayOnly))
	}
}

func TestScheduleLabel(t *testing.T) {
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, shanghaiZone) // 周三
	cases := []struct {
		offset    int
		wantLabel string
		wantToday bool
	}{
		{0, "今天", true},
		{1, "明天", false},
		{2, "后天", false},
		{3, "12-05 周六", false},
		{7, "12-09 周三", false},
	}
	for _, tc := range cases {
		day := time.Date(2026, 12, 2+tc.offset, 0, 0, 0, 0, shanghaiZone)
		label, isToday := ScheduleLabel(day, now)
		if label != tc.wantLabel || isToday != tc.wantToday {
			t.Errorf("offset %d: got (%q, %v), want (%q, %v)", tc.offset, label, isToday, tc.wantLabel, tc.wantToday)
		}
	}
}
