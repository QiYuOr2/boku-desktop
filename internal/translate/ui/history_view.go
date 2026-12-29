package ui

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"boku/internal/domain"
	"boku/internal/kit"
	"boku/internal/presentation"
	"boku/internal/translate"
)

const (
	historyMaxWidth     = float32(1120)
	historyDefaultWidth = float32(920)
	historyMasonryGap   = float32(12)
	qrMaxPreviewLines   = 4
)

// HasTranslationHistory 报告是否启用了翻译历史持久化。
func (s *State) HasTranslationHistory() bool {
	return s != nil && s.translate != nil && s.translate.HasHistory()
}

// HasQRHistory 报告是否启用了二维码识别记录持久化。
func (s *State) HasQRHistory() bool {
	return s != nil && s.qrHistory != nil
}

// ReloadTranslationHistory 从本地文件刷新翻译历史缓存。
func (s *State) ReloadTranslationHistory() {
	if !s.HasTranslationHistory() {
		return
	}
	entries, err := s.translate.History()
	s.historyEntries = entries
	s.historyErr = err
	s.historyLoaded = true
	s.historyConfirmDel = ""
	s.historyConfirmClr = false
}

// ReloadQRHistory 从本地文件刷新二维码识别记录缓存。
func (s *State) ReloadQRHistory() {
	if !s.HasQRHistory() {
		return
	}
	entries, err := s.qrHistory.List()
	s.qrEntries = entries
	s.qrErr = err
	s.qrLoaded = true
	s.qrConfirmDel = ""
	s.qrConfirmClr = false
}

// OnLeaveTools 离开工具页时收起尚未确认的删除 / 清空态。
func (s *State) OnLeaveTools() {
	s.historyConfirmDel = ""
	s.historyConfirmClr = false
	s.qrConfirmDel = ""
	s.qrConfirmClr = false
}

func (s *State) visibleTranslationHistory() []translate.HistoryEntry {
	query := strings.ToLower(strings.TrimSpace(s.historyQuery))
	if query == "" {
		return s.historyEntries
	}
	matched := make([]translate.HistoryEntry, 0, len(s.historyEntries))
	for _, entry := range s.historyEntries {
		if strings.Contains(strings.ToLower(entry.SourceText), query) ||
			strings.Contains(strings.ToLower(entry.TranslatedText), query) ||
			strings.Contains(strings.ToLower(entry.ProviderName), query) {
			matched = append(matched, entry)
		}
	}
	return matched
}

func (s *State) visibleQRHistory() []translate.QREntry {
	query := strings.ToLower(strings.TrimSpace(s.qrQuery))
	if query == "" {
		return s.qrEntries
	}
	matched := make([]translate.QREntry, 0, len(s.qrEntries))
	for _, entry := range s.qrEntries {
		if strings.Contains(strings.ToLower(entry.Text), query) {
			matched = append(matched, entry)
		}
	}
	return matched
}

func (s *State) deleteTranslationHistory(id string) {
	if s.historyConfirmDel != id {
		s.historyConfirmDel = id
		s.historyConfirmClr = false
		s.Refresh()
		return
	}
	s.historyConfirmDel = ""
	if !s.HasTranslationHistory() {
		return
	}
	if err := s.translate.DeleteHistory(id); err != nil {
		s.historyErr = err
	} else {
		s.ReloadTranslationHistory()
	}
	s.Refresh()
}

func (s *State) clearTranslationHistory() {
	if !s.historyConfirmClr {
		s.historyConfirmClr = true
		s.historyConfirmDel = ""
		s.Refresh()
		return
	}
	s.historyConfirmClr = false
	if !s.HasTranslationHistory() {
		return
	}
	if err := s.translate.ClearHistory(); err != nil {
		s.historyErr = err
	} else {
		s.ReloadTranslationHistory()
	}
	s.Refresh()
}

func (s *State) deleteQRHistory(id string) {
	if s.qrConfirmDel != id {
		s.qrConfirmDel = id
		s.qrConfirmClr = false
		s.Refresh()
		return
	}
	s.qrConfirmDel = ""
	if !s.HasQRHistory() {
		return
	}
	if err := s.qrHistory.Delete(id); err != nil {
		s.qrErr = err
	} else {
		s.ReloadQRHistory()
	}
	s.Refresh()
}

func (s *State) clearQRHistory() {
	if !s.qrConfirmClr {
		s.qrConfirmClr = true
		s.qrConfirmDel = ""
		s.Refresh()
		return
	}
	s.qrConfirmClr = false
	if !s.HasQRHistory() {
		return
	}
	if err := s.qrHistory.Clear(); err != nil {
		s.qrErr = err
	} else {
		s.ReloadQRHistory()
	}
	s.Refresh()
}

func (s *State) copyHistoryText(key, value string, isQR bool) {
	if s.clipboard == nil || strings.TrimSpace(value) == "" {
		return
	}
	now := time.Now()
	if isQR {
		s.qrCopiedID = key
		s.qrCopiedAt = now
	} else {
		s.historyCopiedKey = key
		s.historyCopiedAt = now
	}
	s.Refresh()
	entry := domain.ClipboardEntry{
		ID:          "history-" + key,
		Kind:        domain.ClipKindText,
		Content:     value,
		Display:     value,
		ContentHash: kit.ClipContentHash(value),
		CopiedAt:    now.UTC(),
	}
	s.clipboard.CopyAsync(entry, func(error) {
		time.AfterFunc(copiedMarkDuration, func() {
			s.host.OnMain(func() {
				if isQR {
					if s.qrCopiedID == key && time.Since(s.qrCopiedAt) >= copiedMarkDuration {
						s.qrCopiedID = ""
						s.Refresh()
					}
					return
				}
				if s.historyCopiedKey == key && time.Since(s.historyCopiedAt) >= copiedMarkDuration {
					s.historyCopiedKey = ""
					s.Refresh()
				}
			})
		})
	})
}

