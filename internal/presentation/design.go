package presentation

import (
	"github.com/egoist/mygo/ui"
)

// 本文件是 Boku 的设计系统：应用外观唯一的决定处，也是颜色与度量唯一书写的地方。
// 每个窗口都由这里的构件组装，因此快捷窗口、设置窗口与剪贴板历史读起来像同一个应用。
//
// 取值来自设计稿而非框架默认：shadcn 的 slate 边框（#E2E8F0）、stone 页面（#FAFAF9）、
// 品牌绿 #3B693D，三个窗口共用相同的圆角、控件高度与节间距。界面只说“这是什么”，
// 它长什么样由这里决定。
//
// 正确性：一帧内视图会被构建多次，MyGo 还会为每种指针或键盘状态重建一次，因此控件
// 在构建时可以询问自己是否悬停、按下或聚焦。下面这些状态就是这样表达的——背景取自
// 当前帧已知的信息，绝不在帧间保存值。这里不保存任何状态，构建两次没有代价。

// WindowFrame 是每个窗口构建所在的列：内容区从边到边的底面，其内的区域划分它。
func WindowFrame(c *ui.Context) ui.Element {
	return ui.Column(c).Fill().Background(ColorSurface)
}

// Footer 是窗口底部安静的一行：版本号，在窗口自身底面上、一条细线之下。
// 它是窗口的最后一行而非另一个区域，因此不带自己的色带。
//
// 这条细线是窗口自己的线而非两节之间的线：它从边到边，说明的是窗口结束之处。
// 版本号在其内，占据页脚操作所留的空间。
func Footer(c *ui.Context, version string) {
	Hairline(c)
	ui.Row(c).FillWidth().Shrink(0).Font("monospace").
		Background(ColorSidebar).
		Padding(float32(12), float32(16)).
		AlignItems(ui.Center).
		Children(func() { VersionLine(c, version) })
}

// VersionLine 是窗口底部安静的版本号行。
func VersionLine(c *ui.Context, version string) {
	ui.Text(c, version).FontSize(SizeSmall).TextColor(ColorTextMuted).SingleLine()
}

// HeadSize 是节如何介绍自己：图形所在的磁贴、图形在磁贴内留的空、磁贴与旁边名字
// 之间的空，以及两种字号。
type HeadSize struct {
	Tile     float32
	padX     float32
	padY     float32
	gap      float32
	title    float32
	subtitle float32
}

// 设置页绘制的两种标题：设计自己的、除一节外所有节都用的，以及 API key 节用的
// 较小那种——因为设计把它的每张卡片压进两行。
//
// 小标题的图形是 28 而设计的是 32，其后留的空是 14 而那种是 10：较小的图形不能
// 移动名字，因为各节的名字排成页面上一列（由 TestDesignSectionsArePeers 保证）。
var (
	HeadRegular = HeadSize{Tile: IconBoxSize, padX: 3, padY: 3, gap: 8, title: SizeTitle, subtitle: SizeSubtitle}
	HeadSmall   = HeadSize{Tile: IconBoxSize, padX: 3, padY: 3, gap: 8, title: SizeTitleCompact, subtitle: SizeSubtitleCompact}
)

// SectionHead 是设置窗口一节的标题：24×24 透明框内 18px 图标与 18px 加粗标题，
// 不渲染装饰性副标题。head 绑定到标题行以便侧栏滚动跟随。
func SectionHead(c *ui.Context, head *ui.Handle, mark *ui.SVG, Ink ui.Color, title, subtitle string) {
	SectionHeadSized(c, head, mark, Ink, title, subtitle, HeadRegular)
}

// SectionHeadSmall 与 SectionHead 同级，保持全部设置分区的视觉权重一致。
func SectionHeadSmall(c *ui.Context, head *ui.Handle, mark *ui.SVG, Ink ui.Color, title, subtitle string) {
	SectionHeadSized(c, head, mark, Ink, title, subtitle, HeadSmall)
}

// SectionHeadSized 绘制设置分区安静分组标签行（对齐视觉稿 .s-label：12px 中等字重次要墨色 + 可选 13px 轻量图标）。
func SectionHeadSized(c *ui.Context, head *ui.Handle, mark *ui.SVG, Ink ui.Color, title, subtitle string, size HeadSize) {
	_ = subtitle
	_ = size
	row := ui.Row(c).FillWidth().Padding(0, float32(4)).AlignItems(ui.Center).Gap(float32(6))
	if head != nil {
		row.Bind(head)
	}
	row.Children(func() {
		if mark != nil {
			ui.Icon(c, mark).
				Size(float32(13), float32(13)).
				Shrink(0).
				TextColor(Ink)
		}
		ui.Text(c, title).FontSize(SizeSmall).FontWeight(500).TextColor(ColorTextMuted).SingleLine()
	})
}

// SectionLabel 是控件或设置项的标签。
func SectionLabel(c *ui.Context, label string) {
	ui.Text(c, label).FontSize(SizeSection).FontWeight(500).TextColor(ColorText).SingleLine()
}

// InputFrame 给文本输入框以字段的外观：字段自身底面、一条细线、每个控件共用的
// 高度，以及设计赋予“被读取而非在此书写”的值所用的等宽字体。
func InputFrame(c *ui.Context, input ui.Element) ui.Element {
	return input.
		FillWidth().
		Height(HeightControl).
		Padding(0, float32(12)).
		Radius(RadiusField).
		Background(ColorField).
		Border(1, ColorBorder).
		FontSize(SizeBody).
		FixedLineHeight(InputLineHeight(SizeBody)).
		TextColor(ColorInputValue)
}

