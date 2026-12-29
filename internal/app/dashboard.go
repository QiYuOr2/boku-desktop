package app

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"boku/internal/preferences"
	"boku/internal/presentation"
)

const (
	bentoCols         = preferences.DashboardGridCols
	bentoGap          = float32(presentation.BentoGap)
	bentoCellHeight   = float32(presentation.BentoRowUnit)
	bentoDefaultWidth = float32(964)
	bentoClipFallback = 4

	resizeAxisNone uint8 = 0
	resizeAxisE    uint8 = 1 // 右边缘：仅调宽
	resizeAxisS    uint8 = 2 // 下边缘：仅调高
	resizeAxisSE   uint8 = 3 // 右下角：同时调宽与高
)

type dashboardCardScroll struct {
	state   ui.ScrollState
	targetY float32
}

type dashboardCardDrag struct {
	ID string
}

// dashboardPageView 是统一主窗口的默认「看板」页：
// 采用 4 列固定倍数的便当式（Bento）网格布局，支持就地拖拽吸附与固定倍数尺寸切换，
// 布局配置独立存入 dashboardLayout，不与托盘悬浮窗的 quickWindowLayout 互相干扰。
func (s *State) dashboardPageView(c *ui.Context) {
	available := s.availableDashboardBlocks()
	items := s.dashboardLayout.Resolve(available)
	hidden := s.dashboardLayout.HiddenIDs(available)

	ui.Column(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		s.dashboardHeaderBar(c)
		ui.Scroll(c).FillWidth().Grow(1).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.Center).Padding(float32(18), presentation.PageEdge, float32(32), presentation.PageEdge).Children(func() {
				ui.Column(c).FillWidth().MaxWidth(float32(1020)).Gap(float32(12)).Children(func() {
					if s.dashboardStatus != "" {
						presentation.Notice(c, presentation.NoteWarning, s.dashboardStatus)
					}

					if len(items) == 0 && len(hidden) == 0 {
						presentation.SurfaceCard(c, func() {
							presentation.EmptyState(c, "看板暂无可显示模块", "可在设置中配置数据源。", func() {
								if presentation.DesignButton(c, "前往设置", presentation.ButtonPrimary).Clicked() {
									s.openMainPage(presentation.PageSettings)
								}
							})
						})
						return
					}

					if len(items) > 0 || s.dashboardEditing {
						s.dashboardBentoGrid(c, available, items)
					}

					if s.dashboardEditing && len(hidden) > 0 {
						s.dashboardHiddenBar(c, available, hidden)
					}
				})
			})
		})
	})
}

// dashboardHeaderBar 绘制统一的 48px 硬件仪器顶栏：模块序号 + 标题 + 等宽日期 + 实体按键。
func (s *State) dashboardHeaderBar(c *ui.Context) {
	rightPad := float32(presentation.PageEdge)
	if s.usesCustomTitleBar() {
		rightPad = 14
	}
	row := ui.Row(c).
		FillWidth().
		Height(float32(48)).
		Shrink(0).
		Background(presentation.ColorSidebar).
		BorderWidth(0, 0, 1, 0).
		BorderColor(presentation.ColorBorder).
		Padding(0, rightPad, 0, presentation.PageEdge).
		AlignItems(ui.Center).
		Gap(float32(10))
	if s.usesCustomTitleBar() {
		row.DragWindow()
	}
	row.Children(func() {
		presentation.IndexTag(c, "01")
		ui.Text(c, "看板").
			FontSize(float32(15)).
			FontWeight(600).
			TextColor(presentation.ColorText).
			SingleLine().
			Shrink(0)
		dateText, weekText := dashboardMonoDateParts(time.Now())
		ui.Row(c).AlignItems(ui.Center).Gap(float32(8)).Shrink(0).Children(func() {
			ui.Text(c, dateText).
				FontSize(float32(11)).
				Font(presentation.MonoFontFamily).
				LetterSpacing(0.4).
				TextColor(presentation.ColorTextFaint).
				SingleLine()
			ui.Text(c, weekText).
				FontSize(float32(11)).
				Font(presentation.MonoFontFamily).
				LetterSpacing(0.4).
				TextColor(presentation.ColorTextFaint).
				SingleLine()
		})
		ui.Spacer(c)
		if s.dashboardEditing {
			ui.Row(c).AlignItems(ui.Center).Gap(float32(6)).Padding(0, float32(6), 0, 0).Children(func() {
				presentation.InstrumentDot(c, presentation.ColorBrand)
				ui.Text(c, "GRID EDIT").
					FontSize(float32(10)).
					FontWeight(600).
					Font(presentation.MonoFontFamily).
					LetterSpacing(0.6).
					TextColor(presentation.ColorBrand).
					SingleLine()
			})
			if dashboardCompactAction(c, "reset", "重置", false) {
				s.resetDashboardLayout()
			}
			if dashboardCompactAction(c, "done", "完成", true) {
				s.dashboardEditing = false
				s.dashboardDraggingID = ""
				s.dashboardStatus = ""
			}
		} else {
			s.dashboardSyncStatusPill(c)
			if dashboardToolIcon(c, "refresh", s.refreshMark, "刷新全部") {
				s.refreshAllManual()
			}
			if dashboardCompactAction(c, "layout", "布局", false) {
				s.dashboardEditing = true
				s.dashboardDraggingID = ""
				s.dashboardStatus = ""
			}
		}
		s.windowCaptionControls(c, true)
	})
}

