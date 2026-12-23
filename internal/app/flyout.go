package app

import (
	"log/slog"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"boku/internal/presentation"
)

// menu 是托盘右键菜单：同时提供统一主窗口、托盘面板与高频快捷动作。
func (s *State) menu() *mygo.Menu {
	items := []*mygo.MenuItem{
		{Label: "打开主窗口", Click: func(*mygo.MenuItem, *mygo.Window) { s.openMainWindow() }},
		{Label: "打开面板", Click: func(*mygo.MenuItem, *mygo.Window) { s.Toggle() }},
	}
	if s.flashUI != nil {
		items = append(items, &mygo.MenuItem{Label: "记一条便签", Click: func(*mygo.MenuItem, *mygo.Window) { s.openFlashCapture() }})
	}
	if s.diaryUI != nil {
		items = append(items, &mygo.MenuItem{Label: "日记", Click: func(*mygo.MenuItem, *mygo.Window) { s.openDiary() }})
	}
	items = append(items, &mygo.MenuItem{Label: "设置…", Click: func(*mygo.MenuItem, *mygo.Window) { s.openSettings() }})
	// 就绪的更新在此赢得一行，位于设置与出口之间：菜单是应用被别的窗口挡住时唯一可达的地方。
	// 其它状态都不配一行——在短菜单里，一个永远无事可做的条目只是噪音。
	items = append(items, s.updateMenuItems()...)
	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{Label: "退出 " + appName, Click: func(*mygo.MenuItem, *mygo.Window) { s.quit() }},
	)
	return mygo.NewMenu(items)
}

const (
	trayMenuWidth       = 200
	trayMenuPad         = 6
	trayMenuRowHeight   = 32
	trayMenuRowGap      = 2
	trayMenuDividerH    = 9
	trayMenuBorderInset = 2
)

type trayMenuEntry struct {
	key     string
	label   string
	hint    string
	mark    *ui.SVG
	motion  presentation.IconMotion
	divider bool
	accent  bool
	danger  bool
	action  func()
}

func (s *State) trayMenuEntries() []trayMenuEntry {
	entries := []trayMenuEntry{
		{key: "main", label: "打开主窗口", mark: s.layoutMark, motion: presentation.IconMotionPop, action: s.openMainWindow},
		{key: "panel", label: "打开面板", mark: s.gaugeMark, motion: presentation.IconMotionPop, action: s.Toggle},
		{divider: true},
	}
	if s.flashUI != nil {
		entries = append(entries, trayMenuEntry{
			key: "flash", label: "记一条便签", mark: s.flashMark, motion: presentation.IconMotionTilt, action: s.openFlashCapture,
		})
	}
	if s.diaryUI != nil {
		entries = append(entries, trayMenuEntry{
			key: "diary", label: "日记", mark: s.diaryMark, motion: presentation.IconMotionTilt, action: s.openDiary,
		})
	}
	settingsHint := "Ctrl+,"
	if runtime.GOOS == "darwin" {
		settingsHint = "⌘,"
	}
	entries = append(entries, trayMenuEntry{
		key: "settings", label: "设置", hint: settingsHint, mark: s.settingsMark, motion: presentation.IconMotionGear, action: s.openSettings,
	})
	if s.updates != nil {
		if label, show := updateMenuLabel(s.updateState()); show {
			entries = append(entries, trayMenuEntry{
				key: "update", label: label, mark: s.refreshMark, motion: presentation.IconMotionSpin, accent: true, action: s.installUpdate,
			})
		}
	}
	entries = append(entries,
		trayMenuEntry{divider: true},
		trayMenuEntry{
			key: "quit", label: "退出 " + appName, mark: s.quitMark, motion: presentation.IconMotionNudgeRight, danger: true, action: s.quit,
		},
	)
	return entries
}

func trayMenuHeight(entries []trayMenuEntry) int {
	h := trayMenuPad*2 + trayMenuBorderInset
	for i, item := range entries {
		if i > 0 {
			h += trayMenuRowGap
		}
		if item.divider {
			h += trayMenuDividerH
		} else {
			h += trayMenuRowHeight
		}
	}
	return h
}

