package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"boku/internal/diary"
	"boku/internal/presentation"
)

func (s *State) editorView(c *ui.Context, p diaryPalette, dark, compactTop bool) {
	icons := s.ensureIcons()
	barTop := float32(12)
	if compactTop {
		barTop = 6
	}
	isPreview := s.ed.tab == 2
	isSplit := s.ed.tab == 1

	ui.Column(c).Fill().Children(func() {
		// 1. 极简单行顶栏：返回图标 + 保存状态 | 专注开关 + 视图切换 + 完成。
		ui.Row(c).FillWidth().Shrink(0).
			Padding(barTop, 24, 10, 20).
			BorderWidth(0, 0, 1, 0).
			BorderColor(p.rule).
			AlignItems(ui.Center).
			Gap(8).
			Children(func() {
				if diaryActionIconBtn(c, "ed-back", icons.back, "返回", false, false, p).Clicked() {
					s.CancelEditing()
				}
				if status := s.editorSaveLabel(); status != "" {
					col := p.faint
					if s.ed.saveState == saveFailed {
						col = presentation.ColorDanger
					}
					ui.Text(c, status).FontSize(11.5).TextColor(col).SingleLine()
				}
				ui.Spacer(c)
				focusIcon := icons.sidebarClose
				focusTip := "收起侧栏"
				if s.ed.focusMode {
					focusIcon = icons.sidebarOpen
					focusTip = "展开侧栏"
				}
				if diaryActionIconBtn(c, "ed-focus", focusIcon, focusTip, s.ed.focusMode, false, p).Clicked() {
					s.ed.focusMode = !s.ed.focusMode
					s.host.Refresh()
				}
				presentation.Segmented(c, &s.ed.tab, "编辑", "分栏", "预览")
				if smallPrimaryBtn(c, "完成", p).Clicked() {
					s.DoneEditing()
				}
			})

		// 错误或自动采集提示。
		if s.ed.saveErr != "" || s.ed.metaNotice != "" {
			ui.Column(c).FillWidth().Shrink(0).Padding(8, 24, 0, 24).Gap(4).Children(func() {
				if s.ed.saveErr != "" {
					presentation.Notice(c, presentation.NoteDanger, s.ed.saveErr)
				}
				if s.ed.metaNotice != "" {
					presentation.Notice(c, presentation.NotePlain, s.ed.metaNotice)
				}
			})
		}

		// 2. 纸面写作主体：编辑/预览模式 680px 居中，分栏模式全宽左右对照。
		ui.Scroll(c).Fill().Grow(1).MinHeight(0).Children(func() {
			row := ui.Row(c).FillWidth().Padding(24, 28, 36, 28)
			if !isSplit {
				row = row.Justify(ui.Center)
			}
			row.Children(func() {
				canvas := ui.Column(c).FillWidth().Gap(12)
				if !isSplit {
					canvas = canvas.MaxWidth(680)
				}
				canvas.Children(func() {
					titleText := strings.TrimSpace(s.ed.title)
					hasMeta := s.ed.location != nil || s.ed.weather != nil || len(s.ed.tags) > 0

					// 标题：预览模式未填标题时不渲染空占位。
					if isPreview {
						if titleText != "" {
							ui.Text(c, titleText).FontSize(24).FontWeight(700).TextColor(p.ink).Wrap()
						}
					} else {
						titleField := ui.TextInput(c, &s.ed.title).
							Placeholder("标题（可选）").
							SingleLine().
							FillWidth().
							Height(38).
							Background(ui.Transparent).
							Border(0, ui.Transparent).
							FocusRing(false).
							FontSize(22).
							FontWeight(600).
							FixedLineHeight(32).
							TextColor(p.ink)
						titleField.Bind(&s.ed.titleHandle)
						if s.ed.focusTitle {
							s.ed.titleHandle.Focus(c)
							s.ed.focusTitle = false
						}
					}

					// 情境元信息行：日期 / 地点 / 天气 / 标签直接融入日记头部。
					if isPreview {
						if hasMeta {
							ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
								if s.ed.location != nil {
									metaPill(c, p, s.ed.location.Place)
								}
								if s.ed.weather != nil {
									metaPill(c, p, formatWeather(*s.ed.weather))
								}
								for _, tag := range s.ed.tags {
									metaPill(c, p, "#"+tag)
								}
							})
						}
						// 仅在存在标题或元信息时绘制分隔线，避免无标题预览出现孤立横线。
						if titleText != "" || hasMeta {
							ui.Box(c).FillWidth().Height(1).Background(p.rule)
						}
					} else {
						s.editorMetaRow(c, p, icons)
						if isMetaPanel(s.ed.panel) {
							s.editorInlinePanel(c, p, dark)
						}
						ui.Spacer(c).Height(2).Shrink(0)
					}

					// 正文区：编辑 / 分栏 / 预览。
					switch s.ed.tab {
					case 0:
						s.editorTextArea(c, p)
					case 1:
						ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(20).Children(func() {
							ui.Column(c).Grow(1).MinWidth(0).Children(func() {
								s.editorTextArea(c, p)
							})
							ui.Box(c).Width(1).MinHeight(340).Background(p.rule)
							ui.Column(c).Grow(1).MinWidth(0).Padding(4, 0, 0, 0).Children(func() {
								s.editorPreviewBody(c, p, dark)
							})
						})
					case 2:
						s.editorPreviewBody(c, p, dark)
					}

					// 本地图片附件条。
					if len(s.ed.attachments) > 0 {
						ui.Column(c).FillWidth().Gap(8).Padding(8, 0, 0, 0).Children(func() {
							ui.Row(c).FillWidth().Wrap().Gap(10).Children(func() {
								for _, att := range s.ed.attachments {
									c.Key(att.ID)
									a := att
									ui.Column(c).AlignItems(ui.Center).Gap(4).Children(func() {
										thumb := ui.ButtonBase(c).Label(a.Filename).Cursor(ui.CursorPointer)
										thumb.Children(func() { s.thumbnailBox(c, p, a.Filename, 92) })
										if thumb.Clicked() {
											s.OpenLightbox(a.Filename)
										}
										ui.Row(c).Gap(8).Children(func() {
											if presentation.TextAction(c, "插入", p.secondary).Clicked() {
												s.InsertAttachmentRef(a.ID)
											}
											if presentation.TextAction(c, "移除", presentation.ColorDanger).Clicked() {
												s.RemoveAttachment(a.ID)
											}
										})
									})
								}
							})
						})
					}

					// 外链卡片条。
					if len(s.ed.linkCards) > 0 {
						ui.Column(c).FillWidth().Gap(8).Padding(4, 0, 0, 0).Children(func() {
							for _, card := range s.ed.linkCards {
								s.linkCardRow(c, p, card, true)
							}
						})
					}
				})
			})
		})

		// 3. 底部单行图标工具条（仅编辑 / 分栏模式显示，全 kubai-icons 图标不折行）。
		if !isPreview {
			if isBottomPanel(s.ed.panel) {
				s.editorInlinePanel(c, p, dark)
			}
			s.editorBottomBar(c, p, icons)
		}
	})
}

