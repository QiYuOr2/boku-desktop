package ui

import (
	"boku/internal/panel"
	"boku/internal/presentation"
	"context"
	"errors"

	"github.com/egoist/mygo/ui"
)

type State struct {
	panelService           *panel.Panels
	host                   presentation.Host
	openSettings           func()
	gaugeMark, refreshMark *ui.SVG
	meta                   map[string]ProviderMeta
	dark, detailsOpen      bool
	loginNotices           map[string]string
	cliPathInputs          map[string]*string
	cliPathStatus          map[string]string
	device                 deviceLogin
}

type deviceLogin struct {
	providerID string
	generation int
	code       string
	url        string
	open       string
	busy       bool
	notice     string
}

func New(service *panel.Panels, host presentation.Host, open func(), gauge, refresh *ui.SVG, catalog map[string]ProviderMeta) *State {
	copied := make(map[string]ProviderMeta, len(catalog))
	for k, v := range catalog {
		copied[k] = v
	}
	return &State{
		panelService:  service,
		host:          host,
		openSettings:  open,
		gaugeMark:     gauge,
		refreshMark:   refresh,
		meta:          copied,
		loginNotices:  make(map[string]string),
		cliPathInputs: make(map[string]*string),
		cliPathStatus: make(map[string]string),
	}
}

func (s *State) ProviderMeta(providerID string) (ProviderMeta, bool) {
	if s == nil {
		return ProviderMeta{}, false
	}
	m, ok := s.meta[providerID]
	return m, ok
}

func (s *State) loginNoticeFor(providerID string) string {
	if s.loginNotices == nil {
		return ""
	}
	return s.loginNotices[providerID]
}

func (s *State) setLoginNotice(providerID, text string) {
	if s.loginNotices == nil {
		s.loginNotices = make(map[string]string)
	}
	if text == "" {
		delete(s.loginNotices, providerID)
		return
	}
	s.loginNotices[providerID] = text
}

func (s *State) Refresh() { s.host.Refresh() }

func (s *State) startCredentialLogin(providerID, name string) {
	s.setLoginNotice(providerID, "")
	s.Refresh()
	service, host := s.panelService, s.host
	go func() {
		err := service.StartCredentialLogin(providerID)
		host.OnMain(func() {
			if err != nil {
				s.setLoginNotice(providerID, loginFailure(err, name))
			} else {
				s.setLoginNotice(providerID, "已在终端里打开登录；完成后点刷新。")
			}
			s.Refresh()
		})
	}()
}

func (s *State) SettingsView(c *ui.Context) {
	if s.panelService == nil {
		return
	}
	for _, item := range s.panelService.OptionalPanels() {
		on := item.On
		label, note := s.switchCopy(item)
		presentation.SettingsDivider(c)
		presentation.SettingsRow(c, func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.GroupGap).Children(func() {
				ui.Column(c).Grow(1).Gap(float32(4)).Children(func() {
					ui.Text(c, label).FontSize(presentation.SizeBody).FontWeight(500).TextColor(presentation.ColorText).Wrap()
					if note != "" {
						ui.Text(c, note).FontSize(presentation.SizeSmall).TextColor(presentation.ColorTextMuted).Wrap().LineHeight(1.5)
					}
				})
				presentation.TactileSwitch(c, &on, label, func(next bool) { s.setPanelOn(item.Panel.ID, next) })
			})
			if item.Panel.ProviderID == "grok" && s.panelService.DeviceLoggedIn(item.Panel.ProviderID) {
				ui.Row(c).FillWidth().Children(func() {
					if button := presentation.CardButton(c, "退出 Grok 登录", presentation.ButtonSecondary); button.Clicked() {
						s.logoutDevice(item.Panel.ProviderID, item.Panel.ID)
					}
					ui.Spacer(c)
				})
			}
			if item.On && s.panelService.HasCLIPath(item.Panel.ProviderID) {
				s.cliPathSettingsBlock(c, item.Panel.ProviderID, item.Panel.ID)
			}
		})
	}
}

func (s *State) setPanelOn(id string, on bool) {
	err := s.panelService.SetPanelOn(context.Background(), id, on)
	text := "已关闭：悬浮窗不再显示它，也不再读取它的数据。"
	if err != nil {
		text = "开关没能写进设置文件：" + presentation.FriendlyError(err) + "（本次运行内已生效）"
	} else if on {
		text = "已开启：悬浮窗会重新显示它。"
	}
	s.host.Status(text)
	s.Refresh()
}

