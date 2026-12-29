package ui

import (
	"time"

	"github.com/egoist/mygo/ui"

	"boku/internal/domain"
	"boku/internal/kit"
	"boku/internal/panel"
	"boku/internal/presentation"
)

func (s *State) QuickView(c *ui.Context, dark bool) {
	s.dark = dark
	panels := s.panelService.List()
	if len(panels) == 0 {
		presentation.QuickBlock(c, func() {
			ui.Text(c, "还没有面板。").FontSize(presentation.SizeBody).TextColor(presentation.ColorTextMuted)
		})
		return
	}
	for index, listed := range panels {
		if index > 0 {
			presentation.QuickDivider(c)
		}
		s.panelBlock(c, s.panelService.View(listed.ID))
	}
}

func (s *State) ProviderMark(id string) presentation.PanelMark { return s.providerMark(id) }

func (s *State) Block(c *ui.Context, panelID string, dark bool) {
	s.dark = dark
	c.Key(panelID)
	presentation.QuickBlock(c, func() {
		s.panelBody(c, s.panelService.View(panelID), false, 0)
	})
}

// Content 只绘制面板内部内容（不含 QuickBlock 外框），供主窗口看板在 Bento 卡片内复用。
func (s *State) Content(c *ui.Context, panelID string, dark bool) {
	s.ContentSized(c, panelID, dark, 0)
}

// ContentSized 按看板卡片当前高度自适应调整多窗口额度卡片的排版密度（2 行紧凑不裁剪，3+ 行均匀舒展）。
func (s *State) ContentSized(c *ui.Context, panelID string, dark bool, cardHeight float32) {
	s.dark = dark
	c.Key("content-" + panelID)
	s.panelBody(c, s.panelService.View(panelID), true, cardHeight)
}

func (s *State) panelBlock(c *ui.Context, view panel.View) {
	presentation.QuickBlock(c, func() {
		s.panelBody(c, view, false, 0)
	})
}

func (s *State) panelBody(c *ui.Context, view panel.View, expanded bool, cardHeight float32) {
	if !expanded {
		s.flyoutPanelBody(c, view)
		return
	}
	activeWindows := countActiveWindows(view)
	compactMulti := IsQuota(view) && activeWindows >= 3 && cardHeight > 0 && cardHeight <= 165
	tallMulti := IsQuota(view) && activeWindows >= 3 && cardHeight > 165

	outerGap := float32(presentation.Space2)
	if compactMulti {
		outerGap = float32(presentation.Space1)
	} else if tallMulti {
		outerGap = float32(presentation.Space3)
	}

	ui.Column(c).Fill().Gap(outerGap).Children(func() {
		s.panelHead(c, view, true)
		body := ui.Column(c).FillWidth().Grow(1)
		if tallMulti {
			body = body.Padding(float32(4), 0, float32(2), 0)
		} else {
			body = body.Justify(ui.Center)
		}
		body.Children(func() {
			if IsQuota(view) {
				s.quotaBody(c, view, true, cardHeight)
				return
			}
			if IsEnergy(view) {
				s.energyBody(c, view)
				return
			}
			s.cardNumbers(c, view, true)
		})
	})
}

// panelHead 是区块首行：图标与名称，右侧是数据时间与刷新入口。
// 额度区块在紧凑悬浮窗里会把首条窗口标题紧贴在头部下；主窗口宽画布下改由 quotaBody 统一排版进度条，避免顶部拥挤底部留白。
func (s *State) panelHead(c *ui.Context, view panel.View, expanded bool) {
	ui.Column(c).FillWidth().Gap(float32(2)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(float32(7)).Children(func() {
				mark := s.providerMark(view.Panel.ProviderID)
				if mark.SVG != nil {
					ui.Box(c).Size(float32(22), float32(22)).Radius(float32(4)).
						Background(presentation.ColorField).
						Border(1, presentation.ColorBorder).
						Center().Shrink(0).
						Children(func() {
							ui.Icon(c, mark.SVG).Size(float32(13), float32(13)).TextColor(presentation.ColorText)
						})
				}
				ui.Text(c, s.shortPanelTitle(view.Panel)).
					FontSize(presentation.SizeQuickName).
					FontWeight(600).
					TextColor(presentation.PanelInk).
					SingleLine()
				if IsQuota(view) {
					if plan := Account(view); plan != "" {
						presentation.IndexTag(c, plan)
					}
				}
			})
			ui.Spacer(c)
			s.freshness(c, view)
		})
		if !IsQuota(view) || expanded {
			return
		}
		parts, used := quotaTitleParts(read(view), view.Snapshot.ObservedAt), ""
		if share, ok := Used(view); ok {
			used = usedPercentLabel(share, true)
		}
		if len(parts) == 0 && used == "" {
			return
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			if len(parts) > 0 {
				quotaMetaRow(c, parts, presentation.SizeQuickFine, true)
			} else {
				ui.Spacer(c)
			}
			if used != "" {
				// 与进度条同源的百分比：单看进度条看不出已经用掉多少。
				ui.Text(c, used).
					FontSize(presentation.SizeQuickFine).
					TextColor(presentation.PanelFaint).
					SingleLine().
					Shrink(0)
			}
		})
	})
}

