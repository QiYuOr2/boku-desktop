package presentation

import (
	"github.com/egoist/mygo/ui"
)

// Palette 是设计系统的一个外观：应用绘制的每一种颜色，一起选定。
//
// 有两个，它们是同一套设计而非两套设计。名字在两者中含义相同——colorSurface
// 在任一外观里都是窗口的底面——只有值不同。浅色调色板是设计稿类名拼写的那个；
// 深色是它在深色页面上的版本：同样的 slate/stone 关系、同样的品牌绿，表面反转、
// 墨色提亮直到可读。
//
// 第三种外观就是第三套调色板。视图不知道装的是哪一套；它们请求一个名字，
// 由 design.go 决定这个名字在用户选择的外观里值多少。
type Palette struct {
	Anime, Bilibili     ReadingAccent
	CodexTile, CodexInk ui.Color
	SteamTile, SteamInk ui.Color
	// 表面。
	canvas, surface, sidebar, field, muted, hover, active, rowAlt ui.Color
	track, thumb                                                  ui.Color
	border, Hairline                                              ui.Color

	// 文本。
	text, textSoft, textBody, textMuted, textFaint, inputValue ui.Color

	// 品牌与状态。onBrand 是品牌实色上的墨色；onMark 是 provider 图形在其自带
	// 彩色磁贴内所用的白色。
	brand, brandHover, brandPressed, onBrand, onMark ui.Color
	// brandTint 与 brandTintStrong 是选中行所铺的两个强度的品牌色。
	brandTint, brandTintStrong ui.Color

	success, warning, danger                                 ui.Color
	warningFill, warningBorder, warningHover, warningPressed ui.Color

	// 记录副本所用的颜色：磁贴及其墨色。
	skyTile, skyInk, blueTile, blueInk           ui.Color
	violetTile, violetInk, amberTile, amberInk   ui.Color
	emeraldTile, emeraldInk, stoneTile, stoneInk ui.Color

	readingInk, skeleton ui.Color
	// tileEdge 在 provider 自带颜色本会与同深浅表面融在一起时给它描边。
	// 浅色外观里它是无。
	tileEdge ui.Color

	// 翻译卡片自己的调色板。
	sourceInk, particle, Eyebrow, bodyInk, footerInk ui.Color
	BadgeStoneFill, BadgeStoneInk                    ui.Color
	BadgeBlueFill, BadgeBlueInk                      ui.Color
	BadgeVioletFill, BadgeVioletInk                  ui.Color
	BadgeEmeraldFill, BadgeEmeraldInk                ui.Color
	cardFoot, cardLine, chip, chipInk                ui.Color

	// 快捷窗口自己的色阶。
	PanelInk, PanelNumber, PanelFaint, PanelBody ui.Color
	PanelLine, PanelField, PanelBorder           ui.Color
	PanelHover, PanelPress                       ui.Color
	// 游戏时长日历：空白天之上的四档，从短时段到两小时以上；
	// playBarEmpty / playBar 是周柱状图的空日底条与普通日柱色（深色下保证高辨识度）。
	playHeat1, playHeat2, playHeat3, playHeat4 ui.Color
	playBarEmpty, playBar                      ui.Color
	// deepSeekTint 是 DeepSeek 比例条的赠金段柔化色。
	deepSeekTint ui.Color
}

