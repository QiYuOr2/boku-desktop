package preferences

import (
	"encoding/json"
	"testing"
)

func TestDashboardSizeLabelUsesRowByCol(t *testing.T) {
	sz := DashboardSize{ColSpan: 6, RowSpan: 2}
	if got := sz.Label(); got != "2×6" {
		t.Fatalf("Label() = %q, want 2×6 (row×col)", got)
	}
}

func TestDashboardLayoutResolveCompactsPartialAvailableModules(t *testing.T) {
	layout := NewDashboardLayout()
	available := []string{
		DashboardBlockDeepSeek,
		DashboardBlockCodex,
		DashboardBlockGrok,
		DashboardBlockClipboard,
		DashboardBlockAnime,
	}
	resolved := layout.Resolve(available)
	if len(resolved) != 5 {
		t.Fatalf("got %d items, want 5", len(resolved))
	}
	byID := map[string]DashboardItem{}
	for _, item := range resolved {
		byID[item.ID] = item
	}
	if byID[DashboardBlockDeepSeek].Row != 0 || byID[DashboardBlockCodex].Row != 0 || byID[DashboardBlockGrok].Row != 0 {
		t.Fatalf("expected DeepSeek/Codex/Grok on row 0, got %+v", resolved)
	}
	if byID[DashboardBlockClipboard].Row != 2 || byID[DashboardBlockClipboard].ColSpan != 6 || byID[DashboardBlockClipboard].RowSpan != 3 {
		t.Fatalf("unexpected clipboard placement: %+v", byID[DashboardBlockClipboard])
	}
	if byID[DashboardBlockAnime].Row != 2 || byID[DashboardBlockAnime].Col != 6 || byID[DashboardBlockAnime].RowSpan != 3 {
		t.Fatalf("unexpected anime placement: %+v", byID[DashboardBlockAnime])
	}
	if got := DashboardTotalRows(resolved); got != 5 {
		t.Fatalf("total rows = %d, want 5", got)
	}
}

func TestDashboardLayoutPlaceResolvesCollisionsAndClampsColumns(t *testing.T) {
	layout := NewDashboardLayout()
	available := []string{
		DashboardBlockDeepSeek,
		DashboardBlockCodex,
		DashboardBlockGrok,
		DashboardBlockClipboard,
		DashboardBlockAnime,
	}

	// 把剪贴板（3×6）拖到最右侧第 10 列（应自动钳到第 6 列）第 0 行，推挤原卡片。
	layout.Place(DashboardBlockClipboard, 10, 0, available)
	resolved := layout.Resolve(available)
	for i := 0; i < len(resolved); i++ {
		if resolved[i].Col+resolved[i].ColSpan > DashboardGridCols {
			t.Fatalf("item out of bounds: %+v", resolved[i])
		}
		for j := i + 1; j < len(resolved); j++ {
			if rectsOverlap(resolved[i], resolved[j]) {
				t.Fatalf("overlapping items: %+v vs %+v", resolved[i], resolved[j])
			}
		}
	}
	clip, _ := layout.Item(DashboardBlockClipboard)
	if clip.Col != 6 || clip.Row != 0 {
		t.Fatalf("clipboard = (%d,%d), want (6,0)", clip.Col, clip.Row)
	}
}

