package ui

import (
	"fmt"
	"time"

	"boku/internal/playtime"
	"boku/internal/presentation"

	"github.com/egoist/mygo/ui"
)

const (
	dashWideThreshold float32 = 540
	dashDefaultWidth  float32 = 964
	dashDefaultHeight float32 = 318
)

type dashboardMetrics struct {
	narrow         bool
	contentH       float32
	bodyH          float32
	colGap         float32
	weekBarW       float32
	weekPlotH      float32
	weekBarMax     float32
	weekLabels     []string
	monthCell      float32
	monthGap       float32
	rankLimit      int
	rankCoverW     float32
	rankCoverH     float32
	rankRowGap     float32
	dayLimit       int
	dayChipsPerRow int
}

func computeDashboardMetrics(cardWidth, cardHeight float32) dashboardMetrics {
	if cardWidth <= 0 {
		cardWidth = dashDefaultWidth
	}
	if cardHeight <= 0 {
		cardHeight = dashDefaultHeight
	}
	narrow := cardWidth < dashWideThreshold
	// 卡片外层有 2px 边框与 12+12=24px 垂直内边距；正文再扣除 28px 标题行与 10px 间距。
	contentH := cardHeight - 26
	if contentH < 160 {
		contentH = 160
	}
	bodyH := contentH - 38
	if bodyH < 120 {
		bodyH = 120
	}

	// 左栏固定占用：dashFigure(~46) + gap(8) + 柱列内边距(8) + 柱标间距(4) + 星期标签(14) + 安全余量(6) = 86px。
	weekPlotH := bodyH - 86
	if weekPlotH < 56 {
		weekPlotH = 56
	}
	if weekPlotH > 210 {
		weekPlotH = 210
	}
	weekBarMax := weekPlotH - 18
	if weekBarMax < 24 {
		weekBarMax = 24
	}

	monthGap := float32(4)
	if bodyH < 210 {
		monthGap = 3
	}
	// 月历左栏：星期行(14) + 2*gap(8) + 6行格子 + 5*monthGap + 图例(14) + 安全余量(6) = 42 + 5*monthGap + 6*monthCell。
	monthCell := float32(int((bodyH - 42 - 5*monthGap) / 6))
	if monthCell < 16 {
		monthCell = 16
	}
	if monthCell > 30 {
		monthCell = 30
	}

	m := dashboardMetrics{
		narrow:         narrow,
		contentH:       contentH,
		bodyH:          bodyH,
		colGap:         20,
		weekBarW:       26,
		weekPlotH:      weekPlotH,
		weekBarMax:     weekBarMax,
		weekLabels:     []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"},
		monthCell:      monthCell,
		monthGap:       monthGap,
		rankCoverW:     22,
		rankCoverH:     32,
		rankRowGap:     6,
		dayChipsPerRow: 4,
	}
	if narrow {
		m.colGap = 14
		m.weekBarW = 16
		m.weekLabels = []string{"日", "一", "二", "三", "四", "五", "六"}
		m.rankCoverW = 20
		m.rankCoverH = 30
		m.rankRowGap = 6
		m.dayChipsPerRow = 2
		// 窄卡左栏限制在一半宽度内，保证右栏排行有足够宽度显示游戏名与时长。
		maxLeftW := (cardWidth - 34 - m.colGap*2 - 1) * 0.50
		if maxLeftW > 120 {
			byW := float32(int((maxLeftW - 6*monthGap) / 7))
			if byW < m.monthCell {
				m.monthCell = byW
			}
		}
		if m.monthCell < 16 {
			m.monthCell = 16
		}
	}

	stride := m.rankCoverH + m.rankRowGap
	availRankH := bodyH - 54
	if availRankH < stride {
		m.rankLimit = 2
	} else {
		m.rankLimit = int((availRankH + m.rankRowGap) / stride)
		if m.rankLimit < 2 {
			m.rankLimit = 2
		}
		if m.rankLimit > 6 {
			m.rankLimit = 6
		}
	}

	// 日视图：figure(46) + ribbon(8) + 间距(18) = 72px，剩余空间按每款游戏约 54px 限制条数避免溢出滚动。
	availDayH := bodyH - 72
	m.dayLimit = int((availDayH + 8) / 56)
	if m.dayLimit < 1 {
		m.dayLimit = 1
	}
	if m.dayLimit > 5 {
		m.dayLimit = 5
	}
	return m
}

