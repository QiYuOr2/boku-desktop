package app

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"

	"boku/internal/credential"
	"boku/internal/diary"
	"boku/internal/domain"
	"boku/internal/panel"
	"boku/internal/panel/deepseek"
	"boku/internal/platform/httpc"
	"boku/internal/preferences"
	"boku/internal/presentation"
	"boku/internal/settings"
	"boku/internal/translate"
)

func newMinimalMainWindowState(t *testing.T, withDiary bool) (*State, *diary.Service) {
	t.Helper()
	dir := t.TempDir()
	store := newTestStore(t)
	secrets, err := credential.NewSecrets(store)
	if err != nil {
		t.Fatalf("NewSecrets: %v", err)
	}
	reg := panel.NewRegistry()
	if err := reg.Register(deepseek.New(httpc.New(httpc.Options{})), deepseek.NewAdapter()); err != nil {
		t.Fatalf("register deepseek: %v", err)
	}
	panels, err := panel.NewPanels(reg, store, panel.NewSection(), nil,
		[]panel.PanelDef{{Panel: deepseek.Panel(), Metrics: deepseek.Metrics()}})
	if err != nil {
		t.Fatalf("NewPanels: %v", err)
	}

	var diarySvc *diary.Service
	if withDiary {
		diarySec := diary.NewSection()
		setStore, err := settings.New(filepath.Join(dir, "settings.json"), diarySec)
		if err != nil {
			t.Fatalf("open settings: %v", err)
		}
		diarySvc, err = diary.OpenService(dir, diarySec, setStore, store, httpc.New(httpc.Options{}), domain.SystemClock{})
		if err != nil {
			t.Fatalf("open diary service: %v", err)
		}
		t.Cleanup(func() { _ = diarySvc.Close() })
	}

	st, err := New(mygo.App, Deps{
		Panels:  panels,
		Secrets: secrets,
		Diary:   diarySvc,
		Version: "test",
		Quit:    func() {},
	})
	if err != nil {
		t.Fatalf("New state: %v", err)
	}
	return st, diarySvc
}

func TestMainWindowRoutingAndAvailabilityFallback(t *testing.T) {
	st, _ := newMinimalMainWindowState(t, false)

	if st.pageAvailable(presentation.PageDiary) {
		t.Fatal("diary page should not be available when diaryUI is nil")
	}
	if !st.pageAvailable(presentation.PageDashboard) || !st.pageAvailable(presentation.PageSettings) {
		t.Fatal("dashboard and settings pages should always be available")
	}

	// 请求不可用的页面时安全回退到默认页（看板）。
	st.transitionMainPage(presentation.PageDiary, false)
	if st.mainPage != presentation.PageDashboard {
		t.Fatalf("got page %q, want %q", st.mainPage, presentation.PageDashboard)
	}

	st.transitionMainPage(presentation.PageSettings, true)
	if st.mainPage != presentation.PageSettings {
		t.Fatalf("got page %q, want %q", st.mainPage, presentation.PageSettings)
	}
}

func TestLeavingDiaryPageAutoSavesDraft(t *testing.T) {
	st, diarySvc := newMinimalMainWindowState(t, true)
	st.transitionMainPage(presentation.PageDiary, false)

	// 新建一篇未手动保存的草稿，然后从日记切到设置页。
	st.diaryUI.NewEntry(diarySvc.Today())
	st.diaryUI.SetEditorDraftForTest("切页自动保存测试", "主窗口切换页面时不应丢草稿")
	st.transitionMainPage(presentation.PageSettings, true)

	if st.mainPage != presentation.PageSettings {
		t.Fatalf("expected page settings, got %q", st.mainPage)
	}
	entries, err := diarySvc.RecentEntries(10, 0)
	if err != nil {
		t.Fatalf("RecentEntries: %v", err)
	}
	if len(entries) != 1 || entries[0].Title != "切页自动保存测试" {
		t.Fatalf("expected draft auto-saved on page leave, got %+v", entries)
	}
}

