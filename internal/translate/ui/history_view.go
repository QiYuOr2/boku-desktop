package ui

import (
	"errors"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"boku/internal/domain"
	"boku/internal/kit"
	"boku/internal/presentation"
	"boku/internal/translate"
)

const historyMaxWidth = float32(1120)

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

// TranslationHistoryView 是嵌入主窗口「工具」页的翻译历史视图（单层分组面板 + 极简搜索条）。
func (s *State) TranslationHistoryView(c *ui.Context) {
	if !s.historyLoaded {
		s.ReloadTranslationHistory()
	}
	ui.Scroll(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		ui.Row(c).
			FillWidth().
			Justify(ui.Center).
			Padding(float32(16), presentation.PageEdge, float32(32), presentation.PageEdge).
			Children(func() {
				ui.Column(c).FillWidth().MaxWidth(historyMaxWidth).Gap(float32(16)).Children(func() {
					if s.historyErr != nil {
						message := "无法读取翻译历史。"
						if errors.Is(s.historyErr, translate.ErrHistoryUnreadable) {
							message = "无法读取翻译历史，原文件未被覆盖。"
						}
						presentation.Notice(c, presentation.NoteWarning, message)
						return
					}

					historyToolbar(c, &s.historyQuery, "搜索原文或译文", len(s.historyEntries) > 0, s.historyConfirmClr, s.clearTranslationHistory)

					entries := s.visibleTranslationHistory()
					if len(entries) == 0 {
						title := "还没有翻译历史"
						if strings.TrimSpace(s.historyQuery) != "" {
							title = "没有匹配的翻译记录"
						}
						presentation.EmptyState(c, title, "", nil)
						return
					}

					presentation.SettingsPanel(c, func() {
						for index, entry := range entries {
							if index > 0 {
								presentation.SettingsDivider(c)
							}
							s.translationHistoryRow(c, entry, index == 0, index == len(entries)-1)
						}
					})
				})
			})
	})
}

func (s *State) translationHistoryRow(c *ui.Context, entry translate.HistoryEntry, first, last bool) {
	c.Key("tr-hist-" + entry.ID)
	srcKey := entry.ID + ":src"
	dstKey := entry.ID + ":dst"
	copiedSrc := s.historyCopiedKey == srcKey && time.Since(s.historyCopiedAt) < 2*copiedMarkDuration
	copiedDst := s.historyCopiedKey == dstKey && time.Since(s.historyCopiedAt) < 2*copiedMarkDuration

	tl, tr, br, bl := presentation.PanelRowRadius(first, last)
	row := ui.Column(c).FillWidth().Padding(float32(16), float32(20)).Gap(float32(8)).Radius(tl, tr, br, bl)
	hot := row.Hovered() || s.historyConfirmDel == entry.ID || copiedSrc || copiedDst
	if hot {
		row = row.Background(presentation.ColorRowAlt)
	}
	row.Children(func() {
		ui.Text(c, entry.SourceText).
			FontSize(presentation.SizeBody).
			TextColor(presentation.ColorTextMuted).
			Wrap()
		ui.Text(c, entry.TranslatedText).
			FontSize(presentation.SizeBody).
			FontWeight(500).
			TextColor(presentation.ColorText).
			Wrap()
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			ui.Text(c, translationHistoryMeta(entry)).
				FontSize(presentation.SizeSmall).
				TextColor(presentation.ColorTextFaint).
				SingleLine()
			ui.Spacer(c)
			actions := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(12))
			if !hot {
				actions = actions.Opacity(0).PassThrough()
			}
			actions.Children(func() {
				srcLabel, srcColor := "复制原文", presentation.ColorTextMuted
				if copiedSrc {
					srcLabel, srcColor = "已复制原文", presentation.ColorBrand
				}
				if presentation.TextAction(c, srcLabel, srcColor).Clicked() {
					s.copyHistoryText(srcKey, entry.SourceText, false)
				}
				dstLabel, dstColor := "复制译文", presentation.ColorTextMuted
				if copiedDst {
					dstLabel, dstColor = "已复制译文", presentation.ColorBrand
				}
				if presentation.TextAction(c, dstLabel, dstColor).Clicked() {
					s.copyHistoryText(dstKey, entry.TranslatedText, false)
				}
				delLabel := "删除"
				if s.historyConfirmDel == entry.ID {
					delLabel = "确认删除"
				}
				if presentation.TextAction(c, delLabel, presentation.ColorDanger).Clicked() {
					s.deleteTranslationHistory(entry.ID)
				}
			})
		})
	})
}