// LightPalette 是设计稿类名所写的浅色版本：白页面、slate 边框、stone 墨色，
// 品牌绿置顶。
var LightPalette = Palette{
	CodexTile: ui.Hex("#111111"), CodexInk: ui.Hex("#FFFFFF"),
	SteamTile: ui.Hex("#171A21"), SteamInk: ui.Hex("#FFFFFF"),
	Anime: ReadingAccent{
		Ink: ui.Hex("#B74F5B"), Tint: ui.Hex("#FFF5F6"), Border: ui.Hex("#F9DDE0"),
		Hover: ui.Hex("#FFECEF"), HoverBorder: ui.Hex("#F4B8BE"),
		Tile: ui.Hex("#EA9199"), TileInk: ui.Hex("#FFFFFF"), BadgeFill: ui.Hex("#B74F5B"), BadgeInk: ui.Hex("#FFFFFF"),
	},
	Bilibili: ReadingAccent{
		Ink: ui.Hex("#BF315C"), Tint: ui.Hex("#FFF0F3"), Border: ui.Hex("#FCD5E0"),
		Hover: ui.Hex("#FFE8EF"), HoverBorder: ui.Hex("#F4B0C5"),
		Tile: ui.Hex("#FFF0F3"), TileInk: ui.Hex("#BF315C"), BadgeFill: ui.Hex("#C93666"), BadgeInk: ui.Hex("#FFFFFF"),
	},
	canvas:  ui.Hex("#F3F3F1"),
	surface: ui.Hex("#FFFFFF"),
	sidebar: ui.Hex("#FAFAF9"),
	field:   ui.Hex("#F7F7F5"),
	muted:   ui.Hex("#F1F1EE"),
	hover:   ui.Hex("#EBEBE6"),
	active:  ui.Hex("#E1E1DC"),
	rowAlt:  ui.Hex("#F7F7F5"),
	track:   ui.Hex("#E9E9E5"),
	thumb:   ui.Hex("#FFFFFF"),

	border:   ui.Hex("#E5E5E0"),
	Hairline: ui.Hex("#ECECE7"),

	text:       ui.Hex("#181818"),
	textSoft:   ui.Hex("#181818"),
	textBody:   ui.Hex("#3F3F46"),
	textMuted:  ui.Hex("#6A6A6A"),
	textFaint:  ui.Hex("#6A6A6A"),
	inputValue: ui.Hex("#181818"),

	brand:           ui.Hex("#3B693D"),
	brandHover:      ui.Hex("#2F5631"),
	brandPressed:    ui.Hex("#294A2B"),
	onBrand:         ui.Hex("#FFFFFF"),
	onMark:          ui.Hex("#FFFFFF"),
	brandTint:       ui.RGBA(59, 105, 61, 0.06),
	brandTintStrong: ui.RGBA(59, 105, 61, 0.10),

	success:        ui.Hex("#059669"),
	warning:        ui.Hex("#B45309"),
	danger:         ui.Hex("#DC2626"),
	warningFill:    ui.Hex("#FFFBEB"),
	warningBorder:  ui.Hex("#FDE68A"),
	warningHover:   ui.Hex("#FEF3C7"),
	warningPressed: ui.Hex("#FDE68A"),

	skyTile:     ui.Hex("#F0F9FF"),
	skyInk:      ui.Hex("#0EA5E9"),
	blueTile:    ui.Hex("#EFF6FF"),
	blueInk:     ui.Hex("#3B82F6"),
	violetTile:  ui.Hex("#F5F3FF"),
	violetInk:   ui.Hex("#8B5CF6"),
	amberTile:   ui.Hex("#FFFBEB"),
	amberInk:    ui.Hex("#D97706"),
	emeraldTile: ui.Hex("#ECFDF5"),
	emeraldInk:  ui.Hex("#047857"),
	stoneTile:   ui.Hex("#F5F5F4"),
	stoneInk:    ui.Hex("#57534E"),

	readingInk: ui.Hex("#78716C"),
	skeleton:   ui.Hex("#F5F5F4"),
	tileEdge:   ui.Transparent,

	sourceInk: ui.Hex("#1C1917"),
	particle:  ui.Hex("#A8A29E"),
	Eyebrow:   ui.Hex("#A8A29E"),
	bodyInk:   ui.Hex("#292524"),
	footerInk: ui.Hex("#A8A29E"),

	BadgeStoneFill:   ui.Hex("#F5F5F4"),
	BadgeStoneInk:    ui.Hex("#78716C"),
	BadgeBlueFill:    ui.Hex("#EFF6FF"),
	BadgeBlueInk:     ui.Hex("#2563EB"),
	BadgeVioletFill:  ui.Hex("#F5F3FF"),
	BadgeVioletInk:   ui.Hex("#7C3AED"),
	BadgeEmeraldFill: ui.Hex("#ECFDF5"),
	BadgeEmeraldInk:  ui.Hex("#3B693D"),

	cardFoot: ui.Hex("#FCFCFC"),
	cardLine: ui.Hex("#F5F5F4"),
	chip:     ui.Hex("#FAFAF9"),
	chipInk:  ui.Hex("#44403C"),

	PanelInk:     ui.Hex("#181818"),
	PanelNumber:  ui.Hex("#181818"),
	PanelFaint:   ui.Hex("#6A6A6A"),
	PanelBody:    ui.Hex("#5C5C62"),
	PanelLine:    ui.Hex("#ECECE7"),
	PanelField:   ui.Hex("#F7F7F5"),
	PanelBorder:  ui.Hex("#E5E5E0"),
	PanelHover:   ui.Hex("#EBEBE6"),
	PanelPress:   ui.Hex("#E1E1DC"),
	playHeat1:    ui.RGBA(59, 105, 61, 0.22),
	playHeat2:    ui.RGBA(59, 105, 61, 0.45),
	playHeat3:    ui.Hex("#5C8A5E"),
	playHeat4:    ui.Hex("#3B693D"),
	playBarEmpty: ui.Hex("#EAEAE6"),
	playBar:      ui.Hex("#D5D5CF"),
	deepSeekTint: ui.Hex("#CFD8FF"),
}

