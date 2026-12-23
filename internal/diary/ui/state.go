package ui

import (
	"boku/internal/diary"
	"boku/internal/domain"
	"boku/internal/presentation"
	"context"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"strings"
	"time"
)

type viewMode int

const (
	modeTimeline viewMode = iota
	modeDetail
	modeEditor
)

type saveState int

const (
	saveIdle saveState = iota
	saveSaving
	saveSaved
	saveFailed
)

type inlinePanel int

const (
	panelNone inlinePanel = iota
	panelDate
	panelTag
	panelLink
	panelEditLink
	panelLocation
	panelWeather
	panelStyle
)

const (
	defaultPageSize = 30

	defaultAutoSyncCooldown     = 30 * time.Second
	defaultAutoSyncPollInterval = 3 * time.Minute
	defaultAutoSyncStartupDelay = 3 * time.Second
	defaultAutoSyncQuitTimeout  = 4 * time.Second
)

// State 持有桌面端日记窗口与设置页日记区的全部交互状态。
// 所有字段仅在主 UI 线程上读写，后台 I/O 与网络结果都经 host.OnMain 回到主线程。
type State struct {
	svc              *diary.Service
	host             presentation.Host
	mark             *ui.SVG
	syncMark         *ui.SVG
	settingsMark     *ui.SVG
	openSettings     func()
	openSyncSettings func()
	onSyncTriggered  func()
	icons            diaryIcons

	mode         viewMode
	lastToday    diary.DateKey
	shownMonth   diary.Month
	selectedDate diary.DateKey
	filterByDate bool
	dayCounts    map[diary.DateKey]int

	searchQuery     string
	lastSearchQuery string
	pageLimit       int
	entries         []diary.Entry
	hasMore         bool
	loadErr         error

	currentEntry     *diary.Entry
	confirmDeleteID  string
	lightboxFilename string

	mdOpts     markdown.Options
	mdDarkInit bool
	mdDark     bool

	bitmaps       map[string]*ui.Bitmap
	bitmapLoading map[string]bool
	bitmapFailed  map[string]bool

	ed   editorState
	sync syncUIState
}

type editorState struct {
	id                 string
	isNew              bool
	dateKey            diary.DateKey
	createdAt          time.Time
	title              string
	markdown           string
	lastTitle          string
	lastMarkdown       string
	tags               []string
	attachments        []diary.Attachment
	uploads            map[string]diary.AttachmentUpload
	removedAttachments map[string]bool
	linkCards          []diary.LinkCard
	location           *diary.LocationSnapshot
	weather            *diary.WeatherSnapshot

	tab            int // 0: 编辑, 1: 分栏, 2: 预览
	focusMode      bool
	dirty          bool
	savedInSession bool
	saveState      saveState
	saveErr        string
	metaNotice     string
	autoSaveGen    uint64
	autoSaveTimer  *time.Timer

	panel            inlinePanel
	dateInput        string
	tagInput         string
	linkInput        string
	linkBusy         bool
	linkErr          string
	editLinkID       string
	editLinkTitle    string
	editLinkSummary  string
	editLinkPreview  bool
	locationInput    string
	weatherInput     string
	weatherBusy      bool
	weatherErr       string
	titleHandle      ui.Handle
	focusTitle       bool
	bodyHandle       ui.Handle
	panelInputHandle ui.Handle
	focusPanelInput  bool
}

type syncUIState struct {
	draftSettings diary.Settings
	settingsMsg   string
	settingsWarn  bool

	status          diary.SyncStatus
	emailInput      string
	codeInput       string
	deviceNameInput string
	awaitingCode    bool
	devices         []diary.Device
	conflicts       []diary.SyncConflict
	syncing         bool
	busy            bool
	message         string
	messageWarn     bool

	confirmLogout      bool
	confirmRevokeID    string
	confirmKeepCloudID string
	confirmKeepLocalID string

	lastSyncAt      time.Time
	pendingFollowUp bool
	windowOpen      bool
	stopped         bool
	pollTimer       *time.Timer
	startupTimer    *time.Timer
	cooldown        time.Duration
	pollInterval    time.Duration
	startupDelay    time.Duration
	quitTimeout     time.Duration
}

