package ui

import (
	"boku/internal/diary"
	"boku/internal/presentation"
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
)

// PageView 构建可嵌入统一主窗口的日记双栏视图（不调用 c.Root()）：
// 左侧日历/搜索/快捷操作栏，右侧时间线/详情/编辑器，灯箱覆盖于当前页容器内。
func (s *State) PageView(c *ui.Context) {
	s.PageViewWithCaption(c, nil)
}

// PageViewWithCaption 在 Windows 自绘标题栏模式下渲染日记双栏：
// 左侧边栏直接顶齐窗口顶部（避免顶部出现大块空白），窗口控制按钮仅放置在右侧栏顶部的紧凑拖拽区。
func (s *State) PageViewWithCaption(c *ui.Context, caption func(*ui.Context)) {
	s.onSearchTick()
	if s.mode == modeEditor {
		s.onEditorInputTick()
	}

	c.OnShortcut(ui.Cmd, ui.KeyS, func() {
		if s.mode == modeEditor {
			_ = s.SaveNow()
		}
	})
	if ui.Cmd != ui.Ctrl {
		c.OnShortcut(ui.Ctrl, ui.KeyS, func() {
			if s.mode == modeEditor {
				_ = s.SaveNow()
			}
		})
	}
	c.OnShortcut(0, ui.KeyEscape, func() {
		if s.lightboxFilename != "" {
			s.CloseLightbox()
			return
		}
		if s.confirmDeleteID != "" {
			s.confirmDeleteID = ""
			s.host.Refresh()
			return
		}
		if s.mode == modeEditor && s.ed.panel != panelNone {
			s.ed.panel = panelNone
			s.host.Refresh()
			return
		}
		if s.mode == modeDetail {
			s.BackToTimeline()
		}
	})

	dark := isDarkTheme(c)
	p := paletteFor(dark)

	hasCaption := caption != nil
	ui.Box(c).Fill().Background(p.paper).Children(func() {
		ui.Row(c).Fill().Children(func() {
			if !(s.mode == modeEditor && s.ed.focusMode) {
				s.sidebarView(c, p, hasCaption)
			}
			ui.Column(c).FillHeight().Grow(1).Background(p.paper).Children(func() {
				if hasCaption {
					query := strings.TrimSpace(s.searchQuery)
					showTimelineFilter := s.svc != nil && s.mode == modeTimeline && (s.filterByDate || query != "")
					barHeight := float32(36)
					barPadTop := float32(4)
					if showTimelineFilter {
						barHeight = 48
						barPadTop = 0
					}
					topBar := ui.Row(c).
						FillWidth().
						Height(barHeight).
						Shrink(0).
						Padding(barPadTop, 14, 0, 28).
						AlignItems(ui.Center).
						Gap(10).
						DragWindow()
					if showTimelineFilter {
						topBar.BorderWidth(0, 0, 1, 0).BorderColor(p.rule)
					}
					topBar.Children(func() {
						if showTimelineFilter {
							s.timelineFilterControls(c, p, s.today(), query)
						}
						ui.Spacer(c)
						caption(c)
					})
				}
				ui.Box(c).FillWidth().Grow(1).MinHeight(0).Clip().Children(func() {
					if s.svc == nil {
						s.unavailableView(c, p)
						return
					}
					dir := 1
					modeKey := "diary-mode-timeline"
					switch s.mode {
					case modeTimeline:
						dir = -1
					case modeDetail:
						modeKey = "diary-mode-detail"
						if s.currentEntry != nil {
							modeKey += "-" + s.currentEntry.ID
						}
					case modeEditor:
						modeKey = "diary-mode-editor-" + s.ed.id
					}
					ui.Column(c).
						Key(modeKey).
						Fill().
						Transition(presentation.DirectionalPageTransition(dir, false)).
						Children(func() {
							switch s.mode {
							case modeDetail:
								s.detailView(c, p, dark, hasCaption)
							case modeEditor:
								s.editorView(c, p, dark, hasCaption)
							default:
								s.timelineView(c, p, hasCaption)
							}
						})
				})
			})
		})
		if s.lightboxFilename != "" {
			s.lightboxView(c, p)
		}
	})
}

