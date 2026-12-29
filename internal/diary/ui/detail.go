package ui

import (
	"boku/internal/diary"
	"boku/internal/presentation"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"math"
	"strings"
	"time"
)

func (s *State) detailView(c *ui.Context, p diaryPalette, dark, compactTop bool) {
	entry := s.currentEntry
	if entry == nil {
		s.BackToTimeline()
		return
	}
	icons := s.ensureIcons()
	barTop := float32(12)
	if compactTop {
		barTop = 6
	}
	ui.Column(c).Fill().Children(func() {
		// 详情页顶栏：使用 kubai-icons 图标按钮替代文字按钮，视觉轻盈统一。
		ui.Row(c).FillWidth().Shrink(0).
			Padding(barTop, 20, 10, 20).
			BorderWidth(0, 0, 1, 0).
			BorderColor(p.rule).
			AlignItems(ui.Center).
			Gap(8).
			Children(func() {
				if diaryActionIconBtn(c, "detail-back", icons.back, "返回", false, false, p).Clicked() {
					s.BackToTimeline()
				}
				ui.Row(c).Grow(1).AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Text(c, fmt.Sprintf("%d年%s", entry.DiaryDateKey.Year, entry.DiaryDateKey.DisplayMonthDay())).FontSize(12.5).TextColor(p.secondary).SingleLine()
					ui.Text(c, entry.CreatedAt.Local().Format("15:04")).FontSize(12.5).Font(presentation.MonoFontFamily).TextColor(p.secondary).SingleLine()
				})
				if diaryActionIconBtn(c, "detail-edit", icons.edit, "编辑", false, false, p).Clicked() {
					s.EditEntry(*entry)
				}
				if s.confirmDeleteID == entry.ID {
					confirmBtn := ui.ButtonBase(c).
						Key("detail-confirm-delete").
						Label("确认删除").
						Height(presentation.HeightCardControl).
						Padding(0, 9).
						Radius(6).
						Background(presentation.ColorDanger.Alpha(0.12)).
						Border(1, presentation.ColorDanger.Alpha(0.35)).
						Transition(presentation.RevealTransition()).
						Cursor(ui.CursorPointer)
					confirmBtn = presentation.ApplyPressFeedback(confirmBtn)
					confirmBtn.Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
							if icons.trash != nil {
								ui.Icon(c, icons.trash).Size(13, 13).TextColor(presentation.ColorDanger).Shrink(0)
							}
							ui.Text(c, "确认删除").FontSize(11.5).FontWeight(500).TextColor(presentation.ColorDanger).SingleLine()
						})
					})
					if confirmBtn.Clicked() {
						s.RequestDelete(entry.ID)
					}
				} else if diaryActionIconBtn(c, "detail-delete", icons.trash, "删除", false, true, p).Clicked() {
					s.RequestDelete(entry.ID)
				}
			})

		// 正文阅读区。
		ui.Scroll(c).Fill().Children(func() {
			ui.Row(c).FillWidth().Justify(ui.Center).Padding(26, 28, 40, 28).Children(func() {
				ui.Column(c).FillWidth().MaxWidth(680).Gap(16).Children(func() {
					title := strings.TrimSpace(entry.Title)
					hasMeta := entry.Location != nil || entry.Weather != nil || len(entry.Tags) > 0
					if title != "" {
						ui.Text(c, title).FontSize(24).FontWeight(700).TextColor(p.ink).Wrap()
					}

					// 上下文行：地点、天气、标签。
					if hasMeta {
						ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
							if entry.Location != nil {
								metaPill(c, p, entry.Location.Place)
							}
							if entry.Weather != nil {
								metaPill(c, p, formatWeather(*entry.Weather))
							}
							for _, tag := range entry.Tags {
								metaPill(c, p, "#"+tag)
							}
						})
					}

					// 仅当存在标题或元信息时绘制分隔线，避免无标题日记顶部出现多余横线。
					if title != "" || hasMeta {
						ui.Box(c).FillWidth().Height(1).Background(p.rule)
					}

					// 正文由 MyGo 官方 ui/markdown 与本地内嵌图片穿插渲染（含 <c>/<s> 兼容钩子与按需 HTTPS 图片）。
					if strings.TrimSpace(entry.Markdown) != "" {
						s.renderDiaryBody(c, p, dark, entry.Markdown, entry.Attachments)
					} else {
						ui.Text(c, "（无正文内容）").FontSize(13.5).TextColor(p.faint)
					}

					// 底部本地图片附件画廊自动过滤已被正文内嵌引用的附件（老日记全部照常显示）。
					unreferenced := unreferencedAttachments(entry.Markdown, entry.Attachments)
					if len(unreferenced) > 0 {
						ui.Row(c).FillWidth().Wrap().Gap(10).Padding(8, 0, 0, 0).Children(func() {
							for _, att := range unreferenced {
								c.Key(att.ID)
								a := att
								btn := ui.ButtonBase(c).Label(a.Filename).Cursor(ui.CursorPointer)
								btn.Children(func() {
									s.thumbnailBox(c, p, a.Filename, 148)
								})
								if btn.Clicked() {
									s.OpenLightbox(a.Filename)
								}
							}
						})
					}

					// 外链卡片列表。
					if len(entry.LinkCards) > 0 {
						ui.Column(c).FillWidth().Gap(8).Padding(8, 0, 0, 0).Children(func() {
							for _, card := range entry.LinkCards {
								s.linkCardRow(c, p, card, false)
							}
						})
					}

					// 天气来源署名。
					if entry.Weather != nil {
						ui.Row(c).FillWidth().Padding(8, 0, 0, 0).Children(func() {
							ui.Link(c, diary.WeatherAttribution, diary.WeatherAttributionURL).
								FontSize(11).TextColor(p.faint)
						})
					}
				})
			})
		})
	})
}

