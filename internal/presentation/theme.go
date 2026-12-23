package presentation

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// 应用的点数度量，全部基于 4px 间距栅格的固定倍数。
const (
	// 4px 基础节律令牌。
	SpaceUnit = 4.0
	Space1    = 4.0  // 1×4
	Space2    = 8.0  // 2×4
	Space3    = 12.0 // 3×4
	Space4    = 16.0 // 4×4
	Space5    = 20.0 // 5×4
	Space6    = 24.0 // 6×4

	// 看板网格垂直节律令牌（4px 固定倍数）：
	// 单格 64px（默认 12 列下约 69×64px 接近正方形），2 行 = 2×64 + 12 = 140px，
	// 既保留 14–16px 舒适上下呼吸边距，又避免旧版 154px 的底部空洞。
	BentoRowUnit = 64.0 // 16×4
	BentoGap     = 12.0 // 3×4

	// PageEdge 是设置与列表窗口的四周留白。
	PageEdge = Space6
	// SectionGap 是设置页相邻大分区之间的留白。
	SectionGap = Space6
	// GroupGap 分隔安静分组标签与其单层卡片面板。
	GroupGap = Space3
	// RowGap 是一组内相邻行之间的空。
	RowGap = Space3
	// FieldGap 是标签与其所指控件之间的空。
	FieldGap = Space2

	// 设置面板与设置行内边距（严格 4px 倍数）。
	SettingRowPadX        = 16.0
	SettingRowPadY        = 16.0
	SettingRowPadYCompact = 12.0

	// 精密硬件仪器圆角阶梯：模块面板 6px，内嵌控件与输入槽 4px。
	RadiusPanel = 6.0
	RadiusCard  = 6.0
	RadiusTile  = 4.0
	RadiusField = 4.0

	// HeightControl 是每个标准控件共用的高度：输入框、按钮与分段控件在同一行排成一行。
	HeightControl = 36.0
	// SizeTile 保留给图标底块；通用 UI 图标本体 18px 置入 24×24 透明外框内。
	SizeTile      = 32.0
	IconBoxSize   = 24.0
	IconGlyphSize = 18.0

	// 托盘悬浮窗仪器模块内边距统一 12×14，头部图标 18×18。
	QuickEdge     = 14.0
	QuickTop      = 11.0
	QuickBottom   = 11.0
	QuickTileSize = 20.0
	QuickMarkSize = 12.0
	// 及其字号：13 点名、11 点时间与标签、26 点看板主数字、17 点浮窗紧凑数字、10 点微标签。
	SizeQuickName   = 13.0
	SizeQuickFine   = 11.0
	SizeQuickNumber = 26.0
	SizeQuickTiny   = 10.0

	// API key 与密集设置行度量。
	SizeTileCompact     = 24.0
	SizeTitleCompact    = 18.0
	SizeSubtitleCompact = 12.0
	SizeCardName        = 14.0
	SizeFine            = 12.0
	HeightCardControl   = 32.0
	CardActionPad       = 12.0

	// 排版：标题 18px 加粗、正文与控件标签 14px、次要元信息 12px。
	SizeTitle    = 18.0
	SizeSection  = 14.0
	SizeSubtitle = 12.0
	SizeBody     = 14.0
	SizeSmall    = 12.0
	SizeTiny     = 10.0

	// 翻译卡片自己的色阶，读自设计的类：原文与译文 13px，标签与徽标 10px。
	// 其操作是 14px 图形加 4px 内边距，使 14 点字形成为 22 点目标区。
	SizeCardLabel  = 10.0
	SizeCardSource = 13.0
	SizeCardTarget = 13.0
	SizeCardFoot   = 11.0
	SizeCardMark   = 14.0
	// 注释 chip：词 12px，其上方读音或外来词原词 10px。chip 为 stone-50 配
	// stone-100 边，圆角 8，内边距 10×6。
	SizeChipWord = 12.0
	SizeChipNote = 10.0
	ChipRadius   = 8.0
	ChipPadX     = 10.0
	ChipPadY     = 6.0
	// CardEdge 是设计的 px-3.5 及其区块的纵向空：两侧 14，源块上 12 下 10。
	CardEdge    = 14.0
	CardHeadTop = 12.0
	CardHeadEnd = 10.0
	CardBodyTop = 10.0
	CardBodyEnd = 10.0
	// CardFootTop 与 CardFootEnd 是页脚线上下留的空：设计的 px-3 py-1.5 是 6，
	// 这里提到 10，使那条线不贴在卡片底边上（用户要求那里更宽些）。
	CardFootTop = 10.0
	CardFootEnd = 10.0
	// CardMarkPad 是设计操作图形周围的 p-1：4 点。配合 14 点字形构成设计
	// 自己的 22 点目标区。
	CardMarkPad = 4.0

	// SizeIcon 是卡片携带的操作图形。
	SizeIcon = 20.0
)