func TestDashboardLayoutResizeValidatesMultiplesAndTwoRowCards(t *testing.T) {
	layout := NewDashboardLayout()
	available := []string{
		DashboardBlockDeepSeek,
		DashboardBlockCodex,
		DashboardBlockClipboard,
		DashboardBlockAnime,
		DashboardBlockBilibili,
	}

	// 剪贴板、动画、B站 UP 卡片均支持 2 行高度（如 2×6 / 2×4）。
	for _, id := range []string{DashboardBlockClipboard, DashboardBlockAnime, DashboardBlockBilibili} {
		layout.Resize(id, 6, 2, available)
		got, _ := layout.Item(id)
		if got.ColSpan != 6 || got.RowSpan != 2 {
			t.Fatalf("%s resize to 2×6 = %+v, want colSpan=6 rowSpan=2", id, got)
		}
	}

	// 将右侧的 anime 调高为 6×6，保留在合法 6 列上限内。
	layout.Resize(DashboardBlockAnime, 6, 6, available)
	anime, _ := layout.Item(DashboardBlockAnime)
	if anime.ColSpan != 6 || anime.RowSpan != 6 {
		t.Fatalf("anime after resize = %+v, want 6×6", anime)
	}

	// 自由拖拽宽高：支持任意在 [Min, Max] 范围内的列数与行数（不再受限于固定预设）。
	layout.Resize(DashboardBlockAnime, 7, 4, available)
	if got, _ := layout.Item(DashboardBlockAnime); got.ColSpan != 7 || got.RowSpan != 4 {
		t.Fatalf("anime free resize to 4×7 = %+v, want colSpan=7 rowSpan=4", got)
	}

	// 右侧的 codex 放到 col=8 后扩宽到 2×8 必须左移到 col=4。
	layout.Place(DashboardBlockCodex, 8, 0, available)
	layout.Resize(DashboardBlockCodex, 8, 2, available)
	codex, _ := layout.Item(DashboardBlockCodex)
	if codex.Col != 4 || codex.ColSpan != 8 || codex.RowSpan != 2 {
		t.Fatalf("codex after resize = %+v, want col=4 2×8", codex)
	}

	// 超出上下限的尺寸应安全钳制到边界，而不是报错或越界。
	layout.Resize(DashboardBlockDeepSeek, 1, 99, available)
	ds, _ := layout.Item(DashboardBlockDeepSeek)
	dsBounds := DashboardBounds(DashboardBlockDeepSeek)
	if ds.ColSpan != dsBounds.MinColSpan || ds.RowSpan != dsBounds.MaxRowSpan {
		t.Fatalf("deepseek out-of-range resize = %d×%d, want %d×%d", ds.RowSpan, ds.ColSpan, dsBounds.MaxRowSpan, dsBounds.MinColSpan)
	}

	resolved := layout.Resolve(available)
	for i := 0; i < len(resolved); i++ {
		for j := i + 1; j < len(resolved); j++ {
			if rectsOverlap(resolved[i], resolved[j]) {
				t.Fatalf("overlap after resize: %+v vs %+v", resolved[i], resolved[j])
			}
		}
	}
}

func TestDashboardLayoutEncodeDecodeRoundTripAndInvalidInput(t *testing.T) {
	layout := NewDashboardLayout()
	available := []string{DashboardBlockDeepSeek, DashboardBlockClipboard, DashboardBlockAnime}
	layout.Resize(DashboardBlockDeepSeek, 6, 2, available)
	layout.SetVisible(DashboardBlockAnime, false, available)

	encoded, err := layout.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	rawBytes, err := json.Marshal(encoded[dashboardLayoutKey])
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	reloaded := NewDashboardLayout()
	if err := reloaded.Decode(map[string]json.RawMessage{dashboardLayoutKey: rawBytes}); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	ds, _ := reloaded.Item(DashboardBlockDeepSeek)
	if ds.ColSpan != 6 || ds.RowSpan != 2 {
		t.Fatalf("reloaded deepseek = %+v, want 2×6", ds)
	}
	if reloaded.Visible(DashboardBlockAnime) {
		t.Fatalf("reloaded anime should be hidden")
	}
	hidden := reloaded.HiddenIDs(available)
	if len(hidden) != 1 || hidden[0] != DashboardBlockAnime {
		t.Fatalf("hidden = %v, want [anime]", hidden)
	}

	// 畸形 JSON 返回错误；旧 6 列文件回退到 12 列默认排布；同列数越界数据安全钳制。
	bad := NewDashboardLayout()
	if err := bad.Decode(map[string]json.RawMessage{dashboardLayoutKey: json.RawMessage(`"not-an-object"`)}); err == nil {
		t.Fatal("expected error for malformed dashboardLayout")
	}
	if err := bad.Decode(map[string]json.RawMessage{dashboardLayoutKey: json.RawMessage(`{"version":2,"cols":6,"items":[{"id":"deepseek","col":0,"row":0,"colSpan":2,"rowSpan":2}]}`)}); err != nil {
		t.Fatalf("unexpected error on legacy cols: %v", err)
	}
	dsLegacy, _ := bad.Item(DashboardBlockDeepSeek)
	if dsLegacy.ColSpan != 4 || dsLegacy.RowSpan != 2 {
		t.Fatalf("legacy cols should reset to default 2×4, got %+v", dsLegacy)
	}
	if err := bad.Decode(map[string]json.RawMessage{dashboardLayoutKey: json.RawMessage(`{"version":3,"cols":12,"items":[{"id":"unknown","col":0,"row":0,"colSpan":4,"rowSpan":2},{"id":"codex","col":19,"row":-2,"colSpan":19,"rowSpan":19}]}`)}); err != nil {
		t.Fatalf("unexpected error normalizing stored items: %v", err)
	}
	codex, _ := bad.Item(DashboardBlockCodex)
	codexBounds := DashboardBounds(DashboardBlockCodex)
	if codex.Col != 0 || codex.Row != 0 || codex.ColSpan != codexBounds.MaxColSpan || codex.RowSpan != codexBounds.MaxRowSpan {
		t.Fatalf("normalized codex = %+v, want col=0 row=0 %d×%d", codex, codexBounds.MaxRowSpan, codexBounds.MaxColSpan)
	}
}
