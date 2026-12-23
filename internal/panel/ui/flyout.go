package ui

import (
	"github.com/egoist/mygo/ui"
	"strconv"

	"boku/internal/domain"
	"boku/internal/panel"
	"boku/internal/presentation"
)

// flyoutPanelBody 按视觉稿 1:1 绘制悬浮窗统一额度卡内的一行：
// 数值类（DeepSeek）首行左标题右金额 + 比例条 + 紧凑底行；额度类（Codex/Grok）首行左标题右窗口与百分比 + 细进度条。
func (s *State) flyoutPanelBody(c *ui.Context, view panel.View) {
	if view.NeedsCredentials() || !view.HasSnapshot {
		ui.Column(c).FillWidth().Gap(float32(7)).Children(func() {
			s.panelHead(c, view, false)
			if IsQuota(view) {
				s.quotaBody(c, view, false, 0)
				return
			}
			s.cardNumbers(c, view, false)
		})
		return
	}
	if IsQuota(view) {
		s.flyoutQuotaRow(c, view)
		return
	}
	if IsEnergy(view) {
		s.flyoutEnergyRow(c, view)
		return
	}
	s.flyoutBalanceRow(c, view)
}

func (s *State) flyoutBalanceRow(c *ui.Context, view panel.View) {
	mark := s.providerMark(view.Panel.ProviderID)
	ui.Column(c).FillWidth().Gap(float32(7)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(float32(7)).Children(func() {
				if mark.SVG != nil {
					ui.Box(c).Size(float32(20), float32(20)).Radius(float32(4)).
						Background(presentation.ColorField).Border(1, presentation.ColorBorder).Center().Shrink(0).
						Children(func() {
							ui.Icon(c, mark.SVG).Size(float32(12), float32(12)).TextColor(presentation.ColorText)
						})
				}
				ui.Text(c, s.shortPanelTitle(view.Panel)).
					FontSize(presentation.SizeQuickName).
					FontWeight(600).
					TextColor(presentation.PanelInk).
					SingleLine()
			})
			ui.Spacer(c)
			if len(view.Metrics) > 0 {
				balanceNumberSized(c, view, view.Metrics[0], float32(18))
			}
		})
		details := orderedBalanceMetrics(view.Metrics)
		if primaryShare, ok := balancePrimaryShare(view); ok {
			balanceRatioBar(c, primaryShare, mark.Bar)
		}
		if len(details) >= 2 {
			left := details[0]
			right := details[1]
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, shortMetricLabel(left)+" "+formatMetric(view.Snapshot, left)).
					FontSize(presentation.SizeQuickTiny).
					Font(presentation.MonoFontFamily).
					TextColor(presentation.PanelFaint).
					SingleLine()
				ui.Spacer(c)
				ui.Text(c, shortMetricLabel(right)+" "+formatMetric(view.Snapshot, right)).
					FontSize(presentation.SizeQuickTiny).
					Font(presentation.MonoFontFamily).
					TextColor(presentation.PanelFaint).
					SingleLine()
			})
		}
		if view.Err != nil {
			presentation.Notice(c, presentation.NoteDanger, presentation.FriendlyError(view.Err))
		}
		if message := view.Snapshot.Message; message != "" {
			presentation.Notice(c, presentation.NotePlain, message)
		}
	})
}

func (s *State) flyoutQuotaRow(c *ui.Context, view panel.View) {
	mark := s.providerMark(view.Panel.ProviderID)
	used, known := Used(view)
	pctText := "—"
	if known {
		pctText = strconv.FormatInt(used, 10) + "%"
	}
	line := quotaTitle(read(view), view.Snapshot.ObservedAt)
	windows := readWindows(view)
	ui.Column(c).FillWidth().Gap(float32(5)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(6)).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(float32(7)).Children(func() {
				if mark.SVG != nil {
					ui.Box(c).Size(float32(20), float32(20)).Radius(float32(4)).
						Background(presentation.ColorField).Border(1, presentation.ColorBorder).Center().Shrink(0).
						Children(func() {
							ui.Icon(c, mark.SVG).Size(float32(12), float32(12)).TextColor(presentation.ColorText)
						})
				}
				ui.Text(c, s.shortPanelTitle(view.Panel)).
					FontSize(presentation.SizeQuickName).
					FontWeight(600).
					TextColor(presentation.PanelInk).
					SingleLine()
				if plan := Account(view); plan != "" {
					presentation.IndexTag(c, plan)
				}
			})
			ui.Spacer(c)
			ui.Text(c, pctText).FontSize(float32(14)).FontWeight(700).Font(presentation.MonoFontFamily).TextColor(presentation.PanelInk).SingleLine().Shrink(0)
		})
		if line != "" {
			ui.Text(c, compactQuotaLine(line)).FontSize(float32(10)).Font(presentation.MonoFontFamily).TextColor(presentation.PanelFaint).SingleLine()
		}
		presentation.ProgressBar(c, used, mark.Bar, pctText, "已用额度")
		for _, extra := range windows[1:] {
			if !extra.hasLeft {
				continue
			}
			extraUsed := 100 - extra.remaining
			extraPct := strconv.FormatInt(extraUsed, 10) + "%"
			ui.Column(c).FillWidth().Gap(float32(4)).Padding(float32(3), 0, 0, 0).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, quotaTitle(extra, view.Snapshot.ObservedAt)).FontSize(float32(10.5)).Font(presentation.MonoFontFamily).TextColor(presentation.PanelFaint).SingleLine()
					ui.Spacer(c)
					ui.Text(c, extraPct).FontSize(float32(11)).FontWeight(600).Font(presentation.MonoFontFamily).TextColor(presentation.PanelInk).SingleLine().Shrink(0)
				})
				presentation.ProgressBar(c, extraUsed, presentation.ColorText, extraPct, "附加周期已用额度")
			})
		}
		if view.Err != nil {
			presentation.Notice(c, presentation.NoteDanger, presentation.FriendlyError(view.Err))
		}
		if message := view.Snapshot.Message; message != "" {
			presentation.Notice(c, presentation.NotePlain, message)
		}
	})
}

func (s *State) shortPanelTitle(p domain.Panel) string {
	if s != nil {
		if meta, ok := s.meta[p.ProviderID]; ok && meta.ShortTitle != "" {
			return meta.ShortTitle
		}
	}
	return p.Title
}

func shortMetricLabel(m domain.Metric) string {
	switch m.Key {
	case "toppedUpMinor", "topped_up":
		return "充值"
	case "grantedMinor", "granted":
		return "赠金"
	default:
		return m.Label
	}
}