// dashboardSyncStatusPill 仅在用户配置了云同步服务地址时于看板顶栏展示紧凑同步状态，
// 点击直达「设置 → 云同步」；未配置云同步时不渲染，保持顶栏零干扰。
func (s *State) dashboardSyncStatusPill(c *ui.Context) {
	if s.diaryUI == nil {
		return
	}
	st := s.diaryUI.SyncSummary()
	if !st.Configured {
		return
	}

	syncing := st.Syncing || s.remoteSyncing
	var latest *time.Time
	if st.LastSyncedAt != nil {
		t := *st.LastSyncedAt
		latest = &t
	}
	if !s.lastRemoteSyncAt.IsZero() && (latest == nil || s.lastRemoteSyncAt.After(*latest)) {
		t := s.lastRemoteSyncAt
		latest = &t
	}

	dot := presentation.ColorTextFaint
	text := "已连云同步"
	mono := false
	switch {
	case !st.LoggedIn:
		dot = presentation.ColorWarning
		text = "未登录云同步"
	case syncing:
		dot = presentation.ColorBrand
		text = "同步中…"
	case st.ConflictCount > 0:
		dot = presentation.ColorWarning
		text = fmt.Sprintf("同步冲突 %d", st.ConflictCount)
	case st.HasError:
		dot = presentation.ColorWarning
		text = "同步异常"
	case st.PendingCount > 0:
		dot = presentation.ColorBrand
		text = fmt.Sprintf("待同步 %d", st.PendingCount)
	case latest != nil:
		dot = presentation.ColorSuccess
		text = "已同步 " + latest.Local().Format("15:04")
		mono = true
	}

	btn := ui.ButtonBase(c).
		Label(text).
		Tooltip("打开云同步设置").
		Cursor(ui.CursorPointer).
		Height(float32(26)).
		Padding(0, float32(8)).
		Radius(float32(6)).
		AlignItems(ui.Center).
		Gap(float32(6)).
		Shrink(0)
	if btn.Pressed() {
		btn.Background(presentation.ColorActive)
	} else if btn.Hovered() {
		btn.Background(presentation.ColorHover)
	}
	btn.Children(func() {
		presentation.InstrumentDot(c, dot)
		label := ui.Text(c, text).
			FontSize(float32(11)).
			TextColor(presentation.ColorTextMuted).
			SingleLine()
		if mono {
			label.Font(presentation.MonoFontFamily)
		}
	})
	if btn.Clicked() {
		s.openCloudSyncSettings()
	}
}

func dashboardMonoDateParts(now time.Time) (string, string) {
	weekdays := [...]string{"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"}
	return fmt.Sprintf("%04d.%02d.%02d", now.Year(), now.Month(), now.Day()), weekdays[now.Weekday()]
}

