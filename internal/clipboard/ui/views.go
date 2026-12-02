package ui

import (
	"boku/internal/clipboard"
	"boku/internal/domain"
	"boku/internal/presentation"
	"github.com/egoist/mygo/ui"
	"strconv"
	"time"
)

// QuickView 绘制快捷窗口底部的一行剪贴板内容。有实际内容时才绘制。
func (s *State) QuickView(c *ui.Context, design presentation.ClipboardDesign) {
	s.design = design
	content, ok := s.clipboardLatest()

	if content.Display == "" || !ok {
		return
	}

	ui.Column(c).FillWidth().
		Padding(float32(4), float32(12), float32(10), float32(12)).
		Children(func() {
			ui.Row(c).FillWidth().
				Padding(float32(6), float32(10)).
				Radius(float32(8)).
				Border(1, s.design.PanelBorder).
				Background(s.design.PanelField).
				AlignItems(ui.Center).
				Gap(float32(8)).
				Children(func() {
					ui.Icon(c, s.design.Mark).Size(float32(14), float32(14)).Shrink(0).TextColor(s.design.PanelFaint)
					ui.Text(c, content.Display).FontSize(s.design.SizeSmall).TextColor(s.design.PanelBody).SingleLine()
					ui.Spacer(c)
					if button := s.quickHistoryButton(c); button.Clicked() {
						s.openHistory()
					}
				})
		})
}

// quickHistoryButton 是从剪贴板行进入历史的入口。
func (s *State) quickHistoryButton(c *ui.Context) ui.Element {
	return s.design.WordButton(c, "历史")
}

// clipboardLatest 返回最近一次观测到的记录，以及是否有内容。
func (s *State) clipboardLatest() (domain.ClipRecord, bool) {
	if s.clipboard == nil {
		return domain.ClipRecord{}, false
	}
	return s.clipboard.Latest()
}

// clipboardHistorySize 返回用户选择的记录范围。
func (s *State) clipboardHistorySize() int {
	if s.clipboard == nil {
		return clipboard.DefaultHistorySize
	}
	return s.clipboard.Settings().KeepsHistory()
}

// clipboardHistory 返回记录中的复制内容，新的在前，最多为用户选择的条数。
func (s *State) clipboardHistory() []domain.ClipboardEntry {
	if s.clipboard == nil {
		return nil
	}
	return s.clipboard.History(s.clipboardHistorySize())
}

// clipboardHistoryError 返回读取历史失败的原因（若有）。
func (s *State) clipboardHistoryError() error {
	if s.clipboard == nil {
		return nil
	}
	return s.clipboard.HistoryError()
}

// DashboardContent 绘制可嵌入主窗口看板 Bento 卡片的最近 N 条剪贴板记录：
// 采用极简 90/10 中性风格（无多余彩色底块与行间分割线），与看板其余模块头高及间距统一。
func (s *State) DashboardContent(c *ui.Context, design presentation.ClipboardDesign, limit int, onOpenAll func()) {
	s.design = design
	if limit <= 0 {
		limit = 5
	}
	entries := s.clipboardHistory()
	if len(entries) > limit {
		entries = entries[:limit]
	}
	ui.Column(c).Fill().Gap(float32(8)).Children(func() {
		ui.Row(c).FillWidth().Padding(0, float32(8)).AlignItems(ui.Center).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(float32(8)).Children(func() {
				ui.Box(c).Size(float32(20), float32(20)).Shrink(0).Radius(float32(6)).Background(presentation.ColorMuted).Center().Children(func() {
					ui.Icon(c, design.Mark).Size(float32(12), float32(12)).TextColor(presentation.ColorTextMuted)
				})
				ui.Text(c, "剪贴板").
					FontSize(presentation.SizeQuickName).
					FontWeight(600).
					TextColor(presentation.PanelInk).
					SingleLine()
				if len(entries) > 0 {
					ui.Box(c).Background(presentation.ColorMuted).Radius(float32(10)).Padding(float32(2), float32(6)).Children(func() {
						ui.Text(c, strconv.Itoa(len(entries))).FontSize(presentation.SizeQuickTiny).FontWeight(600).TextColor(presentation.ColorTextMuted).SingleLine()
					})
				}
			})
			ui.Spacer(c)
			if onOpenAll != nil && presentation.TextAction(c, "全部", presentation.ColorTextMuted).Clicked() {
				onOpenAll()
			}
		})
		if err := s.clipboardHistoryError(); err != nil {
			ui.Column(c).FillWidth().Padding(0, float32(8)).Children(func() {
				s.design.Notice(c, true, "读不到历史："+s.design.FriendlyError(err))
			})
			return
		}
		if len(entries) == 0 {
			ui.Column(c).FillWidth().Padding(0, float32(8)).Children(func() {
				ui.Text(c, "暂无剪贴板记录").
					FontSize(presentation.SizeQuickFine).
					TextColor(presentation.PanelFaint).
					SingleLine()
			})
			return
		}
		ui.Column(c).FillWidth().Grow(1).Gap(float32(2)).Children(func() {
			for _, entry := range entries {
				s.dashboardRow(c, entry)
			}
		})
	})
}

