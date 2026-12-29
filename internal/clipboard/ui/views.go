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

	"github.com/egoist/mygo"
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

	presentation.CardSurface(ui.Row(c).FillWidth().
		Padding(float32(9), float32(10), float32(9), float32(12)).
		Radius(presentation.RadiusCard).
		Border(1, presentation.ColorBorder).
		Background(presentation.ColorSurface).
		AlignItems(ui.Center).
		Gap(float32(8))).
		Children(func() {
			s.design.QuickTile(c, s.design.Mark, presentation.ColorField, presentation.ColorText)
			ui.Text(c, content.Display).FontSize(float32(11.5)).Font(presentation.MonoFontFamily).TextColor(s.design.PanelBody).SingleLine().Grow(1).MinWidth(0)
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
				design.QuickTile(c, design.Mark, presentation.ColorMuted, presentation.ColorTextMuted)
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

// PageView 是可嵌入主窗口「工具」页的剪贴板历史视图：
// 采用桌面原生 Master-Detail 左右分栏（左 336px 列表 + 右完整内容预览与一键复制面板）。
func (s *State) PageView(c *ui.Context, design presentation.ClipboardDesign) {
	s.design = design
	if err := s.clipboardHistoryError(); err != nil {
		presentation.PageShell(c, 720, func() {
			presentation.SurfaceCard(c, func() {
				s.design.Notice(c, true, "读不到上次的历史："+s.design.FriendlyError(err))
				s.design.Notice(c, false, "新复制的仍然会记下来。")
			})
		})
		return
	}

	entries := s.clipboardHistory()
	s.pruneImageCache(entries)
	dlDone, dlTotal, dlActive := int64(0), int64(0), false
	if s.clipboard != nil {
		dlDone, dlTotal, dlActive = s.clipboard.DownloadProgress()
	}
	dlPct := s.stepDownloadProgress(c, dlDone, dlTotal, dlActive)
	if len(entries) == 0 {
		ui.Column(c).Fill().Background(presentation.ColorCanvas).Center().Gap(float32(16)).Children(func() {
			if dlActive {
				ui.Box(c).Width(float32(320)).Padding(float32(12), float32(16)).Radius(presentation.RadiusPanel).Background(presentation.ColorSurface).Border(1, presentation.ColorBorder).Children(func() {
					s.transferProgressStrip(c, "正在下载云端图片", dlDone, dlTotal, dlPct, "图片下载进度")
				})
			}
			presentation.EmptyState(c, "还没有剪贴板记录", "复制一段内容后再回来查看。", nil)
		})
		return
	}

	selected := entries[0]
	found := false
	for _, e := range entries {
		if e.ID == s.selectedID {
			selected = e
			found = true
			break
		}
	}
	if !found {
		s.selectedID = selected.ID
	}

	var preview *clipPreviewImage
	if selected.Kind == domain.ClipKindImage && selected.ImageRef != "" {
		preview = s.previewImage(selected.ImageRef)
	}

	ui.Row(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		// 左侧 336px 可滚动历史列表。
		ui.Column(c).
			Width(float32(336)).
			FillHeight().
			Shrink(0).
			Background(presentation.ColorSidebar).
			BorderWidth(0, 1, 0, 0).
			BorderColor(presentation.ColorBorder).
			Children(func() {
				if dlActive {
					ui.Column(c).
						Key("clip-download-progress").
						FillWidth().
						Shrink(0).
						Padding(float32(10), float32(12)).
						Background(presentation.ColorSurface).
						Transition(presentation.RevealTransition()).
						Children(func() {
							s.transferProgressStrip(c, "正在下载云端图片", dlDone, dlTotal, dlPct, "图片下载进度")
						})
					presentation.RowDivider(c)
				}
				ui.Scroll(c).FillWidth().Grow(1).Children(func() {
					ui.Column(c).FillWidth().Padding(float32(10)).Gap(float32(6)).Children(func() {
						for idx, entry := range entries {
							s.masterListRow(c, entry, idx, entry.ID == selected.ID)
						}
					})
				})
			})

		// 右侧完整内容预览与复制面板。
		ui.Box(c).
			FillHeight().
			Grow(1).
			MinWidth(0).
			Clip().
			Background(presentation.ColorCanvas).
			Padding(float32(18), float32(22)).
			Children(func() {
				ui.Column(c).
					Key("clip-detail-" + selected.ID).
					Fill().
					Transition(presentation.DetailPaneTransition()).
					Children(func() {
						s.detailPreviewPane(c, selected, preview)
					})
			})
	})
}

func (s *State) masterListRow(c *ui.Context, entry domain.ClipboardEntry, idx int, selected bool) {
	c.Key("clip-master-" + entry.ID)
	_, _, mark := s.kindTint(entry)
	justCopied := entry.ID == s.copiedEntry

	btn := ui.ButtonBase(c).
		Label(entry.Line()).
		FillWidth().
		Padding(float32(10), float32(12)).
		Radius(presentation.RadiusPanel).
		Transition(presentation.StaggerListRowTransition(idx)).
		Cursor(ui.CursorPointer)
	switch {
	case selected:
		btn = presentation.ControlElevation(btn.Background(presentation.ColorSurface).Border(1, presentation.ColorBorder))
	case btn.Pressed():
		btn = btn.Background(presentation.ColorActive)
	case btn.Hovered() || btn.Focused():
		btn = btn.Background(presentation.ColorHover)
	default:
		btn = btn.Background(ui.Transparent)
	}
	btn = presentation.ApplyCardPressFeedback(btn)

	btn.Children(func() {
		ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
			if entry.Kind == domain.ClipKindImage && entry.ImageBytes > 0 {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
					ui.Text(c, "图片").
						FontSize(float32(12.5)).
						LineHeight(1.45).
						TextColor(presentation.ColorText).
						SingleLine()
					ui.Text(c, ByteSize(entry.ImageBytes)).
						FontSize(float32(11.5)).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.ColorTextMuted).
						SingleLine()
				})
			} else {
				lineText := entry.Line()
				if entry.Kind == domain.ClipKindImage {
					lineText = "剪贴板图片"
				}
				txt := ui.Text(c, lineText).
					FillWidth().
					FontSize(float32(12.5)).
					LineHeight(1.45).
					MaxLines(2).
					TextColor(presentation.ColorText)
				if entry.Kind == domain.ClipKindCode || entry.Kind == domain.ClipKindJSON || entry.Kind == domain.ClipKindURL {
					txt.Font(presentation.MonoFontFamily).FontSize(float32(11.5))
				}
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(6)).Children(func() {
				if mark != nil {
					ui.Icon(c, mark).Size(float32(12), float32(12)).Shrink(0).TextColor(presentation.ColorTextFaint)
				}
				kindText := clipCardMetaLabel(entry)
				if kindText == "" {
					kindText = "文本"
				}
				ui.Text(c, kindText).
					FontSize(float32(10.5)).
					FontWeight(500).
					TextColor(presentation.ColorTextMuted).
					SingleLine()
				ui.Spacer(c)
				if justCopied {
					ui.Text(c, "已复制").
						FontSize(float32(10.5)).
						FontWeight(600).
						TextColor(presentation.ColorBrand).
						SingleLine()
				} else {
					ui.Text(c, copiedClock(entry.CopiedAt)).
						FontSize(float32(10.5)).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.ColorTextFaint).
						SingleLine()
				}
			})
		})
	})
	if btn.Clicked() {
		s.selectedID = entry.ID
		s.host.Refresh()
	}
}

