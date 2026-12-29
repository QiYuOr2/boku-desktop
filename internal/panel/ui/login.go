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
		return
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
		label := usedPercentLabel(used, known)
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
				parts := formatQuotaWindowParts(quotaTitleParts(read(view), view.Snapshot.ObservedAt), compactMulti)
				ui.Column(c).FillWidth().Gap(rowGap).Children(func() {
					align := ui.End
					if compactMulti {
						align = ui.Center
					}
					ui.Row(c).FillWidth().AlignItems(align).Gap(float32(8)).Children(func() {
						if len(parts) > 0 {
							quotaMetaRow(c, parts, float32(10), true)
						} else {
							ui.Spacer(c)
						}
						quotaUsedText(c, used, known, primaryFont, 700, -0.3)
					})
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
				extraPct := usedPercentLabel(extraUsed, true)
				extraParts := formatQuotaWindowParts(quotaTitleParts(extra, view.Snapshot.ObservedAt), compactMulti)
				ui.Column(c).FillWidth().Gap(rowGap).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
						if len(extraParts) > 0 {
							quotaMetaRow(c, extraParts, float32(10), true)
						} else {
							ui.Spacer(c)
						}
						quotaUsedText(c, extraUsed, true, extraFont, 600, 0)
					})
					presentation.ProgressBarSized(c, extraUsed, presentation.ColorText, barHeight, extraPct, "附加周期已用额度")
				})
			}
		})
	}

	// 刷新失败且保留旧快照时，错误改由卡片右上角警告徽标悬停展示并支持点击重试，不在底部挤压正文。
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
func quotaUsedText(c *ui.Context, used int64, known bool, valueSize float32, weight int, tracking float32) {
	labelSize := float32(10)
	gap := float32(3)
	if valueSize >= 14 {
		labelSize = 10.5
	}
	if valueSize >= 16 {
		gap = 4
	}
	valueText := "—"
	if known {
		valueText = strconv.FormatInt(used, 10) + "%"
	}
	ui.Row(c).AlignItems(ui.Baseline).Gap(gap).Shrink(0).Children(func() {
		ui.Text(c, "已用").FontSize(labelSize).TextColor(presentation.PanelFaint).SingleLine()
		num := ui.Text(c, valueText).
			FontSize(valueSize).
			FontWeight(weight).
			Font(presentation.MonoFontFamily).
			TextColor(presentation.PanelInk).
			SingleLine()
		if tracking != 0 {
			num.LetterSpacing(tracking)
		}
	})
}

func formatQuotaWindowParts(parts []string, ultraCompact bool) []string {
	if len(parts) == 0 {
		return nil
	}
	totalLen := 0
	for _, p := range parts {
		totalLen += len(p)
	}
	compact := totalLen > 28
	out := make([]string, len(parts))
	for i, p := range parts {
		switch {
		case ultraCompact:
			p = strings.ReplaceAll(p, "下次重置 ", "")
		case compact:
			p = strings.ReplaceAll(p, "下次重置 ", "重置 ")
			p = strings.ReplaceAll(p, " / ", "/")
		}
		out[i] = p
	}
	return out
}

func quotaMetaRow(c *ui.Context, parts []string, fontSize float32, grow bool) {
	row := ui.Row(c).AlignItems(ui.Center).Gap(float32(8)).Clip()
	if grow {
		row = row.Grow(1).MinWidth(0)
	} else {
		row = row.FillWidth()
	}
	row.Children(func() {
		for i, part := range parts {
			txt := ui.Text(c, part).
				FontSize(fontSize).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.PanelFaint).
				SingleLine()
			if i == len(parts)-1 {
				txt.MinWidth(0)
			} else {
				txt.Shrink(0)
			}
		}
	})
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
