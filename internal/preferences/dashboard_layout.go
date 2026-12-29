package preferences

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

const (
	// DashboardGridCols 是主窗口看板便当式网格的固定列数（12 列正方形细分网格，支持 1/4、1/3、1/2、2/3、全宽组合）。
	DashboardGridCols  = 12
	dashboardLayoutVer = 3

	DashboardBlockDeepSeek      = "deepseek"
	DashboardBlockCodex         = "codex"
	DashboardBlockAntigravity   = "antigravity"
	DashboardBlockGrok          = "grok"
	DashboardBlockGitHubActions = "github_actions"
	DashboardBlockSmartEnergy   = "smartenergy"
	DashboardBlockTokensCI      = "tokensci"
	DashboardBlockClipboard     = "clipboard"
	DashboardBlockAnime         = "anime"
	DashboardBlockBilibili      = "bilibili"
	DashboardBlockPlaytime      = "playtime"

	dashboardLayoutKey         = "dashboardLayout"
	dashboardLayoutSectionName = "dashboard-layout"
)

// DashboardSize 是网格单元的整数倍宽高（展示标签采用「行×列」）。
type DashboardSize struct {
	ColSpan int
	RowSpan int
}

func (s DashboardSize) Label() string {
	return fmt.Sprintf("%d×%d", s.RowSpan, s.ColSpan)
}

// DashboardItem 描述主窗口看板中单个模块在 4 列网格中的位置、固定倍数尺寸与显隐态。
type DashboardItem struct {
	ID      string `json:"id"`
	Col     int    `json:"col"`
	Row     int    `json:"row"`
	ColSpan int    `json:"colSpan"`
	RowSpan int    `json:"rowSpan"`
	Hidden  bool   `json:"hidden,omitempty"`
}

var defaultDashboardItems = []DashboardItem{
	{ID: DashboardBlockDeepSeek, Col: 0, Row: 0, ColSpan: 4, RowSpan: 2},
	{ID: DashboardBlockCodex, Col: 4, Row: 0, ColSpan: 4, RowSpan: 2},
	{ID: DashboardBlockGrok, Col: 8, Row: 0, ColSpan: 4, RowSpan: 2},
	{ID: DashboardBlockGitHubActions, Col: 0, Row: 2, ColSpan: 4, RowSpan: 2},
	{ID: DashboardBlockAntigravity, Col: 4, Row: 2, ColSpan: 4, RowSpan: 2},
	{ID: DashboardBlockSmartEnergy, Col: 8, Row: 2, ColSpan: 4, RowSpan: 2},
	{ID: DashboardBlockClipboard, Col: 0, Row: 4, ColSpan: 6, RowSpan: 3},
	{ID: DashboardBlockAnime, Col: 6, Row: 4, ColSpan: 6, RowSpan: 3},
	{ID: DashboardBlockBilibili, Col: 0, Row: 7, ColSpan: 6, RowSpan: 3},
	{ID: DashboardBlockTokensCI, Col: 6, Row: 7, ColSpan: 6, RowSpan: 3},
	{ID: DashboardBlockPlaytime, Col: 0, Row: 10, ColSpan: 12, RowSpan: 4},
}

// DashboardSizeBounds 描述单个看板模块允许自由拖拽缩放的列数与行数上下限。
type DashboardSizeBounds struct {
	MinColSpan int
	MaxColSpan int
	MinRowSpan int
	MaxRowSpan int
}

// DashboardBounds 返回指定模块可自由调整的宽高格数范围（取代固定 M×N 预设列表）。
func DashboardBounds(id string) DashboardSizeBounds {
	switch id {
	case DashboardBlockDeepSeek, DashboardBlockCodex, DashboardBlockAntigravity, DashboardBlockGrok, DashboardBlockGitHubActions, DashboardBlockSmartEnergy:
		return DashboardSizeBounds{MinColSpan: 3, MaxColSpan: DashboardGridCols, MinRowSpan: 2, MaxRowSpan: 6}
	case DashboardBlockClipboard, DashboardBlockAnime, DashboardBlockBilibili:
		return DashboardSizeBounds{MinColSpan: 3, MaxColSpan: DashboardGridCols, MinRowSpan: 2, MaxRowSpan: 8}
	case DashboardBlockTokensCI:
		return DashboardSizeBounds{MinColSpan: 4, MaxColSpan: DashboardGridCols, MinRowSpan: 2, MaxRowSpan: 6}
	case DashboardBlockPlaytime:
		return DashboardSizeBounds{MinColSpan: 5, MaxColSpan: DashboardGridCols, MinRowSpan: 4, MaxRowSpan: 8}
	default:
		return DashboardSizeBounds{}
	}
}

