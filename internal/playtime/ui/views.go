package ui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"boku/internal/playtime"
	"boku/internal/presentation"
)

func (p *Panel) today(c *ui.Context, sessions []playtime.Session, now time.Time) {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	day := today
	// A day picked from the calendar shows that day even with no play; the
	// default follows today and, when today is empty, the last day played.
	if picked := p.SelectedDay(); !picked.IsZero() {
		day = picked
	}
	games := playtime.GamesOn(sessions, day, now)
	if p.SelectedDay().IsZero() && len(games) == 0 {
		latest, ok := playtime.LatestPlayedDay(sessions, now)
		if !ok {
			p.figureRow(c, "今天", 0, false)
			quiet(c, "今天还没有记录。")
			return
		}
		day = latest
		games = playtime.GamesOn(sessions, day, now)
	}
	var total int64
	for _, game := range games {
		total += game.Seconds
	}
	p.figureRow(c, playtime.DayHeading(day, now), total, !day.Equal(today))
	if len(games) == 0 {
		quiet(c, "这一天没有记录。")
		return
	}
	dayRibbon(c, games, day)
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		for index, game := range games {
			name := p.gameName(game)
			ink := gameInk(index)
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
				p.cover(c, game.AppID, 32, 48)
				ui.Column(c).Grow(1).Gap(4).Children(func() {
					ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(dayChip, dayChip).Radius(2).Shrink(0).Background(ink)
						ui.Text(c, name).FontSize(presentation.SizeQuickFine).FontWeight(600).TextColor(presentation.PanelInk).SingleLine().Grow(1)
						ui.Text(c, playtime.FormatSeconds(game.Seconds)).FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelFaint).SingleLine()
					})
					ui.Column(c).FillWidth().Padding(0, 0, 0, dayChip+4).Gap(4).Children(func() {
						for i := 0; i < len(game.Runs); i += 2 {
							ui.Row(c).FillWidth().Gap(4).Children(func() {
								sessionChip(c, game.Runs[i], ink)
								if i+1 < len(game.Runs) {
									sessionChip(c, game.Runs[i+1], ink)
								}
							})
						}
					})
				})
			})
		}
	})
}

// figureRow is the day view's heading: the day's name over its total, with an
// action back to today on the right when a day other than today was picked.
func (p *Panel) figureRow(c *ui.Context, label string, seconds int64, picked bool) {
	ui.Row(c).FillWidth().AlignItems(ui.Start).Children(func() {
		figure(c, label, seconds)
		ui.Spacer(c)
		if picked {
			todayLink(c, func() { p.ShowToday() })
		}
	})
}

// todayLink is the quiet action that returns the day view to today. It sits on
// the heading line and reads as a small text button, not a full-width control.
func todayLink(c *ui.Context, fn func()) {
	button := ui.ButtonBase(c).Label("回到今日").Radius(4).Cursor(ui.CursorPointer)
	if button.Clicked() {
		fn()
	}
	ink := presentation.ColorBrand
	switch {
	case button.Pressed():
		button = button.Background(presentation.PanelPress)
	case button.Hovered() || button.Focused():
		button = button.Background(presentation.PanelHover)
	}
	button.Children(func() {
		ui.Row(c).Padding(2, 4).Children(func() {
			ui.Text(c, "回到今日").FontSize(presentation.SizeQuickFine).FontWeight(600).TextColor(ink).SingleLine()
		})
	})
}

func (p *Panel) week(c *ui.Context, sessions []playtime.Session, now time.Time) {
	shown := p.ShownWeek(now)
	days := playtime.WeekContaining(sessions, shown, now)
	var total, tallest int64
	for _, day := range days {
		total += day.Seconds
		if day.Seconds > tallest {
			tallest = day.Seconds
		}
	}
	var longest playtime.GameDay
	if len(days) == 7 {
		p.weekHeading(c, days[0].Day, days[6].Day, total, now)
		games := playtime.GamesDuring(sessions, days[0].Day, days[0].Day.AddDate(0, 0, 7), now)
		if len(games) > 0 {
			longest = games[0]
		}
	}
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.End).Children(func() {
		ui.Row(c).Grow(1).AlignItems(ui.End).Children(func() {
			labels := []string{"日", "一", "二", "三", "四", "五", "六"}
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			for i, day := range days {
				ui.Column(c).Grow(1).Gap(4).AlignItems(ui.Center).Children(func() {
					fill := presentation.PlayBarEmpty
					height := float32(3)
					if day.Seconds > 0 {
						fill = presentation.PlayBar
						height = barHeight(day.Seconds, tallest)
						if day.Day.Equal(today) || (tallest > 0 && day.Seconds == tallest) {
							fill = presentation.ColorBrand
						}
					}
					// 标签跟随各自的柱子；若共用一行顶部，每个较矮的柱子上方都会留空。
					ui.Column(c).Height(weekPlotHeight).Gap(2).Justify(ui.End).AlignItems(ui.Center).Children(func() {
						if day.Seconds > 0 {
							ui.Text(c, shortSeconds(day.Seconds)).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
						}
						ui.Box(c).Width(8).Height(height).Radius(2).Background(fill)
					})
					ink := presentation.PanelFaint
					if day.Day.Equal(today) {
						ink = presentation.ColorBrand
					}
					ui.Text(c, labels[i]).FontSize(presentation.SizeQuickTiny).TextColor(ink).SingleLine()
				})
			}
		})
		if longest.AppID != "" {
			p.longest(c, longest)
		} else {
			weekNone(c)
		}
	})
}

