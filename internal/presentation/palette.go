package presentation

import (
	"github.com/egoist/mygo/ui"
)

// Palette 是冷中性阳极银铝（Light）/ 哑光石墨黑（Dark）+ 信号橙硬件仪器风色板。
// 零黄/棕底色偏移，高对比中性灰阶承担结构层次，信号橙仅作精准功能指示。
type Palette struct {
	Anime, Bilibili     ReadingAccent
	CodexTile, CodexInk ui.Color
	SteamTile, SteamInk ui.Color
	// 表面与底盘。
	canvas, surface, sidebar, field, muted, hover, active, rowAlt ui.Color
	track, thumb                                                  ui.Color
	border, Hairline                                              ui.Color

	// 文本。
	text, textSoft, textBody, textMuted, textFaint, inputValue ui.Color

	// 信号橙强调色（硬件指示灯、开关开启态、活跃刻度、选中指示条）。
	brand, brandHover, brandPressed, onBrand, onMark ui.Color
	brandTint, brandTintStrong                       ui.Color

	// 主按键（柔和信号橙）与辅助容器。
	keyPrimary, keyPrimaryHover, keyPrimaryPressed, onKeyPrimary ui.Color
	chassisDark, chassisDarkInk, chassisDarkMuted, chassisBorder ui.Color

	success, warning, danger                                 ui.Color
	warningFill, warningBorder, warningHover, warningPressed ui.Color

	// 记录种类色。
	skyTile, skyInk, blueTile, blueInk           ui.Color
	violetTile, violetInk, amberTile, amberInk   ui.Color
	emeraldTile, emeraldInk, stoneTile, stoneInk ui.Color

	readingInk, skeleton ui.Color
	// tileEdge 在浅色外观下故意透明（由 TestBothPalettesChooseEveryColor 守护）。
	tileEdge ui.Color

	// 翻译卡片自己的调色板。
	sourceInk, particle, Eyebrow, bodyInk, footerInk ui.Color
	BadgeStoneFill, BadgeStoneInk                    ui.Color
	BadgeBlueFill, BadgeBlueInk                      ui.Color
	BadgeVioletFill, BadgeVioletInk                  ui.Color
	BadgeEmeraldFill, BadgeEmeraldInk                ui.Color
	cardFoot, cardLine, chip, chipInk                ui.Color

	// 托盘悬浮窗色阶。
	PanelInk, PanelNumber, PanelFaint, PanelBody ui.Color
	PanelLine, PanelField, PanelBorder           ui.Color
	PanelHover, PanelPress                       ui.Color

	// 游戏时长热力与周柱。
	playHeat1, playHeat2, playHeat3, playHeat4 ui.Color
	playBarEmpty, playBar                      ui.Color
	deepSeekTint                               ui.Color
}