func (s *State) linkCardRow(c *ui.Context, p diaryPalette, card diary.LinkCard, editable bool) {
	c.Key(card.ID)
	box := ui.Row(c).FillWidth().
		Background(p.raised).
		Border(1, p.rule).
		Radius(8).
		Padding(10, 12, 10, 12).
		AlignItems(ui.Center).
		Gap(10)
	box.Children(func() {
		linkBtn := ui.ButtonBase(c).Label(card.Title).Grow(1).Cursor(ui.CursorPointer)
		linkBtn.Children(func() {
			ui.Column(c).FillWidth().Gap(3).Children(func() {
				title := strings.TrimSpace(card.Title)
				if title == "" {
					title = card.Domain
				}
				ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(p.ink).SingleLine()
				if card.ShowsPreview && strings.TrimSpace(card.Summary) != "" {
					ui.Text(c, card.Summary).FontSize(12).TextColor(p.secondary).Wrap()
				}
				ui.Text(c, card.Domain).FontSize(11).TextColor(p.faint).SingleLine()
			})
		})
		if linkBtn.Clicked() {
			openValidatedLink(card.URL)
		}
		if editable {
			if presentation.TextAction(c, "编辑", p.secondary).Clicked() {
				s.BeginEditLinkCard(card)
			}
			if presentation.TextAction(c, "移除", presentation.ColorDanger).Clicked() {
				s.RemoveLinkCard(card.ID)
			}
		}
	})
}

func (s *State) thumbnailBox(c *ui.Context, p diaryPalette, filename string, size float32) {
	bmp := s.attachmentBitmap(filename)
	box := ui.Box(c).Size(size, size).Radius(8).Background(p.chipFill).Border(1, p.rule).Center().Shrink(0)
	box.Children(func() {
		if bmp != nil {
			ui.Image(c, bmp).Size(size, size).Radius(8).Fit(ui.Cover)
			return
		}
		label := "加载中"
		if s.svc != nil && !s.svc.AttachmentExists(filename) {
			label = "待同步"
		} else if s.bitmapFailed[filename] {
			label = "无法预览"
		}
		ui.Text(c, label).FontSize(11).TextColor(p.faint).SingleLine()
	})
}

