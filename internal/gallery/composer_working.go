package gallery

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/working"
)

type composerWorkingReading struct {
	id      string
	visible bool
}

type composerWorkingSettings struct {
	data          workingBarDemo
	readings      []composerWorkingReading
	order         reorderlist.State
	open          bool
	scroll        ui.ScrollState
	model, effort string
}

func newComposerWorkingSettings() *composerWorkingSettings {
	d := &composerWorkingSettings{
		readings: []composerWorkingReading{{"elapsed", true}, {"total", true}, {"speed", false}},
	}
	for _, id := range workingMetricIDs {
		if id != "elapsed" && id != "total" && id != "speed" {
			d.readings = append(d.readings, composerWorkingReading{id: id})
		}
	}
	return d
}

func (d *composerWorkingSettings) snapshot(locale string) working.MetricsSnapshot {
	snapshot := d.data.options(5, locale).Snapshot
	snapshot.Metrics = slices.Clone(snapshot.Metrics)
	for i := range snapshot.Metrics {
		m := &snapshot.Metrics[i]
		switch m.ID {
		case "model":
			m.Value = d.model
		case "thinking":
			m.Value = d.effort
			m.Known = d.effort != ""
		}
	}
	return snapshot
}

func (d *composerWorkingSettings) metrics(locale string, ref working.MetricsRef, terminal bool, outcome string, compact bool) working.MetricsOptions {
	snapshot := d.snapshot(locale)
	snapshot.Ref, snapshot.Terminal, snapshot.Outcome = ref, terminal, outcome
	// An empty non-nil list suppresses inline readings while retaining Details.
	ids := make([]string, 0, len(d.readings))
	if !compact {
		for _, row := range d.readings {
			if row.visible {
				ids = append(ids, row.id)
			}
		}
	}
	options := working.MetricsOptions{Snapshot: snapshot, Slot: ref, IDs: ids}
	if !compact {
		options.Settings = func(working.MetricsRef, string) { d.open = true }
	}
	return options
}

func (d *composerWorkingSettings) render(c *ui.Context, tray *composerTopTray) {
	locale := c.Locale()
	c.Key("working-display-settings")
	surface.Dialog(c, &d.open, surface.DialogOptions{
		Title: composerRailCopy(locale, "WorkingHeading"), Width: 600,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(18).Children(func() {
			workingSettingGroup(c, workCopy(locale, "AppearanceSettings"), func() {
				c.Key("activity")
				picker.Select(c, &d.data.Activity, workingAppearanceOptions(locale), picker.SelectOptions{
					Label: workCopy(locale, "AppearanceSettings"),
				})
				c.Key("reduce-motion")
				checkbox.Checkbox(c, &d.data.Reduced, checkbox.CheckboxOptions{Label: workCopy(locale, "ReduceMotion")})
			})
			workingSettingGroup(c, workCopy(locale, "DataSettings"), func() {
				metrics := d.snapshot(locale).Metrics
				items := make([]reorderlist.Item, 0, len(d.readings))
				for i := range d.readings {
					row := &d.readings[i]
					metricIndex := slices.IndexFunc(metrics, func(metric working.Metric) bool { return metric.ID == row.id })
					if metricIndex < 0 {
						continue
					}
					label := metrics[metricIndex].Label
					items = append(items, reorderlist.Item{
						ID: row.id, Title: label,
						Actions: func(c *ui.Context) {
							c.Key("visible")
							checkbox.Checkbox(c, &row.visible, checkbox.CheckboxOptions{
								Label: "WorkingBar · " + label, HideLabel: true,
							})
						},
					})
				}
				c.Key("reading-order")
				reorderlist.List(c, &d.order, items, reorderlist.Options{
					Label: workCopy(locale, "DataSettings"), HideNumbers: true, Compact: true,
					OnReorder: func(m reorderlist.Move) {
						row := d.readings[m.From]
						d.readings = slices.Insert(slices.Delete(d.readings, m.From, m.From+1), m.To, row)
					},
				})
			})
			tray.renderUtilitySettings(c, locale, false)
		})
	}, nil, &d.scroll)
}