// InputLineHeight 是 fontSize 下单行输入框的行盒。MyGo 居中空字符串，那一行是
// UI 字体栈的拉丁字体。CJK 占位符来自更靠后的字体、更高，但它从较矮那一行的顶部
// 绘制，因而偏下。此高度适配那些字体，使空行与占位符共用同一个盒子。
func InputLineHeight(fontSize float32) float32 {
	return fontSize * 1.5
}

// FieldFrame 是卡片自身行有空间容纳的尺寸下的 InputFrame：32 点高、文字旁 10 点，
// 把行的其余部分留给作用于该值的操作。
//
// 字段是密集卡片所讲的核心，因此它取剩下的空间而非自己的宽度：由调用方增长它。
func FieldFrame(c *ui.Context, input ui.Element) ui.Element {
	return input.
		Height(HeightCardControl).
		Padding(0, float32(12)).
		Radius(RadiusField).
		Background(ColorField).
		Border(1, ColorBorder).
		FontSize(SizeSmall).
		FixedLineHeight(InputLineHeight(SizeSmall)).
		TextColor(ColorInputValue)
}

// Stacked 是一节内各构件的普通列，使节主体不必在每次调用里重复同样的间距。
func Stacked(c *ui.Context, gap float32, body func()) {
	ui.Column(c).FillWidth().Gap(gap).Children(body)
}

// PanelMark 是块图形如何绘制：provider 自己的图形、其所在磁贴的底面、图形所用颜色，
// 以及该块内比例条的颜色。
//
// 磁贴的墨色与 bar 的颜色是两回事，且分开保存：磁贴上的图形是白色（磁贴是 provider
// 自身颜色，白色在其上可读），而 bar 画在内容底面上，白色在那里读作什么都看不见。
type PanelMark struct {
	SVG  *ui.SVG
	Tile ui.Color
	Ink  ui.Color
	Bar  ui.Color
	// Scale 在不改变磁贴尺寸的情况下放大细节丰富的产品图形。
	// 零表示使用标准尺寸。
	Scale float32
}

// QuickBlock 是快捷窗口的一个块：设计在其周围留的空，使块读成一件东西，而不是碰巧
// 前后相接的几行。
func QuickBlock(c *ui.Context, body func()) {
	ui.Column(c).FillWidth().
		Padding(QuickTop, QuickEdge, QuickBottom, QuickEdge).
		Children(body)
}

// QuickDivider 是快捷窗口两块之间的线：1 点 stone-100，位于块内同样的边距里。
func QuickDivider(c *ui.Context) {
	ui.Column(c).FillWidth().PaddingX(QuickEdge).Children(func() {
		ui.Row(c).FillWidth().Height(1).Shrink(0).Background(PanelLine)
	})
}

// QuickTile 是块头部的图形：provider 的图形置于自带磁贴内，使块在读到名字前就被认出。
// 没有图形的 provider 的块只得到磁贴，使两个块的名称仍从同一处开始。
func QuickTile(c *ui.Context, mark PanelMark) {
	box := ui.Box(c).Size(QuickTileSize, QuickTileSize).Shrink(0).
		Radius(float32(6)).
		Background(mark.Tile).
		Center()
	// 磁贴与页面同样深的品牌保留描边，使块仍从一个图形开始，而不是从一个洞旁的名字
	// 开始。浅色外观没有描边可加。
	if ColorTileEdge.A > 0 {
		box.Border(1, ColorTileEdge)
	}
	box.Children(func() {
		if mark.SVG == nil {
			return
		}
		scale := mark.Scale
		if scale <= 0 {
			scale = 1
		}
		size := min(float32(QuickMarkSize)*scale, float32(QuickTileSize)-4)
		ui.Icon(c, mark.SVG).Size(size, size).Shrink(0).TextColor(mark.Ink)
	})
}

// StatusNote 是说明凭据是否已存储的那一行：成功色的圆点，以及同样颜色的已存内容。
func StatusNote(c *ui.Context, text string) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(6)).Children(func() {
		ui.Box(c).Size(float32(6), float32(6)).Radius(999).Shrink(0).Background(ColorSuccess)
		ui.Text(c, text).FontSize(SizeSmall).FontWeight(500).TextColor(ColorSuccess).SingleLine()
	})
}

// KindBadge 是列表行携带的小标签：这份拷贝是什么，用其自身图形所用的颜色。
func KindBadge(c *ui.Context, Tile, Ink ui.Color, label string) {
	ui.Box(c).Shrink(0).
		Padding(float32(1), float32(6)).
		Radius(float32(4)).
		Background(Tile).
		Children(func() {
			ui.Text(c, label).FontSize(SizeTiny).FontWeight(500).TextColor(Ink).SingleLine()
		})
}

// KindTile 是列表行首的圆角方块：这份拷贝是什么的图形，置于其种类的着色上。
func KindTile(c *ui.Context, mark *ui.SVG, Tile, Ink ui.Color) {
	ui.Box(c).Size(float32(28), float32(28)).Shrink(0).
		Radius(RadiusTile).
		Background(Tile).
		Center().
		Children(func() {
			ui.Icon(c, mark).Size(float32(14), float32(14)).Shrink(0).TextColor(Ink)
		})
}

// Hairline 是窗口在两个区域之间、以及一节的两部分之间画的线：1 点边框色。
//
// 它留在所画的区域内，如同页面上其它东西：一条跑到窗口边缘的线会越出页面其余部分
// 保持的边距，页面就会有两条边。
func Hairline(c *ui.Context) ui.Element {
	return ui.Row(c).FillWidth().Height(1).Shrink(0).Background(ColorBorder)
}

// RowDivider 是列表两项之间更淡的线。
func RowDivider(c *ui.Context) ui.Element {
	return ui.Row(c).FillWidth().Height(1).Shrink(0).Background(ColorHairline)
}