func (s *State) dashboardBentoGrid(c *ui.Context, available []string, items []preferences.DashboardItem) {
	if !s.dashboardEditing && s.dashboardResizingID != "" {
		s.clearDashboardResize()
	}

	canvasW := s.dashboardGridWidth
	if canvasW < 320 {
		canvasW = bentoDefaultWidth
	}
	cellW := (canvasW - float32(bentoCols-1)*bentoGap) / float32(bentoCols)

	rows := preferences.DashboardTotalRows(items)
	if s.dashboardEditing && s.dashboardResizingID != "" {
		for _, item := range items {
			if item.ID == s.dashboardResizingID {
				_, targetRows := snapDashboardResize(item, s.dashboardResizeAxis, s.dashboardResizeAccumDX, s.dashboardResizeAccumDY, cellW)
				if end := item.Row + targetRows; end > rows {
					rows = end
				}
				break
			}
		}
	}
	gridRows := rows
	if s.dashboardEditing {
		gridRows = rows + 2
		if gridRows < 8 {
			gridRows = 8
		}
	}
	if gridRows <= 0 {
		gridRows = 1
	}

	canvasH := float32(gridRows)*bentoCellHeight + float32(gridRows-1)*bentoGap

	c.Key("dashboard-bento-grid")
	grid := ui.Box(c).FillWidth().Height(canvasH)
	if bounds := grid.Bounds(); bounds.W > 320 {
		s.dashboardGridWidth = bounds.W
	}

	anyDragging := false
	grid.Children(func() {
		// 编辑态底层画出 12 列工程网格槽位与行·列坐标标尺。
		if s.dashboardEditing {
			for r := 0; r < gridRows; r++ {
				for col := 0; col < bentoCols; col++ {
					x, y, _, _ := bentoRect(col, r, 1, 1, cellW)
					ui.Box(c).
						Absolute().Left(x).Top(y).Size(cellW, bentoCellHeight).
						Radius(presentation.RadiusPanel).
						Background(presentation.ColorMuted.Alpha(0.55)).
						Border(1, presentation.ColorBorder).
						Padding(float32(4), float32(6)).
						Children(func() {
							ui.Text(c, fmt.Sprintf("%d,%d", r+1, col+1)).
								FontSize(float32(8.5)).
								Font(presentation.MonoFontFamily).
								TextColor(presentation.ColorTextFaint.Alpha(0.75)).
								SingleLine()
						})
				}
			}
		}

		var resizePreviewItem *preferences.DashboardItem
		var resizeTargetCol, resizeTargetRow int

		for idx, item := range items {
			x, y, w, h := bentoRect(item.Col, item.Row, item.ColSpan, item.RowSpan, cellW)
			if s.dashboardEditing {
				isResizing := s.dashboardResizingID == item.ID
				displayCols, displayRows := item.ColSpan, item.RowSpan
				if isResizing {
					displayCols, displayRows = snapDashboardResize(item, s.dashboardResizeAxis, s.dashboardResizeAccumDX, s.dashboardResizeAccumDY, cellW)
					it := item
					resizePreviewItem = &it
					resizeTargetCol, resizeTargetRow = displayCols, displayRows
				}
				if s.dashboardEditCard(c, item, available, x, y, w, h, isResizing) {
					anyDragging = true
					s.dashboardDraggingID = item.ID
				}
				// 仅在未移动卡片时绘制独立覆盖层的右/下/右下自由缩放把手，避免与移动拖拽冲突。
				if s.dashboardDraggingID == "" {
					s.dashboardResizeHandles(c, item, available, x, y, w, h, cellW)
				}
			} else {
				s.dashboardNormalCard(c, item, idx, x, y, w, h)
			}
		}

		// 自由缩放进行中：绘制目标吸附网格的信号橙预览框与实时行×列尺寸标尺。
		if s.dashboardEditing && resizePreviewItem != nil {
			px, py, pw, ph := bentoRect(resizePreviewItem.Col, resizePreviewItem.Row, resizeTargetCol, resizeTargetRow, cellW)
			ui.Box(c).
				Absolute().Left(px).Top(py).Size(pw, ph).
				PassThrough().
				Radius(presentation.RadiusPanel).
				Background(presentation.ColorBrandTintStrong).
				Border(2, presentation.ColorBrand).
				Padding(float32(8), float32(10)).
				AlignItems(ui.End).
				Justify(ui.End).
				Children(func() {
					ui.Box(c).
						Padding(float32(2), float32(7)).
						Radius(presentation.RadiusField).
						Background(presentation.ColorBrand).
						Children(func() {
							ui.Text(c, fmt.Sprintf("%d×%d", resizeTargetRow, resizeTargetCol)).
								FontSize(float32(11)).
								Font(presentation.MonoFontFamily).
								FontWeight(700).
								TextColor(presentation.ColorOnBrand).
								SingleLine()
						})
				})
		}

		// 移动拖拽进行中（含松手首帧）：在最上层覆盖全网格吸附接收层，
		// 即使悬停在已有卡片上方也能精确吸附到任意单元并触发碰撞推挤。
		if s.dashboardEditing && s.dashboardDraggingID != "" {
			snapCol, snapRow := -1, -1
			snapID := s.dashboardDraggingID
			droppedID := ""
			dropCol, dropRow := 0, 0

			for r := 0; r < gridRows; r++ {
				for col := 0; col < bentoCols; col++ {
					c.Key(fmt.Sprintf("bento-drop-%d-%d", col, rowKey(r)))
					x, y, _, _ := bentoRect(col, r, 1, 1, cellW)
					slot := ui.Box(c).Absolute().Left(x).Top(y).Size(cellW, bentoCellHeight)
					if dragged, over := ui.DragOver[dashboardCardDrag](slot); over {
						snapCol, snapRow = col, r
						snapID = dragged.ID
					}
					if dragged, dropped := ui.Drop[dashboardCardDrag](slot); dropped {
						droppedID = dragged.ID
						dropCol, dropRow = col, r
					}
				}
			}

			if snapCol >= 0 && snapRow >= 0 {
				if draggedItem, ok := s.dashboardLayout.Item(snapID); ok {
					clampedCol := preferences.ClampTargetCol(snapCol, draggedItem.ColSpan)
					px, py, pw, ph := bentoRect(clampedCol, snapRow, draggedItem.ColSpan, draggedItem.RowSpan, cellW)
					ui.Box(c).
						Absolute().Left(px).Top(py).Size(pw, ph).
						PassThrough().
						Radius(presentation.RadiusPanel).
						Background(presentation.ColorBrandTintStrong).
						Border(2, presentation.ColorBrand)
				}
			}

			if droppedID != "" {
				s.dashboardDraggingID = ""
				id, col, row := droppedID, dropCol, dropRow
				s.featureHost().OnMain(func() {
					s.placeDashboardCard(id, col, row, available)
				})
			} else if !anyDragging {
				s.dashboardDraggingID = ""
			}
		}
	})
}

func rowKey(r int) int { return r }

func dashboardToolIcon(c *ui.Context, key string, mark *ui.SVG, label string) bool {
	c.Key("dash-tool-" + key)
	btn := presentation.ControlElevation(ui.ButtonBase(c).
		Label(label).
		Tooltip(label).
		Size(float32(28), float32(28)).
		Radius(presentation.RadiusField).
		Background(presentation.ColorSurface).
		Border(1, presentation.ColorBorder).
		Transition(presentation.HoverTransition).
		Focusable().
		Center().
		Cursor(ui.CursorPointer))
	ink := presentation.ColorTextMuted
	switch {
	case btn.Pressed():
		btn = btn.Background(presentation.ColorActive)
		ink = presentation.ColorText
	case btn.Hovered() || btn.Focused():
		btn = btn.Background(presentation.ColorHover)
		ink = presentation.ColorText
	}
	btn = presentation.ApplyPressFeedback(btn)
	btn.Children(func() {
		if mark != nil {
			motion := presentation.IconMotionPop
			if key == "refresh" {
				motion = presentation.IconMotionSpin
			}
			presentation.AnimatedIcon(c, mark, float32(14), ink, btn.Hovered() || btn.Focused(), motion)
		}
	})
	return btn.Clicked()
}

func dashboardCompactAction(c *ui.Context, key, label string, primary bool) bool {
	c.Key("dash-act-" + key)
	btn := ui.ButtonBase(c).
		Label(label).
		Height(float32(28)).
		Padding(0, float32(10)).
		Radius(presentation.RadiusField).
		Transition(presentation.HoverTransition).
		Focusable().
		Center().
		Cursor(ui.CursorPointer)
	ink := presentation.ColorTextMuted
	if primary {
		btn = presentation.PrimaryElevation(btn)
		ink = presentation.ColorOnKeyPrimary
		switch {
		case btn.Pressed():
			btn = btn.Background(presentation.ColorKeyPrimaryPressed)
		case btn.Hovered() || btn.Focused():
			btn = btn.Background(presentation.ColorKeyPrimaryHover)
		default:
			btn = btn.Background(presentation.ColorKeyPrimary)
		}
	} else {
		btn = presentation.ControlElevation(btn.Background(presentation.ColorSurface).Border(1, presentation.ColorBorder))
		ink = presentation.ColorText
		switch {
		case btn.Pressed():
			btn = btn.Background(presentation.ColorActive)
		case btn.Hovered() || btn.Focused():
			btn = btn.Background(presentation.ColorHover)
		}
	}
	btn = presentation.ApplyPressFeedback(btn)
	btn.Children(func() {
		ui.Text(c, label).FontSize(presentation.SizeSmall).FontWeight(500).TextColor(ink).SingleLine()
	})
	return btn.Clicked()
}