func TestSettingsSectionNameMapping(t *testing.T) {
	cases := map[string]settingsSectionKind{
		"apikey":     sectionAPIKey,
		"sync":       sectionCloudSync,
		"cloud_sync": sectionCloudSync,
		"diary":      sectionDiary,
		"layout":     sectionQuickLayout,
		"general":    sectionGeneral,
		"about":      sectionAbout,
		"bilibili":   sectionBilibili,
	}
	for name, want := range cases {
		got, ok := settingsSectionFromName(name)
		if !ok || got != want {
			t.Errorf("settingsSectionFromName(%q) = (%v, %v), want (%v, true)", name, got, ok, want)
		}
	}
	if _, ok := settingsSectionFromName("unknown"); ok {
		t.Error("expected unknown section name to return false")
	}
}

func TestDashboardLayoutIndependentFromQuickWindowLayout(t *testing.T) {
	st, _ := newMinimalMainWindowState(t, false)
	// 在悬浮窗布局中隐藏 deepseek，不应影响主窗口看板布局。
	st.quickWindowLayout.SetVisible("deepseek", false)
	available := st.availableDashboardBlocks()
	resolved := st.dashboardLayout.Resolve(available)
	found := false
	for _, item := range resolved {
		if item.ID == preferences.DashboardBlockDeepSeek {
			found = true
		}
	}
	if !found {
		t.Fatalf("hiding deepseek in quickWindowLayout should not hide it on dashboard: %+v", resolved)
	}

	// 调整看板卡片尺寸与显隐只作用于 dashboardLayout。
	st.resizeDashboardCard(preferences.DashboardBlockDeepSeek, 3, 2, available)
	item, ok := st.dashboardLayout.Item(preferences.DashboardBlockDeepSeek)
	if !ok || item.ColSpan != 3 || item.RowSpan != 2 {
		t.Fatalf("deepseek dashboard size = %+v, want 3×2", item)
	}
	st.setDashboardCardVisible(preferences.DashboardBlockDeepSeek, false, available)
	if st.dashboardLayout.Visible(preferences.DashboardBlockDeepSeek) {
		t.Fatal("deepseek should be hidden on dashboard")
	}
	st.resetDashboardLayout()
	if !st.dashboardLayout.Visible(preferences.DashboardBlockDeepSeek) {
		t.Fatal("resetDashboardLayout should restore deepseek visibility")
	}
}

func TestToolsPageTabsAndSelection(t *testing.T) {
	dir := t.TempDir()
	store := newTestStore(t)
	secrets, err := credential.NewSecrets(store)
	if err != nil {
		t.Fatalf("NewSecrets: %v", err)
	}
	reg := panel.NewRegistry()
	if err := reg.Register(deepseek.New(httpc.New(httpc.Options{})), deepseek.NewAdapter()); err != nil {
		t.Fatalf("register deepseek: %v", err)
	}
	panels, err := panel.NewPanels(reg, store, panel.NewSection(), nil,
		[]panel.PanelDef{{Panel: deepseek.Panel(), Metrics: deepseek.Metrics()}})
	if err != nil {
		t.Fatalf("NewPanels: %v", err)
	}
	trSvc, err := translate.NewTranslate(translate.TranslateOptions{
		Translators: translate.NewRegistry(),
		Secrets:     store,
		History:     translate.NewHistoryStore(filepath.Join(dir, translate.HistoryFileName), nil),
	})
	if err != nil {
		t.Fatalf("NewTranslate: %v", err)
	}
	qrStore := translate.NewQRHistoryStore(filepath.Join(dir, translate.QRHistoryFileName), nil)

	st, err := New(mygo.App, Deps{
		Panels:    panels,
		Secrets:   secrets,
		Translate: trSvc,
		QRHistory: qrStore,
		Version:   "test",
		Quit:      func() {},
	})
	if err != nil {
		t.Fatalf("New state: %v", err)
	}

	if !st.pageAvailable(presentation.PageTools) {
		t.Fatal("tools page should be available when translation or QR history exists")
	}
	tabs := st.availableToolsTabs()
	if len(tabs) != 2 || tabs[0].kind != toolsTabTranslation || tabs[1].kind != toolsTabQR {
		t.Fatalf("availableToolsTabs = %+v, want [translation, qr]", tabs)
	}
	if got := st.activeToolsTab(tabs); got != toolsTabTranslation {
		t.Fatalf("default activeToolsTab = %v, want translation", got)
	}
	st.selectToolsTab(toolsTabQR)
	if got := st.activeToolsTab(tabs); got != toolsTabQR {
		t.Fatalf("selected activeToolsTab = %v, want qr", got)
	}
}