// New 构造日记 UI 状态。svc 可为空（例如启动初始化失败时），界面会安静降级。
func New(svc *diary.Service, host presentation.Host, mark *ui.SVG, openSettings func()) *State {
	today := diary.Today(time.Now())
	var settings diary.Settings
	if svc != nil {
		today = svc.Today()
		settings = svc.Settings()
	}
	s := &State{
		svc:           svc,
		host:          host,
		mark:          mark,
		openSettings:  openSettings,
		mode:          modeTimeline,
		lastToday:     today,
		shownMonth:    today.MonthValue(),
		selectedDate:  today,
		dayCounts:     map[diary.DateKey]int{},
		pageLimit:     defaultPageSize,
		bitmaps:       map[string]*ui.Bitmap{},
		bitmapLoading: map[string]bool{},
		bitmapFailed:  map[string]bool{},
		sync: syncUIState{
			draftSettings:   settings,
			deviceNameInput: diary.DefaultDeviceName(),
			cooldown:        defaultAutoSyncCooldown,
			pollInterval:    defaultAutoSyncPollInterval,
			startupDelay:    defaultAutoSyncStartupDelay,
			quitTimeout:     defaultAutoSyncQuitTimeout,
		},
	}
	s.mdOpts = markdown.Options{
		OnLink: openValidatedLink,
		LoadImage: func(rawURL string) (ui.ImageSource, error) {
			if s.svc == nil {
				return nil, domain.ErrProviderUnavailable
			}
			data, err := s.svc.LoadRemoteImage(context.Background(), rawURL)
			if err != nil {
				return nil, err
			}
			return ui.DecodeBitmap(data)
		},
	}
	if svc != nil {
		s.ReloadSyncStatusLocal()
	}
	return s
}

func (s *State) markdownOptions(dark bool) *markdown.Options {
	if !s.mdDarkInit || s.mdDark != dark {
		s.mdDarkInit = true
		s.mdDark = dark
		s.mdOpts.Theme = diaryMarkdownTheme(dark)
		s.mdOpts.Block = func(c *ui.Context, d *parser.Document, i int) bool {
			return renderStyleTagBlock(c, d, i, dark)
		}
	}
	return &s.mdOpts
}

func (s *State) today() diary.DateKey {
	if s.svc == nil {
		return diary.Today(time.Now())
	}
	return s.svc.Today()
}

// Reload 从本地 SQLite 刷新日历计数、时间线列表与当前详情条目。
func (s *State) Reload() {
	if s.svc == nil {
		return
	}
	s.syncTodayIfRolledOver()
	counts, err := s.svc.DayCounts()
	if err != nil {
		s.loadErr = err
		s.host.Refresh()
		return
	}
	s.loadErr = nil
	s.dayCounts = counts
	s.reloadList()
	if s.mode == modeDetail && s.currentEntry != nil {
		if latest, err := s.svc.Entry(s.currentEntry.ID); err == nil {
			if latest == nil {
				s.currentEntry = nil
				s.mode = modeTimeline
			} else {
				s.currentEntry = latest
			}
		}
	}
	s.ReloadSyncStatusLocal()
	s.host.Refresh()
}

func (s *State) reloadList() {
	if s.svc == nil {
		return
	}
	query := strings.TrimSpace(s.searchQuery)
	if query != "" {
		items, err := s.svc.SearchEntries(query, s.pageLimit)
		if err != nil {
			s.loadErr = err
			return
		}
		s.entries = items
		s.hasMore = len(items) >= s.pageLimit
		return
	}
	if s.filterByDate {
		items, err := s.svc.EntriesOn(s.selectedDate)
		if err != nil {
			s.loadErr = err
			return
		}
		s.entries = items
		s.hasMore = false
		return
	}
	items, err := s.svc.RecentEntries(s.pageLimit+1, 0)
	if err != nil {
		s.loadErr = err
		return
	}
	if len(items) > s.pageLimit {
		s.entries = items[:s.pageLimit]
		s.hasMore = true
	} else {
		s.entries = items
		s.hasMore = false
	}
}

