package app

import (
	"boku/internal/presentation"

	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"boku/internal/domain"
	"boku/internal/kit"

	preferencesui "boku/internal/preferences/ui"
)

// 设置窗口只在首次被请求时创建，之后会被真正关闭：
// 托盘应用在无人配置时应不占资源。
const (
	// 页面在目标分区上方保留的空间，与 PageEdge 对齐。
	settingsAnchor = 24
	// 单栏设置页最大内容宽度（扣除两侧 24px Inset 后卡片区正好 640px，与视觉稿 .settings-sheet 对齐）。
	settingsContentMaxWidth = 688
)

type settingsTabKind int

const (
	settingsTabSources settingsTabKind = iota
	settingsTabTranslate
	settingsTabTools
	settingsTabLayout
	settingsTabAbout
)

type settingsTabDef struct {
	kind  settingsTabKind
	label string
}

var settingsTabs = []settingsTabDef{
	{kind: settingsTabSources, label: "数据源"},
	{kind: settingsTabTranslate, label: "翻译"},
	{kind: settingsTabTools, label: "工具与内容"},
	{kind: settingsTabLayout, label: "布局与外观"},
	{kind: settingsTabAbout, label: "关于"},
}

func settingsTabForSection(kind settingsSectionKind) settingsTabKind {
	switch kind {
	case sectionAPIKey, sectionCloudSync, sectionTokensCI, sectionAnime, sectionBilibili:
		return settingsTabSources
	case sectionTranslate, sectionLive:
		return settingsTabTranslate
	case sectionClipboard, sectionDiary, sectionFlash:
		return settingsTabTools
	case sectionQuickLayout, sectionGeneral:
		return settingsTabLayout
	case sectionAbout:
		return settingsTabAbout
	default:
		return settingsTabSources
	}
}

type settingsSectionKind int

const (
	sectionAPIKey settingsSectionKind = iota
	sectionTranslate
	sectionClipboard
	sectionDiary
	sectionFlash
	sectionAnime
	sectionBilibili
	sectionQuickLayout
	sectionGeneral
	sectionAbout
	sectionLive
	sectionCloudSync
	sectionTokensCI
)

// settingsPage 是一个设置分区及其侧栏入口。
// 二者是同一样东西而非两份手工对齐的列表：在此加一个分区，侧栏与页面就会同时出现，
// 入口因此不可能指向不存在的分区。
type settingsPage struct {
	kind  settingsSectionKind
	name  string
	mark  *ui.SVG
	build func(c *ui.Context, head *ui.Handle)
}

func (s *State) settingsPages() []*settingsPage {
	pages := []*settingsPage{
		{kind: sectionAPIKey, name: "API Key", mark: s.keyMark, build: s.credentialUI.ApiKeySection},
		{kind: sectionTranslate, name: "划词翻译", mark: s.translationMark, build: s.translateSection},
	}
	if s.liveUI != nil {
		pages = append(pages, &settingsPage{kind: sectionLive, name: "实时翻译", mark: s.liveMark, build: s.liveSection})
	}
	pages = append(pages, &settingsPage{kind: sectionClipboard, name: "剪贴板", mark: s.clipboardMark, build: s.clipboardSection})
	if s.diaryUI != nil {
		pages = append(pages, &settingsPage{kind: sectionCloudSync, name: "云同步", mark: s.cloudMark, build: s.cloudSyncSection})
		pages = append(pages, &settingsPage{kind: sectionDiary, name: "日记", mark: s.diaryMark, build: s.diarySection})
	}
	if s.flashUI != nil {
		pages = append(pages, &settingsPage{kind: sectionFlash, name: "便签", mark: s.flashMark, build: s.flashSection})
	}
	if s.tokensciUI != nil {
		pages = append(pages, &settingsPage{kind: sectionTokensCI, name: "Tokens", mark: s.tokensciMark, build: s.tokensciSection})
	}
	return append(pages,
		&settingsPage{kind: sectionAnime, name: "动画", mark: s.tvMark, build: s.animeSection},
		&settingsPage{kind: sectionBilibili, name: "B站", mark: s.bilibiliMark, build: s.bilibiliSection},
		&settingsPage{kind: sectionQuickLayout, name: "悬浮窗布局", mark: s.layoutMark, build: s.layoutUI.SettingsView},
		&settingsPage{kind: sectionGeneral, name: "通用", mark: s.settingsMark, build: s.generalSection},
		&settingsPage{kind: sectionAbout, name: "关于", mark: s.infoMark, build: s.aboutSection},
	)
}

