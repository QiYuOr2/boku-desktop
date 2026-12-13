package ui

import (
	"boku/internal/clipboard"
	"boku/internal/domain"
	"boku/internal/presentation"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// QuickView 绘制快捷窗口底部的剪贴板预览卡片（独立圆角 12 白卡 + 「历史 ›」键帽，
// 融入悬浮窗主体 10px 卡片间距，不与上方卡片相撞）。有实际内容时才绘制。
func (s *State) QuickView(c *ui.Context, design presentation.ClipboardDesign) {
	s.design = design
	content, ok := s.clipboardLatest()

	if content.Display == "" || !ok {
		return
	}

	ui.Row(c).FillWidth().
		Padding(float32(9), float32(10), float32(9), float32(12)).
		Radius(presentation.RadiusCard).
		Border(1, presentation.ColorBorder).
		Background(presentation.ColorSurface).
		AlignItems(ui.Center).
		Gap(float32(8)).
		Children(func() {
			ui.Icon(c, s.design.Mark).Size(float32(14), float32(14)).Shrink(0).TextColor(s.design.PanelFaint)
			ui.Text(c, content.Display).FontSize(float32(11.5)).Font("monospace").TextColor(s.design.PanelBody).SingleLine().Grow(1).MinWidth(0)
			btn := ui.ButtonBase(c).Label("历史").
				Padding(float32(2), float32(8)).
				Radius(float32(6)).
				Background(presentation.ColorMuted).
				Border(1, presentation.ColorBorder).
				Cursor(ui.CursorPointer).
				Shrink(0)
			if btn.Hovered() || btn.Focused() {
				btn = btn.Background(presentation.ColorHover)
			}
			btn.Children(func() {
				ui.Text(c, "历史 ›").FontSize(float32(10.5)).FontWeight(500).TextColor(presentation.ColorTextMuted).SingleLine()
			})
			if btn.Clicked() {
				s.openHistory()
			}
		})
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
// 采用 1px 细线分隔的扁平单层行，与动画更新 / B站 UP 卡片保持同一头高与排版语言。
func (s *State) DashboardContent(c *ui.Context, design presentation.ClipboardDesign, limit int, onOpenAll func()) {
	s.design = design
	if limit <= 0 {
		limit = 5
	}
	entries := s.clipboardHistory()
	if len(entries) > limit {
		entries = entries[:limit]
	}
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).FillWidth().Padding(float32(10), float32(14)).AlignItems(ui.Center).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(float32(7)).Children(func() {
				ui.Icon(c, design.Mark).Size(float32(14), float32(14)).Shrink(0).TextColor(presentation.ColorTextMuted)
				ui.Text(c, "剪贴板").
					FontSize(presentation.SizeQuickName).
					FontWeight(600).
					TextColor(presentation.PanelInk).
					SingleLine()
			})
			ui.Spacer(c)
			if onOpenAll != nil {
				btn := ui.ButtonBase(c).Label("全部").
					Padding(float32(2), float32(8)).
					Radius(float32(6)).
					Background(presentation.ColorMuted).
					Border(1, presentation.ColorBorder).
					Cursor(ui.CursorPointer)
				if btn.Hovered() || btn.Focused() {
					btn = btn.Background(presentation.ColorHover)
				}
				btn.Children(func() {
					ui.Text(c, "全部 ›").FontSize(float32(10.5)).FontWeight(500).TextColor(presentation.ColorTextMuted).SingleLine()
				})
				if btn.Clicked() {
					onOpenAll()
				}
			}
		})
		presentation.RowDivider(c)
		if err := s.clipboardHistoryError(); err != nil {
			ui.Column(c).FillWidth().Padding(float32(10), float32(14)).Children(func() {
				s.design.Notice(c, true, "读不到历史："+s.design.FriendlyError(err))
			})
			return
		}
		if len(entries) == 0 {
			ui.Column(c).FillWidth().Padding(float32(12), float32(14)).Children(func() {
				ui.Text(c, "暂无剪贴板记录").
					FontSize(presentation.SizeQuickFine).
					TextColor(presentation.PanelFaint).
					SingleLine()
			})
			return
		}
		ui.Column(c).FillWidth().Grow(1).Children(func() {
			for index, entry := range entries {
				if index > 0 {
					presentation.RowDivider(c)
				}
				s.dashboardRow(c, entry)
			}
		})
	})
}