// DarkPalette 是同一套设计的夜间版本。页面是最深的表面，其它每个面都高出一档
// ——输入框、磁贴、悬停——从而保留浅色设计中“一个表面、在上面画线”的读法：线比
// 页面浅一档，没有刺眼的亮带。
//
// 品牌绿用框架深色强调色已经用的较亮那个（#6FA776），因为 #3B693D 会沉进
// #18181B 的页面；上面的墨色因此转深。类型磁贴取浅色家族 950 端、其墨色取 300 端，
// 使记录副本保留表明种类的颜色又不点亮整列。
var DarkPalette = Palette{
	CodexTile: ui.Hex("#E7E5E4"), CodexInk: ui.Hex("#18181B"),
	SteamTile: ui.Hex("#171A21"), SteamInk: ui.Hex("#66C0F4"),
	Anime: ReadingAccent{
		Ink: ui.Hex("#F0A9B2"), Tint: ui.Hex("#2B2228"), Border: ui.Hex("#49313B"),
		Hover: ui.Hex("#392932"), HoverBorder: ui.Hex("#80505E"),
		Tile: ui.Hex("#49313B"), TileInk: ui.Hex("#F0A9B2"), BadgeFill: ui.Hex("#713444"), BadgeInk: ui.Hex("#FFE4E9"),
	},
	Bilibili: ReadingAccent{
		Ink: ui.Hex("#F694B2"), Tint: ui.Hex("#2C2128"), Border: ui.Hex("#50313F"),
		Hover: ui.Hex("#3B2631"), HoverBorder: ui.Hex("#91516B"),
		Tile: ui.Hex("#50313F"), TileInk: ui.Hex("#F694B2"), BadgeFill: ui.Hex("#81304D"), BadgeInk: ui.Hex("#FFE4EC"),
	},
	canvas:  ui.Hex("#111113"),
	surface: ui.Hex("#1B1B1E"),
	sidebar: ui.Hex("#161618"),
	field:   ui.Hex("#222226"),
	muted:   ui.Hex("#242429"),
	hover:   ui.Hex("#2A2A30"),
	active:  ui.Hex("#32323A"),
	rowAlt:  ui.Hex("#202024"),
	track:   ui.Hex("#0E0E10"),
	thumb:   ui.Hex("#3C3C44"),

	border:   ui.Hex("#2E2E35"),
	Hairline: ui.Hex("#27272E"),

	text:       ui.Hex("#F2F2F3"),
	textSoft:   ui.Hex("#F2F2F3"),
	textBody:   ui.Hex("#D4D4D8"),
	textMuted:  ui.Hex("#9C9CA4"),
	textFaint:  ui.Hex("#9C9CA4"),
	inputValue: ui.Hex("#F2F2F3"),

	brand:           ui.Hex("#6FA776"),
	brandHover:      ui.Hex("#84BA8A"),
	brandPressed:    ui.Hex("#5C8F63"),
	onBrand:         ui.Hex("#10240F"),
	onMark:          ui.Hex("#FFFFFF"),
	brandTint:       ui.RGBA(111, 167, 118, 0.16),
	brandTintStrong: ui.RGBA(111, 167, 118, 0.22),

	success:        ui.Hex("#34D399"),
	warning:        ui.Hex("#FBBF24"),
	danger:         ui.Hex("#F87171"),
	warningFill:    ui.Hex("#2A2113"),
	warningBorder:  ui.Hex("#5C4318"),
	warningHover:   ui.Hex("#332818"),
	warningPressed: ui.Hex("#3D301C"),

	skyTile:     ui.Hex("#082F49"),
	skyInk:      ui.Hex("#38BDF8"),
	blueTile:    ui.Hex("#172554"),
	blueInk:     ui.Hex("#93C5FD"),
	violetTile:  ui.Hex("#2E1065"),
	violetInk:   ui.Hex("#C4B5FD"),
	amberTile:   ui.Hex("#451A03"),
	amberInk:    ui.Hex("#FCD34D"),
	emeraldTile: ui.Hex("#022C22"),
	emeraldInk:  ui.Hex("#6EE7B7"),
	stoneTile:   ui.Hex("#292524"),
	stoneInk:    ui.Hex("#D6D3D1"),

	readingInk: ui.Hex("#A8A29E"),
	skeleton:   ui.Hex("#27272A"),
	tileEdge:   ui.Hex("#3F3F46"),

	sourceInk: ui.Hex("#FAFAF9"),
	particle:  ui.Hex("#78716C"),
	Eyebrow:   ui.Hex("#A8A29E"),
	bodyInk:   ui.Hex("#E7E5E4"),
	footerInk: ui.Hex("#A8A29E"),

	BadgeStoneFill:   ui.Hex("#292524"),
	BadgeStoneInk:    ui.Hex("#D6D3D1"),
	BadgeBlueFill:    ui.Hex("#172554"),
	BadgeBlueInk:     ui.Hex("#93C5FD"),
	BadgeVioletFill:  ui.Hex("#2E1065"),
	BadgeVioletInk:   ui.Hex("#C4B5FD"),
	BadgeEmeraldFill: ui.Hex("#022C22"),
	BadgeEmeraldInk:  ui.Hex("#6FA776"),

	cardFoot: ui.Hex("#1F1F23"),
	cardLine: ui.Hex("#27272A"),
	chip:     ui.Hex("#202024"),
	chipInk:  ui.Hex("#D6D3D1"),

	PanelInk:     ui.Hex("#F2F2F3"),
	PanelNumber:  ui.Hex("#F2F2F3"),
	PanelFaint:   ui.Hex("#9C9CA4"),
	PanelBody:    ui.Hex("#9C9CA4"),
	PanelLine:    ui.Hex("#27272E"),
	PanelField:   ui.Hex("#222226"),
	PanelBorder:  ui.Hex("#2E2E35"),
	PanelHover:   ui.Hex("#2A2A30"),
	PanelPress:   ui.Hex("#32323A"),
	playHeat1:    ui.RGBA(111, 167, 118, 0.30),
	playHeat2:    ui.RGBA(111, 167, 118, 0.54),
	playHeat3:    ui.Hex("#5C8F63"),
	playHeat4:    ui.Hex("#84BA8A"),
	playBarEmpty: ui.Hex("#2C2C34"),
	playBar:      ui.Hex("#42424E"),
	deepSeekTint: ui.Hex("#313F70"),
}