func (s *State) bilibiliSection(c *ui.Context, head *ui.Handle) {
	s.bilibiliUI.SettingsView(c, head, s.readingDesign(s.bilibiliMark))
}

func (s *State) animeSection(c *ui.Context, head *ui.Handle) {
	s.animeUI.SettingsView(c, head, s.readingDesign(s.tvMark))
}

func (s *State) tokensciSection(c *ui.Context, head *ui.Handle) {
	if s.tokensciUI != nil {
		s.tokensciUI.SettingsView(c, head, s.tokensciMark)
	}
}

// RefreshAutostart 让偏好设置区向平台重读一次开机自启状态。
func (s *State) RefreshAutostart() {
	if s.preferencesUI != nil {
		s.preferencesUI.RefreshAutostart()
	}
}

// openSettings 在统一主窗口中打开设置页。
func (s *State) openSettings() {
	s.openMainPage(presentation.PageSettings)
}

// settingsPageView 构建桌面双栏设置控制台：
// 左侧 200px 分组目录常驻，右侧左对齐展示当前选中的单个设置分区，告别拥挤顶栏与空旷孤立窄列。
func (s *State) settingsPageView(c *ui.Context) {
	pages := s.settingsPages()
	active := s.resolveSettingsPage(pages)

	ui.Row(c).Fill().Background(presentation.ColorCanvas).Children(func() {
		s.settingsSidebar(c, pages, active.kind)
		ui.Column(c).FillHeight().Grow(1).MinWidth(0).Background(presentation.ColorCanvas).Children(func() {
			if s.usesCustomTitleBar() {
				ui.Row(c).
					FillWidth().
					Height(float32(36)).
					Shrink(0).
					Padding(float32(4), float32(14), 0, float32(16)).
					AlignItems(ui.Center).
					DragWindow().
					Children(func() {
						ui.Spacer(c)
						s.windowCaptionControls(c, false)
					})
			}
			ui.Box(c).FillWidth().Grow(1).Clip().Children(func() {
				body := ui.Scroll(c).
					Key(fmt.Sprintf("settings-pane-%d", active.kind)).
					Fill().
					TrackScroll(&s.settingsScroll).
					Transition(presentation.DirectionalPageTransition(s.settingsSectionDir, true))
				body.Children(func() {
					topPad := float32(18)
					if s.usesCustomTitleBar() {
						topPad = 6
					}
					ui.Column(c).
						FillWidth().
						MaxWidth(float32(760)).
						Padding(topPad, float32(12), float32(36), float32(12)).
						Children(func() {
							var head ui.Handle
							active.build(c, &head)
						})
				})
			})
		})
	})
}

func (s *State) resolveSettingsPage(pages []*settingsPage) *settingsPage {
	for _, p := range pages {
		if p.kind == s.settingsSection {
			return p
		}
	}
	return pages[0]
}

type settingsNavGroup struct {
	label string
	kinds []settingsSectionKind
}

var settingsNavGroups = []settingsNavGroup{
	{label: "数据源", kinds: []settingsSectionKind{sectionAPIKey, sectionCloudSync, sectionTokensCI, sectionAnime, sectionBilibili}},
	{label: "翻译", kinds: []settingsSectionKind{sectionTranslate, sectionLive}},
	{label: "工具", kinds: []settingsSectionKind{sectionClipboard, sectionDiary, sectionFlash}},
	{label: "应用", kinds: []settingsSectionKind{sectionQuickLayout, sectionGeneral, sectionAbout}},
}