func (s *State) renderDiaryBody(c *ui.Context, p diaryPalette, dark bool, body string, attachments []diary.Attachment) {
	byID := make(map[string]diary.Attachment, len(attachments))
	for _, att := range attachments {
		byID[strings.ToLower(att.ID)] = att
	}
	segments := diary.SplitBodySegments(body)
	if len(segments) == 0 {
		return
	}
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		for idx, seg := range segments {
			c.Key(fmt.Sprintf("seg-%d-%s", idx, seg.AttachmentID))
			if seg.AttachmentID != "" {
				att, ok := byID[seg.AttachmentID]
				if !ok {
					continue
				}
				s.inlineAttachmentBlock(c, p, att, seg.Alt)
				continue
			}
			markdown.View(c, seg.Text, s.markdownOptions(dark))
		}
	})
}

func (s *State) inlineAttachmentBlock(c *ui.Context, p diaryPalette, att diary.Attachment, alt string) {
	bmp := s.attachmentBitmap(att.Filename)
	label := alt
	if label == "" {
		label = att.Filename
	}
	btn := ui.ButtonBase(c).Label(label).FillWidth().Cursor(ui.CursorPointer)
	btn.Children(func() {
		if bmp != nil {
			ui.Image(c, bmp).FillWidth().MaxHeight(420).Radius(10).Fit(ui.Contain)
			return
		}
		status := "图片加载中…"
		if s.svc != nil && !s.svc.AttachmentExists(att.Filename) {
			status = "图片待同步"
		} else if s.bitmapFailed[att.Filename] {
			status = "图片无法预览"
		}
		ui.Box(c).FillWidth().Height(140).Radius(10).Background(p.chipFill).Border(1, p.rule).Center().Children(func() {
			ui.Text(c, status).FontSize(12).TextColor(p.faint).SingleLine()
		})
	})
	if btn.Clicked() {
		s.OpenLightbox(att.Filename)
	}
}

func unreferencedAttachments(body string, attachments []diary.Attachment) []diary.Attachment {
	if len(attachments) == 0 {
		return nil
	}
	referenced := diary.ReferencedAttachmentIDs(body)
	if len(referenced) == 0 {
		return attachments
	}
	out := make([]diary.Attachment, 0, len(attachments))
	for _, att := range attachments {
		if !referenced[strings.ToLower(att.ID)] {
			out = append(out, att)
		}
	}
	return out
}

func (s *State) lightboxView(c *ui.Context, p diaryPalette) {
	bmp := s.attachmentBitmap(s.lightboxFilename)
	att := s.lightboxAttachment()
	infoParts := formatAttachmentInfoParts(att)
	hasLocation := att != nil && att.Metadata != nil && att.Metadata.HasLocation()

	ui.Column(c).
		Key("diary-lightbox").
		Absolute().Fill().
		Background(ui.RGBA(0, 0, 0, 0.78)).
		Padding(28).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Gap(14).
		Transition(presentation.OverlayTransition()).
		Children(func() {
			ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
				if hasLocation {
					if presentation.DesignButton(c, "清除位置信息", presentation.ButtonSecondary).Clicked() {
						s.ClearLightboxLocation()
					}
				}
				if presentation.DesignButton(c, "关闭 (Esc)", presentation.ButtonSecondary).Clicked() {
					s.CloseLightbox()
				}
			})
			ui.Box(c).Grow(1).FillWidth().Center().Children(func() {
				if bmp != nil {
					ui.Image(c, bmp).MaxWidth(840).MaxHeight(520).Fit(ui.Contain).Radius(8)
				} else {
					ui.Text(c, "图片尚未下载或无法解码").FontSize(14).TextColor(ui.Hex("#FFFFFF"))
				}
			})
			if len(infoParts) > 0 {
				ui.Box(c).
					Padding(8, 14).
					Radius(8).
					Background(ui.RGBA(0, 0, 0, 0.55)).
					Children(func() {
						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(10).Children(func() {
							for _, part := range infoParts {
								ui.Text(c, part).FontSize(12).TextColor(ui.Hex("#E5E5E5")).SingleLine()
							}
						})
					})
			}
		})
}