func (s *State) dashboardRow(c *ui.Context, entry domain.ClipboardEntry) {
	c.Key("dash-clip-" + entry.ID)
	iconBg, iconInk, mark := s.kindTint(entry)
	row := ui.ButtonBase(c).FillWidth().
		Padding(float32(6), float32(14)).
		AlignItems(ui.Center).
		Gap(float32(9)).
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

const (
	masonryGap          = float32(12)
	masonryMaxWidth     = float32(1120)
	masonryDefaultWidth = float32(920)
	masonryMinPreviewH  = float32(76)
	masonryMaxPreviewH  = float32(220)
	masonryFallbackImgH = float32(116)
	masonryMaxTextRunes = 280
	masonryMaxTextLines = 6
)

// PageView 是可嵌入主窗口「工具」页的剪贴板历史视图（不调用 c.Root()）：
// 顶栏已标明当前工具为「剪贴板历史」，正文不再重复嵌套标题与冗余提示文案；
// 宽画布下采用多列瀑布流单层卡片并直接预览剪贴板图片，窄画布自动收窄为 2 列 / 1 列。
func (s *State) PageView(c *ui.Context, design presentation.ClipboardDesign) {
	s.design = design
	ui.Scroll(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		ui.Row(c).
			FillWidth().
			Justify(ui.Center).
			Padding(float32(16), presentation.PageEdge, float32(32), presentation.PageEdge).
			Children(func() {
				c.Key("clip-masonry-shell")
				shell := ui.Column(c).FillWidth().MaxWidth(masonryMaxWidth).Gap(float32(12))
				if bounds := shell.Bounds(); bounds.W > 200 {
					s.masonryWidth = bounds.W
				}
				shell.Children(func() {
					if err := s.clipboardHistoryError(); err != nil {
						presentation.SurfaceCard(c, func() {
							s.design.Notice(c, true, "读不到上次的历史："+s.design.FriendlyError(err))
							s.design.Notice(c, false, "新复制的仍然会记下来。")
						})
						return
					}

					entries := s.clipboardHistory()
					s.pruneImageCache(entries)
					if len(entries) == 0 {
						presentation.SurfaceCard(c, func() {
							presentation.EmptyState(c, "还没有剪贴板记录", "复制一段内容后再回来查看。", nil)
						})
						return
					}

					width := s.masonryWidth
					if width <= 200 {
						width = masonryDefaultWidth
					}
					cols := masonryColumns(width)
					colWidth := (width - float32(cols-1)*masonryGap) / float32(cols)

					previews := make(map[string]*clipPreviewImage, len(entries))
					for _, entry := range entries {
						if entry.Kind == domain.ClipKindImage && entry.ImageRef != "" {
							previews[entry.ImageRef] = s.previewImage(entry.ImageRef)
						}
					}

					buckets := distributeMasonry(entries, cols, func(entry domain.ClipboardEntry) float32 {
						return estimateMasonryCardHeight(entry, previews[entry.ImageRef], colWidth)
					})

					ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(masonryGap).Children(func() {
						for colIdx, colEntries := range buckets {
							c.Key(fmt.Sprintf("clip-masonry-col-%d", colIdx))
							ui.Column(c).Grow(1).MinWidth(0).Gap(masonryGap).Children(func() {
								for _, entry := range colEntries {
									s.masonryCard(c, entry, previews[entry.ImageRef], colWidth)
								}
							})
						}
					})
				})
			})
	})
}

func masonryColumns(width float32) int {
	switch {
	case width >= 760:
		return 3
	case width >= 480:
		return 2
	default:
		return 1
	}
}

func masonryPreviewHeight(imgW, imgH int, colWidth float32) float32 {
	if imgW <= 0 || imgH <= 0 {
		return masonryFallbackImgH
	}
	innerW := colWidth - 24
	if innerW <= 80 {
		innerW = 240
	}
	h := innerW * float32(imgH) / float32(imgW)
	if h < masonryMinPreviewH {
		return masonryMinPreviewH
	}
	if h > masonryMaxPreviewH {
		return masonryMaxPreviewH
	}
	return h
}

