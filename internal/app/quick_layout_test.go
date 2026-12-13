package app

import (
	"boku/internal/clipboard"
	"boku/internal/domain"
	"boku/internal/panel/deepseek"
	"boku/internal/preferences"
	"context"
	"path/filepath"
	"testing"
)

func TestQuickLayoutResolvesProviderAndSettingsEntry(t *testing.T) {
	state := testState(t, newTestProvider(t), withCredential(newTestStore(t)), "0.1.0")
	id, found := state.quickPanelID("deepseek")
	if !found || id != deepseek.PanelID {
		t.Fatalf("panel = %q, %v", id, found)
	}
	for _, page := range state.settingsPages() {
		if page.kind == sectionQuickLayout && page.name == "悬浮窗布局" && page.build != nil {
			return
		}
	}
	t.Fatal("layout settings entry is missing")
}

func TestHiddenReadingBlockDoesNotEnlargeWindow(t *testing.T) {
	layout := preferences.NewQuickWindowLayout()
	state := &State{bilibiliService: testBilibili{}, quickWindowLayout: layout}
	if !state.readingBlocksOn() {
		t.Fatal("visible block should enlarge window")
	}
	layout.SetVisible("bilibili", false)
	if state.readingBlocksOn() {
		t.Fatal("hidden block should not enlarge window")
	}
}

func TestReadingBlocksOn(t *testing.T) {
	if (&State{}).readingBlocksOn() {
		t.Error("no services at all reported a reading block")
	}
	state := &State{bilibiliService: testBilibili{}}
	if !state.readingBlocksOn() {
		t.Error("a followed UP did not count as a reading block")
	}
	state = &State{bilibiliService: testBilibili{noUIDs: true}}
	if state.readingBlocksOn() {
		t.Error("a block with no UIDs counted as a reading block")
	}
}

type stubClipDevice struct {
	content domain.ClipContent
}

func (d *stubClipDevice) Read(context.Context) (domain.ClipContent, error) { return d.content, nil }
func (d *stubClipDevice) WriteText(_ context.Context, text string) error {
	d.content = domain.ClipContent{Kind: domain.ClipKindText, Display: text, Text: text}
	return nil
}
func (d *stubClipDevice) WriteFiles(context.Context, []string) error { return nil }
func (d *stubClipDevice) WriteImage(context.Context, []byte) error   { return nil }

func TestQuickBlockAvailableClipboardRespectsRegionVisibleAndContent(t *testing.T) {
	history, err := clipboard.NewHistory(filepath.Join(t.TempDir(), "clipboard_history.json"))
	if err != nil {
		t.Fatal(err)
	}
	dev := &stubClipDevice{}
	clip, err := clipboard.NewClipboard(clipboard.ClipboardOptions{Device: dev, Store: history, Section: clipboard.NewSection()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(clip.Stop)

	state := &State{clipboard: clip, quickWindowLayout: preferences.NewQuickWindowLayout()}
	if state.quickBlockAvailable("clipboard") {
		t.Fatal("clipboard should not be available when RegionVisible is false")
	}
	if err := clip.SetRegionVisible(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if state.quickBlockAvailable("clipboard") {
		t.Fatal("clipboard should not be available when there is no clipboard content yet")
	}
	dev.content = domain.ClipContent{Kind: domain.ClipKindText, Display: "go up", Text: "go up"}
	clip.Read(context.Background())
	if !state.quickBlockAvailable("clipboard") {
		t.Fatal("clipboard should be available when RegionVisible is true and content exists")
	}
}