func (s *State) settingsSidebar(c *ui.Context, pages []*settingsPage, active settingsSectionKind) {
	byKind := make(map[settingsSectionKind]*settingsPage, len(pages))
	for _, p := range pages {
		byKind[p.kind] = p
	}
	ui.Column(c).
		Width(float32(204)).
		FillHeight().
		Shrink(0).
		Background(presentation.ColorSidebar).
		BorderWidth(0, 1, 0, 0).
		BorderColor(presentation.ColorBorder).
		Children(func() {
			hdr := ui.Row(c).
				FillWidth().
				Height(float32(48)).
				Shrink(0).
				Padding(0, float32(14), 0, float32(16)).
				AlignItems(ui.Center).
				Gap(float32(8))
			if s.usesCustomTitleBar() {
				hdr.DragWindow()
			}
			hdr.Children(func() {
				presentation.IndexTag(c, "05")
				ui.Text(c, "设置").
					FontSize(float32(15)).
					FontWeight(600).
					TextColor(presentation.ColorText).
					SingleLine()
			})
			presentation.RowDivider(c)
			ui.Scroll(c).FillWidth().Grow(1).Children(func() {
				ui.Column(c).FillWidth().Padding(float32(12), float32(10), float32(20), float32(10)).Gap(float32(14)).Children(func() {
					for _, group := range settingsNavGroups {
						var items []*settingsPage
						for _, k := range group.kinds {
							if p, ok := byKind[k]; ok {
								items = append(items, p)
							}
						}
						if len(items) == 0 {
							continue
						}
						ui.Column(c).FillWidth().Gap(float32(3)).Children(func() {
							ui.Text(c, group.label).
								FontSize(float32(10.5)).
								FontWeight(600).
								LetterSpacing(0.4).
								TextColor(presentation.ColorTextFaint).
								Padding(0, float32(10), float32(3), float32(10)).
								SingleLine()
							for _, item := range items {
								if s.settingsNavItem(c, item, item.kind == active) {
									s.selectSettingsSection(item.kind)
								}
							}
						})
					}
				})
			})
		})
}

type settingsNavIndicatorMatch struct{}

func (s *State) settingsNavItem(c *ui.Context, page *settingsPage, selected bool) bool {
	c.Key("settings-nav-" + page.name)
	btn := ui.ButtonBase(c).
		Label(page.name).
		FillWidth().
		Height(float32(32)).
		Padding(0, float32(10)).
		Radius(float32(5)).
		Focusable().
		Role(ui.RoleTab).
		Background(ui.Transparent).
		Transition(presentation.HoverTransition).
		AlignItems(ui.Center).
		Justify(ui.Start).
		Gap(float32(8)).
		Cursor(ui.CursorPointer)
	ink := presentation.ColorTextMuted
	iconInk := presentation.ColorTextFaint
	weight := 500
	switch {
	case selected:
		ink = presentation.ColorText
		iconInk = presentation.ColorBrand
		weight = 600
	case btn.Pressed():
		btn = btn.Background(presentation.ColorActive)
		ink = presentation.ColorText
	case btn.Hovered() || btn.Focused():
		btn = btn.Background(presentation.ColorHover)
		ink = presentation.ColorText
		iconInk = presentation.ColorTextMuted
	}
	btn = presentation.ApplyCardPressFeedback(btn)
	btn.Children(func() {
		if selected {
			presentation.ControlElevation(ui.Row(c).
				Key("settings-nav-active").
				Absolute().Fill().
				Padding(0, float32(10)).
				Radius(float32(5)).
				Background(presentation.ColorSurface).
				Border(1, presentation.ColorBorder).
				AlignItems(ui.Center).
				Justify(ui.Start).
				Gap(float32(8)).
				PassThrough().
				Transition(presentation.IndicatorMatchTransition(settingsNavIndicatorMatch{}))).
				Children(func() {
					if page.mark != nil {
						presentation.AnimatedIcon(c, page.mark, float32(14), iconInk, btn.Hovered() || btn.Focused(), settingsSectionIconMotion(page.kind))
					}
					ui.Text(c, page.name).
						FontSize(float32(13)).
						FontWeight(weight).
						TextColor(ink).
						SingleLine()
				})
			return
		}
		if page.mark != nil {
			presentation.AnimatedIcon(c, page.mark, float32(14), iconInk, btn.Hovered() || btn.Focused(), settingsSectionIconMotion(page.kind))
		}
		ui.Text(c, page.name).
			FontSize(float32(13)).
			FontWeight(weight).
			TextColor(ink).
			SingleLine()
	})
	return btn.Clicked()
}