// DrawDashboard 在主窗口 Bento 卡片中绘制游戏时长：
// 同时根据卡片实际宽高（3×4 / 4×4 / 6×4 / 6×5）自适应柱高、热力格尺寸、排行条数与列宽，
// 避免在任意 Bento 尺寸下出现底部大块留白。
func (p *Panel) DrawDashboard(c *ui.Context, recorder *playtime.Recorder, cardWidth, cardHeight float32) {
	if p == nil || recorder == nil || !recorder.Available() {
		return
	}
	p.drawDashboardSessions(c, recorder.Sessions(), time.Now(), cardWidth, cardHeight)
}

func (p *Panel) drawDashboardSessions(c *ui.Context, sessions []playtime.Session, now time.Time, cardWidth, cardHeight float32) {
	m := computeDashboardMetrics(cardWidth, cardHeight)
	ui.Column(c).Fill().Gap(float32(10)).Children(func() {
		p.dashboardHeader(c, sessions, now, m)
		switch p.span {
		case 1:
			p.dashboardWeek(c, sessions, now, m)
		case 2:
			p.dashboardMonth(c, sessions, now, m)
		default:
			p.dashboardDay(c, sessions, now, m)
		}
	})
}

func (p *Panel) dashboardHeader(c *ui.Context, sessions []playtime.Session, now time.Time, m dashboardMetrics) {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	gap := float32(10)
	if m.narrow {
		gap = 6
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(gap).Children(func() {
		ui.Row(c).Gap(float32(8)).AlignItems(ui.Center).Children(func() {
			p.titleBadge(c)
			ui.Text(c, "游戏时长").FontSize(presentation.SizeQuickName).FontWeight(600).TextColor(presentation.PanelInk).SingleLine()
			p.controllersRow(c)
		})
		ui.Spacer(c)
		switch p.span {
		case 0:
			day := p.resolvedDay(sessions, now)
			if !day.IsZero() && !day.Equal(today) {
				todayLink(c, func() { p.ShowToday() })
			}
		case 1:
			shown := p.ShownWeek(now)
			current := weekStart(now, loc)
			end := shown.AddDate(0, 0, 6)
			label := formatDashboardWeekRange(shown, end, m.narrow)
			periodTitle(c, label, shown.Before(current), func() { p.ShiftWeek(now, -1) }, func() { p.ShiftWeek(now, 1) })
		case 2:
			shown := p.ShownMonth(now)
			current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
			periodTitle(c, shown.Format("2006年1月"), shown.Before(current), func() { p.ShiftMonth(now, -1) }, func() { p.ShiftMonth(now, 1) })
		}
		spanSwitch(c, &p.span)
	})
}

func formatDashboardWeekRange(start, end time.Time, narrow bool) string {
	if narrow {
		if start.Year() != end.Year() {
			return start.Format("06/1/2") + "–" + end.Format("06/1/2")
		}
		return start.Format("1/2") + "–" + end.Format("1/2")
	}
	if start.Year() != end.Year() {
		return start.Format("2006年1月2日") + " – " + end.Format("2006年1月2日")
	}
	return start.Format("1月2日") + " – " + end.Format("1月2日")
}

func (p *Panel) resolvedDay(sessions []playtime.Session, now time.Time) time.Time {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if picked := p.SelectedDay(); !picked.IsZero() {
		return picked
	}
	if len(playtime.GamesOn(sessions, today, now)) > 0 {
		return today
	}
	if latest, ok := playtime.LatestPlayedDay(sessions, now); ok {
		return latest
	}
	return today
}

func (p *Panel) dashboardDay(c *ui.Context, sessions []playtime.Session, now time.Time, m dashboardMetrics) {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	day := today
	if picked := p.SelectedDay(); !picked.IsZero() {
		day = picked
	}
	games := playtime.GamesOn(sessions, day, now)
	if p.SelectedDay().IsZero() && len(games) == 0 {
		latest, ok := playtime.LatestPlayedDay(sessions, now)
		if !ok {
			dashFigure(c, "今天", 0, m.narrow)
			quiet(c, "今天还没有记录。")
			return
		}
		day = latest
		games = playtime.GamesOn(sessions, day, now)
	}
	var total int64
	runCount := 0
	for _, game := range games {
		total += game.Seconds
		runCount += len(game.Runs)
	}
	var meta []string
	if len(games) > 0 {
		meta = []string{fmt.Sprintf("%d 款游戏", len(games)), fmt.Sprintf("%d 段游玩", runCount)}
	}
	dashFigure(c, playtime.DayHeading(day, now), total, m.narrow, meta...)
	if len(games) == 0 {
		quiet(c, "这一天没有记录。")
		return
	}
	dayRibbonWithHeight(c, games, day, float32(8))
	coverW, coverH := float32(32), float32(48)
	if m.narrow || m.bodyH < 200 {
		coverW, coverH = 26, 39
	}
	shown := games
	if len(shown) > m.dayLimit {
		shown = shown[:m.dayLimit]
	}
	ui.Column(c).FillWidth().Gap(float32(8)).Children(func() {
		for index, game := range shown {
			name := p.gameName(game)
			ink := gameInk(index)
			runs := game.Runs
			if len(runs) > m.dayChipsPerRow {
				runs = runs[:m.dayChipsPerRow]
			}
			ui.Row(c).FillWidth().Gap(float32(10)).AlignItems(ui.Start).Children(func() {
				p.cover(c, game.AppID, coverW, coverH)
				ui.Column(c).Grow(1).MinWidth(0).Gap(float32(5)).Children(func() {
					ui.Row(c).FillWidth().Gap(float32(6)).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(dayChip, dayChip).Radius(float32(3)).Shrink(0).Background(ink)
						ui.Text(c, name).FontSize(float32(13)).FontWeight(600).TextColor(presentation.PanelInk).SingleLine().Grow(1).MinWidth(0)
						durationText := playtime.FormatSeconds(game.Seconds)
						ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(8)).Children(func() {
							ui.Text(c, durationText).FontSize(float32(12)).FontWeight(500).TextColor(presentation.PanelFaint).SingleLine()
							if len(games) > 1 && total > 0 {
								pct := (game.Seconds*100 + total/2) / total
								ui.Text(c, fmt.Sprintf("%d%%", pct)).FontSize(float32(12)).FontWeight(500).TextColor(presentation.PanelFaint).SingleLine()
							}
						})
					})
					ui.Row(c).FillWidth().Padding(0, 0, 0, dayChip+6).Gap(float32(6)).Children(func() {
						for _, run := range runs {
							dashSessionChip(c, run, ink)
						}
					})
				})
			})
		}
	})
}