func (s *State) closeTrayMenu() {
	if s.trayMenu != nil {
		s.trayMenu.Close()
	}
}

// popUpMenu 在托盘图标右键时弹出 Boku 自绘硬件风格快捷菜单（含分层可动 kubai-icons 与快捷键提示），
// 与左键面板互斥，点击菜单外区域或选中任意动作后自动收起。
func (s *State) popUpMenu() {
	if s.panel != nil {
		s.panel.Close()
	}
	if s.trayMenu != nil {
		s.trayMenu.Close()
		return
	}
	if s.tray == nil {
		return
	}
	entries := s.trayMenuEntries()
	popover := s.quickWindowUsesPopover()
	menuWin := mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:      s.tray,
		Placement: quickWindowPlacement(runtime.GOOS, popover),
		Gap:       4,
		Width:     trayMenuWidth,
		Height:    trayMenuHeight(entries),
		Focusable: true,
		Shadow:    true,
		Popover:   popover,
		Content:   ui.View(s.trayMenuView),
	})
	s.trayMenu = menuWin
	menuWin.OnClosed(func() {
		if s.trayMenu == menuWin {
			s.trayMenu = nil
		}
	})
}

func (s *State) trayMenuView(c *ui.Context) {
	s.useDesign(c)
	c.Root().Background(ui.Transparent)
	entries := s.trayMenuEntries()

	card := ui.Column(c).
		Fill().
		Background(presentation.ColorSurface).
		Padding(float32(trayMenuPad)).
		Gap(float32(trayMenuRowGap))
	switch {
	case c.Vibrancy():
	case runtime.GOOS == "windows":
	case runtime.GOOS == "darwin":
		card.Radius(float32(8)).Clip()
	default:
		card.Radius(float32(8)).Border(1, presentation.ColorBorder).Clip()
	}

	card.Children(func() {
		for idx, item := range entries {
			if item.divider {
				ui.Box(c).FillWidth().Height(float32(trayMenuDividerH)).Padding(float32(4), float32(6)).Children(func() {
					ui.Box(c).FillWidth().Height(1).Background(presentation.ColorHairline)
				})
				continue
			}
			entry := item
			c.Key("tray-menu-" + entry.key + "-" + string(rune('0'+idx)))
			row := ui.ButtonBase(c).
				Label(entry.label).
				FillWidth().
				Height(float32(trayMenuRowHeight)).
				Padding(0, float32(10)).
				Radius(float32(5)).
				Background(ui.Transparent).
				Transition(presentation.HoverTransition).
				AlignItems(ui.Center).
				Justify(ui.Start).
				Gap(float32(9)).
				Cursor(ui.CursorPointer)
			hovered := row.Hovered() || row.Focused()
			ink := presentation.ColorText
			iconInk := presentation.ColorTextMuted
			if entry.accent {
				ink = presentation.ColorBrand
				iconInk = presentation.ColorBrand
			}
			switch {
			case entry.danger && row.Pressed():
				row = row.Background(presentation.ColorDanger.Alpha(0.18))
				ink = presentation.ColorDanger
				iconInk = presentation.ColorDanger
			case entry.danger && hovered:
				row = row.Background(presentation.ColorDanger.Alpha(0.10))
				ink = presentation.ColorDanger
				iconInk = presentation.ColorDanger
			case row.Pressed():
				row = row.Background(presentation.ColorActive)
				iconInk = presentation.ColorText
			case hovered:
				row = row.Background(presentation.ColorHover)
				if !entry.accent {
					iconInk = presentation.ColorText
				}
			}
			row.Children(func() {
				if entry.mark != nil {
					presentation.AnimatedIcon(c, entry.mark, float32(15), iconInk, hovered, entry.motion)
				}
				ui.Text(c, entry.label).
					FontSize(float32(12.5)).
					FontWeight(500).
					TextColor(ink).
					SingleLine().
					Grow(1).
					MinWidth(0)
				if entry.accent {
					presentation.InstrumentDot(c, presentation.ColorBrand)
				} else if entry.hint != "" {
					ui.Text(c, entry.hint).
						FontSize(float32(10.5)).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.ColorTextFaint).
						SingleLine().
						Shrink(0)
				}
			})
			if row.Clicked() {
				s.closeTrayMenu()
				if entry.action != nil {
					entry.action()
				}
			}
		}
	})
}