func settingsSectionIconMotion(kind settingsSectionKind) presentation.IconMotion {
	switch kind {
	case sectionGeneral:
		return presentation.IconMotionGear
	case sectionAPIKey, sectionCloudSync, sectionTranslate, sectionClipboard, sectionDiary, sectionFlash:
		return presentation.IconMotionTilt
	default:
		return presentation.IconMotionPop
	}
}

func (s *State) selectSettingsSection(kind settingsSectionKind) {
	if s.settingsSection == kind {
		return
	}
	if settingsSectionOrder(kind) < settingsSectionOrder(s.settingsSection) {
		s.settingsSectionDir = -1
	} else {
		s.settingsSectionDir = 1
	}
	s.settingsSection = kind
	s.settingsTab = settingsTabForSection(kind)
	if kind == sectionBilibili {
		s.cacheBilibiliAvatars()
	}
	s.settingsReveal = nil
	s.settingsAiming = false
	s.settingsWaitLayout = false
	s.settingsScroll.ScrollTo(0, 0, ui.Animation{})
	s.Refresh()
}

func settingsSectionOrder(kind settingsSectionKind) int {
	order := 0
	for _, group := range settingsNavGroups {
		for _, k := range group.kinds {
			if k == kind {
				return order
			}
			order++
		}
	}
	return order
}

func (s *State) settingsPagesForTab(tab settingsTabKind) []*settingsPage {
	all := s.settingsPages()
	out := make([]*settingsPage, 0, len(all))
	for _, page := range all {
		if settingsTabForSection(page.kind) == tab {
			out = append(out, page)
		}
	}
	return out
}

func (s *State) settingsPageContent(c *ui.Context, body ui.Element) {
	pages := s.settingsPagesForTab(s.settingsTab)
	sections := make([]settingsSectionBox, 0, len(pages))
	for index, page := range pages {
		if index > 0 {
			presentation.BetweenSections(c)
		}
		section := ui.Box(c).FillWidth()
		record := settingsSectionBox{kind: page.kind}
		section.Bind(&record.box)
		build := page.build
		section.Children(func() { build(c, &record.head) })
		sections = append(sections, record)
	}
	s.settingsScrollTo(c, sections, body)
}

// settingsSectionBox 是侧栏读取的一个分区：它是什么，以及它所在盒子与标题所在盒子的
// handle。用 handle 而非 element：element 属于构建它的帧，而侧栏每一帧都要重新读取。
type settingsSectionBox struct {
	kind settingsSectionKind
	box  ui.Handle
	head ui.Handle
}

// settingsScrollTo 把页面送向侧栏请求的分区，并在页面到达前保持该入口为打开状态。
//
// 页面是滑动而非跳转：偏移量作为 ScrollTo 交给滚动容器，由 MyGo 逐帧滑过去。
func (s *State) settingsScrollTo(c *ui.Context, sections []settingsSectionBox, body ui.Element) {
	s.settingsRoom = body.Bounds().H
	s.settingsSection = s.sectionInView(c, sections, body)
	// 处理侧栏自身的请求：分区盒子是它在当前页面位置绘制的位置，把页面向下移动对应距离即把
	// 该分区带到锚点处。MyGo 给元素的是前一帧的盒子，故在点击后的那一帧执行，而非点击当帧。
	if pending := s.settingsReveal; pending != nil {
		// 用户点击的入口在页面移动期间始终是打开的那个：页面在途位置不能说明它要去哪，
		// 点亮途经的分区会被用户看成闪烁。
		s.settingsSection = *pending
		aimed := s.settingsAim(c, *pending, sections, body)
		if aimed && !s.settingsScroll.Scrolling() {
			// 页面给定的滚动停止时即已到达。入口交给随后那一帧的滚动决定——那一帧的
			// 盒子已按页面当前所在布局——使入口与分区永不失配。
			s.settingsReveal, s.settingsAiming, s.settingsAimAt = nil, false, 0
			s.settingsInstant, s.settingsWaitLayout = false, false
		}
	}
}

