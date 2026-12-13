package ui

import (
	"github.com/egoist/mygo/ui"

	"boku/internal/domain"
	"boku/internal/panel"
	"boku/internal/presentation"
)

// cardNumbers 只绘制卡片确实拥有的内容：空状态（无凭据、无快照、失败）给出操作提示
// 而非数字；有快照时在悬浮窗折叠明细，在主窗口看板中直接展开明细。
func (s *State) cardNumbers(c *ui.Context, view panel.View, alwaysExpand bool) {
	switch {
	case view.NeedsCredentials():
		ui.Column(c).FillWidth().Gap(float32(10)).Children(func() {
			presentation.Notice(c, presentation.NotePlain, "还没有配置凭据。配置后即可读取面板数据。")
			actionRow(c, "去配置", s.openSettings)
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
		balance(c, view, &s.detailsOpen, alwaysExpand, s.providerMark(view.Panel.ProviderID).Bar)
	}

	// 刷新失败时数字仍留在屏幕上：旧答案只要标明是旧的，就比没有好；
	// 标题行会说明失败原因并提供重试。
	if view.Err != nil && view.HasSnapshot {
		presentation.Notice(c, presentation.NoteDanger, presentation.FriendlyError(view.Err))
	}
	if message := view.Snapshot.Message; message != "" {
		presentation.Notice(c, presentation.NotePlain, message)
	}
}

// balance 绘制面板的数字：主窗口看板与悬浮窗统一平铺展示双段比例条与紧凑明细，
// 充值余额固定排在左侧并取实色品牌蓝，赠送余额排在右侧并取柔化浅色。
func balance(c *ui.Context, view panel.View, detailsOpen *bool, alwaysExpand bool, barColor ui.Color) {
	if len(view.Metrics) == 0 {
		return
	}
	headline := view.Metrics[0]
	details := orderedBalanceMetrics(view.Metrics)
	rows := make([]metricRow, 0, len(details))
	for _, metric := range details {
		rows = append(rows, metricRow{
			label: shortMetricLabel(metric),
			value: formatMetric(view.Snapshot, metric),
		})
	}
	_ = detailsOpen
	_ = alwaysExpand

	ui.Column(c).FillWidth().Gap(float32(10)).Children(func() {
		balanceHeadline(c, view, headline, nil, true)
		if len(rows) == 0 {
			return
		}
		ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
			if primaryShare, ok := balancePrimaryShare(view); ok {
				balanceRatioBar(c, primaryShare, barColor)
			}
			compactMetricPair(c, rows, barColor)
		})
	})
}

// orderedBalanceMetrics 把明细指标按「充值在前、赠金在后」排序，避免与 provider 定义顺序耦合导致颜色反置。
func orderedBalanceMetrics(metrics []domain.Metric) []domain.Metric {
	if len(metrics) <= 1 {
		return nil
	}
	rest := metrics[1:]
	out := make([]domain.Metric, 0, len(rest))
	for _, m := range rest {
		if m.Key == "toppedUpMinor" || m.Key == "topped_up" {
			out = append(out, m)
		}
	}
	for _, m := range rest {
		if m.Key == "grantedMinor" || m.Key == "granted" {
			out = append(out, m)
		}
	}
	for _, m := range rest {
		if m.Key != "toppedUpMinor" && m.Key != "topped_up" && m.Key != "grantedMinor" && m.Key != "granted" {
			out = append(out, m)
		}
	}
	return out
}

func balancePrimaryShare(view panel.View) (int64, bool) {
	details := orderedBalanceMetrics(view.Metrics)
	if len(view.Metrics) < 3 || len(details) < 2 {
		return 0, false
	}
	totalObs, okTotal := view.Snapshot.Observation(view.Metrics[0].Key)
	firstObs, okFirst := view.Snapshot.Observation(details[0].Key)
	if !okTotal || !okFirst {
		return 0, false
	}
	total, okT := totalObs.Value.Number()
	first, okF := firstObs.Value.Number()
	if !okT || !okF || total <= 0 {
		return 0, false
	}
	pct := (first*100 + total/2) / total
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct, true
}

func balanceRatioBar(c *ui.Context, primaryPct int64, primaryColor ui.Color) {
	ui.Row(c).
		FillWidth().
		Height(float32(presentation.BarHeight)).
		Radius(999).
		Background(presentation.ColorTrack).
		Gap(float32(2)).
		Children(func() {
			if primaryPct > 0 {
				ui.Box(c).
					Grow(float32(primaryPct)).
					FillHeight().
					Radius(999).
					Background(primaryColor)
			}
			if rem := 100 - primaryPct; rem > 0 {
				ui.Box(c).
					Grow(float32(rem)).
					FillHeight().
					Radius(999).
					Background(presentation.DeepSeekTint)
			}
		})
}

