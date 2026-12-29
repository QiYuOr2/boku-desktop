package ui

import (
	"boku/internal/domain"
	"boku/internal/presentation"
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/egoist/mygo/ui"
)

// 同一版本通知复用固定 ID，避免重复。
const NoticeID = "boku-update-ready"

func downloadingLine(state domain.UpdateState) string {
	return DownloadingLine(state)
}

func updateMenuLabel(state domain.UpdateState) (label string, show bool) {
	return MenuLabel(state)
}

func updateNotice(state domain.UpdateState) (title, body string) {
	return Notice(state)
}

func updateVersion(version string) string {
	return Version(version)
}

// 服务可从任意 goroutine 回调；状态和通知仅在主线程处理。
func (s *State) onUpdateChanged() { s.host.OnMain(s.RefreshReadyUpdate) }

func (s *State) RefreshReadyUpdate() {
	state := s.UpdateState()
	s.NoteReadyUpdate(state)
}

func (s *State) UpdateState() domain.UpdateState {
	if s.updates == nil {
		return domain.UpdateState{Status: domain.UpdateUnsupported}
	}
	return s.updates.State()
}

// 更新检查不得阻塞主线程。
func (s *State) StartUpdateCheck() {
	updates := s.updates
	if updates == nil {
		return
	}
	go func() {
		if err := updates.Check(context.Background()); err != nil {
			if errors.Is(err, domain.ErrUpdateUnsupported) {
				// 开发版和包管理构建不支持自更新，无需记录。
				return
			}
			slog.Info("the update check did not finish", "error", err)
		}
	}()
}

// 安装会写入文件并重启，必须异步执行。
func (s *State) InstallUpdate() {
	updates := s.updates
	if updates == nil {
		return
	}
	go func() {
		if err := updates.Install(context.Background()); err != nil {
			slog.Warn("the update could not be installed", "error", err)
			s.host.Refresh()
		}
	}()
}

// 仅通知本次运行中首次就绪的版本；该方法只在主线程调用，无需加锁。
func (s *State) NoteReadyUpdate(state domain.UpdateState) {
	if s.updates == nil || state.Status != domain.UpdateReady {
		return
	}
	version := updateVersion(state.Version)
	// 每个版本只通知一次。无名版本的就绪更新也只能通知一次，因为此时没有别的
	// 东西能把它与第一次通知区分开。
	notified := version
	if notified == "" {
		notified = updateNotifiedWithoutVersion
	}
	if s.updateNotified == notified {
		return
	}
	s.updateNotified = notified
	if s.notifier == nil || !s.notifier.Supported() {
		return
	}
	title, body := updateNotice(state)
	s.notifier.Notify(NoticeID, title, body, s.openSettings)
}

// updateNotifiedWithoutVersion 在 updateNotified 中代表一条无名版本的就绪更新
// 通知。它不会与真实版本冲突：版本经 updateVersion 处理，会裁剪且不会生成此值。
const updateNotifiedWithoutVersion = "\x00"

// PanelInfo 是设置页「软件更新」内嵌面板的纯展示摘要。把文案移出视图，使状态与版本映射
// 可直接单元测试，而不依赖像素或窗口。
type PanelInfo struct {
	Current string
	Latest  string
	Status  string
	Notes   string
	Loading bool
	Percent int
	HasPct  bool
}

func PanelState(state domain.UpdateState, current string) PanelInfo {
	cur := updateVersionOrDev(current)
	version := updateVersion(state.Version)
	notes := strings.TrimSpace(state.Notes)
	switch state.Status {
	case domain.UpdateChecking:
		return PanelInfo{Current: cur, Latest: "正在获取", Status: "正在获取最新版本…", Loading: true}
	case domain.UpdateDownloading:
		if version == "" {
			version = "正在准备"
		}
		pct, hasPct := state.Percent()
		return PanelInfo{
			Current: cur,
			Latest:  version,
			Status:  downloadingLine(state),
			Loading: true,
			Percent: pct,
			HasPct:  hasPct,
		}
	case domain.UpdateUpToDate:
		return PanelInfo{Current: cur, Latest: cur, Status: "已是最新版本"}
	case domain.UpdateReady:
		if version == "" {
			version = "已找到新版本"
		}
		return PanelInfo{Current: cur, Latest: version, Status: "新版本已准备就绪", Notes: notes}
	case domain.UpdateFailed:
		status := "检查更新失败"
		if state.Detail != "" {
			status = "检查更新失败：" + state.Detail
		}
		return PanelInfo{Current: cur, Latest: "未能获取", Status: status}
	case domain.UpdateUnsupported:
		return PanelInfo{Current: cur, Latest: "不可用", Status: "当前构建不支持自动更新"}
	default:
		return PanelInfo{Current: cur, Latest: "尚未获取", Status: "等待检查更新"}
	}
}