func (s *State) unavailableView(c *ui.Context, p diaryPalette) {
	ui.Column(c).Fill().Center().Padding(32).Gap(10).Children(func() {
		ui.Text(c, "日记数据库无法打开").FontSize(16).FontWeight(600).TextColor(p.ink)
		ui.Text(c, "原文件未被覆盖，请检查应用数据目录下的 diary.sqlite。").
			FontSize(13).TextColor(p.secondary).Wrap()
	})
}

func (s *State) sidebarView(c *ui.Context, p diaryPalette, compactTop bool) {
	today := s.today()
	topPad := float32(18)
	if compactTop {
		topPad = 14
	}
	ui.Column(c).
		Width(296).
		FillHeight().
		Shrink(0).
		Background(p.sidebar).
		BorderWidth(0, 1, 0, 0).
		BorderColor(p.rule).
		Padding(topPad, 16, 14, 16).
		Gap(14).
		Children(func() {
			// 顶部：今天 + 极简图标动作（同步 / 设置）。
			headerRow := ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(4)
			if compactTop {
				headerRow = headerRow.DragWindow()
			}
			headerRow.Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
						presentation.IndexTag(c, "02")
						ui.Text(c, "日记").FontSize(16).FontWeight(600).TextColor(p.ink).SingleLine()
					})
					ui.Text(c, today.DisplayMonthDay()).FontSize(11).Font(presentation.MonoFontFamily).TextColor(p.secondary).SingleLine()
				})
				if s.sync.status.LoggedIn && s.syncMark != nil {
					label := "同步"
					if s.sync.syncing {
						label = "同步中…"
					}
					if diaryHeaderIconBtn(c, "sync", s.syncMark, label, s.sync.syncing, p) && !s.sync.syncing {
						s.SyncNow()
					}
				}
				if s.openSettings != nil && s.settingsMark != nil {
					if diaryHeaderIconBtn(c, "settings", s.settingsMark, "日记设置", false, p) {
						s.openSettings()
					}
				}
			})

			// 主写日记按钮。
			ctaDate := today
			ctaLabel := "写今天的日记"
			if s.filterByDate && s.selectedDate != today {
				ctaDate = s.selectedDate
				ctaLabel = fmt.Sprintf("补写 %d月%d日", ctaDate.Month, ctaDate.Day)
			}
			if primaryFullBtn(c, ctaLabel, p).Clicked() && s.svc != nil {
				s.NewEntry(ctaDate)
			}

			// 月历卡片。
			s.calendarCardView(c, p, today)

			// 本月统计与连续天数。
			monthTotal := diary.MonthCount(s.dayCounts, s.shownMonth)
			streak := diary.Streak(s.dayCounts, today)
			ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
				ui.Text(c, fmt.Sprintf("本月 %d 篇", monthTotal)).FontSize(11.5).TextColor(p.secondary).SingleLine()
				ui.Text(c, fmt.Sprintf("连续 %d 天", streak)).FontSize(11.5).TextColor(p.secondary).SingleLine()
			})

			// 搜索框。
			ui.Row(c).FillWidth().
				Height(34).
				Padding(0, 10).
				Radius(presentation.RadiusField).
				Background(p.raised).
				Border(1, p.rule).
				AlignItems(ui.Center).
				Gap(6).
				Children(func() {
					ui.TextInput(c, &s.searchQuery).
						Placeholder("搜索标题、正文、标签或日期").
						SingleLine().
						Grow(1).
						Background(ui.Transparent).
						Border(0, ui.Transparent).
						FocusRing(false).
						FontSize(12.5).
						FixedLineHeight(presentation.InputLineHeight(12.5)).
						TextColor(p.ink)
					if strings.TrimSpace(s.searchQuery) != "" {
						if presentation.TextAction(c, "清除", p.secondary).Clicked() {
							s.ClearSearch()
						}
					}
				})

			ui.Spacer(c)

			// 底部同步状态行。
			s.syncFooterView(c, p)
		})
}

