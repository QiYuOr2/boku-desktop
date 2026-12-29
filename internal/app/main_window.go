package app

import (
	"context"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"boku/internal/presentation"
)

const (
	mainWindowWidth     = 1080
	mainWindowHeight    = 720
	mainWindowMinWidth  = 860
	mainWindowMinHeight = 560
)

// openMainWindow 打开统一主窗口并落到默认页（看板，若未开放则回退首个可用页）。
func (s *State) openMainWindow() {
	page := s.mainPage
	if page == "" || !s.pageAvailable(page) {
		page = s.defaultMainPage()
	}
	s.openMainPage(page)
}

func (s *State) defaultMainPage() presentation.PageTarget {
	return presentation.PageDashboard
}

func (s *State) pageAvailable(page presentation.PageTarget) bool {
	switch page {
	case presentation.PageDashboard, presentation.PageSettings:
		return true
	case presentation.PageDiary:
		return s.diaryUI != nil
	case presentation.PageFlash:
		return s.flashUI != nil
	case presentation.PageTools:
		return s.hasToolsPage()
	default:
		return false
	}
}

func (s *State) hasToolsPage() bool {
	return s.clipboard != nil ||
		(s.translationUI != nil && (s.translationUI.HasTranslationHistory() || s.translationUI.HasQRHistory()))
}

// ReloadToolsHistory 刷新翻译历史与二维码记录的视图缓存。
func (s *State) ReloadToolsHistory() {
	if s.translationUI == nil {
		return
	}
	s.translationUI.ReloadTranslationHistory()
	s.translationUI.ReloadQRHistory()
}

// openMainPage 懒创建或前置统一主窗口，并切换到指定一级页面（同时关闭悬浮窗避免遮挡）。
func (s *State) openMainPage(page presentation.PageTarget) {
	if !s.pageAvailable(page) {
		page = s.defaultMainPage()
	}
	if s.panel != nil {
		s.panel.Close()
	}

	windowExisted := s.mainWindow != nil
	s.transitionMainPage(page, windowExisted)

	if !windowExisted {
		s.syncActivationPolicy()
		opts := mygo.WindowOptions{
			Title:     appName,
			Width:     mainWindowWidth,
			Height:    mainWindowHeight,
			MinWidth:  mainWindowMinWidth,
			MinHeight: mainWindowMinHeight,
			Content:   ui.View(s.mainWindowView),
		}
		if s.usesCustomTitleBar() {
			opts.TitleBarStyle = mygo.TitleBarHidden
			opts.HideWindowButtons = true
		}
		window := mygo.NewWindow(opts)
		s.mainWindow = window
		s.syncActivationPolicy()
		window.OnFocus(func() {
			s.onMainWindowFocus()
		})
		window.OnClose(func(*mygo.CloseEvent) {
			s.onLeaveMainPage(s.mainPage)
		})
		window.OnClosed(func() {
			if s.mainWindow == window {
				s.mainWindow = nil
				s.syncActivationPolicy()
			}
		})
	}
	s.mainWindow.Show()
	s.mainWindow.Focus()
	s.mainWindow.Update(func() {})
}

// selectMainPage 在主窗口已打开状态下响应左侧 Rail 的页面切换。
func (s *State) selectMainPage(page presentation.PageTarget) {
	if !s.pageAvailable(page) || page == s.mainPage {
		return
	}
	s.transitionMainPage(page, true)
	s.Refresh()
}

// transitionMainPage 执行纯状态层的路由切换与进入/离开生命周期，供主窗口与单测共享。
func (s *State) transitionMainPage(next presentation.PageTarget, activeWindow bool) {
	if !s.pageAvailable(next) {
		next = s.defaultMainPage()
	}
	prev := s.mainPage
	if activeWindow && prev != "" && prev != next {
		s.onLeaveMainPage(prev)
	}
	if prev != "" && prev != next {
		if mainPageOrder(next) < mainPageOrder(prev) {
			s.mainPageDir = -1
		} else {
			s.mainPageDir = 1
		}
	}
	s.mainPage = next
	if !activeWindow || prev != next {
		s.onEnterMainPage(next)
	}
}

func mainPageOrder(page presentation.PageTarget) int {
	switch page {
	case presentation.PageDashboard:
		return 0
	case presentation.PageDiary:
		return 1
	case presentation.PageFlash:
		return 2
	case presentation.PageTools:
		return 3
	case presentation.PageSettings:
		return 4
	default:
		return 0
	}
}

