package presentation

import "github.com/egoist/mygo/ui"

// AppRailWidth 是主窗口左侧窄图标一级导航栏的固定宽度（4px 栅格）。
const AppRailWidth float32 = 56

// RailItem 描述窄图标一级导航栏中的一个目标入口。
type RailItem struct {
	Target PageTarget
	Label  string
	Mark   *ui.SVG
}

// AppRail 绘制主窗口左侧 56px 窄图标导航栏：上方主功能组 + 底部固定组，
// 图标遵循 24×24 透明框内 18px 尺寸，选中项使用安静中性底 + 左侧 3px 品牌绿指示条。
func AppRail(c *ui.Context, active PageTarget, primary []RailItem, bottom []RailItem, onSelect func(PageTarget)) {
	AppRailWithBrand(c, active, nil, false, primary, bottom, onSelect)
}

// AppRailWithBrand 在 AppRail 基础上支持在 Windows 自绘标题栏模式下于顶部展示应用图标与可拖拽留白。
func AppRailWithBrand(c *ui.Context, active PageTarget, brand *ui.Bitmap, draggable bool, primary []RailItem, bottom []RailItem, onSelect func(PageTarget)) {
	topPad := float32(14)
	if brand != nil {
		topPad = 12
	}
	ui.Column(c).
		Width(AppRailWidth).
		FillHeight().
		Shrink(0).
		Background(ColorSidebar).
		BorderWidth(0, 1, 0, 0).
		BorderColor(ColorBorder).
		Padding(topPad, float32(0), float32(14), float32(0)).
		AlignItems(ui.Stretch).
		Gap(float32(6)).
		Children(func() {
			if brand != nil {
				brandSlot := ui.Box(c).
					FillWidth().
					Height(float32(36)).
					Padding(0, 0, float32(6), 0).
					Shrink(0).
					Center()
				if draggable {
					brandSlot.DragWindow()
				}
				brandSlot.Children(func() {
					ui.Box(c).Size(float32(24), float32(24)).Radius(float32(6)).Clip().Center().Children(func() {
						ui.Image(c, brand).Size(float32(24), float32(24))
					})
				})
			}
			for _, item := range primary {
				if railButton(c, item, item.Target == active) && onSelect != nil {
					onSelect(item.Target)
				}
			}
			spacer := ui.Box(c).FillWidth().Grow(1)
			if draggable {
				spacer.DragWindow()
			}
			for _, item := range bottom {
				if railButton(c, item, item.Target == active) && onSelect != nil {
					onSelect(item.Target)
				}
			}
		})
}

func railButton(c *ui.Context, item RailItem, selected bool) bool {
	c.Key("rail-" + string(item.Target))
	clicked := false
	ui.Row(c).FillWidth().Height(float32(38)).AlignItems(ui.Center).Children(func() {
		indicator := ui.Box(c).Size(float32(3), float32(20)).Shrink(0).Radius(0, float32(3), float32(3), 0)
		if selected {
			indicator.Background(ColorBrand)
		} else {
			indicator.Background(ui.Transparent)
		}
		ui.Spacer(c)
		btn := ui.ButtonBase(c).
			Label(item.Label).
			Tooltip(item.Label).
			Size(float32(38), float32(38)).
			Radius(float32(10)).
			Focusable().
			Role(ui.RoleTab).
			Background(ui.Transparent).
			Center().
			Cursor(ui.CursorPointer)
		ink := ColorTextMuted
		switch {
		case selected:
			btn.Background(ColorHover)
			ink = ColorText
		case btn.Pressed():
			btn.Background(ColorActive)
			ink = ColorText
		case btn.Hovered() || btn.Focused():
			btn.Background(ColorMuted)
			ink = ColorText
		}
		btn.Children(func() {
			if item.Mark != nil {
				ui.Box(c).Size(IconBoxSize, IconBoxSize).Center().Children(func() {
					ui.Icon(c, item.Mark).Size(IconGlyphSize, IconGlyphSize).TextColor(ink)
				})
			} else {
				ui.Text(c, item.Label).FontSize(SizeSmall).FontWeight(600).TextColor(ink).SingleLine()
			}
		})
		clicked = btn.Clicked()
		ui.Spacer(c)
		ui.Box(c).Size(float32(3), float32(1)).Shrink(0)
	})
	return clicked
}