func (s *State) cliPathSettingsBlock(c *ui.Context, providerID, panelID string) {
	if s.cliPathInputs == nil {
		s.cliPathInputs = make(map[string]*string)
	}
	if s.cliPathStatus == nil {
		s.cliPathStatus = make(map[string]string)
	}
	inputPtr, initialized := s.cliPathInputs[providerID]
	if !initialized {
		custom, resolved, ok := s.panelService.CLIPath(providerID)
		val := custom
		inputPtr = &val
		s.cliPathInputs[providerID] = inputPtr
		if ok {
			s.cliPathStatus[providerID] = "已检测到：" + resolved
		} else {
			s.cliPathStatus[providerID] = "未检测到命令行工具，可填写完整路径后点击保存或重新扫描。"
		}
	}
	statusText := s.cliPathStatus[providerID]

	ui.Column(c).FillWidth().Gap(float32(6)).Padding(float32(4), 0, 0, 0).Children(func() {
		if statusText != "" {
			ui.Text(c, statusText).
				FontSize(float32(11.5)).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.ColorTextMuted).
				Wrap()
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.FieldGap).Children(func() {
			field := ui.TextInput(c, inputPtr).Placeholder("留空自动扫描，或填写 agy 可执行文件 / bin 目录路径").SingleLine()
			field.OnSubmit(func() { s.saveCLIPath(providerID, panelID, *inputPtr) })
			presentation.InputFrame(c, field).Grow(1).Font(presentation.MonoFontFamily)
			if presentation.DesignButton(c, "保存", presentation.ButtonSecondary).Shrink(0).Clicked() {
				s.saveCLIPath(providerID, panelID, *inputPtr)
			}
			if presentation.DesignButton(c, "重新扫描", presentation.ButtonSecondary).Shrink(0).Clicked() {
				s.rescanCLIPath(providerID, panelID)
			}
		})
	})
}

func (s *State) saveCLIPath(providerID, panelID, path string) {
	service, host := s.panelService, s.host
	go func() {
		resolved, ok, err := service.SetCLIPath(context.Background(), providerID, path)
		host.OnMain(func() {
			if err != nil {
				s.cliPathStatus[providerID] = "路径未写入设置文件：" + presentation.FriendlyError(err)
			} else if ok {
				s.cliPathStatus[providerID] = "已检测到：" + resolved
				s.setLoginNotice(providerID, "")
				s.RefreshPanelAsync(panelID, true)
			} else {
				s.cliPathStatus[providerID] = "未在该路径找到可执行文件，请检查路径或留空后点「重新扫描」。"
			}
			s.Refresh()
		})
	}()
}

func (s *State) rescanCLIPath(providerID, panelID string) {
	service, host := s.panelService, s.host
	go func() {
		resolved, ok := service.ScanCLIPath(providerID)
		host.OnMain(func() {
			if ok {
				s.cliPathStatus[providerID] = "已检测到：" + resolved
				s.setLoginNotice(providerID, "")
				s.RefreshPanelAsync(panelID, true)
			} else {
				s.cliPathStatus[providerID] = "重新扫描未找到 agy，请确认已安装或手动填写路径。"
			}
			s.Refresh()
		})
	}()
}

func (s *State) switchCopy(item panel.OptionalPanel) (string, string) {
	if meta, ok := s.meta[item.Panel.ProviderID]; ok && meta.SwitchLabel != "" {
		return meta.SwitchLabel, meta.SwitchNote
	}
	return item.Panel.Title, "关闭后悬浮窗不再显示它，也不再读取它的数据。"
}

func (s *State) startDeviceLogin(providerID, panelID string) {
	s.device.generation++
	generation := s.device.generation
	s.device.providerID = providerID
	s.device.busy = true
	s.device.notice = ""
	s.device.code = ""
	s.Refresh()
	service, host := s.panelService, s.host
	go func() {
		prompt, err := service.BeginDeviceLogin(context.Background(), providerID)
		if err != nil {
			host.OnMain(func() {
				if s.device.generation != generation {
					return
				}
				s.device.busy = false
				s.device.notice = presentation.FriendlyError(err)
				s.Refresh()
			})
			return
		}
		host.OnMain(func() {
			if s.device.generation != generation {
				return
			}
			s.device.code = prompt.UserCode
			s.device.url = prompt.VerificationURL
			s.device.open = prompt.VerificationURL
			s.Refresh()
		})
		err = service.FinishDeviceLogin(context.Background(), providerID)
		host.OnMain(func() {
			if s.device.generation != generation {
				return
			}
			s.device.busy = false
			s.device.code = ""
			if err != nil && !errors.Is(err, context.Canceled) {
				s.device.notice = presentation.FriendlyError(err)
				s.Refresh()
				return
			}
			s.device.notice = ""
			if err == nil {
				s.RefreshPanelAsync(panelID, true)
				return
			}
			s.Refresh()
		})
	}()
}

func (s *State) cancelDeviceLogin(providerID string) {
	s.device.generation++
	s.device.busy = false
	s.device.code = ""
	s.device.notice = ""
	s.panelService.CancelDeviceLogin(providerID)
	s.Refresh()
}

func (s *State) logoutDevice(providerID, panelID string) {
	s.cancelDeviceLogin(providerID)
	service, host := s.panelService, s.host
	go func() {
		err := service.LogoutDeviceLogin(context.Background(), providerID)
		host.OnMain(func() {
			if err != nil {
				s.host.Status("退出登录没能写进凭据文件：" + presentation.FriendlyError(err))
			} else {
				s.host.Status("已退出 Grok 登录。")
			}
			s.RefreshPanelAsync(panelID, true)
		})
	}()
}