func bentoRect(col, row, colSpan, rowSpan int, cellW float32) (x, y, w, h float32) {
	x = float32(col) * (cellW + bentoGap)
	y = float32(row) * (bentoCellHeight + bentoGap)
	w = float32(colSpan)*cellW + float32(colSpan-1)*bentoGap
	h = float32(rowSpan)*bentoCellHeight + float32(rowSpan-1)*bentoGap
	return x, y, w, h
}

func (s *State) dashboardCardScrollState(id string) *dashboardCardScroll {
	if s.dashboardScrolls == nil {
		s.dashboardScrolls = make(map[string]*dashboardCardScroll)
	}
	st, ok := s.dashboardScrolls[id]
	if !ok {
		st = &dashboardCardScroll{}
		s.dashboardScrolls[id] = st
	}
	return st
}

// dashboardClipboardLimit 按卡片实际像素高度计算可完整容纳的剪贴板条目数，避免截断最后一行。
func dashboardClipboardLimit(cardHeight float32) int {
	if cardHeight <= 0 {
		return bentoClipFallback
	}
	// 卡片上下边框 2 + 外内边距 26（14+12）+ 标题行与间距 30 = 58px；单行高 30px + 行距 2px。
	const (
		overhead = float32(58)
		rowH     = float32(30)
		rowGap   = float32(2)
	)
	avail := cardHeight - overhead
	if avail < rowH {
		return 1
	}
	return int((avail + rowGap) / (rowH + rowGap))
}

// applyLockedScroll 将滚轮 / 触控板纵向滚动严格锁在当前可滚动区域内，
// 即使触顶或触底也消费事件，避免链式滚动波及外层看板页面。
func applyLockedScroll(scroll *dashboardCardScroll, dy float32, precise bool) bool {
	if scroll == nil || dy == 0 || scroll.state.MaxY <= 0 {
		return false
	}
	base := scroll.state.Y
	if scroll.state.Scrolling() {
		base = scroll.targetY
	}
	next := base + dy
	if next < 0 {
		next = 0
	}
	if next > scroll.state.MaxY {
		next = scroll.state.MaxY
	}
	scroll.targetY = next
	if precise {
		scroll.state.ScrollTo(0, next, ui.Animation{})
	} else {
		scroll.state.ScrollTo(0, next, ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut})
	}
	return true
}

func attachLockedScroll(el ui.Element, scroll *dashboardCardScroll) {
	el.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputScroll {
			return false
		}
		if ev.Mods&(ui.Shift|ui.Ctrl) != 0 {
			return false
		}
		return applyLockedScroll(scroll, ev.DY, ev.Precise)
	})
}

func renderScrollFadeMasks(c *ui.Context, scrollState *ui.ScrollState, topRadius, bottomRadius float32) {
	// 当上方仍有可回滚内容时在顶部叠一层 36px 渐变蒙层；回到顶部后自动消失。
	// 蒙层贴合卡片内圆角，避免溢出圆角外。
	if scrollState.MaxY > 2 && scrollState.Y > 2 {
		ui.Box(c).
			Absolute().Left(0).Right(0).Top(0).Height(float32(36)).
			Radius(topRadius, topRadius, 0, 0).
			PassThrough().
			LinearGradient(ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: presentation.ColorSurface, At: 0},
					{Color: presentation.ColorSurface, At: 0.12},
					{Color: presentation.ColorSurface.Alpha(0.75), At: 0.45},
					{Color: presentation.ColorSurface.Alpha(0), At: 1},
				},
			})
	}
	// 当下方仍有可滚内容时在底部叠一层 36px 渐变蒙层，柔化裁切边缘并提示可继续滚动；滚到底部后自动消失。
	if scrollState.MaxY > 2 && scrollState.Y < scrollState.MaxY-2 {
		ui.Box(c).
			Absolute().Left(0).Right(0).Bottom(0).Height(float32(36)).
			Radius(0, 0, bottomRadius, bottomRadius).
			PassThrough().
			LinearGradient(ui.LinearGradient{
				Angle: 180,
				Stops: []ui.GradientStop{
					{Color: presentation.ColorSurface.Alpha(0), At: 0},
					{Color: presentation.ColorSurface.Alpha(0.75), At: 0.55},
					{Color: presentation.ColorSurface, At: 0.88},
					{Color: presentation.ColorSurface, At: 1},
				},
			})
	}
}