// Toggle 在托盘图标旁打开快捷窗口，若已打开则关闭。它是托盘点击、菜单项和全局快捷键调用的入口，
// 因此必须立刻返回，且绝不等待任何东西。
func (s *State) Toggle() {
	if s.panel != nil {
		s.panel.Close()
		return
	}
	s.Open()
}

// Activate 在二次启动或 macOS 重新激活时响应：主窗口已打开时前置主窗口，否则呼出托盘悬浮窗。
func (s *State) Activate() {
	if s.mainWindow != nil {
		s.mainWindow.Show()
		s.mainWindow.Focus()
		return
	}
	if s.tray == nil {
		return
	}
	if s.panel != nil {
		s.panel.Focus()
		return
	}
	s.Open()
}

// quickWindowUsesPopover 报告快捷窗口能否就是系统 popover。自动外观下可以：
// 其材质跟随桌面，因而与 Boku 的页面相配。固定深色外观只有注入深色材质时才能用；
// 固定浅色则绘制应用自己的卡片，因为深色桌面上的原生 popover 会在浅色页面背后变深。
func (s *State) quickWindowUsesPopover() bool {
	switch s.appearance.Mode() {
	case AppearanceSystem:
		// 材质跟随桌面，页面亦然。
		return true
	case AppearanceDark:
		// 材质不跟随被强制的外观；注入的外观才是让原生 popover 在此可用的原因。
		return s.popoverAppearance != nil
	default:
		// 强制浅色保留应用卡片：平台桥接刻意只用于深色，
		// 而深色桌面上的原生 popover 会在浅色页面背后变深。
		return false
	}
}

// quickWindowPlacement 决定快捷窗口从托盘图标出发的位置。
// popover 把箭头对准图标中心；应用卡片在 macOS 上出于同样原因居中，其余情况保持既有末端对齐。
func quickWindowPlacement(goos string, popover bool) mygo.Placement {
	if goos == "darwin" && !popover {
		return mygo.PlacementTop
	}
	return mygo.PlacementTopEnd
}

// Open 在托盘图标旁显示一个新的快捷窗口。
//
// 每次打开都重新创建窗口，而不是隐藏复用：flyout 在创建时贴靠托盘，复用会停在它首次显示的位置。
func (s *State) Open() {
	s.closeTrayMenu()
	popover := s.quickWindowUsesPopover()
	panel := mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:      s.tray,
		Placement: quickWindowPlacement(runtime.GOOS, popover),
		Gap:       4,
		Width:     panelWidth,
		Height:    s.quickWindowHeight(),
		// Focusable：点击外部会关闭它，如系统菜单那样。
		Focusable: true,
		Shadow:    true,
		// Popover：macOS 上是 NSPopover，绘制材质、圆角和指向图标的箭头。
		// 自动外观下使用，注入深色材质时固定深色也使用；固定浅色则绘制应用卡片。
		// 其它平台忽略该选项，由视图自绘背景。
		Popover: popover,
		Content: ui.View(s.View),
	})
	s.panel = panel
	s.panelPopover = popover
	s.syncPopoverAppearance()
	panel.OnClosed(func() {
		if s.panel == panel {
			s.panel = nil
			s.panelPopover = false
			s.panelInjectedDark = false
		}
	})
	// 打开窗口正是刷新的时机，且每次托盘点击无论缓存如何都会再次请求：一次点击显示的数字应是此刻的数字，
	// 而非上次点击留下的。请求在主线程之外运行；视图从不自行启动工作，因为 MyGo 每帧会构建它多次。
	//
	// 动画服务可能已持有今日的磁盘缓存。在第一帧前把它的封面字节转成 UI 位图，
	// 使缓存支撑的打开不会在网络刷新仍在进行时闪现占位标记。这是表现线程的图像解码，不是 I/O。
	s.cacheAnimeCovers()
	s.CachePlaytimeCovers()
	// 被关注 UP 的块可能已持有上次刷新的行，其头像也可能已抓取。在第一帧前把它们转成位图并为它们定好 flyout 尺寸，
	// 使打开时不会显示稍后才解析出来的占位符。
	s.cacheBilibiliAvatars()
	s.fitQuickWindow()
	s.refreshAsync(true)
}

