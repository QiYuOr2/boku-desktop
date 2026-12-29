package presentation

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// ButtonTone 是按钮的用途，也就是调用方唯一需要说明的外观信息。
type ButtonTone int

const (
	// ButtonPrimary 是表单唯一的动作：实色填充、品牌绿、上面浅色文字。
	ButtonPrimary ButtonTone = iota
	// ButtonSecondary 是其它每个动作：内容自身底面、一条细线、悬停时上色。
	ButtonSecondary
	// ButtonWarning 是回退性动作：警告底面与边框、警告墨色，而非普通次要外观。
	ButtonWarning
)

// ButtonSize 是按钮占的空间：表单行上每个控件共用的高度、标签旁的空，以及标签字号。
type ButtonSize struct {
	height float32
	pad    float32
	font   float32
}

// 页面绘制的两种尺寸：标准控件（30pt）以及紧凑卡片/工具栏动作（26pt）。
var (
	ButtonRegular = ButtonSize{height: HeightControl, pad: 12, font: 13}
	ButtonDense   = ButtonSize{height: HeightCardControl, pad: CardActionPad, font: SizeFine}
)

// DesignButton 以某一种色调构建一个动作。每种色调都保留按钮的完整行为——指针、
// 键盘、焦点环以及辅助技术读取的内容——因为两者底下都是框架的 ButtonBase。
func DesignButton(c *ui.Context, label string, tone ButtonTone) ui.Element {
	return ButtonSized(c, label, tone, ButtonRegular)
}

// CardButton 是密集卡片行有空间容纳尺寸下的 DesignButton：设计的 h-8 加标签旁 10 点。
// 它站在卡片字段旁，那里行上的三样东西必须成一排。
func CardButton(c *ui.Context, label string, tone ButtonTone) ui.Element {
	return ButtonSized(c, label, tone, ButtonDense)
}

// ButtonSized 以两种尺寸之一绘制按钮本身。
func ButtonSized(c *ui.Context, label string, tone ButtonTone, size ButtonSize) ui.Element {
	b := ui.ButtonBase(c).Label(label)
	switch tone {
	case ButtonPrimary:
		b = PrimaryElevation(b.
			Height(size.height).
			Padding(0, size.pad).
			Radius(RadiusField).
			Background(ColorKeyPrimary).
			TextColor(ColorOnKeyPrimary).
			FontSize(size.font).
			FontWeight(500).
			Justify(ui.Center).
			Transition(HoverTransition).
			Cursor(ui.CursorPointer))
		switch {
		case b.Pressed():
			b = b.Background(ColorKeyPrimaryPressed)
		case b.Hovered() || b.Focused():
			b = b.Background(ColorKeyPrimaryHover)
		}
	case ButtonSecondary:
		b = ControlElevation(b.
			Height(size.height).
			Padding(0, size.pad).
			Radius(RadiusField).
			Background(ColorSurface).
			Border(1, ColorBorder).
			TextColor(ColorText).
			FontSize(size.font).
			FontWeight(500).
			Justify(ui.Center).
			Transition(HoverTransition).
			Cursor(ui.CursorPointer))
		switch {
		case b.Pressed():
			b = b.Background(ColorActive)
		case b.Hovered() || b.Focused():
			b = b.Background(ColorHover)
		}
	case ButtonWarning:
		b = b.
			Height(size.height).
			Padding(0, size.pad).
			Radius(RadiusField).
			Background(ColorWarningFill).
			Border(1, ColorWarningBorder).
			TextColor(ColorWarning).
			FontSize(size.font).
			FontWeight(500).
			Justify(ui.Start).
			Transition(HoverTransition).
			Cursor(ui.CursorPointer)
		switch {
		case b.Pressed():
			b = b.Background(ColorWarningPressed)
		case b.Hovered() || b.Focused():
			b = b.Background(ColorWarningHover)
		}
	}
	b = ApplyPressFeedback(b)
	b.Children(func() { ui.Text(c, label).FontSize(size.font).FontWeight(500).SingleLine() })
	return b
}

