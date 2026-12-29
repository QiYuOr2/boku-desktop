package ui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"boku/internal/presentation"
	"boku/internal/tokensci"
)

// QuickView 在托盘悬浮窗中绘制紧凑单行 Tokens.ci 摘要区块，保持 1–3 秒速览密度。
func (s *State) QuickView(c *ui.Context, mark *ui.SVG) {
	if s.svc == nil {
		return
	}
	data, hasData, fetchedAt, loading, lastErr := s.svc.View()
	period := s.svc.Period()
	periodTag := "近30天"
	switch period {
	case tokensci.PeriodYear:
		periodTag = "近1年"
	case tokensci.PeriodAll:
		periodTag = "全部"
	}

	presentation.QuickBlock(c, func() {
		ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(6)).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(float32(7)).Children(func() {
					if mark != nil {
						ui.Box(c).Size(float32(20), float32(20)).Radius(float32(4)).
							Background(presentation.ColorField).Border(1, presentation.ColorBorder).Center().Shrink(0).
							Children(func() {
								ui.Icon(c, mark).Size(float32(12), float32(12)).TextColor(presentation.ColorText)
							})
					}
					ui.Text(c, "Tokens").
						FontSize(presentation.SizeQuickName).
						FontWeight(600).
						TextColor(presentation.PanelInk).
						SingleLine()
					presentation.IndexTag(c, periodTag)
					if hasData && lastErr != nil {
						s.warningBadge(c, lastErr, time.Time{})
					}
				})
				ui.Spacer(c)
				switch {
				case !hasData && loading:
					ui.Spinner(c)
				case hasData:
					summary := tokensci.Summarize(data, period, time.Now())
					ui.Text(c, tokensci.FormatTokens(summary.TotalTokens)).
						FontSize(float32(16)).
						FontWeight(700).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.PanelNumber).
						SingleLine()
				}
			})

			switch {
			case !hasData && lastErr != nil:
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
					ui.Text(c, presentation.FriendlyError(lastErr)).
						FontSize(presentation.SizeQuickTiny).
						TextColor(presentation.ColorDanger).
						Grow(1).MinWidth(0).Wrap()
					if presentation.TextAction(c, "重试", presentation.ColorTextMuted).Shrink(0).Clicked() {
						s.RefreshAsync(true)
					}
				})
			case hasData:
				summary := tokensci.Summarize(data, period, time.Now())
				bd := summary.Breakdown
				segments := []breakdownSegment{
					{label: "缓存", count: bd.CacheRead + bd.CacheWrite, color: presentation.ColorBrand},
					{label: "输入", count: bd.Input, color: ui.Hex("#3B82F6")},
					{label: "输出", count: bd.Output, color: presentation.ColorSuccess},
					{label: "推理", count: bd.Reasoning, color: ui.Hex("#8B5CF6")},
				}
				drawBreakdownMeter(c, segments, bd.Total(), float32(6))
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(10)).Children(func() {
						ui.Text(c, tokensci.FormatUSDMinor(summary.TotalCostMinor)).
							FontSize(presentation.SizeQuickTiny).
							Font(presentation.MonoFontFamily).
							TextColor(presentation.PanelFaint).
							SingleLine()
						ui.Text(c, fmt.Sprintf("活跃 %d 天", summary.ActiveDays)).
							FontSize(presentation.SizeQuickTiny).
							Font(presentation.MonoFontFamily).
							TextColor(presentation.PanelFaint).
							SingleLine()
					})
					ui.Spacer(c)
					if !fetchedAt.IsZero() {
						ui.Text(c, fetchedAt.Local().Format("15:04")).
							FontSize(presentation.SizeQuickTiny).
							Font(presentation.MonoFontFamily).
							TextColor(presentation.PanelFaint).
							SingleLine()
					}
				})
			}
		})
	})
}