func (s *State) calendarCardView(c *ui.Context, p diaryPalette, today diary.DateKey) {
	presentation.CardSurface(ui.Column(c).FillWidth().
		Background(p.raised).
		Border(1, p.rule).
		Radius(presentation.RadiusPanel)).
		Padding(12, 10, 10, 10).
		Gap(8).
		Children(func() {
			// 月份栏。
			canNext := s.shownMonth.AddMonths(1).Compare(today.MonthValue()) <= 0
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(4).Children(func() {
				ui.Text(c, s.shownMonth.DisplayZH()).FontSize(13).FontWeight(600).TextColor(p.ink).SingleLine().Grow(1)
				if calNavBtn(c, "‹", true, p).Clicked() {
					s.PrevMonth()
				}
				if calNavBtn(c, "今", true, p).Clicked() {
					s.JumpToday()
				}
				if calNavBtn(c, "›", canNext, p).Clicked() && canNext {
					s.NextMonth()
				}
			})

			// 星期标题。
			weekdays := []string{"日", "一", "二", "三", "四", "五", "六"}
			ui.Row(c).FillWidth().Children(func() {
				for _, wd := range weekdays {
					ui.Box(c).Grow(1).Center().Height(20).Children(func() {
						ui.Text(c, wd).FontSize(10.5).TextColor(p.faint).SingleLine()
					})
				}
			})

			// 自然月日期网格。
			weeks := diary.CalendarGrid(s.shownMonth)
			for _, week := range weeks {
				ui.Row(c).FillWidth().Children(func() {
					for _, day := range week {
						s.calendarDayCell(c, p, day, today)
					}
				})
			}
		})
}

func (s *State) calendarDayCell(c *ui.Context, p diaryPalette, day, today diary.DateKey) {
	c.Key("diary-cal-" + day.String())
	inMonth := day.MonthValue() == s.shownMonth
	isFuture := day.After(today)
	isToday := day == today
	isSelected := s.filterByDate && day == s.selectedDate
	count := s.dayCounts[day]

	cell := ui.ButtonBase(c).
		Label(day.String()).
		Grow(1).
		Height(34).
		Radius(8).
		Center()
	if !isFuture {
		cell.Cursor(ui.CursorPointer)
	}
	switch {
	case isSelected:
		cell.Background(p.accent)
	case !isFuture && cell.Hovered():
		cell.Background(p.hover)
	case isToday:
		cell.Border(1, p.accent.Alpha(0.55))
	}

	numColor := p.ink
	if isSelected {
		numColor = p.onAccent
	} else if isFuture {
		numColor = p.faint.Alpha(0.45)
	} else if !inMonth {
		numColor = p.faint
	} else if isToday {
		numColor = p.accent
	}

	dotColor := p.accent
	if isSelected {
		dotColor = p.onAccent
	} else if !inMonth {
		dotColor = p.accent.Alpha(0.45)
	}

	cell.Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(3).Children(func() {
			weight := 400
			if isToday || isSelected {
				weight = 600
			}
			ui.Text(c, fmt.Sprintf("%d", day.Day)).
				FontSize(12).
				FontWeight(weight).
				TextColor(numColor).
				SingleLine()

			// 与 Apple 端一致的日记篇数标记：1 篇单点、2 篇双点、3 篇以上短胶囊。
			ui.Row(c).Height(4).AlignItems(ui.Center).Justify(ui.Center).Gap(2).Children(func() {
				switch {
				case count == 1:
					ui.Box(c).Size(4, 4).Radius(999).Background(dotColor)
				case count == 2:
					ui.Box(c).Size(4, 4).Radius(999).Background(dotColor)
					ui.Box(c).Size(4, 4).Radius(999).Background(dotColor)
				case count >= 3:
					ui.Box(c).Size(12, 4).Radius(999).Background(dotColor)
				}
			})
		})
	})

	if !isFuture && cell.Clicked() {
		s.SelectDay(day)
	}
}

