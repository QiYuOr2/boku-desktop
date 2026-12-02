package preferences

import (
	"encoding/json"
	"testing"
)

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
	if byID[DashboardBlockClipboard].Row != 2 || byID[DashboardBlockClipboard].ColSpan != 3 || byID[DashboardBlockClipboard].RowSpan != 3 {
		t.Fatalf("unexpected clipboard placement: %+v", byID[DashboardBlockClipboard])
	}
	if byID[DashboardBlockAnime].Row != 2 || byID[DashboardBlockAnime].Col != 3 || byID[DashboardBlockAnime].RowSpan != 3 {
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

	// 把剪贴板（3×4）拖到最右侧第 5 列（应自动钳到第 3 列）第 0 行，推挤原卡片。
	layout.Place(DashboardBlockClipboard, 5, 0, available)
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
	if clip.Col != 3 || clip.Row != 0 {
		t.Fatalf("clipboard = (%d,%d), want (3,0)", clip.Col, clip.Row)
	}
}

func TestDashboardLayoutResizeValidatesMultiplesAndClampsBounds(t *testing.T) {
	layout := NewDashboardLayout()
	available := []string{
		DashboardBlockDeepSeek,
		DashboardBlockCodex,
		DashboardBlockClipboard,
		DashboardBlockAnime,
	}

	// 将右侧的 anime 从 3×3 调高为 3×6，保留在合法 3 列上限内。
	layout.Resize(DashboardBlockAnime, 3, 6, available)
	anime, _ := layout.Item(DashboardBlockAnime)
	if anime.Col != 3 || anime.ColSpan != 3 || anime.RowSpan != 6 {
		t.Fatalf("anime after resize = %+v, want col=3 3×6", anime)
	}

	// anime / clipboard / bilibili 宽度上限为 3 列，超宽尺寸（4×3 / 6×3）回退到默认 3×3。
	layout.Resize(DashboardBlockAnime, 6, 3, available)
	if got, _ := layout.Item(DashboardBlockAnime); got.ColSpan != 3 || got.RowSpan != 3 {
		t.Fatalf("anime 6×3 should clamp to default 3×3, got %+v", got)
	}
	layout.Resize(DashboardBlockClipboard, 4, 3, available)
	if got, _ := layout.Item(DashboardBlockClipboard); got.ColSpan != 3 || got.RowSpan != 3 {
		t.Fatalf("clipboard 4×3 should clamp to default 3×3, got %+v", got)
	}
	layout.Resize(DashboardBlockBilibili, 6, 3, available)
	if got, _ := layout.Item(DashboardBlockBilibili); got.ColSpan != 3 || got.RowSpan != 3 {
		t.Fatalf("bilibili 6×3 should clamp to default 3×3, got %+v", got)
	}

	// 右侧的 codex 从 col=2 扩宽到 4×2 时仍应保持在 6 列边界内；放到 col=4 后扩宽到 4×2 必须左移到 col=2。
	layout.Place(DashboardBlockCodex, 4, 0, available)
	layout.Resize(DashboardBlockCodex, 4, 2, available)
	codex, _ := layout.Item(DashboardBlockCodex)
	if codex.Col != 2 || codex.ColSpan != 4 || codex.RowSpan != 2 {
		t.Fatalf("codex after resize = %+v, want col=2 4×2", codex)
	}

	// 非法倍数尺寸（如 5×5）自动回退到模块默认尺寸 2×2。
	layout.Resize(DashboardBlockDeepSeek, 5, 5, available)
	ds, _ := layout.Item(DashboardBlockDeepSeek)
	if ds.ColSpan != 2 || ds.RowSpan != 2 {
		t.Fatalf("deepseek invalid resize = %d×%d, want default 2×2", ds.ColSpan, ds.RowSpan)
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
	layout.Resize(DashboardBlockDeepSeek, 3, 2, available)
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
	if ds.ColSpan != 3 || ds.RowSpan != 2 {
		t.Fatalf("reloaded deepseek = %+v, want 3×2", ds)
	}
	if reloaded.Visible(DashboardBlockAnime) {
		t.Fatalf("reloaded anime should be hidden")
	}
	hidden := reloaded.HiddenIDs(available)
	if len(hidden) != 1 || hidden[0] != DashboardBlockAnime {
		t.Fatalf("hidden = %v, want [anime]", hidden)
	}

	// 畸形 JSON 返回错误；旧列数文件回退到 6 列默认排布；同列数越界数据安全钳制。
	bad := NewDashboardLayout()
	if err := bad.Decode(map[string]json.RawMessage{dashboardLayoutKey: json.RawMessage(`"not-an-object"`)}); err == nil {
		t.Fatal("expected error for malformed dashboardLayout")
	}
	if err := bad.Decode(map[string]json.RawMessage{dashboardLayoutKey: json.RawMessage(`{"cols":4,"items":[{"id":"deepseek","col":0,"row":0,"colSpan":1,"rowSpan":1}]}`)}); err != nil {
		t.Fatalf("unexpected error on legacy cols: %v", err)
	}
	dsLegacy, _ := bad.Item(DashboardBlockDeepSeek)
	if dsLegacy.ColSpan != 2 || dsLegacy.RowSpan != 2 {
		t.Fatalf("legacy cols should reset to default 2×2, got %+v", dsLegacy)
	}
	if err := bad.Decode(map[string]json.RawMessage{dashboardLayoutKey: json.RawMessage(`{"version":2,"cols":6,"items":[{"id":"unknown","col":0,"row":0,"colSpan":2,"rowSpan":2},{"id":"codex","col":9,"row":-2,"colSpan":9,"rowSpan":9}]}`)}); err != nil {
		t.Fatalf("unexpected error normalizing stored items: %v", err)
	}
	codex, _ := bad.Item(DashboardBlockCodex)
	if codex.Col != 4 || codex.Row != 0 || codex.ColSpan != 2 || codex.RowSpan != 2 {
		t.Fatalf("normalized codex = %+v, want col=4 row=0 2×2", codex)
	}
}
