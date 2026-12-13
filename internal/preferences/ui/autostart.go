package ui

import (
	"boku/internal/presentation"
	"errors"
	"log/slog"

	"github.com/egoist/mygo/ui"

	"boku/internal/platform/autostart"
)

// 本文件实现开机自启：设置 → 通用里的开关及其状态来源。
//
// 它不属于 Boku 自己的设置，settings.json 里没有对应键：是否开机启动由系统掌握，
// 在 Boku 文件里再存一份会变成第二份真相并漂移。状态在设置窗口打开、获焦、应用回到前台
// 及切换开关时向平台读取一次并缓存，避免滚动与悬停帧里反复触发 macOS SMAppService XPC。
// 读写都是本地的（一个注册表值或一个系统登录项），因此开关在按下的那一帧就地作答，
// 不经过网络设置那样的后台 goroutine。

// autostartStatus 是设置页在开关下方显示的内容：上次操作的结果，或没有开关可操作的原因。
type autostartStatus struct {
	text string
	kind presentation.NoteKind
}

type autostartSnapshot struct {
	known   bool
	on      bool
	enabled bool
	status  autostartStatus
}

// autostartLauncher 构造开关要写入的开机启动项。当前进程的可执行文件路径在运行期内不变，
// 缓存一次避免每帧重复 os.Executable / EvalSymlinks。
//
// Windows 记下程序和「由系统启动」标记；macOS 登记应用包并忽略这两项。
// 仍传 Label，是为了让 macOS 管理器找到旧机制写下的 launch agent。
func (s *State) autostartLauncher() (autostart.Launcher, error) {
	if s.launcherCached {
		return s.launcher, s.launcherErr
	}
	exe, err := autostart.BinaryPath()
	s.launcherCached = true
	if err != nil {
		s.launcherErr = err
		return autostart.Launcher{}, err
	}
	s.launcher = autostart.Launcher{
		Label: autostartIdentifier,
		Name:  "Boku",
		Exe:   exe,
		Arg:   autostart.OpenedAtLoginArg,
	}
	return s.launcher, nil
}

// RefreshAutostart 重新向平台读取开机自启状态；结果变化时通知宿主重绘。
// 应在打开设置窗口、设置窗口获焦或应用回到前台时调用，而不是在视图帧中调用。
func (s *State) RefreshAutostart() {
	if s == nil || s.autostart == nil {
		return
	}
	prev := s.autostartCache
	next := s.readAutostart()
	if prev.known && prev != next {
		s.host.Refresh()
	}
}

func (s *State) readAutostart() autostartSnapshot {
	if s.autostart == nil {
		s.autostartCache = autostartSnapshot{known: true}
		return s.autostartCache
	}
	launcher, err := s.autostartLauncher()
	if err != nil {
		s.autostartCache = autostartSnapshot{
			known:  true,
			status: autostartStatus{text: "找不到程序本身：" + presentation.FriendlyError(err), kind: presentation.NoteDanger},
		}
		return s.autostartCache
	}
	on, err := s.autostart.Read(launcher)
	switch {
	case errors.Is(err, autostart.ErrUnsupported):
		s.autostartCache = autostartSnapshot{
			known:  true,
			status: autostartStatus{text: autostartUnsupportedNote, kind: presentation.NotePlain},
		}
	case errors.Is(err, autostart.ErrNeedsApproval):
		s.autostartCache = autostartSnapshot{
			known:   true,
			enabled: true,
			status:  autostartStatus{text: autostartApprovalNote, kind: presentation.NotePlain},
		}
	case err != nil:
		s.autostartCache = autostartSnapshot{
			known:  true,
			status: autostartStatus{text: "读不到开机启动的状态：" + presentation.FriendlyError(err), kind: presentation.NoteDanger},
		}
	default:
		s.autostartCache = autostartSnapshot{
			known:   true,
			on:      on,
			enabled: true,
			status:  s.autostartStatus,
		}
	}
	return s.autostartCache
}

