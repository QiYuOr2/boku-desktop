package presentation

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// SettingsPanel 是单层硬件模块面板：落在暖铝/哑光黑底盘上，1px 机械边界 + 6px 精密圆角。
func SettingsPanel(c *ui.Context, body func()) {
	CardSurface(ui.Column(c).FillWidth().
		Background(ColorSurface).
		Border(1, ColorBorder).
		Radius(RadiusPanel)).
		Children(body)
}

// SettingsGroup 在模块上方附带紧凑等宽/无衬线小标，下方承接单层 SettingsPanel。
func SettingsGroup(c *ui.Context, title string, body func()) {
	if title == "" {
		SettingsPanel(c, body)
		return
	}
	ui.Column(c).FillWidth().Gap(FieldGap).Children(func() {
		ui.Row(c).FillWidth().Padding(0, float32(2)).AlignItems(ui.Center).Gap(float32(6)).Children(func() {
			ui.Box(c).Size(float32(4), float32(4)).Radius(1).Shrink(0).Background(ColorTextFaint)
			ui.Text(c, title).
				FontSize(float32(11.5)).
				FontWeight(600).
				LetterSpacing(0.3).
				TextColor(ColorTextMuted).
				SingleLine()
		})
		SettingsPanel(c, body)
	})
}

// SettingsRow 是设置面板内的一项，统一提供 14×16 留白与 8px 内部垂直间距。
func SettingsRow(c *ui.Context, body func()) {
	ui.Column(c).FillWidth().
		Padding(float32(14), SettingRowPadX).
		Gap(FieldGap).
		Children(body)
}

// SettingsRowCompact 用于列表项、键值行与单选选项等重复条目。
func SettingsRowCompact(c *ui.Context, body func()) {
	ui.Column(c).FillWidth().
		Padding(SettingRowPadYCompact, SettingRowPadX).
		Gap(FieldGap).
		Children(body)
}

// SettingsDivider 是设置面板内相邻设置项之间的通栏 1px 细线。
func SettingsDivider(c *ui.Context) {
	ui.Row(c).FillWidth().Height(1).Shrink(0).Background(ColorHairline)
}

// TactileSwitch 绘制 Braun / Teenage Engineering 实体拨动开关（44×22）：
// 开启态：信号橙槽道 + 左侧 I 竖标 + 右侧精密白钮（中心橙点）；
// 关闭态：内凹中性槽道 + 左侧白钮 + 右侧 O 空心圆标。
// 拨动时圆钮以物理弹簧滑移，轨道色平滑过渡，按下具微缩反馈。
func TactileSwitch(c *ui.Context, on *bool, label string, onToggle func(bool)) ui.Element {
	state := on != nil && *on
	trackBg := ColorTrack
	borderCol := ColorBorder
	if state {
		trackBg = ColorBrand
		borderCol = ColorBrandPressed
	}
	btn := ui.ButtonBase(c).
		Label(label).
		Size(float32(44), float32(22)).
		Radius(float32(11)).
		Background(trackBg).
		Border(1, borderCol).
		Focusable().
		Role(ui.RoleSwitch).
		Checked(state).
		Transition(HoverTransition).
		Cursor(ui.CursorPointer).
		Shrink(0)
	if btn.Hovered() || btn.Focused() {
		if state {
			btn = btn.Background(ColorBrandHover)
		} else {
			btn = btn.Border(1, ColorTextMuted)
		}
	}
	btn = ApplyPressFeedback(btn)

	target := float32(0)
	if state {
		target = 1
	}
	p := btn.Spring("switch-thumb", target, ui.SpringOptions{
		Duration: 260 * time.Millisecond,
		Bounce:   0.22,
	})
	clamped := max(float32(0), min(float32(1), p))

	btn.Children(func() {
		if clamped > 0.02 {
			ui.Box(c).Absolute().Left(float32(4)).Top(float32(4)).
				Size(float32(14), float32(14)).
				Opacity(clamped).
				PassThrough().
				Center().
				Children(func() {
					ui.Box(c).Size(float32(1.5), float32(7)).Radius(1).Background(ui.Hex("#FFFFFF").Alpha(0.88))
				})
		}
		if 1-clamped > 0.02 {
			ui.Box(c).Absolute().Right(float32(4)).Top(float32(4)).
				Size(float32(14), float32(14)).
				Opacity(1 - clamped).
				PassThrough().
				Center().
				Children(func() {
					ui.Box(c).Size(float32(6), float32(6)).Radius(999).Border(1.2, ColorTextFaint.Alpha(0.65))
				})
		}
		thumbLeft := float32(3) + p*float32(22)
		thumb := ui.Box(c).
			Absolute().Left(thumbLeft).Top(float32(3)).
			Size(float32(16), float32(16)).
			Radius(999).
			PassThrough().
			Center()
		if state {
			thumb = thumb.Background(ui.Hex("#FFFFFF"))
		} else {
			thumb = thumb.Background(ColorThumb).Border(1, ColorBorder)
		}
		dotCol := ColorTextFaint.Alpha(0.45)
		if state {
			dotCol = ColorBrand
		}
		thumb.Children(func() {
			ui.Box(c).Size(float32(4), float32(4)).Radius(999).Background(dotCol)
		})
	})
	if btn.Clicked() {
		next := !state
		if on != nil {
			*on = next
		}
		if onToggle != nil {
			onToggle(next)
		}
	}
	return btn
}

// SettingsSwitchRow 绘制标准布尔设置项。
func SettingsSwitchRow(c *ui.Context, title, note string, on *bool, onToggle func(bool)) {
	SettingsRow(c, func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(GroupGap).Children(func() {
			settingRowTitle(c, title, note)
			TactileSwitch(c, on, title, onToggle)
		})
	})
}

// SettingsControlRow 绘制标准控件设置项。
func SettingsControlRow(c *ui.Context, title, note string, control func()) {
	SettingsRow(c, func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(GroupGap).Children(func() {
			settingRowTitle(c, title, note)
			if control != nil {
				control()
			}
		})
	})
}

// SettingsKVRow 绘制只读键值行。
func SettingsKVRow(c *ui.Context, label, value string, mono bool) {
	SettingsRowCompact(c, func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(GroupGap).Children(func() {
			ui.Text(c, label).
				FontSize(SizeBody).
				FontWeight(500).
				TextColor(ColorTextMuted).
				SingleLine().
				Shrink(0)
			ui.Spacer(c)
			text := ui.Text(c, value).
				FontSize(SizeSmall).
				TextColor(ColorText).
				SingleLine()
			if mono {
				text.Font(MonoFontFamily)
			}
		})
	})
}

// PanelRowRadius 返回单层 SettingsPanel 内按首尾位置贴合圆角的四边半径。
func PanelRowRadius(first, last bool) (tl, tr, br, bl float32) {
	inner := float32(RadiusPanel - 1)
	if first {
		tl, tr = inner, inner
	}
	if last {
		br, bl = inner, inner
	}
	return tl, tr, br, bl
}

func settingRowTitle(c *ui.Context, title, note string) {
	ui.Column(c).Grow(1).Gap(float32(4)).Children(func() {
		ui.Text(c, title).
			FontSize(SizeBody).
			FontWeight(500).
			TextColor(ColorText).
			Wrap()
		if note != "" {
			ui.Text(c, note).
				FontSize(SizeSmall).
				TextColor(ColorTextMuted).
				Wrap().
				LineHeight(1.5)
		}
	})
}
