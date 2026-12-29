package ui

import (
	"github.com/egoist/mygo/ui"

	contract "boku/internal/contract/tokensci"
	"boku/internal/presentation"
)

var refreshOptions = []int{5, 15, 30, 60}
var refreshLabels = []string{"5 分钟", "15 分钟", "30 分钟", "60 分钟"}

// SettingsView 绘制设置 → 数据源 → Tokens 分区。
func (s *State) SettingsView(c *ui.Context, head *ui.Handle, mark *ui.SVG) {
	if s.svc == nil {
		return
	}
	s.syncFromService()
	cfg := s.svc.Settings()

	presentation.Inset(c, func() {
		presentation.Stacked(c, presentation.GroupGap, func() {
			presentation.SectionHead(c, head, mark, presentation.ColorTextMuted, "Tokens", "")

			presentation.SettingsPanel(c, func() {
				enabled := cfg.Enabled
				presentation.SettingsSwitchRow(
					c,
					"启用 Tokens.ci 用量监控",
					"通过只读接口拉取每日汇总，本地聚合月 / 年 / 全部视图。",
					&enabled,
					func(on bool) {
						s.saveConfig(on, s.usernameInput, cfg.RefreshMinutes)
					},
				)

				presentation.SettingsDivider(c)

				presentation.SettingsRow(c, func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.FieldGap).Children(func() {
						presentation.SectionLabel(c, "GitHub 用户名")
						ui.Spacer(c)
						if presentation.WordButton(c, "查看文档").Clicked() {
							c.OpenURL(contract.DocsURL)
						}
					})
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.FieldGap).Children(func() {
						field := ui.TextInput(c, &s.usernameInput).
							Placeholder("填写你的 GitHub 用户名（无需 @）").
							SingleLine()
						field.OnSubmit(func() {
							s.saveConfig(cfg.Enabled, s.usernameInput, cfg.RefreshMinutes)
						})
						presentation.InputFrame(c, field).Grow(1).Font(presentation.MonoFontFamily)
						if presentation.DesignButton(c, "保存", presentation.ButtonSecondary).Shrink(0).Clicked() {
							s.saveConfig(cfg.Enabled, s.usernameInput, cfg.RefreshMinutes)
						}
					})
				})

				presentation.SettingsDivider(c)

				selRefresh := 1
				for i, m := range refreshOptions {
					if m == cfg.RefreshMinutes {
						selRefresh = i
						break
					}
				}
				presentation.SettingsControlRow(c, "刷新频率", "", func() {
					picker := presentation.Segmented(c, &selRefresh, refreshLabels...)
					if picker.Changed() && selRefresh >= 0 && selRefresh < len(refreshOptions) {
						s.saveConfig(cfg.Enabled, s.usernameInput, refreshOptions[selRefresh])
					}
				})

				presentation.SettingsDivider(c)

				presentation.SettingsRow(c, func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.FieldGap).Children(func() {
						presentation.SectionLabel(c, "私密读取令牌（可选）")
						if s.hasToken {
							presentation.KindBadge(c, presentation.ColorEmeraldTile, presentation.ColorEmeraldInk, "已配置")
						} else {
							presentation.KindBadge(c, presentation.ColorStoneTile, presentation.ColorStoneInk, "未配置")
						}
						ui.Spacer(c)
						if s.hasToken {
							if !s.deleteArmed {
								if presentation.TextAction(c, "删除", presentation.ColorDanger).Clicked() {
									s.deleteArmed = true
									s.host.Refresh()
								}
							} else {
								if presentation.TextAction(c, "确认删除", presentation.ColorDanger).Clicked() {
									s.deleteReadToken()
								}
								if presentation.TextAction(c, "取消", presentation.ColorTextMuted).Clicked() {
									s.deleteArmed = false
									s.host.Refresh()
								}
							}
						}
					})
					ui.Text(c, "公开账号留空即可；私密主页填 tokens login --private 生成的 tkr_ 令牌（明文存于 secrets.json）。").
						FontSize(presentation.SizeSmall).
						TextColor(presentation.ColorTextMuted).
						Wrap().
						LineHeight(1.5)
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.FieldGap).Children(func() {
						placeholder := "tkr_…（仅私密主页需要）"
						if s.hasToken {
							placeholder = "输入新令牌以替换现有配置"
						}
						field := ui.TextInput(c, &s.tokenInput).
							Password().
							Placeholder(placeholder).
							SingleLine()
						field.OnSubmit(s.saveReadToken)
						presentation.FieldFrame(c, field).Grow(1).Font(presentation.MonoFontFamily)
						if presentation.CardButton(c, "保存", presentation.ButtonPrimary).Shrink(0).Clicked() {
							s.saveReadToken()
						}
					})
				})
			})

			if s.statusText != "" {
				kind := presentation.NotePlain
				if s.statusIsErr {
					kind = presentation.NoteDanger
				}
				presentation.Notice(c, kind, s.statusText)
			}
		})
	})
}