func (s *State) detailPreviewPane(c *ui.Context, entry domain.ClipboardEntry, preview *clipPreviewImage) {
	justCopied := entry.ID == s.copiedEntry
	kindText := clipCardMetaLabel(entry)
	if kindText == "" {
		kindText = "文本"
	}
	metaExtra := ""
	switch entry.Kind {
	case domain.ClipKindFile:
		if len(entry.Files) > 0 {
			metaExtra = fmt.Sprintf("%d 个文件", len(entry.Files))
		}
	case domain.ClipKindImage:
		if entry.ImageBytes > 0 {
			metaExtra = ByteSize(entry.ImageBytes)
		}
	default:
		if n := utf8.RuneCountInString(strings.TrimSpace(entry.Content)); n > 0 {
			metaExtra = fmt.Sprintf("%d 字符", n)
		}
	}

	presentation.CardSurface(ui.Column(c).
		Fill().
		Background(presentation.ColorSurface).
		Border(1, presentation.ColorBorder).
		Radius(presentation.RadiusPanel).
		Clip()).
		Children(func() {
			// 预览区顶栏。
			ui.Row(c).
				FillWidth().
				Shrink(0).
				Padding(float32(12), float32(16)).
				AlignItems(ui.Center).
				Gap(float32(8)).
				Children(func() {
					presentation.IndexTag(c, strings.ToUpper(kindText))
					ui.Text(c, copiedClock(entry.CopiedAt)).
						FontSize(float32(11.5)).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.ColorTextMuted).
						SingleLine()
					if metaExtra != "" {
						ui.Text(c, metaExtra).
							FontSize(float32(11.5)).
							Font(presentation.MonoFontFamily).
							TextColor(presentation.ColorTextFaint).
							SingleLine()
					}
					ui.Spacer(c)
					if entry.Kind != domain.ClipKindFile && s.clipboard != nil && s.clipboard.CloudSyncReady() {
						sendLabel := "发送到云端"
						switch {
						case s.sendingEntry == entry.ID:
							if entry.Kind == domain.ClipKindImage {
								sendLabel = fmt.Sprintf("上传中 %d%%", int64(s.uploadDisplayPct+0.5))
							} else {
								sendLabel = "发送中…"
							}
						case s.sentEntry == entry.ID:
							sendLabel = "已发送"
						}
						if presentation.CardButton(c, sendLabel, presentation.ButtonSecondary).Clicked() {
							s.sendEntryToCloud(entry)
						}
					}
					copyLabel := "复制"
					if justCopied {
						copyLabel = "已复制"
					}
					if presentation.CardButton(c, copyLabel, presentation.ButtonPrimary).Clicked() {
						s.copyEntry(entry)
					}
				})
			if s.sendingEntry == entry.ID && entry.Kind == domain.ClipKindImage {
				upPct := s.stepUploadProgress(c)
				stage := s.uploadStage
				if stage == "" {
					stage = "正在上传图片"
				}
				ui.Column(c).
					Key("clip-upload-progress").
					FillWidth().
					Shrink(0).
					Padding(float32(0), float32(16), float32(12), float32(16)).
					Transition(presentation.RevealTransition()).
					Children(func() {
						s.transferProgressStrip(c, stage, s.uploadDone, s.uploadTotal, upPct, "图片上传进度")
					})
			}
			if s.sendError != "" {
				ui.Column(c).
					Key("clip-send-error").
					FillWidth().
					Shrink(0).
					Padding(float32(0), float32(16), float32(8), float32(16)).
					Transition(presentation.RevealTransition()).
					Children(func() {
						s.design.Notice(c, true, s.sendError)
					})
			}
			presentation.RowDivider(c)
			// 预览区正文。
			ui.Scroll(c).FillWidth().Grow(1).Children(func() {
				ui.Column(c).FillWidth().Padding(float32(18), float32(20)).Gap(float32(10)).Children(func() {
					switch {
					case entry.Kind == domain.ClipKindImage:
						if preview != nil && preview.bitmap != nil {
							ui.Image(c, preview.bitmap).FillWidth().MaxHeight(float32(420)).Radius(presentation.RadiusField).Fit(ui.Contain)
						} else {
							ui.Text(c, "图片预览加载中…").FontSize(presentation.SizeSmall).TextColor(presentation.ColorTextMuted)
						}
					case entry.Kind == domain.ClipKindFile && len(entry.Files) > 0:
						for idx, rawPath := range entry.Files {
							filePath := strings.TrimSpace(rawPath)
							if filePath == "" {
								continue
							}
							c.Key(fmt.Sprintf("clip-file-%s-%d", entry.ID, idx))
							s.detailFileItem(c, filePath)
						}
					default:
						body := entry.Content
						if strings.TrimSpace(body) == "" {
							body = entry.Line()
						}
						txt := ui.Text(c, body).
							FillWidth().
							FontSize(float32(13.5)).
							LineHeight(1.65).
							TextColor(presentation.ColorText).
							Wrap()
						if entry.Kind == domain.ClipKindCode || entry.Kind == domain.ClipKindJSON || entry.Kind == domain.ClipKindURL {
							txt.Font(presentation.MonoFontFamily).FontSize(float32(12.5))
						}
					}
				})
			})
		})
}