func (s *State) onEnterMainPage(page presentation.PageTarget) {
	switch page {
	case presentation.PageDashboard:
		s.cacheAnimeCovers()
		s.CachePlaytimeCovers()
		s.cacheBilibiliAvatars()
		if s.clipboard != nil && !s.clipboard.PolledRecently() {
			s.clipboard.Open(context.Background())
		}
		s.refreshAsync(false)
	case presentation.PageDiary:
		if s.diaryUI != nil {
			s.diaryUI.OnEnter()
		}
	case presentation.PageFlash:
		if s.flashUI != nil {
			s.flashUI.OnEnter()
		}
	case presentation.PageTools:
		if s.clipboard != nil && !s.clipboard.PolledRecently() {
			s.clipboard.Open(context.Background())
		}
		s.ReloadToolsHistory()
	case presentation.PageSettings:
		s.RefreshSelectionAccess()
		s.RefreshAutostart()
		s.cacheBilibiliAvatars()
		s.credentialUI.LoadCredentials()
		if s.diaryUI != nil {
			s.diaryUI.ReloadSyncSettings()
		}
		if s.tokensciUI != nil {
			s.tokensciUI.ReloadSettings()
		}
	}
}

func (s *State) onLeaveMainPage(page presentation.PageTarget) {
	switch page {
	case presentation.PageDashboard:
		s.dashboardEditing = false
		s.dashboardDraggingID = ""
	case presentation.PageDiary:
		if s.diaryUI != nil {
			s.diaryUI.OnLeave()
		}
	case presentation.PageFlash:
		if s.flashUI != nil {
			s.flashUI.OnLeave()
		}
	case presentation.PageTools:
		if s.translationUI != nil {
			s.translationUI.OnLeaveTools()
		}
	case presentation.PageSettings:
		s.settingsAiming = false
		s.settingsWaitLayout = false
		s.settingsInstant = false
	}
}

func (s *State) onMainWindowFocus() {
	switch s.mainPage {
	case presentation.PageDiary:
		if s.diaryUI != nil {
			s.diaryUI.OnFocus()
		}
	case presentation.PageSettings:
		s.RefreshSelectionAccess()
		s.RefreshAutostart()
		if s.diaryUI != nil {
			s.diaryUI.ReloadSyncSettings()
		}
	case presentation.PageDashboard:
		s.refreshAsync(false)
	case presentation.PageTools:
		s.ReloadToolsHistory()
	}
}

func (s *State) openSettingsSectionByName(name string) {
	s.openMainPage(presentation.PageSettings)
	if kind, ok := settingsSectionFromName(name); ok {
		if (kind == sectionDiary || kind == sectionCloudSync) && s.diaryUI != nil {
			s.diaryUI.ReloadSyncSettings()
		}
		s.settingsInstant = true
		s.openSettingsSection(kind)
	}
}

func settingsSectionFromName(name string) (settingsSectionKind, bool) {
	switch name {
	case "apikey", "api_key", "credentials":
		return sectionAPIKey, true
	case "sync", "cloud_sync", "cloudsync":
		return sectionCloudSync, true
	case "translate":
		return sectionTranslate, true
	case "live":
		return sectionLive, true
	case "clipboard":
		return sectionClipboard, true
	case "diary":
		return sectionDiary, true
	case "flash":
		return sectionFlash, true
	case "tokensci", "tokens":
		return sectionTokensCI, true
	case "anime":
		return sectionAnime, true
	case "bilibili":
		return sectionBilibili, true
	case "layout", "quick_layout":
		return sectionQuickLayout, true
	case "general":
		return sectionGeneral, true
	case "about":
		return sectionAbout, true
	default:
		return 0, false
	}
}

// mainWindowView 是统一主窗口唯一的 c.Root() 宿主：左侧 56px 窄图标 Rail，右侧当前激活页。
func (s *State) mainWindowView(c *ui.Context) {
	s.useDesign(c)
	c.OnShortcut(ui.Cmd, ui.KeyComma, func() {
		s.selectMainPage(presentation.PageSettings)
	})
	if ui.Cmd != ui.Ctrl {
		c.OnShortcut(ui.Ctrl, ui.KeyComma, func() {
			s.selectMainPage(presentation.PageSettings)
		})
	}

	c.Root().Background(presentation.ColorCanvas).Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			primary, bottom := s.mainRailItems()
			var brand *ui.Bitmap
			if s.usesCustomTitleBar() {
				brand = s.brandBitmap
			}
			presentation.AppRailWithBrand(c, s.mainPage, brand, s.usesCustomTitleBar(), primary, bottom, s.selectMainPage)
			ui.Box(c).Fill().Grow(1).Clip().Background(presentation.ColorCanvas).Children(func() {
				pageKey := s.mainPage
				if pageKey == "" {
					pageKey = s.defaultMainPage()
				}
				ui.Column(c).
					Key("main-page-" + string(pageKey)).
					Fill().
					Background(presentation.ColorCanvas).
					Transition(presentation.DirectionalPageTransition(s.mainPageDir, true)).
					Children(func() {
						s.activeMainPageView(c)
					})
			})
		})
	})
}