func (s *State) dashboardNormalCard(c *ui.Context, item preferences.DashboardItem, idx int, x, y, w, h float32) {
	c.Key("bento-card-" + item.ID)
	card := presentation.CardSurface(ui.Box(c).
		Absolute().Left(x).Top(y).Size(w, h).
		Background(presentation.ColorSurface).
		Border(1, presentation.ColorBorder).
		Radius(presentation.RadiusPanel).
		Transition(presentation.StaggerCardTransition(idx)).
		Clip())
	if s.isProviderBlock(item.ID) {
		card.Children(func() {
			ui.Column(c).Fill().Padding(float32(14), presentation.Space4).Children(func() {
				s.dashboardCardBody(c, item.ID, w, h)
			})
		})
		return
	}
	if item.ID == preferences.DashboardBlockPlaytime {
		// 游戏时长卡片按实际宽高自适应图表与排行，禁止触发上下滚动或底部渐变裁切。
		card.Children(func() {
			ui.Column(c).
				Fill().
				Padding(float32(12), presentation.SettingRowPadX).
				Children(func() {
					s.dashboardCardBody(c, item.ID, w, h)
				})
		})
		return
	}
	if item.ID == preferences.DashboardBlockTokensCI {
		// Tokens.ci 卡片自带月/年/全部自适应柱图与热力图，不套滚动容器。
		card.Children(func() {
			ui.Column(c).
				Fill().
				Padding(float32(14), presentation.SettingRowPadX).
				Children(func() {
					s.dashboardCardBody(c, item.ID, w, h)
				})
		})
		return
	}
	if item.ID == preferences.DashboardBlockClipboard {
		// 剪贴板卡片通栏展示标题行、1px 细线与自适应行数的扁平条目，不使用滚动容器。
		card.Children(func() {
			ui.Column(c).Fill().Children(func() {
				s.dashboardCardBody(c, item.ID, w, h)
			})
		})
		return
	}
	scroll := s.dashboardCardScrollState(item.ID)
	if hasPinnedHeaderDashboardCard(item.ID) {
		innerRadius := float32(presentation.RadiusPanel - 1)
		// 动画更新与 UP 主卡片固定标题行 + 通栏 1px 细线，下方列表通栏滚动并叠加贴合内圆角的渐变遮罩。
		card.Children(func() {
			ui.Column(c).Fill().Children(func() {
				ui.Box(c).
					FillWidth().
					Shrink(0).
					Padding(float32(10), float32(14)).
					Children(func() {
						s.dashboardCardHeader(c, item.ID)
					})
				presentation.RowDivider(c)
				ui.Box(c).FillWidth().Grow(1).MinHeight(0).Radius(0, 0, innerRadius, innerRadius).Clip().Children(func() {
					scrollBox := ui.Scroll(c).
						Fill().
						TrackScroll(&scroll.state).
						ScrollbarInsets(0, -24, 0, 0)
					attachLockedScroll(scrollBox, scroll)
					scrollBox.Children(func() {
						ui.Column(c).
							FillWidth().
							Children(func() {
								s.dashboardCardList(c, item.ID)
							})
					})
					renderScrollFadeMasks(c, &scroll.state, 0, innerRadius)
				})
			})
		})
		return
	}
	card.Children(func() {
		innerRadius := float32(presentation.RadiusPanel - 1)
		scrollBox := ui.Scroll(c).
			Fill().
			TrackScroll(&scroll.state).
			ScrollbarInsets(0, -24, 0, 0)
		attachLockedScroll(scrollBox, scroll)
		scrollBox.Children(func() {
			ui.Column(c).
				FillWidth().
				Padding(float32(14), presentation.SettingRowPadX, float32(18), presentation.SettingRowPadX).
				Gap(presentation.FieldGap).
				Children(func() {
					s.dashboardCardBody(c, item.ID, w, h)
				})
		})
		renderScrollFadeMasks(c, &scroll.state, innerRadius, innerRadius)
	})
}

func hasPinnedHeaderDashboardCard(id string) bool {
	return id == preferences.DashboardBlockAnime ||
		id == preferences.DashboardBlockBilibili
}

func (s *State) clearDashboardResize() {
	s.dashboardResizingID = ""
	s.dashboardResizeAxis = resizeAxisNone
	s.dashboardResizeAccumDX = 0
	s.dashboardResizeAccumDY = 0
	s.dashboardResizeStartCol = 0
	s.dashboardResizeStartRow = 0
}

// snapDashboardResize 根据自由拖拽累计位移计算吸附后的目标 (colSpan, rowSpan)，
// 严格遵守模块最小/最大尺寸以及 12 列右边界。
func snapDashboardResize(item preferences.DashboardItem, axis uint8, dx, dy, cellW float32) (int, int) {
	b := preferences.DashboardBounds(item.ID)
	colSpan := item.ColSpan
	rowSpan := item.RowSpan

	if (axis == resizeAxisE || axis == resizeAxisSE) && cellW > 0 {
		stepX := cellW + bentoGap
		deltaCols := int(math.Round(float64(dx / stepX)))
		colSpan = item.ColSpan + deltaCols
		maxCol := b.MaxColSpan
		if rem := bentoCols - item.Col; rem < maxCol {
			maxCol = rem
		}
		if colSpan < b.MinColSpan {
			colSpan = b.MinColSpan
		}
		if colSpan > maxCol {
			colSpan = maxCol
		}
	}
	if axis == resizeAxisS || axis == resizeAxisSE {
		stepY := bentoCellHeight + bentoGap
		deltaRows := int(math.Round(float64(dy / stepY)))
		rowSpan = item.RowSpan + deltaRows
		if rowSpan < b.MinRowSpan {
			rowSpan = b.MinRowSpan
		}
		if rowSpan > b.MaxRowSpan {
			rowSpan = b.MaxRowSpan
		}
	}
	return colSpan, rowSpan
}

