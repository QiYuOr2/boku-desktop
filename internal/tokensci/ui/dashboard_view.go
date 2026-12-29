package ui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	contract "boku/internal/contract/tokensci"
	"boku/internal/presentation"
	"boku/internal/tokensci"
)

var periodOrder = []tokensci.Period{tokensci.PeriodMonth, tokensci.PeriodYear, tokensci.PeriodAll}
var periodLabels = []string{"月", "年", "全部"}

// DashboardView 在主窗口 Bento 网格中绘制 Tokens.ci「月 / 年 / 全部」用量卡片，
// 自适应卡片宽高且绝不触发卡片内部滚动。
func (s *State) DashboardView(c *ui.Context, mark *ui.SVG, cardWidth, cardHeight float32) {
	if s.svc == nil {
		return
	}
	data, hasData, fetchedAt, loading, lastErr := s.svc.View()
	period := s.svc.Period()
	username := s.svc.Username()
	compact := cardHeight > 0 && cardHeight <= 165

	gap := float32(10)
	if compact {
		gap = 6
	}
	ui.Column(c).Fill().Gap(gap).Children(func() {
		s.dashboardHeader(c, mark, username, period, hasData, fetchedAt, loading, lastErr)

		switch {
		case !hasData && lastErr != nil:
			ui.Column(c).FillWidth().Grow(1).Justify(ui.Center).Gap(float32(8)).Children(func() {
				presentation.Notice(c, presentation.NoteDanger, presentation.FriendlyError(lastErr))
				ui.Row(c).FillWidth().Children(func() {
					if presentation.CardButton(c, "重试", presentation.ButtonSecondary).Clicked() {
						s.RefreshAsync(true)
					}
					ui.Spacer(c)
				})
			})
		case !hasData:
			ui.Row(c).FillWidth().Grow(1).AlignItems(ui.Center).Gap(float32(8)).Children(func() {
				ui.Spinner(c)
				ui.Text(c, "正在读取 Tokens 用量…").FontSize(presentation.SizeSmall).TextColor(presentation.ColorTextMuted)
			})
		default:
			summary := tokensci.Summarize(data, period, time.Now())
			s.dashboardHeadline(c, username, summary, compact)
			ui.Box(c).FillWidth().Grow(1).MinHeight(0).Clip().Children(func() {
				switch period {
				case tokensci.PeriodYear:
					s.yearHeatmap(c, summary, cardWidth, cardHeight, compact)
				case tokensci.PeriodAll:
					s.allTimeOverview(c, summary, cardHeight, compact)
				default:
					s.monthBarChart(c, summary, compact)
				}
			})
		}
	})
}

func (s *State) dashboardHeader(c *ui.Context, mark *ui.SVG, username string, period tokensci.Period, hasData bool, fetchedAt time.Time, loading bool, lastErr error) {
	selected := 0
	for i, p := range periodOrder {
		if p == period {
			selected = i
			break
		}
	}
	ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Center).Gap(float32(8)).Children(func() {
		titleBtn := ui.ButtonBase(c).
			Label("打开 Tokens.ci 主页").
			Tooltip("打开 tokens.ci/" + username).
			AlignItems(ui.Center).
			Gap(float32(7)).
			Radius(float32(4)).
			Cursor(ui.CursorPointer)
		titleBtn.Children(func() {
			if mark != nil {
				ui.Box(c).Size(float32(22), float32(22)).Radius(float32(4)).
					Background(presentation.ColorField).
					Border(1, presentation.ColorBorder).
					Center().Shrink(0).
					Children(func() {
						ui.Icon(c, mark).Size(float32(13), float32(13)).TextColor(presentation.ColorText)
					})
			}
			ink := presentation.PanelInk
			if titleBtn.Hovered() {
				ink = presentation.ColorBrand
			}
			ui.Text(c, "Tokens").
				FontSize(presentation.SizeQuickName).
				FontWeight(600).
				TextColor(ink).
				SingleLine()
		})
		if titleBtn.Clicked() && username != "" {
			c.OpenURL(contract.ProfileURL(username))
		}

		ui.Spacer(c)

		if hasData && lastErr != nil {
			s.warningBadge(c, lastErr, fetchedAt)
		} else if loading {
			ui.Spinner(c)
		} else if hasData && !fetchedAt.IsZero() {
			refreshBtn := ui.ButtonBase(c).
				Label("刷新 Tokens 用量").
				Tooltip("点击立即刷新").
				Height(float32(20)).
				Padding(0, float32(4)).
				Radius(float32(4)).
				AlignItems(ui.Center).
				Gap(float32(4)).
				Shrink(0).
				Cursor(ui.CursorPointer)
			if refreshBtn.Hovered() {
				refreshBtn.Background(presentation.ColorHover)
			}
			refreshBtn.Children(func() {
				presentation.InstrumentDot(c, presentation.ColorSuccess)
				ui.Text(c, fetchedAt.Local().Format("15:04")).
					FontSize(float32(10)).
					Font(presentation.MonoFontFamily).
					TextColor(presentation.PanelFaint).
					SingleLine()
			})
			if refreshBtn.Clicked() {
				s.RefreshAsync(true)
			}
		}

		picker := presentation.Segmented(c, &selected, periodLabels...)
		if picker.Changed() && selected >= 0 && selected < len(periodOrder) {
			s.setPeriod(periodOrder[selected])
		}
	})
}

