package ui

import (
	"errors"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"boku/internal/domain"
	"boku/internal/panel"
	"boku/internal/presentation"
)

// quotaBody 绘制额度：进度条及其代表的数字，无可绘制内容时给出后续操作。
//
// 进度条填充的是「已用」而非「剩余」：面板指标是剩余份额（见 provider 合约 §7），
// 随窗口消耗而增长的进度条更符合直觉。失败、空结果和未知窗口都不画填充，
// 这样「已用 0%」是一个答案，而不是缺失的答案。
func (s *State) quotaBody(c *ui.Context, view panel.View, expanded bool, cardHeight float32) {
	switch {
	case view.NeedsCredentials():
		if s.panelService.HasDeviceLogin(view.Panel.ProviderID) {
			s.deviceLogin(c, view)
			return
		}
		if !s.panelService.HasCredentialSource(view.Panel.ProviderID) {
			ui.Column(c).FillWidth().Gap(float32(10)).Children(func() {
				presentation.Notice(c, presentation.NotePlain, "还没有配置凭据。配置后即可读取面板数据。")
				actionRow(c, "去配置", s.openSettings)
			})
			return
		}
		ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
			notice := s.loginNoticeFor(view.Panel.ProviderID)
			if notice != "" {
				presentation.Notice(c, presentation.NoteDanger, notice)
			} else {
				presentation.Notice(c, presentation.NotePlain, "未检测到本机登录状态，请先完成登录。")
			}
			s.loginAction(c, view)
		})
	case view.Err != nil && !view.HasSnapshot:
		ui.Column(c).FillWidth().Gap(float32(10)).Children(func() {
			presentation.Notice(c, presentation.NoteDanger, presentation.FriendlyError(view.Err))
			actionRow(c, "重试", func() { s.RefreshPanelAsync(view.Panel.ID, true) })
		})
	case !view.HasSnapshot:
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "正在获取…").FontSize(presentation.SizeBody).TextColor(presentation.ColorTextMuted)
		})
	default:
		used, known := Used(view)
		label := "—"
		if known {
			label = strconv.FormatInt(used, 10) + "%"
		}
		mark := s.providerMark(view.Panel.ProviderID)
		windows := readWindows(view)
		activeCount := countActiveWindows(view)
		compactMulti := expanded && activeCount >= 3 && cardHeight > 0 && cardHeight <= 165
		tallMulti := expanded && activeCount >= 3 && cardHeight > 165

		barGap := float32(8)
		barHeight := float32(presentation.BarHeight)
		rowGap := float32(5)
		primaryFont := float32(18)
		extraFont := float32(12)
		switch {
		case compactMulti:
			barGap = 5
			barHeight = 6
			rowGap = 2
			primaryFont = 12.5
			extraFont = 11.5
		case tallMulti:
			barGap = 12
			rowGap = 5
			primaryFont = 16
			extraFont = 12
		case expanded:
			barGap = 10
		}

		stack := ui.Column(c).FillWidth().Gap(barGap)
		if tallMulti {
			stack = stack.Grow(1).Justify(ui.SpaceBetween)
		}
		stack.Children(func() {
			if expanded {
				line := formatQuotaWindowLine(quotaTitle(read(view), view.Snapshot.ObservedAt), compactMulti)
				ui.Column(c).FillWidth().Gap(rowGap).Children(func() {
					if line != "" || known {
						align := ui.End
						if compactMulti {
							align = ui.Center
						}
						ui.Row(c).FillWidth().AlignItems(align).Gap(float32(8)).Children(func() {
							if line != "" {
								ui.Text(c, line).FontSize(float32(10)).Font(presentation.MonoFontFamily).TextColor(presentation.PanelFaint).SingleLine().Grow(1).MinWidth(0)
							}
							if known {
								ui.Text(c, label).FontSize(primaryFont).FontWeight(700).Font(presentation.MonoFontFamily).LetterSpacing(-0.3).TextColor(presentation.PanelInk).SingleLine().Shrink(0)
							}
						})
					}
					presentation.ProgressBarSized(c, used, mark.Bar, barHeight, label, "已用额度")
				})
			} else {
				presentation.ProgressBar(c, used, mark.Bar, label, "已用额度")
			}
			for _, extra := range windows[1:] {
				if !extra.hasLeft {
					continue
				}
				extraUsed := 100 - extra.remaining
				extraPct := strconv.FormatInt(extraUsed, 10) + "%"
				extraLine := formatQuotaWindowLine(quotaTitle(extra, view.Snapshot.ObservedAt), compactMulti)
				ui.Column(c).FillWidth().Gap(rowGap).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
						ui.Text(c, extraLine).FontSize(float32(10)).Font(presentation.MonoFontFamily).TextColor(presentation.PanelFaint).SingleLine().Grow(1).MinWidth(0)
						ui.Text(c, extraPct).
							FontSize(extraFont).FontWeight(600).Font(presentation.MonoFontFamily).TextColor(presentation.PanelInk).SingleLine().Shrink(0)
					})
					presentation.ProgressBarSized(c, extraUsed, presentation.ColorText, barHeight, extraPct, "附加周期已用额度")
				})
			}
		})
	}

	// 刷新失败时进度条仍留在屏幕上：旧答案只要标明是旧的，就比没有好。
	if view.Err != nil && view.HasSnapshot {
		presentation.Notice(c, presentation.NoteDanger, presentation.FriendlyError(view.Err))
	}
	if message := view.Snapshot.Message; message != "" {
		presentation.Notice(c, presentation.NotePlain, message)
	}
	if !view.NeedsCredentials() {
		if notice := s.loginNoticeFor(view.Panel.ProviderID); notice != "" {
			presentation.Notice(c, presentation.NotePlain, notice)
		}
	}
}