var (
	themesOnce sync.Once
	lightTheme *ui.Theme
	darkTheme  *ui.Theme
)

func buildTheme(dark bool) *ui.Theme {
	p := LightPalette
	base := ui.LightTheme()
	if dark {
		p = DarkPalette
		base = ui.DarkTheme()
	}
	base.Background = p.surface
	base.Surface = p.field
	base.SurfaceHover = p.hover
	base.SurfacePressed = p.active
	base.Border = p.border
	base.Text = p.text
	base.TextMuted = p.textMuted
	base.Accent = p.brand
	base.AccentHover = p.brandHover
	base.AccentPressed = p.brandPressed
	base.AccentText = p.onBrand
	base.Danger = p.danger
	base.Warning = p.warning
	base.Success = p.success
	// 浅色外观的选中与焦点是它一直有的值。
	base.Selection = p.brand.Alpha(0.22)
	base.Focus = p.brand.Alpha(0.55)
	if dark {
		// 深色页面需要稍强的强调色铺底才看得见。
		base.Selection = p.brand.Alpha(0.35)
		base.Focus = p.brand.Alpha(0.60)
	}
	base.Radius = RadiusField
	// 每个窗口文本所用的字体族。它在所有桌面上把 CJK 字体排在拉丁字体之后，
	// 使中文字形无论系统语言是什么都形状一致：没有它，文本系统会按脚本回退，
	// 英文或日文 Windows 选到的字体与中文的不同。
	base.Font = UiFontFamily
	return base
}

// Theme 为 MyGo 自有控件配色：其勾选框、输入框、焦点环、滚动条与分隔线取这些值，
// 使框架绘制的控件与本文件组装的构件读起来是同一套设计。
//
// 它取自与视图相同的调色板，而非框架自己的深色主题：勾选框由 MyGo 绘制，
// 它必须是按钮旁同一表面上的品牌绿。框架调色板只是 Boku 未命名属性
// （滚动条、反色、间距）的起点，不是第二套颜色。
// 返回只读缓存对象，避免每帧重复分配主题。
func Theme(dark bool) *ui.Theme {
	EnsureFonts()
	themesOnce.Do(func() {
		lightTheme = buildTheme(false)
		darkTheme = buildTheme(true)
	})
	if dark {
		return darkTheme
	}
	return lightTheme
}

// UiFontFamily 是应用文本所用的字体族：设计自己的字体栈，按一贯方式请求系统
// 拉丁字体，然后在放弃之前命名 CJK 字体。MyGo 接受逗号分隔的列表，并用第一个
// 拥有该字符的字体族绘制每个字符，因此下面的顺序也是回退顺序。
//
// 该栈的来源是 docs/ui.md §7；那里改了这里就要改。
const UiFontFamily = "\"Geist\", -apple-system, BlinkMacSystemFont, \"Segoe UI\", " +
	"\"PingFang SC\", \"Hiragino Sans GB\", \"Microsoft YaHei UI\", \"Microsoft YaHei\", " +
	"\"Noto Sans CJK JP\", \"Noto Sans CJK SC\", \"Yu Gothic\", sans-serif"

// MonoFontFamily 是等宽数字、索引标号与代码读数所用的字体栈：优先内嵌 Geist Mono。
const MonoFontFamily = "\"Geist Mono\", \"Cascadia Mono\", \"SF Mono\", \"Consolas\", " +
	"\"PingFang SC\", \"Microsoft YaHei UI\", monospace"
