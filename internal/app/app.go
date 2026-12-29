// Package app 是表现层：视图状态、MyGo 绘制的视图，以及展示它们的窗口。
//
// 它拥有托盘图标和 flyout，因为 MyGo 的回调和视图都在主线程上运行并共享同一份状态。
// 一切都在这条线程上创建和修改；State 的任何字段都不得从 goroutine 触碰，
// 后台工作的结果通过 Window.Update 交回。
//
// 面板本身不是这里的状态：用例持有它们，因此窗口关闭时完成的刷新不会丢失结果，
// 视图只读取已知内容，自身不做任何工作。
package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	animeui "boku/internal/anime/ui"
	"boku/internal/app/assets"
	bilibiliui "boku/internal/bilibili/ui"
	"boku/internal/clipboard"
	clipboardui "boku/internal/clipboard/ui"
	contractgithub "boku/internal/contract/githubactions"
	"boku/internal/credential"
	credentialui "boku/internal/credential/ui"
	"boku/internal/diary"
	diaryui "boku/internal/diary/ui"
	"boku/internal/domain"
	"boku/internal/flash"
	flashui "boku/internal/flash/ui"
	"boku/internal/live"
	liveui "boku/internal/live/ui"
	"boku/internal/panel"
	panelui "boku/internal/panel/ui"
	"boku/internal/platform/autostart"
	"boku/internal/playtime"
	playtimeui "boku/internal/playtime/ui"
	"boku/internal/preferences"
	preferencesui "boku/internal/preferences/ui"
	"boku/internal/presentation"
	tokensciui "boku/internal/tokensci/ui"
	"boku/internal/translate"
	translateui "boku/internal/translate/ui"
	updateui "boku/internal/update/ui"
)

const (
	appName = "Boku"
	// toolTip 是托盘图标上悬停时系统显示的文本：只有应用名。
	toolTip     = appName
	panelWidth  = 320
	panelHeight = 380
	// quickTaskRowHeight 是 flyout 中一个图片任务预留的垂直空间；
	// 实际行高由内容决定，这是保守估计。
	quickTaskRowHeight = 52
	// quickEnabledHeightShare 是打开阅读块（今日动画更新或被关注的 UP）时 flyout 的开启高度占比。
	//
	// 窗口不按内容调整大小：从视图测量内容会跟随滚动偏移，
	// 拖动滚动条会让窗口在指针下改变高度。因此在工作区绘制前就按比例定高，读时不会移动。
	quickEnabledHeightShare = 0.30
	// trayIconSize 是图标的设备像素尺寸：Retina 下为 16 点，
	// MyGo 在 Windows 与 Linux 上会按屏幕密度缩放。
	trayIconSize = 32
)