// TranslationHistoryView 是嵌入主窗口「工具」页的翻译历史视图：
// 与剪贴板历史保持一致的桌面 Master-Detail 左右分栏（左 336px 搜索与列表 + 右侧原文/译文对照预览与操作面板）。
func (s *State) TranslationHistoryView(c *ui.Context) {
	if !s.historyLoaded {
		s.ReloadTranslationHistory()
	}
	entries := s.visibleTranslationHistory()
	if s.historyErr != nil {
		presentation.PageShell(c, 720, func() {
			presentation.SurfaceCard(c, func() {
				message := "无法读取翻译历史。"
				if errors.Is(s.historyErr, translate.ErrHistoryUnreadable) {
					message = "无法读取翻译历史，原文件未被覆盖。"
				}
				presentation.Notice(c, presentation.NoteWarning, message)
			})
		})
		return
	}
	if len(s.historyEntries) == 0 {
		historyEmptyCanvas(c, s.translationMark,
			"还没有翻译历史",
			"划词或截图翻译后，原文与译文会自动保存在这里",
			false, nil)
		return
	}

	var selected *translate.HistoryEntry
	for i := range entries {
		if entries[i].ID == s.historySelectedID {
			selected = &entries[i]
			break
		}
	}
	if selected == nil && len(entries) > 0 {
		selected = &entries[0]
		s.historySelectedID = selected.ID
	}

	ui.Row(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		// 左侧 336px：顶部紧凑搜索与清空 + 可滚动记录列表。
		ui.Column(c).
			Width(float32(336)).
			FillHeight().
			Shrink(0).
			Background(presentation.ColorSidebar).
			BorderWidth(0, 1, 0, 0).
			BorderColor(presentation.ColorBorder).
			Children(func() {
				ui.Column(c).FillWidth().Shrink(0).Padding(float32(10), float32(10), float32(8), float32(10)).Gap(float32(8)).Children(func() {
					ui.Row(c).
						FillWidth().
						Height(float32(34)).
						Background(presentation.ColorSurface).
						Border(1, presentation.ColorBorder).
						Radius(presentation.RadiusField).
						Padding(0, float32(10)).
						AlignItems(ui.Center).
						Gap(float32(6)).
						Children(func() {
							ui.TextInput(c, &s.historyQuery).
								Placeholder("搜索原文、译文或引擎").
								SingleLine().
								Grow(1).
								MinWidth(0).
								Height(float32(30)).
								Padding(0).
								Background(ui.Transparent).
								Border(0, ui.Transparent).
								FocusRing(false).
								FontSize(float32(12.5)).
								FixedLineHeight(presentation.InputLineHeight(12.5)).
								TextColor(presentation.ColorInputValue)
							if strings.TrimSpace(s.historyQuery) != "" {
								if presentation.TextAction(c, "清除", presentation.ColorTextMuted).Clicked() {
									s.historyQuery = ""
									s.Refresh()
								}
							}
						})
					ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(0, float32(2)).Children(func() {
						countText := fmt.Sprintf("TOTAL %d", len(s.historyEntries))
						if strings.TrimSpace(s.historyQuery) != "" {
							countText = fmt.Sprintf("MATCH %d / %d", len(entries), len(s.historyEntries))
						}
						ui.Text(c, countText).
							FontSize(float32(10.5)).
							Font(presentation.MonoFontFamily).
							TextColor(presentation.ColorTextFaint).
							SingleLine()
						ui.Spacer(c)
						clrLabel := "清空"
						clrColor := presentation.ColorTextMuted
						if s.historyConfirmClr {
							clrLabel = "确认清空"
							clrColor = presentation.ColorDanger
						}
						if presentation.TextAction(c, clrLabel, clrColor).Clicked() {
							s.clearTranslationHistory()
						}
					})
				})
				presentation.RowDivider(c)
				if len(entries) == 0 {
					ui.Column(c).FillWidth().Padding(float32(28), float32(16)).AlignItems(ui.Center).Gap(float32(6)).Children(func() {
						ui.Text(c, "没有匹配的记录").FontSize(float32(13)).TextColor(presentation.ColorTextMuted)
						if presentation.TextAction(c, "清空搜索", presentation.ColorBrand).Clicked() {
							s.historyQuery = ""
							s.Refresh()
						}
					})
					return
				}
				ui.Scroll(c).FillWidth().Grow(1).Children(func() {
					ui.Column(c).FillWidth().Padding(float32(10)).Gap(float32(6)).Children(func() {
						for idx, entry := range entries {
							isSelected := selected != nil && entry.ID == selected.ID
							s.translationMasterRow(c, entry, idx, isSelected)
						}
					})
				})
			})

		// 右侧完整原文/译文对照预览区。
		ui.Box(c).
			FillHeight().
			Grow(1).
			MinWidth(0).
			Clip().
			Background(presentation.ColorCanvas).
			Padding(float32(18), float32(22)).
			Children(func() {
				if selected == nil {
					ui.Column(c).Key("tr-detail-empty").Fill().Transition(presentation.DetailPaneTransition()).Children(func() {
						presentation.EmptyState(c, "选择一条翻译记录查看详情", "", nil)
					})
					return
				}
				ui.Column(c).
					Key("tr-detail-" + selected.ID).
					Fill().
					Transition(presentation.DetailPaneTransition()).
					Children(func() {
						s.translationDetailPane(c, *selected)
					})
			})
	})
}

