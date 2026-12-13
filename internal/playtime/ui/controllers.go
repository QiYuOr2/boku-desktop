package ui

import (
	"github.com/egoist/mygo/ui"

	"boku/internal/platform/gamepad"
	"boku/internal/presentation"
)

// SetControllerMarks 保存标题使用的三种图标。它们由外壳一次性解析；
// 对应种类的图标为 nil 时不绘制。
func (p *Panel) SetControllerMarks(dualSense, switchPro, xbox *ui.SVG) {
	if p == nil {
		return
	}
	p.dualSense = dualSense
	p.switchPro = switchPro
	p.xbox = xbox
}

// SetControllers 替换标题旁显示的手柄。调用方已读取过它们，绘制不会访问设备。
func (p *Panel) SetControllers(pads []gamepad.Pad) {
	if p == nil {
		return
	}
	p.controllers = append([]gamepad.Pad(nil), pads...)
}

func (p *Panel) controllersRow(c *ui.Context) {
	if len(p.controllers) == 0 {
		return
	}
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		for _, pad := range p.controllers {
			mark := p.xbox
			switch pad.Kind {
			case gamepad.KindDualSense:
				mark = p.dualSense
			case gamepad.KindSwitchPro:
				mark = p.switchPro
			}
			if mark == nil {
				continue
			}
			// 字形位于行框中心偏下，居中对齐的图标会显得偏高。
			ui.Row(c).Gap(5).AlignItems(ui.Center).Top(1).Children(func() {
				switch pad.Kind {
				case gamepad.KindDualSense:
					// Icon 会把 SVG 压成单一墨色；Image 保留外壳、触摸板和摇杆。
					ui.Image(c, mark).Size(18, 12).Shrink(0)
				case gamepad.KindSwitchPro:
					ui.Image(c, mark).Size(20, 15).Shrink(0)
				default:
					// Xbox 协议手柄（含第三方）共用此图标。
					ui.Image(c, mark).Size(20, 15).Shrink(0)
				}
				if pad.Battery.Known {
					batteryGlyph(c, pad.Battery.Percent, pad.Battery.Charging)
				}
			})
		}
	})
}

func batteryGlyph(c *ui.Context, percent int, charging bool) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	ink := presentation.PanelFaint
	fill := presentation.PanelFaint
	// 电量高时用品牌绿；充电时无论电量多少也用品牌绿。
	if charging || percent >= 60 {
		fill = presentation.ColorBrand
	}
	const (
		bodyW = float32(8)
		bodyH = float32(12)
		inset = float32(1.5) // 每边的边框加内边距
	)
	ui.Column(c).Gap(0.5).AlignItems(ui.Center).Shrink(0).Children(func() {
		ui.Box(c).Width(4).Height(1.5).Radius(0.8).Background(ink)
		ui.Box(c).Width(bodyW).Height(bodyH).Radius(3.5).Border(1, ink).Padding(0.5).Children(func() {
			ui.Spacer(c)
			height := (bodyH - inset*2) * float32(percent) / 100
			if height >= 1 {
				ui.Box(c).Height(height).FillWidth().Radius(1.5).Background(fill)
			}
		})
	})
}