// Deps 是 main 用来装配表现层的依赖。
type Deps struct {
	Panels   *panel.Panels
	Anime    AnimeService
	Bilibili BilibiliService
	TokensCI tokensciui.Service
	Secrets  *credential.Secrets
	// Clipboard 读写的系统剪贴板。没有它的 State 不绘制快捷窗口的剪贴板行，也不绘制历史窗口。
	Clipboard *clipboard.Clipboard
	// Translate 是划词翻译工具。没有它的 State 不绘制翻译窗口，也不绑定其快捷键。
	Translate *translate.Translate
	// Flash 是文字闪念文档。没有它的 State 不绘制输入行，也没有历史。
	Flash *flash.Service
	// QRHistory 保存二维码本地解码历史。不依赖翻译服务，单独注入。
	QRHistory *translate.QRHistoryStore
	// Diary 是个人日记服务。DiaryUnavailable 为 true 时仍保留入口并提示数据库不可读，绝不覆盖原文件。
	Diary            *diary.Service
	DiaryUnavailable bool
	// Live 是本地语音翻译。没有它的 State 不绘制浮动窗口，也不绑定其快捷键。
	Live       *live.Service
	Screenshot domain.ScreenshotDevice
	// RegionCapture 读取物理桌面像素。存在时 App 使用自带的跨平台选区覆盖层，
	// 不调用系统截图 UI，也不使用剪贴板。
	RegionCapture RegionCapture
	// RegisterOwnServices 为用户自建的每个服务注册翻译器。窗口在用户添加后调用它：
	// 设置里有、注册表却不认识的服务是一行无法回答的行。从不添加服务的测试里它为 nil。
	RegisterOwnServices func() error
	// Shortcuts 绑定全局快捷键。没有它的 State 仍能运行：绑定失败的快捷键只是少一条入口，不是启动失败。
	Shortcuts ShortcutRegistrar
	Version   string
	Quit      func()
	// Appearance 是用户选的主题。它是表现层自己的设置，存在功能键旁边；
	// nil 表示「跟随桌面」，也是默认值。
	Appearance *Appearance
	// AppearanceStore 是写入该选择的设置存储。没有它的 State 仍会在本次运行内改变外观。
	AppearanceStore        AppearanceStore
	QuickWindowLayout      *preferences.QuickWindowLayout
	QuickWindowLayoutStore preferences.LayoutStore
	DashboardLayout        *preferences.DashboardLayout
	DashboardLayoutStore   preferences.LayoutStore
	// ApplyAppearance 把所选外观交给桌面，使标题栏、菜单和系统绘制的窗口边框与 Boku 的绘制一致。
	// 无桌面的测试里它为 nil。
	ApplyAppearance func(AppearanceMode)
	// PopoverAppearance 给原生 popover 提供强制深色模式所需的深色外观。
	// 平台无法做到时为 nil，此时强制深色使用 App 自己的卡片。
	PopoverAppearance PopoverAppearance
	// Autostart 是平台的登录自启动：「开机自动启动」读写的对象。
	// 未注入时为 nil，没有它的 State 不绘制开关——一个什么都做不了的开关比没有更糟。
	Autostart autostart.Manager
	// Playtime 是录制会话的托盘读数。nil 时不绘制任何内容。
	Playtime *playtime.Recorder
	// Updates 是更新检查。没有它的 State 不绘制更新行、不启动检查、也不加入托盘菜单。
	// 该接口是表现层自己的，因此这里不 import internal/update 或 MyGo 的更新器。
	Updates UpdateService
	// SyncRemote 在手动刷新时异步触发面板快照与游戏时长的云同步（可选）。
	SyncRemote func()
}

// AnimeService 是动画功能面向表现层的小契约，定义在此使 app 不依赖该功能包。
type AnimeService interface {
	Enabled() bool
	Username() string
	RefreshMinutes() int
	Configure(context.Context, bool, string, int) error
	View() ([]domain.EpisodeRelease, time.Time, bool, error)
	Refresh(context.Context) error
	RefreshIfNeeded(context.Context) error
	Cover(subjectID int64) []byte
}

// BilibiliService 是 UP 监控功能面向表现层的小契约，使 app 不依赖该功能包。
type BilibiliService interface {
	Enabled() bool
	UIDs() []int64
	RefreshMinutes() int
	DynamicCount() int
	Notifications() (live, dynamic bool)
	Configure(context.Context, bool, []int64, int, int, bool, bool) error
	View() ([]domain.FollowedUpdate, time.Time, bool, error)
	Creator(int64) (domain.FollowedCreator, bool)
	EnsureProfiles(context.Context, []int64) error
	Refresh(context.Context) error
	RefreshIfNeeded(context.Context) error
	// Avatar 返回某个创作者已抓取的头像字节，或 nil。
	Avatar(int64) []byte
}

// State 是整个表现层状态，仅在主线程读写。
type dashboardState struct {
	dashboardEditing        bool
	dashboardDraggingID     string
	dashboardResizingID     string
	dashboardResizeAxis     uint8
	dashboardResizeAccumDX  float32
	dashboardResizeAccumDY  float32
	dashboardResizeStartCol int
	dashboardResizeStartRow int
	dashboardGridWidth      float32
	dashboardStatus         string
	dashboardScrolls        map[string]*dashboardCardScroll
}

type settingsNavState struct {
	settingsScroll     ui.ScrollState
	settingsTab        settingsTabKind
	settingsSection    settingsSectionKind
	settingsSectionDir int
	settingsReveal     *settingsSectionKind
	settingsAiming     bool
	settingsAimAt      settingsSectionKind
	settingsInstant    bool
	settingsWaitLayout bool
	settingsRoom       float32
}