func isMetaPanel(panel inlinePanel) bool {
	return panel == panelDate || panel == panelLocation || panel == panelWeather || panel == panelTag
}

func isBottomPanel(panel inlinePanel) bool {
	return panel == panelStyle || panel == panelLink || panel == panelEditLink
}

func (s *State) editorMetaRow(c *ui.Context, p diaryPalette, icons *diaryIcons) {
	ui.Row(c).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
		// 归属日期芯片：点击可修改。
		dateText := s.ed.dateKey.DisplayMonthDay()
		if metaTriggerChip(c, "ed-meta-date", icons.calendar, dateText, s.ed.panel == panelDate, true, p).Clicked() {
			s.OpenPanel(panelDate)
		}

		// 地点：已填显示可清除胶囊，未填显示轻量触发器。
		if s.ed.location != nil {
			removablePill(c, p, s.ed.location.Place, s.ClearLocation)
		} else if metaTriggerChip(c, "ed-meta-loc", icons.location, "地点", s.ed.panel == panelLocation, false, p).Clicked() {
			s.OpenPanel(panelLocation)
		}

		// 天气：已填显示可清除胶囊，未填显示轻量触发器。
		if s.ed.weather != nil {
			removablePill(c, p, formatWeather(*s.ed.weather), s.ClearWeather)
		} else if metaTriggerChip(c, "ed-meta-weather", icons.weather, "天气", s.ed.panel == panelWeather, false, p).Clicked() {
			s.OpenPanel(panelWeather)
		}

		// 标签列表 + 添加标签触发器。
		for _, tag := range s.ed.tags {
			t := tag
			removablePill(c, p, "#"+t, func() { s.RemoveTag(t) })
		}
		if metaTriggerChip(c, "ed-meta-tag", icons.tag, "标签", s.ed.panel == panelTag, false, p).Clicked() {
			s.OpenPanel(panelTag)
		}
	})
}