// LightPalette 为纯净冷中性阳极银铝浅色方案（零泛黄、零发棕）。
var LightPalette = Palette{
	CodexTile: ui.Hex("#27272A"), CodexInk: ui.Hex("#FFFFFF"),
	SteamTile: ui.Hex("#27272A"), SteamInk: ui.Hex("#FFFFFF"),
	Anime: ReadingAccent{
		Ink: ui.Hex("#E84A14"), Tint: ui.Hex("#F4F5F7"), Border: ui.Hex("#DCE0E6"),
		Hover: ui.Hex("#EBEEF2"), HoverBorder: ui.Hex("#C5CBD4"),
		Tile: ui.Hex("#F0F2F5"), TileInk: ui.Hex("#27272A"), BadgeFill: ui.Hex("#E84A14"), BadgeInk: ui.Hex("#FFFFFF"),
	},
	Bilibili: ReadingAccent{
		Ink: ui.Hex("#E84A14"), Tint: ui.Hex("#F4F5F7"), Border: ui.Hex("#DCE0E6"),
		Hover: ui.Hex("#EBEEF2"), HoverBorder: ui.Hex("#C5CBD4"),
		Tile: ui.Hex("#F0F2F5"), TileInk: ui.Hex("#27272A"), BadgeFill: ui.Hex("#E84A14"), BadgeInk: ui.Hex("#FFFFFF"),
	},
	canvas:  ui.Hex("#F1F2F4"),
	surface: ui.Hex("#FFFFFF"),
	sidebar: ui.Hex("#E8EAEE"),
	field:   ui.Hex("#F5F6F8"),
	muted:   ui.Hex("#ECEEF2"),
	hover:   ui.Hex("#E2E5EB"),
	active:  ui.Hex("#D6DBE3"),
	rowAlt:  ui.Hex("#F7F8FA"),
	track:   ui.Hex("#DFE2E8"),
	thumb:   ui.Hex("#FFFFFF"),

	border:   ui.Hex("#D6DAE2"),
	Hairline: ui.Hex("#E8EBF0"),

	text:       ui.Hex("#16181D"),
	textSoft:   ui.Hex("#16181D"),
	textBody:   ui.Hex("#323640"),
	textMuted:  ui.Hex("#666D7A"),
	textFaint:  ui.Hex("#8B92A0"),
	inputValue: ui.Hex("#16181D"),

	brand:           ui.Hex("#E84A14"),
	brandHover:      ui.Hex("#D4400E"),
	brandPressed:    ui.Hex("#BC370A"),
	onBrand:         ui.Hex("#FFFFFF"),
	onMark:          ui.Hex("#FFFFFF"),
	brandTint:       ui.Hex("#F3F5F8"),
	brandTintStrong: ui.RGBA(232, 74, 20, 0.12),

	keyPrimary:        ui.Hex("#E84A14"),
	keyPrimaryHover:   ui.Hex("#D4400E"),
	keyPrimaryPressed: ui.Hex("#BC370A"),
	onKeyPrimary:      ui.Hex("#FFFFFF"),
	chassisDark:       ui.Hex("#E8EAEE"),
	chassisDarkInk:    ui.Hex("#16181D"),
	chassisDarkMuted:  ui.Hex("#666D7A"),
	chassisBorder:     ui.Hex("#D6DAE2"),

	success:        ui.Hex("#16A34A"),
	warning:        ui.Hex("#D97706"),
	danger:         ui.Hex("#DC2626"),
	warningFill:    ui.Hex("#FFFBEB"),
	warningBorder:  ui.Hex("#FDE68A"),
	warningHover:   ui.Hex("#FEF3C7"),
	warningPressed: ui.Hex("#FDE68A"),

	skyTile:     ui.Hex("#F0F2F5"),
	skyInk:      ui.Hex("#4B5563"),
	blueTile:    ui.Hex("#EFF6FF"),
	blueInk:     ui.Hex("#2563EB"),
	violetTile:  ui.Hex("#F5F3FF"),
	violetInk:   ui.Hex("#7C3AED"),
	amberTile:   ui.Hex("#FFFBEB"),
	amberInk:    ui.Hex("#D97706"),
	emeraldTile: ui.Hex("#ECFDF5"),
	emeraldInk:  ui.Hex("#15803D"),
	stoneTile:   ui.Hex("#F0F2F5"),
	stoneInk:    ui.Hex("#525866"),

	readingInk: ui.Hex("#666D7A"),
	skeleton:   ui.Hex("#E8EBF0"),
	tileEdge:   ui.Transparent,

	sourceInk: ui.Hex("#16181D"),
	particle:  ui.Hex("#8B92A0"),
	Eyebrow:   ui.Hex("#8B92A0"),
	bodyInk:   ui.Hex("#323640"),
	footerInk: ui.Hex("#8B92A0"),

	BadgeStoneFill:   ui.Hex("#F0F2F5"),
	BadgeStoneInk:    ui.Hex("#525866"),
	BadgeBlueFill:    ui.Hex("#EFF6FF"),
	BadgeBlueInk:     ui.Hex("#2563EB"),
	BadgeVioletFill:  ui.Hex("#F5F3FF"),
	BadgeVioletInk:   ui.Hex("#7C3AED"),
	BadgeEmeraldFill: ui.Hex("#ECFDF5"),
	BadgeEmeraldInk:  ui.Hex("#15803D"),

	cardFoot: ui.Hex("#F7F8FA"),
	cardLine: ui.Hex("#E8EBF0"),
	chip:     ui.Hex("#F4F5F7"),
	chipInk:  ui.Hex("#323640"),

	PanelInk:     ui.Hex("#16181D"),
	PanelNumber:  ui.Hex("#16181D"),
	PanelFaint:   ui.Hex("#717886"),
	PanelBody:    ui.Hex("#474D59"),
	PanelLine:    ui.Hex("#E8EBF0"),
	PanelField:   ui.Hex("#F4F5F7"),
	PanelBorder:  ui.Hex("#D6DAE2"),
	PanelHover:   ui.Hex("#E8EAEE"),
	PanelPress:   ui.Hex("#DCE0E6"),
	playHeat1:    ui.RGBA(232, 74, 20, 0.20),
	playHeat2:    ui.RGBA(232, 74, 20, 0.42),
	playHeat3:    ui.Hex("#F06735"),
	playHeat4:    ui.Hex("#E84A14"),
	playBarEmpty: ui.Hex("#E8EBF0"),
	playBar:      ui.Hex("#CBD0D8"),
	deepSeekTint: ui.Hex("#CBD5E1"),
}

