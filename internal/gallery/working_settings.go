package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

func workingSettingGroup[S ui.StringValue](label S, body func()) {
	tok := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Role(ui.RoleGroup).Label(label).Children(func() {
		ui.Text(label).Style(paintutil.CaptionSize(tok), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
		body()
	})
}

func workingChoice[S ui.StringValue](label S, selected func() bool, choose func()) ui.Element {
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
	c := ui.Current()
	edits := d.edits()
	toggle := func(key string, field *bool) {
		checked := ui.NewSignal(*field)
		checkbox.Checkbox(checked, checkbox.Options{Label: liveText(workCopy, key)}).OnChange(func() {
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
		workingSettingGroup(liveText(workCopy, title), func() {
			ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
				for mode, key := range labels {
					mode, key := mode, key
					workingChoice(liveText(workCopy, key), func() bool {
						edits.Get()
						return !d.Empty && d.Mode == mode
					}, func() { d.setMode(mode) }).Key(key)
				}
			})
		})
		if workingHasReadings(index) {
			workingSettingGroup(liveText(workCopy, "ConnectionSettings"), func() {
				ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
					for disconnected, key := range []string{"Connected", "Disconnected"} {
						offline := disconnected == 1
						key := key
						workingChoice(liveText(workCopy, key), func() bool {
							edits.Get()
							return d.Disconnected == offline
						}, func() {
							d.Disconnected = offline
							edits.Notify()
						}).Key(key)
					}
				})
			})
			workingSettingGroup(liveText(workCopy, "RoundSettings"), func() {
				ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
					workingChoice(liveText(workCopy, "Empty"), func() bool {
						edits.Get()
						return d.Empty
					}, func() {
						d.Empty = true
						edits.Notify()
					}).Key("empty")
					workingChoice(liveText(workCopy, "BeginRound"), nil, d.beginRound).Key("begin-round")
				})
			})
			label := liveText(workCopy, "AppearanceSettings")
			workingSettingGroup(label, func() {
				currentActivity := func() string {
					return workingIDs[workingAppearanceSlots[d.activityIndex(index)]]
				}
				activity := ui.NewSignal(currentActivity())
				ui.Watch(func() string {
					edits.Get()
					return currentActivity()
				}, func(next, _ string) {
					if activity.Peek() != next {
						activity.Set(next)
					}
				})
				choose := func(id string) {
					if d.Activity == id {
						return
					}
					d.Activity = id
					if activity.Peek() != id {
						activity.Set(id)
					}
					edits.Notify()
				}
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Basis(220), s.Grow(1), s.MaxWidth(260), s.MinWidth(180)).Children(func() {
						picker.Select(activity, func() []picker.SelectOption { return workingAppearanceOptions(c.Locale()) }, picker.SelectOptions{
							Label: label,
							OnChange: func() {
								choose(activity.Peek())
							},
						}).Key("activity-choice")
					})
					ui.Row().Key("activity-compare").Style(s.MinWidth(0), s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
						for i, slot := range workingAppearanceSlots {
							i, slot := i, slot
							id := workingIDs[slot]
							variant := working.ActivityVariant(i)
							title := liveText(workCopy, fmt.Sprintf("Title%d", slot))
							selected := func() bool {
								edits.Get()
								return d.activityIndex(index) == i
							}
							button.Button(title, button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Medium, IconOnly: true, Selected: selected},
								Content: func() {
									ui.Box().Style(s.Width(28), s.Height(28), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
										working.Activity(false, working.ActivityOptions{
											Variant: variant,
										})
									})
								},
							}).Key("activity-sample-" + id).OnClick(func() {
								choose(id)
							})
						}
					})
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
			ui.DynamicOn(c.Locale, func(locale string) {
				ui.Collapsible(workCopy(locale, "DataSettings"), d.DataOpen, func() {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12), s.Padding(12, 0, 0)).Children(func() {
						ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(func() {
							toggle("AllMetrics", &d.All)
							toggle("UnknownMetrics", &d.Unknown)
						})
						ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
							opts := button.Options{Style: button.Style{Size: button.Small}}
							button.Button(liveText(workCopy, "UpdateReadings"), opts).Key("update-readings").OnClick(func() {
								d.Updated = !d.Updated
								edits.Notify()
							})
							button.Button(liveText(workCopy, "ResetReadings"), opts).Key("reset-readings").OnClick(d.resetReadings)
						})
					})
				}).Key("data-settings")
			})
		}
	})
}