func (s *State) dashboardEditCard(c *ui.Context, item preferences.DashboardItem, available []string, x, y, w, h float32, resizing bool) bool {
	c.Key("bento-edit-" + item.ID)
	borderColor := presentation.ColorBorder
	borderW := float32(1.5)
	if resizing {
		borderColor = presentation.ColorBrand
	}
	card := presentation.CardSurface(ui.Column(c).
		Absolute().Left(x).Top(y).Size(w, h).
		Background(presentation.ColorSurface).
		Border(borderW, borderColor).
		Radius(presentation.RadiusPanel).
		Padding(presentation.Space3, float32(14)).
		Gap(presentation.Space2).
		Cursor(ui.CursorGrab).
		Clip().
		Drag(dashboardCardDrag{ID: item.ID}))
	dragging := card.Dragging()
	if dragging {
		card = card.Opacity(0.35)
	} else if resizing {
		card = card.Opacity(0.65)
	}
	sizeLabel := fmt.Sprintf("%d×%d", item.RowSpan, item.ColSpan)
	card.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.Space2).Children(func() {
			if s.gripMark != nil {
				ui.Icon(c, s.gripMark).Size(float32(16), float32(16)).Shrink(0).TextColor(presentation.ColorTextMuted)
			}
			ui.Text(c, s.dashboardBlockTitle(item.ID)).
				FontSize(presentation.SizeSection).
				FontWeight(600).
				TextColor(presentation.ColorText).
				SingleLine().
				Grow(1).
				MinWidth(0)
			if s.eyeOffMark != nil {
				presentation.CardIconButton(c, s.eyeOffMark, "隐藏模块").OnClick(func() {
					s.setDashboardCardVisible(item.ID, false, available)
				})
			}
		})

		ui.Spacer(c)

		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Box(c).
				Padding(float32(2), float32(7)).
				Radius(presentation.RadiusField).
				Background(presentation.ColorMuted).
				Children(func() {
					ui.Text(c, sizeLabel).
						FontSize(float32(10.5)).
						Font(presentation.MonoFontFamily).
						FontWeight(600).
						TextColor(presentation.ColorTextMuted).
						SingleLine()
				})
			ui.Spacer(c)
			// 右下角硬件缩放三点阵标识（提示可直接拖拽边缘或角点自由调整宽高）。
			ui.Box(c).Size(float32(12), float32(12)).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
				ink := presentation.ColorTextFaint.Alpha(0.85)
				if resizing {
					ink = presentation.ColorBrand
				}
				const dot = float32(2)
				p.Fill(ui.Rect{X: r.X + r.W - dot, Y: r.Y + r.H - dot, W: dot, H: dot}, ink, 1)
				p.Fill(ui.Rect{X: r.X + r.W - dot - 4, Y: r.Y + r.H - dot, W: dot, H: dot}, ink, 1)
				p.Fill(ui.Rect{X: r.X + r.W - dot, Y: r.Y + r.H - dot - 4, W: dot, H: dot}, ink, 1)
				p.Fill(ui.Rect{X: r.X + r.W - dot - 8, Y: r.Y + r.H - dot, W: dot, H: dot}, ink.Alpha(0.55), 1)
				p.Fill(ui.Rect{X: r.X + r.W - dot - 4, Y: r.Y + r.H - dot - 4, W: dot, H: dot}, ink.Alpha(0.55), 1)
				p.Fill(ui.Rect{X: r.X + r.W - dot, Y: r.Y + r.H - dot - 8, W: dot, H: dot}, ink.Alpha(0.55), 1)
			})
		})
	})
	return dragging
}

// dashboardResizeHandles 在编辑态卡片的右边缘、下边缘与右下角叠加自由缩放拖拽把手。
// 作为独立兄弟节点落在网格层中，避免与卡片本体的位置移动拖拽冲突。
func (s *State) dashboardResizeHandles(c *ui.Context, item preferences.DashboardItem, available []string, x, y, w, h, cellW float32) {
	const (
		edgeThickness = float32(10)
		cornerSize    = float32(20)
		headerGuard   = float32(36)
	)
	handleDrag := func(el ui.Element, axis uint8) {
		if dx, dy, ok := el.Dragged(); ok {
			if s.dashboardResizingID != item.ID || s.dashboardResizeAxis != axis {
				s.dashboardResizingID = item.ID
				s.dashboardResizeAxis = axis
				s.dashboardResizeAccumDX = 0
				s.dashboardResizeAccumDY = 0
				s.dashboardResizeStartCol = item.ColSpan
				s.dashboardResizeStartRow = item.RowSpan
			}
			s.dashboardResizeAccumDX += dx
			s.dashboardResizeAccumDY += dy
		}
		if _, _, ended := el.DragEnded(); ended && s.dashboardResizingID == item.ID && s.dashboardResizeAxis == axis {
			targetCol, targetRow := snapDashboardResize(item, axis, s.dashboardResizeAccumDX, s.dashboardResizeAccumDY, cellW)
			id := item.ID
			s.clearDashboardResize()
			s.featureHost().OnMain(func() {
				s.resizeDashboardCard(id, targetCol, targetRow, available)
			})
		}
	}

	// 1. 右边缘：自由拖拽调整宽度。
	if edgeH := h - headerGuard - cornerSize; edgeH > 8 {
		c.Key("bento-resize-e-" + item.ID)
		eHandle := ui.Box(c).
			Absolute().Left(x+w-edgeThickness/2).Top(y+headerGuard).Size(edgeThickness, edgeH).
			Cursor(ui.CursorResizeEW)
		if eHandle.Hovered() || (s.dashboardResizingID == item.ID && s.dashboardResizeAxis == resizeAxisE) {
			eHandle.Children(func() {
				ui.Box(c).Absolute().Left(edgeThickness/2-1.5).Top(4).Size(3, edgeH-8).Radius(2).Background(presentation.ColorBrand.Alpha(0.75))
			})
		}
		handleDrag(eHandle, resizeAxisE)
	}

	// 2. 下边缘：自由拖拽调整高度。
	if edgeW := w - cornerSize - 12; edgeW > 12 {
		c.Key("bento-resize-s-" + item.ID)
		sHandle := ui.Box(c).
			Absolute().Left(x+12).Top(y+h-edgeThickness/2).Size(edgeW, edgeThickness).
			Cursor(ui.CursorResizeNS)
		if sHandle.Hovered() || (s.dashboardResizingID == item.ID && s.dashboardResizeAxis == resizeAxisS) {
			sHandle.Children(func() {
				ui.Box(c).Absolute().Left(4).Top(edgeThickness/2-1.5).Size(edgeW-8, 3).Radius(2).Background(presentation.ColorBrand.Alpha(0.75))
			})
		}
		handleDrag(sHandle, resizeAxisS)
	}

	// 3. 右下角：自由拖拽同时调整宽度与高度。
	c.Key("bento-resize-se-" + item.ID)
	seHandle := ui.Box(c).
		Absolute().Left(x+w-cornerSize+2).Top(y+h-cornerSize+2).Size(cornerSize, cornerSize).
		Cursor(ui.CursorResizeNWSE)
	handleDrag(seHandle, resizeAxisSE)
}