// quickWindowHeight 根据开关状态在半个屏幕高度上限内确定 flyout 尺寸。回退值让无屏幕的测试保持确定性。
func (s *State) quickWindowHeight() int {
	work := s.screenNear(s.cursorPoint())
	return quickWindowHeightForContent(s.translationUI.ImageTaskCount(), s.readingBlocksOn(), work.Height)
}

// readingBlocksOn 报告用户阅读的块——今日动画更新或被关注的 UP——是否开启。
// 任一开启都会让 flyout 以工作区的 quickEnabledHeightShare 高度打开，足以无需滚动地显示，又不占满屏幕。
func (s *State) readingBlocksOn() bool {
	if s.quickWindowLayout.Visible("anime") && s.animeService != nil && s.animeService.Enabled() && s.animeService.Username() != "" {
		return true
	}
	return s.quickWindowLayout.Visible("bilibili") && s.bilibiliService != nil && s.bilibiliService.Enabled() && len(s.bilibiliService.UIDs()) > 0
}

// quickWindowHeightForTasks 是仅按图片任务定尺寸的规则。让它独立于桌面，
// 使半屏保证无需真实托盘或显示器即可测试。
func quickWindowHeightForTasks(tasks, workHeight int) int {
	return quickWindowHeightForContent(tasks, false, workHeight)
}

// quickWindowHeightForContent 是完整定尺寸规则：
//
//   - 有阅读块开启：工作区的 30%，在面板下方显示几行；
//   - 否则：基础高度，每个图片任务一行；
//
// 并且绝不超工作区的一半。
//
// 高度仅由设置和任务数决定——绝不来自测量内容。测量是此前的尝试，它以唯一要紧的方式出错：
// 它读取的盒子跟随滚动偏移，拖动滚动条会在用户指针下改变窗口大小。
//
// 代价是：阅读块开启而内容很少时，flyout 可能比其行更高。这是用户看到后选择的权衡：
// 可预测的高度胜过变动的高度。
func quickWindowHeightForContent(tasks int, readingBlocks bool, workHeight int) int {
	maxHeight := workHeight / 2
	if maxHeight <= 0 {
		maxHeight = panelHeight
	}
	wanted := panelHeight + max(tasks, 0)*quickTaskRowHeight
	if readingBlocks {
		// 该占比是下限而非目标：在较矮的屏幕上 30% 可能低于基础高度，
		// 阅读块绝不能使 flyout 比没有它时更小。
		wanted = max(wanted, int(float64(workHeight)*quickEnabledHeightShare))
	}
	return clampInt(wanted, min(panelHeight, maxHeight), maxHeight)
}

// fitQuickWindow 在任务添加、完成、重试或移除后，或在块开关后应用高度规则。
// SetSize 是 MyGo 的 flyout API，它会同时把窗口重新贴靠到托盘锚点。
func (s *State) fitQuickWindow() {
	if s.panel != nil {
		s.panel.SetSize(panelWidth, s.quickWindowHeight())
	}
}