func (p *Panel) dashboardWeek(c *ui.Context, sessions []playtime.Session, now time.Time, m dashboardMetrics) {
	shown := p.ShownWeek(now)
	days := playtime.WeekContaining(sessions, shown, now)
	var total, tallest int64
	activeDays := 0
	for _, day := range days {
		total += day.Seconds
		if day.Seconds > 0 {
			activeDays++
		}
		if day.Seconds > tallest {
			tallest = day.Seconds
		}
	}
	var games []playtime.GameDay
	if len(days) == 7 {
		games = playtime.GamesDuring(sessions, days[0].Day, days[0].Day.AddDate(0, 0, 7), now)
	}

	leftGrow, rightGrow := float32(3), float32(2)
	if m.narrow {
		leftGrow, rightGrow = 5, 4
	}
	ui.Row(c).FillWidth().Grow(1).Gap(m.colGap).AlignItems(ui.Stretch).Children(func() {
		// 左栏：周总计与 7 天柱状图（严格按 bodyH 自适应，绝不触发上下滚动）。
		ui.Column(c).Grow(leftGrow).MinWidth(0).Gap(float32(8)).Children(func() {
			var meta []string
			if activeDays > 0 {
				if m.narrow {
					meta = []string{fmt.Sprintf("活跃 %d 天", activeDays)}
				} else {
					meta = []string{fmt.Sprintf("活跃 %d 天", activeDays), fmt.Sprintf("日均 %s", playtime.FormatSeconds(total/int64(activeDays)))}
				}
			}
			dashFigure(c, "本周合计", total, m.narrow, meta...)
			ui.Spacer(c)

			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			barGap := float32(6)
			if m.narrow {
				barGap = 2
			}
			ui.Row(c).FillWidth().Gap(barGap).AlignItems(ui.End).Children(func() {
				for i, day := range days {
					d := day
					c.Key(fmt.Sprintf("dash-week-%d", i))
					fill := presentation.PlayBarEmpty
					height := float32(4)
					if d.Seconds > 0 {
						fill = presentation.PlayBar
						height = dashBarHeight(d.Seconds, tallest, m.weekBarMax)
						if d.Day.Equal(today) || (tallest > 0 && d.Seconds == tallest) {
							fill = presentation.ColorBrand
						}
					}
					ink := presentation.PanelFaint
					weight := 500
					if d.Day.Equal(today) {
						ink = presentation.ColorBrand
						weight = 600
					}
					col := ui.ButtonBase(c).
						Label(m.weekLabels[i]).
						Grow(1).
						Padding(float32(4), float32(1)).
						Radius(float32(8))
					if d.Seconds > 0 && !d.Day.After(today) {
						col = col.Cursor(ui.CursorPointer)
						if col.Hovered() || col.Focused() {
							col = col.Background(presentation.ColorHover)
						}
						if col.Clicked() {
							p.ShowDay(d.Day, now)
						}
					}
					col.Children(func() {
						ui.Column(c).FillWidth().Gap(float32(4)).AlignItems(ui.Center).Children(func() {
							ui.Column(c).Height(m.weekPlotH).Gap(float32(3)).Justify(ui.End).AlignItems(ui.Center).Children(func() {
								if d.Seconds > 0 {
									ui.Text(c, shortSeconds(d.Seconds)).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
								}
								ui.Box(c).Width(m.weekBarW).Height(height).Radius(float32(5)).Background(fill)
							})
							ui.Text(c, m.weekLabels[i]).FontSize(presentation.SizeQuickTiny).FontWeight(weight).TextColor(ink).SingleLine()
						})
					})
				}
			})
		})

		ui.Box(c).Width(float32(1)).FillHeight().Background(presentation.ColorBorder)

		// 右栏：本周游戏排行（按可用高度展示完整条数）。
		ui.Column(c).Grow(rightGrow).MinWidth(0).Gap(float32(10)).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "本周游玩").FontSize(presentation.SizeQuickFine).FontWeight(500).TextColor(presentation.PanelFaint).SingleLine()
				ui.Spacer(c)
				if len(games) > 0 {
					ui.Text(c, fmt.Sprintf("%d 款", len(games))).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
				}
			})
			p.dashboardGameRankList(c, games, m, "本周暂无游玩记录")
		})
	})
}

