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
	dashWeekBarMax    float32 = 108
	dashWeekPlotH     float32 = 128
	dashWeekBarW      float32 = 28
	dashMonthCell     float32 = 26
	dashMonthGap      float32 = 4
)

// DrawDashboard 在主窗口 Bento 卡片中绘制游戏时长：
// 宽卡（≥ 540pt，如 6×4 / 6×5 / 4×4）使用左右双栏与大尺寸图表；窄卡回退到紧凑竖排。
func (p *Panel) DrawDashboard(c *ui.Context, recorder *playtime.Recorder, cardWidth float32) {
	if p == nil || recorder == nil || !recorder.Available() {
		return
	}
	if cardWidth > 0 && cardWidth < dashWideThreshold {
		p.drawCompactContent(c, recorder)
		return
	}
	now := time.Now()
	sessions := recorder.Sessions()
	ui.Column(c).FillWidth().Gap(float32(14)).Children(func() {
		p.dashboardHeader(c, sessions, now)
		switch p.span {
		case 1:
			p.dashboardWeek(c, sessions, now)
		case 2:
			p.dashboardMonth(c, sessions, now)
		default:
			p.dashboardDay(c, sessions, now)
		}
	})
}

func (p *Panel) dashboardHeader(c *ui.Context, sessions []playtime.Session, now time.Time) {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(10)).Children(func() {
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
			label := shown.Format("1月2日") + " – " + end.Format("1月2日")
			if shown.Year() != end.Year() {
				label = shown.Format("2006年1月2日") + " – " + end.Format("2006年1月2日")
			}
			periodTitle(c, label, shown.Before(current), func() { p.ShiftWeek(now, -1) }, func() { p.ShiftWeek(now, 1) })
		case 2:
			shown := p.ShownMonth(now)
			current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
			periodTitle(c, shown.Format("2006年1月"), shown.Before(current), func() { p.ShiftMonth(now, -1) }, func() { p.ShiftMonth(now, 1) })
		}
		spanSwitch(c, &p.span)
	})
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

func (p *Panel) dashboardDay(c *ui.Context, sessions []playtime.Session, now time.Time) {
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
			dashFigure(c, "今天", 0, "")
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
	meta := ""
	if len(games) > 0 {
		meta = fmt.Sprintf("%d 款游戏 · %d 段游玩", len(games), runCount)
	}
	dashFigure(c, playtime.DayHeading(day, now), total, meta)
	if len(games) == 0 {
		quiet(c, "这一天没有记录。")
		return
	}
	dayRibbonWithHeight(c, games, day, float32(8))
	ui.Column(c).FillWidth().Gap(float32(10)).Children(func() {
		for index, game := range games {
			name := p.gameName(game)
			ink := gameInk(index)
			ui.Row(c).FillWidth().Gap(float32(12)).AlignItems(ui.Start).Children(func() {
				p.cover(c, game.AppID, float32(36), float32(54))
				ui.Column(c).Grow(1).MinWidth(0).Gap(float32(6)).Children(func() {
					ui.Row(c).FillWidth().Gap(float32(6)).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(dayChip, dayChip).Radius(float32(3)).Shrink(0).Background(ink)
						ui.Text(c, name).FontSize(float32(13.5)).FontWeight(600).TextColor(presentation.PanelInk).SingleLine().Grow(1).MinWidth(0)
						durationText := playtime.FormatSeconds(game.Seconds)
						if len(games) > 1 && total > 0 {
							pct := (game.Seconds*100 + total/2) / total
							durationText = fmt.Sprintf("%s · %d%%", durationText, pct)
						}
						ui.Text(c, durationText).FontSize(float32(13)).FontWeight(500).TextColor(presentation.PanelFaint).SingleLine().Shrink(0)
					})
					ui.Column(c).FillWidth().Padding(0, 0, 0, dayChip+6).Gap(float32(4)).Children(func() {
						for i := 0; i < len(game.Runs); i += 4 {
							end := min(i+4, len(game.Runs))
							ui.Row(c).FillWidth().Gap(float32(6)).Children(func() {
								for _, run := range game.Runs[i:end] {
									dashSessionChip(c, run, ink)
								}
							})
						}
					})
				})
			})
		}
	})
}