func formatAttachmentInfoParts(att *diary.Attachment) []string {
	if att == nil {
		return nil
	}
	var parts []string
	if m := att.Metadata; m != nil {
		if m.CapturedAt != nil {
			parts = append(parts, m.CapturedAt.Local().Format("2006-01-02 15:04"))
		}
		if m.Place != nil && strings.TrimSpace(*m.Place) != "" {
			parts = append(parts, strings.TrimSpace(*m.Place))
		} else if m.Latitude != nil && m.Longitude != nil {
			parts = append(parts, fmt.Sprintf("%.4f, %.4f", *m.Latitude, *m.Longitude))
		}
		var camera []string
		if m.CameraModel != nil && *m.CameraModel != "" {
			if m.CameraMake != nil && *m.CameraMake != "" && !strings.Contains(strings.ToLower(*m.CameraModel), strings.ToLower(*m.CameraMake)) {
				camera = append(camera, *m.CameraMake+" "+*m.CameraModel)
			} else {
				camera = append(camera, *m.CameraModel)
			}
		} else if m.CameraMake != nil && *m.CameraMake != "" {
			camera = append(camera, *m.CameraMake)
		}
		if m.LensModel != nil && *m.LensModel != "" {
			camera = append(camera, *m.LensModel)
		}
		if len(camera) > 0 {
			parts = append(parts, strings.Join(camera, " "))
		}
		if m.FocalLengthMm != nil {
			parts = append(parts, fmt.Sprintf("%dmm", *m.FocalLengthMm))
		}
		if m.Aperture != nil {
			r := math.Round(*m.Aperture*10) / 10
			if r == math.Trunc(r) {
				parts = append(parts, fmt.Sprintf("f/%.0f", r))
			} else {
				parts = append(parts, fmt.Sprintf("f/%.1f", r))
			}
		}
		if m.ExposureSeconds != nil {
			sec := *m.ExposureSeconds
			if sec >= 1 {
				parts = append(parts, fmt.Sprintf("%.1fs", sec))
			} else {
				den := int(math.Round(1.0 / sec))
				if den < 1 {
					den = 1
				}
				parts = append(parts, fmt.Sprintf("1/%ds", den))
			}
		}
		if m.ISO != nil {
			parts = append(parts, fmt.Sprintf("ISO %d", *m.ISO))
		}
	}
	if att.Width != nil && att.Height != nil && *att.Width > 0 && *att.Height > 0 {
		parts = append(parts, fmt.Sprintf("%d × %d", *att.Width, *att.Height))
	}
	if att.Size != nil && *att.Size > 0 {
		parts = append(parts, formatByteSize(*att.Size))
	}
	return parts
}

func formatByteSize(size int64) string {
	const mb = 1024 * 1024
	const kb = 1024
	switch {
	case size >= mb:
		return fmt.Sprintf("%.1f MB", float64(size)/float64(mb))
	case size >= kb:
		return fmt.Sprintf("%.0f KB", float64(size)/float64(kb))
	default:
		return fmt.Sprintf("%d B", size)
	}
}

// --- 小构件与文案格式化 ---

func smallQuietBtn(c *ui.Context, label string, p diaryPalette) ui.Element {
	b := ui.ButtonBase(c).Label(label).
		Height(presentation.HeightCardControl).
		Padding(0, 10).
		Radius(presentation.RadiusField).
		Background(p.raised).
		Border(1, p.rule).
		Transition(presentation.HoverTransition).
		Cursor(ui.CursorPointer)
	if b.Hovered() {
		b.Background(p.hover)
	}
	b = presentation.ApplyPressFeedback(b)
	b.Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(p.ink).SingleLine()
	})
	return b
}