func (s *State) syncFooterView(c *ui.Context, p diaryPalette) {
	st := s.sync.status
	ui.Row(c).FillWidth().
		BorderWidth(1, 0, 0, 0).
		BorderColor(p.rule).
		Padding(10, 2, 0, 2).
		AlignItems(ui.Center).
		Gap(6).
		Children(func() {
			openSync := s.openSyncSettings
			if openSync == nil {
				openSync = s.openSettings
			}
			if !st.LoggedIn {
				label := "云同步未开启"
				if st.Configured {
					label = "登录云同步"
				}
				if presentation.TextAction(c, label, p.secondary).Clicked() && openSync != nil {
					openSync()
				}
				return
			}
			dot := presentation.ColorSuccess
			text := "已同步"
			if s.sync.syncing {
				dot = p.accent
				text = "正在同步…"
			} else if st.ConflictCount > 0 {
				dot = presentation.ColorWarning
				text = fmt.Sprintf("%d 条冲突待处理", st.ConflictCount)
			} else if st.PendingCount > 0 {
				dot = p.accent
				text = fmt.Sprintf("%d 条待同步", st.PendingCount)
			} else if st.LastSyncedAt != nil {
				text = "上次同步 " + st.LastSyncedAt.Local().Format("15:04")
			}
			ui.Box(c).Size(6, 6).Radius(999).Shrink(0).Background(dot)
			btn := ui.ButtonBase(c).Label(text).Grow(1).Justify(ui.Start).Cursor(ui.CursorPointer)
			btn.Children(func() {
				ui.Text(c, text).FontSize(11.5).TextColor(p.secondary).SingleLine()
			})
			if btn.Clicked() {
				if st.ConflictCount > 0 && openSync != nil {
					openSync()
				} else if !s.sync.syncing {
					s.SyncNow()
				}
			}
		})
}

func (s *State) timelineFilterControls(c *ui.Context, p diaryPalette, today diary.DateKey, query string) {
	ui.Row(c).AlignItems(ui.Baseline).Gap(8).Shrink(0).Children(func() {
		switch {
		case query != "":
			ui.Text(c, fmt.Sprintf("搜索“%s”", query)).FontSize(14).FontWeight(600).TextColor(p.ink).SingleLine()
			ui.Text(c, fmt.Sprintf("%d 篇", len(s.entries))).FontSize(12).TextColor(p.secondary).SingleLine()
		case s.selectedDate == today || s.selectedDate == today.AddDays(-1):
			ui.Text(c, s.selectedDate.DisplayHeading(today)).FontSize(14).FontWeight(600).TextColor(p.ink).SingleLine()
			ui.Text(c, s.selectedDate.DisplayMonthDay()).FontSize(12).TextColor(p.secondary).SingleLine()
		default:
			ui.Text(c, s.selectedDate.DisplayMonthDay()).FontSize(14).FontWeight(600).TextColor(p.ink).SingleLine()
		}
	})
	if query != "" {
		if presentation.TextAction(c, "清除搜索", p.secondary).Clicked() {
			s.ClearSearch()
		}
	} else if s.filterByDate {
		if presentation.TextAction(c, "显示全部", p.secondary).Clicked() {
			s.ClearDateFilter()
		}
	}
}

