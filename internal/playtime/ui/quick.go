// Package ui 绘制托盘浮窗中的游戏时长区块。
package ui

import (
	"fmt"
	"time"

	"boku/internal/platform/gamepad"
	"boku/internal/playtime"
	"boku/internal/presentation"

	"github.com/egoist/mygo/ui"
)

const (
	monthCell      float32 = 20
	monthGap       float32 = 2
	weekBarMax     float32 = 48
	weekPlotHeight float32 = 62 // 柱、2pt 间隙，再加 12pt 文字
)

// Panel 是浮窗区块：今天、本周或某一个月。
//
// 当前视图选择、正在显示的周和月、月历选中的日期以及标题旁显示哪些手柄都保存在这里；
// 它们只是阅读方式，不是记录器存储的内容。
type Panel struct {
	span        int
	sunday      time.Time
	month       time.Time
	day         time.Time
	covers      map[string]*ui.Bitmap
	names       map[string]string
	skip        map[string]bool
	mark        *ui.SVG
	dualSense   *ui.SVG
	switchPro   *ui.SVG
	xbox        *ui.SVG
	controllers []gamepad.Pad
}

// SetMark 保存游戏时长卡片标题使用的图标。
func (p *Panel) SetMark(mark *ui.SVG) {
	if p == nil {
		return
	}
	p.mark = mark
}

// Draw 绘制 320pt 托盘浮窗中的游戏时长区块（保留日 / 周 / 月切换，采用更紧凑的顶栏留白）。
// 本系统上不记录数据的记录器不绘制任何内容。
func (p *Panel) Draw(c *ui.Context, recorder *playtime.Recorder) {
	if p == nil || recorder == nil || !recorder.Available() {
		return
	}
	ui.Column(c).FillWidth().
		Padding(float32(8), presentation.QuickEdge, presentation.QuickBottom, presentation.QuickEdge).
		Children(func() {
			p.drawCompactContent(c, recorder)
		})
}

// DrawFull 绘制无外框的完整游戏时长统计（兼容默认宽卡片模式）。
func (p *Panel) DrawFull(c *ui.Context, recorder *playtime.Recorder) {
	p.DrawDashboard(c, recorder, 0, 0)
}

func (p *Panel) drawCompactContent(c *ui.Context, recorder *playtime.Recorder) {
	now := time.Now()
	sessions := recorder.Sessions()
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				p.titleBadgeCompact(c)
				ui.Text(c, "游戏时长").FontSize(presentation.SizeSmall).FontWeight(600).TextColor(presentation.PanelInk).SingleLine()
				p.controllersRow(c)
			})
			ui.Spacer(c)
			spanSwitchCompact(c, &p.span)
		})
		switch p.span {
		case 1:
			p.week(c, sessions, now)
		case 2:
			p.drawMonth(c, sessions, now)
		default:
			p.today(c, sessions, now)
		}
	})
}

func (p *Panel) titleBadge(c *ui.Context) {
	p.drawTitleBadge(c, presentation.QuickTileSize, 6, presentation.QuickMarkSize)
}

func (p *Panel) titleBadgeCompact(c *ui.Context) {
	p.drawTitleBadge(c, presentation.QuickTileSize, 6, presentation.QuickMarkSize)
}

func (p *Panel) drawTitleBadge(c *ui.Context, boxSize, radius, iconSize float32) {
	if p == nil || p.mark == nil {
		return
	}
	ui.Box(c).Size(boxSize, boxSize).Shrink(0).Radius(radius).Background(presentation.SteamTile).Center().Children(func() {
		ui.Icon(c, p.mark).Size(iconSize, iconSize).TextColor(presentation.SteamInk)
	})
}

// Prepare 把已在磁盘上的封面文件解码成位图。必须在主线程、帧之前调用，
// 绝不能在视图里进行：一次点击可能触发多次绘制。
func (p *Panel) Prepare(recorder *playtime.Recorder) {
	if p == nil || recorder == nil {
		return
	}
	if p.covers == nil {
		p.covers = map[string]*ui.Bitmap{}
		p.names = map[string]string{}
		p.skip = map[string]bool{}
	}
	seen := map[string]bool{}
	for _, session := range recorder.Sessions() {
		if session.AppID == "" || seen[session.AppID] {
			continue
		}
		seen[session.AppID] = true
		if p.names[session.AppID] == "" {
			if name := recorder.StoreName(session.AppID); name != "" {
				p.names[session.AppID] = name
			}
		}
		if p.covers[session.AppID] != nil || p.skip[session.AppID] {
			continue
		}
		data := recorder.Cover(session.AppID)
		if len(data) == 0 {
			continue
		}
		bitmap, err := ui.DecodeBitmap(data)
		if err != nil {
			p.skip[session.AppID] = true
			continue
		}
		p.covers[session.AppID] = bitmap
	}
}

// ShownMonth 是日历显示的月份。未翻动过的面板显示当前月份。
func (p *Panel) ShownMonth(now time.Time) time.Time {
	loc := now.Location()
	if p == nil || p.month.IsZero() {
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	}
	return time.Date(p.month.Year(), p.month.Month(), 1, 0, 0, 0, 0, loc)
}

// ShiftMonth 按 delta 个月翻动日历，拒绝翻到当前月份之后的月份。
func (p *Panel) ShiftMonth(now time.Time, delta int) {
	if p == nil || delta == 0 {
		return
	}
	shown := p.ShownMonth(now)
	next := shown.AddDate(0, delta, 0)
	current := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	if next.After(current) {
		return
	}
	p.month = next
}