func (s *State) dashboardRow(c *ui.Context, entry domain.ClipboardEntry) {
	c.Key("dash-clip-" + entry.ID)
	iconBg, iconInk, mark := s.kindTint(entry)
	row := ui.ButtonBase(c).FillWidth().
		Padding(float32(5), float32(8)).
		Radius(presentation.RadiusField).
		AlignItems(ui.Center).
		Gap(float32(8)).
		Cursor(ui.CursorPointer)
	justCopied := entry.ID == s.copiedEntry
	switch {
	case justCopied:
		row = row.Background(presentation.ColorBrandTint)
		iconBg = presentation.ColorBrandTintStrong
		iconInk = presentation.ColorBrand
	case row.Pressed():
		row = row.Background(presentation.ColorActive)
	case row.Hovered() || row.Focused():
		row = row.Background(presentation.ColorMuted)
		if entry.Kind == domain.ClipKindText {
			iconBg = presentation.ColorSurface
			iconInk = presentation.ColorText
		}
	}
	row.Children(func() {
		ui.Box(c).Size(float32(20), float32(20)).Shrink(0).Radius(float32(6)).Background(iconBg).Center().Children(func() {
			ui.Icon(c, mark).Size(float32(12), float32(12)).TextColor(iconInk)
		})
		ui.Text(c, entry.Line()).
			FontSize(presentation.SizeQuickFine).
			TextColor(presentation.ColorTextBody).
			Font(fontOf(entry)).
			SingleLine().
			Grow(1).
			MinWidth(0)
		if justCopied {
			ui.Text(c, "已复制").
				FontSize(presentation.SizeQuickTiny).
				FontWeight(500).
				TextColor(presentation.ColorBrand).
				SingleLine().
				Shrink(0)
		} else {
			ui.Text(c, copiedClock(entry.CopiedAt)).
				FontSize(presentation.SizeQuickTiny).
				TextColor(presentation.PanelFaint).
				SingleLine().
				Shrink(0)
		}
	})
	if row.Clicked() {
		s.copyEntry(entry)
	}
}

// PageView 是可嵌入主窗口「工具」页的剪贴板历史视图（不调用 c.Root()），
// 与设置页及看板统一采用 90/10 中性单层面板：普通文本保持中性灰，非文本类型用轻淡语义色区分。
func (s *State) PageView(c *ui.Context, design presentation.ClipboardDesign) {
	s.design = design
	presentation.PageShell(c, 840, func() {
		presentation.ModuleHeader(c, design.Mark, presentation.ColorTextMuted, "剪贴板历史", "最近 "+strconv.Itoa(s.clipboardHistorySize())+" 条", func() {
			ui.Text(c, "点击即复制").FontSize(presentation.SizeSmall).TextColor(presentation.ColorTextMuted).SingleLine()
		})

		if err := s.clipboardHistoryError(); err != nil {
			presentation.SurfaceCard(c, func() {
				s.design.Notice(c, true, "读不到上次的历史："+s.design.FriendlyError(err))
				s.design.Notice(c, false, "新复制的仍然会记下来。")
			})
			return
		}

		entries := s.clipboardHistory()
		if len(entries) == 0 {
			presentation.SurfaceCard(c, func() {
				presentation.EmptyState(c, "还没有剪贴板记录", "复制一段内容后再回来查看。", nil)
			})
			return
		}

		presentation.SettingsPanel(c, func() {
			for index, entry := range entries {
				if index > 0 {
					presentation.SettingsDivider(c)
				}
				s.historyRow(c, entry)
			}
		})
	})
}