// TextAction 是写成文字而非画成按钮的动作：卡片头部末尾安静的“删除”。它不带自己的
// 底面，因为其下两个按钮才是卡片的用途，名字旁再多一个会读成卡片的另一个动作；
// 它的墨色说明它做什么。它像这里每个动作一样响应自己范围内的指针。
func TextAction(c *ui.Context, label string, Ink ui.Color) ui.Element {
	b := ui.ButtonBase(c).Label(label).
		Radius(RadiusField).
		Padding(float32(3), float32(6)).
		Transition(HoverTransition).
		Cursor(ui.CursorPointer)
	switch {
	case b.Pressed():
		b = b.Background(ColorActive)
	case b.Hovered() || b.Focused():
		b = b.Background(ColorHover)
	}
	b = ApplyPressFeedback(b)
	b.Children(func() {
		ui.Text(c, label).FontSize(SizeFine).FontWeight(500).TextColor(Ink).SingleLine()
	})
	return b
}

// QuietIconButton 是画成图形的动作：一个字形外加一圈内容自身底色的方形空间，用设计
// 赋予次要动作的淡墨绘制，指针下转为正文墨色。那圈空间使它成为目标区而非一张图；
// 它的标签说明它的含义，供停留的指针与辅助技术读取。
//
// 它是快捷窗口的页脚动作：设计在 14 点图形周围留 p-1，位于该窗口其余部分的 stone 底面上。
func QuietIconButton(c *ui.Context, mark *ui.SVG, label string) ui.Element {
	return QuietIconButtonWithMotion(c, mark, label, IconMotionPop)
}

// QuietIconButtonWithMotion 是带指定 kubai-icon 悬停动效的次要图标按钮。
func QuietIconButtonWithMotion(c *ui.Context, mark *ui.SVG, label string, motion IconMotion) ui.Element {
	b := ui.ButtonBase(c).Label(label).Tooltip(label).
		Radius(CardMarkPad).
		Padding(CardMarkPad).
		Transition(HoverTransition).
		Cursor(ui.CursorPointer)
	switch {
	case b.Pressed():
		b = b.Background(PanelPress)
	case b.Hovered() || b.Focused():
		b = b.Background(PanelHover)
	}
	b = ApplyPressFeedback(b)
	active := b.Hovered() || b.Focused()
	b.Children(func() {
		ink := PanelFaint
		if active {
			ink = ColorTextSoft
		}
		AnimatedIcon(c, mark, float32(SizeCardMark), ink, active, motion)
	})
	return b
}

// DeclinesInput 不接受任何输入，是卡片动作所获得的处理函数。
//
// 它们周围的页脚会接收所有落下的指针事件，以充当拖动卡片的把手，而框架把一次按下
// 交给最内层的运行时输入处理器——因此没有它的动作，点击会被所在的整行吞掉，按钮永远
// 按不下去。什么都不做、让事件继续传下去，是框架自己的“护盾”，也是拖拽把手内动作
// 能工作的原因。
func DeclinesInput(ui.InputEvent) bool { return false }

// CardIconButton 是翻译卡片携带的动作：14 点图形加 4 点内边距，使 14 点字形成为
// 22 点目标区——设计的 p-1 与 w-3.5 h-3.5。
//
// 它的两种状态属于设计：指针下取淡 stone 底面且墨色加深。其余情况下字形保持次要
// 动作的淡墨。
func CardIconButton(c *ui.Context, mark *ui.SVG, label string) ui.Element {
	b := ui.ButtonBase(c).Label(label).Tooltip(label).
		Radius(float32(4)).
		Padding(CardMarkPad).
		Transition(HoverTransition).
		Cursor(ui.CursorPointer).
		HandleInput(DeclinesInput)
	switch {
	case b.Pressed():
		b = b.Background(ColorActive)
	case b.Hovered() || b.Focused():
		b = b.Background(ColorCardLine)
	}
	b = ApplyPressFeedback(b)
	active := b.Hovered() || b.Focused()
	motion := IconMotionPop
	switch label {
	case "关闭":
		motion = IconMotionClose
	case "复制", "复制原文", "复制译文":
		motion = IconMotionTilt
	}
	b.Children(func() {
		ink := ColorEyebrow
		if active {
			ink = ColorTextSoft
		}
		AnimatedIcon(c, mark, float32(SizeCardMark), ink, active, motion)
	})
	return b
}