func (s *State) warningBadge(c *ui.Context, err error, fetchedAt time.Time) {
	tip := presentation.FriendlyError(err) + "（点击重试）"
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
		if !fetchedAt.IsZero() {
			ui.Text(c, fetchedAt.Local().Format("15:04")).
				FontSize(float32(10)).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.ColorWarning).
				SingleLine()
		}
	})
	if btn.Clicked() {
		s.RefreshAsync(true)
	}
}

func (s *State) dashboardHeadline(c *ui.Context, username string, summary tokensci.PeriodSummary, compact bool) {
	numSize := float32(24)
	if compact {
		numSize = 19
	}
	ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Baseline).Gap(float32(8)).Children(func() {
		mainBtn := ui.ButtonBase(c).
			Label("Tokens " + tokensci.FormatTokens(summary.TotalTokens)).
			Tooltip("打开 Tokens.ci 明细").
			Cursor(ui.CursorPointer)
		mainBtn.Children(func() {
			ink := presentation.PanelNumber
			if mainBtn.Hovered() {
				ink = presentation.ColorBrand
			}
			ui.Text(c, tokensci.FormatTokens(summary.TotalTokens)).
				FontSize(numSize).
				FontWeight(700).
				Font(presentation.MonoFontFamily).
				LetterSpacing(-0.6).
				TextColor(ink).
				SingleLine()
		})
		if mainBtn.Clicked() && username != "" {
			c.OpenURL(contract.ProfileURL(username))
		}
		ui.Text(c, "tokens").
			FontSize(float32(11)).
			Font(presentation.MonoFontFamily).
			TextColor(presentation.PanelFaint).
			SingleLine()
		ui.Spacer(c)
		ui.Row(c).Shrink(0).AlignItems(ui.Baseline).Gap(float32(10)).Children(func() {
			ui.Text(c, tokensci.FormatUSDMinor(summary.TotalCostMinor)).
				FontSize(float32(12.5)).
				FontWeight(600).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.PanelInk).
				SingleLine()
			ui.Text(c, fmt.Sprintf("%d 天", summary.ActiveDays)).
				FontSize(float32(10.5)).
				TextColor(presentation.PanelFaint).
				SingleLine()
		})
	})
}

func (s *State) monthBarChart(c *ui.Context, summary tokensci.PeriodSummary, compact bool) {
	var maxVal int64
	for _, b := range summary.Bars {
		if b.Tokens > maxVal {
			maxVal = b.Tokens
		}
	}
	barAreaH := float32(62)
	if compact {
		barAreaH = 32
	}
	ui.Column(c).Fill().Justify(ui.End).Gap(float32(6)).Children(func() {
		ui.Row(c).FillWidth().Height(barAreaH).AlignItems(ui.End).Gap(float32(3)).Children(func() {
			for i, b := range summary.Bars {
				c.Key(fmt.Sprintf("tok-m-%d", i))
				h := barPixelHeight(b.Tokens, maxVal, barAreaH)
				col := barColor(b, false)
				slot := ui.Column(c).Grow(1).FillHeight().Justify(ui.End).AlignItems(ui.Stretch).Tooltip(b.Tooltip)
				if slot.Hovered() && b.Tokens > 0 {
					col = presentation.ColorBrandHover
				}
				slot.Children(func() {
					ui.Box(c).FillWidth().Height(h).Radius(float32(2)).Background(col)
				})
			}
		})
		ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Center).Children(func() {
			ui.Text(c, shortDateLabel(summary.StartDate)).
				FontSize(float32(10)).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.PanelFaint).
				SingleLine()
			ui.Spacer(c)
			if summary.DailyAverage > 0 {
				ui.Text(c, "日均 "+tokensci.FormatTokens(summary.DailyAverage)).
					FontSize(float32(10)).
					Font(presentation.MonoFontFamily).
					TextColor(presentation.PanelFaint).
					SingleLine()
			}
			ui.Spacer(c)
			ui.Text(c, shortDateLabel(summary.EndDate)).
				FontSize(float32(10)).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.PanelFaint).
				SingleLine()
		})
	})
}