type State struct {
	app                  *mygo.Application
	panelService         *panel.Panels
	panelUI              *panelui.State
	animeService         AnimeService
	bilibiliService      BilibiliService
	tokensciService      tokensciui.Service
	animeUI              *animeui.ViewModel
	bilibiliUI           *bilibiliui.ViewModel
	tokensciUI           *tokensciui.State
	secretService        *credential.Secrets
	credentialUI         *credentialui.State
	clipboard            *clipboard.Clipboard
	playtime             *playtime.Recorder
	playtimePanel        *playtimeui.Panel
	clipboardUI          *clipboardui.State
	translate            *translate.Translate
	translationUI        *translateui.State
	toolsTab             toolsTabKind
	toolsTabDir          int
	flashUI              *flashui.State
	diaryUI              *diaryui.State
	liveUI               *liveui.State
	version              string
	quit                 func()
	appearance           *Appearance
	appearanceStore      AppearanceStore
	applyAppearance      func(AppearanceMode)
	popoverAppearance    PopoverAppearance
	preferencesUI        *preferencesui.State
	layoutUI             *preferencesui.LayoutState
	quickWindowLayout    *preferences.QuickWindowLayout
	dashboardLayout      *preferences.DashboardLayout
	dashboardLayoutStore preferences.LayoutStore
	dashboardState
	updates          UpdateService
	syncRemote       func()
	remoteSyncing    bool
	lastRemoteSyncAt time.Time
	notifier         desktopNotifier
	updateUI         *updateui.State
	dark             bool
	systemDark       bool
	trayIcon         []byte
	appIcon          *ui.Bitmap
	appIcons
	tray                   *mygo.Tray
	panel                  *mygo.Window
	trayMenu               *mygo.Window
	panelPopover           bool
	panelInjectedDark      bool
	mainWindow             *mygo.Window
	mainPage               presentation.PageTarget
	mainPageDir            int
	customTitleBarOverride *bool
	flashCapture           *mygo.Window
	ownServices            func() error
	panelStatus            string
	settingsNavState
	dataDir       string
	dataDirLoaded bool
}

// RegionCapture 是 App 自有选区选择器背后的窄平台边界。
// 矩形使用平台读取器采用的坐标空间：macOS 上是屏幕点，Windows 上是物理虚拟桌面像素。
type RegionCapture = translateui.RegionCapture

// New 构建托盘图标和 App 状态。调用方仍须在 MyGo 事件循环就绪后运行 mygo.App.WhenReady 中的 Setup：
// 在此之前任何窗口或托盘都无法存在。
func New(app *mygo.Application, deps Deps) (*State, error) {
	if app == nil {
		return nil, fmt.Errorf("app: no application")
	}
	if deps.Panels == nil {
		return nil, fmt.Errorf("app: no panel service")
	}
	if deps.Secrets == nil {
		return nil, fmt.Errorf("app: no secret service")
	}
	// 不关心主题的测试所构建的 State 仍有一个主题：跟随桌面是用户从未选择时的结果。
	appearance := deps.Appearance
	if appearance == nil {
		appearance = NewAppearanceSection()
	}
	trayIcon, err := assets.Icon(trayIconSize)
	if err != nil {
		return nil, err
	}
	var appIcon *ui.Bitmap
	if iconBytes, err := assets.Icon(48); err == nil {
		if bmp, err := ui.DecodeBitmap(iconBytes); err == nil {
			appIcon = bmp
		}
	}
	icons, err := loadAppIcons()
	if err != nil {
		return nil, err
	}
	quickLayout := deps.QuickWindowLayout
	if quickLayout == nil {
		quickLayout = preferences.NewQuickWindowLayout()
	}
	dashboardLayout := deps.DashboardLayout
	if dashboardLayout == nil {
		dashboardLayout = preferences.NewDashboardLayout()
	}
	state := &State{
		app:                  app,
		panelService:         deps.Panels,
		animeService:         deps.Anime,
		bilibiliService:      deps.Bilibili,
		tokensciService:      deps.TokensCI,
		animeUI:              animeui.New(deps.Anime),
		bilibiliUI:           bilibiliui.New(deps.Bilibili),
		secretService:        deps.Secrets,
		clipboard:            deps.Clipboard,
		playtime:             deps.Playtime,
		playtimePanel:        &playtimeui.Panel{},
		translate:            deps.Translate,
		ownServices:          deps.RegisterOwnServices,
		version:              deps.Version,
		quit:                 deps.Quit,
		appearance:           appearance,
		appearanceStore:      deps.AppearanceStore,
		applyAppearance:      deps.ApplyAppearance,
		popoverAppearance:    deps.PopoverAppearance,
		updates:              deps.Updates,
		syncRemote:           deps.SyncRemote,
		notifier:             mygoNotifier{},
		dark:                 appearance.Dark(false),
		trayIcon:             trayIcon,
		appIcon:              appIcon,
		appIcons:             icons,
		quickWindowLayout:    quickLayout,
		dashboardLayout:      dashboardLayout,
		dashboardLayoutStore: deps.DashboardLayoutStore,
	}
	state.initFeatureUIs(deps)
	return state, nil
}