// ShownWeek 是图表显示那一周的周日。未翻动过的面板显示当前周。
func (p *Panel) ShownWeek(now time.Time) time.Time {
	anchor := now
	if p != nil && !p.sunday.IsZero() {
		anchor = p.sunday
	}
	return weekStart(anchor, now.Location())
}

// ShiftWeek 按 delta 周翻动图表，拒绝翻到当前周之后的周。
func (p *Panel) ShiftWeek(now time.Time, delta int) {
	if p == nil || delta == 0 {
		return
	}
	next := p.ShownWeek(now).AddDate(0, 0, 7*delta)
	if next.After(weekStart(now, now.Location())) {
		return
	}
	p.sunday = next
}

func weekStart(day time.Time, loc *time.Location) time.Time {
	anchor := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	return anchor.AddDate(0, 0, -int(anchor.Weekday()))
}

// ShowDay picks one day from the month calendar and switches the block to the
// day view. A day after now is clamped to today: there is nothing to show yet,
// and the calendar never moves past the current month either.
func (p *Panel) ShowDay(day, now time.Time) {
	if p == nil {
		return
	}
	loc := now.Location()
	picked := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	if today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc); picked.After(today) {
		picked = today
	}
	p.day = picked
	p.span = 0
}

// ShowToday drops the picked day so the day view falls back to the day it reads
// by default: today, or the last day that was played.
func (p *Panel) ShowToday() {
	if p == nil {
		return
	}
	p.day = time.Time{}
	p.span = 0
}

// SelectedDay is the day the calendar picked, or the zero time when it has not
// been clicked. A panel that has not been moved reads today's own day.
func (p *Panel) SelectedDay() time.Time {
	if p == nil {
		return time.Time{}
	}
	return p.day
}

func spanSwitch(c *ui.Context, selected *int) {
	drawSpanSwitch(c, selected, false)
}

func spanSwitchCompact(c *ui.Context, selected *int) {
	drawSpanSwitch(c, selected, true)
}

func drawSpanSwitch(c *ui.Context, selected *int, compact bool) {
	trackGap, trackPad, trackRadius := float32(2), float32(2), float32(8)
	segPadY, segPadX, segRadius := float32(3), float32(10), float32(6)
	fontSize := float32(presentation.SizeQuickFine)
	if compact {
		trackGap, trackPad, trackRadius = 1, 1.5, 6
		segPadY, segPadX, segRadius = 1.5, 7, 4.5
		fontSize = presentation.SizeQuickTiny
	}
	labels := []string{"日", "周", "月"}
	parts := ui.SegmentedBase(c, selected, len(labels))
	parts.Track.Shrink(0).Gap(trackGap).Padding(trackPad).Radius(trackRadius).Background(presentation.ColorMuted)
	parts.Track.Children(func() {
		for index, label := range labels {
			segment := parts.Segment(index).Padding(segPadY, segPadX).Radius(segRadius).Cursor(ui.CursorPointer)
			ink := presentation.PanelFaint
			weight := 500
			if index == *selected {
				ink = presentation.PanelInk
				weight = 600
				segment.Background(presentation.ColorSurface).Border(1, presentation.ColorBorder)
			} else {
				switch {
				case segment.Pressed():
					segment.Background(presentation.PanelPress)
				case segment.Hovered() || segment.Focused():
					ink = presentation.PanelInk
					segment.Background(presentation.PanelHover)
				}
			}
			segment.Children(func() {
				ui.Text(c, label).FontSize(fontSize).FontWeight(weight).TextColor(ink).SingleLine()
			})
		}
	})
}

func figure(c *ui.Context, label string, seconds int64) {
	ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, label).FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelFaint).SingleLine()
		ui.Text(c, playtime.FormatSeconds(seconds)).FontSize(presentation.SizeQuickNumber).FontWeight(700).TextColor(presentation.PanelNumber).SingleLine()
	})
}

func quiet(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(presentation.SizeQuickFine).TextColor(presentation.PanelFaint)
}

// sessionChip 表示一段游玩：时钟区间和时长。未结束的时段沿用该游戏的颜色。
func sessionChip(c *ui.Context, run playtime.Run, ink ui.Color) {
	line := presentation.PanelFaint
	if run.Open {
		line = ink
	}
	ui.Row(c).Grow(1).Children(func() {
		ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).
			Padding(2, 4).
			Radius(4).
			Background(presentation.PanelField).
			Children(func() {
				ui.Text(c, runWhen(run)).FontSize(presentation.SizeQuickTiny).TextColor(line).SingleLine()
				ui.Text(c, playtime.FormatSeconds(run.Seconds)).FontSize(presentation.SizeQuickTiny).TextColor(line).SingleLine()
			})
	})
}

func runWhen(run playtime.Run) string {
	start := run.StartedAt.Format("15:04")
	if run.Open {
		return start + " 起"
	}
	end := run.EndedAt.Format("15:04")
	if run.UntilMidnight {
		end = "24:00"
	}
	return start + "–" + end
}

func barHeight(seconds, tallest int64) float32 {
	if seconds <= 0 || tallest <= 0 {
		return 2
	}
	height := weekBarMax * float32(seconds) / float32(tallest)
	if height < 4 {
		height = 4
	}
	return height
}

func shortSeconds(seconds int64) string {
	if seconds <= 0 {
		return ""
	}
	if seconds < 3600 {
		minutes := seconds / 60
		if minutes < 1 {
			minutes = 1
		}
		return fmt.Sprintf("%dmin", minutes)
	}
	// 取到小时的十分位：360 秒为 0.1h，其一半进位。
	tenths := (seconds + 180) / 360
	hours, fraction := tenths/10, tenths%10
	if fraction == 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%d.%dh", hours, fraction)
}
