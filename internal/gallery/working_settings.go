package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func workingSettingGroup(c *ui.Context, label string, body func()) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Role(ui.RoleGroup).Label(label).Children(func() {
		ui.Text(c, label).FontSize(mila.FontCaption).FontWeight(500).TextColor(c.Theme().TextMuted)
		body()
	})
}

func workingChoice(c *ui.Context, label string, selected bool, choose func()) {
	variant := mila.Neutral
	if selected {
		variant = mila.Primary
	}
	mila.Button(c, label, mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small, Variant: variant}}).OnClick(choose)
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
					workingChoice(c, workCopy(c.Locale(), key), d.Mode == mode, func() { d.setMode(mode) })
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
				choices := make([]mila.SelectOption, 0, len(workingAppearanceSlots))
				for _, slot := range workingAppearanceSlots {
					choices = append(choices, mila.SelectOption{ID: workingIDs[slot], Label: workCopy(c.Locale(), fmt.Sprintf("Title%d", slot))})
				}
				ui.Column(c).FillWidth().MaxWidth(300).MinWidth(0).Children(func() {
					c.Key("activity-choice")

					mila.Select(c, &d.Activity, choices, mila.SelectOptions{Label: workCopy(c.Locale(), "AppearanceSettings")})
				})
			})
		}
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
			mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: workCopy(c.Locale(), "ReduceMotion")})
			if workingHasReadings(index) {
				mila.Checkbox(c, &d.Live, mila.CheckboxOptions{Label: workCopy(c.Locale(), "AutoUpdate")})
			}
		})
		if workingHasReadings(index) {
			c.Key("data-settings")
			ui.Collapsible(c, workCopy(c.Locale(), "DataSettings"), &d.DataOpen, func() {
				ui.Column(c).FillWidth().MinWidth(0).Gap(12).Padding(12, 0, 0).Children(func() {
					ui.Row(c).Wrap().Gap(16).Children(func() {
						mila.Checkbox(c, &d.All, mila.CheckboxOptions{Label: workCopy(c.Locale(), "AllMetrics")})
						mila.Checkbox(c, &d.Unknown, mila.CheckboxOptions{Label: workCopy(c.Locale(), "UnknownMetrics")})
					})
					ui.Row(c).Wrap().Gap(8).Children(func() {
						c.Key("update-readings")
						mila.Button(c, workCopy(c.Locale(), "UpdateReadings"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).OnClick(func() { d.Updated = !d.Updated })
						c.Key("reset-readings")
						mila.Button(c, workCopy(c.Locale(), "ResetReadings"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).OnClick(func() { d.Tick, d.Updated = 0, false; d.nextTick = time.Time{} })
					})
				})
			})
		}
	})
}