// CardIconToggle 是带开启状态的 CardIconButton：当它代表的事物开启时，图形保持
// 主题的绿，这就是它要表达的全部。按下的图钉看起来与没按下的不同。
//
// 绿色取自主题而非在此命名，因为它本来就是：主题的强调色，设计恰好把它写成与
// 应用其它处的品牌绿相同的 #3B693D。
func CardIconToggle(c *ui.Context, mark *ui.SVG, label string, on bool) ui.Element {
	b := ui.ButtonBase(c).Label(label).Tooltip(label).
		Radius(float32(4)).
		Padding(CardMarkPad).
		Transition(HoverTransition).
		Cursor(ui.CursorPointer).
		HandleInput(DeclinesInput)
	switch {
	case b.Pressed():
		b = b.Background(ColorActive)
	case on:
		b = b.Background(ColorCardLine)
	case b.Hovered() || b.Focused():
		b = b.Background(ColorCardLine)
	}
	b = ApplyPressFeedback(b)
	active := b.Hovered() || b.Focused()
	b.Children(func() {
		ink := ColorEyebrow
		if on {
			ink = c.Theme().Accent
		} else if active {
			ink = ColorTextSoft
		}
		AnimatedIcon(c, mark, float32(SizeCardMark), ink, active, IconMotionTilt)
	})
	return b
}

type segmentedThumbMatch struct {
	id string
}

// Segmented 是在几个短选项中的硬件键帽选择：内凹银铝轨道 + 物理滑移的纯白/石墨键帽。
func Segmented(c *ui.Context, selected *int, labels ...string) ui.Element {
	matchKey := segmentedThumbMatch{id: strings.Join(labels, "\x00")}
	parts := ui.SegmentedBase(c, selected, len(labels))
	parts.Track.
		Padding(float32(2)).
		Radius(float32(5)).
		Background(ColorTrack).
		Border(1, ColorBorder)
	parts.Track.Children(func() {
		for index := range labels {
			active := index == *selected
			segment := parts.Segment(index).
				Padding(float32(3), float32(10)).
				Radius(float32(3)).
				FontSize(SizeSmall).
				FontWeight(500).
				Transition(HoverTransition)
			if active {
				segment = segment.TextColor(ColorText).FontWeight(600)
			} else {
				segment.TextColor(ColorTextMuted)
				if segment.Hovered() {
					segment.Background(ColorHover).TextColor(ColorText)
				}
			}
			segment = ApplyPressFeedback(segment)
			segment.Children(func() {
				if active {
					// 保留流式不可见占位文本，确保分段宽度精确由文本决定；抬升白键帽覆盖其上并承载居中文字。
					ui.Text(c, labels[index]).FontSize(SizeSmall).FontWeight(600).Opacity(0).SingleLine()
					ControlElevation(ui.Box(c).
						Key("seg-thumb").
						Absolute().Fill().
						Radius(float32(3)).
						Background(ColorSurface).
						Border(1, ColorBorder).
						PassThrough().
						Center().
						Transition(IndicatorMatchTransition(matchKey))).
						Children(func() {
							ui.Text(c, labels[index]).FontSize(SizeSmall).FontWeight(600).TextColor(ColorText).SingleLine()
						})
					return
				}
				ui.Text(c, labels[index]).SingleLine()
			})
		}
	})
	return parts.Track
}
