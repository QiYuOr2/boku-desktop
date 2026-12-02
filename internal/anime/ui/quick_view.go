package ui

import (
	"boku/internal/domain"
	"boku/internal/presentation"
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"
)

// QuickView 在托盘悬浮窗中绘制今日动画更新（带 QuickBlock 外框）；仅展示今天，无更新时整块不出现。
func (s *ViewModel) QuickView(c *ui.Context, design presentation.ReadingDesign) {
	s.design = design
	if s.service == nil || !s.service.Enabled() || s.service.Username() == "" {
		return
	}
	items, _, loading, err := s.service.View()
	today := TodayItems(items, time.Now())
	if len(today) == 0 && !loading {
		return
	}
	s.design.QuickBlock(c, func() {
		s.renderList(c, today, loading, err, "今日动画更新", false, false)
	})
}

// Content 绘制无外框的动画更新内容（含今日与未来 7 天排期），供主窗口看板套入 Bento 卡片复用。
// 今日更新以暖玫瑰色标出「今天」，未来 7 天更新以克制中性色配日期标签区分。
func (s *ViewModel) Content(c *ui.Context, design presentation.ReadingDesign, showEmpty bool) {
	s.design = design
	if s.service == nil || !s.service.Enabled() || s.service.Username() == "" {
		return
	}
	items, _, loading, err := s.service.View()
	if len(items) == 0 && !loading && !showEmpty {
		return
	}
	s.renderList(c, items, loading, err, "动画更新", showEmpty, true)
}

// ContentHeader 绘制主窗口看板动画更新卡片的固定标题行，避免随列表一起滚动。
func (s *ViewModel) ContentHeader(c *ui.Context, design presentation.ReadingDesign) {
	s.design = design
	if s.service == nil || !s.service.Enabled() || s.service.Username() == "" {
		return
	}
	items, _, loading, err := s.service.View()
	updates := Group(items)
	s.renderHeader(c, "动画更新", updates, len(items), loading, err, time.Now())
}

// ContentList 绘制主窗口看板动画更新卡片的可滚动主体（错误提示、空态、排期行），不含标题行。
func (s *ViewModel) ContentList(c *ui.Context, design presentation.ReadingDesign, showEmpty bool) {
	s.design = design
	if s.service == nil || !s.service.Enabled() || s.service.Username() == "" {
		return
	}
	items, _, loading, err := s.service.View()
	if len(items) == 0 && !loading && !showEmpty {
		return
	}
	now := time.Now()
	updates := Group(items)
	ui.Column(c).FillWidth().Gap(float32(8)).Children(func() {
		s.renderBody(c, updates, loading, err, showEmpty, true, now)
	})
}

func (s *ViewModel) renderList(c *ui.Context, items []domain.EpisodeRelease, loading bool, err error, heading string, showEmpty bool, showDate bool) {
	now := time.Now()
	updates := Group(items)

	ui.Column(c).FillWidth().Gap(float32(8)).Children(func() {
		s.renderHeader(c, heading, updates, len(items), loading, err, now)
		s.renderBody(c, updates, loading, err, showEmpty, showDate, now)
	})
}

func (s *ViewModel) renderHeader(c *ui.Context, heading string, updates []SubjectUpdate, rawCount int, loading bool, err error, now time.Time) {
	hasToday := false
	for _, update := range updates {
		if _, isToday := ScheduleLabel(update.AirDate, now); isToday {
			hasToday = true
			break
		}
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			s.design.QuickTile(c, s.design.Mark, presentation.AnimeAccent.Tile, presentation.AnimeAccent.TileInk)
			ui.Text(c, heading).FontSize(s.design.SizeQuickName).FontWeight(600).TextColor(s.design.PanelInk).SingleLine()
			badgeBg := presentation.ColorMuted
			badgeInk := presentation.ColorTextMuted
			if hasToday {
				badgeBg = presentation.AnimeAccent.Tint
				badgeInk = presentation.AnimeAccent.Ink
			}
			ui.Box(c).Background(badgeBg).Radius(float32(10)).Padding(float32(2), float32(6)).Children(func() {
				ui.Text(c, fmt.Sprintf("%d", len(updates))).FontSize(s.design.SizeQuickTiny).FontWeight(600).TextColor(badgeInk).SingleLine()
			})
		})
		ui.Spacer(c)
		if button := s.design.RefreshButton(c, loading, err != nil && rawCount > 0); button.Clicked() && !loading {
			s.RefreshAsync(true)
		}
	})
}

