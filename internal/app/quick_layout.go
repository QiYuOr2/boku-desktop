package app

import (
	"time"

	animeui "boku/internal/anime/ui"
	"boku/internal/presentation"
	"github.com/egoist/mygo/ui"
)

func (s *State) quickLayoutBlocks(c *ui.Context) {
	visible := make([]string, 0, 7)
	for _, id := range s.quickWindowLayout.Order() {
		if !s.quickWindowLayout.Visible(id) || !s.quickBlockAvailable(id) {
			continue
		}
		visible = append(visible, id)
	}
	for i := 0; i < len(visible); {
		id := visible[i]
		if s.isProviderBlock(id) {
			// 相邻的额度/余额面板合入同一张白卡，内部用 1px 细线分隔，
			// 同时完全尊重用户在悬浮窗布局中拖拽调整的顺序。
			end := i + 1
			for end < len(visible) && s.isProviderBlock(visible[end]) {
				end++
			}
			group := visible[i:end]
			flyoutCard(c, func() {
				for idx, qid := range group {
					if idx > 0 {
						presentation.RowDivider(c)
					}
					panelID, _ := s.quickPanelID(qid)
					s.panelUI.Block(c, panelID, s.dark)
				}
			})
			i = end
			continue
		}
		switch id {
		case "tokensci":
			flyoutCard(c, func() { s.tokensciUI.QuickView(c, s.tokensciMark) })
		case "anime":
			flyoutCard(c, func() { s.animeUpdates(c) })
		case "bilibili":
			flyoutCard(c, func() { s.bilibiliUpdates(c) })
		case "playtime":
			flyoutCard(c, func() { s.playtimePanel.Draw(c, s.playtime) })
		case "clipboard":
			s.clipboardRegion(c)
		}
		i++
	}
}

func flyoutCard(c *ui.Context, body func()) {
	presentation.CardSurface(ui.Column(c).
		FillWidth().
		Background(presentation.ColorSurface).
		Border(1, presentation.ColorBorder).
		Radius(presentation.RadiusCard).
		Clip()).
		Children(body)
}

func (s *State) quickBlockAvailable(id string) bool {
	if s.isProviderBlock(id) {
		panelID, found := s.quickPanelID(id)
		if !found {
			return false
		}
		if s.panelService != nil && s.panelService.IsRemoteOnly(panelID) && !s.panelService.View(panelID).HasSnapshot {
			return false
		}
		return true
	}
	switch id {
	case "tokensci":
		return s.tokensciService != nil && s.tokensciService.Enabled() && s.tokensciService.Username() != "" && s.tokensciUI != nil
	case "anime":
		if s.animeService == nil || !s.animeService.Enabled() || s.animeService.Username() == "" {
			return false
		}
		items, _, loading, _ := s.animeService.View()
		return len(animeui.TodayItems(items, time.Now())) > 0 || loading
	case "bilibili":
		return s.bilibiliService != nil && s.bilibiliService.Enabled() && len(s.bilibiliService.UIDs()) > 0
	case "playtime":
		return s.playtime != nil && s.playtime.Available() && s.playtimePanel != nil
	case "clipboard":
		if s.clipboard == nil || !s.clipboard.Settings().RegionVisible {
			return false
		}
		content, ok := s.clipboard.Latest()
		return ok && content.Display != ""
	default:
		return false
	}
}

// quickPanelID 把布局里稳定的 provider 身份解析为面板稳定的实体 ID。
// 二者刻意不同：一个 provider 可以支撑某个面板，但不一定成为面板的持久标识。
func (s *State) quickPanelID(providerID string) (string, bool) {
	if s.panelService == nil {
		return "", false
	}
	for _, item := range s.panelService.List() {
		if item.ProviderID == providerID {
			return item.ID, true
		}
	}
	return "", false
}
