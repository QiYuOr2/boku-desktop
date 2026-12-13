package app

import (
	"context"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	diaryui "boku/internal/diary/ui"
	"boku/internal/presentation"
)

const (
	mainWindowWidth     = 1040
	mainWindowHeight    = 700
	mainWindowMinWidth  = 820
	mainWindowMinHeight = 540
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
	s.mainPage = next
	if !activeWindow || prev != next {
		s.onEnterMainPage(next)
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
		s.credentialUI.LoadCredentials()
		if s.diaryUI != nil {
			s.diaryUI.ReloadSyncSettings()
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
		if kind == sectionDiary && s.diaryUI != nil {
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
			ui.Column(c).Fill().Grow(1).Background(presentation.ColorCanvas).Children(func() {
				s.activeMainPageView(c)
			})
		})
		s.updateCheckDialogView(c)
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

// diaryWithTitleBar 在 Windows 自绘标题栏模式下，于日记双栏顶部拼接一条 38px 拖拽条：
// 左侧 296px 延续日记侧栏底色与分隔线，右侧延续纸面底色并放置窗口控制按钮，不遮挡内容。
func (s *State) diaryWithTitleBar(c *ui.Context) {
	sidebarBg, paperBg, ruleColor := diaryui.TitleBarColors(s.dark)
	ui.Column(c).Fill().Background(paperBg).Children(func() {
		ui.Row(c).FillWidth().Height(float32(38)).Shrink(0).AlignItems(ui.Stretch).DragWindow().Children(func() {
			ui.Box(c).
				Width(float32(296)).
				FillHeight().
				Shrink(0).
				Background(sidebarBg).
				BorderWidth(0, 1, 0, 0).
				BorderColor(ruleColor)
			ui.Row(c).
				Grow(1).
				FillHeight().
				Background(paperBg).
				Padding(0, float32(16)).
				AlignItems(ui.Center).
				Children(func() {
					ui.Spacer(c)
					s.windowCaptionControls(c, false)
				})
		})
		ui.Column(c).FillWidth().Grow(1).Children(func() {
			s.diaryUI.PageView(c)
		})
	})
}

// flashWithTitleBar 在 Windows 自绘标题栏模式下，为便签页提供与看板/设置一致的 54px 顶栏。
func (s *State) flashWithTitleBar(c *ui.Context) {
	ui.Column(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		ui.Row(c).
			FillWidth().
			Height(float32(54)).
			Shrink(0).
			Background(presentation.ColorSidebar).
			BorderWidth(0, 0, 1, 0).
			BorderColor(presentation.ColorBorder).
			Padding(0, float32(16), 0, presentation.PageEdge).
			AlignItems(ui.Center).
			DragWindow().
			Children(func() {
				ui.Text(c, "便签").
					FontSize(float32(16)).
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