func (s *State) dashboardHiddenBar(c *ui.Context, available []string, hidden []string) {
	ui.Box(c).Key("dashboard-hidden-bar").FillWidth().Transition(presentation.RevealTransition()).Children(func() {
		presentation.SurfaceCard(c, func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
				ui.Text(c, "已隐藏").
					FontSize(presentation.SizeSmall).
					FontWeight(500).
					TextColor(presentation.ColorTextMuted).
					SingleLine()
				for _, id := range hidden {
					blockID := id
					c.Key("bento-restore-" + blockID)
					if presentation.DesignButton(c, "+ "+s.dashboardBlockTitle(blockID), presentation.ButtonSecondary).Clicked() {
						s.setDashboardCardVisible(blockID, true, available)
					}
				}
			})
		})
	})
}

func (s *State) dashboardCardHeader(c *ui.Context, id string) {
	switch id {
	case preferences.DashboardBlockAnime:
		s.animeUI.ContentHeader(c, s.readingDesign(s.tvMark))
	case preferences.DashboardBlockBilibili:
		s.bilibiliUI.ContentHeader(c, s.readingDesign(s.bilibiliMark))
	}
}

func (s *State) dashboardCardList(c *ui.Context, id string) {
	switch id {
	case preferences.DashboardBlockAnime:
		s.animeUI.ContentList(c, s.readingDesign(s.tvMark), true)
	case preferences.DashboardBlockBilibili:
		s.bilibiliUI.ContentList(c, s.readingDesign(s.bilibiliMark))
	}
}

func (s *State) dashboardCardBody(c *ui.Context, id string, cardWidth, cardHeight float32) {
	if s.isProviderBlock(id) {
		if panelID, ok := s.quickPanelID(id); ok {
			s.panelUI.ContentSized(c, panelID, s.dark, cardHeight)
		}
		return
	}
	switch id {
	case preferences.DashboardBlockTokensCI:
		if s.tokensciUI != nil {
			s.tokensciUI.DashboardView(c, s.tokensciMark, cardWidth, cardHeight)
		}
	case preferences.DashboardBlockClipboard:
		if s.clipboardUI != nil {
			s.clipboardUI.DashboardContent(c, s.clipboardDesign(), dashboardClipboardLimit(cardHeight), func() {
				s.openMainPage(presentation.PageTools)
			})
		}
	case preferences.DashboardBlockPlaytime:
		if s.playtimePanel != nil && s.playtime != nil {
			s.playtimePanel.DrawDashboard(c, s.playtime, cardWidth, cardHeight)
		}
	case preferences.DashboardBlockAnime:
		s.animeUI.Content(c, s.readingDesign(s.tvMark), true)
	case preferences.DashboardBlockBilibili:
		s.bilibiliUI.Content(c, s.readingDesign(s.bilibiliMark))
	}
}

func (s *State) availableDashboardBlocks() []string {
	var available []string
	if s.panelService != nil {
		for _, p := range s.panelService.List() {
			if s.panelService.IsRemoteOnly(p.ID) && !s.panelService.View(p.ID).HasSnapshot {
				continue
			}
			available = append(available, p.ProviderID)
		}
	}
	if s.clipboard != nil {
		available = append(available, preferences.DashboardBlockClipboard)
	}
	if s.tokensciService != nil && s.tokensciService.Enabled() && s.tokensciService.Username() != "" && s.tokensciUI != nil {
		available = append(available, preferences.DashboardBlockTokensCI)
	}
	if s.animeService != nil && s.animeService.Enabled() && s.animeService.Username() != "" {
		available = append(available, preferences.DashboardBlockAnime)
	}
	if s.bilibiliService != nil && s.bilibiliService.Enabled() && len(s.bilibiliService.UIDs()) > 0 {
		available = append(available, preferences.DashboardBlockBilibili)
	}
	if s.playtime != nil && s.playtime.Available() && s.playtimePanel != nil {
		available = append(available, preferences.DashboardBlockPlaytime)
	}
	return available
}

func (s *State) dashboardBlockTitle(id string) string {
	if s.panelUI != nil {
		if meta, ok := s.panelUI.ProviderMeta(id); ok && meta.DisplayTitle != "" {
			return meta.DisplayTitle
		}
	}
	switch id {
	case preferences.DashboardBlockTokensCI:
		return "Tokens 用量"
	case preferences.DashboardBlockClipboard:
		return "剪贴板"
	case preferences.DashboardBlockAnime:
		return "动画更新"
	case preferences.DashboardBlockBilibili:
		return "B站 UP 监听"
	case preferences.DashboardBlockPlaytime:
		return "游戏时长"
	default:
		return id
	}
}

func (s *State) placeDashboardCard(id string, col, row int, available []string) {
	s.dashboardStatus = ""
	s.dashboardLayout.Place(id, col, row, available)
	s.saveDashboardLayout()
}

func (s *State) resizeDashboardCard(id string, colSpan, rowSpan int, available []string) {
	s.dashboardStatus = ""
	s.dashboardLayout.Resize(id, colSpan, rowSpan, available)
	s.saveDashboardLayout()
}

func (s *State) setDashboardCardVisible(id string, visible bool, available []string) {
	s.dashboardStatus = ""
	s.dashboardLayout.SetVisible(id, visible, available)
	s.saveDashboardLayout()
}

func (s *State) resetDashboardLayout() {
	s.dashboardStatus = ""
	s.dashboardLayout.Reset()
	s.saveDashboardLayout()
}