// autostartState 返回通用区绘制所需的缓存状态；首次绘制尚未刷新时按需读一次平台。
func (s *State) autostartState() (on, enabled bool, status autostartStatus) {
	if s.autostart == nil {
		return false, false, autostartStatus{}
	}
	if !s.autostartCache.known {
		s.readAutostart()
	}
	return s.autostartCache.on, s.autostartCache.enabled, s.autostartCache.status
}

// setAutostart 打开或关闭开机自启，并给出系统的回答。写入后立即向平台重读一次，
// 因此系统拒绝的写入会显示为旧状态加一行原因，而不是开关动了、启动却没发生。
func (s *State) setAutostart(on bool) {
	if s.autostart == nil {
		return
	}
	launcher, err := s.autostartLauncher()
	if err == nil {
		if on {
			err = s.autostart.Start(launcher)
		} else {
			err = s.autostart.Stop(launcher)
		}
	}
	if err != nil {
		slog.Warn("the login start could not be changed", "on", on, "error", err)
		switch {
		case errors.Is(err, autostart.ErrNeedsApproval):
			s.autostartStatus = autostartStatus{text: autostartApprovalNote, kind: presentation.NotePlain}
		case errors.Is(err, autostart.ErrNotInstalled):
			s.autostartStatus = autostartStatus{text: autostartNotInstalledNote, kind: presentation.NoteDanger}
		default:
			s.autostartStatus = autostartStatus{text: "没能改成开机启动：" + presentation.FriendlyError(err), kind: presentation.NoteDanger}
		}
		s.readAutostart()
		s.host.Refresh()
		return
	}
	slog.Info("the login start was changed", "on", on)
	s.autostartStatus = autostartStatus{}
	s.readAutostart()
	s.host.Refresh()
}

// 平台没有 Boku 能登记的开机启动方式时显示。这是平台事实而非用户失败，故以普通样式呈现。
const autostartUnsupportedNote = "这个平台没有 Boku 能登记的开机启动方式。"

// 系统里存在登录项但用户在其中关闭了它时显示。开关保持关闭（这是系统的回答），
// 提示行说明去哪里重新允许。
const autostartApprovalNote = "系统里的登录项已被关闭；请在「系统设置 > 通用 > 登录项与扩展」中允许 Boku。"

// 应用不在「应用程序」文件夹时显示：登录项会指向下一次登录时不存在的程序，故拒绝。
const autostartNotInstalledNote = "请先把 Boku 放进「应用程序」文件夹，再打开开机启动。"

// autostartLabel 是开关的文案。
const autostartLabel = "开机自动启动"

// autostartIdentifier 是应用标识，也是旧 macOS 机制写 launch agent 时用的 label。
// 现在的管理器只用它来在首次读取时找到并删除那个旧文件，避免升级后残留两个登录项。
//
// Windows 不用它：Run 值以程序命名，已经是 Boku 或 Boku Dev。
const autostartIdentifier = "com.boku.app"

// autostartSwitch 绘制开关及其下方提示行。
//
// 平台没有开机启动方式时不画禁用开关：提示行说明情况，且完全没有复选框。
// 一个点不动的复选框等于声称有东西可点，而实际上没有。
func (s *State) autostartSwitch(c *ui.Context) {
	on, enabled, status := s.autostartState()
	if !enabled && status.text == "" {
		return
	}
	presentation.SettingsDivider(c)
	if enabled {
		presentation.SettingsRow(c, func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.GroupGap).Children(func() {
				ui.Text(c, autostartLabel).FontSize(presentation.SizeBody).FontWeight(500).TextColor(presentation.ColorText).SingleLine().Grow(1)
				presentation.TactileSwitch(c, &on, autostartLabel, func(next bool) { s.setAutostart(next) })
			})
			if status.text != "" {
				presentation.Notice(c, status.kind, status.text)
			}
		})
		return
	}
	presentation.SettingsRow(c, func() {
		presentation.Notice(c, status.kind, status.text)
	})
}
