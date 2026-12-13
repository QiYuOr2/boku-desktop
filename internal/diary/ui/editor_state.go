package ui

import (
	"boku/internal/diary"
	"boku/internal/domain"
	"context"
	"errors"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

func (s *State) NewEntry(date diary.DateKey) {
	if s.svc == nil {
		return
	}
	if date.IsZero() || date.After(s.today()) {
		date = s.today()
	}
	id, err := domain.NewID()
	if err != nil {
		return
	}
	s.stopAutoSave()
	s.ed = editorState{
		id:                 id,
		isNew:              true,
		dateKey:            date,
		createdAt:          s.now().UTC(),
		uploads:            map[string]diary.AttachmentUpload{},
		removedAttachments: map[string]bool{},
		tab:                0,
		saveState:          saveIdle,
		focusTitle:         true,
	}
	s.mode = modeEditor
	s.confirmDeleteID = ""
	s.lightboxFilename = ""
	s.host.Refresh()

	// 新建日记时按设置后台采集默认地点 / 天气快照（两项都关闭时不启动后台任务）。
	cfg := s.svc.Settings()
	if !cfg.LocationEnabled && !cfg.WeatherEnabled {
		return
	}
	entryID := id
	go func() {
		meta := s.svc.CaptureNewEntryMetadata(context.Background())
		s.host.OnMain(func() {
			if s.mode != modeEditor || s.ed.id != entryID {
				return
			}
			if meta.Location != nil && s.ed.location == nil {
				s.ed.location = meta.Location
			}
			if meta.Weather != nil && s.ed.weather == nil {
				s.ed.weather = meta.Weather
			}
			var notes []string
			if meta.LocationMessage != "" {
				notes = append(notes, meta.LocationMessage)
			}
			if meta.WeatherMessage != "" {
				notes = append(notes, meta.WeatherMessage)
			}
			s.ed.metaNotice = strings.Join(notes, " ")
			s.host.Refresh()
		})
	}()
}

func (s *State) EditEntry(entry diary.Entry) {
	s.stopAutoSave()
	tags := append([]string(nil), entry.Tags...)
	atts := append([]diary.Attachment(nil), entry.Attachments...)
	cards := append([]diary.LinkCard(nil), entry.LinkCards...)
	var loc *diary.LocationSnapshot
	if entry.Location != nil {
		c := *entry.Location
		loc = &c
	}
	var weather *diary.WeatherSnapshot
	if entry.Weather != nil {
		c := *entry.Weather
		weather = &c
	}
	s.ed = editorState{
		id:                 entry.ID,
		isNew:              false,
		dateKey:            entry.DiaryDateKey,
		createdAt:          entry.CreatedAt,
		title:              entry.Title,
		markdown:           entry.Markdown,
		lastTitle:          entry.Title,
		lastMarkdown:       entry.Markdown,
		tags:               tags,
		attachments:        atts,
		uploads:            map[string]diary.AttachmentUpload{},
		removedAttachments: map[string]bool{},
		linkCards:          cards,
		location:           loc,
		weather:            weather,
		tab:                0,
		saveState:          saveSaved,
		focusTitle:         true,
	}
	s.mode = modeEditor
	s.confirmDeleteID = ""
	s.lightboxFilename = ""
	s.host.Refresh()
}

func (s *State) onEditorInputTick() {
	if s.ed.title == s.ed.lastTitle && s.ed.markdown == s.ed.lastMarkdown {
		return
	}
	s.ed.lastTitle = s.ed.title
	s.ed.lastMarkdown = s.ed.markdown
	s.markEditorDirty()
}

func (s *State) markEditorDirty() {
	s.ed.dirty = true
	s.ed.saveState = saveIdle
	s.ed.saveErr = ""
	s.scheduleAutoSave()
}

func (s *State) scheduleAutoSave() {
	s.stopAutoSave()
	s.ed.autoSaveGen++
	gen := s.ed.autoSaveGen
	s.ed.autoSaveTimer = time.AfterFunc(1200*time.Millisecond, func() {
		s.host.OnMain(func() {
			if s.mode != modeEditor || s.ed.autoSaveGen != gen || !s.ed.dirty {
				return
			}
			if s.editorDraftBlank() {
				return
			}
			_ = s.SaveNow()
		})
	})
}

func (s *State) stopAutoSave() {
	if s.ed.autoSaveTimer != nil {
		s.ed.autoSaveTimer.Stop()
		s.ed.autoSaveTimer = nil
	}
}

func (s *State) editorDraftBlank() bool {
	return strings.TrimSpace(s.ed.title) == "" &&
		strings.TrimSpace(s.ed.markdown) == "" &&
		len(s.ed.tags) == 0 &&
		len(s.ed.attachments) == 0 &&
		len(s.ed.linkCards) == 0
}

func (s *State) SaveNow() error {
	if s.svc == nil {
		return nil
	}
	if s.ed.isNew && s.editorDraftBlank() {
		s.ed.dirty = false
		return nil
	}
	s.ed.saveState = saveSaving
	s.ed.saveErr = ""

	uploads := make([]diary.AttachmentUpload, 0, len(s.ed.uploads))
	for _, up := range s.ed.uploads {
		uploads = append(uploads, up)
	}
	draft := diary.Entry{
		ID:           s.ed.id,
		Title:        s.ed.title,
		Markdown:     s.ed.markdown,
		DiaryDateKey: s.ed.dateKey,
		CreatedAt:    s.ed.createdAt,
		Tags:         s.ed.tags,
		Attachments:  s.ed.attachments,
		LinkCards:    s.ed.linkCards,
		Location:     s.ed.location,
		Weather:      s.ed.weather,
	}
	saved, err := s.svc.Save(draft, uploads, s.ed.removedAttachments)
	if err != nil {
		s.ed.saveState = saveFailed
		if errors.Is(err, diary.ErrFutureDate) {
			s.ed.saveErr = "不能把日记写到未来的日期。"
		} else {
			s.ed.saveErr = "保存失败，请重试。"
		}
		s.host.Refresh()
		return err
	}
	s.ed.isNew = false
	s.ed.createdAt = saved.CreatedAt
	s.ed.attachments = saved.Attachments
	s.ed.tags = saved.Tags
	s.ed.uploads = map[string]diary.AttachmentUpload{}
	s.ed.removedAttachments = map[string]bool{}
	s.ed.dirty = false
	s.ed.savedInSession = true
	s.ed.saveState = saveSaved
	s.ed.saveErr = ""
	s.currentEntry = &saved
	s.Reload()
	return nil
}

func (s *State) DoneEditing() {
	s.stopAutoSave()
	if s.ed.isNew && s.editorDraftBlank() {
		s.mode = modeTimeline
		s.currentEntry = nil
		s.Reload()
		return
	}
	if s.ed.dirty || s.ed.isNew {
		if err := s.SaveNow(); err != nil {
			return
		}
	}
	shouldSync := s.ed.savedInSession
	if s.currentEntry != nil {
		s.mode = modeDetail
	} else {
		s.mode = modeTimeline
	}
	s.Reload()
	if shouldSync {
		s.TriggerAutoSync(true)
	}
}

func (s *State) CancelEditing() {
	s.stopAutoSave()
	if s.ed.isNew && s.editorDraftBlank() {
		s.mode = modeTimeline
		s.currentEntry = nil
		s.host.Refresh()
		return
	}
	if s.ed.dirty && !s.editorDraftBlank() {
		_ = s.SaveNow()
	}
	shouldSync := s.ed.savedInSession
	if s.currentEntry != nil {
		s.mode = modeDetail
	} else {
		s.mode = modeTimeline
	}
	s.Reload()
	if shouldSync {
		s.TriggerAutoSync(true)
	}
}

func (s *State) ApplyFormat(cmd diary.FormatCommand) {
	n := utf8.RuneCountInString(s.ed.markdown)
	updated, _, _ := diary.ApplyFormat(cmd, s.ed.markdown, n, n)
	s.ed.markdown = updated
	s.ed.lastMarkdown = updated
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) OpenPanel(p inlinePanel) {
	if s.ed.panel == p {
		s.ed.panel = panelNone
		s.host.Refresh()
		return
	}
	s.ed.panel = p
	s.ed.linkErr = ""
	s.ed.weatherErr = ""
	s.ed.focusPanelInput = true
	switch p {
	case panelDate:
		s.ed.dateInput = s.ed.dateKey.String()
	case panelLocation:
		if s.ed.location != nil {
			s.ed.locationInput = s.ed.location.Place
		} else {
			s.ed.locationInput = s.sync.draftSettings.LocationPlace
		}
	case panelWeather:
		if s.ed.weather != nil && s.ed.weather.Place != "" {
			s.ed.weatherInput = s.ed.weather.Place
		} else {
			s.ed.weatherInput = s.sync.draftSettings.WeatherPlace
		}
	}
	s.host.Refresh()
}

func (s *State) ApplyDateInput() {
	parsed, err := diary.ParseDateKey(strings.TrimSpace(s.ed.dateInput))
	if err != nil {
		s.ed.saveErr = "日期格式应为 YYYY-MM-DD。"
		s.host.Refresh()
		return
	}
	if parsed.After(s.today()) {
		s.ed.saveErr = "不能选择未来的日期。"
		s.host.Refresh()
		return
	}
	s.ed.dateKey = parsed
	s.ed.saveErr = ""
	s.ed.panel = panelNone
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) AddTag() {
	tag := strings.TrimSpace(s.ed.tagInput)
	if tag == "" {
		return
	}
	if len(s.ed.tags) >= diary.MaxTags {
		s.ed.saveErr = "最多添加 20 个标签。"
		s.host.Refresh()
		return
	}
	s.ed.tags = diary.UniqueTags(append(s.ed.tags, tag))
	s.ed.tagInput = ""
	s.ed.saveErr = ""
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) RemoveTag(tag string) {
	out := make([]string, 0, len(s.ed.tags))
	for _, t := range s.ed.tags {
		if t != tag {
			out = append(out, t)
		}
	}
	s.ed.tags = out
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) PickImages() {
	if s.svc == nil {
		return
	}
	entryID := s.ed.id
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:    "添加图片",
			Multiple: true,
			Filters: []mygo.FileFilter{
				{Name: "图片", Extensions: []string{"jpg", "jpeg", "png", "heic"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		var uploads []diary.AttachmentUpload
		var firstErr error
		for _, p := range paths {
			up, prepErr := s.svc.PrepareAttachmentUpload(p)
			if prepErr != nil {
				if firstErr == nil {
					firstErr = prepErr
				}
				continue
			}
			uploads = append(uploads, up)
		}
		s.host.OnMain(func() {
			if s.mode != modeEditor || s.ed.id != entryID {
				return
			}
			for _, up := range uploads {
				s.ed.uploads[up.ID] = up
				s.ed.attachments = append(s.ed.attachments, up.Attachment())
				s.ed.markdown = diary.InsertAttachmentRef(s.ed.markdown, up.ID)
				s.ed.lastMarkdown = s.ed.markdown
				if bmp, decErr := ui.DecodeBitmap(up.Data); decErr == nil {
					s.bitmaps[up.Filename] = bmp
				}
			}
			if firstErr != nil {
				if errors.Is(firstErr, diary.ErrAttachmentTooLarge) {
					s.ed.saveErr = "单张图片不能超过 24 MB。"
				} else {
					s.ed.saveErr = "部分图片格式不受支持（仅支持 JPG、PNG、HEIC）。"
				}
			}
			if len(uploads) > 0 {
				s.markEditorDirty()
			}
			s.host.Refresh()
		})
	}()
}

func (s *State) InsertAttachmentRef(id string) {
	s.ed.markdown = diary.InsertAttachmentRef(s.ed.markdown, id)
	s.ed.lastMarkdown = s.ed.markdown
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) RemoveAttachment(id string) {
	out := make([]diary.Attachment, 0, len(s.ed.attachments))
	for _, att := range s.ed.attachments {
		if att.ID == id {
			delete(s.ed.uploads, id)
			s.ed.removedAttachments[id] = true
			continue
		}
		out = append(out, att)
	}
	s.ed.attachments = out
	s.ed.markdown = diary.RemoveAttachmentRef(s.ed.markdown, id)
	s.ed.lastMarkdown = s.ed.markdown
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) AddLinkCard() {
	if s.svc == nil || s.ed.linkBusy {
		return
	}
	raw := strings.TrimSpace(s.ed.linkInput)
	cleanURL, ok := diary.ValidateWebURL(raw)
	if !ok {
		s.ed.linkErr = "请输入有效的 HTTP 或 HTTPS 链接。"
		s.host.Refresh()
		return
	}
	s.ed.linkBusy = true
	s.ed.linkErr = ""
	entryID := s.ed.id
	s.host.Refresh()

	go func() {
		card, err := s.svc.FetchLinkCard(context.Background(), cleanURL)
		if err != nil {
			// 抓取失败仍保存为纯链接卡片，与 Apple 端行为一致。
			id, _ := domain.NewID()
			card = diary.LinkCard{
				ID:           id,
				URL:          cleanURL,
				Title:        diary.DomainOfURL(cleanURL),
				Domain:       diary.DomainOfURL(cleanURL),
				ShowsPreview: false,
				FetchFailed:  true,
			}
		}
		s.host.OnMain(func() {
			if s.mode != modeEditor || s.ed.id != entryID {
				return
			}
			s.ed.linkBusy = false
			s.ed.linkInput = ""
			s.ed.panel = panelNone
			s.ed.linkCards = append(s.ed.linkCards, card)
			s.markEditorDirty()
			s.host.Refresh()
		})
	}()
}

func (s *State) BeginEditLinkCard(card diary.LinkCard) {
	s.ed.panel = panelEditLink
	s.ed.editLinkID = card.ID
	s.ed.editLinkTitle = card.Title
	s.ed.editLinkSummary = card.Summary
	s.ed.editLinkPreview = card.ShowsPreview
	s.ed.focusPanelInput = true
	s.host.Refresh()
}

func (s *State) SaveEditLinkCard() {
	for i := range s.ed.linkCards {
		if s.ed.linkCards[i].ID == s.ed.editLinkID {
			if t := strings.TrimSpace(s.ed.editLinkTitle); t != "" {
				s.ed.linkCards[i].Title = t
			}
			s.ed.linkCards[i].Summary = strings.TrimSpace(s.ed.editLinkSummary)
			s.ed.linkCards[i].ShowsPreview = s.ed.editLinkPreview
			break
		}
	}
	s.ed.panel = panelNone
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) RemoveLinkCard(id string) {
	out := make([]diary.LinkCard, 0, len(s.ed.linkCards))
	for _, c := range s.ed.linkCards {
		if c.ID != id {
			out = append(out, c)
		}
	}
	s.ed.linkCards = out
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) ApplyLocationInput() {
	place := strings.TrimSpace(s.ed.locationInput)
	if place == "" {
		s.ed.location = nil
	} else {
		s.ed.location = &diary.LocationSnapshot{Place: place, CapturedAt: s.now().UTC()}
	}
	s.ed.panel = panelNone
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) ClearLocation() {
	s.ed.location = nil
	s.markEditorDirty()
	s.host.Refresh()
}

func (s *State) FetchWeatherInput() {
	if s.svc == nil || s.ed.weatherBusy {
		return
	}
	place := strings.TrimSpace(s.ed.weatherInput)
	if place == "" {
		s.ed.weatherErr = "请输入城市或地区名称。"
		s.host.Refresh()
		return
	}
	s.ed.weatherBusy = true
	s.ed.weatherErr = ""
	entryID := s.ed.id
	s.host.Refresh()

	go func() {
		snap, err := s.svc.FetchWeather(context.Background(), place)
		s.host.OnMain(func() {
			if s.mode != modeEditor || s.ed.id != entryID {
				return
			}
			s.ed.weatherBusy = false
			if err != nil {
				s.ed.weatherErr = "未能获取该地点的天气，请换个城市名重试。"
			} else {
				s.ed.weather = &snap
				s.ed.panel = panelNone
				s.markEditorDirty()
			}
			s.host.Refresh()
		})
	}()
}

func (s *State) ClearWeather() {
	s.ed.weather = nil
	s.markEditorDirty()
	s.host.Refresh()
}

// attachmentBitmap 按需异步解码本地附件图片，绝不阻塞绘制帧。
func (s *State) attachmentBitmap(filename string) *ui.Bitmap {
	if bmp, ok := s.bitmaps[filename]; ok {
		return bmp
	}
	if s.bitmapLoading[filename] || s.bitmapFailed[filename] || s.svc == nil {
		return nil
	}
	if !s.svc.AttachmentExists(filename) {
		return nil
	}
	s.bitmapLoading[filename] = true
	path := s.svc.AttachmentPath(filename)
	go func() {
		data, err := os.ReadFile(path)
		var bmp *ui.Bitmap
		if err == nil {
			bmp, err = ui.DecodeBitmap(data)
		}
		s.host.OnMain(func() {
			delete(s.bitmapLoading, filename)
			if err != nil || bmp == nil {
				s.bitmapFailed[filename] = true
			} else {
				s.bitmaps[filename] = bmp
			}
			s.host.Refresh()
		})
	}()
	return nil
}

// --- 设置与云同步动作 ---