func (s *State) deviceLogin(c *ui.Context, view panel.View) {
	if s.device.open != "" {
		page := s.device.open
		s.device.open = ""
		c.OpenURL(page)
	}
	ui.Column(c).FillWidth().Gap(float32(10)).Children(func() {
		if s.device.busy && s.device.providerID == view.Panel.ProviderID && s.device.code != "" {
			presentation.Notice(c, presentation.NotePlain, "在验证页输入 "+s.device.code+"，完成后这里会自己刷新。")
			ui.Row(c).FillWidth().Gap(float32(8)).Children(func() {
				if s.device.url != "" {
					if button := presentation.DesignButton(c, "打开验证页", presentation.ButtonPrimary); button.Clicked() {
						c.OpenURL(s.device.url)
					}
				}
				if button := presentation.DesignButton(c, "取消", presentation.ButtonSecondary); button.Clicked() {
					s.cancelDeviceLogin(view.Panel.ProviderID)
				}
				ui.Spacer(c)
			})
		} else if s.device.busy && s.device.providerID == view.Panel.ProviderID {
			presentation.Notice(c, presentation.NotePlain, "正在向 xAI 申请验证码…")
		} else {
			presentation.Notice(c, presentation.NotePlain, "登录 Grok 后查看订阅额度。令牌只发给 auth.x.ai 和 cli-chat-proxy.grok.com。")
			ui.Row(c).FillWidth().Gap(float32(8)).Children(func() {
				if button := presentation.DesignButton(c, "登录 Grok", presentation.ButtonPrimary); button.Clicked() {
					s.startDeviceLogin(view.Panel.ProviderID, view.Panel.ID)
				}
				ui.Spacer(c)
			})
		}
		if s.device.notice != "" {
			presentation.Notice(c, presentation.NoteDanger, s.device.notice)
		}
	})
}

// loginAction 通往额度面板所需的登录：启动该工具自己的登录，或打开其文档。
func (s *State) loginAction(c *ui.Context, view panel.View) {
	name := s.providerName(view.Panel.ProviderID)
	ui.Row(c).FillWidth().Gap(float32(8)).Children(func() {
		if button := presentation.DesignButton(c, "登录 "+name, presentation.ButtonPrimary); button.Clicked() {
			s.startCredentialLogin(view.Panel.ProviderID, name)
		}
		if button := presentation.DesignButton(c, "查看说明", presentation.ButtonSecondary); button.Clicked() {
			if descriptor, err := s.panelService.Descriptor(view.Panel.ProviderID); err == nil && descriptor.DocsURL != "" {
				c.OpenURL(descriptor.DocsURL)
			}
		}
		ui.Spacer(c)
	})
}

// providerName 返回 provider 的显示名，用于界面文案；名称属于 provider 而非本文件。
func (s *State) providerName(providerID string) string {
	if descriptor, err := s.panelService.Descriptor(providerID); err == nil && strings.TrimSpace(descriptor.DisplayName) != "" {
		return descriptor.DisplayName
	}
	return "这个数据源"
}

// startCredentialLogin 启动凭据来源的登录，并在按钮处报告结果，
// 而不是把失败静默吞掉。
//
// 该工作在主线程之外运行：macOS 上查找 CLI 需要询问用户的登录 shell，可能耗时；
// 点击回调必须立即返回，绝不能等待其它进程。
// loginFailure 说明登录为何无法启动，措辞指向按钮对应的服务。
func formatQuotaWindowLine(line string, ultraCompact bool) string {
	if ultraCompact {
		return strings.ReplaceAll(line, "下次重置 ", "")
	}
	return compactQuotaLine(line)
}

func countActiveWindows(view panel.View) int {
	if !view.HasSnapshot || !IsQuota(view) {
		return 0
	}
	n := 0
	for _, w := range readWindows(view) {
		if w.hasLeft {
			n++
		}
	}
	return n
}

func compactQuotaLine(line string) string {
	if len(line) <= 32 {
		return line
	}
	s := strings.ReplaceAll(line, "下次重置 ", "重置 ")
	s = strings.ReplaceAll(s, " / ", "/")
	return s
}

func loginFailure(err error, name string) string {
	switch {
	case errors.Is(err, domain.ErrLoginCommandMissing):
		return "没有找到 " + name + " 的命令行工具：先安装它，再回来点这里。"
	case errors.Is(err, domain.ErrLoginUnsupported):
		return "这个平台没有可以打开登录的终端：请在终端里手动完成 " + name + " 的登录。"
	default:
		return presentation.FriendlyError(err)
	}
}