func (s *State) yearHeatmap(c *ui.Context, summary tokensci.PeriodSummary, cardWidth, cardHeight float32, compact bool) {
	weeks := summary.HeatWeeks
	if len(weeks) == 0 {
		return
	}
	innerW := cardWidth - float32(presentation.SettingRowPadX*2)
	if innerW < 180 {
		innerW = 440
	}
	cellGap := float32(2)
	// 按卡片可用高度与宽度共同计算方形热力格尺寸，并按宽度自适应裁剪展示最近 N 周（最多 52 周）。
	availH := float32(76)
	if cardHeight > 0 {
		overhead := float32(124)
		if compact {
			overhead = 94
		}
		if h := cardHeight - overhead; h > 30 {
			availH = h
		}
	}
	maxCellByH := (availH - 6*cellGap) / 7
	cell := maxCellByH
	if cell > 12 {
		cell = 12
	}
	if cell < 5.5 {
		cell = 5.5
	}
	// 默认 3×6 卡片（innerW≈440）优先完整展示 52 周一整年热力图。
	fit52 := (innerW - 51*cellGap) / 52
	if fit52 >= 6 && fit52 <= cell {
		cell = fit52
	}
	visibleWeeks := int((innerW + cellGap) / (cell + cellGap))
	if visibleWeeks < 12 {
		visibleWeeks = 12
	}
	if visibleWeeks > len(weeks) {
		visibleWeeks = len(weeks)
	}
	shown := weeks[len(weeks)-visibleWeeks:]

	radius := float32(1.5)
	if cell >= 9 {
		radius = 2
	}

	ui.Column(c).Fill().Justify(ui.End).Gap(float32(6)).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			for wi, col := range shown {
				c.Key(fmt.Sprintf("tok-hw-%d", wi))
				ui.Column(c).Shrink(0).Gap(cellGap).Children(func() {
					for di, day := range col {
						c.Key(fmt.Sprintf("tok-hd-%d-%d", wi, di))
						if day.Future {
							ui.Box(c).Size(cell, cell).Shrink(0)
							continue
						}
						box := ui.Box(c).
							Size(cell, cell).
							Shrink(0).
							Radius(radius).
							Background(heatmapCellColor(day.Level)).
							Tooltip(day.Tooltip)
						if box.Hovered() && day.Tokens > 0 {
							box.Border(1, presentation.ColorText.Alpha(0.35))
						}
					}
				})
			}
		})

		if !compact {
			ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Center).Gap(float32(8)).Children(func() {
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(10)).Children(func() {
					ui.Text(c, fmt.Sprintf("近 %d 周", len(shown))).
						FontSize(float32(10)).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.PanelFaint).
						SingleLine()
					if summary.DailyAverage > 0 {
						ui.Text(c, "日均 "+tokensci.FormatTokens(summary.DailyAverage)).
							FontSize(float32(10)).
							Font(presentation.MonoFontFamily).
							TextColor(presentation.PanelFaint).
							SingleLine()
					}
				})
				ui.Spacer(c)
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(3)).Children(func() {
					ui.Text(c, "少").FontSize(float32(9.5)).TextColor(presentation.PanelFaint).SingleLine()
					for lvl := 0; lvl <= 4; lvl++ {
						ui.Box(c).Size(float32(7), float32(7)).Radius(float32(1.5)).Background(heatmapCellColor(lvl)).Shrink(0)
					}
					ui.Text(c, "多").FontSize(float32(9.5)).TextColor(presentation.PanelFaint).SingleLine()
				})
			})
		}
	})
}