func (s *State) saveDashboardLayout() {
	if err := s.dashboardLayout.Save(context.Background(), s.dashboardLayoutStore); err != nil {
		s.dashboardStatus = "看板布局没能写进设置文件：" + presentation.FriendlyError(err) + "（本次运行内已生效）"
	}
	s.Refresh()
}

type toolsTabKind uint8

const (
	toolsTabClipboard toolsTabKind = iota
	toolsTabTranslation
	toolsTabQR
)

type toolsTabItem struct {
	kind  toolsTabKind
	label string
}

func (s *State) availableToolsTabs() []toolsTabItem {
	tabs := make([]toolsTabItem, 0, 3)
	if s.clipboard != nil {
		tabs = append(tabs, toolsTabItem{kind: toolsTabClipboard, label: "剪贴板历史"})
	}
	if s.translationUI != nil && s.translationUI.HasTranslationHistory() {
		tabs = append(tabs, toolsTabItem{kind: toolsTabTranslation, label: "翻译历史"})
	}
	if s.translationUI != nil && s.translationUI.HasQRHistory() {
		tabs = append(tabs, toolsTabItem{kind: toolsTabQR, label: "二维码记录"})
	}
	return tabs
}

func (s *State) activeToolsTab(tabs []toolsTabItem) toolsTabKind {
	for _, tab := range tabs {
		if tab.kind == s.toolsTab {
			return tab.kind
		}
	}
	return tabs[0].kind
}

func (s *State) selectToolsTab(kind toolsTabKind) {
	if s.toolsTab == kind {
		return
	}
	if int(kind) < int(s.toolsTab) {
		s.toolsTabDir = -1
	} else {
		s.toolsTabDir = 1
	}
	s.toolsTab = kind
	switch kind {
	case toolsTabTranslation:
		if s.translationUI != nil {
			s.translationUI.ReloadTranslationHistory()
		}
	case toolsTabQR:
		if s.translationUI != nil {
			s.translationUI.ReloadQRHistory()
		}
	}
	s.Refresh()
}

// toolsPageView 是主窗口「工具」页：采用极简底线标签栏与画布一体化衔接（不画按钮式色块），
// 承载剪贴板历史、翻译历史与二维码识别记录。
func (s *State) toolsPageView(c *ui.Context) {
	tabs := s.availableToolsTabs()
	if len(tabs) == 0 {
		presentation.PageShell(c, 720, func() {
			presentation.EmptyState(c, "工具暂不可用", "", nil)
		})
		return
	}
	active := s.activeToolsTab(tabs)
	ui.Column(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		rightPad := float32(presentation.PageEdge)
		if s.usesCustomTitleBar() {
			rightPad = 14
		}
		hdr := ui.Row(c).
			FillWidth().
			Height(float32(48)).
			Shrink(0).
			Background(presentation.ColorSidebar).
			BorderWidth(0, 0, 1, 0).
			BorderColor(presentation.ColorBorder).
			Padding(0, rightPad, 0, presentation.PageEdge).
			AlignItems(ui.Center).
			Gap(float32(14))
		if s.usesCustomTitleBar() {
			hdr.DragWindow()
		}
		hdr.Children(func() {
			presentation.IndexTag(c, "04")
			ui.Text(c, "工具").
				FontSize(float32(15)).
				FontWeight(600).
				TextColor(presentation.ColorText).
				SingleLine().
				Shrink(0)
			ui.Row(c).FillHeight().AlignItems(ui.Stretch).Gap(float32(4)).Children(func() {
				for _, tab := range tabs {
					s.toolsTabButton(c, tab, tab.kind == active)
				}
			})
			ui.Spacer(c)
			s.windowCaptionControls(c, false)
		})
		ui.Box(c).FillWidth().Grow(1).Clip().Children(func() {
			ui.Column(c).
				Key(fmt.Sprintf("tools-tab-pane-%d", active)).
				Fill().
				Transition(presentation.DirectionalPageTransition(s.toolsTabDir, false)).
				Children(func() {
					switch active {
					case toolsTabTranslation:
						s.translationUI.TranslationHistoryView(c)
					case toolsTabQR:
						s.translationUI.QRHistoryView(c)
					default:
						s.clipboardUI.PageView(c, s.clipboardDesign())
					}
				})
		})
	})
}

type toolsTabIndicatorMatch struct{}

func (s *State) toolsTabButton(c *ui.Context, tab toolsTabItem, active bool) {
	c.Key("tools-tab-" + tab.label)
	btn := ui.ButtonBase(c).Label(tab.label).FillHeight().Background(ui.Transparent).Transition(presentation.HoverTransition).Cursor(ui.CursorPointer)
	ink := presentation.ColorTextMuted
	weight := 500
	if active {
		ink = presentation.ColorText
		weight = 600
	} else if btn.Hovered() || btn.Focused() {
		ink = presentation.ColorText
	}
	btn = presentation.ApplyPressFeedback(btn)
	btn.Children(func() {
		ui.Column(c).FillHeight().AlignItems(ui.Stretch).Children(func() {
			ui.Spacer(c)
			ui.Box(c).Padding(0, float32(12)).Center().Children(func() {
				ui.Text(c, tab.label).
					FontSize(float32(13)).
					FontWeight(weight).
					TextColor(ink).
					SingleLine()
			})
			ui.Spacer(c)
			ui.Box(c).FillWidth().Height(float32(2)).Padding(0, float32(10)).Children(func() {
				if active {
					ui.Box(c).
						Key("tools-tab-indicator").
						Fill().
						Radius(float32(2)).
						Background(presentation.ColorBrand).
						Transition(presentation.IndicatorMatchTransition(toolsTabIndicatorMatch{}))
				}
			})
		})
	})
	if btn.Clicked() {
		s.selectToolsTab(tab.kind)
	}
}