// settingsAim 把页面指向某分区，或指向紧接着它被点击的分区：第一个仍在移动时再次点击，
// 会从页面当前位置重新定向滚动，因此最后点击的入口胜出。
//
// 分区盒子随其所在页面移动，故目标每确定一次就固定下来，不再每帧重算：每帧重定向会追一个
// 不断逃离滚动的目标。页面无空间把某分区带到锚点（页尾分区永远到不了顶部）时，页面停在末尾，
// 这由容器自己完成。
//
// 盒子是前一帧布局出的偏移处所绘制的位置，而目标是偏移量：两者与页面当前位置相加。
func (s *State) settingsAim(c *ui.Context, kind settingsSectionKind, sections []settingsSectionBox, body ui.Element) bool {
	if s.settingsAiming && s.settingsAimAt == kind {
		return true
	}
	// kind 不是页面索引。实时翻译插在划词翻译之后，闪念又是可选的，所以枚举顺序与侧栏
	// 绘制的列表不是同一个列表。用序号会把实时翻译滚到恰好处于该编号的分区。
	index, ok := settingsSectionIndex(kind, sections)
	if !ok {
		return true
	}
	box := c.Resolve(sections[index].box)
	if box.Bounds().H <= 0 {
		// 刚切入设置页的首帧尚无已布局的分区盒子：保留待定位目标并安排下一帧再定向，
		// 不得提前清空 settingsReveal，否则跨页跳转会永远停在页顶。
		if !s.settingsWaitLayout {
			s.settingsWaitLayout = true
			s.featureHost().OnMain(s.Refresh)
		}
		return false
	}
	s.settingsWaitLayout = false
	s.settingsAiming, s.settingsAimAt = true, kind
	anim := ui.Smooth
	if s.settingsInstant {
		anim = ui.Animation{}
		s.settingsInstant = false
	}
	targetY := settingsTargetY(s.settingsScroll.Y, box.Bounds().Y, body.Bounds().Y)
	s.settingsScroll.ScrollTo(0, targetY, anim)
	// ScrollTo 在 TrackScroll 之后写入 glide，主动请求下一帧让滚动容器立即接管。
	s.featureHost().OnMain(s.Refresh)
	return true
}

func settingsTargetY(scrollY, boxY, viewportY float32) float32 {
	target := scrollY + (boxY - viewportY) - settingsAnchor
	if target < 0 {
		return 0
	}
	return target
}

func settingsSectionIndex(kind settingsSectionKind, sections []settingsSectionBox) (int, bool) {
	for index, section := range sections {
		if section.kind == kind {
			return index, true
		}
	}
	return 0, false
}

// sectionInView 是侧栏标记为打开的分区：标题越过页面中线的最后一个分区。标题进入页面上半部
// 即视为读者在看该分区，故入口在下一个标题越过中线时才切换，而非等它到顶。
//
// 比较在屏幕上进行：盒子是元素绘制的位置，页面中线是页面滚动区域的中间。
//
// 页尾有一处例外：末尾分区永远带不到中线（下方无内容可滚），页面停在末尾时打开它能显示出
// 标题的最后一个分区；没有这条，侧栏底部的入口永远无法被点亮。
func (s *State) sectionInView(c *ui.Context, sections []settingsSectionBox, body ui.Element) settingsSectionKind {
	active := settingsSectionKind(0)
	if len(sections) == 0 {
		return active
	}
	viewport := body.Bounds()
	// 新窗口尚无提交的布局。在有视口可比较标题之前保持当前选择；此处的零滚动范围并不
	// 表示读者到了页面末尾。
	if viewport.H <= 0 {
		return s.settingsSection
	}
	middle := viewport.Y + viewport.H/2
	atEnd := s.settingsScroll.Y >= s.settingsScroll.MaxY-1
	last := len(sections) - 1
	for _, section := range sections {
		// 前一帧未布局的分区没有盒子可读，不能从零得出结论：它不是位于页顶的标题，
		// 而是尚未绘制的标题。
		head := c.Resolve(section.head)
		if head.Bounds().H <= 0 {
			continue
		}
		if head.Bounds().Y > middle {
			break
		}
		active = section.kind
	}
	if atEnd && active != sections[last].kind {
		head := c.Resolve(sections[last].head).Bounds()
		if head.H > 0 && head.Y <= viewport.Y+viewport.H {
			active = sections[last].kind
		}
	}
	return active
}