func diaryHeaderIconBtn(c *ui.Context, key string, mark *ui.SVG, label string, spinning bool, p diaryPalette) bool {
	c.Key("diary-hdr-" + key)
	btn := ui.ButtonBase(c).
		Label(label).
		Tooltip(label).
		Size(float32(28), float32(28)).
		Radius(presentation.RadiusField).
		Focusable().
		Center().
		Cursor(ui.CursorPointer)
	ink := p.secondary
	if spinning {
		ink = p.accent
	}
	switch {
	case btn.Pressed():
		btn = btn.Background(presentation.ColorActive)
		ink = p.ink
	case btn.Hovered() || btn.Focused():
		btn = btn.Background(p.hover)
		if !spinning {
			ink = p.ink
		}
	}
	btn = presentation.ApplyPressFeedback(btn)
	var iconEl ui.Element
	btn.Children(func() {
		ui.Box(c).Size(float32(20), float32(20)).Center().Children(func() {
			iconEl = ui.Icon(c, mark).Size(float32(16), float32(16)).TextColor(ink)
		})
	})
	if iconEl.Valid() {
		if spinning {
			iconEl.Rotate(iconEl.Loop("diary-sync", 900*time.Millisecond, ui.Linear) * 360)
		} else {
			motion := presentation.IconMotionPop
			switch key {
			case "sync":
				motion = presentation.IconMotionSpin
			case "settings":
				motion = presentation.IconMotionGear
			}
			presentation.ApplyIconMotion(iconEl, btn.Hovered() || btn.Focused(), motion)
		}
	}
	return btn.Clicked()
}

func primaryFullBtn(c *ui.Context, label string, p diaryPalette) ui.Element {
	b := ui.ButtonBase(c).Label(label).
		FillWidth().
		Height(32).
		Background(p.raised).
		Border(1, p.rule).
		Radius(presentation.RadiusField).
		Transition(presentation.HoverTransition).
		Center().
		Cursor(ui.CursorPointer)
	b = presentation.ControlElevation(b)
	if b.Pressed() {
		b.Background(presentation.ColorActive)
	} else if b.Hovered() {
		b.Background(presentation.ColorHover).Border(1, presentation.ColorBrand)
	}
	b = presentation.ApplyCardPressFeedback(b)
	b.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
			presentation.InstrumentDot(c, presentation.ColorBrand)
			ui.Text(c, label).FontSize(13).FontWeight(600).TextColor(p.ink).SingleLine()
		})
	})
	return b
}

func calNavBtn(c *ui.Context, label string, enabled bool, p diaryPalette) ui.Element {
	b := ui.ButtonBase(c).Label(label).
		Height(24).
		Padding(0, 7).
		Radius(5)
	if enabled {
		b.Cursor(ui.CursorPointer)
		if b.Hovered() {
			b.Background(p.hover)
		}
	}
	col := p.secondary
	if !enabled {
		col = p.faint.Alpha(0.4)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(col).SingleLine()
	})
	return b
}

func metaPill(c *ui.Context, p diaryPalette, label string) {
	ui.Box(c).Padding(2, 9).Radius(999).Background(p.chipFill).Border(1, p.rule).Children(func() {
		ui.Text(c, label).FontSize(11.5).TextColor(p.secondary).SingleLine()
	})
}

func entryAccessibleLabel(entry diary.Entry, title, summary string) string {
	if title != "" {
		return title
	}
	if summary != "" {
		return summary
	}
	return entry.DiaryDateKey.String()
}

func formatWeather(w diary.WeatherSnapshot) string {
	temp := int(math.Round(w.TemperatureCelsius))
	unit := w.Unit
	if unit == "" {
		unit = "°C"
	}
	if w.Place != "" {
		return fmt.Sprintf("%s %d%s  %s", w.Description, temp, unit, w.Place)
	}
	return fmt.Sprintf("%s %d%s", w.Description, temp, unit)
}

func entryMetaChips(e diary.Entry) []string {
	var out []string
	if e.Location != nil && strings.TrimSpace(e.Location.Place) != "" {
		out = append(out, e.Location.Place)
	}
	if e.Weather != nil {
		out = append(out, fmt.Sprintf("%s %d%s", e.Weather.Description, int(math.Round(e.Weather.TemperatureCelsius)), e.Weather.Unit))
	}
	if len(e.LinkCards) > 0 {
		out = append(out, fmt.Sprintf("%d 条链接", len(e.LinkCards)))
	}
	return out
}