func (p *Panel) dashboardWeek(c *ui.Context, sessions []playtime.Session, now time.Time) {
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

	ui.Row(c).FillWidth().Gap(float32(20)).AlignItems(ui.Stretch).Children(func() {
		// 左栏：周总计与 7 天宽柱状图（点击有记录的日子可下钻到日视图）。
		ui.Column(c).Grow(3).MinWidth(0).Gap(float32(14)).Children(func() {
			meta := ""
			if activeDays > 0 {
				meta = fmt.Sprintf("活跃 %d 天 · 日均 %s", activeDays, playtime.FormatSeconds(total/int64(activeDays)))
			}
			dashFigure(c, "本周合计", total, meta)

			labels := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			ui.Row(c).FillWidth().Gap(float32(6)).AlignItems(ui.End).Children(func() {
				for i, day := range days {
					d := day
					c.Key(fmt.Sprintf("dash-week-%d", i))
					fill := presentation.PanelLine
					height := float32(3)
					if d.Seconds > 0 {
						fill = presentation.PlayHeat2
						height = dashBarHeight(d.Seconds, tallest)
						if d.Day.Equal(today) {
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
						Label(labels[i]).
						Grow(1).
						Padding(float32(6), float32(2)).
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
						ui.Column(c).FillWidth().Gap(float32(6)).AlignItems(ui.Center).Children(func() {
							ui.Column(c).Height(dashWeekPlotH).Gap(float32(4)).Justify(ui.End).AlignItems(ui.Center).Children(func() {
								if d.Seconds > 0 {
									ui.Text(c, shortSeconds(d.Seconds)).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
								}
								ui.Box(c).Width(dashWeekBarW).Height(height).Radius(float32(6)).Background(fill)
							})
							ui.Text(c, labels[i]).FontSize(presentation.SizeQuickTiny).FontWeight(weight).TextColor(ink).SingleLine()
						})
					})
				}
			})
		})

		ui.Box(c).Width(float32(1)).FillHeight().Background(presentation.ColorBorder)

		// 右栏：本周游戏排行（完整展示名称与比例条，不再挤成 76pt 缩略图）。
		ui.Column(c).Grow(2).MinWidth(0).Gap(float32(10)).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "本周游玩").FontSize(presentation.SizeQuickFine).FontWeight(500).TextColor(presentation.PanelFaint).SingleLine()
				ui.Spacer(c)
				if len(games) > 0 {
					ui.Text(c, fmt.Sprintf("%d 款", len(games))).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
				}
			})
			p.dashboardGameRankList(c, games, 4, "本周暂无游玩记录")
		})
	})
}

func (p *Panel) dashboardMonth(c *ui.Context, sessions []playtime.Session, now time.Time) {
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

	ui.Row(c).FillWidth().Gap(float32(22)).AlignItems(ui.Stretch).Children(func() {
		// 左栏：26pt 清晰热力月历 + 图例（6 周月份也能完整落入 6×4 卡片内）。
		ui.Column(c).Shrink(0).Gap(float32(6)).Children(func() {
			ui.Row(c).Gap(dashMonthGap).Children(func() {
				for _, label := range []string{"日", "一", "二", "三", "四", "五", "六"} {
					ui.Box(c).Size(dashMonthCell, float32(14)).Center().Children(func() {
						ui.Text(c, label).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
					})
				}
			})
			ui.Column(c).Gap(dashMonthGap).Children(func() {
				for start := 0; start < len(cells); start += 7 {
					end := min(start+7, len(cells))
					ui.Row(c).Gap(dashMonthGap).Children(func() {
						for _, cell := range cells[start:end] {
							dashMonthDayCell(c, cell, today, baseline, func(day time.Time) { p.ShowDay(day, now) })
						}
						for range 7 - (end - start) {
							ui.Box(c).Size(dashMonthCell, dashMonthCell)
						}
					})
				}
			})
			ui.Row(c).FillWidth().Padding(float32(2), 0, 0, 0).AlignItems(ui.Center).Children(func() {
				heatLegend(c)
			})
		})

		ui.Box(c).Width(float32(1)).FillHeight().Background(presentation.ColorBorder)

		// 右栏：本月合计、活跃天数与游戏时长排行。
		ui.Column(c).Grow(1).MinWidth(0).Gap(float32(8)).Children(func() {
			meta := ""
			if activeDays > 0 {
				meta = fmt.Sprintf("活跃 %d 天 · 日均 %s", activeDays, playtime.FormatSeconds(total/int64(activeDays)))
			}
			dashFigure(c, "本月合计", total, meta)
			p.dashboardGameRankList(c, games, 4, "本月没有游戏时长统计")
		})
	})
}