func (s *State) editorBottomBar(c *ui.Context, p diaryPalette, icons *diaryIcons) {
	ui.Row(c).FillWidth().Height(42).Shrink(0).
		Background(p.paper).
		BorderWidth(1, 0, 0, 0).
		BorderColor(p.rule).
		Padding(0, 20).
		AlignItems(ui.Center).
		Gap(2).
		Children(func() {
			fmtIcon := func(key string, mark *ui.SVG, tip string, cmd diary.FormatCommand) {
				if diaryActionIconBtn(c, key, mark, tip, false, false, p).Clicked() {
					s.ApplyFormat(cmd)
				}
			}
			fmtIcon("ed-bold", icons.bold, "加粗", diary.FormatBold)
			fmtIcon("ed-italic", icons.italic, "斜体", diary.FormatItalic)
			fmtIcon("ed-strike", icons.strike, "删除线", diary.FormatStrike)
			fmtIcon("ed-code", icons.code, "行内代码", diary.FormatCode)
			fmtIcon("ed-h2", icons.heading, "标题", diary.FormatHeading)
			fmtIcon("ed-list", icons.list, "列表", diary.FormatBullet)
			fmtIcon("ed-quote", icons.quote, "引用", diary.FormatQuote)
			if diaryActionIconBtn(c, "ed-palette", icons.palette, "字色 / 字号", s.ed.panel == panelStyle, false, p).Clicked() {
				s.OpenPanel(panelStyle)
			}

			ui.Box(c).Padding(0, 6).Shrink(0).Children(func() {
				ui.Box(c).Width(1).Height(14).Background(p.rule)
			})

			if diaryActionIconBtn(c, "ed-image", icons.image, "插入图片", false, false, p).Clicked() {
				s.PickImages()
			}
			if diaryActionIconBtn(c, "ed-link", icons.link, "插入外链", s.ed.panel == panelLink, false, p).Clicked() {
				s.OpenPanel(panelLink)
			}

			ui.Spacer(c)

			count := editorCharCount(s.ed.markdown)
			ui.Text(c, fmt.Sprintf("%d 字", count)).
				FontSize(11.5).
				TextColor(p.faint).
				SingleLine().
				Shrink(0)
		})
}

func editorCharCount(text string) int {
	n := 0
	for _, r := range text {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			continue
		}
		n++
	}
	return n
}

func (s *State) editorTextArea(c *ui.Context, p diaryPalette) {
	area := ui.TextArea(c, &s.ed.markdown).
		FillWidth().
		MinHeight(340).
		Background(ui.Transparent).
		Border(0, ui.Transparent).
		FocusRing(false).
		FontSize(14.5).
		LineHeight(1.75).
		TextColor(p.ink).
		Placeholder("记录今天的片段… 支持 Markdown 语法")
	area.Bind(&s.ed.bodyHandle)
}

func (s *State) editorPreviewBody(c *ui.Context, p diaryPalette, dark bool) {
	if strings.TrimSpace(s.ed.markdown) == "" {
		ui.Text(c, "正文为空").FontSize(13.5).TextColor(p.faint)
		return
	}
	s.renderDiaryBody(c, p, dark, s.ed.markdown, s.ed.attachments)
}