// QRHistoryView 是嵌入主窗口「工具」页的二维码识别记录视图（单层分组面板 + 极简搜索条）。
func (s *State) QRHistoryView(c *ui.Context) {
	if !s.qrLoaded {
		s.ReloadQRHistory()
	}
	ui.Scroll(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		ui.Row(c).
			FillWidth().
			Justify(ui.Center).
			Padding(float32(16), presentation.PageEdge, float32(32), presentation.PageEdge).
			Children(func() {
				ui.Column(c).FillWidth().MaxWidth(historyMaxWidth).Gap(float32(16)).Children(func() {
					if s.qrErr != nil {
						message := "无法读取二维码记录。"
						if errors.Is(s.qrErr, translate.ErrQRHistoryUnreadable) {
							message = "无法读取二维码记录，原文件未被覆盖。"
						}
						presentation.Notice(c, presentation.NoteWarning, message)
						return
					}

					historyToolbar(c, &s.qrQuery, "搜索二维码内容", len(s.qrEntries) > 0, s.qrConfirmClr, s.clearQRHistory)

					entries := s.visibleQRHistory()
					if len(entries) == 0 {
						title := "还没有二维码记录"
						if strings.TrimSpace(s.qrQuery) != "" {
							title = "没有匹配的二维码记录"
						}
						presentation.EmptyState(c, title, "", nil)
						return
					}

					presentation.SettingsPanel(c, func() {
						for index, entry := range entries {
							if index > 0 {
								presentation.SettingsDivider(c)
							}
							s.qrHistoryRow(c, entry, index == 0, index == len(entries)-1)
						}
					})
				})
			})
	})
}

func (s *State) qrHistoryRow(c *ui.Context, entry translate.QREntry, first, last bool) {
	c.Key("qr-hist-" + entry.ID)
	copied := s.qrCopiedID == entry.ID && time.Since(s.qrCopiedAt) < 2*copiedMarkDuration

	tl, tr, br, bl := presentation.PanelRowRadius(first, last)
	row := ui.Column(c).FillWidth().Padding(float32(16), float32(20)).Gap(float32(8)).Radius(tl, tr, br, bl)
	hot := row.Hovered() || s.qrConfirmDel == entry.ID || copied
	if hot {
		row = row.Background(presentation.ColorRowAlt)
	}
	row.Children(func() {
		ui.Text(c, entry.Text).
			FontSize(presentation.SizeBody).
			FontWeight(500).
			TextColor(presentation.ColorText).
			Wrap()
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			ui.Text(c, formatHistoryTime(entry.DecodedAt)).
				FontSize(presentation.SizeSmall).
				TextColor(presentation.ColorTextFaint).
				SingleLine()
			ui.Spacer(c)
			actions := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(12))
			if !hot {
				actions = actions.Opacity(0).PassThrough()
			}
			actions.Children(func() {
				if isHTTPURL(entry.Text) {
					if presentation.TextAction(c, "打开链接", presentation.ColorBrand).Clicked() {
						c.OpenURL(entry.Text)
					}
				}
				copyLabel, copyColor := "复制", presentation.ColorTextMuted
				if copied {
					copyLabel, copyColor = "已复制", presentation.ColorBrand
				}
				if presentation.TextAction(c, copyLabel, copyColor).Clicked() {
					s.copyHistoryText(entry.ID, entry.Text, true)
				}
				delLabel := "删除"
				if s.qrConfirmDel == entry.ID {
					delLabel = "确认删除"
				}
				if presentation.TextAction(c, delLabel, presentation.ColorDanger).Clicked() {
					s.deleteQRHistory(entry.ID)
				}
			})
		})
	})
}

func historyToolbar(c *ui.Context, query *string, placeholder string, hasEntries, confirmClear bool, onClear func()) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(12)).Children(func() {
		ui.Column(c).
			Grow(1).
			Background(presentation.ColorSurface).
			Border(1, presentation.ColorBorder).
			Radius(presentation.RadiusField).
			Children(func() {
				ui.TextInput(c, query).
					Placeholder(placeholder).
					SingleLine().
					FillWidth().
					Height(float32(presentation.HeightControl)).
					Padding(0, float32(12)).
					Background(ui.Transparent).
					Border(0, ui.Transparent).
					FocusRing(false).
					FontSize(presentation.SizeBody).
					FixedLineHeight(presentation.InputLineHeight(presentation.SizeBody)).
					TextColor(presentation.ColorInputValue)
			})
		if hasEntries {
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
	return strings.Join(parts, " · ")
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
