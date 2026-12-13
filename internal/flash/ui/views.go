package ui

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"boku/internal/flash"
	"boku/internal/presentation"
)

const (
	flashMaxWidth      = float32(1120)
	flashBoardGap      = float32(12)
	flashDefaultBoardW = float32(920)
)

// CaptureView 是捕获卡片，沿用翻译卡片的结构。
// 输入框不画边框：聚焦时它会用强调色画边框，把这卡片变成绿框。
// 快捷键属于窗口，所以焦点在页脚时仍能保存。
func (s *State) CaptureView(c *ui.Context) {
	c.OnShortcut(ui.Cmd, ui.KeyEnter, s.commitCapture)
	if ui.Cmd != ui.Ctrl {
		c.OnShortcut(ui.Ctrl, ui.KeyEnter, s.commitCapture)
	}
	c.OnShortcut(0, ui.KeyEscape, func() {
		if s.hideCapture != nil {
			s.hideCapture()
		}
	})
	c.Root().Background(ui.Transparent).Children(func() {
		corner := float32(presentation.RadiusCard - 1)
		card := ui.Column(c).Fill().
			Background(presentation.ColorSurface).
			Radius(presentation.RadiusCard).
			Border(1, presentation.ColorBorder)
		card.Children(func() {
			ui.Column(c).FillWidth().Grow(1).
				Padding(float32(presentation.CardHeadTop), float32(presentation.CardEdge), float32(presentation.CardBodyEnd), float32(presentation.CardEdge)).
				Children(func() {
					field := ui.TextArea(c, &s.captureDraft).
						FillWidth().
						Grow(1).
						MinHeight(float32(48)).
						FocusRing(false).
						Border(0, ui.Transparent).
						Background(ui.Transparent).
						FontSize(float32(presentation.SizeCardSource)).
						FontWeight(500).
						TextColor(presentation.ColorSourceInk).
						Placeholder("记一条")
					field.Bind(&s.captureHandle)
					if s.focusCapture {
						s.captureHandle.Focus(c)
						s.focusCapture = false
					}
					if s.captureNotice != "" {
						ui.Spacer(c).Height(float32(8)).Shrink(0)
						presentation.Notice(c, presentation.NoteWarning, s.captureNotice)
					}
				})
			ui.Row(c).FillWidth().Height(1).Shrink(0).Background(presentation.ColorCardLine)
			ui.Row(c).FillWidth().Shrink(0).
				Background(presentation.ColorCardFoot).
				Radius(0, 0, corner, corner).
				Padding(float32(presentation.CardFootTop), float32(12), float32(presentation.CardFootEnd), float32(12)).
				AlignItems(ui.Center).
				Gap(float32(8)).
				Children(func() {
					ui.Text(c, "便签").
						FontSize(float32(presentation.SizeCardFoot)).
						TextColor(presentation.ColorFooterInk).
						SingleLine()
					ui.Spacer(c)
					s.cardSaveKeys(c)
					if smallPrimary(c, "保存").Clicked() {
						s.commitCapture()
					}
				})
		})
	})
}

// smallPrimary 是捕获页脚与便签保存的按钮。label 只供辅助技术读取；文字是子元素，
// 以便短行不会把它裁掉。
func smallPrimary(c *ui.Context, label string) ui.Element {
	b := ui.ButtonBase(c).Label(label).
		Padding(float32(4), float32(11)).
		Radius(float32(6)).
		Background(presentation.ColorBrand).
		Shrink(0).
		Cursor(ui.CursorPointer)
	switch {
	case b.Pressed():
		b = b.Background(presentation.ColorBrandPressed)
	case b.Hovered() || b.Focused():
		b = b.Background(presentation.ColorBrandHover)
	}
	b.Children(func() {
		ui.Text(c, label).
			FontSize(float32(presentation.SizeFine)).
			FontWeight(500).
			TextColor(presentation.ColorOnBrand).
			SingleLine()
	})
	return b
}