func (s *State) editorInlinePanel(c *ui.Context, p diaryPalette, dark bool) {
	borderTop, borderBottom := float32(0), float32(0)
	radius := float32(0)
	padV, padH := float32(10), float32(20)
	if isMetaPanel(s.ed.panel) {
		radius = 8
		padV, padH = 8, 12
	} else {
		borderTop = 1
	}

	box := ui.Column(c).FillWidth().Shrink(0).
		Background(p.raised).
		Padding(padV, padH).
		Gap(8)
	if radius > 0 {
		box = box.Radius(radius).Border(1, p.rule)
	} else {
		box = box.BorderWidth(borderTop, 0, borderBottom, 0).BorderColor(p.rule)
	}

	box.Children(func() {
		switch s.ed.panel {
		case panelDate:
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "归属日期").FontSize(12.5).TextColor(p.secondary).SingleLine()
				inp := presentation.FieldFrame(c, ui.TextInput(c, &s.ed.dateInput).Placeholder("YYYY-MM-DD").SingleLine().Width(140))
				inp.Bind(&s.ed.panelInputHandle)
				if s.ed.focusPanelInput {
					s.ed.panelInputHandle.Focus(c)
					s.ed.focusPanelInput = false
				}
				if presentation.CardButton(c, "确定", presentation.ButtonPrimary).Clicked() {
					s.ApplyDateInput()
				}
				if presentation.CardButton(c, "取消", presentation.ButtonSecondary).Clicked() {
					s.ed.panel = panelNone
					s.host.Refresh()
				}
			})
		case panelTag:
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "添加标签").FontSize(12.5).TextColor(p.secondary).SingleLine()
				inp := presentation.FieldFrame(c, ui.TextInput(c, &s.ed.tagInput).Placeholder("输入标签名").SingleLine().Width(180))
				inp.Bind(&s.ed.panelInputHandle)
				if s.ed.focusPanelInput {
					s.ed.panelInputHandle.Focus(c)
					s.ed.focusPanelInput = false
				}
				if presentation.CardButton(c, "添加", presentation.ButtonPrimary).Clicked() {
					s.AddTag()
				}
				if presentation.CardButton(c, "关闭", presentation.ButtonSecondary).Clicked() {
					s.ed.panel = panelNone
					s.host.Refresh()
				}
			})
		case panelLink:
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "外链地址").FontSize(12.5).TextColor(p.secondary).SingleLine()
				inp := presentation.FieldFrame(c, ui.TextInput(c, &s.ed.linkInput).Placeholder("https://example.com").SingleLine().Grow(1))
				inp.Bind(&s.ed.panelInputHandle)
				if s.ed.focusPanelInput {
					s.ed.panelInputHandle.Focus(c)
					s.ed.focusPanelInput = false
				}
				label := "添加"
				if s.ed.linkBusy {
					label = "抓取中…"
				}
				if presentation.CardButton(c, label, presentation.ButtonPrimary).Clicked() && !s.ed.linkBusy {
					s.AddLinkCard()
				}
				if presentation.CardButton(c, "取消", presentation.ButtonSecondary).Clicked() {
					s.ed.panel = panelNone
					s.host.Refresh()
				}
			})
			if s.ed.linkErr != "" {
				presentation.Notice(c, presentation.NoteDanger, s.ed.linkErr)
			}
		case panelEditLink:
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, "标题").FontSize(12.5).TextColor(p.secondary).SingleLine()
					presentation.FieldFrame(c, ui.TextInput(c, &s.ed.editLinkTitle).SingleLine().Grow(1))
					ui.Checkbox(c, &s.ed.editLinkPreview, "显示摘要")
				})
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, "摘要").FontSize(12.5).TextColor(p.secondary).SingleLine()
					presentation.FieldFrame(c, ui.TextInput(c, &s.ed.editLinkSummary).SingleLine().Grow(1))
					if presentation.CardButton(c, "保存", presentation.ButtonPrimary).Clicked() {
						s.SaveEditLinkCard()
					}
					if presentation.CardButton(c, "取消", presentation.ButtonSecondary).Clicked() {
						s.ed.panel = panelNone
						s.host.Refresh()
					}
				})
			})
		case panelLocation:
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "地点").FontSize(12.5).TextColor(p.secondary).SingleLine()
				inp := presentation.FieldFrame(c, ui.TextInput(c, &s.ed.locationInput).Placeholder("如：杭州 西湖").SingleLine().Width(220))
				inp.Bind(&s.ed.panelInputHandle)
				if s.ed.focusPanelInput {
					s.ed.panelInputHandle.Focus(c)
					s.ed.focusPanelInput = false
				}
				if presentation.CardButton(c, "保存", presentation.ButtonPrimary).Clicked() {
					s.ApplyLocationInput()
				}
				if presentation.CardButton(c, "取消", presentation.ButtonSecondary).Clicked() {
					s.ed.panel = panelNone
					s.host.Refresh()
				}
			})
		case panelWeather:
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "城市").FontSize(12.5).TextColor(p.secondary).SingleLine()
				inp := presentation.FieldFrame(c, ui.TextInput(c, &s.ed.weatherInput).Placeholder("输入城市名查当前天气").SingleLine().Width(200))
				inp.Bind(&s.ed.panelInputHandle)
				if s.ed.focusPanelInput {
					s.ed.panelInputHandle.Focus(c)
					s.ed.focusPanelInput = false
				}
				label := "获取天气"
				if s.ed.weatherBusy {
					label = "获取中…"
				}
				if presentation.CardButton(c, label, presentation.ButtonPrimary).Clicked() && !s.ed.weatherBusy {
					s.FetchWeatherInput()
				}
				if presentation.CardButton(c, "取消", presentation.ButtonSecondary).Clicked() {
					s.ed.panel = panelNone
					s.host.Refresh()
				}
			})
			if s.ed.weatherErr != "" {
				presentation.Notice(c, presentation.NoteDanger, s.ed.weatherErr)
			}
		case panelStyle:
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
				colors := []struct{ id, label string }{
					{"gray", "灰"}, {"red", "红"}, {"orange", "橙"}, {"green", "绿"}, {"blue", "蓝"}, {"purple", "紫"},
				}
				for _, col := range colors {
					cItem := col
					b := ui.ButtonBase(c).Label("字色 "+cItem.label).Height(26).Padding(0, 8).Radius(6).Border(1, p.rule).Cursor(ui.CursorPointer)
					if b.Hovered() {
						b.Background(p.hover)
					}
					b.Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
							ui.Box(c).Size(8, 8).Radius(999).Background(styleTagColor(cItem.id, dark))
							ui.Text(c, cItem.label).FontSize(11.5).TextColor(p.ink).SingleLine()
						})
					})
					if b.Clicked() {
						s.ApplyFormat(diary.FormatColor(cItem.id))
					}
				}
				ui.Box(c).Width(1).Height(16).Background(p.rule)
				if toolbarBtn(c, "小字", false, p).Clicked() {
					s.ApplyFormat(diary.FormatSize("small"))
				}
				if toolbarBtn(c, "大字", false, p).Clicked() {
					s.ApplyFormat(diary.FormatSize("large"))
				}
			})
		}
	})
}