func (p *Panel) dashboardGameRankList(c *ui.Context, games []playtime.GameDay, limit int, emptyText string) {
	if len(games) == 0 {
		ui.Column(c).FillWidth().Padding(float32(20), 0).AlignItems(ui.Center).Children(func() {
			ui.Text(c, emptyText).FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelFaint).SingleLine()
		})
		return
	}
	shown := games
	if len(shown) > limit {
		shown = shown[:limit]
	}
	maxSeconds := shown[0].Seconds
	ui.Column(c).FillWidth().Gap(float32(7)).Children(func() {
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
			ui.Row(c).FillWidth().Gap(float32(10)).AlignItems(ui.Center).Children(func() {
				p.cover(c, game.AppID, float32(24), float32(36))
				ui.Column(c).Grow(1).MinWidth(0).Gap(float32(4)).Children(func() {
					ui.Row(c).FillWidth().Gap(float32(8)).AlignItems(ui.Center).Children(func() {
						ui.Text(c, name).FontSize(float32(13)).FontWeight(600).TextColor(presentation.PanelInk).SingleLine().Grow(1).MinWidth(0)
						durColor := presentation.PanelFaint
						if index == 0 {
							durColor = presentation.PanelInk
						}
						ui.Text(c, playtime.FormatSeconds(game.Seconds)).FontSize(float32(12.5)).FontWeight(500).TextColor(durColor).SingleLine().Shrink(0)
					})
					dashShareBar(c, ratio, barColor)
				})
			})
		}
	})
}

func dashFigure(c *ui.Context, label string, seconds int64, meta string) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Gap(float32(12)).Children(func() {
		ui.Column(c).Gap(float32(2)).Children(func() {
			ui.Text(c, label).FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelFaint).SingleLine()
			if seconds <= 0 {
				ui.Text(c, "暂无数据").FontSize(float32(22)).FontWeight(700).TextColor(presentation.PanelFaint).SingleLine()
			} else {
				ui.Text(c, playtime.FormatSeconds(seconds)).FontSize(float32(22)).FontWeight(700).TextColor(presentation.PanelNumber).SingleLine()
			}
		})
		ui.Spacer(c)
		if meta != "" {
			ui.Text(c, meta).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine().Shrink(0)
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

func dashMonthDayCell(c *ui.Context, cell playtime.CalendarDay, today time.Time, baseline int64, open func(time.Time)) {
	if cell.Blank {
		ui.Box(c).Size(dashMonthCell, dashMonthCell)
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
	mark := ui.ButtonBase(c).Size(dashMonthCell, dashMonthCell).Radius(float32(6)).Background(presentation.HeatColor(level)).Center().Cursor(ui.CursorPointer)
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
	mark.Children(func() {
		weight := 400
		if cell.Day.Equal(today) || level >= 3 {
			weight = 600
		}
		ui.Text(c, fmt.Sprintf("%d", cell.Day.Day())).FontSize(float32(11.5)).FontWeight(weight).TextColor(ink).SingleLine()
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

func dashBarHeight(seconds, tallest int64) float32 {
	if seconds <= 0 || tallest <= 0 {
		return 3
	}
	height := dashWeekBarMax * float32(seconds) / float32(tallest)
	if height < 6 {
		height = 6
	}
	return height
}