// PageView 是可嵌入统一主窗口的桌面便签页（不调用 c.Root()）：
// 顶部收敛单行/自适应快速记录条与紧凑搜索框，下方全宽 3 列瀑布流便签卡片，不浪费侧栏空间。
func (s *State) PageView(c *ui.Context) {
	c.OnShortcut(ui.Cmd, ui.KeyEnter, s.commit)
	if ui.Cmd != ui.Ctrl {
		c.OnShortcut(ui.Ctrl, ui.KeyEnter, s.commit)
	}
	c.OnShortcut(0, ui.KeyEscape, s.escape)

	entries := s.visible()
	if s.loadErr == nil && len(s.entries) == 0 {
		s.emptyPageView(c)
		return
	}

	ui.Scroll(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		ui.Row(c).
			FillWidth().
			Justify(ui.Center).
			Padding(float32(16), presentation.PageEdge, float32(32), presentation.PageEdge).
			Children(func() {
				c.Key("flash-board-shell")
				shell := ui.Column(c).FillWidth().MaxWidth(flashMaxWidth).Gap(float32(14))
				if bounds := shell.Bounds(); bounds.W > 200 {
					s.boardWidth = bounds.W
				}
				shell.Children(func() {
					if s.loadErr != nil {
						message := "无法读取便签。"
						if errors.Is(s.loadErr, flash.ErrUnreadable) {
							message = "无法读取便签，原文件未被覆盖。"
						}
						presentation.Notice(c, presentation.NoteWarning, message)
						return
					}

					s.topBar(c, len(entries))

					if len(entries) == 0 {
						s.emptySearchView(c)
						return
					}

					width := s.boardWidth
					if width <= 200 {
						width = flashDefaultBoardW
					}
					cols := flashMasonryColumns(width)
					colWidth := (width - float32(cols-1)*flashBoardGap) / float32(cols)
					buckets := distributeFlashMasonry(entries, cols, func(entry flash.Entry) float32 {
						return estimateFlashCardHeight(entry, colWidth)
					})

					ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(flashBoardGap).Children(func() {
						for colIdx, colEntries := range buckets {
							c.Key(fmt.Sprintf("flash-col-%d", colIdx))
							ui.Column(c).Grow(1).MinWidth(0).Gap(flashBoardGap).Children(func() {
								for _, entry := range colEntries {
									s.noteCard(c, entry)
								}
							})
						}
					})
				})
			})
	})
}

// emptyPageView 在没有任何便签时，以居中的轻量快速记录条 + 安静文字引导承接，
// 避免空侧栏或空洞的大白框。
func (s *State) emptyPageView(c *ui.Context) {
	ui.Column(c).
		Fill().
		Background(presentation.ColorCanvas).
		Padding(float32(16), presentation.PageEdge, float32(32), presentation.PageEdge).
		AlignItems(ui.Center).
		Children(func() {
			ui.Column(c).FillWidth().MaxWidth(float32(600)).Children(func() {
				s.composerBar(c)
			})
			ui.Column(c).
				FillWidth().
				Grow(1).
				Justify(ui.Center).
				AlignItems(ui.Center).
				Gap(float32(8)).
				Children(func() {
					if s.mark != nil {
						ui.Icon(c, s.mark).Size(float32(22), float32(22)).TextColor(presentation.ColorTextFaint)
					}
					ui.Text(c, "还没有便签").
						FontSize(presentation.SizeSection).
						FontWeight(500).
						TextColor(presentation.ColorTextMuted)
					hint := "在上方随手记一条，保存后会按卡片排布在这里"
					if acc := strings.TrimSpace(s.accelerator); acc != "" {
						hint = fmt.Sprintf("在上方随手记一条，或随时按 %s 快速记录", acc)
					}
					ui.Text(c, hint).
						FontSize(presentation.SizeSmall).
						TextColor(presentation.ColorTextFaint).
						TextAlign(ui.Center)
				})
		})
}