func (s *State) settingsTopTabs(c *ui.Context) {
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
		Gap(float32(14))
	if s.usesCustomTitleBar() {
		row.DragWindow()
	}
	row.Children(func() {
		presentation.IndexTag(c, "05")
		ui.Text(c, "设置").
			FontSize(float32(15)).
			FontWeight(600).
			TextColor(presentation.ColorText).
			SingleLine().
			Shrink(0)
		ui.Row(c).FillHeight().AlignItems(ui.Stretch).Gap(float32(4)).Children(func() {
			for _, tab := range settingsTabs {
				if s.settingsTabButton(c, tab, s.settingsTab == tab.kind) {
					s.selectSettingsTab(tab.kind)
				}
			}
		})
		ui.Spacer(c)
		s.windowCaptionControls(c, false)
	})
}

func (s *State) settingsTabButton(c *ui.Context, tab settingsTabDef, selected bool) bool {
	c.Key("settings-tab-" + tab.label)
	// 不调用 Element.Selected(true)：MyGo 会给 Selected 元素铺满主题强调色背景，
	// 顶栏标签只用字色加粗与底部 2px 品牌绿细线表达选中态。
	btn := ui.ButtonBase(c).
		Label(tab.label).
		FillHeight().
		Focusable().
		Role(ui.RoleTab).
		Background(ui.Transparent).
		Cursor(ui.CursorPointer)
	ink := presentation.ColorTextMuted
	weight := 500
	switch {
	case selected:
		ink = presentation.ColorText
		weight = 600
	case btn.Hovered() || btn.Focused():
		ink = presentation.ColorTextBody
	}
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
			ui.Box(c).FillWidth().Padding(0, float32(10)).Children(func() {
				indicator := ui.Box(c).FillWidth().Height(float32(2)).Radius(float32(2))
				if selected {
					indicator.Background(presentation.ColorBrand)
				} else {
					indicator.Background(ui.Transparent)
				}
			})
		})
	})
	return btn.Clicked()
}

func (s *State) selectSettingsTab(tab settingsTabKind) {
	if s.settingsTab == tab {
		return
	}
	s.settingsTab = tab
	s.settingsReveal = nil
	s.settingsAiming = false
	s.settingsWaitLayout = false
	s.settingsScroll.ScrollTo(0, 0, ui.Animation{})
	if pages := s.settingsPagesForTab(tab); len(pages) > 0 {
		s.settingsSection = pages[0].kind
	}
	s.Refresh()
}

// openSettingsSection 切到对应顶部分类标签并定位到目标分区（供日记/更新/面板卡片跨页跳转复用）。
func (s *State) openSettingsSection(kind settingsSectionKind) {
	pages := s.settingsPages()
	for index, page := range pages {
		if page.kind != kind {
			continue
		}
		targetTab := settingsTabForSection(kind)
		if s.settingsTab != targetTab {
			s.settingsTab = targetTab
			s.settingsScroll.ScrollTo(0, 0, ui.Animation{})
		}
		s.settingsSection = kind
		if kind == sectionBilibili {
			s.cacheBilibiliAvatars()
		}
		s.settingsReveal = &pages[index].kind
		s.settingsAiming = false
		s.settingsWaitLayout = false
		break
	}
	s.Refresh()
}