func defaultDashboardSize(id string) DashboardSize {
	for _, item := range defaultDashboardItems {
		if item.ID == id {
			return DashboardSize{ColSpan: item.ColSpan, RowSpan: item.RowSpan}
		}
	}
	return DashboardSize{ColSpan: 4, RowSpan: 2}
}

func knownDashboardBlock(id string) bool {
	b := DashboardBounds(id)
	return b.MaxColSpan > 0 && b.MaxRowSpan > 0
}

func clampDashboardSize(id string, colSpan, rowSpan int) (int, int) {
	b := DashboardBounds(id)
	if b.MaxColSpan <= 0 || b.MaxRowSpan <= 0 {
		def := defaultDashboardSize(id)
		return def.ColSpan, def.RowSpan
	}
	if colSpan < b.MinColSpan {
		colSpan = b.MinColSpan
	}
	if colSpan > b.MaxColSpan {
		colSpan = b.MaxColSpan
	}
	if rowSpan < b.MinRowSpan {
		rowSpan = b.MinRowSpan
	}
	if rowSpan > b.MaxRowSpan {
		rowSpan = b.MaxRowSpan
	}
	return colSpan, rowSpan
}

// DashboardLayout 管理主窗口看板的便当式网格布局，独立于托盘悬浮窗的 quickWindowLayout。
type DashboardLayout struct {
	items map[string]DashboardItem
}

func NewDashboardLayout() *DashboardLayout {
	l := &DashboardLayout{}
	l.Reset()
	return l
}

func (l *DashboardLayout) Name() string { return dashboardLayoutSectionName }

func (l *DashboardLayout) ensureInit() {
	if l.items == nil {
		l.Reset()
	}
}

// Reset 将所有看板模块恢复为默认 Bento 排布与默认尺寸。
func (l *DashboardLayout) Reset() {
	l.items = make(map[string]DashboardItem, len(defaultDashboardItems))
	for _, item := range defaultDashboardItems {
		l.items[item.ID] = item
	}
}

// Item 返回指定模块的当前网格配置。
func (l *DashboardLayout) Item(id string) (DashboardItem, bool) {
	if l == nil || !knownDashboardBlock(id) {
		return DashboardItem{}, false
	}
	l.ensureInit()
	item, ok := l.items[id]
	return item, ok
}

// Visible 报告模块是否在看板上可见。
func (l *DashboardLayout) Visible(id string) bool {
	item, ok := l.Item(id)
	if !ok {
		return false
	}
	return !item.Hidden
}

// SetVisible 切换模块在看板上的显隐，不影响悬浮窗设置。
func (l *DashboardLayout) SetVisible(id string, visible bool, available []string) {
	if l == nil || !knownDashboardBlock(id) {
		return
	}
	l.ensureInit()
	item := l.items[id]
	item.Hidden = !visible
	l.items[id] = item
	if visible {
		l.repack(available, "")
	}
}

// HiddenIDs 按默认顺序返回当前可用但被隐藏的模块 ID。
func (l *DashboardLayout) HiddenIDs(available []string) []string {
	if l == nil {
		return nil
	}
	l.ensureInit()
	availSet := make(map[string]bool, len(available))
	for _, id := range available {
		availSet[id] = true
	}
	var out []string
	for _, def := range defaultDashboardItems {
		if availSet[def.ID] && l.items[def.ID].Hidden {
			out = append(out, def.ID)
		}
	}
	return out
}

// Resolve 计算当前可用且可见模块的无碰撞紧凑 Bento 坐标（不修改未启用模块）。
func (l *DashboardLayout) Resolve(available []string) []DashboardItem {
	if l == nil {
		return nil
	}
	l.ensureInit()
	visible := l.collectVisible(available)
	if len(visible) == 0 {
		return nil
	}
	placed := packDashboardItems(visible, "")
	return placed
}