func (s *State) mainRailItems() (primary []presentation.RailItem, bottom []presentation.RailItem) {
	primary = append(primary, presentation.RailItem{
		Target: presentation.PageDashboard,
		Label:  "看板",
		Mark:   s.layoutMark,
	})
	if s.diaryUI != nil {
		primary = append(primary, presentation.RailItem{
			Target: presentation.PageDiary,
			Label:  "日记",
			Mark:   s.diaryMark,
		})
	}
	if s.flashUI != nil {
		primary = append(primary, presentation.RailItem{
			Target: presentation.PageFlash,
			Label:  "便签",
			Mark:   s.flashMark,
		})
	}
	if s.hasToolsPage() {
		primary = append(primary, presentation.RailItem{
			Target: presentation.PageTools,
			Label:  "工具",
			Mark:   s.clipboardMark,
		})
	}
	bottom = append(bottom, presentation.RailItem{
		Target: presentation.PageSettings,
		Label:  "设置",
		Mark:   s.settingsMark,
	})
	return primary, bottom
}

func (s *State) usesCustomTitleBar() bool {
	if s.customTitleBarOverride != nil {
		return *s.customTitleBarOverride
	}
	return runtime.GOOS == "windows"
}

func (s *State) windowCaptionControls(c *ui.Context, withDivider bool) {
	if !s.usesCustomTitleBar() {
		return
	}
	maximized := s.mainWindow != nil && s.mainWindow.IsMaximized()
	presentation.WindowCaptionControls(c, presentation.WindowCaptionIcons{
		Minimize: s.windowMinMark,
		Maximize: s.windowMaxMark,
		Restore:  s.windowResMark,
		Close:    s.windowCloseMark,
	}, presentation.WindowCaptionActions{
		Maximized: maximized,
		OnMinimize: func() {
			if s.mainWindow != nil {
				s.mainWindow.Minimize()
			}
		},
		OnToggleMaximize: func() {
			if s.mainWindow != nil {
				s.mainWindow.ToggleMaximize()
			}
		},
		OnClose: func() {
			if s.mainWindow != nil {
				s.mainWindow.Close()
			}
		},
	}, withDivider)
}

func (s *State) activeMainPageView(c *ui.Context) {
	switch s.mainPage {
	case presentation.PageDiary:
		if s.diaryUI != nil {
			if s.usesCustomTitleBar() {
				s.diaryWithTitleBar(c)
				return
			}
			s.diaryUI.PageView(c)
			return
		}
	case presentation.PageFlash:
		if s.flashUI != nil {
			if s.usesCustomTitleBar() {
				s.flashWithTitleBar(c)
				return
			}
			s.flashUI.PageView(c)
			return
		}
	case presentation.PageTools:
		s.toolsPageView(c)
		return
	case presentation.PageSettings:
		s.settingsPageView(c)
		return
	}
	s.dashboardPageView(c)
}

// diaryWithTitleBar 在 Windows 自绘标题栏模式下渲染日记双栏：
// 左侧边栏直接顶齐窗口顶部，窗口控制按钮仅落在右侧栏顶部紧凑拖拽区。
func (s *State) diaryWithTitleBar(c *ui.Context) {
	s.diaryUI.PageViewWithCaption(c, func(c *ui.Context) {
		s.windowCaptionControls(c, false)
	})
}

// flashWithTitleBar 在 Windows 自绘标题栏模式下，为便签页提供与看板/设置一致的 48px 仪器顶栏。
func (s *State) flashWithTitleBar(c *ui.Context) {
	ui.Column(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		ui.Row(c).
			FillWidth().
			Height(float32(48)).
			Shrink(0).
			Background(presentation.ColorSidebar).
			BorderWidth(0, 0, 1, 0).
			BorderColor(presentation.ColorBorder).
			Padding(0, float32(14), 0, presentation.PageEdge).
			AlignItems(ui.Center).
			Gap(float32(10)).
			DragWindow().
			Children(func() {
				presentation.IndexTag(c, "03")
				ui.Text(c, "便签").
					FontSize(float32(15)).
					FontWeight(600).
					TextColor(presentation.ColorText).
					SingleLine().
					Shrink(0)
				ui.Spacer(c)
				s.windowCaptionControls(c, false)
			})
		ui.Column(c).FillWidth().Grow(1).Children(func() {
			s.flashUI.PageView(c)
		})
	})
}