func (s *State) editorSaveLabel() string {
	switch s.ed.saveState {
	case saveSaving:
		return "保存中…"
	case saveSaved:
		return "已保存"
	case saveFailed:
		return "保存失败"
	default:
		if s.ed.dirty {
			return "未保存"
		}
		return ""
	}
}

// diaryActionIconBtn 绘制日记详情页与编辑器共用的无框 28×28 kubai-icons 图标按钮。
func diaryActionIconBtn(c *ui.Context, key string, mark *ui.SVG, tip string, active, danger bool, p diaryPalette) ui.Element {
	c.Key(key)
	b := ui.ButtonBase(c).
		Label(tip).
		Tooltip(tip).
		Size(28, 28).
		Shrink(0).
		Radius(7).
		Center().
		Cursor(ui.CursorPointer)

	ink := p.secondary
	switch {
	case danger && (b.Pressed() || b.Hovered() || b.Focused()):
		ink = presentation.ColorDanger
		b = b.Background(presentation.ColorDanger.Alpha(0.10))
	case active:
		ink = p.accent
		b = b.Background(p.selectedBg)
	case b.Pressed():
		ink = p.ink
		b = b.Background(presentation.ColorActive)
	case b.Hovered() || b.Focused():
		ink = p.ink
		b = b.Background(p.hover)
	}
	b = presentation.ApplyPressFeedback(b)
	b.Children(func() {
		if mark != nil {
			motion := presentation.IconMotionPop
			switch {
			case danger:
				motion = presentation.IconMotionShake
			case strings.Contains(key, "back"):
				motion = presentation.IconMotionNudgeLeft
			case strings.Contains(key, "edit"):
				motion = presentation.IconMotionTilt
			}
			presentation.AnimatedIcon(c, mark, 15, ink, b.Hovered() || b.Focused(), motion)
		}
	})
	return b
}