// ReloadSyncStatusLocal 只读本地 SQLite 与 secrets.json 刷新同步汇总与冲突列表，不发起网络请求。
func (s *State) ReloadSyncStatusLocal() {
	if s.svc == nil {
		return
	}
	ctx := context.Background()
	if status, err := s.svc.SyncStatus(ctx); err == nil {
		s.sync.status = status
	}
	if conflicts, err := s.svc.Conflicts(ctx); err == nil {
		s.sync.conflicts = conflicts
	}
}

// ReloadSyncSettings 在打开设置页或云同步变更后刷新设置草稿、本地状态与设备列表。
func (s *State) ReloadSyncSettings() {
	if s.svc == nil {
		return
	}
	s.sync.draftSettings = s.svc.Settings()
	s.ReloadSyncStatusLocal()
	s.host.Refresh()
	if !s.sync.status.LoggedIn || !s.sync.status.Configured {
		s.sync.devices = nil
		return
	}
	go func() {
		devices, err := s.svc.ListDevices(context.Background())
		s.host.OnMain(func() {
			if err == nil {
				s.sync.devices = devices
			}
			s.host.Refresh()
		})
	}()
}

// StartAutoSync 在应用就绪后延迟触发一次自动同步，不阻塞托盘启动。
func (s *State) StartAutoSync() {
	if s.svc == nil || s.sync.stopped {
		return
	}
	if s.sync.startupTimer != nil {
		s.sync.startupTimer.Stop()
	}
	s.sync.startupTimer = time.AfterFunc(s.sync.startupDelay, func() {
		s.host.OnMain(func() {
			if s.sync.stopped {
				return
			}
			s.sync.startupTimer = nil
			s.ReloadSyncStatusLocal()
			s.TriggerAutoSync(false)
		})
	})
}

// OnWindowOpen 在日记窗口打开时刷新列表、触发冷却保护的自动拉取，并开启低频兜底轮询。
func (s *State) OnWindowOpen() {
	s.sync.windowOpen = true
	s.Reload()
	s.TriggerAutoSync(false)
	s.scheduleSyncPoll()
}

// OnWindowFocus 在日记窗口重新聚焦时触发冷却保护的自动拉取（编辑态跳过）。
func (s *State) OnWindowFocus() {
	if !s.sync.windowOpen {
		return
	}
	s.TriggerAutoSync(false)
}

// SetEditorDraftForTest 仅供跨包行为测试写入编辑器草稿并标脏。
func (s *State) SetEditorDraftForTest(title, body string) {
	s.ed.title = title
	s.ed.markdown = body
	s.ed.lastTitle = title
	s.ed.lastMarkdown = body
	s.markEditorDirty()
}

// OnEnter 在主窗口切换到日记页或打开日记时触发，等同 OnWindowOpen。
func (s *State) OnEnter() { s.OnWindowOpen() }

// OnFocus 在主窗口获焦且当前处于日记页时触发，等同 OnWindowFocus。
func (s *State) OnFocus() { s.OnWindowFocus() }

// OnLeave 在切离日记页或关闭主窗口时触发：自动落盘草稿、清理灯箱与二次确认并停止前台轮询。
func (s *State) OnLeave() { s.OnWindowClose() }

// OnWindowClose 在日记窗口关闭时停止前台轮询、落盘未保存草稿，若有待同步改动则后台推送一次。
func (s *State) OnWindowClose() {
	s.sync.windowOpen = false
	s.lightboxFilename = ""
	s.confirmDeleteID = ""
	s.ed.panel = panelNone
	s.stopSyncPoll()
	s.FlushOnClose()
	s.ReloadSyncStatusLocal()
	if s.sync.status.PendingCount > 0 {
		s.TriggerAutoSync(true)
	}
}