func (s *State) timelineView(c *ui.Context, p diaryPalette, compactTop bool) {
	today := s.today()
	listTop := float32(20)
	if compactTop {
		listTop = 14
	}
	ui.Column(c).Fill().Children(func() {
		// 非自绘标题栏模式下保留顶部筛选条（日期与「显示全部」紧邻左排）；
		// 自绘标题栏模式下已上移至顶部标题栏同行显示。
		query := strings.TrimSpace(s.searchQuery)
		if !compactTop && (s.filterByDate || query != "") {
			ui.Row(c).FillWidth().Shrink(0).
				Height(48).
				Padding(0, 28, 0, 28).
				BorderWidth(0, 0, 1, 0).
				BorderColor(p.rule).
				AlignItems(ui.Center).
				Gap(10).
				Children(func() {
					s.timelineFilterControls(c, p, today, query)
					ui.Spacer(c)
				})
		}

		scrollKey := "diary-timeline-all"
		if query != "" {
			scrollKey = "diary-timeline-search-" + query
		} else if s.filterByDate {
			scrollKey = "diary-timeline-day-" + s.selectedDate.String()
		}
		c.Key(scrollKey)
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).FillWidth().Padding(listTop, 28, 32, 28).Gap(20).Children(func() {
				if s.loadErr != nil {
					presentation.Notice(c, presentation.NoteWarning, "无法读取日记，原数据库未被覆盖。")
					return
				}
				if len(s.entries) == 0 {
					s.emptyTimelineView(c, p, today, query)
					return
				}

				groups := groupEntriesByDay(s.entries)
				cardIdx := 0
				for _, g := range groups {
					s.dayGroupView(c, p, g, today, cardIdx)
					cardIdx += len(g.entries)
				}

				if s.hasMore {
					ui.Row(c).FillWidth().Justify(ui.Center).Padding(8, 0, 0, 0).Children(func() {
						if presentation.DesignButton(c, "加载更多", presentation.ButtonSecondary).Clicked() {
							s.LoadMore()
						}
					})
				}
			})
		})
	})
}

func (s *State) emptyTimelineView(c *ui.Context, p diaryPalette, today diary.DateKey, query string) {
	ui.Column(c).FillWidth().
		Background(p.raised).
		Border(1, p.rule).
		Radius(12).
		Padding(32, 24, 32, 24).
		AlignItems(ui.Center).
		Gap(12).
		Children(func() {
			switch {
			case query != "":
				ui.Text(c, "没有找到匹配的日记").FontSize(14.5).FontWeight(500).TextColor(p.secondary)
			case s.filterByDate:
				label := s.selectedDate.DisplayHeading(today) + "还没有日记"
				ui.Text(c, label).FontSize(14.5).FontWeight(500).TextColor(p.secondary)
				btnLabel := "写一篇"
				if s.selectedDate != today {
					btnLabel = fmt.Sprintf("补写 %d月%d日", s.selectedDate.Month, s.selectedDate.Day)
				}
				if presentation.DesignButton(c, btnLabel, presentation.ButtonPrimary).Clicked() {
					s.NewEntry(s.selectedDate)
				}
			default:
				ui.Text(c, "还没有写过日记").FontSize(15).FontWeight(500).TextColor(p.secondary)
				if presentation.DesignButton(c, "写今天的日记", presentation.ButtonPrimary).Clicked() {
					s.NewEntry(today)
				}
			}
		})
}

type dayGroup struct {
	date    diary.DateKey
	entries []diary.Entry
}

func groupEntriesByDay(entries []diary.Entry) []dayGroup {
	var groups []dayGroup
	for _, e := range entries {
		if len(groups) == 0 || groups[len(groups)-1].date != e.DiaryDateKey {
			groups = append(groups, dayGroup{date: e.DiaryDateKey, entries: []diary.Entry{e}})
		} else {
			groups[len(groups)-1].entries = append(groups[len(groups)-1].entries, e)
		}
	}
	return groups
}