// TotalRows 返回一组已放置模块占用的总行数。
func DashboardTotalRows(items []DashboardItem) int {
	rows := 0
	for _, item := range items {
		if end := item.Row + item.RowSpan; end > rows {
			rows = end
		}
	}
	return rows
}

// ClampTargetCol 将拖拽目标列钳在网格有效范围内，确保卡片完整落入 4 列内。
func ClampTargetCol(col, colSpan int) int {
	if colSpan < 1 {
		colSpan = 1
	}
	if colSpan > DashboardGridCols {
		colSpan = DashboardGridCols
	}
	if col < 0 {
		return 0
	}
	if maxCol := DashboardGridCols - colSpan; col > maxCol {
		return maxCol
	}
	return col
}

// Place 将指定模块吸附放置到 (col, row)，自动推挤碰撞卡片并消除顶部悬空。
func (l *DashboardLayout) Place(id string, col, row int, available []string) {
	if l == nil || !knownDashboardBlock(id) {
		return
	}
	l.ensureInit()
	item := l.items[id]
	item.Hidden = false
	item.Col = ClampTargetCol(col, item.ColSpan)
	if row < 0 {
		row = 0
	}
	item.Row = row
	l.items[id] = item
	l.repack(available, id)
}

// Resize 将指定模块调整为允许的固定网格倍数尺寸，自动吸附边界并解决碰撞。
func (l *DashboardLayout) Resize(id string, colSpan, rowSpan int, available []string) {
	if l == nil || !knownDashboardBlock(id) {
		return
	}
	l.ensureInit()
	w, h := clampDashboardSize(id, colSpan, rowSpan)
	item := l.items[id]
	item.ColSpan = w
	item.RowSpan = h
	item.Col = ClampTargetCol(item.Col, w)
	l.items[id] = item
	l.repack(available, id)
}

func (l *DashboardLayout) collectVisible(available []string) []DashboardItem {
	availSet := make(map[string]bool, len(available))
	for _, id := range available {
		availSet[id] = true
	}
	visible := make([]DashboardItem, 0, len(available))
	for _, def := range defaultDashboardItems {
		if !availSet[def.ID] {
			continue
		}
		item := l.items[def.ID]
		if item.Hidden {
			continue
		}
		item.ColSpan, item.RowSpan = clampDashboardSize(item.ID, item.ColSpan, item.RowSpan)
		item.Col = ClampTargetCol(item.Col, item.ColSpan)
		if item.Row < 0 {
			item.Row = 0
		}
		visible = append(visible, item)
	}
	return visible
}

func (l *DashboardLayout) repack(available []string, pinnedID string) {
	visible := l.collectVisible(available)
	placed := packDashboardItems(visible, pinnedID)
	for _, item := range placed {
		l.items[item.ID] = item
	}
}

func dashboardOrderIndex(id string) int {
	for i, item := range defaultDashboardItems {
		if item.ID == id {
			return i
		}
	}
	return len(defaultDashboardItems)
}

// packDashboardItems 执行无碰撞放置与纵向吸附：
// 1. 若有 pinnedID，先将其固定到目标 (col, row)，其余模块按原 (row, col) 顺序依次避让落位；
// 2. 从上到下对每个模块尝试向上吸附，消除空洞同时维持相对秩序。
func packDashboardItems(items []DashboardItem, pinnedID string) []DashboardItem {
	if len(items) == 0 {
		return nil
	}
	ordered := append([]DashboardItem(nil), items...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Row != ordered[j].Row {
			return ordered[i].Row < ordered[j].Row
		}
		if ordered[i].Col != ordered[j].Col {
			return ordered[i].Col < ordered[j].Col
		}
		return dashboardOrderIndex(ordered[i].ID) < dashboardOrderIndex(ordered[j].ID)
	})

	placed := make([]DashboardItem, 0, len(ordered))
	if pinnedID != "" {
		for _, item := range ordered {
			if item.ID == pinnedID {
				placed = append(placed, item)
				break
			}
		}
	}

	for _, item := range ordered {
		if item.ID == pinnedID {
			continue
		}
		candidate := item
		for collidesAny(candidate, placed) {
			candidate.Row++
		}
		placed = append(placed, candidate)
	}

	// 按从上到下顺序做纵向重力吸附，保证 Bento 网格紧凑无悬空行。
	sort.SliceStable(placed, func(i, j int) bool {
		if placed[i].Row != placed[j].Row {
			return placed[i].Row < placed[j].Row
		}
		if placed[i].Col != placed[j].Col {
			return placed[i].Col < placed[j].Col
		}
		return dashboardOrderIndex(placed[i].ID) < dashboardOrderIndex(placed[j].ID)
	})
	for i := range placed {
		for placed[i].Row > 0 {
			above := placed[i]
			above.Row--
			if collidesOther(above, placed, i) {
				break
			}
			placed[i] = above
		}
	}

	sort.SliceStable(placed, func(i, j int) bool {
		if placed[i].Row != placed[j].Row {
			return placed[i].Row < placed[j].Row
		}
		if placed[i].Col != placed[j].Col {
			return placed[i].Col < placed[j].Col
		}
		return dashboardOrderIndex(placed[i].ID) < dashboardOrderIndex(placed[j].ID)
	})
	return placed
}