// 各视图请求的颜色，以当前外观的值书写。
//
// 它们是包级值而非参数，因为设计系统是所有窗口共用的一个命名空间，而 MyGo 在主线程
// 上以一次同步流程构建窗口视图：applyDesign 在该流程开头安装外观，下面每个名字都在
// 其后读取。因此一个窗口不会半浅半深，后台 goroutine 也从不读这些值——只有视图读。
var (
	// --- 表面 -----------------------------------------------------------

	// ColorCanvas 是设置窗口等分组页面的中性底面画布，用来衬托单层白色/深色分组面板。
	ColorCanvas = LightPalette.canvas
	// ColorSurface 是窗口与设置面板自身的底面。
	ColorSurface = LightPalette.surface
	// ColorField 是输入框的底面，ColorMuted 是不代表任何具体事物磁贴的底面。
	ColorField = LightPalette.field
	ColorMuted = LightPalette.muted
	// ColorHover 与 ColorActive 是行或按钮在指针下、按下时所取的颜色。
	ColorHover  = LightPalette.hover
	ColorActive = LightPalette.active
	ColorRowAlt = LightPalette.rowAlt
	// ColorTrack 与 ColorThumb 用于内凹轨道（LED 拨动开关、分段控件、进度条）与悬浮拇指圆钮。
	ColorTrack = LightPalette.track
	ColorThumb = LightPalette.thumb
	// ColorSidebar 是设置窗口侧栏的底面，是窗口里唯一不是自身白色的区域：
	// 设计给导航一个独立底面，使旁边的页面读作内容、这一列读作导航。
	ColorSidebar = LightPalette.sidebar

	ColorBorder = LightPalette.border
	// ColorHairline 是列表两项之间的线：比边框更淡，因为列表是一件事而非一排。
	ColorHairline = LightPalette.Hairline

	// --- 文本 ------------------------------------------------------------

	ColorText       = LightPalette.text
	ColorTextSoft   = LightPalette.textSoft
	ColorTextBody   = LightPalette.textBody
	ColorTextMuted  = LightPalette.textMuted
	ColorTextFaint  = LightPalette.textFaint
	ColorInputValue = LightPalette.inputValue

	// --- 品牌与状态 ------------------------------------------------------

	// ColorBrand 是表单唯一动作的绿，以及应用其它需要引起注意之处的绿。
	// 它也是主题的强调色，因此勾选框和选中的分段控件随之而来。
	ColorBrand        = LightPalette.brand
	ColorBrandHover   = LightPalette.brandHover
	ColorBrandPressed = LightPalette.brandPressed
	ColorOnBrand      = LightPalette.onBrand
	// ColorOnMark 是 provider 图形在其磁贴内的白。两个外观里都保持白色：
	// 磁贴是品牌色，上面的图形不是应用绿底上的文字。
	ColorOnMark          = LightPalette.onMark
	ColorBrandTint       = LightPalette.brandTint
	ColorBrandTintStrong = LightPalette.brandTintStrong

	ColorSuccess = LightPalette.success
	ColorWarning = LightPalette.warning
	ColorDanger  = LightPalette.danger

	// 警告面板：页面上唯一一条用户不应错过的提示。
	ColorWarningFill    = LightPalette.warningFill
	ColorWarningBorder  = LightPalette.warningBorder
	ColorWarningHover   = LightPalette.warningHover
	ColorWarningPressed = LightPalette.warningPressed

	// --- 记录副本所用的颜色 ----------------------------------------------

	// 每一对都是：行首磁贴的底面，以及图形和种类徽标所用的颜色。
	ColorSkyTile, ColorSkyInk         = LightPalette.skyTile, LightPalette.skyInk
	ColorBlueTile, ColorBlueInk       = LightPalette.blueTile, LightPalette.blueInk
	ColorVioletTile, ColorVioletInk   = LightPalette.violetTile, LightPalette.violetInk
	ColorAmberTile, ColorAmberInk     = LightPalette.amberTile, LightPalette.amberInk
	ColorEmeraldTile, ColorEmeraldInk = LightPalette.emeraldTile, LightPalette.emeraldInk
	ColorStoneTile, ColorStoneInk     = LightPalette.stoneTile, LightPalette.stoneInk

	// ColorReadingInk 是翻译窗口中词上方读音的墨色：设计的 stone-500。
	ColorReadingInk = LightPalette.readingInk
	// ColorSkeleton 是尚未到达的那行文本的底面。
	ColorSkeleton = LightPalette.skeleton
	// ColorTileEdge 在 provider 磁贴自身颜色会融进页面时给它描边。浅色外观没有。
	ColorTileEdge = LightPalette.tileEdge

	// --- 翻译卡片自己的调色板 --------------------------------------------

	// 设计用 stone 色阶而非应用其它处所用的 slate，因为卡片是页面正文的一部分
	// 而非表单：下面每个颜色都是其类名所指。
	ColorSourceInk = LightPalette.sourceInk // stone-900，原文
	ColorParticle  = LightPalette.particle  // stone-400，词间助词
	ColorEyebrow   = LightPalette.Eyebrow   // stone-400，“原文”标签
	ColorBodyInk   = LightPalette.bodyInk   // stone-800，译文
	ColorFooterInk = LightPalette.footerInk // stone-400，页脚那一行
	ColorLoanword  = LightPalette.brand     // 品牌绿，用于外来词

	// 各语言的徽标：设计赋予它的底面与墨色。
	BadgeStoneFill, BadgeStoneInk     = LightPalette.BadgeStoneFill, LightPalette.BadgeStoneInk     // 日本語
	BadgeBlueFill, BadgeBlueInk       = LightPalette.BadgeBlueFill, LightPalette.BadgeBlueInk       // English
	BadgeVioletFill, BadgeVioletInk   = LightPalette.BadgeVioletFill, LightPalette.BadgeVioletInk   // 한국어
	BadgeEmeraldFill, BadgeEmeraldInk = LightPalette.BadgeEmeraldFill, LightPalette.BadgeEmeraldInk // 中文

	// ColorCardFoot 是设计 stone-50 覆盖在卡片白底上一半强度，即肉眼所见：
	// #FAFAF9 以 50% 覆盖在 #FFFFFF 上。
	ColorCardFoot = LightPalette.cardFoot
	// ColorCardLine 是设计在卡片内画的细线：两块之间 stone-100，四周 stone-200/80。
	ColorCardLine = LightPalette.cardLine
	// 注释 chip：stone-100 描边的 stone-50，词为 stone-700，其上方读音或外来词原词。
	ColorChip    = LightPalette.chip    // stone-50
	ColorChipInk = LightPalette.chipInk // stone-700

	// --- 快捷窗口自己的色阶 ----------------------------------------------
	//
	// 浮窗悬于桌面而非页面之上，设计以 stone 绘制：其框架不是设置窗口用的 slate。
	// 下面每个名字都是设计自己的类，读取它的构件就是设计赋予该值的那个。
	PanelInk     = LightPalette.PanelInk    // stone-800，区块名
	PanelNumber  = LightPalette.PanelNumber // stone-900，区块所讲数字
	PanelFaint   = LightPalette.PanelFaint  // stone-400，时间、标签、安静操作
	PanelBody    = LightPalette.PanelBody   // stone-500，剪贴板那一行
	PanelLine    = LightPalette.PanelLine   // stone-100，分隔线与页脚边
	PanelField   = LightPalette.PanelField  // stone-50，剪贴板行的底面
	PanelBorder  = LightPalette.PanelBorder // stone-200，其细线
	PanelHover   = LightPalette.PanelHover  // stone-100，安静操作悬停所取
	PanelPress   = LightPalette.PanelPress  // stone-200，按下所取
	PlayHeat1    = LightPalette.playHeat1
	PlayHeat2    = LightPalette.playHeat2
	PlayHeat3    = LightPalette.playHeat3
	PlayHeat4    = LightPalette.playHeat4
	PlayBarEmpty = LightPalette.playBarEmpty
	PlayBar      = LightPalette.playBar
	DeepSeekTint = LightPalette.deepSeekTint
)

