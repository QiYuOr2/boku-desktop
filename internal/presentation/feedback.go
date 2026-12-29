package presentation

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"boku/internal/domain"
)

// AnnotationChips 是译文下方的注释：每个有内容的词一个 chip，按词序从左到右排列
// 并换行。
//
// 一个 chip 是词及其上方读音——外来词则是其原词，用品牌绿。用 chip 而非整句上方的
// 注音，是因为画出的不是整句：整句在上方，这些是读者读不出的词。底面与圆角是设计的
// stone-50 配 stone-100、圆角 8。
func AnnotationChips(c *ui.Context, words []domain.Segment, showReading, showGloss bool) {
	ui.Row(c).FillWidth().Wrap().Justify(ui.Start).Gap(float32(6)).Children(func() {
		for _, segment := range words {
			if strings.TrimSpace(segment.Text) == "" {
				continue
			}
			note, loanword := AnnotationNote(segment, showReading, showGloss)
			AnnotationChip(c, segment.Text, note, loanword)
		}
	})
}

// AnnotationChip 是其中一个 chip：词，以及其上关于它的内容——stone-500 的读音，
// 或品牌绿的外来词原词。
func AnnotationChip(c *ui.Context, word, note string, loanword bool) {
	ui.Column(c).Shrink(0).AlignItems(ui.Center).
		Background(ColorChip).
		Border(1, ColorCardLine).
		Radius(ChipRadius).
		Padding(ChipPadY, ChipPadX, ChipPadY, ChipPadX).
		Children(func() {
			if note != "" {
				text := ui.Text(c, note).
					FontSize(SizeChipNote).
					TextColor(ColorReadingInk).
					SingleLine()
				if loanword {
					text.TextColor(ColorLoanword).FontWeight(500)
				}
				text.FixedLineHeight(float32(SizeChipNote + 2)).Shrink(0)
				ui.Spacer(c).Height(float32(4)).Shrink(0)
			}
			ui.Text(c, word).
				FontSize(SizeChipWord).
				TextColor(ColorChipInk).
				SingleLine().
				Shrink(0)
		})
}

// AnnotationBlock 是卡片第三块，位于译文下方：打开注释的那一行，以及打开后它持有的 chip。
//
// 它是独立的一块——上方有自己的细线——因为它是独立的事物：用户主动请求、会消耗一次
// 请求、且不属于上方译文的一部分。
//
// 该行贯穿卡片自身宽度、从边到边，使指针下它取的底面覆盖整行而非中间标签。标签与
// 箭头在其中保留卡片 14 点的边距，这正是设计闭合行用 `w-full … px-3.5` 的做法。
func AnnotationBlock(c *ui.Context, open bool, label string, toggle func()) {
	button := ui.ButtonBase(c).Focusable().Cursor(ui.CursorPointer).
		Role(ui.RoleDisclosure).Expanded(open).
		FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).
		Radius(0).
		Padding(float32(8), float32(CardEdge), float32(8), float32(CardEdge)).
		HandleInput(DeclinesInput)
	switch {
	case button.Pressed():
		button = button.Background(ColorActive)
	case button.Hovered():
		button = button.Background(ColorChip)
	}
	button.Children(func() {
		ui.Text(c, label).FontSize(SizeCardFoot).TextColor(ColorReadingInk).SingleLine()
		DisclosureArrow(c, ArrowTurn(open), ColorReadingInk)
	})
	if button.Clicked() && toggle != nil {
		toggle()
	}
}

// ArrowTurn 是注释行箭头的旋转角度：闭合时朝下，打开时朝上，即设计自己的一对。
func ArrowTurn(open bool) float32 {
	if open {
		return -90
	}
	return 90
}

// LangBadge 是命名语言的小标签：翻译窗口里说明正在读什么的那一件。它戴设计为各语言
// 定的一对颜色——日本語 stone、English blue、한국어 violet、中文 emerald——10 点字，
// 纵向 1 点、横向 6 点的空。
func LangBadge(c *ui.Context, name string, code domain.Language) {
	if strings.TrimSpace(name) == "" {
		return
	}
	fill, Ink := LangBadgeColors(code)
	ui.Box(c).Shrink(0).
		Padding(float32(1), float32(6)).
		Radius(float32(4)).
		Background(fill).
		Children(func() {
			ui.Text(c, name).FontSize(SizeCardLabel).FontWeight(500).TextColor(Ink).SingleLine()
		})
}

// LangBadgeColors 是某语言徽标所用的那一对颜色，按设计的写法。
func LangBadgeColors(code domain.Language) (fill, Ink ui.Color) {
	switch code {
	case domain.LangChinese:
		return BadgeEmeraldFill, BadgeEmeraldInk
	case domain.LangEnglish:
		return BadgeBlueFill, BadgeBlueInk
	case domain.LangJapanese:
		return BadgeStoneFill, BadgeStoneInk
	case domain.LangKorean:
		return BadgeVioletFill, BadgeVioletInk
	default:
		return BadgeStoneFill, BadgeStoneInk
	}
}

// Eyebrow 是文本块上方的小标签：“原文”或“译文”。按设计的写法书写——10 点、中等字重、
// 大写并加字距、stone-400——使它命名该块而不与之争夺注意力。
func Eyebrow(c *ui.Context, label string) {
	ui.Text(c, strings.ToUpper(label)).
		FontSize(SizeCardLabel).
		FontWeight(500).
		TextColor(ColorEyebrow).
		SingleLine().
		Shrink(0)
}