func (s *State) allTimeOverview(c *ui.Context, summary tokensci.PeriodSummary, cardHeight float32, compact bool) {
	if len(summary.Models) == 0 {
		s.allTimeBreakdownFallback(c, summary, compact)
		return
	}

	maxRows := 3
	if compact {
		maxRows = 2
	} else if cardHeight > 0 {
		// 卡片上段（内边距 + 顶栏 + 主数字 + 底部统计行）约 126px；每条模型排行含间距约 28px。
		if avail := cardHeight - 126; avail > 28 {
			if n := int((avail + 6) / 28); n >= 2 {
				maxRows = n
			}
		}
		if maxRows > 6 {
			maxRows = 6
		}
	}
	shown := summary.Models
	if len(shown) > maxRows {
		shown = shown[:maxRows]
	}
	topTokens := shown[0].Tokens

	rowGap := float32(6)
	if compact {
		rowGap = 4
	}

	ui.Column(c).Fill().Justify(ui.End).Gap(float32(8)).Children(func() {
		ui.Column(c).FillWidth().Gap(rowGap).Children(func() {
			for i, m := range shown {
				c.Key(fmt.Sprintf("tok-model-%d", i))
				ratio := float32(0)
				if topTokens > 0 {
					ratio = float32(m.Tokens) / float32(topTokens)
				}
				barFill := presentation.PlayBar
				rankColor := presentation.PanelFaint
				nameWeight := 400
				valWeight := 500
				if i == 0 {
					barFill = presentation.ColorBrand
					rankColor = presentation.ColorBrand
					nameWeight = 600
					valWeight = 600
				}
				ui.Column(c).FillWidth().Gap(float32(3.5)).Tooltip(m.Tooltip).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Baseline).Gap(float32(6)).Children(func() {
						ui.Text(c, fmt.Sprintf("%02d", i+1)).
							FontSize(float32(9.5)).
							FontWeight(600).
							Font(presentation.MonoFontFamily).
							TextColor(rankColor).
							SingleLine().
							Shrink(0)
						ui.Text(c, m.Model).
							FontSize(float32(11.5)).
							FontWeight(nameWeight).
							TextColor(presentation.PanelInk).
							SingleLine().
							Grow(1).
							MinWidth(0)
						ui.Row(c).Shrink(0).AlignItems(ui.Baseline).Gap(float32(8)).Children(func() {
							ui.Text(c, tokensci.FormatTokens(m.Tokens)).
								FontSize(float32(11)).
								FontWeight(valWeight).
								Font(presentation.MonoFontFamily).
								TextColor(presentation.PanelInk).
								SingleLine()
							ui.Text(c, tokensci.FormatUSDMinor(m.CostMinor)).
								FontSize(float32(10.5)).
								Font(presentation.MonoFontFamily).
								TextColor(presentation.PanelBody).
								SingleLine()
							ui.Text(c, fmt.Sprintf("%d%%", m.SharePct)).
								FontSize(float32(10)).
								Font(presentation.MonoFontFamily).
								TextColor(presentation.PanelFaint).
								SingleLine()
						})
					})
					drawModelShareBar(c, ratio, barFill)
				})
			}
		})

		if !compact {
			ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Center).Gap(float32(8)).Children(func() {
				if summary.StartDate != "" || summary.DailyAverage > 0 {
					ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(10)).Children(func() {
						if summary.StartDate != "" {
							ui.Text(c, "始于 "+summary.StartDate).
								FontSize(float32(10)).
								Font(presentation.MonoFontFamily).
								TextColor(presentation.PanelFaint).
								SingleLine()
						}
						if summary.DailyAverage > 0 {
							ui.Text(c, "日均 "+tokensci.FormatTokens(summary.DailyAverage)).
								FontSize(float32(10)).
								Font(presentation.MonoFontFamily).
								TextColor(presentation.PanelFaint).
								SingleLine()
						}
					})
				}
				ui.Spacer(c)
				ui.Text(c, fmt.Sprintf("共 %d 个模型", len(summary.Models))).
					FontSize(float32(10)).
					Font(presentation.MonoFontFamily).
					TextColor(presentation.PanelFaint).
					SingleLine().
					Shrink(0)
			})
		}
	})
}

