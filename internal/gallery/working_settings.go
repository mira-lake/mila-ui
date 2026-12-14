package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func workingSettingGroup(label string, body func()) {
	tok := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Role(ui.RoleGroup).Label(label).Children(func() {
		ui.Text(label).Style(paintutil.CaptionSize(tok), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
		body()
	})
}

func workingChoice(label string, selected func() bool, choose func()) ui.Element {
	if selected == nil {
		return button.Button(label, button.Options{Style: button.Style{Size: button.Small, Variant: button.Neutral}}).OnClick(choose)
	}
	var out ui.Element
	ui.DynamicOn(func() button.Variant {
		if selected() {
			return button.Primary
		}
		return button.Neutral
	}, func(v button.Variant) {
		out = button.Button(label, button.Options{Style: button.Style{Size: button.Small, Variant: v}}).OnClick(choose)
	})
	return out
}

func workingAppearanceOptions(locale string) []picker.SelectOption {
	choices := make([]picker.SelectOption, 0, len(workingAppearanceSlots))
	for _, slot := range workingAppearanceSlots {
		choices = append(choices, picker.SelectOption{ID: workingIDs[slot], Label: workCopy(locale, fmt.Sprintf("Title%d", slot))})
	}
	return choices
}

func (d *workingBarDemo) settings(index int) {
	locale := ui.Current().Locale()
	edits := d.edits()
	toggle := func(key string, field *bool) {
		checked := ui.NewSignal(*field)
		checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str(workCopy(locale, key))}).OnChange(func() {
			*field = checked.Peek()
			edits.Notify()
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(16)).Children(func() {
		title, labels := "ExecutionSettings", workingModeLabels[:4]
		if workingHasReadings(index) {
			labels = workingModeLabels
		}
		if index == 10 || index == 12 {
			title, labels = "PhaseSettings", []string{"Running", "Thinking", "Resting"}
		}
		workingSettingGroup(workCopy(locale, title), func() {
			ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
				for mode, key := range labels {
					workingChoice(workCopy(locale, key), func() bool {
						edits.Get()
						return !d.Empty && d.Mode == mode
					}, func() { d.setMode(mode) }).Key(key)
				}
			})
		})
		if workingHasReadings(index) {
			workingSettingGroup(workCopy(locale, "ConnectionSettings"), func() {
				ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
					for disconnected, key := range []string{"Connected", "Disconnected"} {
						offline := disconnected == 1
						workingChoice(workCopy(locale, key), func() bool {
							edits.Get()
							return d.Disconnected == offline
						}, func() {
							d.Disconnected = offline
							edits.Notify()
						}).Key(key)
					}
				})
			})
			workingSettingGroup(workCopy(locale, "RoundSettings"), func() {
				ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
					workingChoice(workCopy(locale, "Empty"), func() bool {
						edits.Get()
						return d.Empty
					}, func() {
						d.Empty = true
						edits.Notify()
					}).Key("empty")
					workingChoice(workCopy(locale, "BeginRound"), nil, d.beginRound).Key("begin-round")
				})
			})
			label := workCopy(locale, "AppearanceSettings")
			workingSettingGroup(label, func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(300), s.MinWidth(0)).Children(func() {
					activity := ui.NewSignal(d.Activity)
					picker.Select(activity, workingAppearanceOptions(locale), picker.SelectOptions{
						Label: prop.Str(label),
						OnChange: func() {
							d.Activity = activity.Peek()
							edits.Notify()
						},
					}).Key("activity-choice")
				})
			})
		}
		ui.Row().Style(s.Wrap(true), s.Gap(16), s.Align(s.Center)).Children(func() {
			toggle("ReduceMotion", &d.Reduced)
			if workingHasReadings(index) {
				toggle("AutoUpdate", &d.Live)
			}
		})
		if workingHasReadings(index) {
			if d.DataOpen == nil {
				d.DataOpen = ui.NewSignal(false)
			}
			ui.Collapsible(workCopy(locale, "DataSettings"), d.DataOpen, func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12), s.Padding(12, 0, 0)).Children(func() {
					ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(func() {
						toggle("AllMetrics", &d.All)
						toggle("UnknownMetrics", &d.Unknown)
					})
					ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
						opts := button.Options{Style: button.Style{Size: button.Small}}
						button.Button(workCopy(locale, "UpdateReadings"), opts).Key("update-readings").OnClick(func() {
							d.Updated = !d.Updated
							edits.Notify()
						})
						button.Button(workCopy(locale, "ResetReadings"), opts).Key("reset-readings").OnClick(d.resetReadings)
					})
				})
			}).Key("data-settings")
		}
	})
}