func (s *State) translationMasterRow(c *ui.Context, entry translate.HistoryEntry, idx int, selected bool) {
	c.Key("tr-master-" + entry.ID)
	btn := ui.ButtonBase(c).
		Label(entry.TranslatedText).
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
		ui.Column(c).FillWidth().Gap(float32(5)).Children(func() {
			ui.Text(c, strings.TrimSpace(entry.TranslatedText)).
				FillWidth().
				FontSize(float32(13)).
				FontWeight(500).
				LineHeight(1.45).
				MaxLines(2).
				TextColor(presentation.ColorText)
			ui.Text(c, strings.TrimSpace(entry.SourceText)).
				FillWidth().
				FontSize(float32(11.5)).
				SingleLine().
				TextColor(presentation.ColorTextMuted)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(6)).Children(func() {
				translationMetaRow(c, translationCardFooterMetaParts(entry), float32(10.5))
				ui.Text(c, formatHistoryTime(entry.CreatedAt)).
					FontSize(float32(10.5)).
					Font(presentation.MonoFontFamily).
					TextColor(presentation.ColorTextFaint).
					SingleLine().
					Shrink(0)
			})
		})
	})
	if btn.Clicked() {
		s.historySelectedID = entry.ID
		s.historyConfirmDel = ""
		s.Refresh()
	}
}

func (s *State) translationDetailPane(c *ui.Context, entry translate.HistoryEntry) {
	srcKey := entry.ID + ":src"
	dstKey := entry.ID + ":dst"
	copiedSrc := s.historyCopiedKey == srcKey && time.Since(s.historyCopiedAt) < 2*copiedMarkDuration
	copiedDst := s.historyCopiedKey == dstKey && time.Since(s.historyCopiedAt) < 2*copiedMarkDuration
	confirmDel := s.historyConfirmDel == entry.ID

	presentation.CardSurface(ui.Column(c).
		Fill().
		Background(presentation.ColorSurface).
		Border(1, presentation.ColorBorder).
		Radius(presentation.RadiusPanel).
		Clip()).
		Children(func() {
			ui.Row(c).
				FillWidth().
				Shrink(0).
				Padding(float32(12), float32(16)).
				AlignItems(ui.Center).
				Gap(float32(8)).
				Children(func() {
					presentation.IndexTag(c, translationCardFooterMeta(entry))
					ui.Text(c, formatHistoryTime(entry.CreatedAt)).
						FontSize(float32(11.5)).
						Font(presentation.MonoFontFamily).
						TextColor(presentation.ColorTextFaint).
						SingleLine()
					ui.Spacer(c)
					srcLabel := "复制原文"
					if copiedSrc {
						srcLabel = "已复制原文"
					}
					if presentation.CardButton(c, srcLabel, presentation.ButtonSecondary).Clicked() {
						s.copyHistoryText(srcKey, entry.SourceText, false)
					}
					dstLabel := "复制译文"
					if copiedDst {
						dstLabel = "已复制译文"
					}
					if presentation.CardButton(c, dstLabel, presentation.ButtonPrimary).Clicked() {
						s.copyHistoryText(dstKey, entry.TranslatedText, false)
					}
					delLabel := "删除"
					delColor := presentation.ColorTextMuted
					if confirmDel {
						delLabel = "确认删除"
						delColor = presentation.ColorDanger
					}
					if presentation.TextAction(c, delLabel, delColor).Clicked() {
						s.deleteTranslationHistory(entry.ID)
					}
				})
			presentation.RowDivider(c)
			ui.Scroll(c).FillWidth().Grow(1).Children(func() {
				ui.Column(c).FillWidth().Padding(float32(20), float32(22)).Gap(float32(18)).Children(func() {
					ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
						ui.Text(c, "原文").
							FontSize(float32(11)).
							FontWeight(600).
							TextColor(presentation.ColorTextFaint).
							SingleLine()
						ui.Text(c, entry.SourceText).
							FillWidth().
							FontSize(float32(13.5)).
							LineHeight(1.65).
							TextColor(presentation.ColorTextMuted).
							Wrap()
					})
					presentation.RowDivider(c)
					ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
						ui.Text(c, "译文").
							FontSize(float32(11)).
							FontWeight(600).
							TextColor(presentation.ColorTextFaint).
							SingleLine()
						ui.Text(c, entry.TranslatedText).
							FillWidth().
							FontSize(float32(15)).
							FontWeight(500).
							LineHeight(1.7).
							TextColor(presentation.ColorText).
							Wrap()
					})
				})
			})
		})
}