func (s *State) allTimeBreakdownFallback(c *ui.Context, summary tokensci.PeriodSummary, compact bool) {
	bd := summary.Breakdown
	segments := []breakdownSegment{
		{label: "缓存", count: bd.CacheRead + bd.CacheWrite, color: presentation.ColorBrand},
		{label: "输入", count: bd.Input, color: ui.Hex("#3B82F6")},
		{label: "输出", count: bd.Output, color: presentation.ColorSuccess},
		{label: "推理", count: bd.Reasoning, color: ui.Hex("#8B5CF6")},
	}
	total := bd.Total()
	barH := float32(10)
	if compact {
		barH = 7
	}
	ui.Column(c).Fill().Justify(ui.End).Gap(float32(8)).Children(func() {
		drawBreakdownMeter(c, segments, total, barH)
		ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Center).Gap(float32(10)).Children(func() {
			for _, seg := range segments {
				if seg.count <= 0 {
					continue
				}
				pct := int64(0)
				if total > 0 {
					pct = (seg.count*100 + total/2) / total
				}
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(4)).Children(func() {
					ui.Box(c).Size(float32(6), float32(6)).Radius(float32(1.5)).Background(seg.color).Shrink(0)
					ui.Text(c, fmt.Sprintf("%s %d%%", seg.label, pct)).
						FontSize(float32(10)).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.PanelFaint).
						SingleLine()
				})
			}
		})
		if !compact && (summary.StartDate != "" || summary.DailyAverage > 0) {
			ui.Row(c).FillWidth().Shrink(0).AlignItems(ui.Center).Gap(float32(10)).Children(func() {
				if summary.StartDate != "" {
					ui.Text(c, "始于 "+summary.StartDate).
						FontSize(float32(10)).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.PanelFaint).
						SingleLine()
				}
				if summary.DailyAverage > 0 {
					ui.Text(c, "日均 "+tokensci.FormatTokens(summary.DailyAverage)).
						FontSize(float32(10)).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.PanelFaint).
						SingleLine()
				}
			})
		}
	})
}

func drawModelShareBar(c *ui.Context, ratio float32, fill ui.Color) {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	ui.Box(c).FillWidth().Height(float32(3.5)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, presentation.PanelLine, 999)
		w := r.W * ratio
		if ratio > 0 && w < 4 {
			w = 4
		}
		if w > r.W {
			w = r.W
		}
		if w > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, fill, 999)
		}
	})
}

func heatmapCellColor(level int) ui.Color {
	if level <= 0 {
		return presentation.PlayBarEmpty
	}
	return presentation.HeatColor(level)
}

type breakdownSegment struct {
	label string
	count int64
	color ui.Color
}

func drawBreakdownMeter(c *ui.Context, segments []breakdownSegment, total int64, height float32) {
	ui.Box(c).FillWidth().Height(height).Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		const (
			stepW float32 = 6
			gapW  float32 = 2
		)
		count := int((r.W + gapW) / stepW)
		if count < 8 {
			count = 8
		}
		segW := (r.W - float32(count-1)*gapW) / float32(count)

		// 按占比将离散刻度块分配给各类型，确保任何非零类型至少获得 1 个可见刻度。
		counts := make([]int, len(segments))
		if total > 0 {
			used := 0
			for i, seg := range segments {
				if seg.count <= 0 {
					continue
				}
				n := int(float64(count)*float64(seg.count)/float64(total) + 0.5)
				if n < 1 {
					n = 1
				}
				counts[i] = n
				used += n
			}
			// 微调最大项使总刻度数精确等于 count。
			maxIdx := 0
			for i := 1; i < len(counts); i++ {
				if counts[i] > counts[maxIdx] {
					maxIdx = i
				}
			}
			if used != count && counts[maxIdx]+(count-used) >= 0 {
				counts[maxIdx] += count - used
			}
		}

		tick := 0
		for si, n := range counts {
			for k := 0; k < n && tick < count; k++ {
				x := r.X + float32(tick)*(segW+gapW)
				p.Fill(ui.Rect{X: x, Y: r.Y, W: segW, H: r.H}, segments[si].color, 1.5)
				tick++
			}
		}
		for ; tick < count; tick++ {
			x := r.X + float32(tick)*(segW+gapW)
			p.Fill(ui.Rect{X: x, Y: r.Y, W: segW, H: r.H}, presentation.ColorTrack, 1.5)
		}
	})
}

func barPixelHeight(val, maxVal int64, maxH float32) float32 {
	if val <= 0 || maxVal <= 0 {
		return 3
	}
	h := maxH * float32(val) / float32(maxVal)
	if h < 5 {
		return 5
	}
	if h > maxH {
		return maxH
	}
	return h
}

func barColor(b tokensci.BarPoint, hovered bool) ui.Color {
	if b.Tokens <= 0 {
		return presentation.PlayBarEmpty
	}
	if hovered {
		return presentation.ColorBrandHover
	}
	if b.Highlight {
		return presentation.ColorBrand
	}
	return presentation.PlayBar
}

func shortDateLabel(date string) string {
	if len(date) >= 10 {
		return date[5:10]
	}
	return date
}