func (s *State) emptySearchView(c *ui.Context) {
	ui.Column(c).
		FillWidth().
		Padding(float32(64), presentation.PageEdge).
		AlignItems(ui.Center).
		Gap(float32(8)).
		Children(func() {
			ui.Text(c, "没有匹配的便签").
				FontSize(presentation.SizeSection).
				FontWeight(500).
				TextColor(presentation.ColorTextMuted)
			ui.Text(c, "换个关键词试试，或清空当前搜索").
				FontSize(presentation.SizeSmall).
				TextColor(presentation.ColorTextFaint)
			ui.Spacer(c).Height(float32(2)).Shrink(0)
			if presentation.TextAction(c, "清空搜索", presentation.ColorBrand).Clicked() {
				s.query = ""
				s.host.Refresh()
			}
		})
}

// topBar 将快速记录条与紧凑搜索框放在同一行，保持 1120px 宽画布呼吸感。
func (s *State) topBar(c *ui.Context, visibleCount int) {
	ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(float32(12)).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			s.composerBar(c)
		})
		ui.Column(c).Width(float32(240)).Shrink(0).Gap(float32(6)).Children(func() {
			s.searchBox(c)
			if strings.TrimSpace(s.query) != "" {
				ui.Text(c, fmt.Sprintf("匹配 %d / %d 条", visibleCount, len(s.entries))).
					FontSize(presentation.SizeTiny).
					TextColor(presentation.ColorTextFaint).
					SingleLine()
			}
		})
	})
}

func (s *State) composerBar(c *ui.Context) {
	editing := s.editingID != ""
	border := presentation.ColorBorder
	if editing {
		border = presentation.ColorBrand
	}
	ui.Column(c).
		FillWidth().
		Background(presentation.ColorSurface).
		Border(1, border).
		Radius(presentation.RadiusPanel).
		Padding(float32(9), float32(12), float32(9), float32(14)).
		Gap(float32(8)).
		Children(func() {
			if editing {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(6)).Children(func() {
					ui.Box(c).Size(float32(6), float32(6)).Radius(999).Background(presentation.ColorBrand).Shrink(0)
					ui.Text(c, "正在编辑便签").
						FontSize(presentation.SizeFine).
						FontWeight(500).
						TextColor(presentation.ColorBrand).
						SingleLine()
					ui.Spacer(c)
					if presentation.TextAction(c, "取消", presentation.ColorTextMuted).Clicked() {
						s.clearDraft()
					}
				})
			}

			ui.Row(c).FillWidth().AlignItems(ui.End).Gap(float32(10)).Children(func() {
				field := ui.TextArea(c, &s.draft).
					Grow(1).
					MinWidth(0).
					Lines(1, 5).
					MinHeight(float32(24)).
					Padding(float32(2), 0).
					FocusRing(false).
					Border(0, ui.Transparent).
					Background(ui.Transparent).
					FontSize(presentation.SizeBody).
					TextColor(presentation.ColorInputValue).
					Placeholder("记一条便签…")
				field.Bind(&s.draftHandle)
				if s.focusDraft {
					s.draftHandle.Focus(c)
					s.focusDraft = false
				}

				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(8)).Children(func() {
					s.saveKeys(c)
					saveLabel := "保存"
					if editing {
						saveLabel = "更新"
					}
					if smallPrimary(c, saveLabel).Clicked() {
						s.commit()
					}
				})
			})

			if s.notice != "" {
				kind := presentation.NotePlain
				if s.noticeWarn {
					kind = presentation.NoteWarning
				}
				presentation.Notice(c, kind, s.notice)
			}
		})
}