func rectsOverlap(a, b DashboardItem) bool {
	return a.Col < b.Col+b.ColSpan &&
		a.Col+a.ColSpan > b.Col &&
		a.Row < b.Row+b.RowSpan &&
		a.Row+a.RowSpan > b.Row
}

func collidesAny(item DashboardItem, others []DashboardItem) bool {
	for _, other := range others {
		if rectsOverlap(item, other) {
			return true
		}
	}
	return false
}

func collidesOther(item DashboardItem, all []DashboardItem, selfIndex int) bool {
	for i, other := range all {
		if i == selfIndex {
			continue
		}
		if rectsOverlap(item, other) {
			return true
		}
	}
	return false
}

func (l *DashboardLayout) Decode(values map[string]json.RawMessage) error {
	l.Reset()
	raw, present := values[dashboardLayoutKey]
	if !present {
		return nil
	}
	var stored struct {
		Version int             `json:"version"`
		Cols    int             `json:"cols"`
		Items   []DashboardItem `json:"items"`
	}
	if err := json.Unmarshal(raw, &stored); err != nil {
		return fmt.Errorf("%s: %w", dashboardLayoutKey, err)
	}
	// 列数或默认布局版本升级时回到新默认排布，避免旧尺寸残余错位。
	if stored.Cols != DashboardGridCols || stored.Version != dashboardLayoutVer {
		return nil
	}
	for _, item := range stored.Items {
		id := strings.TrimSpace(item.ID)
		if !knownDashboardBlock(id) {
			continue
		}
		w, h := clampDashboardSize(id, item.ColSpan, item.RowSpan)
		col := ClampTargetCol(item.Col, w)
		row := item.Row
		if row < 0 {
			row = 0
		}
		l.items[id] = DashboardItem{
			ID:      id,
			Col:     col,
			Row:     row,
			ColSpan: w,
			RowSpan: h,
			Hidden:  item.Hidden,
		}
	}
	return nil
}

func (l *DashboardLayout) Encode() (map[string]any, error) {
	l.ensureInit()
	ordered := make([]DashboardItem, 0, len(defaultDashboardItems))
	for _, def := range defaultDashboardItems {
		ordered = append(ordered, l.items[def.ID])
	}
	return map[string]any{
		dashboardLayoutKey: struct {
			Version int             `json:"version"`
			Cols    int             `json:"cols"`
			Items   []DashboardItem `json:"items"`
		}{Version: dashboardLayoutVer, Cols: DashboardGridCols, Items: ordered},
	}, nil
}

func (l *DashboardLayout) Save(ctx context.Context, store LayoutStore) error {
	if store == nil {
		return nil
	}
	l.ensureInit()
	snapshot := make(map[string]DashboardItem, len(l.items))
	for k, v := range l.items {
		snapshot[k] = v
	}
	apply := func() {
		l.items = make(map[string]DashboardItem, len(snapshot))
		for k, v := range snapshot {
			l.items[k] = v
		}
	}
	err := store.Update(ctx, l.Name(), func() error { apply(); return nil })
	apply()
	return err
}
