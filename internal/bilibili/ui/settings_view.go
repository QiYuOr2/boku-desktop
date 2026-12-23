package ui

import (
	"fmt"
	"strings"

	"boku/internal/domain"
	"boku/internal/presentation"
	"boku/pkg/bilibiliclient"
	"github.com/egoist/mygo/ui"
)

func (s *ViewModel) SettingsView(c *ui.Context, head *ui.Handle, design presentation.ReadingDesign) {
	s.design = design
	if s.service == nil {
		return
	}
	items, _, loading, _ := s.service.View()
	byUID := make(map[int64]domain.FollowedUpdate, len(items))
	for _, item := range items {
		if _, exists := byUID[item.CreatorID]; !exists {
			byUID[item.CreatorID] = item
		}
	}

	s.design.Inset(c, func() {
		s.design.Stacked(c, presentation.GroupGap, func() {
			s.design.SectionHead(c, head, s.design.Mark, presentation.BilibiliAccent.Ink, "B站 UP 监听", "")
			on := s.service.Enabled()
			presentation.SettingsPanel(c, func() {
				presentation.SettingsSwitchRow(c, "在悬浮窗显示关注的 UP", "", &on, func(v bool) { s.saveBilibili(v, s.service.UIDs()) })

				presentation.SettingsDivider(c)

				presentation.SettingsRow(c, func() {
					s.design.SectionLabel(c, "关注列表（最多 8 个）")
					uids := s.service.UIDs()
					if len(uids) > 0 {
						ui.Column(c).FillWidth().Gap(float32(8)).Padding(0, 0, float32(4), 0).Children(func() {
							for _, id := range uids {
								s.bilibiliCreatorCard(c, id, byUID[id], loading, on)
							}
						})
					}
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(presentation.FieldGap).Children(func() {
						uidField := ui.TextInput(c, &s.bilibiliUIDInput).Placeholder("UID 或空间链接，如 672328094").SingleLine()
						uidField.OnSubmit(func() { s.addBilibiliUID(on) })
						presentation.InputFrame(c, uidField).Grow(1)
						if s.design.PrimaryButton(c, "添加").Clicked() {
							s.addBilibiliUID(on)
						}
					})
				})

				presentation.SettingsDivider(c)

				presentation.SettingsControlRow(c, "刷新间隔（分钟）", "", func() {
					field := ui.TextInput(c, &s.bilibiliRefreshInput).SingleLine()
					field.OnSubmit(func() { s.saveBilibili(on, s.service.UIDs()) })
					presentation.InputFrame(c, field).Width(float32(88)).Font("monospace")
				})

				presentation.SettingsDivider(c)

				presentation.SettingsControlRow(c, "动态拉取条数", "每位 UP 展示最新 1–5 条动态", func() {
					field := ui.TextInput(c, &s.bilibiliDynamicInput).SingleLine()
					field.OnSubmit(func() { s.saveBilibili(on, s.service.UIDs()) })
					presentation.InputFrame(c, field).Width(float32(88)).Font("monospace")
				})

				presentation.SettingsDivider(c)

				presentation.SettingsSwitchRow(c, "开播时系统通知", "", &s.bilibiliLiveNotice, func(bool) { s.saveBilibili(on, s.service.UIDs()) })

				presentation.SettingsDivider(c)

				presentation.SettingsSwitchRow(c, "有新动态时系统通知", "", &s.bilibiliDynamicNotice, func(bool) { s.saveBilibili(on, s.service.UIDs()) })
			})
		})
	})
}