func (s *State) searchBox(c *ui.Context) {
	ui.Row(c).
		FillWidth().
		Height(float32(44)).
		Background(presentation.ColorSurface).
		Border(1, presentation.ColorBorder).
		Radius(presentation.RadiusPanel).
		Padding(0, float32(12)).
		AlignItems(ui.Center).
		Gap(float32(6)).
		Children(func() {
			ui.TextInput(c, &s.query).
				Placeholder("搜索便签").
				SingleLine().
				Grow(1).
				MinWidth(0).
				Height(float32(36)).
				Padding(0).
				Background(ui.Transparent).
				Border(0, ui.Transparent).
				FocusRing(false).
				FontSize(presentation.SizeBody).
				FixedLineHeight(presentation.InputLineHeight(presentation.SizeBody)).
				TextColor(presentation.ColorInputValue)
			if strings.TrimSpace(s.query) != "" {
				if presentation.TextAction(c, "清除", presentation.ColorTextMuted).Clicked() {
					s.query = ""
					s.host.Refresh()
				}
			}
		})
}

func (s *State) noteCard(c *ui.Context, entry flash.Entry) {
	c.Key("flash-card-" + entry.ID)
	editing := s.editingID == entry.ID
	copied := s.copiedID == entry.ID && time.Since(s.copiedAt) < 2*flashCopiedDuration
	audioOnly := strings.TrimSpace(entry.Text) == "" && entry.AudioFileName != ""

	card := ui.Column(c).
		FillWidth().
		Clip().
		Radius(presentation.RadiusPanel).
		Padding(float32(14), float32(15), float32(12), float32(15)).
		Gap(float32(12))

	hot := card.Hovered() || s.confirmDelete == entry.ID || editing || copied
	bg := presentation.ColorSurface
	border := presentation.ColorBorder
	switch {
	case editing || copied:
		bg = presentation.ColorBrandTint
		border = presentation.ColorBrand
	case hot:
		border = presentation.ColorTextMuted.Alpha(0.45)
	}
	card = card.Background(bg).Border(1, border)

	card.Children(func() {
		if audioOnly {
			ui.Text(c, "语音便签（桌面端暂不支持播放）").
				FontSize(float32(13)).
				LineHeight(1.55).
				TextColor(presentation.ColorTextMuted).
				Wrap()
		} else {
			ui.Text(c, entry.Text).
				FillWidth().
				MinWidth(0).
				FontSize(float32(13.5)).
				LineHeight(1.6).
				TextColor(presentation.ColorText).
				Wrap()
		}

		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			ui.Text(c, when(entry.CreatedAt)).
				FontSize(presentation.SizeFine).
				TextColor(presentation.ColorTextFaint).
				SingleLine()
			ui.Spacer(c)
			actions := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(10))
			if !hot {
				actions = actions.Opacity(0).PassThrough()
			}
			actions.Children(func() {
				if !audioOnly {
					if presentation.TextAction(c, "编辑", presentation.ColorTextMuted).Clicked() {
						s.beginEdit(entry)
					}
					copyLabel, copyColor := "复制", presentation.ColorTextMuted
					if copied {
						copyLabel, copyColor = "已复制", presentation.ColorBrand
					}
					if presentation.TextAction(c, copyLabel, copyColor).Clicked() {
						s.copyEntry(entry)
					}
				}
				delLabel := "删除"
				if s.confirmDelete == entry.ID {
					delLabel = "确认删除"
				}
				if presentation.TextAction(c, delLabel, presentation.ColorDanger).Clicked() {
					s.remove(entry.ID)
				}
			})
		})
	})
}

func flashMasonryColumns(width float32) int {
	switch {
	case width >= 760:
		return 3
	case width >= 480:
		return 2
	default:
		return 1
	}
}

func estimateFlashCardHeight(entry flash.Entry, colWidth float32) float32 {
	const chrome = float32(58)
	text := strings.TrimSpace(entry.Text)
	if text == "" {
		return 22 + chrome
	}
	innerW := colWidth - 30
	if innerW < 120 {
		innerW = 120
	}
	charsPerLine := max(12, int(innerW/13.5))
	lines := 0
	for _, para := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		n := utf8.RuneCountInString(para)
		if n == 0 {
			lines++
		} else {
			lines += (n + charsPerLine - 1) / charsPerLine
		}
	}
	if lines < 1 {
		lines = 1
	}
	return float32(lines)*21.5 + chrome
}