// SkeletonBar 是占位行：即将到来的文本的形状，使等待答案的窗口看起来像窗口而非
// 出了错。它以卡片自身宽度度量，由卡片传入。
func SkeletonBar(c *ui.Context, width, fraction float32) {
	ui.Box(c).
		Height(float32(12)).
		Width(width * fraction).
		Radius(float32(4)).
		Background(ColorSkeleton)
}

// NoteKind 是提示在告诉用户什么：出了错、做对了，或没什么特别。
type NoteKind int

const (
	NotePlain NoteKind = iota
	NoteWarning
	NoteDanger
	NoteSuccess
)

// NoteColor 是某类提示的书写颜色，以及代表它的图形的颜色。
func NoteColor(kind NoteKind) ui.Color {
	switch kind {
	case NoteWarning:
		return ColorWarning
	case NoteDanger:
		return ColorDanger
	case NoteSuccess:
		return ColorSuccess
	default:
		return ColorTextMuted
	}
}

// Notice 绘制一行安静的提示：控件下方的注记（“已保存。”），或一节在其开关下方的
// 说明。它是文字而非面板，因为一句话不是家具。带展开与折叠退场动效。
func Notice(c *ui.Context, kind NoteKind, text string) {
	if text == "" {
		return
	}
	ui.Text(c, text).
		Key("notice-" + text).
		FontSize(SizeSmall).
		TextColor(NoteColor(kind)).
		Wrap().
		LineHeight(1.5).
		Transition(RevealTransition())
}

// NoticePanel 是页面上唯一一条不可错过的提示：用警告色着色的带边框色条，内含一行小字。
// 它是面板而非又一行正文，设计画得很紧——上下各 6——因为其下的行才是页面的用途。
func NoticePanel(c *ui.Context, text string) {
	ui.Box(c).
		Key("notice-panel-"+text).
		FillWidth().
		Background(ColorWarningFill).
		Border(1, ColorWarningBorder).
		Radius(RadiusField).
		Padding(float32(6), float32(10)).
		Transition(RevealTransition()).
		Children(func() {
			ui.Text(c, text).
				FontSize(SizeFine).
				TextColor(ColorWarning).
				Wrap().
				LineHeight(1.4)
		})
}

// CardHint 是卡片携带的最小一行：上面那个值的来源。它比 Notice 更安静，
// 后者说的是刚刚发生了什么。
func CardHint(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(SizeTiny).TextColor(ColorTextMuted).SingleLine()
}

// CardNote 是块自身头部在需要再多一行时所携带的行：账户是什么、窗口何时重置。
// 设计给那一行 11 点淡墨，以及快捷窗口自己的 stone。
func CardNote(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(SizeQuickFine).TextColor(PanelFaint).SingleLine()
}

// BarHeight 是精密硬件刻度进度条的高度：8px 分段机械仪表尺。
const BarHeight = 8.0

// ProgressBar 绘制 Teenage Engineering / Braun 风格的分段刻度仪表条：
// 以 4px 宽、2px 间距的离散刻度块呈现进度，比扁平圆角进度条更具精密仪器质感。
func ProgressBar(c *ui.Context, percent int64, fill ui.Color, label, name string) {
	ProgressBarSized(c, percent, fill, float32(BarHeight), label, name)
}

// ProgressBarSized 绘制指定高度的分段机械刻度条，供多窗口紧凑卡片自适应收紧高度。
func ProgressBarSized(c *ui.Context, percent int64, fill ui.Color, height float32, label, name string) {
	if height <= 0 {
		height = float32(BarHeight)
	}
	ui.Column(c).FillWidth().Gap(float32(4)).AlignItems(ui.End).Children(func() {
		ui.Box(c).FillWidth().
			Height(height).
			Role(ui.RoleMeter).
			Range(0, 100, float64(percent)).
			Label(name).
			Draw(func(p *ui.Painter, r ui.Rect) {
				drawSegmentedMeter(p, r, percent, fill, ColorTrack)
			})
	})
}

// SegmentedRatioBar 绘制双色分段比例仪（用于 DeepSeek 充值/赠金比例拆分）。
func SegmentedRatioBar(c *ui.Context, primaryPercent int64, primaryColor, secondaryColor ui.Color, name string) {
	ui.Box(c).FillWidth().
		Height(float32(BarHeight)).
		Role(ui.RoleMeter).
		Range(0, 100, float64(primaryPercent)).
		Label(name).
		Draw(func(p *ui.Painter, r ui.Rect) {
			drawSegmentedMeter(p, r, primaryPercent, primaryColor, secondaryColor)
		})
}

func drawSegmentedMeter(p *ui.Painter, r ui.Rect, percent int64, active, inactive ui.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	share := percent
	if share < 0 {
		share = 0
	}
	if share > 100 {
		share = 100
	}
	const (
		stepW float32 = 6 // 4px 刻度块 + 2px 缝隙
		gapW  float32 = 2
	)
	count := int((r.W + gapW) / stepW)
	if count < 8 {
		count = 8
	}
	segW := (r.W - float32(count-1)*gapW) / float32(count)
	lit := int((float64(count)*float64(share) + 50) / 100)
	if share > 0 && lit == 0 {
		lit = 1
	}
	for i := 0; i < count; i++ {
		col := inactive
		if i < lit {
			col = active
		}
		x := r.X + float32(i)*(segW+gapW)
		p.Fill(ui.Rect{X: x, Y: r.Y, W: segW, H: r.H}, col, 1.5)
	}
}
