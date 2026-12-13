package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"boku/internal/app/assets"
)

// appIcons holds all parsed SVG marks shared across the tray flyout,
// main window, and feature UI subpackages.
type appIcons struct {
	deepseekMark     *ui.SVG
	codexMark        *ui.SVG
	grokMark         *ui.SVG
	gaugeMark        *ui.SVG
	tvMark           *ui.SVG
	bilibiliMark     *ui.SVG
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
}

func loadAppIcons() (appIcons, error) {
	var icons appIcons
	specs := []struct {
		name string
		raw  func() []byte
		dst  **ui.SVG
	}{
		{"DeepSeek", assets.DeepSeek, &icons.deepseekMark},
		{"placeholder", assets.Gauge, &icons.gaugeMark},
		{"Codex", assets.Codex, &icons.codexMark},
		{"Grok", assets.Grok, &icons.grokMark},
		{"TV", assets.TV, &icons.tvMark},
		{"Bilibili", assets.TVBilibili, &icons.bilibiliMark},
		{"chevron-right", assets.ChevronRight, &icons.chevronRightMark},
		{"clipboard", assets.Clipboard, &icons.clipboardMark},
		{"refresh", assets.Refresh, &icons.refreshMark},
		{"history text", assets.HistoryText, &icons.historyText},
		{"history image", assets.HistoryImage, &icons.historyImage},
		{"history link", assets.HistoryLink, &icons.historyLink},
		{"history code", assets.HistoryCode, &icons.historyCode},
		{"settings", assets.Settings, &icons.settingsMark},
		{"diary", assets.Diary, &icons.diaryMark},
		{"flash", assets.Lightbulb, &icons.flashMark},
		{"quit", assets.Quit, &icons.quitMark},
		{"screenshot", assets.Screenshot, &icons.screenshotMark},
		{"QR", assets.QR, &icons.qrMark},
		{"copy", assets.Copy, &icons.copyMark},
		{"pin", assets.Pin, &icons.pinMark},
		{"close", assets.Close, &icons.closeMark},
		{"command", assets.Command, &icons.commandMark},
		{"return", assets.Return, &icons.returnMark},
		{"translation", assets.Translate, &icons.translationMark},
		{"live translation", assets.Live, &icons.liveMark},
		{"key", assets.Key, &icons.keyMark},
		{"info", assets.Info, &icons.infoMark},
		{"layout", assets.Layout, &icons.layoutMark},
		{"sliders", assets.Sliders, &icons.slidersMark},
		{"eye", assets.Eye, &icons.eyeMark},
		{"hidden eye", assets.EyeOff, &icons.eyeOffMark},
		{"drag", assets.Grip, &icons.gripMark},
		{"playtime", assets.Steam, &icons.steamMark},
		{"DualSense", assets.DualSense, &icons.dualSenseMark},
		{"Switch Pro", assets.SwitchPro, &icons.switchProMark},
		{"Xbox", assets.Xbox, &icons.xboxMark},
	}
	for _, spec := range specs {
		svg, err := ui.ParseSVG(spec.raw())
		if err != nil {
			return appIcons{}, fmt.Errorf("app: parse the %s mark: %w", spec.name, err)
		}
		*spec.dst = svg
	}
	return icons, nil
}