func (s *ViewModel) renderBody(c *ui.Context, updates []SubjectUpdate, loading bool, err error, showEmpty bool, showDate bool, now time.Time) {
	if err != nil {
		s.design.Notice(c, true, s.design.FriendlyError(err))
	}
	if len(updates) == 0 && showEmpty && !loading && err == nil {
		emptyText := "今天暂无更新"
		if showDate {
			emptyText = "未来 7 天暂无更新"
		}
		ui.Text(c, emptyText).FontSize(s.design.SizeQuickFine).TextColor(s.design.PanelFaint).SingleLine()
	}
	for _, update := range updates {
		dateLabel, isToday := ScheduleLabel(update.AirDate, now)
		s.renderUpdateRow(c, update, dateLabel, isToday, showDate)
	}
}

func (s *ViewModel) renderUpdateRow(c *ui.Context, update SubjectUpdate, dateLabel string, isToday bool, showDate bool) {
	rowBg := presentation.ColorMuted
	rowBorder := presentation.ColorBorder
	rowHoverBg := presentation.ColorHover
	rowHoverBorder := presentation.ColorBorder
	thumbBg := presentation.ColorSurface
	thumbBorder := presentation.ColorBorder
	thumbInk := presentation.ColorTextMuted
	dateBg := presentation.ColorSurface
	dateBorder := presentation.ColorBorder
	dateInk := presentation.ColorTextMuted

	if isToday {
		rowBg = presentation.AnimeAccent.Tint
		rowBorder = presentation.AnimeAccent.Border
		rowHoverBg = presentation.AnimeAccent.Hover
		rowHoverBorder = presentation.AnimeAccent.HoverBorder
		thumbBg = presentation.AnimeAccent.Tint
		thumbBorder = presentation.AnimeAccent.Border
		thumbInk = presentation.AnimeAccent.Ink
		dateBg = presentation.AnimeAccent.Hover
		dateBorder = presentation.AnimeAccent.HoverBorder
		dateInk = presentation.AnimeAccent.Ink
	}

	row := ui.ButtonBase(c).
		Label(update.SubjectName).
		FillWidth().
		Cursor(ui.CursorPointer).
		Radius(s.design.RadiusTile).
		Padding(float32(6), float32(8)).
		Background(rowBg).
		Border(1, rowBorder)
	if row.Hovered() || row.Focused() {
		row = row.Background(rowHoverBg).Border(1, rowHoverBorder)
	}
	row.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			var cover *ui.Bitmap
			if s != nil {
				cover = s.Cover(update.SubjectID)
			}
			thumbnail := ui.Box(c).Size(float32(32), float32(32)).Shrink(0).Radius(s.design.RadiusField).Background(thumbBg).Border(1, thumbBorder).Center()
			thumbnail.Children(func() {
				if cover != nil {
					ui.Image(c, cover).Fill().Fit(ui.Cover).Radius(s.design.RadiusField)
					return
				}
				ui.Icon(c, s.design.Mark).Size(float32(14), float32(14)).TextColor(thumbInk)
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(float32(2)).Children(func() {
				ui.Text(c, update.SubjectName).FontSize(s.design.SizeQuickFine).FontWeight(600).TextColor(s.design.PanelInk).SingleLine()
				ui.Text(c, EpisodeSummary(update.Episodes)).FontSize(s.design.SizeQuickTiny).TextColor(s.design.PanelFaint).SingleLine()
			})
			if showDate && dateLabel != "" {
				weight := 500
				if isToday {
					weight = 600
				}
				ui.Box(c).Shrink(0).Padding(float32(2), float32(6)).Radius(float32(6)).Background(dateBg).Border(1, dateBorder).Children(func() {
					ui.Text(c, dateLabel).FontSize(s.design.SizeQuickTiny).FontWeight(weight).TextColor(dateInk).SingleLine()
				})
			}
			ui.Icon(c, s.design.Chevron).Size(float32(14), float32(14)).Shrink(0).TextColor(s.design.ColorTextMuted)
		})
	})
	if row.Clicked() {
		c.OpenURL(fmt.Sprintf("https://bgm.tv/subject/%d", update.SubjectID))
	}
}

// 在 presentation 线程把已抓取的图片字节转成 MyGo 位图。只在刷新后调用、从不在视图里调用，保证绘制不做 I/O 与解码。
//
// 单张封面转换失败不算刷新失败，该行回退到标记图标；失败会记录日志，因为视图对有字节缺失、非图片、无法解码三种情况的回退看起来一样，否则无从得知封面为何始终不出现。
func (s *ViewModel) PrepareCovers() {
	if s.service == nil {
		return
	}
	// 刷新失败时仍返回上一次成功的数据，其封面值得缓存，视图会继续绘制；错误会记录日志，因为屏幕上的封面在刷新成功前不会变化，否则无从解释。
	items, _, _, viewErr := s.service.View()
	if viewErr != nil {
		slog.Warn("the animation releases could not be re-read; their covers are unchanged", "event", "anime_covers_unreadable", "error", viewErr)
	}
	if s != nil {
		s.CacheCovers(items)
	}
}