func clipCardText(entry domain.ClipboardEntry) string {
	if entry.Kind == domain.ClipKindFile && len(entry.Files) > 0 {
		const maxShown = 4
		shown := entry.Files
		extra := 0
		if len(shown) > maxShown {
			extra = len(shown) - maxShown
			shown = shown[:maxShown]
		}
		lines := make([]string, 0, len(shown)+1)
		for _, path := range shown {
			base := filepath.Base(strings.TrimSpace(path))
			if base == "" || base == "." || base == string(filepath.Separator) {
				base = strings.TrimSpace(path)
			}
			if base != "" {
				lines = append(lines, base)
			}
		}
		if extra > 0 {
			lines = append(lines, fmt.Sprintf("+%d 个文件", extra))
		}
		if len(lines) > 0 {
			return strings.Join(lines, "\n")
		}
	}
	raw := strings.TrimSpace(entry.Content)
	if raw == "" {
		raw = entry.Line()
	}
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	if utf8.RuneCountInString(raw) <= masonryMaxTextRunes {
		return raw
	}
	var b strings.Builder
	count := 0
	for _, r := range raw {
		if count >= masonryMaxTextRunes {
			break
		}
		b.WriteRune(r)
		count++
	}
	b.WriteString("…")
	return b.String()
}

func estimateMasonryCardHeight(entry domain.ClipboardEntry, img *clipPreviewImage, colWidth float32) float32 {
	const chrome = float32(54) // 上下内边距 24 + 底部元信息行 20 + 间距 10
	if entry.Kind == domain.ClipKindImage {
		if img != nil {
			return masonryPreviewHeight(img.width, img.height, colWidth) + chrome
		}
		return masonryFallbackImgH + chrome
	}
	text := clipCardText(entry)
	innerW := colWidth - 24
	if innerW < 120 {
		innerW = 120
	}
	charsPerLine := max(12, int(innerW/10))
	lines := 0
	for _, para := range strings.Split(text, "\n") {
		n := utf8.RuneCountInString(para)
		if n == 0 {
			lines++
		} else {
			lines += (n + charsPerLine - 1) / charsPerLine
		}
		if lines >= masonryMaxTextLines {
			lines = masonryMaxTextLines
			break
		}
	}
	if lines < 1 {
		lines = 1
	}
	return float32(lines)*19.5 + chrome
}

func distributeMasonry(entries []domain.ClipboardEntry, cols int, heightOf func(domain.ClipboardEntry) float32) [][]domain.ClipboardEntry {
	if cols < 1 {
		cols = 1
	}
	buckets := make([][]domain.ClipboardEntry, cols)
	heights := make([]float32, cols)
	for _, entry := range entries {
		best := 0
		for i := 1; i < cols; i++ {
			if heights[i] < heights[best] {
				best = i
			}
		}
		buckets[best] = append(buckets[best], entry)
		h := float32(80)
		if heightOf != nil {
			h = heightOf(entry)
		}
		heights[best] += h + masonryGap
	}
	return buckets
}

func clipCardMetaLabel(entry domain.ClipboardEntry) string {
	if entry.Kind == domain.ClipKindImage {
		if entry.ImageBytes > 0 {
			return ByteSize(entry.ImageBytes)
		}
		return "图片"
	}
	return KindLabel(entry.Kind)
}

