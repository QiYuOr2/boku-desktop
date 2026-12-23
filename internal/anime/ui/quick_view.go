package ui

import (
	"boku/internal/domain"
	"boku/internal/presentation"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"
)

// QuickView 在托盘悬浮窗独立白卡中绘制今日动画更新（顶栏 10×14 + 通栏 1px 细线 + 扁平行）；仅展示今天，无更新时不出现。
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
	now := time.Now()
	updates := Group(today)
	presentation.QuickCardSection(c, func() {
		s.renderHeader(c, "今日动画", updates, len(today), loading, err, now)
	}, func() {
		s.renderBody(c, updates, loading, err, false, false, float32(14), now)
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
	ui.Column(c).FillWidth().Children(func() {
		s.renderBody(c, updates, loading, err, showEmpty, true, float32(14), now)
	})
}

func (s *ViewModel) renderList(c *ui.Context, items []domain.EpisodeRelease, loading bool, err error, heading string, showEmpty bool, showDate bool) {
	now := time.Now()
	updates := Group(items)

	ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
		s.renderHeader(c, heading, updates, len(items), loading, err, now)
		s.renderBody(c, updates, loading, err, showEmpty, showDate, float32(4), now)
	})
}

func (s *ViewModel) renderHeader(c *ui.Context, heading string, updates []SubjectUpdate, rawCount int, loading bool, err error, now time.Time) {
	_ = rawCount
	todayCount := 0
	for _, update := range updates {
		if _, isToday := ScheduleLabel(update.AirDate, now); isToday {
			todayCount++
		}
	}
	badgeBg := presentation.ColorMuted
	badgeInk := presentation.ColorTextMuted
	badgeText := fmt.Sprintf("%d", len(updates))
	if todayCount > 0 {
		badgeBg = presentation.AnimeAccent.Tint
		badgeInk = presentation.AnimeAccent.Ink
		if heading == "动画更新" {
			badgeText = fmt.Sprintf("今日 %d", todayCount)
		} else {
			badgeText = fmt.Sprintf("%d", todayCount)
		}
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(float32(7)).Children(func() {
			s.design.QuickTile(c, s.design.Mark, presentation.AnimeAccent.Tile, presentation.AnimeAccent.TileInk)
			ui.Text(c, heading).FontSize(s.design.SizeQuickName).FontWeight(600).TextColor(s.design.PanelInk).SingleLine()
		})
		ui.Spacer(c)
		ui.Row(c).AlignItems(ui.Center).Gap(float32(6)).Children(func() {
			// 已有今日缓存但刷新失败时，仅在顶栏用低存在感圆点 + 短标签提示，不再在正文拉出刺眼红字条。
			if err != nil && len(updates) > 0 && !loading {
				statusLabel := animeCompactErrLabel(err)
				tip := s.design.FriendlyError(err) + "（已显示今日缓存，点击重试）"
				pill := ui.ButtonBase(c).
					Label(statusLabel).
					Tooltip(tip).
					Radius(float32(4)).
					Padding(float32(2), float32(6)).
					AlignItems(ui.Center).
					Gap(float32(4)).
					Cursor(ui.CursorPointer)
				if pill.Hovered() || pill.Focused() {
					pill = pill.Background(presentation.ColorHover)
				}
				pill.Children(func() {
					presentation.InstrumentDot(c, presentation.ColorWarning)
					ui.Text(c, statusLabel).
						FontSize(s.design.SizeQuickTiny).
						TextColor(presentation.ColorTextFaint).
						SingleLine()
				})
				if pill.Clicked() {
					s.RefreshAsync(true)
				}
			}
			if s.design.RefreshButton != nil {
				if btn := s.design.RefreshButton(c, loading, err != nil); btn.Clicked() && !loading {
					s.RefreshAsync(true)
				}
			} else if loading {
				ui.Spinner(c)
			}
			ui.Box(c).Background(badgeBg).Radius(float32(6)).Padding(float32(2), float32(7)).Children(func() {
				ui.Text(c, badgeText).FontSize(s.design.SizeQuickTiny).FontWeight(600).TextColor(badgeInk).SingleLine()
			})
		})
	})
}

func animeCompactErrLabel(err error) string {
	switch {
	case errors.Is(err, domain.ErrProviderTimeout):
		return "连接超时"
	case errors.Is(err, domain.ErrProviderUnavailable):
		return "暂不可用"
	default:
		return "刷新失败"
	}
}

