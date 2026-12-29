package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"boku/internal/app/assets"
	"boku/internal/presentation"
)

// appIcons holds all parsed SVG marks shared across the tray flyout,
// main window, and feature UI subpackages.
type appIcons struct {
	deepseekMark     *ui.SVG
	codexMark        *ui.SVG
	antigravityMark  *ui.SVG
	smartEnergyMark  *ui.SVG
	cloudMark        *ui.SVG
	grokMark         *ui.SVG
	githubMark       *ui.SVG
	gaugeMark        *ui.SVG
	tvMark           *ui.SVG
	bilibiliMark     *ui.SVG
	tokensciMark     *ui.SVG
	chevronRightMark *ui.SVG
	clipboardMark    *ui.SVG
	refreshMark      *ui.SVG
	historyText      *ui.SVG
	historyImage     *ui.SVG
	historyLink      *ui.SVG
	historyCode      *ui.SVG
	settingsMark     *ui.SVG
	quitMark         *ui.SVG
	diaryMark        *ui.SVG
	flashMark        *ui.SVG
	screenshotMark   *ui.SVG
	qrMark           *ui.SVG
	qrWiFiMark       *ui.SVG
	qrShieldMark     *ui.SVG
	qrMailMark       *ui.SVG
	qrPhoneMark      *ui.SVG
	copyMark         *ui.SVG
	pinMark          *ui.SVG
	closeMark        *ui.SVG
	commandMark      *ui.SVG
	returnMark       *ui.SVG
	translationMark  *ui.SVG
	liveMark         *ui.SVG
	keyMark          *ui.SVG
	infoMark         *ui.SVG
	layoutMark       *ui.SVG
	slidersMark      *ui.SVG
	eyeMark          *ui.SVG
	eyeOffMark       *ui.SVG
	gripMark         *ui.SVG
	steamMark        *ui.SVG
	dualSenseMark    *ui.SVG
	switchProMark    *ui.SVG
	xboxMark         *ui.SVG
	windowMinMark    *ui.SVG
	windowMaxMark    *ui.SVG
	windowResMark    *ui.SVG
	windowCloseMark  *ui.SVG
	brandBitmap      *ui.Bitmap
}