func (s *ViewModel) bilibiliCreatorCard(c *ui.Context, uid int64, update domain.FollowedUpdate, loading, enabled bool) {
	name := strings.TrimSpace(update.CreatorName)
	if name == "" {
		if prof, ok := s.service.Creator(uid); ok {
			name = strings.TrimSpace(prof.Name)
		}
	}
	hasName := name != ""
	displayName := name
	if !hasName {
		displayName = fmt.Sprintf("UID %d", uid)
	}
	summary := strings.TrimSpace(update.Summary)
	spaceURL := bilibiliclient.SpaceURL(uid)

	c.Key(fmt.Sprintf("bilibili-creator-card-%d", uid))
	card := ui.Row(c).
		FillWidth().
		AlignItems(ui.Center).
		Gap(float32(12)).
		Padding(float32(10), float32(12)).
		Radius(presentation.RadiusField).
		Background(presentation.ColorField).
		Border(1, presentation.ColorBorder)
	hot := card.Hovered()
	if hot {
		card = card.Background(presentation.ColorHover)
	}
	card.Children(func() {
		info := ui.ButtonBase(c).
			Label(displayName).
			Grow(1).
			MinWidth(0).
			Cursor(ui.CursorPointer)
		info.Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(12)).Children(func() {
				s.bilibiliSettingsPortrait(c, s.bilibiliAvatar(uid), update.Live)
				ui.Column(c).Grow(1).MinWidth(0).Gap(float32(3)).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(6)).Children(func() {
						nameColor := presentation.ColorText
						if !hasName {
							nameColor = presentation.ColorTextMuted
						}
						ui.Text(c, displayName).
							FontSize(float32(13.5)).
							FontWeight(600).
							TextColor(nameColor).
							SingleLine()
						if update.Live {
							ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(4)).Children(func() {
								ui.Box(c).Size(float32(6), float32(6)).Radius(999).Shrink(0).Background(presentation.ColorSuccess)
								ui.Text(c, "直播中").
									FontSize(float32(11)).
									FontWeight(500).
									TextColor(presentation.ColorSuccess).
									SingleLine()
							})
						} else if !hasName && loading {
							ui.Spinner(c)
						}
					})
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(6)).Children(func() {
						if hasName {
							ui.Text(c, fmt.Sprintf("UID %d", uid)).
								FontSize(float32(11)).
								Font("monospace").
								TextColor(presentation.ColorTextFaint).
								SingleLine().
								Shrink(0)
							if summary != "" {
								ui.Text(c, "·").
									FontSize(float32(11)).
									TextColor(presentation.ColorTextFaint).
									SingleLine().
									Shrink(0)
								ui.Text(c, summary).
									FontSize(float32(11.5)).
									TextColor(presentation.ColorTextMuted).
									SingleLine().
									Grow(1).
									MinWidth(0)
							}
						} else if loading {
							ui.Text(c, "正在同步资料…").
								FontSize(float32(11)).
								TextColor(presentation.ColorTextFaint).
								SingleLine()
						} else {
							ui.Text(c, "待同步资料").
								FontSize(float32(11)).
								TextColor(presentation.ColorTextFaint).
								SingleLine()
						}
					})
				})
			})
		})
		if info.Clicked() {
			c.OpenURL(spaceURL)
		}

		actions := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(float32(8))
		if !hot {
			actions = actions.Opacity(0).PassThrough()
		}
		actions.Children(func() {
			if presentation.TextAction(c, "主页", presentation.ColorTextMuted).Clicked() {
				c.OpenURL(spaceURL)
			}
			if presentation.TextAction(c, "删除", presentation.ColorDanger).Clicked() {
				s.removeBilibiliUID(enabled, uid)
			}
		})
	})
}

func (s *ViewModel) bilibiliSettingsPortrait(c *ui.Context, avatar *ui.Bitmap, live bool) {
	box := ui.Box(c).Size(float32(36), float32(36)).Shrink(0).Radius(float32(18)).Background(presentation.ColorMuted).Center()
	if live {
		box = box.Border(2, presentation.ColorSuccess)
	} else {
		box = box.Border(1, presentation.ColorBorder)
	}
	box.Children(func() {
		if avatar != nil {
			ui.Image(c, avatar).Fill().Fit(ui.Cover).Radius(float32(18))
			return
		}
		ui.Icon(c, s.design.Mark).Size(float32(16), float32(16)).TextColor(presentation.BilibiliAccent.Ink)
	})
}