func (p *Panel) weekHeading(c *ui.Context, start, end time.Time, total int64, now time.Time) {
	current := weekStart(now, now.Location())
	label := start.Format("1月2日") + " – " + end.Format("1月2日")
	if start.Year() != end.Year() {
		label = start.Format("2006年1月2日") + " – " + end.Format("2006年1月2日")
	}
	ui.Column(c).Gap(2).AlignItems(ui.Start).Children(func() {
		periodTitle(c, label, start.Before(current), func() { p.ShiftWeek(now, -1) }, func() { p.ShiftWeek(now, 1) })
		if total == 0 {
			ui.Text(c, "暂无数据").FontSize(presentation.SizeQuickNumber).FontWeight(700).TextColor(presentation.PanelFaint).SingleLine()
			return
		}
		ui.Text(c, playtime.FormatSeconds(total)).FontSize(presentation.SizeQuickNumber).FontWeight(700).TextColor(presentation.PanelNumber).SingleLine()
	})
}

func weekNone(c *ui.Context) {
	ui.Column(c).Width(76).Gap(4).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "最久").FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
		ui.Text(c, "暂无数据").FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
	})
}

func (p *Panel) longest(c *ui.Context, game playtime.GameDay) {
	name := p.gameName(game)
	ui.Column(c).Width(76).Gap(4).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "最久").FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
		p.cover(c, game.AppID, 48, 72)
		ui.Text(c, name).FontSize(presentation.SizeQuickTiny).FontWeight(600).TextColor(presentation.PanelInk).SingleLine()
		ui.Text(c, playtime.FormatSeconds(game.Seconds)).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
	})
}

func (p *Panel) drawMonth(c *ui.Context, sessions []playtime.Session, now time.Time) {
	shown := p.ShownMonth(now)
	current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	cells := playtime.MonthOf(sessions, shown, now)
	var total int64
	for _, cell := range cells {
		total += cell.Seconds
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	games := playtime.GamesDuring(sessions, shown, shown.AddDate(0, 1, 0), now)
	if len(games) > 3 {
		games = games[:3]
	}
	// 方块保持固定尺寸。合计在右列顶部，下方的游戏随之缩小，
	// 使右列不高于日历。
	baseline := playtime.PlayedBaseline(cells)
	weeks := (len(cells) + 6) / 7
	coverW, coverH, rowGap := leaderCover(weeks, len(games))
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Shrink(0).Gap(6).Children(func() {
			ui.Row(c).Gap(monthGap).Children(func() {
				for _, label := range []string{"日", "一", "二", "三", "四", "五", "六"} {
					ui.Box(c).Size(monthCell, 12).Center().Children(func() {
						ui.Text(c, label).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
					})
				}
			})
			for start := 0; start < len(cells); start += 7 {
				end := min(start+7, len(cells))
				ui.Row(c).Gap(monthGap).Children(func() {
					for _, cell := range cells[start:end] {
						dayCell(c, cell, today, baseline, func(day time.Time) { p.ShowDay(day, now) })
					}
					for range 7 - (end - start) {
						ui.Box(c).Size(monthCell, monthCell)
					}
				})
			}
		})
		if total == 0 {
			monthEmpty(c, weeks)
		} else {
			p.monthLeaders(c, total, games, coverW, coverH, rowGap)
		}
	})
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		heatLegend(c)
		ui.Spacer(c)
		periodTitle(c, shown.Format("2006年1月"), shown.Before(current), func() { p.ShiftMonth(now, -1) }, func() { p.ShiftMonth(now, 1) })
	})
}

// periodTitle 是周或月的翻页条：浅色底包裹箭头和文字，且只包住这一簇。
func periodTitle(c *ui.Context, label string, canForward bool, back, forward func()) {
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Radius(6).Background(presentation.PanelField).Children(func() {
		monthStep(c, "‹", true, back)
		ui.Text(c, label).FontSize(presentation.SizeQuickFine).FontWeight(600).TextColor(presentation.PanelInk).SingleLine()
		monthStep(c, "›", canForward, forward)
	})
}

