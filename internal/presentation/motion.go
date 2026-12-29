package presentation

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// 桌面端统一物理动效曲线：克制、利落、硬件阻尼感，自动遵循系统 ReduceMotion。
var (
	// PageTransitionAnim 用于一级页面与设置分区的方向过渡。
	PageTransitionAnim = ui.Animation{
		Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.08},
	}
	// TabTransitionAnim 用于水平标签页切换。
	TabTransitionAnim = ui.Animation{
		Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.10},
	}
	// IndicatorMatchAnim 用于 Rail 指示条、标签底线、分段键帽与导航选中卡的物理滑移。
	IndicatorMatchAnim = ui.Animation{
		Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.16},
	}
	// DetailTransitionAnim 用于 Master-Detail 选中项切换。
	DetailTransitionAnim = ui.Animation{
		Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.06},
	}
	// PressAnim 用于标准与紧凑按钮的弹性按压微缩。
	PressAnim = ui.Animation{
		Spring: ui.SpringOptions{Duration: 140 * time.Millisecond, Bounce: 0.18},
	}
	// CardPressAnim 用于大面积导航项与列表行的克制按压反馈。
	CardPressAnim = ui.Animation{
		Spring: ui.SpringOptions{Duration: 150 * time.Millisecond, Bounce: 0.14},
	}
	// RevealAnim 用于提示条、进度条、确认胶囊与条件区块的展开与折叠退场。
	RevealAnim = ui.Animation{
		Spring: ui.SpringOptions{Duration: 210 * time.Millisecond, Bounce: 0.06},
	}
	// OverlayAnim 用于灯箱/浮层的缩放淡入与退场。
	OverlayAnim = ui.Animation{
		Spring: ui.SpringOptions{Duration: 200 * time.Millisecond, Bounce: 0.08},
	}
)

const (
	maxStaggerCards = 7
	maxStaggerRows  = 8
	staggerCardStep = 28 * time.Millisecond
	staggerRowStep  = 22 * time.Millisecond
)

// DirectionalPageTransition 返回带方向感的页面/标签页进退场过渡：
// vertical=true 用于上下导航（主 Rail、设置目录），vertical=false 用于左右标签页（工具 Tab、日记详情推入/返回）。
// dir >= 0 表示正向（向下/向右），dir < 0 表示反向（向上/向左）。
func DirectionalPageTransition(dir int, vertical bool) ui.ElementTransition {
	anim := PageTransitionAnim
	enterDist := float32(14)
	exitDist := float32(10)
	if !vertical {
		anim = TabTransitionAnim
		enterDist = 18
		exitDist = 14
	}
	if dir < 0 {
		enterDist = -enterDist
		exitDist = -exitDist
	}
	enter := &ui.Motion{Opacity: 0}
	exit := &ui.Motion{Opacity: 0}
	if vertical {
		enter.Y = enterDist
		exit.Y = -exitDist
	} else {
		enter.X = enterDist
		exit.X = -exitDist
	}
	return ui.ElementTransition{
		Animation: &anim,
		Enter:     enter,
		Exit:      exit,
	}
}

// StaggerCardTransition 为看板卡片等网格项提供错峰入场、平滑位移缩放与柔和退场。
func StaggerCardTransition(index int) ui.ElementTransition {
	if index < 0 {
		index = 0
	}
	if index > maxStaggerCards {
		index = maxStaggerCards
	}
	anim := ui.Animation{
		Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.10},
		Delay:  time.Duration(index) * staggerCardStep,
	}
	return ui.ElementTransition{
		Animation: &anim,
		Position:  true,
		Size:      true,
		Enter:     &ui.Motion{Y: 10, Scale: 0.98, Opacity: 0},
		Exit:      &ui.Motion{Y: -6, Scale: 0.97, Opacity: 0},
	}
}

// StaggerListRowTransition 为历史列表项、便签卡片与日记条提供错峰入场与折叠退场。
func StaggerListRowTransition(index int) ui.ElementTransition {
	if index < 0 {
		index = 0
	}
	if index > maxStaggerRows {
		index = maxStaggerRows
	}
	anim := ui.Animation{
		Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.08},
		Delay:  time.Duration(index) * staggerRowStep,
	}
	return ui.ElementTransition{
		Animation: &anim,
		Position:  true,
		Enter:     &ui.Motion{Y: 8, Opacity: 0},
		Exit:      &ui.Motion{Y: -6, Opacity: 0, Collapse: true},
	}
}

// DetailPaneTransition 用于左右分栏（剪贴板/翻译历史）详情区内容切换的轻滑进退场。
func DetailPaneTransition() ui.ElementTransition {
	anim := DetailTransitionAnim
	return ui.ElementTransition{
		Animation: &anim,
		Enter:     &ui.Motion{X: 10, Opacity: 0},
		Exit:      &ui.Motion{X: -6, Opacity: 0},
	}
}

// IndicatorMatchTransition 用于选中指示条或键帽背景在相邻项之间的物理滑移。
func IndicatorMatchTransition(matchKey any) ui.ElementTransition {
	anim := IndicatorMatchAnim
	return ui.ElementTransition{
		Match:     matchKey,
		Position:  true,
		Size:      true,
		Colors:    true,
		Animation: &anim,
	}
}

// RevealTransition 用于提示条、确认胶囊、进度条与条件面板的展开入场与折叠退场。
func RevealTransition() ui.ElementTransition {
	anim := RevealAnim
	return ui.ElementTransition{
		Animation: &anim,
		Enter:     &ui.Motion{Y: -4, Opacity: 0, Collapse: true},
		Exit:      &ui.Motion{Y: -4, Opacity: 0, Collapse: true},
	}
}

// OverlayTransition 用于灯箱等覆盖层的轻缩淡入与退场。
func OverlayTransition() ui.ElementTransition {
	anim := OverlayAnim
	return ui.ElementTransition{
		Animation: &anim,
		Enter:     &ui.Motion{Scale: 0.96, Opacity: 0},
		Exit:      &ui.Motion{Scale: 0.96, Opacity: 0},
	}
}

// ApplyPressFeedback 为按钮施加弹性微压反馈（按下轻缩至 0.965 并下沉 0.5pt，松手回弹）。
func ApplyPressFeedback(el ui.Element) ui.Element {
	if !el.Valid() {
		return el
	}
	pose := ui.Pose{Scale: 1}
	if el.Pressed() {
		pose = ui.Pose{Y: 0.5, Scale: 0.965}
	}
	return el.AnimatePose(pose, PressAnim)
}

// ApplyCardPressFeedback 为导航键帽、列表行与大按钮施加更克制的按压反馈（0.985）。
func ApplyCardPressFeedback(el ui.Element) ui.Element {
	if !el.Valid() {
		return el
	}
	pose := ui.Pose{Scale: 1}
	if el.Pressed() {
		pose = ui.Pose{Y: 0.5, Scale: 0.985}
	}
	return el.AnimatePose(pose, CardPressAnim)
}
