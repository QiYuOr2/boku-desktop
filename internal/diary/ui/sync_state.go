package ui

import (
	"boku/internal/diary"
	"context"
	"strings"
	"time"
)

// SyncViewSummary 是看板顶栏等只读视图所需的云同步实时摘要（纯内存读取，不碰磁盘或网络）。
type SyncViewSummary struct {
	Configured    bool
	LoggedIn      bool
	Syncing       bool
	PendingCount  int
	ConflictCount int
	LastSyncedAt  *time.Time
	HasError      bool
}

// SyncSummary 返回当前内存中的云同步状态摘要。
func (s *State) SyncSummary() SyncViewSummary {
	if s == nil || s.svc == nil {
		return SyncViewSummary{}
	}
	st := s.sync.status
	return SyncViewSummary{
		Configured:    st.Configured,
		LoggedIn:      st.LoggedIn,
		Syncing:       s.sync.syncing,
		PendingCount:  st.PendingCount,
		ConflictCount: st.ConflictCount,
		LastSyncedAt:  st.LastSyncedAt,
		HasError:      s.sync.messageWarn && s.sync.message != "",
	}
}

func (s *State) SaveDiarySettings() {
	if s.svc == nil {
		return
	}
	if err := s.svc.UpdateSettings(context.Background(), s.sync.draftSettings); err != nil {
		s.sync.settingsMsg = "设置无效，请检查服务地址（需 http:// 或 https://）与地点长度。"
		s.sync.settingsWarn = true
		s.host.Refresh()
		return
	}
	s.sync.draftSettings = s.svc.Settings()
	s.sync.settingsMsg = "已保存。"
	s.sync.settingsWarn = false
	s.ReloadSyncStatusLocal()
	s.host.Refresh()
}

func (s *State) SendLoginCode() {
	if s.svc == nil || s.sync.busy {
		return
	}
	email := strings.TrimSpace(s.sync.emailInput)
	if email == "" || !strings.Contains(email, "@") {
		s.sync.message = "请输入有效的邮箱地址。"
		s.sync.messageWarn = true
		s.host.Refresh()
		return
	}
	s.sync.busy = true
	s.sync.message = ""
	s.sync.messageWarn = false
	s.host.Refresh()

	go func() {
		err := s.svc.SendLoginCode(context.Background(), email)
		s.host.OnMain(func() {
			s.sync.busy = false
			if err != nil {
				s.sync.message = diary.SyncUserMessage(err)
				s.sync.messageWarn = true
			} else {
				s.sync.awaitingCode = true
				s.sync.message = "验证码已发送至邮箱。"
				s.sync.messageWarn = false
			}
			s.host.Refresh()
		})
	}()
}

func (s *State) CompleteLogin() {
	if s.svc == nil || s.sync.busy {
		return
	}
	email := strings.TrimSpace(s.sync.emailInput)
	code := strings.TrimSpace(s.sync.codeInput)
	deviceName := strings.TrimSpace(s.sync.deviceNameInput)
	if code == "" {
		s.sync.message = "请输入 6 位验证码。"
		s.sync.messageWarn = true
		s.host.Refresh()
		return
	}
	s.sync.busy = true
	s.sync.message = ""
	s.sync.messageWarn = false
	s.host.Refresh()

	go func() {
		err := s.svc.Login(context.Background(), email, code, deviceName)
		s.host.OnMain(func() {
			s.sync.busy = false
			if err != nil {
				s.sync.message = diary.SyncUserMessage(err)
				s.sync.messageWarn = true
			} else {
				s.sync.awaitingCode = false
				s.sync.codeInput = ""
				s.sync.message = "登录成功。"
				s.sync.messageWarn = false
				s.ReloadSyncSettings()
				s.TriggerAutoSync(true)
				if s.onSyncTriggered != nil {
					s.onSyncTriggered()
				}
			}
			s.host.Refresh()
		})
	}()
}

func (s *State) CancelLogin() {
	s.sync.awaitingCode = false
	s.sync.codeInput = ""
	s.sync.message = ""
	s.host.Refresh()
}

func (s *State) SyncNow() {
	s.runSync(true, true)
	if s.onSyncTriggered != nil {
		s.onSyncTriggered()
	}
}

// TriggerAutoSync 发起一次静默自动同步；窗口处于编辑态时跳过，避免写作期间高频同步。
func (s *State) TriggerAutoSync(force bool) {
	s.runSync(false, force)
}