// DarkPalette 为冷中性哑光石墨深色方案（无发棕、无脏色）。
var DarkPalette = Palette{
	CodexTile: ui.Hex("#272930"), CodexInk: ui.Hex("#F3F4F6"),
	SteamTile: ui.Hex("#272930"), SteamInk: ui.Hex("#F3F4F6"),
	Anime: ReadingAccent{
		Ink: ui.Hex("#FF642E"), Tint: ui.Hex("#1D1F24"), Border: ui.Hex("#2C2F36"),
		Hover: ui.Hex("#252830"), HoverBorder: ui.Hex("#3D424D"),
		Tile: ui.Hex("#23262D"), TileInk: ui.Hex("#E5E7EB"), BadgeFill: ui.Hex("#FF571F"), BadgeInk: ui.Hex("#FFFFFF"),
	},
	Bilibili: ReadingAccent{
		Ink: ui.Hex("#FF642E"), Tint: ui.Hex("#1D1F24"), Border: ui.Hex("#2C2F36"),
		Hover: ui.Hex("#252830"), HoverBorder: ui.Hex("#3D424D"),
		Tile: ui.Hex("#23262D"), TileInk: ui.Hex("#E5E7EB"), BadgeFill: ui.Hex("#FF571F"), BadgeInk: ui.Hex("#FFFFFF"),
	},
	canvas:  ui.Hex("#111215"),
	surface: ui.Hex("#181A1E"),
	sidebar: ui.Hex("#0D0E11"),
	field:   ui.Hex("#131519"),
	muted:   ui.Hex("#202329"),
	hover:   ui.Hex("#272B33"),
	active:  ui.Hex("#323741"),
	rowAlt:  ui.Hex("#1C1E24"),
	track:   ui.Hex("#262932"),
	thumb:   ui.Hex("#F3F4F6"),

	border:   ui.Hex("#2B2E36"),
	Hairline: ui.Hex("#22252C"),

	text:       ui.Hex("#F3F4F6"),
	textSoft:   ui.Hex("#F3F4F6"),
	textBody:   ui.Hex("#D1D5DB"),
	textMuted:  ui.Hex("#949BA8"),
	textFaint:  ui.Hex("#6B7280"),
	inputValue: ui.Hex("#F3F4F6"),

	brand:           ui.Hex("#FF571F"),
	brandHover:      ui.Hex("#FF6E3D"),
	brandPressed:    ui.Hex("#E04916"),
	onBrand:         ui.Hex("#FFFFFF"),
	onMark:          ui.Hex("#FFFFFF"),
	brandTint:       ui.Hex("#21242B"),
	brandTintStrong: ui.RGBA(255, 87, 31, 0.16),

	keyPrimary:        ui.Hex("#FF571F"),
	keyPrimaryHover:   ui.Hex("#FF6E3D"),
	keyPrimaryPressed: ui.Hex("#E04916"),
	onKeyPrimary:      ui.Hex("#FFFFFF"),
	chassisDark:       ui.Hex("#0D0E11"),
	chassisDarkInk:    ui.Hex("#F3F4F6"),
	chassisDarkMuted:  ui.Hex("#8B92A0"),
	chassisBorder:     ui.Hex("#22252C"),

	success:        ui.Hex("#34D399"),
	warning:        ui.Hex("#FBBF24"),
	danger:         ui.Hex("#F87171"),
	warningFill:    ui.Hex("#2A2113"),
	warningBorder:  ui.Hex("#5C4318"),
	warningHover:   ui.Hex("#332818"),
	warningPressed: ui.Hex("#3D301C"),

	skyTile:     ui.Hex("#22252D"),
	skyInk:      ui.Hex("#CBD5E1"),
	blueTile:    ui.Hex("#172554"),
	blueInk:     ui.Hex("#93C5FD"),
	violetTile:  ui.Hex("#2E1065"),
	violetInk:   ui.Hex("#C4B5FD"),
	amberTile:   ui.Hex("#2C2113"),
	amberInk:    ui.Hex("#FBBF24"),
	emeraldTile: ui.Hex("#112820"),
	emeraldInk:  ui.Hex("#34D399"),
	stoneTile:   ui.Hex("#22252D"),
	stoneInk:    ui.Hex("#CBD5E1"),

	readingInk: ui.Hex("#949BA8"),
	skeleton:   ui.Hex("#23262E"),
	tileEdge:   ui.Hex("#373B45"),

	sourceInk: ui.Hex("#F3F4F6"),
	particle:  ui.Hex("#6B7280"),
	Eyebrow:   ui.Hex("#8B92A0"),
	bodyInk:   ui.Hex("#E5E7EB"),
	footerInk: ui.Hex("#8B92A0"),

	BadgeStoneFill:   ui.Hex("#23262E"),
	BadgeStoneInk:    ui.Hex("#CBD5E1"),
	BadgeBlueFill:    ui.Hex("#182546"),
	BadgeBlueInk:     ui.Hex("#93C5FD"),
	BadgeVioletFill:  ui.Hex("#271A46"),
	BadgeVioletInk:   ui.Hex("#C4B5FD"),
	BadgeEmeraldFill: ui.Hex("#112820"),
	BadgeEmeraldInk:  ui.Hex("#34D399"),

	cardFoot: ui.Hex("#14161A"),
	cardLine: ui.Hex("#23262E"),
	chip:     ui.Hex("#1F2229"),
	chipInk:  ui.Hex("#D1D5DB"),

	PanelInk:     ui.Hex("#F3F4F6"),
	PanelNumber:  ui.Hex("#F3F4F6"),
	PanelFaint:   ui.Hex("#8B92A0"),
	PanelBody:    ui.Hex("#B8BFC9"),
	PanelLine:    ui.Hex("#23262E"),
	PanelField:   ui.Hex("#131519"),
	PanelBorder:  ui.Hex("#2B2E36"),
	PanelHover:   ui.Hex("#252830"),
	PanelPress:   ui.Hex("#30343E"),
	playHeat1:    ui.RGBA(255, 87, 31, 0.24),
	playHeat2:    ui.RGBA(255, 87, 31, 0.48),
	playHeat3:    ui.Hex("#FF7547"),
	playHeat4:    ui.Hex("#FF571F"),
	playBarEmpty: ui.Hex("#23262E"),
	playBar:      ui.Hex("#3E434F"),
	deepSeekTint: ui.Hex("#363B47"),
}

