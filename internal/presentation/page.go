package presentation

import "github.com/egoist/mygo/ui"

// Density 描述看板模块的呈现密度：托盘悬浮窗用紧凑摘要态，主窗口看板用完整宽画布态。
type Density int

const (
	DensityCompact Density = iota
	DensityFull
)

// PageShell 是主窗口右侧页面的标准容器：ColorCanvas 画布 + 统一留白与纵向滚动。
func PageShell(c *ui.Context, maxWidth float32, body func()) {
	ui.Column(c).Fill().Background(ColorCanvas).Children(func() {
		ui.Scroll(c).Fill().Children(func() {
			ui.Row(c).FillWidth().Justify(ui.Center).Padding(PageEdge, PageEdge, float32(32), PageEdge).Children(func() {
				col := ui.Column(c).FillWidth().Gap(GroupGap)
				if maxWidth > 0 {
					col = col.MaxWidth(maxWidth)
				}
				col.Children(body)
			})
		})
	})
}

// SurfaceCard 是主窗口看板与工作区使用的单层卡片：与 SettingsPanel 同款，
// 承载在 ColorCanvas 上，内部禁止再套第二层卡片。
func SurfaceCard(c *ui.Context, body func()) {
	ui.Column(c).FillWidth().
		Background(ColorSurface).
		Border(1, ColorBorder).
		Radius(RadiusPanel).
		Padding(SettingRowPadY, SettingRowPadX).
		Gap(FieldGap).
		Children(body)
}

// ModuleHeader 绘制看板或页面模块的统一头部：图标、标题、可选徽标与右侧操作槽。
func ModuleHeader(c *ui.Context, mark *ui.SVG, markColor ui.Color, title string, badge string, actions func()) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
		if mark != nil {
			ui.Box(c).Size(IconBoxSize, IconBoxSize).Shrink(0).Center().Children(func() {
				ui.Icon(c, mark).Size(IconGlyphSize, IconGlyphSize).TextColor(markColor)
			})
		}
		ui.Text(c, title).
			FontSize(SizeSection).
			FontWeight(600).
			TextColor(ColorText).
			SingleLine()
		if badge != "" {
			ui.Box(c).Padding(float32(2), float32(8)).Radius(float32(999)).Background(ColorMuted).Children(func() {
				ui.Text(c, badge).FontSize(SizeTiny).FontWeight(500).TextColor(ColorTextMuted).SingleLine()
			})
		}
		ui.Spacer(c)
		if actions != nil {
			actions()
		}
	})
}

// EmptyState 是各页面共享的安静空态 / 不可用态展示块。
func EmptyState(c *ui.Context, title string, detail string, action func()) {
	ui.Column(c).FillWidth().
		Padding(float32(36), PageEdge).
		AlignItems(ui.Center).
		Gap(float32(8)).
		Children(func() {
			ui.Text(c, title).FontSize(SizeSection).FontWeight(600).TextColor(ColorTextMuted)
			if detail != "" {
				ui.Text(c, detail).FontSize(SizeSmall).TextColor(ColorTextFaint).Wrap()
			}
			if action != nil {
				ui.Spacer(c).Height(float32(4)).Shrink(0)
				action()
			}
		})
}