var (
	deepseekBlue = ui.Hex("#4D6BFE")
	// deepseekBar 是深色页面上进度条用的同色品牌蓝：进度条与其中的小数字是
	// 画在页面上、而非瓦片内，因此需要更亮的蓝。
	deepseekBar = ui.Hex("#7C93FF")
	codexBlack  = ui.Hex("#111111")
)

// providerMark 描述区块标记的绘制方式：provider 自己的图形、底瓦色、图形色，
// 以及该区块内进度条的颜色。图形用应用自带资源，瓦片用 provider 自己的品牌色。
// 没有资源的 provider 使用应用的中性仪表占位图。
func (s *State) providerMark(providerID string) presentation.PanelMark {
	if meta, ok := s.meta[providerID]; ok && meta.Mark.SVG != nil {
		return meta.Mark
	}
	return presentation.PanelMark{SVG: s.gaugeMark, Tile: presentation.ColorMuted, Ink: presentation.ColorTextMuted, Bar: presentation.ColorTextMuted}
}

func actionRow(c *ui.Context, label string, run func()) {
	ui.Row(c).FillWidth().Gap(float32(8)).Children(func() {
		if button := presentation.DesignButton(c, label, presentation.ButtonSecondary); button.Clicked() && run != nil {
			run()
		}
		ui.Spacer(c)
	})
}

// freshness 显示数据有多旧；若保留旧快照但最新刷新失败，则改为紧凑警告徽标：
// 悬停提示失败原因、点击直接重试，不再把红字挤在卡片底部破坏布局。
func (s *State) freshness(c *ui.Context, view panel.View) {
	switch {
	case view.HasSnapshot && view.Err != nil:
		s.staleWarningBadge(c, view, Clock(view.FetchedAt))
	case view.HasSnapshot && view.Stale:
		ui.Row(c).AlignItems(ui.Center).Gap(float32(5)).Shrink(0).Children(func() {
			presentation.InstrumentDot(c, presentation.ColorWarning)
			ui.Text(c, Clock(view.FetchedAt)).
				FontSize(float32(10.5)).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.ColorWarning).
				SingleLine()
		})
	case view.HasSnapshot:
		ui.Row(c).AlignItems(ui.Center).Gap(float32(5)).Shrink(0).Children(func() {
			presentation.InstrumentDot(c, presentation.ColorSuccess)
			ui.Text(c, Clock(view.FetchedAt)).
				FontSize(float32(10.5)).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.PanelFaint).
				SingleLine()
		})
	}
}

// staleWarningBadge 绘制卡片头部右上角的紧凑警告标记（悬停展示报错详情，点击立即重试）。
func (s *State) staleWarningBadge(c *ui.Context, view panel.View, clock string) {
	tip := presentation.FriendlyError(view.Err) + "（点击重试）"
	btn := ui.ButtonBase(c).
		Label(tip).
		Tooltip(tip).
		Height(float32(20)).
		Padding(0, float32(6)).
		Radius(float32(4)).
		Background(presentation.ColorWarningFill).
		Border(1, presentation.ColorWarningBorder).
		AlignItems(ui.Center).
		Gap(float32(4)).
		Shrink(0).
		Transition(presentation.HoverTransition).
		Cursor(ui.CursorPointer)
	switch {
	case btn.Pressed():
		btn = btn.Background(presentation.ColorWarningPressed)
	case btn.Hovered() || btn.Focused():
		btn = btn.Background(presentation.ColorWarningHover)
	}
	btn = presentation.ApplyPressFeedback(btn)
	btn.Children(func() {
		ui.Text(c, "!").
			FontSize(float32(10.5)).
			FontWeight(700).
			Font(presentation.MonoFontFamily).
			TextColor(presentation.ColorWarning).
			SingleLine()
		if clock != "" {
			ui.Text(c, clock).
				FontSize(float32(10)).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.ColorWarning).
				SingleLine()
		}
	})
	if btn.Clicked() {
		s.RefreshPanelAsync(view.Panel.ID, true)
	}
}

func metricRows(c *ui.Context, rows []metricRow) {
	ui.Column(c).FillWidth().Gap(float32(2)).Children(func() {
		for _, row := range rows {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, row.label).FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelFaint)
				ui.Spacer(c)
				ui.Text(c, row.value).FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelInk).SingleLine()
			})
		}
	})
}

type metricRow struct {
	label string
	value string
}

// formatMetric 显示一个观测值。快照里没有的指标显示为破折号而非 0：
// 0 是一个答案，破折号才表示没有答案。
func formatMetric(snapshot domain.Snapshot, metric domain.Metric) string {
	observation, ok := snapshot.Observation(metric.Key)
	if !ok {
		return "—"
	}
	number, ok := observation.Value.Number()
	if !ok {
		return "—"
	}
	currency, err := snapshot.MetricCurrency(metric)
	if err != nil {
		return "—"
	}
	return kit.FormatMoney(number, currency, metric.Precision)
}

func Clock(at time.Time) string {
	if at.IsZero() {
		return "—"
	}
	return at.Local().Format("15:04")
}