var (
	ColorCanvas   = LightPalette.canvas
	ColorSurface  = LightPalette.surface
	ColorField    = LightPalette.field
	ColorMuted    = LightPalette.muted
	ColorHover    = LightPalette.hover
	ColorActive   = LightPalette.active
	ColorRowAlt   = LightPalette.rowAlt
	ColorTrack    = LightPalette.track
	ColorThumb    = LightPalette.thumb
	ColorSidebar  = LightPalette.sidebar
	ColorBorder   = LightPalette.border
	ColorHairline = LightPalette.Hairline

	ColorText       = LightPalette.text
	ColorTextSoft   = LightPalette.textSoft
	ColorTextBody   = LightPalette.textBody
	ColorTextMuted  = LightPalette.textMuted
	ColorTextFaint  = LightPalette.textFaint
	ColorInputValue = LightPalette.inputValue

	ColorBrand           = LightPalette.brand
	ColorBrandHover      = LightPalette.brandHover
	ColorBrandPressed    = LightPalette.brandPressed
	ColorOnBrand         = LightPalette.onBrand
	ColorOnMark          = LightPalette.onMark
	ColorBrandTint       = LightPalette.brandTint
	ColorBrandTintStrong = LightPalette.brandTintStrong

	ColorKeyPrimary        = LightPalette.keyPrimary
	ColorKeyPrimaryHover   = LightPalette.keyPrimaryHover
	ColorKeyPrimaryPressed = LightPalette.keyPrimaryPressed
	ColorOnKeyPrimary      = LightPalette.onKeyPrimary
	ColorChassisDark       = LightPalette.chassisDark
	ColorChassisDarkInk    = LightPalette.chassisDarkInk
	ColorChassisDarkMuted  = LightPalette.chassisDarkMuted
	ColorChassisBorder     = LightPalette.chassisBorder

	ColorSuccess        = LightPalette.success
	ColorWarning        = LightPalette.warning
	ColorDanger         = LightPalette.danger
	ColorWarningFill    = LightPalette.warningFill
	ColorWarningBorder  = LightPalette.warningBorder
	ColorWarningHover   = LightPalette.warningHover
	ColorWarningPressed = LightPalette.warningPressed

	ColorSkyTile, ColorSkyInk         = LightPalette.skyTile, LightPalette.skyInk
	ColorBlueTile, ColorBlueInk       = LightPalette.blueTile, LightPalette.blueInk
	ColorVioletTile, ColorVioletInk   = LightPalette.violetTile, LightPalette.violetInk
	ColorAmberTile, ColorAmberInk     = LightPalette.amberTile, LightPalette.amberInk
	ColorEmeraldTile, ColorEmeraldInk = LightPalette.emeraldTile, LightPalette.emeraldInk
	ColorStoneTile, ColorStoneInk     = LightPalette.stoneTile, LightPalette.stoneInk

	ColorReadingInk = LightPalette.readingInk
	ColorSkeleton   = LightPalette.skeleton
	ColorTileEdge   = LightPalette.tileEdge

	ColorSourceInk = LightPalette.sourceInk
	ColorParticle  = LightPalette.particle
	ColorEyebrow   = LightPalette.Eyebrow
	ColorBodyInk   = LightPalette.bodyInk
	ColorFooterInk = LightPalette.footerInk
	ColorLoanword  = LightPalette.brand

	BadgeStoneFill, BadgeStoneInk     = LightPalette.BadgeStoneFill, LightPalette.BadgeStoneInk
	BadgeBlueFill, BadgeBlueInk       = LightPalette.BadgeBlueFill, LightPalette.BadgeBlueInk
	BadgeVioletFill, BadgeVioletInk   = LightPalette.BadgeVioletFill, LightPalette.BadgeVioletInk
	BadgeEmeraldFill, BadgeEmeraldInk = LightPalette.BadgeEmeraldFill, LightPalette.BadgeEmeraldInk

	ColorCardFoot = LightPalette.cardFoot
	ColorCardLine = LightPalette.cardLine
	ColorChip     = LightPalette.chip
	ColorChipInk  = LightPalette.chipInk

	PanelInk     = LightPalette.PanelInk
	PanelNumber  = LightPalette.PanelNumber
	PanelFaint   = LightPalette.PanelFaint
	PanelBody    = LightPalette.PanelBody
	PanelLine    = LightPalette.PanelLine
	PanelField   = LightPalette.PanelField
	PanelBorder  = LightPalette.PanelBorder
	PanelHover   = LightPalette.PanelHover
	PanelPress   = LightPalette.PanelPress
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

// ApplyDesign 为即将构建窗口的那一趟安装外观并确保内嵌字体已注册。
func ApplyDesign(dark bool) {
	EnsureFonts()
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

	ColorKeyPrimary = p.keyPrimary
	ColorKeyPrimaryHover = p.keyPrimaryHover
	ColorKeyPrimaryPressed = p.keyPrimaryPressed
	ColorOnKeyPrimary = p.onKeyPrimary
	ColorChassisDark = p.chassisDark
	ColorChassisDarkInk = p.chassisDarkInk
	ColorChassisDarkMuted = p.chassisDarkMuted
	ColorChassisBorder = p.chassisBorder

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
