package app

import (
	panelui "boku/internal/panel/ui"
	preferencesui "boku/internal/preferences/ui"
	"boku/internal/presentation"
)

// panelCatalog 是所有数据面板在 UI 层的唯一声明式元数据注册表。
// 新增面板时只需在此增加一条记录，卡片头、看板标题、悬浮窗布局与设置开关均自动驱动。
func (s *State) panelCatalog() map[string]panelui.ProviderMeta {
	return map[string]panelui.ProviderMeta{
		"deepseek": {
			ShortTitle:     "DeepSeek",
			DisplayTitle:   "DeepSeek 余额",
			LayoutSubtitle: "API 余额",
			Mark:           presentation.PanelMark{SVG: s.deepseekMark, Tile: presentation.ColorChassisDark, Ink: presentation.ColorChassisDarkInk, Bar: presentation.ColorBrand},
		},
		"codex": {
			ShortTitle:     "Codex",
			DisplayTitle:   "Codex 额度",
			LayoutSubtitle: "本机账号用量",
			SwitchLabel:    "本地 Codex 额度监控",
			SwitchNote:     "读取本机 Codex 命令行的登录状态，在悬浮窗显示额度；关闭后不再读取。",
			Mark:           presentation.PanelMark{SVG: s.codexMark, Tile: presentation.CodexTile, Ink: presentation.CodexInk, Bar: presentation.ColorBrand, Scale: 4.0 / 3.0},
		},
		"antigravity": {
			ShortTitle:     "Antigravity",
			DisplayTitle:   "Antigravity 额度",
			LayoutSubtitle: "本机 agy CLI 用量",
			SwitchLabel:    "本地 Antigravity 额度监控",
			SwitchNote:     "通过本机官方 agy CLI 读取订阅额度（不读取凭据文件、受 5 分钟冷却与退避保护）；关闭后不再调用。",
			Mark:           presentation.PanelMark{SVG: s.antigravityMark, Tile: presentation.CodexTile, Ink: presentation.CodexInk, Bar: presentation.ColorBrand},
		},
		"grok": {
			ShortTitle:     "Grok",
			DisplayTitle:   "Grok 额度",
			LayoutSubtitle: "订阅额度",
			SwitchLabel:    "Grok 额度",
			SwitchNote:     "用 xAI 设备码登录后，在悬浮窗显示订阅额度；关闭后不再请求，也不退出登录。",
			Mark:           presentation.PanelMark{SVG: s.grokMark, Tile: presentation.CodexTile, Ink: presentation.CodexInk, Bar: presentation.ColorBrand},
		},
		"github_actions": {
			ShortTitle:     "GitHub Actions",
			DisplayTitle:   "GitHub Actions 额度",
			LayoutSubtitle: "月度分钟数额度",
			SwitchLabel:    "GitHub Actions 额度",
			SwitchNote:     "使用 Fine-grained PAT（仅需 Plan 只读权限）读取当月 Actions 分钟数用量；关闭后不再请求。",
			Mark:           presentation.PanelMark{SVG: s.githubMark, Tile: presentation.CodexTile, Ink: presentation.CodexInk, Bar: presentation.ColorBrand},
		},
		"smartenergy": {
			ShortTitle:     "智慧用电",
			DisplayTitle:   "智慧用电",
			LayoutSubtitle: "Apple 云同步剩余电量",
			Mark:           presentation.PanelMark{SVG: s.smartEnergyMark, Tile: presentation.ColorField, Ink: presentation.ColorText, Bar: presentation.ColorBrand},
		},
	}
}

func (s *State) layoutBlockCatalog(panels map[string]panelui.ProviderMeta) map[string]preferencesui.LayoutBlockMeta {
	blocks := make(map[string]preferencesui.LayoutBlockMeta, len(panels)+4)
	for id, meta := range panels {
		blocks[id] = preferencesui.LayoutBlockMeta{
			Title:    meta.DisplayTitle,
			Subtitle: meta.LayoutSubtitle,
			Mark:     meta.Mark,
		}
	}
	blocks["tokensci"] = preferencesui.LayoutBlockMeta{
		Title:    "Tokens 用量",
		Subtitle: "Tokens.ci 月 / 年 / 全部统计",
		Mark:     presentation.PanelMark{SVG: s.tokensciMark, Tile: presentation.ColorField, Ink: presentation.ColorText},
	}
	blocks["anime"] = preferencesui.LayoutBlockMeta{
		Title:    "动画更新",
		Subtitle: "Bangumi 今日放送",
		Mark:     presentation.PanelMark{SVG: s.tvMark, Tile: presentation.AnimeAccent.Tint, Ink: presentation.AnimeAccent.Ink},
	}
	blocks["bilibili"] = preferencesui.LayoutBlockMeta{
		Title:    "B站 UP 监听",
		Subtitle: "关注主播动态 / 开播",
		Mark:     presentation.PanelMark{SVG: s.bilibiliMark, Tile: presentation.BilibiliAccent.Tint, Ink: presentation.BilibiliAccent.Ink},
	}
	blocks["playtime"] = preferencesui.LayoutBlockMeta{
		Title:    "游戏时长",
		Subtitle: "本机 Steam 会话",
		Mark:     presentation.PanelMark{SVG: s.steamMark, Tile: presentation.SteamTile, Ink: presentation.SteamInk},
	}
	blocks["clipboard"] = preferencesui.LayoutBlockMeta{
		Title:    "剪贴板",
		Subtitle: "最近一条剪贴板预览",
		Mark:     presentation.PanelMark{SVG: s.clipboardMark, Tile: presentation.ColorMuted, Ink: presentation.ColorTextMuted},
	}
	return blocks
}

func (s *State) isProviderBlock(id string) bool {
	if s.panelUI != nil {
		if _, ok := s.panelUI.ProviderMeta(id); ok {
			return true
		}
	}
	_, ok := s.quickPanelID(id)
	return ok
}
