package ui

import (
	"boku/internal/domain"
	"boku/internal/presentation"
	"fmt"
	"github.com/egoist/mygo/ui"
	"time"
)

// QuickView 在托盘悬浮窗独立白卡中绘制关注的 UP（顶栏 10×14 + 通栏 1px 细线 + 扁平行）。
func (s *ViewModel) QuickView(c *ui.Context, design presentation.ReadingDesign) {
	s.design = design
	if s.service == nil || !s.service.Enabled() {
		return
	}
	uids := s.service.UIDs()
	if len(uids) == 0 {
		return
	}
	items, _, loading, err := s.service.View()
	presentation.QuickCardSection(c, func() {
		s.renderHeader(c, len(uids), len(items), loading, err)
	}, func() {
		s.renderBody(c, uids, items, err, float32(14))
	})
}

// Content 绘制无外框的关注 UP 列表，供托盘悬浮窗复用。
func (s *ViewModel) Content(c *ui.Context, design presentation.ReadingDesign) {
	s.design = design
	if s.service == nil || !s.service.Enabled() {
		return
	}
	uids := s.service.UIDs()
	if len(uids) == 0 {
		return
	}
	items, _, loading, err := s.service.View()
	ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
		s.renderHeader(c, len(uids), len(items), loading, err)
		s.renderBody(c, uids, items, err, float32(4))
	})
}

// ContentHeader 绘制主窗口看板 UP 主卡片的固定标题行，避免随列表一起滚动。
func (s *ViewModel) ContentHeader(c *ui.Context, design presentation.ReadingDesign) {
	s.design = design
	if s.service == nil || !s.service.Enabled() {
		return
	}
	uids := s.service.UIDs()
	if len(uids) == 0 {
		return
	}
	items, _, loading, err := s.service.View()
	s.renderHeader(c, len(uids), len(items), loading, err)
}

// ContentList 绘制主窗口看板 UP 主卡片的可滚动主体（错误提示与 UP 主行），不含标题行。
func (s *ViewModel) ContentList(c *ui.Context, design presentation.ReadingDesign) {
	s.design = design
	if s.service == nil || !s.service.Enabled() {
		return
	}
	uids := s.service.UIDs()
	if len(uids) == 0 {
		return
	}
	items, _, _, err := s.service.View()
	ui.Column(c).FillWidth().Children(func() {
		s.renderBody(c, uids, items, err, float32(14))
	})
}

func (s *ViewModel) renderHeader(c *ui.Context, uidCount, itemCount int, loading bool, err error) {
	_ = itemCount
	_ = err
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(float32(7)).Children(func() {
			s.design.QuickTile(c, s.design.Mark, presentation.BilibiliAccent.Tile, presentation.BilibiliAccent.TileInk)
			ui.Text(c, "B站 UP").FontSize(s.design.SizeQuickName).FontWeight(600).TextColor(s.design.PanelInk).SingleLine()
		})
		ui.Spacer(c)
		ui.Row(c).AlignItems(ui.Center).Gap(float32(6)).Children(func() {
			if loading {
				ui.Spinner(c)
			}
			ui.Text(c, fmt.Sprintf("%d 位", uidCount)).FontSize(s.design.SizeQuickFine).Font("monospace").TextColor(s.design.PanelFaint).SingleLine()
		})
	})
}

func (s *ViewModel) renderBody(c *ui.Context, uids []int64, items []domain.FollowedUpdate, err error, edgePad float32) {
	if err != nil {
		ui.Column(c).FillWidth().Padding(float32(10), edgePad).Children(func() {
			s.design.Notice(c, true, s.design.FriendlyError(err))
		})
	}
	for index, item := range items {
		if index > 0 {
			presentation.RowDivider(c)
		}
		s.bilibiliRow(c, item, edgePad)
	}
	if len(items) == 0 {
		for index, uid := range uids {
			if index > 0 {
				presentation.RowDivider(c)
			}
			s.bilibiliPlaceholderRow(c, uid, edgePad)
		}
	}
}

func (s *ViewModel) bilibiliPlaceholderRow(c *ui.Context, uid int64, edgePad float32) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(10)).Padding(float32(8), edgePad).Children(func() {
		s.bilibiliPortrait(c, s.bilibiliAvatar(uid), false)
		ui.Column(c).Grow(1).Gap(float32(4)).Children(func() {
			ui.Text(c, fmt.Sprintf("UID %d", uid)).FontSize(float32(12.5)).FontWeight(500).TextColor(s.design.PanelFaint).SingleLine()
			s.design.SkeletonBar(c, 120, 0.62)
		})
	})
}

// 头像缺失或解码失败时回退到该块的图标；直播中以绿色外圈标示。
func (s *ViewModel) bilibiliPortrait(c *ui.Context, avatar *ui.Bitmap, live bool) {
	box := ui.Box(c).Size(float32(28), float32(28)).Shrink(0).Radius(float32(14)).Background(presentation.ColorMuted).Center()
	if live {
		box = box.Border(2, presentation.ColorSuccess)
	}
	box.Children(func() {
		if avatar != nil {
			ui.Image(c, avatar).Fill().Fit(ui.Cover).Radius(float32(14))
			return
		}
		ui.Icon(c, s.design.Mark).Size(float32(13), float32(13)).TextColor(presentation.BilibiliAccent.Ink)
	})
}

func (s *ViewModel) bilibiliRow(c *ui.Context, item domain.FollowedUpdate, edgePad float32) {
	rowRadius := float32(0)
	if edgePad <= 6 {
		rowRadius = float32(6)
	}
	row := ui.ButtonBase(c).
		Label(item.CreatorName).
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
			s.bilibiliPortrait(c, s.bilibiliAvatar(item.CreatorID), item.Live)
			ui.Column(c).Grow(1).MinWidth(0).Gap(float32(2)).Children(func() {
				ui.Text(c, item.CreatorName).FontSize(float32(12.5)).FontWeight(500).TextColor(s.design.PanelInk).SingleLine()
				if item.Summary != "" {
					ui.Text(c, item.Summary).FontSize(float32(10.5)).TextColor(s.design.PanelFaint).SingleLine()
				}
			})
			if item.Live {
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(4)).Children(func() {
					ui.Box(c).Size(float32(6), float32(6)).Radius(999).Shrink(0).Background(presentation.ColorSuccess)
					ui.Text(c, "直播中").FontSize(float32(10.5)).FontWeight(500).TextColor(presentation.ColorSuccess).SingleLine()
				})
			} else if meta := RelativeTime(item.PublishedAt, time.Now()); meta != "" {
				ui.Text(c, meta).FontSize(float32(10.5)).Font("monospace").TextColor(s.design.PanelFaint).SingleLine().Shrink(0)
			}
		})
	})
	if row.Clicked() && item.URL != "" {
		c.OpenURL(item.URL)
	}
}

// 在刷新后于展示线程把已抓取的头像解码为位图，不在视图里做，绘制阶段不做 I/O。
func (s *ViewModel) CacheAvatars() {
	if s.service == nil {
		return
	}
	items, _, _, _ := s.service.View()
	uids := s.service.UIDs()
	seen := make(map[int64]bool, len(items)+len(uids))
	for _, uid := range uids {
		if seen[uid] {
			continue
		}
		seen[uid] = true
		s.CacheAvatar(uid)
	}
	for _, item := range items {
		if seen[item.CreatorID] {
			continue
		}
		seen[item.CreatorID] = true
		s.CacheAvatar(item.CreatorID)
	}
}

func (s *ViewModel) bilibiliAvatar(id int64) *ui.Bitmap {
	if s == nil {
		return nil
	}
	return s.Avatar(id)
}