func (s *State) initFeatureUIs(deps Deps) {
	// 更新服务在 State 之前构建，因此在这里一次性安装它的变更监听器，在任何人索要检查之前：
	// 没有监听器的服务是一行永远不会重绘的行。
	var connections credentialui.Connections
	if deps.Translate != nil {
		connections = deps.Translate
	}
	s.credentialUI = credentialui.New(connections, deps.Secrets, s.featureHost(), func() error {
		if s.ownServices != nil {
			return s.ownServices()
		}
		return nil
	}, func() { s.refreshAsync(true) }, s.keyMark)
	if deps.Panels != nil {
		if desc, err := deps.Panels.Descriptor(contractgithub.ProviderID); err == nil && len(desc.CredentialKeys) > 0 {
			s.credentialUI.SetPanelCredentials([]credentialui.TranslateCard{{
				ID:              desc.ID,
				DisplayName:     desc.DisplayName,
				DocsURL:         desc.DocsURL,
				Endpoint:        desc.Endpoint,
				CredentialKey:   desc.CredentialKeys[0],
				NeedsCredential: true,
			}}, deps.Panels.TestProvider)
		}
	}
	s.translationUI = translateui.New(translateui.Config{
		Service:         deps.Translate,
		QRHistory:       deps.QRHistory,
		Clipboard:       deps.Clipboard,
		Screenshot:      deps.Screenshot,
		RegionCapture:   deps.RegionCapture,
		Shortcuts:       deps.Shortcuts,
		Host:            s.featureHost(),
		Dark:            func() bool { return s.dark },
		Notifier:        s.notifier,
		ConnectionsBusy: func() bool { return s.credentialUI.Form.Busy != "" },
		CopyMark:        s.copyMark,
		PinMark:         s.pinMark,
		CloseMark:       s.closeMark,
		ScreenshotMark:  s.screenshotMark,
		TranslationMark: s.translationMark,
		QRMark:          s.qrMark,
		QRLinkMark:      s.historyLink,
		QRWiFiMark:      s.qrWiFiMark,
		QRShieldMark:    s.qrShieldMark,
		QRMailMark:      s.qrMailMark,
		QRPhoneMark:     s.qrPhoneMark,
		QRTextMark:      s.historyText,
	})
	if deps.TokensCI != nil {
		s.tokensciUI = tokensciui.New(deps.TokensCI, s.featureHost())
	}
	catalog := s.panelCatalog()
	s.panelUI = panelui.New(deps.Panels, s.featureHost(), s.openSettings, s.gaugeMark, s.refreshMark, catalog)
	s.preferencesUI = preferencesui.New(deps.Autostart, s.featureHost())
	s.layoutUI = preferencesui.NewLayout(s.quickWindowLayout, deps.QuickWindowLayoutStore, s.featureHost(), s.layoutMark, s.eyeMark, s.eyeOffMark, s.gripMark, s.layoutBlockCatalog(catalog))
	s.layoutUI.SetOffer(func(id string) bool {
		switch id {
		case "playtime":
			return s.playtime != nil && s.playtime.Available()
		case "clipboard":
			return s.clipboard != nil
		default:
			return true
		}
	})
	s.clipboardUI = clipboardui.New(deps.Clipboard, s.featureHost(), s.openHistory)
	if deps.Flash != nil {
		s.flashUI = flashui.New(flashui.Config{
			Service:     deps.Flash,
			Host:        s.featureHost(),
			CopyText:    s.copyFlashText,
			RebindAll:   s.RegisterShortcuts,
			ShowCapture: s.openFlashCapture,
			HideCapture: s.hideFlashCapture,
			Mark:        s.flashMark,
			CloseMark:   s.closeMark,
			CommandMark: s.commandMark,
			ReturnMark:  s.returnMark,
		})
	}
	if deps.Diary != nil || deps.DiaryUnavailable {
		s.diaryUI = diaryui.New(deps.Diary, s.featureHost(), s.diaryMark, s.openDiarySettings)
		s.diaryUI.SetHeaderMarks(s.refreshMark, s.settingsMark)
		s.diaryUI.SetOpenSyncSettings(s.openCloudSyncSettings)
		s.diaryUI.SetOnSyncTriggered(s.syncRemote)
	}
	if deps.Live != nil {
		s.liveUI = liveui.New(liveui.Config{
			Service:      deps.Live,
			Host:         s.featureHost(),
			Dark:         func() bool { return s.dark },
			OpenSettings: s.openSettings,
			Mark:         s.liveMark,
			CloseMark:    s.closeMark,
			Tray:         func() *mygo.Tray { return s.tray },
		})
	}
	if s.flashUI != nil {
		s.translationUI.SetExtraRebind(func(register func(string, func()) error, text, screenshot string) {
			s.flashUI.Rebind(register, text, screenshot)
		})
	}
	s.bilibiliUI.AttachHost(s.featureHost())
	s.animeUI.AttachHost(s.featureHost(), deps.Secrets)
	s.prepareUpdates(deps.Updates)
	s.playtimePanel.SetMark(s.steamMark)
	s.playtimePanel.SetControllerMarks(s.dualSenseMark, s.switchProMark, s.xboxMark)
}