func (s *State) runSync(manual, force bool) {
	if s.svc == nil || s.sync.stopped {
		return
	}
	if !manual {
		if s.mode == modeEditor && s.sync.windowOpen {
			return
		}
		if !s.sync.status.LoggedIn || !s.sync.status.Configured {
			s.ReloadSyncStatusLocal()
			if !s.sync.status.LoggedIn || !s.sync.status.Configured {
				return
			}
		}
		if !force && !s.sync.lastSyncAt.IsZero() && s.now().Sub(s.sync.lastSyncAt) < s.sync.cooldown {
			return
		}
	}
	if s.sync.syncing {
		if force || manual {
			s.sync.pendingFollowUp = true
		}
		return
	}
	s.sync.syncing = true
	if manual {
		s.sync.message = ""
		s.sync.messageWarn = false
	}
	s.host.Refresh()

	go func() {
		summary, err := s.svc.SyncNow(context.Background())
		s.host.OnMain(func() {
			s.sync.syncing = false
			s.sync.lastSyncAt = s.now()
			if manual {
				if err != nil {
					s.sync.message = diary.SyncUserMessage(err)
					s.sync.messageWarn = true
				} else if summary.Conflicts > 0 {
					s.sync.message = "同步完成，有冲突待处理。"
					s.sync.messageWarn = true
				} else {
					s.sync.message = "同步完成。"
					s.sync.messageWarn = false
				}
			}
			if manual || summary.Pulled > 0 || summary.DownloadedAttachments > 0 || summary.Pushed > 0 || summary.Conflicts > 0 {
				s.Reload()
			} else {
				s.ReloadSyncStatusLocal()
				s.host.Refresh()
			}
			if manual {
				s.ReloadSyncSettings()
			}
			if s.sync.pendingFollowUp {
				s.sync.pendingFollowUp = false
				if !s.sync.stopped && !(s.mode == modeEditor && s.sync.windowOpen) {
					s.TriggerAutoSync(true)
				}
			}
		})
	}()
}

func (s *State) RequestLogout() {
	if s.svc == nil || s.sync.busy {
		return
	}
	if !s.sync.confirmLogout {
		s.sync.confirmLogout = true
		s.host.Refresh()
		return
	}
	s.sync.confirmLogout = false
	s.sync.busy = true
	s.sync.message = ""
	s.host.Refresh()

	go func() {
		err := s.svc.Logout(context.Background())
		s.host.OnMain(func() {
			s.sync.busy = false
			if err != nil {
				s.sync.message = diary.SyncUserMessage(err)
				s.sync.messageWarn = true
			} else {
				s.sync.devices = nil
				s.sync.message = "已退出登录，本地日记已保留。"
				s.sync.messageWarn = false
			}
			s.ReloadSyncSettings()
		})
	}()
}

func (s *State) RequestRevokeDevice(deviceID string) {
	if s.svc == nil || s.sync.busy {
		return
	}
	if s.sync.confirmRevokeID != deviceID {
		s.sync.confirmRevokeID = deviceID
		s.host.Refresh()
		return
	}
	s.sync.confirmRevokeID = ""
	s.sync.busy = true
	s.sync.message = ""
	s.host.Refresh()

	go func() {
		err := s.svc.RevokeDevice(context.Background(), deviceID)
		s.host.OnMain(func() {
			s.sync.busy = false
			if err != nil {
				s.sync.message = diary.SyncUserMessage(err)
				s.sync.messageWarn = true
			} else {
				s.sync.message = "设备已撤销。"
				s.sync.messageWarn = false
			}
			s.ReloadSyncSettings()
		})
	}()
}

func (s *State) RequestResolveKeepCloud(entityID string) {
	if s.svc == nil || s.sync.busy {
		return
	}
	if s.sync.confirmKeepCloudID != entityID {
		s.sync.confirmKeepCloudID = entityID
		s.sync.confirmKeepLocalID = ""
		s.host.Refresh()
		return
	}
	s.sync.confirmKeepCloudID = ""
	s.sync.busy = true
	s.host.Refresh()

	go func() {
		err := s.svc.ResolveConflictKeepCloud(context.Background(), entityID)
		s.host.OnMain(func() {
			s.sync.busy = false
			if err != nil {
				s.sync.message = diary.SyncUserMessage(err)
				s.sync.messageWarn = true
			} else {
				s.sync.message = "已保留云端版本。"
				s.sync.messageWarn = false
			}
			s.Reload()
			s.ReloadSyncSettings()
			if err == nil {
				s.TriggerAutoSync(true)
			}
		})
	}()
}

func (s *State) RequestResolveKeepLocalAsNew(entityID string) {
	if s.svc == nil || s.sync.busy {
		return
	}
	if s.sync.confirmKeepLocalID != entityID {
		s.sync.confirmKeepLocalID = entityID
		s.sync.confirmKeepCloudID = ""
		s.host.Refresh()
		return
	}
	s.sync.confirmKeepLocalID = ""
	s.sync.busy = true
	s.host.Refresh()

	go func() {
		_, err := s.svc.ResolveConflictKeepLocalAsNew(context.Background(), entityID)
		s.host.OnMain(func() {
			s.sync.busy = false
			if err != nil {
				s.sync.message = diary.SyncUserMessage(err)
				s.sync.messageWarn = true
			} else {
				s.sync.message = "本地内容已另存为新日记，原条目已同步为云端版本。"
				s.sync.messageWarn = false
			}
			s.Reload()
			s.ReloadSyncSettings()
			if err == nil {
				s.TriggerAutoSync(true)
			}
		})
	}()
}