// clipboardSection 是剪贴板工具：两个开关、记录范围与通往历史的入口。
//
// 两个开关默认关闭，分区也说明了原因：剪贴板是 Boku 能读取的最敏感的东西。关闭监控是停止
// 读取而非隐藏，表单也这么写，因为「关了却仍在读」就是撒谎。
func (s *State) clipboardSection(c *ui.Context, head *ui.Handle) {
	s.clipboardUI.SettingsView(c, head, s.clipboardDesign())
}

// generalSection 是应用自身行为：启动时做什么、数据在哪、平台为用户启动什么。
//
// 最后一项是「开机自动启动」开关，它是关于机器的事实而非 Boku 存储的偏好：分区每帧向平台
// 询问（autostart.go），用户在别处禁用的启动会在此显示为关闭。只有在平台能注册启动项时才
// 绘制该开关，失败信息保留在下方可见。
func (s *State) generalSection(c *ui.Context, head *ui.Handle) {
	s.preferencesUI.GeneralView(c, head, preferencesui.GeneralProps{
		Mark: s.settingsMark, Appearance: s.appearance.Mode(), SetAppearance: s.setAppearance,
		AppearanceStatus: s.appearanceStatusLine(), Panels: s.panelUI.SettingsView, Status: s.panelStatus,
		DataPath: s.dataPath(), RevealDataPath: s.revealDataPath,
	})
}

// aboutSection 是应用本身：软件更新内嵌面板、版本、构建环境与文件位置。
func (s *State) aboutSection(c *ui.Context, head *ui.Handle) {
	presentation.Inset(c, func() {
		presentation.Stacked(c, presentation.GroupGap, func() {
			presentation.SectionHead(c, head, s.infoMark, presentation.ColorTextMuted, "关于", "")

			s.updateSectionView(c)

			presentation.SettingsGroup(c, "版本信息", func() {
				presentation.SettingsKVRow(c, "版本", s.versionLine(), true)
				presentation.SettingsDivider(c)
				presentation.SettingsKVRow(c, "平台", runtime.GOOS+" / "+runtime.GOARCH, true)
				presentation.SettingsDivider(c)
				presentation.SettingsKVRow(c, "构建", runtime.Version(), true)
				presentation.SettingsDivider(c)
				presentation.SettingsKVRow(c, "凭据", s.credentialUI.CredentialPath(), true)
				presentation.SettingsDivider(c)
				presentation.SettingsRowCompact(c, func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.FieldGap).Children(func() {
						if button := presentation.DesignButton(c, "复制版本信息", presentation.ButtonSecondary); button.Clicked() {
							s.copyVersionInfo()
						}
						ui.Spacer(c)
					})
				})
			})
		})
	})
}

// dataPath 是应用存放文件的位置，取不到时返回一行说明。路径在进程生命周期内不变，缓存一次避免每帧查系统 API。
func (s *State) dataPath() string {
	if s.dataDirLoaded {
		return s.dataDir
	}
	s.dataDirLoaded = true
	path, err := mygo.App.Path(mygo.PathUserData)
	if err != nil || strings.TrimSpace(path) == "" {
		s.dataDir = "本机用户目录"
		return s.dataDir
	}
	s.dataDir = path
	return s.dataDir
}

func (s *State) revealDataPath() {
	path, err := mygo.App.Path(mygo.PathUserData)
	if err != nil || strings.TrimSpace(path) == "" {
		return
	}
	mygo.Shell.OpenPath(path)
}

// copyVersionInfo 把关于框的内容复制到剪贴板，因为提交 bug 需要它，用户不应重打一遍。
func (s *State) copyVersionInfo() {
	if s.clipboard == nil {
		return
	}
	info := strings.Join([]string{
		s.versionLine(),
		runtime.GOOS + "/" + runtime.GOARCH,
		runtime.Version(),
	}, " · ")
	entry := domain.ClipboardEntry{
		ID:          "about-version",
		Kind:        domain.ClipKindText,
		Content:     info,
		Display:     info,
		ContentHash: kit.ClipContentHash(info),
		CopiedAt:    time.Now().UTC(),
	}
	s.clipboard.CopyAsync(entry, nil)
}