// AttachUpdates 给 State 装上更新服务，或替换它已有的。
// 装配在服务晚于（或在）State 之后构建时调用它：服务的变更监听器可能从另一个 goroutine 触发，
// 在 State 已存在后安装它，意味着每次报告都能送达可重绘的 State。
//
// 传给 New 的服务也会在那里安装同一个监听器，因此装配只需二者之一。
// 两者都没有的 State 只是没有更新功能，关于更新的一切都消失而非损坏。
func (s *State) AttachUpdates(updates UpdateService) {
	s.prepareUpdates(updates)
}

// Setup 添加托盘图标并接好其点击。必须在应用就绪后的主线程调用。
func (s *State) Setup() error {
	if s.tray != nil {
		return fmt.Errorf("app: the tray already exists")
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon: s.trayIcon,
		// 黑白透明图片让 macOS 给菜单栏图标着色；Windows 与 Linux 忽略该标志，保留 PNG 的颜色。
		IconIsTemplate: runtime.GOOS == "darwin",
		ToolTip:        toolTip,
		// 不设 Menu：只要托盘有菜单，MyGo 就会在左键单击时显示它，从而使左键无法打开面板。
		// 菜单只在右键单击期间设置。
	})
	if err != nil {
		return fmt.Errorf("app: create the tray: %w", err)
	}
	s.tray = tray
	s.logTrayBounds()
	s.RefreshSelectionAccess()
	requestScreenRecording()
	if runtime.GOOS == "linux" {
		// AppIndicator 只能显示菜单、不报告点击，因此那里由菜单打开面板。
		tray.SetMenu(s.menu())
		return nil
	}
	tray.OnClick(s.Toggle)
	tray.OnRightClick(s.popUpMenu)
	return nil
}

// trayDebugEnv 让 Setup 报告系统认为托盘图标所在的位置。
//
// 不要把零矩形读作「图标从未添加」。MyGo 调用 Shell_NotifyIconGetRect，
// 而它在 Windows 11 上对每个托盘图标都返回 E_FAIL——2025-11 硬件上对 Chrome、Steam、
// PowerToys、Raycast 及本 App 窗口实测皆然。非零矩形值得获取；零表示「无答案」，不是「无图标」。
const trayDebugEnv = "BOKU_TRAY_DEBUG"

func (s *State) logTrayBounds() {
	if os.Getenv(trayDebugEnv) == "" {
		return
	}
	r := s.tray.Bounds()
	log.Printf("tray: bounds x=%d y=%d w=%d h=%d (zeros mean the shell did not "+
		"answer; see the comment on trayDebugEnv)", r.X, r.Y, r.Width, r.Height)
}

// Destroy 移除托盘图标。MyGo 在应用退出时于主线程调用它；
// 留下图标会让系统显示一个死图标，直到指针移过它。
func (s *State) Destroy() {
	if s.tray != nil {
		s.tray.Destroy()
		s.tray = nil
	}
}

// Refresh 请求已打开的窗口绘制一帧。后台答复（一次新的剪贴板读取、一次开关切换）调用它，
// 且可从其它 goroutine 安全调用：Window.Update 会把它送到主线程，而主线程是唯一可以触碰此状态的线程。
func (s *State) Refresh() {
	s.featureHost().Refresh()
}

