package app

import "testing"

func TestSettingsSectionIndexFollowsThePage(t *testing.T) {
	sections := []settingsSectionBox{
		{kind: sectionAPIKey},
		{kind: sectionTranslate},
		{kind: sectionLive},
		{kind: sectionClipboard},
		{kind: sectionAbout},
	}
	index, ok := settingsSectionIndex(sectionLive, sections)
	if !ok || index != 2 || sections[index].kind != sectionLive {
		t.Fatalf("live index = %d ok %v", index, ok)
	}
	if ordinal := int(sectionLive); ordinal < len(sections) && sections[ordinal].kind == sectionLive {
		t.Fatal("sectionLive ordinal selects the live section; the lookup is no longer what keeps the scroll on the inserted section")
	}
}

func TestSettingsTargetYClampsAndOffsetsViewport(t *testing.T) {
	if got := settingsTargetY(0, 620, 0); got != 620-settingsAnchor {
		t.Fatalf("settingsTargetY(0, 620, 0) = %v, want %v", got, 620-settingsAnchor)
	}
	if got := settingsTargetY(120, 400, 40); got != 120+360-settingsAnchor {
		t.Fatalf("settingsTargetY(120, 400, 40) = %v, want %v", got, 120+360-settingsAnchor)
	}
	if got := settingsTargetY(0, 10, 0); got != 0 {
		t.Fatalf("settingsTargetY above anchor = %v, want 0", got)
	}
}