func (p *Panel) dashboardMonth(c *ui.Context, sessions []playtime.Session, now time.Time, m dashboardMetrics) {
	shown := p.ShownMonth(now)
	cells := playtime.MonthOf(sessions, shown, now)
	var total int64
	activeDays := 0
	for _, cell := range cells {
		total += cell.Seconds
		if cell.Seconds > 0 {
			activeDays++
		}
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	games := playtime.GamesDuring(sessions, shown, shown.AddDate(0, 1, 0), now)
	baseline := playtime.PlayedBaseline(cells)

	ui.Row(c).FillWidth().Grow(1).Gap(m.colGap).AlignItems(ui.Stretch).Children(func() {
		// 左栏：自适应大格热力月历 + 贴底图例，避免 5 周月份底部留空。
		ui.Column(c).Shrink(0).Gap(float32(6)).Children(func() {
			ui.Row(c).Gap(m.monthGap).Children(func() {
				for _, label := range []string{"日", "一", "二", "三", "四", "五", "六"} {
					ui.Box(c).Size(m.monthCell, float32(14)).Center().Children(func() {
						ui.Text(c, label).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
					})
				}
			})
			ui.Column(c).Gap(m.monthGap).Children(func() {
				for start := 0; start < len(cells); start += 7 {
					end := min(start+7, len(cells))
					ui.Row(c).Gap(m.monthGap).Children(func() {
						for _, cell := range cells[start:end] {
							dashMonthDayCell(c, cell, today, baseline, m.monthCell, func(day time.Time) { p.ShowDay(day, now) })
						}
						for range 7 - (end - start) {
							ui.Box(c).Size(m.monthCell, m.monthCell)
						}
					})
				}
			})
			ui.Spacer(c)
			ui.Row(c).FillWidth().Padding(float32(2), 0, 0, 0).AlignItems(ui.Center).Children(func() {
				heatLegend(c)
			})
		})

		ui.Box(c).Width(float32(1)).FillHeight().Background(presentation.ColorBorder)

		// 右栏：本月合计、活跃天数与游戏时长排行。
		ui.Column(c).Grow(1).MinWidth(0).Gap(float32(8)).Children(func() {
			var meta []string
			if activeDays > 0 {
				if m.narrow {
					meta = []string{fmt.Sprintf("活跃 %d 天", activeDays)}
				} else {
					meta = []string{fmt.Sprintf("活跃 %d 天", activeDays), fmt.Sprintf("日均 %s", playtime.FormatSeconds(total/int64(activeDays)))}
				}
			}
			dashFigure(c, "本月合计", total, m.narrow, meta...)
			p.dashboardGameRankList(c, games, m, "本月没有游戏时长统计")
		})
	})
}

func (p *Panel) dashboardGameRankList(c *ui.Context, games []playtime.GameDay, m dashboardMetrics, emptyText string) {
	if len(games) == 0 {
		ui.Column(c).FillWidth().Padding(float32(20), 0).AlignItems(ui.Center).Children(func() {
			ui.Text(c, emptyText).FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelFaint).SingleLine()
		})
		return
	}
	shown := games
	if len(shown) > m.rankLimit {
		shown = shown[:m.rankLimit]
	}
	maxSeconds := shown[0].Seconds
	nameSize := float32(13)
	durSize := float32(12.5)
	rowGap := float32(10)
	if m.narrow {
		nameSize = 12
		durSize = 11.5
		rowGap = 8
	}
	ui.Column(c).FillWidth().Gap(m.rankRowGap).Children(func() {
		for index, game := range shown {
			name := p.gameName(game)
			ratio := float32(0)
			if maxSeconds > 0 {
				ratio = float32(game.Seconds) / float32(maxSeconds)
			}
			barColor := presentation.PlayHeat2
			if index == 0 {
				barColor = presentation.ColorBrand
			}
			ui.Row(c).FillWidth().Gap(rowGap).AlignItems(ui.Center).Children(func() {
				p.cover(c, game.AppID, m.rankCoverW, m.rankCoverH)
				ui.Column(c).Grow(1).MinWidth(0).Gap(float32(4)).Children(func() {
					ui.Row(c).FillWidth().Gap(float32(6)).AlignItems(ui.Center).Children(func() {
						ui.Text(c, name).FontSize(nameSize).FontWeight(600).TextColor(presentation.PanelInk).SingleLine().Grow(1).MinWidth(0)
						durColor := presentation.PanelFaint
						if index == 0 {
							durColor = presentation.PanelInk
						}
						ui.Text(c, playtime.FormatSeconds(game.Seconds)).FontSize(durSize).FontWeight(500).TextColor(durColor).SingleLine().Shrink(0)
					})
					dashShareBar(c, ratio, barColor)
				})
			})
		}
	})
}