// UpdateSectionView 将自动更新与手动检查直接内嵌在设置 →「关于」页中，不使用弹窗。
func (s *State) UpdateSectionView(c *ui.Context) {
	if s.updates == nil {
		return
	}
	state := s.UpdateState()
	info := PanelState(state, s.version)

	presentation.SettingsGroup(c, "软件更新", func() {
		presentation.SettingsRow(c, func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.GroupGap).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(float32(4)).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(float32(6)).Children(func() {
						if info.Loading {
							ui.Spinner(c)
						} else {
							presentation.InstrumentDot(c, updateStatusDot(state.Status))
						}
						ui.Text(c, info.Status).
							FontSize(presentation.SizeBody).
							FontWeight(500).
							TextColor(updateStatusInk(state.Status)).
							Wrap()
					})
					ui.Row(c).AlignItems(ui.Center).Gap(float32(12)).Children(func() {
						ui.Text(c, "当前 "+info.Current).
							FontSize(presentation.SizeSmall).
							Font(presentation.MonoFontFamily).
							TextColor(presentation.ColorTextMuted).
							SingleLine()
						ui.Text(c, "最新 "+info.Latest).
							FontSize(presentation.SizeSmall).
							Font(presentation.MonoFontFamily).
							TextColor(presentation.ColorTextMuted).
							SingleLine()
					})
				})

				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(presentation.FieldGap).Children(func() {
					switch state.Status {
					case domain.UpdateReady:
						if button := presentation.DesignButton(c, "重启并更新", presentation.ButtonPrimary); button.Clicked() {
							s.InstallUpdate()
						}
					case domain.UpdateFailed:
						if button := presentation.DesignButton(c, "重试", presentation.ButtonSecondary); button.Clicked() {
							s.StartUpdateCheck()
						}
					case domain.UpdateChecking:
						presentation.DesignButton(c, "检查中…", presentation.ButtonSecondary).Disabled(true)
					case domain.UpdateDownloading:
						presentation.DesignButton(c, "下载中…", presentation.ButtonSecondary).Disabled(true)
					case domain.UpdateUnsupported:
						// 不支持自更新的构建不展示无效操作按钮。
					default:
						if button := presentation.DesignButton(c, "检查更新", presentation.ButtonSecondary); button.Clicked() {
							s.StartUpdateCheck()
						}
					}
				})
			})

			if state.Status == domain.UpdateDownloading && info.HasPct {
				ui.Column(c).Key("update-progress").FillWidth().Padding(float32(4), 0, 0, 0).Transition(presentation.RevealTransition()).Children(func() {
					presentation.ProgressBar(c, int64(info.Percent), presentation.ColorBrand, info.Status, "下载进度")
				})
			}
		})

		if state.Status == domain.UpdateReady && info.Notes != "" {
			ui.Column(c).Key("update-notes-block").FillWidth().Transition(presentation.RevealTransition()).Children(func() {
				presentation.SettingsDivider(c)
				presentation.SettingsRowCompact(c, func() {
					ui.Column(c).FillWidth().Gap(float32(4)).Children(func() {
						ui.Text(c, "更新说明").
							FontSize(presentation.SizeSmall).
							FontWeight(600).
							TextColor(presentation.ColorTextMuted).
							SingleLine()
						ui.Text(c, info.Notes).
							FontSize(presentation.SizeSmall).
							TextColor(presentation.ColorTextBody).
							Wrap().
							LineHeight(1.5)
					})
				})
			})
		}

		if state.Status != domain.UpdateUnsupported {
			presentation.SettingsDivider(c)
			presentation.SettingsKVRow(c, "自动检查", "启动 1 分钟后首次检查，之后每 24 小时自动检查", false)
		}
	})
}

func updateStatusDot(status domain.UpdateStatus) ui.Color {
	switch status {
	case domain.UpdateUpToDate:
		return presentation.ColorSuccess
	case domain.UpdateReady, domain.UpdateChecking, domain.UpdateDownloading:
		return presentation.ColorBrand
	case domain.UpdateFailed:
		return presentation.ColorDanger
	default:
		return presentation.ColorTextFaint
	}
}

func updateStatusInk(status domain.UpdateStatus) ui.Color {
	switch status {
	case domain.UpdateFailed:
		return presentation.ColorDanger
	default:
		return presentation.ColorText
	}
}

func updateVersionOrDev(version string) string {
	if version = updateVersion(version); version != "" {
		return version
	}
	return "dev"
}