// ShutdownBeforeQuit 在应用退出前停掉定时器、落盘草稿，并在短超时内尽力推送未同步改动。
func (s *State) ShutdownBeforeQuit() {
	s.sync.stopped = true
	s.sync.windowOpen = false
	s.stopSyncPoll()
	if s.sync.startupTimer != nil {
		s.sync.startupTimer.Stop()
		s.sync.startupTimer = nil
	}
	s.FlushOnClose()
	if s.svc == nil {
		return
	}
	status, err := s.svc.SyncStatus(context.Background())
	if err != nil || !status.LoggedIn || !status.Configured || status.PendingCount == 0 {
		return
	}
	timeout := s.sync.quitTimeout
	if timeout <= 0 {
		timeout = defaultAutoSyncQuitTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, _ = s.svc.SyncNow(ctx)
}

func (s *State) scheduleSyncPoll() {
	s.stopSyncPoll()
	if s.svc == nil || s.sync.stopped || !s.sync.windowOpen || s.sync.pollInterval <= 0 {
		return
	}
	s.sync.pollTimer = time.AfterFunc(s.sync.pollInterval, func() {
		s.host.OnMain(func() {
			if s.sync.stopped || !s.sync.windowOpen {
				return
			}
			s.TriggerAutoSync(false)
			s.scheduleSyncPoll()
		})
	})
}

func (s *State) stopSyncPoll() {
	if s.sync.pollTimer != nil {
		s.sync.pollTimer.Stop()
		s.sync.pollTimer = nil
	}
}

// SetHeaderMarks 注入日记侧栏顶部的同步与设置图标，以无文字极简图标按钮替代旧文字按钮。
func (s *State) SetHeaderMarks(syncMark, settingsMark *ui.SVG) {
	if s == nil {
		return
	}
	s.syncMark = syncMark
	s.settingsMark = settingsMark
}

// SetOpenSyncSettings 注入跳转到独立「云同步」设置页的回调；未设置时回退到 openSettings。
func (s *State) SetOpenSyncSettings(fn func()) {
	if s == nil {
		return
	}
	s.openSyncSettings = fn
}

// SetOnSyncTriggered 在登录成功或手动点击立即同步时回调，供主装配联动同步面板快照与游戏时长。
func (s *State) SetOnSyncTriggered(fn func()) {
	if s == nil {
		return
	}
	s.onSyncTriggered = fn
}

// FlushOnClose 在窗口关闭或应用退出前落盘未保存的编辑草稿，避免丢失内容。
func (s *State) FlushOnClose() {
	if s.mode != modeEditor || s.svc == nil {
		return
	}
	s.stopAutoSave()
	if s.ed.dirty && !s.editorDraftBlank() {
		_ = s.SaveNow()
	}
}

// --- 日历与列表交互 ---

func (s *State) PrevMonth() {
	s.shownMonth = s.shownMonth.AddMonths(-1)
	s.host.Refresh()
}

func (s *State) NextMonth() {
	next := s.shownMonth.AddMonths(1)
	if next.Compare(s.today().MonthValue()) > 0 {
		return
	}
	s.shownMonth = next
	s.host.Refresh()
}

func (s *State) JumpToday() {
	today := s.today()
	s.shownMonth = today.MonthValue()
	s.selectedDate = today
	s.filterByDate = false
	s.searchQuery = ""
	s.lastSearchQuery = ""
	s.pageLimit = defaultPageSize
	s.reloadList()
	s.host.Refresh()
}

// syncTodayIfRolledOver 在跨午夜或跨月后自动把未筛选的月历与选中日同步到新的今天。
func (s *State) syncTodayIfRolledOver() {
	today := s.today()
	if today == s.lastToday {
		return
	}
	oldToday := s.lastToday
	s.lastToday = today
	if !s.filterByDate {
		if s.selectedDate == oldToday {
			s.selectedDate = today
		}
		if s.shownMonth == oldToday.MonthValue() {
			s.shownMonth = today.MonthValue()
		}
	}
}

func (s *State) SelectDay(day diary.DateKey) {
	if day.After(s.today()) {
		return
	}
	if s.selectedDate == day && s.filterByDate {
		s.filterByDate = false
	} else {
		s.selectedDate = day
		s.shownMonth = day.MonthValue()
		s.filterByDate = true
	}
	s.searchQuery = ""
	s.lastSearchQuery = ""
	s.confirmDeleteID = ""
	if s.mode == modeEditor {
		s.FlushOnClose()
		s.mode = modeTimeline
	} else if s.mode == modeDetail {
		s.mode = modeTimeline
		s.currentEntry = nil
	}
	s.reloadList()
	s.host.Refresh()
}

func (s *State) ClearDateFilter() {
	s.filterByDate = false
	s.reloadList()
	s.host.Refresh()
}

func (s *State) onSearchTick() {
	if s.searchQuery == s.lastSearchQuery {
		return
	}
	s.lastSearchQuery = s.searchQuery
	s.pageLimit = defaultPageSize
	s.reloadList()
}

func (s *State) ClearSearch() {
	s.searchQuery = ""
	s.lastSearchQuery = ""
	s.reloadList()
	s.host.Refresh()
}

func (s *State) LoadMore() {
	s.pageLimit += defaultPageSize
	s.reloadList()
	s.host.Refresh()
}

// --- 详情与删除 ---

func (s *State) OpenEntry(entry diary.Entry) {
	wasEditing := s.mode == modeEditor
	if wasEditing && s.ed.dirty && !s.editorDraftBlank() {
		_ = s.SaveNow()
	}
	shouldSync := wasEditing && s.ed.savedInSession
	s.stopAutoSave()
	copied := entry
	s.currentEntry = &copied
	s.confirmDeleteID = ""
	s.lightboxFilename = ""
	s.mode = modeDetail
	s.host.Refresh()
	if shouldSync {
		s.TriggerAutoSync(true)
	}
}

func (s *State) BackToTimeline() {
	s.confirmDeleteID = ""
	s.lightboxFilename = ""
	s.currentEntry = nil
	s.mode = modeTimeline
	s.Reload()
}

func (s *State) RequestDelete(id string) {
	if s.svc == nil {
		return
	}
	if s.confirmDeleteID != id {
		s.confirmDeleteID = id
		s.host.Refresh()
		return
	}
	s.confirmDeleteID = ""
	if err := s.svc.Delete(id); err != nil {
		s.loadErr = err
		s.host.Refresh()
		return
	}
	if s.currentEntry != nil && s.currentEntry.ID == id {
		s.currentEntry = nil
		s.mode = modeTimeline
	}
	s.Reload()
	s.TriggerAutoSync(true)
}

func (s *State) OpenLightbox(filename string) {
	s.lightboxFilename = filename
	s.host.Refresh()
}

func (s *State) CloseLightbox() {
	s.lightboxFilename = ""
	s.host.Refresh()
}

func (s *State) lightboxAttachment() *diary.Attachment {
	if s.lightboxFilename == "" {
		return nil
	}
	if s.mode == modeEditor {
		for i := range s.ed.attachments {
			if s.ed.attachments[i].Filename == s.lightboxFilename {
				att := s.ed.attachments[i]
				return &att
			}
		}
	}
	if s.currentEntry != nil {
		for i := range s.currentEntry.Attachments {
			if s.currentEntry.Attachments[i].Filename == s.lightboxFilename {
				att := s.currentEntry.Attachments[i]
				return &att
			}
		}
	}
	return nil
}

func (s *State) ClearLightboxLocation() {
	att := s.lightboxAttachment()
	if att == nil || att.Metadata == nil || !att.Metadata.HasLocation() {
		return
	}
	if s.mode == modeEditor {
		for i := range s.ed.attachments {
			if s.ed.attachments[i].ID == att.ID {
				s.ed.attachments[i].Metadata = s.ed.attachments[i].Metadata.ClearingLocation()
			}
		}
		if up, ok := s.ed.uploads[att.ID]; ok {
			up.Metadata = up.Metadata.ClearingLocation()
			s.ed.uploads[att.ID] = up
		}
		s.markEditorDirty()
		s.host.Refresh()
		return
	}
	if s.currentEntry != nil && s.svc != nil {
		updated := *s.currentEntry
		atts := make([]diary.Attachment, len(updated.Attachments))
		copy(atts, updated.Attachments)
		for i := range atts {
			if atts[i].ID == att.ID {
				atts[i].Metadata = atts[i].Metadata.ClearingLocation()
			}
		}
		updated.Attachments = atts
		if saved, err := s.svc.Save(updated, nil, nil); err == nil {
			s.currentEntry = &saved
			s.Reload()
			s.TriggerAutoSync(true)
		}
	}
}

// --- 编辑器 ---

func (s *State) now() time.Time {
	if s.svc == nil {
		return time.Now()
	}
	return s.svc.Now()
}
