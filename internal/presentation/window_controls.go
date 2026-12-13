package presentation

import "github.com/egoist/mygo/ui"

// WindowCaptionIcons 保存 Windows 自绘标题栏的窗口控制图标（来自 kubai-icons 线性图标）。
type WindowCaptionIcons struct {
	Minimize *ui.SVG
	Maximize *ui.SVG
	Restore  *ui.SVG
	Close    *ui.SVG
}

// WindowCaptionActions 绑定自绘标题栏窗口控制按钮的状态与动作。
type WindowCaptionActions struct {
	Maximized        bool
	OnMinimize       func()
	OnToggleMaximize func()
	OnClose          func()
}

// WindowCaptionControls 按 Windows 11 视觉稿绘制紧凑的最小化 / 最大化（还原）/ 关闭按钮组。
// withDivider 为 true 时在左侧绘制一条 1px 竖向细线，与页面操作按钮隔开。
func WindowCaptionControls(c *ui.Context, icons WindowCaptionIcons, actions WindowCaptionActions, withDivider bool) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(2)).Children(func() {
		if withDivider {
			ui.Box(c).Padding(0, float32(8), 0, float32(6)).Shrink(0).Children(func() {
				ui.Box(c).Width(float32(1)).Height(float32(18)).Background(ColorBorder)
			})
		}
		if captionButton(c, "win-min", "最小化", icons.Minimize, 13, false) && actions.OnMinimize != nil {
			actions.OnMinimize()
		}
		maxIcon := icons.Maximize
		maxLabel := "最大化"
		var maxSize float32 = 12
		if actions.Maximized {
			maxIcon = icons.Restore
			maxLabel = "还原"
			maxSize = 13
		}
		if captionButton(c, "win-max", maxLabel, maxIcon, maxSize, false) && actions.OnToggleMaximize != nil {
			actions.OnToggleMaximize()
		}
		if captionButton(c, "win-close", "关闭", icons.Close, 13, true) && actions.OnClose != nil {
			actions.OnClose()
		}
	})
}

func captionButton(c *ui.Context, key, label string, icon *ui.SVG, iconSize float32, destructive bool) bool {
	c.Key(key)
	btn := ui.ButtonBase(c).
		Label(label).
		Tooltip(label).
		Size(float32(32), float32(28)).
		Shrink(0).
		Radius(float32(6)).
		Background(ui.Transparent).
		Center().
		Cursor(ui.CursorPointer)
	ink := ColorTextMuted
	switch {
	case destructive && btn.Pressed():
		btn.Background(ui.Hex("#B91C1C"))
		ink = ui.Hex("#FFFFFF")
	case destructive && (btn.Hovered() || btn.Focused()):
		btn.Background(ColorDanger)
		ink = ui.Hex("#FFFFFF")
	case btn.Pressed():
		btn.Background(ColorActive)
		ink = ColorText
	case btn.Hovered() || btn.Focused():
		btn.Background(ColorHover)
		ink = ColorText
	}
	btn.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(iconSize, iconSize).TextColor(ink)
		}
	})
	return btn.Clicked()
}