func (s *State) masonryCard(c *ui.Context, entry domain.ClipboardEntry, preview *clipPreviewImage, colWidth float32) {
	c.Key("hist-clip-" + entry.ID)
	badgeBg, badgeInk, mark := s.kindTint(entry)
	iconBg, iconInk := badgeBg, badgeInk
	justCopied := entry.ID == s.copiedEntry

	bg := presentation.ColorSurface
	border := presentation.ColorBorder
	card := ui.ButtonBase(c).
		Label(entry.Line()).
		FillWidth().
		Padding(float32(12)).
		Radius(presentation.RadiusPanel).
		Cursor(ui.CursorPointer)
	switch {
	case justCopied:
		bg = presentation.ColorBrandTint
		border = presentation.ColorBrand
		iconBg = presentation.ColorBrandTintStrong
		iconInk = presentation.ColorBrand
	case card.Pressed():
		bg = presentation.ColorActive
	case card.Hovered() || card.Focused():
		if entry.Kind != domain.ClipKindImage {
			bg = presentation.ColorHover
		}
		border = presentation.ColorTextMuted.Alpha(0.45)
		if entry.Kind == domain.ClipKindText {
			iconBg = presentation.ColorSurface
			iconInk = presentation.ColorText
		}
	}
	card = card.Background(bg).Border(1, border)

	card.Children(func() {
		ui.Column(c).FillWidth().Gap(float32(10)).Children(func() {
			if entry.Kind == domain.ClipKindImage {
				s.masonryImageBody(c, entry, preview, colWidth, iconInk, mark)
			} else {
				ui.Text(c, clipCardText(entry)).
					FontSize(float32(13)).
					LineHeight(1.5).
					Font(fontOf(entry)).
					TextColor(s.inkText(entry)).
					Wrap().
					MaxLines(masonryMaxTextLines)
			}
			if entry.Note != "" {
				s.design.Notice(c, true, entry.Note)
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(6)).Children(func() {
				ui.Box(c).Size(float32(20), float32(20)).Shrink(0).Radius(float32(6)).Background(iconBg).Center().Children(func() {
					ui.Icon(c, mark).Size(float32(12), float32(12)).TextColor(iconInk)
				})
				if meta := clipCardMetaLabel(entry); meta != "" {
					ui.Text(c, meta).
						FontSize(presentation.SizeFine).
						FontWeight(500).
						TextColor(badgeInk).
						SingleLine().
						Shrink(0)
				}
				ui.Spacer(c)
				if justCopied {
					ui.Text(c, "已复制").
						FontSize(presentation.SizeFine).
						FontWeight(500).
						TextColor(presentation.ColorBrand).
						SingleLine().
						Shrink(0)
				} else {
					ui.Text(c, copiedDateTime(entry.CopiedAt, time.Now())).
						FontSize(presentation.SizeFine).
						TextColor(presentation.ColorTextMuted).
						SingleLine().
						Shrink(0)
				}
			})
		})
	})
	if card.Clicked() {
		s.copyEntry(entry)
	}
}

func (s *State) masonryImageBody(c *ui.Context, entry domain.ClipboardEntry, preview *clipPreviewImage, colWidth float32, ink ui.Color, mark *ui.SVG) {
	previewH := masonryFallbackImgH
	if preview != nil {
		previewH = masonryPreviewHeight(preview.width, preview.height, colWidth)
	}
	box := ui.Box(c).
		FillWidth().
		Height(previewH).
		Radius(presentation.RadiusField).
		Background(presentation.ColorMuted).
		Clip().
		Center()
	box.Children(func() {
		if preview != nil && preview.bitmap != nil {
			ui.Image(c, preview.bitmap).Fill().Fit(ui.Contain)
			return
		}
		ui.Column(c).AlignItems(ui.Center).Gap(float32(6)).Children(func() {
			ui.Icon(c, mark).Size(float32(22), float32(22)).TextColor(ink)
			if entry.ImageRef == "" {
				ui.Text(c, entry.Line()).FontSize(presentation.SizeFine).TextColor(presentation.ColorTextMuted).SingleLine()
			}
		})
	})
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

// inkText 返回记录文本的颜色：链接用链接色，其余用主正文色。
func (s *State) inkText(entry domain.ClipboardEntry) ui.Color {
	if entry.Kind == domain.ClipKindURL {
		return s.design.ColorBlueInk
	}
	return presentation.ColorText
}

// fontOf 返回记录文本的字体：代码与 JSON 用等宽字体以便逐字符辨认。
func fontOf(entry domain.ClipboardEntry) string {
	if entry.Kind == domain.ClipKindCode || entry.Kind == domain.ClipKindJSON {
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

// copiedClock 返回用于紧凑卡片显示的时间：今天显示时刻，更早显示日期。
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

// copiedDateTime 返回剪贴板历史卡片的时间戳：始终包含日期，跨年时补全年份。
func copiedDateTime(at, now time.Time) string {
	if at.IsZero() {
		return ""
	}
	local := at.Local()
	if local.Year() == now.Local().Year() {
		return local.Format("01-02 15:04")
	}
	return local.Format("2006-01-02 15:04")
}