func (s *State) detailFileItem(c *ui.Context, filePath string) {
	openFolder := func() {
		mygo.Shell.ShowItemInFolder(filePath)
	}
	attachMenu := func(el ui.Element) ui.Element {
		return el.ContextMenu(func(m *ui.Menu) {
			if m.Item("打开所在文件夹").Chosen() {
				openFolder()
			}
			if m.Item("复制文件路径").Chosen() {
				s.copyFilePath(filePath)
			}
		})
	}

	ui.Column(c).FillWidth().Gap(float32(8)).Children(func() {
		if isImageFilePath(filePath) {
			img := s.previewFileImage(filePath)
			switch {
			case img != nil && img.bitmap != nil:
				box := attachMenu(ui.Box(c).
					FillWidth().
					Padding(float32(8)).
					Radius(presentation.RadiusField).
					Background(presentation.ColorField).
					Border(1, presentation.ColorBorder).
					Clip().
					Center())
				box.Children(func() {
					ui.Image(c, img.bitmap).FillWidth().MaxHeight(float32(400)).Radius(float32(4)).Fit(ui.Contain)
				})
			case s.fileImageLoading[filePath]:
				ui.Text(c, "图片加载中…").FontSize(presentation.SizeSmall).TextColor(presentation.ColorTextMuted)
			}
		}

		pathRow := attachMenu(ui.Row(c).
			FillWidth().
			Padding(float32(8), float32(12)).
			Radius(presentation.RadiusField).
			Background(presentation.ColorField).
			Border(1, presentation.ColorBorder).
			AlignItems(ui.Center).
			Gap(float32(10)).
			Tooltip("右键打开所在文件夹"))
		pathRow.Children(func() {
			ui.Text(c, filePath).
				FontSize(float32(12)).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.ColorTextBody).
				Wrap().
				Grow(1).
				MinWidth(0)
			if presentation.TextAction(c, "打开文件夹", presentation.ColorTextMuted).Shrink(0).Clicked() {
				openFolder()
			}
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
	card := presentation.CardSurface(ui.ButtonBase(c).
		Label(entry.Line()).
		FillWidth().
		Padding(float32(12)).
		Radius(presentation.RadiusPanel).
		Transition(presentation.HoverTransition).
		Cursor(ui.CursorPointer))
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

func formatTransferBytes(n int64) string {
	switch {
	case n < 0:
		return "0 B"
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.0f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
}

func (s *State) stepUploadProgress(c *ui.Context) int64 {
	if s.uploadTargetPct < s.uploadCeilingPct {
		gap := s.uploadCeilingPct - s.uploadTargetPct
		step := gap * 0.04
		if step < 0.15 {
			step = 0.15
		}
		s.uploadTargetPct += step
		if s.uploadTargetPct > s.uploadCeilingPct {
			s.uploadTargetPct = s.uploadCeilingPct
		}
	}
	if s.uploadDisplayPct < s.uploadTargetPct {
		diff := s.uploadTargetPct - s.uploadDisplayPct
		step := diff * 0.24
		if step < 0.4 {
			step = 0.4
		}
		s.uploadDisplayPct += step
		if s.uploadDisplayPct > s.uploadTargetPct {
			s.uploadDisplayPct = s.uploadTargetPct
		}
	}
	if s.uploadDisplayPct < 100 && (s.uploadDisplayPct < s.uploadTargetPct-0.1 || s.uploadTargetPct < s.uploadCeilingPct-0.1) {
		c.After(28 * time.Millisecond)
	}
	pct := int64(s.uploadDisplayPct + 0.5)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct
}

func (s *State) stepDownloadProgress(c *ui.Context, done, total int64, active bool) int64 {
	if !active {
		s.dlDisplayPct = 0
		return 0
	}
	target := float64(12)
	if total > 0 {
		raw := float64(done) / float64(total)
		if raw > 1 {
			raw = 1
		}
		target = 12 + raw*86
	}
	if s.dlDisplayPct < 4 {
		s.dlDisplayPct = 4
	}
	if s.dlDisplayPct < target {
		diff := target - s.dlDisplayPct
		step := diff * 0.26
		if step < 0.5 {
			step = 0.5
		}
		s.dlDisplayPct += step
		if s.dlDisplayPct > target {
			s.dlDisplayPct = target
		}
	} else if s.dlDisplayPct < 94 {
		s.dlDisplayPct += 0.2
	}
	if s.dlDisplayPct < 98 {
		c.After(28 * time.Millisecond)
	}
	pct := int64(s.dlDisplayPct + 0.5)
	if pct > 100 {
		pct = 100
	}
	return pct
}

func (s *State) transferProgressStrip(c *ui.Context, label string, done, total, pct int64, meterName string) {
	sizeDetail := ""
	switch {
	case total > 0:
		sizeDetail = formatTransferBytes(done) + " / " + formatTransferBytes(total)
	case done > 0:
		sizeDetail = formatTransferBytes(done)
	}
	ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			ui.Text(c, label).
				FontSize(float32(11.5)).
				FontWeight(500).
				TextColor(presentation.ColorTextMuted).
				SingleLine()
			ui.Spacer(c)
			if sizeDetail != "" {
				ui.Text(c, sizeDetail).
					FontSize(float32(11)).
					Font(presentation.MonoFontFamily).
					TextColor(presentation.ColorTextFaint).
					SingleLine()
			}
			ui.Text(c, fmt.Sprintf("%d%%", pct)).
				FontSize(float32(11)).
				FontWeight(600).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.ColorBrand).
				SingleLine()
		})
		presentation.ProgressBarSized(c, pct, presentation.ColorBrand, float32(6), "", meterName)
	})
}