func (s *State) translationHistoryCard(c *ui.Context, entry translate.HistoryEntry) {
	c.Key("tr-hist-" + entry.ID)
	srcKey := entry.ID + ":src"
	dstKey := entry.ID + ":dst"
	copiedSrc := s.historyCopiedKey == srcKey && time.Since(s.historyCopiedAt) < 2*copiedMarkDuration
	copiedDst := s.historyCopiedKey == dstKey && time.Since(s.historyCopiedAt) < 2*copiedMarkDuration

	card := ui.Column(c).FillWidth().Clip().Radius(presentation.RadiusPanel)
	hot := card.Hovered() || s.historyConfirmDel == entry.ID || copiedSrc || copiedDst
	border := presentation.ColorBorder
	if copiedSrc || copiedDst {
		border = presentation.ColorBrand
	} else if hot {
		border = presentation.ColorTextMuted.Alpha(0.45)
	}
	card = card.Background(presentation.ColorSurface).Border(1, border)

	footRadius := float32(presentation.RadiusPanel - 1)
	card.Children(func() {
		// 上半：原文（弱化墨色，安静衬托译文）。
		ui.Column(c).FillWidth().Padding(float32(14), float32(16), float32(11), float32(16)).Children(func() {
			ui.Text(c, entry.SourceText).
				FillWidth().
				MinWidth(0).
				FontSize(float32(13)).
				LineHeight(1.6).
				TextColor(presentation.ColorTextMuted).
				Wrap()
		})

		ui.Row(c).FillWidth().Height(1).Background(presentation.ColorHairline)

		// 下半：译文（主墨色 + 500 字重，视觉焦点清晰）。
		ui.Column(c).FillWidth().Padding(float32(11), float32(16), float32(13), float32(16)).Children(func() {
			ui.Text(c, entry.TranslatedText).
				FillWidth().
				MinWidth(0).
				FontSize(float32(14)).
				FontWeight(500).
				LineHeight(1.6).
				TextColor(presentation.ColorText).
				Wrap()
		})

		// 页脚：固定 36px 高度避免悬停切换操作按钮时卡片高度抖动。
		ui.Row(c).
			FillWidth().
			Height(float32(36)).
			Background(presentation.ColorCardFoot).
			Radius(0, 0, footRadius, footRadius).
			BorderWidth(1, 0, 0, 0).
			BorderColor(presentation.ColorHairline).
			Padding(0, float32(12), 0, float32(16)).
			AlignItems(ui.Center).
			Gap(float32(8)).
			Children(func() {
				translationMetaRow(c, translationCardFooterMetaParts(entry), presentation.SizeFine)

				if hot {
					ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(4)).Children(func() {
						srcLabel := "原文"
						if copiedSrc {
							srcLabel = "已复制"
						}
						if historyCardChipBtn(c, s.copyMark, srcLabel, "复制原文", copiedSrc, false, false).Clicked() {
							s.copyHistoryText(srcKey, entry.SourceText, false)
						}
						dstLabel := "译文"
						if copiedDst {
							dstLabel = "已复制"
						}
						if historyCardChipBtn(c, s.copyMark, dstLabel, "复制译文", copiedDst, false, false).Clicked() {
							s.copyHistoryText(dstKey, entry.TranslatedText, false)
						}
						confirmDel := s.historyConfirmDel == entry.ID
						delLabel := "删除"
						if confirmDel {
							delLabel = "确认删除"
						}
						if historyCardChipBtn(c, nil, delLabel, delLabel, false, true, confirmDel).Clicked() {
							s.deleteTranslationHistory(entry.ID)
						}
					})
				} else {
					ui.Text(c, formatHistoryTime(entry.CreatedAt)).
						FontSize(presentation.SizeFine).
						TextColor(presentation.ColorTextFaint).
						SingleLine().
						Shrink(0)
				}
			})
	})
}

func translationCardFooterMetaParts(entry translate.HistoryEntry) []string {
	parts := make([]string, 0, 3)
	if entry.TargetLang != domain.LangUnknown {
		if entry.SourceLang != domain.LangUnknown {
			parts = append(parts, langName(entry.SourceLang)+" → "+langName(entry.TargetLang))
		} else {
			parts = append(parts, langName(entry.TargetLang))
		}
	}
	if entry.Kind == translate.HistoryKindImage {
		parts = append(parts, "截图")
	}
	if name := strings.TrimSpace(entry.ProviderName); name != "" {
		parts = append(parts, name)
	}
	if len(parts) == 0 {
		return []string{"翻译"}
	}
	return parts
}

func translationCardFooterMeta(entry translate.HistoryEntry) string {
	return strings.Join(translationCardFooterMetaParts(entry), "  ")
}

func translationMetaRow(c *ui.Context, parts []string, fontSize float32) {
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(float32(8)).Clip().Children(func() {
		for i, part := range parts {
			txt := ui.Text(c, part).
				FontSize(fontSize).
				TextColor(presentation.ColorTextFaint).
				SingleLine()
			if i == len(parts)-1 {
				txt.MinWidth(0)
			} else {
				txt.Shrink(0)
			}
		}
	})
}

func translationMasonryColumns(width float32) int {
	switch {
	case width >= 980:
		return 3
	case width >= 540:
		return 2
	default:
		return 1
	}
}

func estimateTranslationCardHeight(entry translate.HistoryEntry, colWidth float32) float32 {
	const chrome = float32(84)
	innerW := colWidth - 32
	if innerW < 140 {
		innerW = 140
	}
	srcLines := estimateWrappedLines(entry.SourceText, innerW, 13)
	dstLines := estimateWrappedLines(entry.TranslatedText, innerW, 14)
	return float32(srcLines)*20.8 + float32(dstLines)*22.4 + chrome
}

func estimateWrappedLines(text string, innerW, fontSize float32) int {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 1
	}
	charsPerLine := max(14, int(innerW/(fontSize*0.85)))
	lines := 0
	for _, para := range strings.Split(strings.ReplaceAll(trimmed, "\r\n", "\n"), "\n") {
		n := utf8.RuneCountInString(para)
		if n == 0 {
			lines++
		} else {
			lines += (n + charsPerLine - 1) / charsPerLine
		}
	}
	if lines < 1 {
		return 1
	}
	return lines
}

