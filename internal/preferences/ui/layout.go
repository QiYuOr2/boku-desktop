package ui

import (
	"boku/internal/preferences"
	"boku/internal/presentation"
	"context"
	"github.com/egoist/mygo/ui"
)

type quickLayoutEntry struct {
	id       string
	title    string
	subtitle string
	mark     presentation.PanelMark
}

func (s *LayoutState) SettingsView(c *ui.Context, head *ui.Handle) {
	presentation.Inset(c, func() {
		presentation.Stacked(c, presentation.RowGap, func() {
			presentation.SectionHead(c, head, s.layoutMark, presentation.ColorTextMuted, "悬浮窗布局", "")
			ui.Column(c).FillWidth().Children(func() {
				for index, entry := range s.entries() {
					s.quickLayoutDropZone(c, entry.id, index == 0)
					s.quickLayoutCard(c, entry)
				}
				s.quickLayoutDropZone(c, "", false)
			})
			if s.layoutStatus != "" {
				presentation.Notice(c, presentation.NotePlain, s.layoutStatus)
			}
		})
	})
}

func (s *LayoutState) quickLayoutDropZone(c *ui.Context, before string, first bool) {
	c.Key("layout-drop-" + before)
	h := float32(8)
	if first {
		h = 4
	}
	zone := ui.Box(c).FillWidth().Height(h).Radius(presentation.RadiusField)
	if _, over := ui.DragOver[string](zone); over {
		zone = zone.Height(float32(28)).Background(presentation.ColorBrandTint).Border(1, presentation.ColorBrand).Center()
		zone.Children(func() {
			ui.Text(c, "放置到此处").FontSize(presentation.SizeSmall).TextColor(presentation.ColorBrand)
		})
	}
	if moved, dropped := ui.Drop[string](zone); dropped {
		s.host.OnMain(func() {
			if before == "" {
				s.moveQuickBlockToEnd(moved)
			} else {
				s.moveQuickBlockBefore(moved, before)
			}
		})
	}
}

func (s *LayoutState) quickLayoutCard(c *ui.Context, entry quickLayoutEntry) {
	c.Key("layout-card-" + entry.id)
	visible := s.layout.Visible(entry.id)
	row := ui.Row(c).FillWidth().AlignItems(ui.Center).
		Gap(presentation.RowGap).
		Padding(presentation.SettingRowPadYCompact, presentation.SettingRowPadX).
		Radius(presentation.RadiusPanel).
		Background(presentation.ColorSurface).
		Border(1, presentation.ColorBorder).
		Drag(entry.id)
	if !visible {
		row = row.Opacity(0.55)
	}
	row.Children(func() {
		ui.Box(c).Size(presentation.IconBoxSize, presentation.IconBoxSize).Shrink(0).Center().Children(func() {
			ui.Icon(c, s.gripMark).Size(presentation.IconGlyphSize, presentation.IconGlyphSize).Shrink(0).TextColor(presentation.ColorTextMuted)
		})
		ui.Box(c).Size(float32(28), float32(28)).Shrink(0).Radius(presentation.RadiusTile).Background(entry.mark.Tile).Center().Children(func() {
			ui.Icon(c, entry.mark.SVG).Size(float32(16), float32(16)).TextColor(entry.mark.Ink)
		})
		ink := presentation.ColorText
		if !visible {
			ink = presentation.ColorTextMuted
		}
		ui.Text(c, entry.title).FontSize(presentation.SizeBody).FontWeight(500).TextColor(ink).SingleLine().Grow(1)
		eye, label := s.eyeMark, "隐藏区块"
		if !visible {
			eye, label = s.eyeOffMark, "显示区块"
		}
		presentation.CardIconButton(c, eye, label).OnClick(func() {
			s.setQuickBlockVisible(entry.id, !visible)
		})
	})
}