func monthStep(c *ui.Context, label string, enabled bool, fn func()) {
	ink := presentation.PanelFaint
	button := ui.ButtonBase(c).Label(label).Radius(4)
	if enabled {
		ink = presentation.PanelInk
		button = button.Cursor(ui.CursorPointer)
		if button.Clicked() {
			fn()
		}
		switch {
		case button.Pressed():
			button = button.Background(presentation.PanelPress)
		case button.Hovered() || button.Focused():
			button = button.Background(presentation.PanelHover)
		}
	}
	button.Children(func() {
		ui.Box(c).Size(24, 24).Center().Children(func() {
			ui.Text(c, label).FontSize(presentation.SizeQuickName).FontWeight(600).TextColor(ink).SingleLine()
		})
	})
}

func (p *Panel) gameName(game playtime.GameDay) string {
	if p != nil && p.names != nil {
		if name := p.names[game.AppID]; name != "" {
			return name
		}
	}
	if game.Name != "" {
		return game.Name
	}
	if game.AppID == "" {
		return "游戏"
	}
	return "App " + game.AppID
}

func monthEmpty(c *ui.Context, weeks int) {
	ui.Column(c).Grow(1).Height(monthCalendarHeight(weeks)).Children(func() {
		ui.Box(c).Grow(4)
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			ui.Text(c, "本月没有游戏时长统计").FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelFaint).SingleLine()
		})
		ui.Box(c).Grow(5)
	})
}

func (p *Panel) monthLeaders(c *ui.Context, total int64, games []playtime.GameDay, coverW, coverH, rowGap float32) {
	ui.Column(c).Grow(1).Gap(rowGap).Children(func() {
		figure(c, "合计", total)
		for _, game := range games {
			name := p.gameName(game)
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				p.cover(c, game.AppID, coverW, coverH)
				ui.Column(c).Grow(1).Gap(1).Children(func() {
					title := ui.Text(c, name).FillWidth().FontSize(presentation.SizeQuickTiny).FontWeight(600).TextColor(presentation.PanelInk)
					if len(games) > 1 {
						title.SingleLine()
					}
					ui.Text(c, playtime.FormatSeconds(game.Seconds)).FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
				})
			})
		}
	})
}

// leaderCover 计算榜首游戏各行的尺寸，使其能放在月合计之下、日历之旁。
// 游戏较少时封面更大；三个游戏或较短的月份则缩小。
func leaderCover(weeks, games int) (width, height, gap float32) {
	const (
		figureH float32 = 40
		split   float32 = 8
		maxH    float32 = 28
		minH    float32 = 16
	)
	if games <= 0 {
		return 0, 0, 8
	}
	gap = 6
	if games > 2 {
		gap = 4
	}
	budget := monthCalendarHeight(weeks) - figureH - split
	row := maxH
	if games == 1 {
		row = 40
	}
	if games > 1 {
		fitted := (budget - gap*float32(games-1)) / float32(games)
		if fitted < row {
			row = fitted
		}
	} else if budget < row {
		row = budget
	}
	if row < minH {
		row = minH
	}
	if row > maxH && games > 1 {
		row = maxH
	}
	return row * 2 / 3, row, gap
}

func monthCalendarHeight(weeks int) float32 {
	if weeks < 1 {
		weeks = 1
	}
	const (
		weekday float32 = 12
		gap     float32 = 6
	)
	return weekday + float32(weeks)*monthCell + float32(weeks)*gap
}

func heatLegend(c *ui.Context) {
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "少").FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
		for level := range 5 {
			ui.Box(c).Size(10, 10).Radius(2).Background(presentation.HeatColor(level))
		}
		ui.Text(c, "多").FontSize(presentation.SizeQuickTiny).TextColor(presentation.PanelFaint).SingleLine()
	})
}

func dayCell(c *ui.Context, cell playtime.CalendarDay, today time.Time, baseline int64, open func(time.Time)) {
	if cell.Blank {
		ui.Box(c).Size(monthCell, monthCell)
		return
	}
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
	mark := ui.ButtonBase(c).Size(monthCell, monthCell).Radius(4).Background(presentation.HeatColor(level)).Center().Cursor(ui.CursorPointer)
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
		ui.Text(c, fmt.Sprintf("%d", cell.Day.Day())).FontSize(presentation.SizeQuickTiny).TextColor(ink).SingleLine()
	})
}

func (p *Panel) cover(c *ui.Context, appID string, width, height float32) {
	box := ui.Box(c).Size(width, height).Shrink(0).Radius(4).Background(presentation.PanelField)
	box.Children(func() {
		bitmap := p.covers[appID]
		if bitmap == nil {
			return
		}
		ui.Image(c, bitmap).Fill().Fit(ui.Cover).Radius(4)
	})
}