func distributeTranslationMasonry(entries []translate.HistoryEntry, cols int, heightOf func(translate.HistoryEntry) float32) [][]translate.HistoryEntry {
	if cols < 1 {
		cols = 1
	}
	buckets := make([][]translate.HistoryEntry, cols)
	heights := make([]float32, cols)
	for _, entry := range entries {
		best := 0
		for i := 1; i < cols; i++ {
			if heights[i] < heights[best] {
				best = i
			}
		}
		buckets[best] = append(buckets[best], entry)
		h := float32(130)
		if heightOf != nil {
			h = heightOf(entry)
		}
		heights[best] += h + historyMasonryGap
	}
	return buckets
}

// QRHistoryView 是嵌入主窗口「工具」页的二维码识别记录视图：
// 与同级「剪贴板历史」完全统一的 3 列单层卡片语法（内容优先 + 底部极简元信息行），
// 对链接、Wi-Fi、验证器、邮箱等格式做人性化提炼，而非直接堆叠原始协议串和彩色标签。
func (s *State) QRHistoryView(c *ui.Context) {
	if !s.qrLoaded {
		s.ReloadQRHistory()
	}
	entries := s.visibleQRHistory()
	if s.qrErr == nil && len(s.qrEntries) == 0 {
		emptyMark := s.qrMark
		if emptyMark == nil {
			emptyMark = s.screenshotMark
		}
		historyEmptyCanvas(c, emptyMark,
			"还没有二维码记录",
			"截图识别屏幕上的二维码后，记录会整理在这里",
			false, nil)
		return
	}
	ui.Scroll(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		ui.Row(c).
			FillWidth().
			Justify(ui.Center).
			Padding(float32(16), presentation.PageEdge, float32(32), presentation.PageEdge).
			Children(func() {
				c.Key("qr-history-shell")
				shell := ui.Column(c).FillWidth().MaxWidth(historyMaxWidth).Gap(float32(14))
				if bounds := shell.Bounds(); bounds.W > 200 {
					s.qrWidth = bounds.W
				}
				shell.Children(func() {
					if s.qrErr != nil {
						message := "无法读取二维码记录。"
						if errors.Is(s.qrErr, translate.ErrQRHistoryUnreadable) {
							message = "无法读取二维码记录，原文件未被覆盖。"
						}
						presentation.Notice(c, presentation.NoteWarning, message)
						return
					}

					historyToolbar(c, &s.qrQuery, "搜索二维码内容",
						len(entries), len(s.qrEntries),
						s.qrConfirmClr, s.clearQRHistory, s.Refresh)

					if len(entries) == 0 {
						historyEmptyInline(c,
							"没有匹配的二维码记录",
							"换个关键词试试，或清空当前搜索",
							func() {
								s.qrQuery = ""
								s.Refresh()
							})
						return
					}

					width := s.qrWidth
					if width <= 200 {
						width = historyDefaultWidth
					}
					cols := qrMasonryColumns(width)
					colWidth := (width - float32(cols-1)*historyMasonryGap) / float32(cols)
					buckets := distributeQRMasonry(entries, cols, func(entry translate.QREntry) float32 {
						return estimateQRCardHeight(entry, colWidth)
					})

					ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(historyMasonryGap).Children(func() {
						for colIdx, colEntries := range buckets {
							c.Key(fmt.Sprintf("qr-masonry-col-%d", colIdx))
							ui.Column(c).Grow(1).MinWidth(0).Gap(historyMasonryGap).Children(func() {
								for _, entry := range colEntries {
									s.qrHistoryCard(c, entry)
								}
							})
						}
					})
				})
			})
	})
}

type qrPayloadInfo struct {
	kind      string
	primary   string
	secondary string
	isURL     bool
}

func classifyQRPayload(text string) qrPayloadInfo {
	trimmed := strings.TrimSpace(text)
	lower := strings.ToLower(trimmed)
	switch {
	case isHTTPURL(trimmed):
		u, err := url.Parse(trimmed)
		if err == nil && u.Host != "" {
			pathPart := strings.TrimSuffix(u.Path, "/")
			if u.Fragment != "" {
				pathPart += "#" + u.Fragment
			}
			if u.RawQuery != "" {
				pathPart += "?" + u.RawQuery
			}
			return qrPayloadInfo{
				kind:      "链接",
				primary:   u.Host,
				secondary: wrapQRPayload(pathPart),
				isURL:     true,
			}
		}
		return qrPayloadInfo{
			kind:    "链接",
			primary: wrapQRPayload(trimmed),
			isURL:   true,
		}
	case strings.HasPrefix(strings.ToUpper(trimmed), "WIFI:"):
		ssid, sec := parseWiFiInfo(trimmed)
		if ssid == "" {
			ssid = "Wi-Fi 配置"
		}
		detail := "无线网络配置"
		if sec != "" {
			detail = sec + "  点击复制完整配置"
		}
		return qrPayloadInfo{
			kind:      "Wi-Fi",
			primary:   ssid,
			secondary: detail,
		}
	case strings.HasPrefix(lower, "otpauth://"):
		issuer, account := parseOTPInfo(trimmed)
		primary := issuer
		if primary == "" {
			primary = account
		}
		if primary == "" {
			primary = "二步验证密钥"
		}
		secondary := "验证器配置  点击复制"
		if issuer != "" && account != "" && account != issuer {
			secondary = account
		}
		return qrPayloadInfo{
			kind:      "验证器",
			primary:   primary,
			secondary: secondary,
		}
	case strings.HasPrefix(lower, "mailto:"):
		u, err := url.Parse(trimmed)
		addr := strings.TrimPrefix(trimmed, "mailto:")
		subj := ""
		if err == nil {
			if u.Opaque != "" {
				addr = u.Opaque
			}
			subj = strings.TrimSpace(u.Query().Get("subject"))
		}
		return qrPayloadInfo{
			kind:      "邮箱",
			primary:   addr,
			secondary: subj,
		}
	case strings.HasPrefix(lower, "tel:"):
		return qrPayloadInfo{
			kind:    "电话",
			primary: strings.TrimSpace(trimmed[4:]),
		}
	default:
		return qrPayloadInfo{
			kind:    "文本",
			primary: wrapQRPayload(trimmed),
		}
	}
}