// historyRow 绘制一条记录：普通文本中性灰，特殊类型用轻淡语义底与图标色标出，复制成功以品牌绿提示。
func (s *State) historyRow(c *ui.Context, entry domain.ClipboardEntry) {
	c.Key("hist-clip-" + entry.ID)
	badgeBg, badgeInk, mark := s.kindTint(entry)
	iconBg, iconInk := badgeBg, badgeInk
	label := historyLabel(entry)
	row := ui.ButtonBase(c).FillWidth().
		Padding(float32(12), float32(16)).
		AlignItems(ui.Center).
		Gap(float32(12)).
		Cursor(ui.CursorPointer)
	justCopied := entry.ID == s.copiedEntry
	switch {
	case justCopied:
		row = row.Background(presentation.ColorBrandTint)
		iconBg = presentation.ColorBrandTintStrong
		iconInk = presentation.ColorBrand
	case row.Pressed():
		row = row.Background(presentation.ColorActive)
	case row.Hovered() || row.Focused():
		row = row.Background(presentation.ColorHover)
		if entry.Kind == domain.ClipKindText {
			iconBg = presentation.ColorSurface
			iconInk = presentation.ColorText
		}
	}
	row.Children(func() {
		ui.Box(c).Size(float32(28), float32(28)).Shrink(0).Radius(presentation.RadiusField).Background(iconBg).Center().Children(func() {
			ui.Icon(c, mark).Size(float32(15), float32(15)).TextColor(iconInk)
		})
		ui.Text(c, entry.Line()).
			FontSize(presentation.SizeBody).
			TextColor(presentation.ColorText).
			Font(fontOf(entry)).
			SingleLine().
			Grow(1).
			MinWidth(0)
		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			if entry.Note != "" {
				s.design.Notice(c, true, entry.Note)
			}
			if label != "" {
				ui.Box(c).Padding(float32(2), float32(6)).Radius(float32(6)).Background(badgeBg).Children(func() {
					ui.Text(c, label).FontSize(presentation.SizeFine).FontWeight(500).TextColor(badgeInk).SingleLine()
				})
			}
			if justCopied {
				ui.Text(c, "已复制").
					FontSize(presentation.SizeSmall).
					FontWeight(500).
					TextColor(presentation.ColorBrand).
					SingleLine()
			} else {
				ui.Text(c, copiedClock(entry.CopiedAt)).
					FontSize(presentation.SizeSmall).
					TextColor(presentation.ColorTextMuted).
					SingleLine()
			}
		})
	})
	if row.Clicked() {
		s.copyEntry(entry)
	}
}

// kindTint 返回克制的 90/10 类型视觉编码：
// 普通文本保持中性灰，图片 / 文件 / 链接 / JSON / 代码仅在图标小块与类型胶囊上叠加低饱和语义色。
func (s *State) kindTint(entry domain.ClipboardEntry) (bg, ink ui.Color, mark *ui.SVG) {
	_, kindInk, mark := s.historyKind(entry)
	if entry.Kind == domain.ClipKindText {
		return presentation.ColorMuted, presentation.ColorTextMuted, mark
	}
	alpha := float32(0.10)
	if s.design.Dark {
		alpha = 0.18
	}
	return kindInk.Alpha(alpha), kindInk, mark
}

// inkText 返回记录文本的颜色：链接用链接色，其余用正文色。
func (s *State) inkText(entry domain.ClipboardEntry) ui.Color {
	if entry.Kind == domain.ClipKindURL {
		return s.design.ColorBlueInk
	}
	return s.design.ColorTextBody
}

// fontOf 返回记录文本的字体：代码用等宽字体以便逐字符辨认。
func fontOf(entry domain.ClipboardEntry) string {
	if entry.Kind == domain.ClipKindCode {
		return "monospace"
	}
	return ""
}

// historyKind 返回记录所用的底色、墨色与图标（图片用图片图标）。
func (s *State) historyKind(entry domain.ClipboardEntry) (tile, ink ui.Color, mark *ui.SVG) {
	switch entry.Kind {
	case domain.ClipKindImage:
		return s.design.ColorVioletTile, s.design.ColorVioletInk, s.design.HistoryImage
	case domain.ClipKindURL:
		return s.design.ColorBlueTile, s.design.ColorBlueInk, s.design.HistoryLink
	case domain.ClipKindCode:
		return s.design.ColorStoneTile, s.design.ColorStoneInk, s.design.HistoryCode
	case domain.ClipKindJSON:
		return s.design.ColorEmeraldTile, s.design.ColorEmeraldInk, s.design.HistoryText
	case domain.ClipKindFile:
		return s.design.ColorAmberTile, s.design.ColorAmberInk, s.design.HistoryText
	default:
		return s.design.ColorSkyTile, s.design.ColorSkyInk, s.design.HistoryText
	}
}

// historyLabel 返回列表旁显示的一个词：类型；图片则还带大小。
func historyLabel(entry domain.ClipboardEntry) string { return Label(entry) }

// copiedClock 返回用于列表显示的时间：今天显示时刻，更早显示日期。
func copiedClock(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	local := at.Local()
	now := time.Now()
	if local.Year() == now.Year() && local.YearDay() == now.YearDay() {
		return local.Format("15:04")
	}
	return local.Format("01-02 15:04")
}