// featureHost 是功能 UI 包使用的 Shell 适配器。它守在 app 边界，使任何功能都无需 import app.State 或 MyGo 窗口。
func (s *State) featureHost() presentation.Host {
	return presentation.Host{
		RequestRefresh: func() { s.refresh(nil) },
		RunOnMain: func(fn func()) {
			go mygo.RunOnMain(func() { fn(); s.Refresh() })
		},
		FitQuickWindow: s.fitQuickWindow,
		SetStatus: func(text string) {
			s.panelStatus = text
		},
		Navigate:            s.openMainPage,
		OpenSettingsSection: s.openSettingsSectionByName,
	}
}

// refresh 是带「重绘请求后要在主线程执行的工作」的 Refresh：有结果要交出的 goroutine 以闭包形式在此交出，
// 而不自行触碰状态。
//
// 窗口是 MyGo 通往主线程的方式（Window.Update 向它投递后返回），因此第一个存在的窗口承载工作，
// 其余窗口只负责重绘。没有窗口打开时无人承载，而丢弃它会丢失调用方自己做不到的事——
// 例如快捷窗口关闭时完成的更新通知。于是改为投递到一个 goroutine 上，这样做是安全的，
// 因为该工作只是请求 MyGo 显示通知：这个请求本身由框架送到主线程，其中不触碰任何状态。
func (s *State) refresh(after func()) {
	if s.panel != nil {
		s.panel.Update(refreshCallback(after))
		after = nil
	}
	if s.mainWindow != nil {
		s.mainWindow.Update(refreshCallback(after))
		after = nil
	}
	if s.flashCapture != nil {
		s.flashCapture.Update(refreshCallback(after))
		after = nil
	}
	if s.translationUI != nil && s.translationUI.Repaint(refreshCallback(after)) {
		after = nil
	}
	if s.liveUI != nil && s.liveUI.Repaint(refreshCallback(after)) {
		after = nil
	}
	if after != nil {
		go after()
	}
}

// refreshCallback 把「只重绘」的请求变成可调用的空操作。MyGo 的 Window.Update 总会调用其参数，
// 因此 nil 不是请求单纯重绘的合法方式。第一个打开的窗口接收 after；其后每个窗口接收空操作，
// 保持「额外工作恰好执行一次」的规则。
func refreshCallback(after func()) func() {
	if after != nil {
		return after
	}
	return func() {}
}

// refreshAsync 在主线程之外获取列出的面板。
//
// force 请求无视缓存地刷新；否则只在快照缺失、过期或来自失败尝试时才请求某个面板。
// 每个面板在各自的 goroutine 中运行，因此一个慢提供者不会拖累另一个的数字。
// 答复不回到此处：用例持有它们，下面的重绘让视图读取它们。这就是关闭窗口时完成的刷新不丢失任何东西的原因。
func (s *State) refreshAsync(force bool) {
	for _, panel := range s.panelService.List() {
		s.panelUI.RefreshPanelAsync(panel.ID, force)
	}
	s.animeUI.RefreshAsync(false)
	s.bilibiliUI.RefreshAsync(false)
	if s.tokensciUI != nil {
		s.tokensciUI.RefreshAsync(false)
	}
}

// SetRemoteSyncState 在主线程更新面板快照与游戏时长云同步的实时状态，驱动看板顶栏同步指示器。
func (s *State) SetRemoteSyncState(syncing, succeeded bool) {
	if s == nil {
		return
	}
	s.remoteSyncing = syncing
	if !syncing && succeeded {
		s.lastRemoteSyncAt = time.Now()
	}
	s.Refresh()
}

// refreshAllManual 响应悬浮窗与看板右上角的全局刷新按钮，强制刷新全部面板、动画更新与 UP 动态。
func (s *State) refreshAllManual() {
	for _, panel := range s.panelService.List() {
		s.panelUI.RefreshPanelAsync(panel.ID, true)
	}
	s.animeUI.RefreshAsync(true)
	s.bilibiliUI.RefreshAsync(true)
	if s.tokensciUI != nil {
		s.tokensciUI.RefreshAsync(true)
	}
	if s.syncRemote != nil {
		s.syncRemote()
	}
}

func (s *State) anyRefreshing() bool {
	for _, listed := range s.panelService.List() {
		if s.panelService.View(listed.ID).Loading {
			return true
		}
	}
	if s.animeService != nil {
		if _, _, loading, _ := s.animeService.View(); loading {
			return true
		}
	}
	if s.bilibiliService != nil {
		if _, _, loading, _ := s.bilibiliService.View(); loading {
			return true
		}
	}
	if s.tokensciService != nil {
		if _, _, _, loading, _ := s.tokensciService.View(); loading {
			return true
		}
	}
	return false
}
