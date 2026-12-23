package presentation

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// HoverTransition 提供利落的 110ms 硬件反馈微过渡。
var HoverTransition = ui.ElementTransition{
	Duration: 110 * time.Millisecond,
	Ease:     ui.EaseOut,
	Colors:   true,
}

// CardSurface 为精密硬件模块面板赋予克制的物理厚度（紧贴面板底缘的 1px 机械落影）。
func CardSurface(el ui.Element) ui.Element {
	if designDark {
		return el.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.42))
	}
	return el.Shadow(0, 1, 2, 0, ui.RGBA(20, 18, 15, 0.07))
}

// ControlElevation 为次要实体按键提供微弱的键帽立面感。
func ControlElevation(el ui.Element) ui.Element {
	if designDark {
		return el.Shadow(0, 1, 1, 0, ui.RGBA(0, 0, 0, 0.35))
	}
	return el.Shadow(0, 1, 1, 0, ui.RGBA(20, 18, 15, 0.06))
}

// PrimaryElevation 为深墨主按键提供清晰的键帽按压对比。
func PrimaryElevation(el ui.Element) ui.Element {
	if designDark {
		return el.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.45))
	}
	return el.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.16))
}

// RecessedTrack 保持内凹槽位干净利落。
func RecessedTrack(el ui.Element) ui.Element { return el }

// InstrumentDot 绘制 5×5 硬件状态指示灯圆点。
func InstrumentDot(c *ui.Context, color ui.Color) {
	ui.Box(c).Size(float32(5), float32(5)).Radius(999).Shrink(0).Background(color)
}

// IndexTag 绘制极简等宽编号/功能代号徽标（如 01、API、SYS）。
func IndexTag(c *ui.Context, code string) {
	if code == "" {
		return
	}
	ui.Box(c).
		Shrink(0).
		Padding(float32(1), float32(5)).
		Radius(float32(3)).
		Background(ColorMuted).
		Border(1, ColorBorder).
		Children(func() {
			ui.Text(c, code).
				FontSize(float32(9.5)).
				FontWeight(600).
				Font(MonoFontFamily).
				LetterSpacing(0.4).
				TextColor(ColorTextMuted).
				SingleLine()
		})
}