func (s *State) dayGroupView(c *ui.Context, p diaryPalette, g dayGroup, today diary.DateKey, startIdx int) {
	c.Key(g.date.String())
	ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(16).Children(func() {
		// 左侧日期列（对齐 Apple DiaryTimeline 48pt 宽）。
		ui.Column(c).Width(48).Shrink(0).Padding(4, 0, 0, 0).AlignItems(ui.Center).Gap(2).Children(func() {
			dayCol := p.ink
			if g.date == today {
				dayCol = p.accent
			}
			ui.Text(c, fmt.Sprintf("%02d", g.date.Day)).FontSize(22).FontWeight(700).Font(presentation.MonoFontFamily).TextColor(dayCol).SingleLine()
			ui.Text(c, g.date.ShortWeekdayZH()).FontSize(10.5).TextColor(p.secondary).SingleLine()
			ui.Text(c, fmt.Sprintf("%d月", g.date.Month)).FontSize(10).Font(presentation.MonoFontFamily).TextColor(p.faint).SingleLine()
		})

		// 右侧卡片列。
		ui.Column(c).Grow(1).Gap(10).Children(func() {
			for i, entry := range g.entries {
				s.timelineCardView(c, p, entry, startIdx+i)
			}
		})
	})
}

func (s *State) timelineCardView(c *ui.Context, p diaryPalette, entry diary.Entry, idx int) {
	c.Key(entry.ID)
	title := strings.TrimSpace(entry.Title)
	summary := diary.Summary(entry.Markdown, 140)
	timeText := entry.CreatedAt.Local().Format("15:04")

	card := presentation.CardSurface(ui.ButtonBase(c).
		Label(entryAccessibleLabel(entry, title, summary)).
		FillWidth().
		Background(p.raised).
		Border(1, p.rule).
		Radius(presentation.RadiusPanel).
		Padding(14, 16, 14, 16).
		Transition(presentation.StaggerListRowTransition(idx)).
		Cursor(ui.CursorPointer))
	if card.Hovered() {
		card.Border(1, p.accent)
	}
	card = presentation.ApplyCardPressFeedback(card)

	card.Children(func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			switch {
			case title != "":
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, title).FontSize(15).FontWeight(600).TextColor(p.ink).SingleLine().Grow(1)
					ui.Text(c, timeText).FontSize(11).Font(presentation.MonoFontFamily).TextColor(p.faint).SingleLine()
				})
				if summary != "" {
					ui.Text(c, summary).FontSize(13).LineHeight(1.55).TextColor(p.secondary).Wrap()
				}
			case summary != "":
				ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(10).Children(func() {
					ui.Text(c, summary).FontSize(13.5).LineHeight(1.6).TextColor(p.ink).Wrap().Grow(1)
					ui.Text(c, timeText).FontSize(11).Font(presentation.MonoFontFamily).TextColor(p.faint).SingleLine().Padding(2, 0, 0, 0)
				})
			default:
				ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
					ui.Text(c, timeText).FontSize(11).TextColor(p.faint).SingleLine()
				})
			}

			// 本地图片缩略图条（最多显示 4 张）。
			if len(entry.Attachments) > 0 {
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					limit := min(len(entry.Attachments), 4)
					for _, att := range entry.Attachments[:limit] {
						s.thumbnailBox(c, p, att.Filename, 56)
					}
					if len(entry.Attachments) > 4 {
						ui.Text(c, fmt.Sprintf("+%d", len(entry.Attachments)-4)).FontSize(11.5).TextColor(p.secondary)
					}
				})
			}

			// 元信息行（地点 / 天气 / 链接数 / 标签）。
			meta := entryMetaChips(entry)
			if len(meta) > 0 || len(entry.Tags) > 0 {
				ui.Row(c).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
					for _, m := range meta {
						ui.Text(c, m).FontSize(11).TextColor(p.faint).SingleLine()
					}
					for _, tag := range entry.Tags {
						ui.Box(c).Padding(1, 7).Radius(999).Background(p.chipFill).Children(func() {
							ui.Text(c, "#"+tag).FontSize(10.5).TextColor(p.secondary).SingleLine()
						})
					}
				})
			}
		})
	})

	if card.Clicked() {
		s.OpenEntry(entry)
	}
}
