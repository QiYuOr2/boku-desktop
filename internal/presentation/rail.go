package presentation

import "github.com/egoist/mygo/ui"

// AppRailWidth 是主窗口左侧 68px 阳极银铝/石墨硬件键帽导航轨宽度。
const AppRailWidth float32 = 68

// RailItem 描述左侧硬件键帽导航轨中的一个目标入口。
type RailItem struct {
	Target PageTarget
	Label  string
	Mark   *ui.SVG
}

// AppRail 绘制主窗口左侧 68px 硬件键帽导航轨。
func AppRail(c *ui.Context, active PageTarget, primary []RailItem, bottom []RailItem, onSelect func(PageTarget)) {
	AppRailWithBrand(c, active, nil, false, primary, bottom, onSelect)
}

// AppRailWithBrand 在 AppRail 基础上于顶部展示实体图标徽章，并支持窗口拖拽。
func AppRailWithBrand(c *ui.Context, active PageTarget, brand *ui.Bitmap, draggable bool, primary []RailItem, bottom []RailItem, onSelect func(PageTarget)) {
	ui.Column(c).
		Width(AppRailWidth).
		FillHeight().
		Shrink(0).
		Background(ColorSidebar).
		BorderWidth(0, 1, 0, 0).
		BorderColor(ColorBorder).
		Padding(float32(12), float32(0), float32(12), float32(0)).
		AlignItems(ui.Stretch).
		Gap(float32(6)).
		Children(func() {
			if brand != nil {
				brandSlot := ui.Column(c).
					FillWidth().
					Padding(float32(2), 0, float32(8), 0).
					Shrink(0).
					AlignItems(ui.Center).
					Gap(float32(4))
				if draggable {
					brandSlot.DragWindow()
				}
				brandSlot.Children(func() {
					CardSurface(ui.Box(c).
						Size(float32(34), float32(34)).
						Radius(float32(6)).
						Background(ColorSurface).
						Border(1, ColorBorder).
						Center()).
						Children(func() {
							ui.Image(c, brand).Size(float32(20), float32(20)).Fit(ui.Contain)
						})
					ui.Text(c, "BOKU").
						FontSize(float32(8.5)).
						FontWeight(700).
						Font(MonoFontFamily).
						LetterSpacing(1.2).
						TextColor(ColorTextMuted).
						SingleLine()
				})
			}

			for _, item := range primary {
				if railButton(c, item, item.Target == active) && onSelect != nil {
					onSelect(item.Target)
				}
			}

			spacer := ui.Box(c).FillWidth().Grow(1)
			if draggable {
				spacer.DragWindow()
			}

			for _, item := range bottom {
				if railButton(c, item, item.Target == active) && onSelect != nil {
					onSelect(item.Target)
				}
			}
		})
}

type railIndicatorMatch struct{}

// railButton 选中态采用抬升陶瓷白/石墨实体键帽 + 左侧 3px 物理滑移信号橙竖条，不铺突兀纯黑块。
func railButton(c *ui.Context, item RailItem, selected bool) bool {
	c.Key("rail-" + string(item.Target))
	clicked := false
	ui.Row(c).FillWidth().Height(float32(46)).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(float32(3), float32(24)).Shrink(0).Children(func() {
			if selected {
				ui.Box(c).
					Key("rail-indicator").
					Fill().
					Radius(0, float32(2), float32(2), 0).
					Background(ColorBrand).
					Transition(IndicatorMatchTransition(railIndicatorMatch{}))
			}
		})
		ui.Spacer(c)
		btn := ui.ButtonBase(c).
			Label(item.Label).
			Tooltip(item.Label).
			Size(float32(50), float32(44)).
			Radius(float32(6)).
			Focusable().
			Role(ui.RoleTab).
			Background(ui.Transparent).
			Transition(HoverTransition).
			Center().
			Cursor(ui.CursorPointer)
		ink := ColorTextMuted
		iconInk := ColorTextMuted
		weight := 500
		switch {
		case selected:
			btn = ControlElevation(btn.Background(ColorSurface).Border(1, ColorBorder))
			ink = ColorText
			iconInk = ColorBrand
			weight = 600
		case btn.Pressed():
			btn = btn.Background(ColorActive)
			ink = ColorText
			iconInk = ColorText
		case btn.Hovered() || btn.Focused():
			btn = btn.Background(ColorHover)
			ink = ColorText
			iconInk = ColorText
		}
		btn = ApplyCardPressFeedback(btn)
		btn.Children(func() {
			ui.Column(c).AlignItems(ui.Center).Gap(float32(3)).Children(func() {
				if item.Mark != nil {
					AnimatedIcon(c, item.Mark, float32(16), iconInk, btn.Hovered() || btn.Focused(), railIconMotion(item.Target))
				}
				ui.Text(c, item.Label).
					FontSize(float32(10)).
					FontWeight(weight).
					TextColor(ink).
					SingleLine()
			})
		})
		clicked = btn.Clicked()
		ui.Spacer(c)
		ui.Box(c).Size(float32(3), float32(1)).Shrink(0)
	})
	return clicked
}

func railIconMotion(target PageTarget) IconMotion {
	switch target {
	case PageSettings:
		return IconMotionGear
	case PageDiary, PageFlash, PageTools:
		return IconMotionTilt
	default:
		return IconMotionPop
	}
}