func distributeFlashMasonry(entries []flash.Entry, cols int, heightOf func(flash.Entry) float32) [][]flash.Entry {
	if cols < 1 {
		cols = 1
	}
	buckets := make([][]flash.Entry, cols)
	heights := make([]float32, cols)
	for _, entry := range entries {
		best := 0
		for i := 1; i < cols; i++ {
			if heights[i] < heights[best] {
				best = i
			}
		}
		buckets[best] = append(buckets[best], entry)
		h := float32(90)
		if heightOf != nil {
			h = heightOf(entry)
		}
		heights[best] += h + flashBoardGap
	}
	return buckets
}

// SettingsView 是设置页上的快捷键行。
func (s *State) SettingsView(c *ui.Context, head *ui.Handle) {
	presentation.Inset(c, func() {
		presentation.Stacked(c, presentation.GroupGap, func() {
			presentation.SectionHead(c, head, s.mark, presentation.ColorTextMuted, "便签", "")
			presentation.SettingsPanel(c, func() {
				presentation.SettingsRow(c, func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.GroupGap).Children(func() {
						ui.Text(c, "记一条便签").FontSize(presentation.SizeBody).FontWeight(500).TextColor(presentation.ColorText).SingleLine().Grow(1)
						s.shortcutButton(c)
					})
					if s.recording {
						presentation.Notice(c, presentation.NotePlain, "正在录制：按下新的组合键，Esc 取消。")
					}
					if note := s.shortcutNote; note != "" {
						presentation.Notice(c, presentation.NoteWarning, note)
					} else if s.shortcutErr != "" {
						presentation.Notice(c, presentation.NoteWarning, s.shortcutErr)
					}
					if platform := presentation.ShortcutPlatformNote(); platform != "" {
						presentation.Notice(c, presentation.NotePlain, platform)
					}
				})
			})
		})
	})
}

func (s *State) cardSaveKeys(c *ui.Context) {
	s.saveKeyRow(c, presentation.ColorFooterInk, presentation.ColorCardLine, presentation.ColorSurface, float32(presentation.SizeCardFoot))
}

func (s *State) saveKeys(c *ui.Context) {
	s.saveKeyRow(c, presentation.ColorTextMuted, presentation.ColorBorder, presentation.ColorField, presentation.SizeSmall)
}

func (s *State) saveKeyRow(c *ui.Context, ink, border, face ui.Color, size float32) {
	if s.returnMark == nil || (runtime.GOOS == "darwin" && s.commandMark == nil) {
		ui.Text(c, saveHint()).FontSize(size).TextColor(ink).SingleLine()
		return
	}
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(4)).Children(func() {
		if runtime.GOOS == "darwin" {
			keyCapIcon(c, s.commandMark, border, face, ink)
		} else {
			keyCapText(c, "Ctrl", border, face, ink)
		}
		ui.Text(c, "+").FontSize(size).TextColor(ink).SingleLine()
		keyCapIcon(c, s.returnMark, border, face, ink)
	})
}

func keyCapIcon(c *ui.Context, mark *ui.SVG, border, face, ink ui.Color) {
	ui.Box(c).Width(float32(22)).Height(float32(22)).Shrink(0).
		Radius(float32(4)).
		Border(1, border).
		Background(face).
		Center().
		Children(func() {
			ui.Icon(c, mark).Size(float32(12), float32(12)).TextColor(ink).Shrink(0)
		})
}

func keyCapText(c *ui.Context, label string, border, face, ink ui.Color) {
	ui.Box(c).Height(float32(22)).Shrink(0).
		Padding(0, float32(6)).
		Radius(float32(4)).
		Border(1, border).
		Background(face).
		Center().
		Children(func() {
			ui.Text(c, label).FontSize(float32(presentation.SizeTiny)).TextColor(ink).SingleLine()
		})
}

func saveHint() string {
	if runtime.GOOS == "darwin" {
		return "Cmd+Enter"
	}
	return "Ctrl+Enter"
}