func parseWiFiInfo(raw string) (ssid, security string) {
	body := raw[len("WIFI:"):]
	for _, part := range strings.Split(body, ";") {
		switch {
		case strings.HasPrefix(part, "S:"):
			ssid = strings.TrimSpace(part[2:])
		case strings.HasPrefix(part, "T:"):
			security = strings.TrimSpace(part[2:])
		}
	}
	return ssid, security
}

func parseOTPInfo(raw string) (issuer, account string) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", ""
	}
	issuer = strings.TrimSpace(u.Query().Get("issuer"))
	label := strings.Trim(u.Path, "/")
	if decoded, err := url.PathUnescape(label); err == nil {
		label = decoded
	}
	if idx := strings.Index(label, ":"); idx >= 0 {
		if issuer == "" {
			issuer = strings.TrimSpace(label[:idx])
		}
		account = strings.TrimSpace(label[idx+1:])
	} else {
		account = strings.TrimSpace(label)
	}
	return issuer, account
}

func (s *State) qrHistoryCard(c *ui.Context, entry translate.QREntry) {
	c.Key("qr-hist-" + entry.ID)
	copied := s.qrCopiedID == entry.ID && time.Since(s.qrCopiedAt) < 2*copiedMarkDuration
	info := classifyQRPayload(entry.Text)

	card := ui.Column(c).
		FillWidth().
		Clip().
		Radius(presentation.RadiusPanel).
		Padding(float32(14), float32(15), float32(12), float32(15)).
		Gap(float32(12))

	hot := card.Hovered() || s.qrConfirmDel == entry.ID || copied
	bg := presentation.ColorSurface
	border := presentation.ColorBorder
	switch {
	case copied:
		bg = presentation.ColorBrandTint
		border = presentation.ColorBrand
	case hot:
		border = presentation.ColorTextMuted.Alpha(0.45)
	}
	card = presentation.CardSurface(card.Background(bg).Border(1, border))

	card.Children(func() {
		// 主内容区：点击直接复制原始内容，视觉层级克制清晰。
		bodyBtn := ui.ButtonBase(c).
			Label(entry.Text).
			FillWidth().
			MinWidth(0).
			Clip().
			Padding(0).
			Background(ui.Transparent).
			Cursor(ui.CursorPointer)
		bodyBtn.Children(func() {
			ui.Column(c).FillWidth().Gap(float32(4)).Children(func() {
				primaryColor := presentation.ColorText
				if info.isURL {
					primaryColor = presentation.ColorBlueInk
				}
				primaryWeight := 500
				if info.kind == "文本" {
					primaryWeight = 400
				}
				ui.Text(c, info.primary).
					FillWidth().
					MinWidth(0).
					FontSize(float32(13.5)).
					FontWeight(primaryWeight).
					LineHeight(1.5).
					TextColor(primaryColor).
					Wrap().
					MaxLines(qrMaxPreviewLines)
				if info.secondary != "" {
					ui.Text(c, info.secondary).
						FillWidth().
						MinWidth(0).
						FontSize(float32(12)).
						LineHeight(1.45).
						TextColor(presentation.ColorTextMuted).
						Wrap().
						MaxLines(2)
				}
			})
		})
		if bodyBtn.Clicked() {
			s.copyHistoryText(entry.ID, entry.Text, true)
		}

		// 底行：与剪贴板历史一致的 20×20 图标小块 + 类型标签 + 时间/悬停操作。
		iconBg, iconInk, mark := s.qrKindTint(info.kind)
		if copied {
			iconBg = presentation.ColorBrandTintStrong
			iconInk = presentation.ColorBrand
		}
		// 固定 24px 高度与悬停按钮等高，避免悬停时卡片高度抖动。
		ui.Row(c).FillWidth().Height(float32(24)).AlignItems(ui.Center).Gap(float32(6)).Children(func() {
			if mark != nil {
				ui.Box(c).Size(float32(20), float32(20)).Shrink(0).Radius(float32(6)).Background(iconBg).Center().Children(func() {
					ui.Icon(c, mark).Size(float32(12), float32(12)).TextColor(iconInk)
				})
			}
			ui.Text(c, info.kind).
				FontSize(presentation.SizeFine).
				FontWeight(500).
				TextColor(iconInk).
				SingleLine().
				Shrink(0)
			ui.Spacer(c)
			if hot {
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(4)).Children(func() {
					if info.isURL {
						if historyCardChipBtn(c, nil, "打开", "在浏览器中打开", true, false, false).Clicked() {
							c.OpenURL(strings.TrimSpace(entry.Text))
						}
					}
					copyLabel := "复制"
					if copied {
						copyLabel = "已复制"
					}
					if historyCardChipBtn(c, s.copyMark, copyLabel, "复制内容", copied, false, false).Clicked() {
						s.copyHistoryText(entry.ID, entry.Text, true)
					}
					confirmDel := s.qrConfirmDel == entry.ID
					delLabel := "删除"
					if confirmDel {
						delLabel = "确认删除"
					}
					if historyCardChipBtn(c, nil, delLabel, delLabel, false, true, confirmDel).Clicked() {
						s.deleteQRHistory(entry.ID)
					}
				})
			} else {
				ui.Text(c, formatHistoryTime(entry.DecodedAt)).
					FontSize(presentation.SizeFine).
					TextColor(presentation.ColorTextFaint).
					SingleLine().
					Shrink(0)
			}
		})
	})
}

