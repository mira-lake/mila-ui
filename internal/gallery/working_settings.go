package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func workingSettingGroup(c *ui.Context, label string, body func()) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Role(ui.RoleGroup).Label(label).Children(func() {
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).TextColor(c.Theme().TextMuted)
		body()
	})
}

func workingChoice(c *ui.Context, label string, selected bool, choose func()) {
	variant := button.Neutral
	if selected {
		variant = button.Primary
	}
	button.Button(c, label, button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: variant}}).OnClick(choose)
}

func workingAppearanceOptions(locale string) []picker.SelectOption {
	choices := make([]picker.SelectOption, 0, len(workingAppearanceSlots))
	for _, slot := range workingAppearanceSlots {
		choices = append(choices, picker.SelectOption{ID: workingIDs[slot], Label: workCopy(locale, fmt.Sprintf("Title%d", slot))})
	}
	return choices
}

func (d *workingBarDemo) settings(c *ui.Context, index int) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		independent := index == 10 || index == 12
		title, labels := "ExecutionSettings", workingModeLabels[:4]
		if index == 5 {
			labels = workingModeLabels
		}
		if independent {
			title, labels = "PhaseSettings", []string{"Running", "Thinking", "Resting"}
		}
		workingSettingGroup(c, workCopy(c.Locale(), title), func() {
			ui.Row(c).Wrap().Gap(8).Children(func() {
				for mode, key := range labels {
					c.Key(key)
					workingChoice(c, workCopy(c.Locale(), key), !d.Empty && d.Mode == mode, func() { d.setMode(mode) })
				}
			})
		})
		if index == 5 {
			workingSettingGroup(c, workCopy(c.Locale(), "ConnectionSettings"), func() {
				ui.Row(c).Wrap().Gap(8).Children(func() {
					for _, disconnected := range []bool{false, true} {
						key := "Connected"
						if disconnected {
							key = "Disconnected"
						}
						c.Key(key)
						workingChoice(c, workCopy(c.Locale(), key), d.Disconnected == disconnected, func() { d.Disconnected = disconnected })
					}
				})
			})
			workingSettingGroup(c, workCopy(c.Locale(), "RoundSettings"), func() {
				ui.Row(c).Wrap().Gap(8).Children(func() {
					c.Key("empty")
					workingChoice(c, workCopy(c.Locale(), "Empty"), d.Empty, func() { d.Empty = true })
					c.Key("begin-round")
					workingChoice(c, workCopy(c.Locale(), "BeginRound"), false, d.beginRound)
				})
			})
		}
		if workingHasReadings(index) {
			workingSettingGroup(c, workCopy(c.Locale(), "AppearanceSettings"), func() {

				ui.Column(c).FillWidth().MaxWidth(300).MinWidth(0).Children(func() {
					c.Key("activity-choice")

					picker.Select(c, &d.Activity, workingAppearanceOptions(c.Locale()), picker.SelectOptions{Label: workCopy(c.Locale(), "AppearanceSettings")})
				})
			})
		}
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
			checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: workCopy(c.Locale(), "ReduceMotion")})
			if workingHasReadings(index) {
				checkbox.Checkbox(c, &d.Live, checkbox.CheckboxOptions{Label: workCopy(c.Locale(), "AutoUpdate")})
			}
		})
		if workingHasReadings(index) {
			c.Key("data-settings")
			ui.Collapsible(c, workCopy(c.Locale(), "DataSettings"), &d.DataOpen, func() {
				ui.Column(c).FillWidth().MinWidth(0).Gap(12).Padding(12, 0, 0).Children(func() {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						checkbox.Checkbox(c, &d.All, checkbox.CheckboxOptions{Label: workCopy(c.Locale(), "AllMetrics")})
						checkbox.Checkbox(c, &d.Unknown, checkbox.CheckboxOptions{Label: workCopy(c.Locale(), "UnknownMetrics")})
					})
					ui.Row(c).Wrap().Gap(8).Children(func() {
						c.Key("update-readings")
						button.Button(c, workCopy(c.Locale(), "UpdateReadings"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() { d.Updated = !d.Updated })
						c.Key("reset-readings")
						button.Button(c, workCopy(c.Locale(), "ResetReadings"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() { d.Tick, d.Updated = 0, false; d.nextTick = time.Time{} })
					})
				})
			})
		}
	})
}