func dashFigure(c *ui.Context, label string, seconds int64, narrow bool, meta ...string) {
	numSize := float32(22)
	if narrow {
		numSize = 20
	}
	ui.Row(c).FillWidth().AlignItems(ui.End).Gap(float32(8)).Children(func() {
		ui.Column(c).Gap(float32(2)).Children(func() {
			ui.Text(c, label).FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelFaint).SingleLine()
			if seconds <= 0 {
				ui.Text(c, "暂无数据").FontSize(numSize).FontWeight(700).TextColor(presentation.PanelFaint).SingleLine()
			} else {
				ui.Text(c, playtime.FormatSeconds(seconds)).FontSize(numSize).FontWeight(700).TextColor(presentation.PanelNumber).SingleLine()
			}
		})
		ui.Spacer(c)
		if len(meta) > 0 {
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(10)).Children(func() {
				for _, part := range meta {
					if part == "" {
						continue
					}
					ui.Text(c, part).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
				}
			})
		}
	})
}

func dashShareBar(c *ui.Context, ratio float32, fill ui.Color) {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	ui.Box(c).FillWidth().Height(float32(4)).Draw(func(p *ui.Painter, r ui.Rect) {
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

func dashMonthDayCell(c *ui.Context, cell playtime.CalendarDay, today time.Time, baseline int64, cellSize float32, open func(time.Time)) {
	if cell.Blank {
		ui.Box(c).Size(cellSize, cellSize)
		return
	}
	c.Key("dash-play-cal-" + cell.Day.Format("2006-01-02"))
	level := playtime.Heat(cell.Seconds, baseline)
	ink := presentation.PanelFaint
	if level >= 3 {
		ink = presentation.ColorOnBrand
	} else if cell.Seconds > 0 {
		ink = presentation.PanelInk
	}
	if cell.Day.Equal(today) && level < 3 {
		ink = presentation.ColorBrand
	}
	mark := ui.ButtonBase(c).Size(cellSize, cellSize).Radius(float32(6)).Background(presentation.HeatColor(level)).Center().Cursor(ui.CursorPointer)
	switch {
	case mark.Pressed():
		mark.Background(presentation.PanelPress)
	case mark.Hovered() || mark.Focused():
		mark.Border(1, presentation.PanelBorder)
	}
	if mark.Clicked() {
		open(cell.Day)
	}
	if cell.Day.Equal(today) {
		mark.Border(1, presentation.ColorBrand)
	}
	fontSize := float32(11.5)
	if cellSize <= 24 {
		fontSize = 10.5
	}
	mark.Children(func() {
		weight := 400
		if cell.Day.Equal(today) || level >= 3 {
			weight = 600
		}
		ui.Text(c, fmt.Sprintf("%d", cell.Day.Day())).FontSize(fontSize).FontWeight(weight).TextColor(ink).SingleLine()
	})
}

func dashSessionChip(c *ui.Context, run playtime.Run, ink ui.Color) {
	line := presentation.PanelFaint
	if run.Open {
		line = ink
	}
	ui.Row(c).Shrink(0).Gap(float32(6)).AlignItems(ui.Center).
		Padding(float32(3), float32(8)).
		Radius(float32(6)).
		Background(presentation.ColorMuted).
		Children(func() {
			ui.Text(c, runWhen(run)).FontSize(presentation.SizeQuickTiny).TextColor(line).SingleLine()
			ui.Text(c, playtime.FormatSeconds(run.Seconds)).FontSize(presentation.SizeQuickTiny).FontWeight(500).TextColor(line).SingleLine()
		})
}

func dashBarHeight(seconds, tallest int64, barMax float32) float32 {
	if seconds <= 0 || tallest <= 0 {
		return 3
	}
	height := barMax * float32(seconds) / float32(tallest)
	if height < 6 {
		height = 6
	}
	return height
}