func compactMetricPair(c *ui.Context, rows []metricRow, primaryColor ui.Color) {
	if len(rows) == 2 {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(12)).Children(func() {
			metricLegendItem(c, primaryColor, rows[0])
			ui.Spacer(c)
			metricLegendItem(c, presentation.DeepSeekTint, rows[1])
		})
		return
	}
	metricRows(c, rows)
}

func metricLegendItem(c *ui.Context, dot ui.Color, row metricRow) {
	ui.Row(c).AlignItems(ui.Center).Gap(float32(5)).Children(func() {
		ui.Box(c).Size(float32(6), float32(6)).Radius(float32(3)).Shrink(0).Background(dot)
		ui.Text(c, row.label+" "+row.value).
			FontSize(presentation.SizeQuickFine).
			TextColor(presentation.PanelBody).
			SingleLine()
	})
}

func balanceHeadline(c *ui.Context, view panel.View, headline domain.Metric, detailsOpen *bool, compactLabel bool) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Children(func() {
		ui.Column(c).Gap(float32(2)).Children(func() {
			if !compactLabel {
				ui.Text(c, headline.Label).
					FontSize(presentation.SizeQuickFine).
					TextColor(presentation.PanelFaint).
					SingleLine()
			}
			balanceNumber(c, view, headline)
		})
		ui.Spacer(c)
		if detailsOpen != nil {
			disclosure(c, "明细", detailsOpen)
		}
	})
}

// balanceNumber 显示数字本身；当 provider 提供官网链接时，数字同时是跳转入口。
// 它带有指针光标与悬停时的品牌绿，让这个动作不至于被忽略。
func balanceNumber(c *ui.Context, view panel.View, headline domain.Metric) {
	balanceNumberSized(c, view, headline, presentation.SizeQuickNumber)
}

func balanceNumberSized(c *ui.Context, view panel.View, headline domain.Metric, fontSize float32) {
	number := formatMetric(view.Snapshot, headline)
	if view.UsageURL == "" {
		ui.Text(c, number).
			FontSize(fontSize).
			FontWeight(600).
			Font("monospace").
			TextColor(presentation.PanelNumber).
			SingleLine()
		return
	}
	button := ui.ButtonBase(c).
		Label("查看" + headline.Label + "明细").
		Tooltip("在官网查看明细").
		Cursor(ui.CursorPointer)
	button.Children(func() {
		text := ui.Text(c, number).
			FontSize(fontSize).
			FontWeight(600).
			Font("monospace").
			SingleLine()
		if button.Hovered() || button.Focused() {
			text.TextColor(presentation.ColorBrand)
		} else {
			text.TextColor(presentation.PanelNumber)
		}
	})
	if button.Clicked() {
		// 由系统打开链接，这里不等待结果；浏览器打不开不是本窗口的失败。
		c.OpenURL(view.UsageURL)
	}
}

// disclosure 是展开/收起标题下方各行的控件：一个标签加一个小箭头，
// 指针、Enter 和空格均可切换。它画在被展开内容的同一行上，而不是其上方——
// ui.Collapsible 做不到这点，因为它的触发器与面板同处一列。
func disclosure(c *ui.Context, label string, open *bool) {
	button := ui.ButtonBase(c).Focusable().Cursor(ui.CursorPointer).
		Role(ui.RoleDisclosure).Expanded(*open).
		Radius(float32(4)).
		Padding(float32(2), float32(6)).
		AlignItems(ui.Center).Gap(float32(2))
	switch {
	case button.Pressed():
		button = button.Background(presentation.PanelPress)
	case button.Hovered() || button.Focused():
		button = button.Background(presentation.PanelField)
	}
	button.Children(func() {
		ink := presentation.PanelFaint
		if button.Hovered() || button.Focused() {
			ink = presentation.ColorBrand
		}
		ui.Text(c, label).FontSize(presentation.SizeQuickFine).TextColor(ink).SingleLine()
		presentation.DisclosureArrow(c, turn(*open), ink)
	})
	if button.Clicked() {
		*open = !*open
	}
}

// cardDisclosure 是翻译卡片用的 disclosure：它上报点击而不翻转标志位，
// 因为卡片高度随内容变化，展开方需要重新请求测量它的帧。
func cardDisclosure(c *ui.Context, label string, open bool) bool {
	button := ui.ButtonBase(c).Focusable().Cursor(ui.CursorPointer).
		Role(ui.RoleDisclosure).Expanded(open).
		Radius(999).Padding(float32(2), float32(8)).
		AlignItems(ui.Center).Gap(float32(4))
	switch {
	case button.Pressed():
		button = button.Background(presentation.ColorActive)
	case button.Hovered():
		button = button.Background(presentation.ColorHover)
	}
	button.Children(func() {
		ui.Text(c, label).FontSize(presentation.SizeSmall).TextColor(presentation.ColorTextMuted).SingleLine()
		presentation.DisclosureArrow(c, turn(open), presentation.ColorTextMuted)
	})
	return button.Clicked()
}

func turn(open bool) float32 {
	if open {
		return 90
	}
	return 0
}