// View 绘制快捷窗口的一帧：面板、其下的剪贴板行和页脚。它自身没有标题栏——
// flyout 从托盘图标悬挂，打开它的窗口才为应用命名——因此内容从窗口顶部开始。
//
// 窗口按应用自己的设计（design.go）绘制，而非框架默认主题：面板读作页面的第一个区块，它正是如此。
func (s *State) View(c *ui.Context) {
	s.useDesign(c)
	c.Root().Background(ui.Transparent)
	// 帧也是察觉就绪更新的地方，走与更新服务自身变更报告相同的判断（见 refreshReadyUpdate）：
	// 通知每版本只显示一次，因此两者中先看到的一方处理后，另一方无事可做。
	s.refreshReadyUpdate()
	box := ui.Column(c).Fill().Background(presentation.ColorCanvas)
	switch {
	case c.Vibrancy():
		// macOS 原生 popover 已提供外轮廓与圆角，内部用温润哑光陶瓷底面衬托白卡。
	case runtime.GOOS == "windows":
	case runtime.GOOS == "darwin":
		box.Radius(presentation.RadiusCard).Clip()
	default:
		box.Radius(presentation.RadiusCard).Border(1, presentation.ColorBorder).Clip()
	}
	box.Children(func() {
		body := ui.Scroll(c).FillWidth().Grow(1)
		body.Children(func() {
			ui.Column(c).FillWidth().Padding(float32(10)).Gap(float32(8)).Children(func() {
				s.quickLayoutBlocks(c)
				s.translationUI.QuickView(c)
			})
		})
		presentation.Hairline(c)
		s.flyoutFooter(c)
	})
}

// flyoutFooter 绘制悬浮窗底部的紧凑功能条（移除顶部冗余品牌栏，把空间完整留给内容卡片）：
// 左侧「打开主窗口」，右侧集中放置刷新 / 二维码 / 截图翻译 / 退出等高频动作。
func (s *State) flyoutFooter(c *ui.Context) {
	ui.Row(c).
		FillWidth().
		Shrink(0).
		Background(presentation.ColorSidebar).
		Padding(float32(6), float32(10), float32(6), float32(10)).
		AlignItems(ui.Center).
		Children(func() {
			openBtn := ui.ButtonBase(c).
				Label("打开主窗口").
				Tooltip("打开主窗口 · "+s.versionLine()).
				Radius(float32(5)).
				Padding(float32(4), float32(7)).
				Transition(presentation.HoverTransition).
				AlignItems(ui.Center).
				Gap(float32(6)).
				Cursor(ui.CursorPointer)
			ink := presentation.ColorTextMuted
			switch {
			case openBtn.Pressed():
				openBtn = openBtn.Background(presentation.ColorActive)
				ink = presentation.ColorText
			case openBtn.Hovered() || openBtn.Focused():
				openBtn = openBtn.Background(presentation.ColorHover)
				ink = presentation.ColorText
			}
			openBtn.Children(func() {
				presentation.AnimatedIcon(c, s.layoutMark, float32(13), ink, openBtn.Hovered() || openBtn.Focused(), presentation.IconMotionPop)
				ui.Text(c, "打开主窗口").FontSize(float32(12)).FontWeight(500).TextColor(ink).SingleLine()
			})
			if openBtn.Clicked() {
				slog.Info("main window button clicked", "event", "main_window_opened", "source", "quick_window")
				s.openMainWindow()
			}
			ui.Spacer(c)
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(2)).Children(func() {
				if button := presentation.QuietRefreshButton(c, s.refreshMark, s.anyRefreshing()); button.Clicked() && !s.anyRefreshing() {
					s.refreshAllManual()
				}
				if s.translationUI.HasScreenshot() {
					if button := presentation.QuietIconButtonWithMotion(c, s.qrMark, "识别二维码", presentation.IconMotionPop); button.Clicked() {
						slog.Info("QR recognition button clicked", "event", "qr_recognition_requested", "source", "quick_window")
						s.translationUI.StartQRRecognition()
					}
					if button := presentation.QuietIconButtonWithMotion(c, s.screenshotMark, "截图翻译", presentation.IconMotionPop); button.Clicked() {
						slog.Info("screenshot translation button clicked", "event", "screenshot_translation_requested", "source", "quick_window")
						s.translationUI.StartScreenshotTranslation()
					}
				}
				if button := presentation.QuietIconButtonWithMotion(c, s.quitMark, "退出", presentation.IconMotionNudgeRight); button.Clicked() {
					slog.Info("quit button clicked", "event", "quit_requested", "source", "quick_window")
					s.quit()
				}
			})
		})
}

// versionLine 是关于页与复制版本信息显示的内容。
func (s *State) versionLine() string {
	version := strings.TrimSpace(s.version)
	if version == "" {
		version = "dev"
	}
	return appName + " " + version
}