func (s *LayoutState) setQuickBlockVisible(id string, visible bool) {
	s.layoutStatus = ""
	s.layout.SetVisible(id, visible)
	if err := s.layout.Save(context.Background(), s.store); err != nil {
		s.layoutStatus = "布局没能写进设置文件：" + presentation.FriendlyError(err) + "（本次运行内已生效）"
	}
	s.host.FitQuick()
	s.host.Refresh()
}

func (s *LayoutState) moveQuickBlockBefore(id, before string) {
	if id == before {
		return
	}
	s.layoutStatus = ""
	s.layout.MoveBefore(id, before)
	if err := s.layout.Save(context.Background(), s.store); err != nil {
		s.layoutStatus = "布局没能写进设置文件：" + presentation.FriendlyError(err) + "（本次运行内已生效）"
	}
	s.host.FitQuick()
	s.host.Refresh()
}

func (s *LayoutState) moveQuickBlockToEnd(id string) {
	s.layoutStatus = ""
	s.layout.MoveToEnd(id)
	if err := s.layout.Save(context.Background(), s.store); err != nil {
		s.layoutStatus = "布局没能写进设置文件：" + presentation.FriendlyError(err) + "（本次运行内已生效）"
	}
	s.host.FitQuick()
	s.host.Refresh()
}

type LayoutState struct {
	layout                                    *preferences.QuickWindowLayout
	store                                     preferences.LayoutStore
	host                                      presentation.Host
	layoutStatus                              string
	layoutMark, eyeMark, eyeOffMark, gripMark *ui.SVG
	marks                                     map[string]presentation.PanelMark
	offer                                     func(string) bool
}

func NewLayout(layout *preferences.QuickWindowLayout, store preferences.LayoutStore, host presentation.Host, layoutMark, eye, eyeOff, grip *ui.SVG, marks map[string]presentation.PanelMark) *LayoutState {
	return &LayoutState{layout: layout, store: store, host: host, layoutMark: layoutMark, eyeMark: eye, eyeOffMark: eyeOff, gripMark: grip, marks: marks}
}

// 过滤掉本系统无法展示的区块；offer 为 nil 时展示全部。
func (s *LayoutState) SetOffer(offer func(string) bool) {
	if s != nil {
		s.offer = offer
	}
}

func (s *LayoutState) entries() []quickLayoutEntry {
	entries := make([]quickLayoutEntry, 0, 6)
	for _, id := range s.layout.Order() {
		if s.offer != nil && !s.offer(id) {
			continue
		}
		var title, subtitle string
		mark := s.marks[id]
		switch id {
		case "deepseek":
			title, subtitle = "DeepSeek 额度", "API 余额"
		case "codex":
			title, subtitle = "Codex 额度", "本机账号用量"
			mark.Tile, mark.Ink = presentation.CodexTile, presentation.CodexInk
		case "grok":
			title, subtitle = "Grok 额度", "订阅额度"
			mark.Tile, mark.Ink = presentation.CodexTile, presentation.CodexInk
		case "github_actions":
			title, subtitle = "GitHub Actions", "月度分钟数额度"
			mark.Tile, mark.Ink = presentation.CodexTile, presentation.CodexInk
		case "anime":
			title, subtitle = "动画更新", "Bangumi 今日放送"
			mark.Tile, mark.Ink = presentation.AnimeAccent.Tint, presentation.AnimeAccent.Ink
		case "bilibili":
			title, subtitle = "B站 UP 监听", "关注主播动态 / 开播"
			mark.Tile, mark.Ink = presentation.BilibiliAccent.Tint, presentation.BilibiliAccent.Ink
		case "playtime":
			title, subtitle = "游戏时长", "本机 Steam 会话"
			mark.Tile, mark.Ink = presentation.SteamTile, presentation.SteamInk
		case "clipboard":
			title, subtitle = "剪贴板", "最近一条剪贴板预览"
			mark.Tile, mark.Ink = presentation.ColorMuted, presentation.ColorTextMuted
		}
		entries = append(entries, quickLayoutEntry{id: id, title: title, subtitle: subtitle, mark: mark})
	}
	return entries
}