func (s *State) qrKindTint(kind string) (bg, ink ui.Color, mark *ui.SVG) {
	alpha := float32(0.10)
	if s.dark != nil && s.dark() {
		alpha = 0.18
	}
	switch kind {
	case "链接":
		return presentation.ColorBlueInk.Alpha(alpha), presentation.ColorBlueInk, s.qrLinkMark
	case "Wi-Fi":
		return presentation.ColorEmeraldInk.Alpha(alpha), presentation.ColorEmeraldInk, s.qrWiFiMark
	case "验证器":
		return presentation.ColorVioletInk.Alpha(alpha), presentation.ColorVioletInk, s.qrShieldMark
	case "邮箱":
		return presentation.ColorAmberInk.Alpha(alpha), presentation.ColorAmberInk, s.qrMailMark
	case "电话":
		return presentation.ColorSkyInk.Alpha(alpha), presentation.ColorSkyInk, s.qrPhoneMark
	default:
		return presentation.ColorMuted, presentation.ColorTextMuted, s.qrTextMark
	}
}

// wrapQRPayload 为无空格的长串在标点与定长处插入零宽断点，防止在三列卡片内溢出。
func wrapQRPayload(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(trimmed) + 16)
	run := 0
	for _, r := range trimmed {
		b.WriteRune(r)
		switch r {
		case ' ', '\t', '\n':
			run = 0
		case '/', '?', '&', '=', ';', ':', '#':
			b.WriteRune('\u200b')
			run = 0
		default:
			run++
			if run >= 20 {
				b.WriteRune('\u200b')
				run = 0
			}
		}
	}
	return b.String()
}

func qrMasonryColumns(width float32) int {
	switch {
	case width >= 760:
		return 3
	case width >= 480:
		return 2
	default:
		return 1
	}
}

func estimateQRCardHeight(entry translate.QREntry, colWidth float32) float32 {
	const chrome = float32(58)
	info := classifyQRPayload(entry.Text)
	innerW := colWidth - 30
	if innerW < 120 {
		innerW = 120
	}
	lines := estimateWrappedLines(info.primary, innerW, 13.5)
	if lines > qrMaxPreviewLines {
		lines = qrMaxPreviewLines
	}
	h := float32(lines)*20 + chrome
	if info.secondary != "" {
		secLines := min(2, estimateWrappedLines(info.secondary, innerW, 12))
		h += float32(secLines)*18 + 4
	}
	return h
}

func distributeQRMasonry(entries []translate.QREntry, cols int, heightOf func(translate.QREntry) float32) [][]translate.QREntry {
	if cols < 1 {
		cols = 1
	}
	buckets := make([][]translate.QREntry, cols)
	heights := make([]float32, cols)
	for _, entry := range entries {
		best := 0
		for i := 1; i < cols; i++ {
			if heights[i] < heights[best] {
				best = i
			}
		}
		buckets[best] = append(buckets[best], entry)
		h := float32(96)
		if heightOf != nil {
			h = heightOf(entry)
		}
		heights[best] += h + historyMasonryGap
	}
	return buckets
}

func historyToolbar(c *ui.Context, query *string, placeholder string, visibleCount, totalCount int, confirmClear bool, onClear, onRefresh func()) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(12)).Children(func() {
		ui.Row(c).
			Width(float32(280)).
			Height(float32(34)).
			Background(presentation.ColorSurface).
			Border(1, presentation.ColorBorder).
			Radius(presentation.RadiusField).
			Padding(0, float32(10), 0, float32(12)).
			AlignItems(ui.Center).
			Gap(float32(6)).
			Children(func() {
				ui.TextInput(c, query).
					Placeholder(placeholder).
					SingleLine().
					Grow(1).
					MinWidth(0).
					Height(float32(32)).
					Padding(0).
					Background(ui.Transparent).
					Border(0, ui.Transparent).
					FocusRing(false).
					FontSize(presentation.SizeBody).
					FixedLineHeight(presentation.InputLineHeight(presentation.SizeBody)).
					TextColor(presentation.ColorInputValue)
				if strings.TrimSpace(*query) != "" {
					if presentation.TextAction(c, "清除", presentation.ColorTextMuted).Clicked() {
						*query = ""
						if onRefresh != nil {
							onRefresh()
						}
					}
				}
			})
		ui.Spacer(c)
		if totalCount > 0 {
			summary := fmt.Sprintf("%d 条", totalCount)
			if strings.TrimSpace(*query) != "" {
				summary = fmt.Sprintf("%d / %d 条", visibleCount, totalCount)
			}
			ui.Text(c, summary).
				FontSize(presentation.SizeFine).
				TextColor(presentation.ColorTextFaint).
				SingleLine().
				Shrink(0)

			label, ink := "清空", presentation.ColorTextMuted
			if confirmClear {
				label, ink = "确认清空", presentation.ColorDanger
			}
			if presentation.TextAction(c, label, ink).Clicked() {
				onClear()
			}
		}
	})
}