var (
	designApplied bool
	designDark    bool
)

// ApplyDesign 为即将构建窗口的那一趟安装一个外观。它是上面颜色的唯一写入者。
func ApplyDesign(dark bool) {
	if designApplied && designDark == dark {
		return
	}
	designApplied, designDark = true, dark
	p := LightPalette
	if dark {
		p = DarkPalette
	}
	ColorCanvas = p.canvas
	ColorSurface = p.surface
	AnimeAccent, BilibiliAccent = p.Anime, p.Bilibili
	CodexTile, CodexInk = p.CodexTile, p.CodexInk
	SteamTile, SteamInk = p.SteamTile, p.SteamInk
	ColorSidebar = p.sidebar
	ColorField = p.field
	ColorMuted = p.muted
	ColorHover = p.hover
	ColorActive = p.active
	ColorRowAlt = p.rowAlt
	ColorTrack = p.track
	ColorThumb = p.thumb
	ColorBorder = p.border
	ColorHairline = p.Hairline

	ColorText = p.text
	ColorTextSoft = p.textSoft
	ColorTextBody = p.textBody
	ColorTextMuted = p.textMuted
	ColorTextFaint = p.textFaint
	ColorInputValue = p.inputValue

	ColorBrand = p.brand
	ColorBrandHover = p.brandHover
	ColorBrandPressed = p.brandPressed
	ColorOnBrand = p.onBrand
	ColorOnMark = p.onMark
	ColorBrandTint = p.brandTint
	ColorBrandTintStrong = p.brandTintStrong
	ColorSuccess = p.success
	ColorWarning = p.warning
	ColorDanger = p.danger
	ColorWarningFill = p.warningFill
	ColorWarningBorder = p.warningBorder
	ColorWarningHover = p.warningHover
	ColorWarningPressed = p.warningPressed

	ColorSkyTile, ColorSkyInk = p.skyTile, p.skyInk
	ColorBlueTile, ColorBlueInk = p.blueTile, p.blueInk
	ColorVioletTile, ColorVioletInk = p.violetTile, p.violetInk
	ColorAmberTile, ColorAmberInk = p.amberTile, p.amberInk
	ColorEmeraldTile, ColorEmeraldInk = p.emeraldTile, p.emeraldInk
	ColorStoneTile, ColorStoneInk = p.stoneTile, p.stoneInk
	ColorReadingInk = p.readingInk
	ColorSkeleton = p.skeleton
	ColorTileEdge = p.tileEdge

	ColorSourceInk = p.sourceInk
	ColorParticle = p.particle
	ColorEyebrow = p.Eyebrow
	ColorBodyInk = p.bodyInk
	ColorFooterInk = p.footerInk
	ColorLoanword = p.brand
	BadgeStoneFill, BadgeStoneInk = p.BadgeStoneFill, p.BadgeStoneInk
	BadgeBlueFill, BadgeBlueInk = p.BadgeBlueFill, p.BadgeBlueInk
	BadgeVioletFill, BadgeVioletInk = p.BadgeVioletFill, p.BadgeVioletInk
	BadgeEmeraldFill, BadgeEmeraldInk = p.BadgeEmeraldFill, p.BadgeEmeraldInk
	ColorCardFoot = p.cardFoot
	ColorCardLine = p.cardLine
	ColorChip = p.chip
	ColorChipInk = p.chipInk

	PanelInk = p.PanelInk
	PanelNumber = p.PanelNumber
	PanelFaint = p.PanelFaint
	PanelBody = p.PanelBody
	PanelLine = p.PanelLine
	PanelField = p.PanelField
	PanelBorder = p.PanelBorder
	PanelHover = p.PanelHover
	PanelPress = p.PanelPress
	PlayHeat1 = p.playHeat1
	PlayHeat2 = p.playHeat2
	PlayHeat3 = p.playHeat3
	PlayHeat4 = p.playHeat4
	PlayBarEmpty = p.playBarEmpty
	PlayBar = p.playBar
	DeepSeekTint = p.deepSeekTint
}

// HeatColor 是游戏时长日历的一档。零是空白日。
func HeatColor(level int) ui.Color {
	switch level {
	case 1:
		return PlayHeat1
	case 2:
		return PlayHeat2
	case 3:
		return PlayHeat3
	default:
		if level >= 4 {
			return PlayHeat4
		}
		return PanelField
	}
}
