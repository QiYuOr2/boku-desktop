package app

import (
	"github.com/egoist/mygo/ui"

	"boku/internal/presentation"
)

func (s *State) diarySection(c *ui.Context, head *ui.Handle) {
	s.useDesign(c)
	if s.diaryUI != nil {
		s.diaryUI.SettingsView(c, head)
	}
}

func (s *State) cloudSyncSection(c *ui.Context, head *ui.Handle) {
	s.useDesign(c)
	if s.diaryUI != nil {
		s.diaryUI.SyncSettingsView(c, head, s.cloudMark)
	}
}

func (s *State) openDiary() {
	if s.diaryUI == nil {
		return
	}
	s.openMainPage(presentation.PageDiary)
}

func (s *State) openDiarySettings() {
	s.openMainPage(presentation.PageSettings)
	if s.diaryUI != nil {
		s.diaryUI.ReloadSyncSettings()
	}
	s.settingsInstant = true
	s.openSettingsSection(sectionDiary)
}

func (s *State) openCloudSyncSettings() {
	s.openMainPage(presentation.PageSettings)
	if s.diaryUI != nil {
		s.diaryUI.ReloadSyncSettings()
	}
	s.settingsInstant = true
	s.openSettingsSection(sectionCloudSync)
}

// StartDiaryAutoSync 在应用就绪后安排日记云同步的初始自动拉取。
func (s *State) StartDiaryAutoSync() {
	if s.diaryUI != nil {
		s.diaryUI.StartAutoSync()
	}
}

// FlushDiary 在退出应用前落盘未保存修改并尽力推送待同步日记。
func (s *State) FlushDiary() {
	if s.diaryUI != nil {
		s.diaryUI.ShutdownBeforeQuit()
	}
}