// metaTriggerChip 绘制日记标题下方的轻量情境元信息芯片（日期或未填项触发器）。
func metaTriggerChip(c *ui.Context, key string, mark *ui.SVG, label string, active, filled bool, p diaryPalette) ui.Element {
	c.Key(key)
	b := ui.ButtonBase(c).
		Label(label).
		Height(24).
		Padding(0, 8).
		Radius(999).
		Cursor(ui.CursorPointer)

	ink := p.faint
	if filled {
		ink = p.secondary
	}
	switch {
	case active:
		ink = p.accent
		b = b.Background(p.selectedBg).Border(1, p.accent.Alpha(0.30))
	case b.Hovered() || b.Focused():
		ink = p.ink
		b = b.Background(p.hover)
	case filled:
		b = b.Background(p.chipFill).Border(1, p.rule)
	}

	b.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
			if mark != nil {
				ui.Icon(c, mark).Size(12, 12).TextColor(ink).Shrink(0)
			}
			ui.Text(c, label).FontSize(11.5).FontWeight(500).TextColor(ink).SingleLine().Shrink(0)
		})
	})
	return b
}

func toolbarBtn(c *ui.Context, label string, active bool, p diaryPalette) ui.Element {
	b := ui.ButtonBase(c).Label(label).
		Height(26).
		Padding(0, 8).
		Radius(5).
		Cursor(ui.CursorPointer)
	if active {
		b.Background(p.selectedBg)
	} else if b.Hovered() {
		b.Background(p.hover)
	}
	col := p.secondary
	if active || b.Hovered() {
		col = p.ink
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(col).SingleLine()
	})
	return b
}

func smallPrimaryBtn(c *ui.Context, label string, p diaryPalette) ui.Element {
	b := ui.ButtonBase(c).Label(label).
		Height(presentation.HeightCardControl).
		Padding(0, 10).
		Radius(presentation.RadiusField).
		Background(p.accent).
		Transition(presentation.HoverTransition).
		Cursor(ui.CursorPointer)
	if b.Pressed() {
		b.Background(presentation.ColorBrandPressed)
	} else if b.Hovered() {
		b.Background(presentation.ColorBrandHover)
	}
	b = presentation.ApplyPressFeedback(b)
	b.Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(p.onAccent).SingleLine()
	})
	return b
}

func removablePill(c *ui.Context, p diaryPalette, label string, onRemove func()) {
	ui.Row(c).Height(24).Padding(0, 8).Radius(999).Background(p.chipFill).Border(1, p.rule).AlignItems(ui.Center).Gap(5).Children(func() {
		ui.Text(c, label).FontSize(11.5).TextColor(p.secondary).SingleLine()
		x := ui.ButtonBase(c).Label("移除 " + label).Cursor(ui.CursorPointer)
		x.Children(func() {
			ui.Text(c, "×").FontSize(12).TextColor(p.faint).SingleLine()
		})
		if x.Clicked() && onRemove != nil {
			onRemove()
		}
	})
}

var _ = utf8.RuneCountInString