func loadAppIcons() (appIcons, error) {
	var icons appIcons
	specs := []struct {
		name    string
		raw     func() []byte
		dst     **ui.SVG
		layered presentation.LayeredKind
	}{
		{"DeepSeek", assets.DeepSeek, &icons.deepseekMark, presentation.LayeredNone},
		{"placeholder", assets.Gauge, &icons.gaugeMark, presentation.LayeredNone},
		{"Codex", assets.Codex, &icons.codexMark, presentation.LayeredNone},
		{"Antigravity", assets.Antigravity, &icons.antigravityMark, presentation.LayeredNone},
		{"SmartEnergy", assets.SmartEnergy, &icons.smartEnergyMark, presentation.LayeredNone},
		{"Cloud", assets.Cloud, &icons.cloudMark, presentation.LayeredNone},
		{"Grok", assets.Grok, &icons.grokMark, presentation.LayeredNone},
		{"GitHub", assets.GitHub, &icons.githubMark, presentation.LayeredNone},
		{"TV", assets.TV, &icons.tvMark, presentation.LayeredNone},
		{"Bilibili", assets.TVBilibili, &icons.bilibiliMark, presentation.LayeredNone},
		{"TokensCI", assets.TokensCI, &icons.tokensciMark, presentation.LayeredNone},
		{"chevron-right", assets.ChevronRight, &icons.chevronRightMark, presentation.LayeredNone},
		{"clipboard", assets.Clipboard, &icons.clipboardMark, presentation.LayeredClipboard},
		{"refresh", assets.Refresh, &icons.refreshMark, presentation.LayeredNone},
		{"history text", assets.HistoryText, &icons.historyText, presentation.LayeredNone},
		{"history image", assets.HistoryImage, &icons.historyImage, presentation.LayeredNone},
		{"history link", assets.HistoryLink, &icons.historyLink, presentation.LayeredNone},
		{"history code", assets.HistoryCode, &icons.historyCode, presentation.LayeredNone},
		{"settings", assets.Settings, &icons.settingsMark, presentation.LayeredGear},
		{"diary", assets.Diary, &icons.diaryMark, presentation.LayeredBookFlip},
		{"flash", assets.Lightbulb, &icons.flashMark, presentation.LayeredStickyNote},
		{"quit", assets.Quit, &icons.quitMark, presentation.LayeredExitArrow},
		{"screenshot", assets.Screenshot, &icons.screenshotMark, presentation.LayeredCameraShutter},
		{"QR", assets.QR, &icons.qrMark, presentation.LayeredQRScan},
		{"QR wifi", assets.QRWiFi, &icons.qrWiFiMark, presentation.LayeredNone},
		{"QR shield", assets.QRShield, &icons.qrShieldMark, presentation.LayeredNone},
		{"QR mail", assets.QRMail, &icons.qrMailMark, presentation.LayeredNone},
		{"QR phone", assets.QRPhone, &icons.qrPhoneMark, presentation.LayeredNone},
		{"copy", assets.Copy, &icons.copyMark, presentation.LayeredCopySheets},
		{"pin", assets.Pin, &icons.pinMark, presentation.LayeredNone},
		{"close", assets.Close, &icons.closeMark, presentation.LayeredNone},
		{"command", assets.Command, &icons.commandMark, presentation.LayeredNone},
		{"return", assets.Return, &icons.returnMark, presentation.LayeredNone},
		{"translation", assets.Translate, &icons.translationMark, presentation.LayeredNone},
		{"live translation", assets.Live, &icons.liveMark, presentation.LayeredNone},
		{"key", assets.Key, &icons.keyMark, presentation.LayeredKeyTurn},
		{"info", assets.Info, &icons.infoMark, presentation.LayeredNone},
		{"layout", assets.Layout, &icons.layoutMark, presentation.LayeredGridBreathe},
		{"sliders", assets.Sliders, &icons.slidersMark, presentation.LayeredNone},
		{"eye", assets.Eye, &icons.eyeMark, presentation.LayeredNone},
		{"hidden eye", assets.EyeOff, &icons.eyeOffMark, presentation.LayeredNone},
		{"drag", assets.Grip, &icons.gripMark, presentation.LayeredNone},
		{"playtime", assets.Steam, &icons.steamMark, presentation.LayeredNone},
		{"DualSense", assets.DualSense, &icons.dualSenseMark, presentation.LayeredNone},
		{"Switch Pro", assets.SwitchPro, &icons.switchProMark, presentation.LayeredNone},
		{"Xbox", assets.Xbox, &icons.xboxMark, presentation.LayeredNone},
		{"window minimize", assets.WindowMinimize, &icons.windowMinMark, presentation.LayeredNone},
		{"window maximize", assets.WindowMaximize, &icons.windowMaxMark, presentation.LayeredNone},
		{"window restore", assets.WindowRestore, &icons.windowResMark, presentation.LayeredNone},
		{"window close", assets.WindowClose, &icons.windowCloseMark, presentation.LayeredNone},
	}
	for _, spec := range specs {
		raw := spec.raw()
		svg, err := ui.ParseSVG(raw)
		if err != nil {
			return appIcons{}, fmt.Errorf("app: parse the %s mark: %w", spec.name, err)
		}
		if spec.layered != presentation.LayeredNone {
			presentation.RegisterLayeredIcon(svg, raw, spec.layered)
		}
		*spec.dst = svg
	}
	if raw, err := assets.Icon(48); err == nil {
		if bmp, err := ui.DecodeBitmap(raw); err == nil {
			icons.brandBitmap = bmp
		}
	}
	return icons, nil
}