func (s *ViewModel) renderBody(c *ui.Context, updates []SubjectUpdate, loading bool, err error, showEmpty bool, showDate bool, edgePad float32, now time.Time) {
	if err != nil && len(updates) == 0 {
		// 冷启动无缓存数据且失败时，采用柔和中性单行提示 + 右侧静默重试，不用大块刺眼红字。
		ui.Row(c).FillWidth().Padding(float32(12), edgePad).AlignItems(ui.Center).Gap(float32(6)).Children(func() {
			presentation.InstrumentDot(c, presentation.ColorWarning)
			ui.Text(c, animeCompactErrLabel(err)).
				FontSize(s.design.SizeQuickFine).
				TextColor(presentation.ColorTextMuted).
				Tooltip(s.design.FriendlyError(err)).
				SingleLine().
				Grow(1).
				MinWidth(0)
			if presentation.TextAction(c, "重试", presentation.ColorTextMuted).Shrink(0).Clicked() && !loading {
				s.RefreshAsync(true)
			}
		})
	}
	if len(updates) == 0 && showEmpty && !loading && err == nil {
		emptyText := "今天暂无更新"
		if showDate {
			emptyText = "未来 7 天暂无更新"
		}
		ui.Column(c).FillWidth().Padding(float32(12), edgePad).Children(func() {
			ui.Text(c, emptyText).FontSize(s.design.SizeQuickFine).TextColor(s.design.PanelFaint).SingleLine()
		})
	}
	for index, update := range updates {
		if index > 0 {
			presentation.RowDivider(c)
		}
		dateLabel, isToday := ScheduleLabel(update.AirDate, now)
		s.renderUpdateRow(c, update, dateLabel, isToday, showDate, edgePad)
	}
}

func (s *ViewModel) renderUpdateRow(c *ui.Context, update SubjectUpdate, dateLabel string, isToday bool, showDate bool, edgePad float32) {
	tagBg := presentation.ColorMuted
	tagInk := presentation.ColorTextMuted
	if isToday {
		tagBg = presentation.AnimeAccent.Tint
		tagInk = presentation.AnimeAccent.Ink
	}

	rowRadius := float32(0)
	if edgePad <= 6 {
		rowRadius = float32(6)
	}
	row := ui.ButtonBase(c).
		Label(update.SubjectName).
		FillWidth().
		Cursor(ui.CursorPointer).
		Radius(rowRadius).
		Padding(float32(8), edgePad)
	switch {
	case row.Pressed():
		row = row.Background(presentation.ColorActive)
	case row.Hovered() || row.Focused():
		row = row.Background(presentation.ColorHover)
	}
	row.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(10)).Children(func() {
			var cover *ui.Bitmap
			if s != nil {
				cover = s.Cover(update.SubjectID)
			}
			thumbnail := ui.Box(c).Size(float32(26), float32(36)).Shrink(0).Radius(float32(5)).Background(presentation.ColorMuted).Center()
			thumbnail.Children(func() {
				if cover != nil {
					ui.Image(c, cover).Fill().Fit(ui.Cover).Radius(float32(5))
					return
				}
				ui.Icon(c, s.design.Mark).Size(float32(13), float32(13)).TextColor(presentation.AnimeAccent.Ink)
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(float32(2)).Children(func() {
				ui.Text(c, update.SubjectName).FontSize(float32(12.5)).FontWeight(500).TextColor(s.design.PanelInk).SingleLine()
				ui.Text(c, EpisodeSummary(update.Episodes)).FontSize(float32(10.5)).TextColor(s.design.PanelFaint).SingleLine()
			})
			tagText := ""
			if showDate {
				tagText = dateLabel
			} else if len(update.Episodes) > 0 {
				tagText = fmt.Sprintf("EP %g", update.Episodes[0].EpisodeSort)
			}
			if tagText != "" {
				weight := 500
				if isToday {
					weight = 600
				}
				ui.Box(c).Shrink(0).Padding(float32(2), float32(7)).Radius(float32(6)).Background(tagBg).Children(func() {
					text := ui.Text(c, tagText).FontSize(float32(10.5)).FontWeight(weight).TextColor(tagInk).SingleLine()
					if !showDate {
						text.Font("monospace")
					}
				})
			}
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