func historyEmptyCanvas(c *ui.Context, mark *ui.SVG, title, detail string, showClear bool, onClear func()) {
	ui.Column(c).
		Fill().
		Background(presentation.ColorCanvas).
		Justify(ui.Center).
		AlignItems(ui.Center).
		Padding(float32(24)).
		Gap(float32(8)).
		Children(func() {
			if mark != nil {
				ui.Icon(c, mark).Size(float32(22), float32(22)).TextColor(presentation.ColorTextFaint)
			}
			ui.Text(c, title).
				FontSize(presentation.SizeSection).
				FontWeight(500).
				TextColor(presentation.ColorTextMuted)
			if detail != "" {
				ui.Text(c, detail).
					FontSize(presentation.SizeSmall).
					TextColor(presentation.ColorTextFaint).
					TextAlign(ui.Center)
			}
			if showClear && onClear != nil {
				ui.Spacer(c).Height(float32(2)).Shrink(0)
				if presentation.TextAction(c, "清空搜索", presentation.ColorBrand).Clicked() {
					onClear()
				}
			}
		})
}

func historyEmptyInline(c *ui.Context, title, detail string, onClear func()) {
	ui.Column(c).
		FillWidth().
		Padding(float32(64), presentation.PageEdge).
		AlignItems(ui.Center).
		Gap(float32(8)).
		Children(func() {
			ui.Text(c, title).
				FontSize(presentation.SizeSection).
				FontWeight(500).
				TextColor(presentation.ColorTextMuted)
			if detail != "" {
				ui.Text(c, detail).
					FontSize(presentation.SizeSmall).
					TextColor(presentation.ColorTextFaint)
			}
			if onClear != nil {
				ui.Spacer(c).Height(float32(2)).Shrink(0)
				if presentation.TextAction(c, "清空搜索", presentation.ColorBrand).Clicked() {
					onClear()
				}
			}
		})
}

func translationHistoryMeta(entry translate.HistoryEntry) string {
	parts := make([]string, 0, 4)
	if entry.Kind == translate.HistoryKindImage {
		parts = append(parts, "截图")
	}
	if entry.TargetLang != domain.LangUnknown {
		if entry.SourceLang != domain.LangUnknown {
			parts = append(parts, langName(entry.SourceLang)+" → "+langName(entry.TargetLang))
		} else {
			parts = append(parts, langName(entry.TargetLang))
		}
	}
	if name := strings.TrimSpace(entry.ProviderName); name != "" {
		parts = append(parts, name)
	}
	parts = append(parts, formatHistoryTime(entry.CreatedAt))
	return strings.Join(parts, "  ")
}

func formatHistoryTime(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	local := at.Local()
	now := time.Now()
	if local.Year() == now.Year() && local.YearDay() == now.YearDay() {
		return local.Format("15:04")
	}
	if local.Year() == now.Year() {
		return local.Format("01-02 15:04")
	}
	return local.Format("2006-01-02 15:04")
}

func isHTTPURL(text string) bool {
	trimmed := strings.TrimSpace(text)
	return strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "http://")
}

// historyCardChipBtn 绘制历史卡片页脚的固定高度（24px）胶囊动作按钮：
// 复制类动作带图标与轻描边，语义自解释；删除动作默认克制弱化，悬停或二次确认时转红。
func historyCardChipBtn(c *ui.Context, mark *ui.SVG, label, tooltip string, accent, danger, confirm bool) ui.Element {
	b := ui.ButtonBase(c).
		Label(label).
		Tooltip(tooltip).
		Height(float32(24)).
		Padding(0, float32(7)).
		Radius(float32(6)).
		Cursor(ui.CursorPointer)

	var (
		bg     ui.Color
		border ui.Color
		ink    ui.Color
	)
	switch {
	case danger:
		ink = presentation.ColorTextFaint
		bg = ui.Transparent
		border = ui.Transparent
		if confirm {
			ink = presentation.ColorDanger
			bg = presentation.ColorDanger.Alpha(0.12)
			border = presentation.ColorDanger.Alpha(0.35)
		} else if b.Pressed() {
			ink = presentation.ColorDanger
			bg = presentation.ColorDanger.Alpha(0.16)
		} else if b.Hovered() || b.Focused() {
			ink = presentation.ColorDanger
			bg = presentation.ColorDanger.Alpha(0.10)
		}
	case accent:
		ink = presentation.ColorBrand
		bg = presentation.ColorBrandTint
		border = presentation.ColorBrand.Alpha(0.30)
		if b.Pressed() {
			bg = presentation.ColorBrandTintStrong
		} else if b.Hovered() || b.Focused() {
			bg = presentation.ColorBrandTintStrong
		}
	default:
		ink = presentation.ColorTextMuted
		bg = presentation.ColorSurface
		border = presentation.ColorBorder
		if b.Pressed() {
			ink = presentation.ColorText
			bg = presentation.ColorActive
		} else if b.Hovered() || b.Focused() {
			ink = presentation.ColorText
			bg = presentation.ColorHover
		}
	}

	b = b.Background(bg)
	if border != ui.Transparent {
		b = b.Border(1, border)
	}
	b.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(float32(4)).Children(func() {
			if mark != nil {
				ui.Icon(c, mark).Size(float32(11), float32(11)).TextColor(ink).Shrink(0)
			}
			ui.Text(c, label).
				FontSize(presentation.SizeFine).
				FontWeight(500).
				TextColor(ink).
				SingleLine().
				Shrink(0)
		})
	})
	return b
}
