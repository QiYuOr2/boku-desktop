package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	contract "boku/internal/contract/smartenergy"
	"boku/internal/panel"
	"boku/internal/presentation"
)

// IsEnergy 报告面板是否为智慧用电（从 Apple 端云同步过来的剩余电量卡片）。
func IsEnergy(view panel.View) bool {
	return view.Panel.ProviderID == contract.ProviderID
}

type energyReading struct {
	remainingHundredths int64
	hasRemaining        bool
	meterName           string
	relayStatus         string
}

func readEnergy(view panel.View) energyReading {
	var r energyReading
	if obs, ok := view.Snapshot.Observation(contract.MetricRemainingKwhHundredths); ok {
		if v, valid := obs.Value.Number(); valid {
			r.remainingHundredths = v
			r.hasRemaining = true
		}
	}
	if obs, ok := view.Snapshot.Observation(contract.MetricMeterName); ok {
		if text, valid := obs.Value.Text(); valid {
			r.meterName = strings.TrimSpace(text)
		}
	}
	if obs, ok := view.Snapshot.Observation(contract.MetricRelayStatus); ok {
		if text, valid := obs.Value.Text(); valid {
			r.relayStatus = strings.TrimSpace(text)
		}
	}
	return r
}

func formatKwhHundredths(v int64) string {
	return fmt.Sprintf("%.2f", float64(v)/100.0)
}

func relayLabel(raw string) (string, ui.Color) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "on", "1", "通电", "合闸":
		return "通电", presentation.ColorSuccess
	case "off", "0", "断电", "拉闸":
		return "断电", presentation.ColorDanger
	default:
		if raw == "" {
			return "", presentation.PanelFaint
		}
		return raw, presentation.PanelFaint
	}
}

func (s *State) energyBody(c *ui.Context, view panel.View) {
	if !view.HasSnapshot {
		ui.Text(c, "等待 Apple 端同步电费数据").
			FontSize(presentation.SizeBody).
			TextColor(presentation.ColorTextMuted)
		return
	}
	r := readEnergy(view)
	valueText := "—"
	if r.hasRemaining {
		valueText = formatKwhHundredths(r.remainingHundredths)
	}
	relayText, relayColor := relayLabel(r.relayStatus)

	ui.Column(c).FillWidth().Gap(float32(10)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Baseline).Gap(float32(6)).Children(func() {
			ui.Text(c, valueText).
				FontSize(presentation.SizeQuickNumber).
				FontWeight(700).
				Font(presentation.MonoFontFamily).
				LetterSpacing(-0.6).
				TextColor(presentation.PanelNumber).
				SingleLine()
			ui.Text(c, "kWh").
				FontSize(float32(12)).
				FontWeight(600).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.PanelFaint).
				SingleLine()
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(float32(8)).Children(func() {
			if r.meterName != "" {
				ui.Text(c, r.meterName).
					FontSize(float32(11.5)).
					TextColor(presentation.PanelBody).
					SingleLine()
			}
			ui.Spacer(c)
			if relayText != "" {
				ui.Row(c).AlignItems(ui.Center).Gap(float32(5)).Shrink(0).Children(func() {
					presentation.InstrumentDot(c, relayColor)
					ui.Text(c, relayText).
						FontSize(float32(11)).
						FontWeight(600).
						TextColor(relayColor).
						SingleLine()
				})
			}
		})
	})
}

func (s *State) flyoutEnergyRow(c *ui.Context, view panel.View) {
	mark := s.providerMark(view.Panel.ProviderID)
	r := readEnergy(view)
	valueText := "—"
	if r.hasRemaining {
		valueText = formatKwhHundredths(r.remainingHundredths) + " kWh"
	}
	relayText, relayColor := relayLabel(r.relayStatus)

	ui.Column(c).FillWidth().Gap(float32(6)).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(float32(7)).Children(func() {
				if mark.SVG != nil {
					ui.Box(c).Size(float32(20), float32(20)).Radius(float32(4)).
						Background(presentation.ColorField).Border(1, presentation.ColorBorder).Center().Shrink(0).
						Children(func() {
							ui.Icon(c, mark.SVG).Size(float32(12), float32(12)).TextColor(presentation.ColorText)
						})
				}
				ui.Text(c, s.shortPanelTitle(view.Panel)).
					FontSize(presentation.SizeQuickName).
					FontWeight(600).
					TextColor(presentation.PanelInk).
					SingleLine()
			})
			ui.Spacer(c)
			ui.Text(c, valueText).
				FontSize(float32(16)).
				FontWeight(700).
				Font(presentation.MonoFontFamily).
				TextColor(presentation.PanelNumber).
				SingleLine()
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			if r.meterName != "" {
				ui.Text(c, r.meterName).
					FontSize(presentation.SizeQuickTiny).
					TextColor(presentation.PanelFaint).
					SingleLine()
			}
			ui.Spacer(c)
			if relayText != "" {
				ui.Text(c, relayText).
					FontSize(presentation.SizeQuickTiny).
					FontWeight(600).
					TextColor(relayColor).
					SingleLine()
			}
		})
	})
}
