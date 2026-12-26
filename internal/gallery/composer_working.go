package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/working"
)

type composerWorkingReading struct {
	id      string
	visible bool
}

type composerWorkingReadingList struct {
	rows  []composerWorkingReading
	order reorderlist.State
}

type composerWorkingDetailGroup struct {
	key      string
	readings composerWorkingReadingList
}

type composerWorkingMetricsCacheKey struct {
	locale string
	model  string
	effort string
	fresh  bool
	tick   int
}

type composerWorkingSettings struct {
	mode          string // "workbench" (default) or "minimal"
	showActivity  bool
	data          workingBarDemo
	inline        composerWorkingReadingList
	details       []*composerWorkingDetailGroup
	detailOrder   reorderlist.State
	model, effort string
	cachedKey     composerWorkingMetricsCacheKey
	cachedValid   bool
	cachedMetrics []working.Metric
}

func newComposerWorkingSettings() *composerWorkingSettings {
	d := &composerWorkingSettings{
		mode:         "workbench",
		showActivity: true,
		data:         workingBarDemo{Activity: workingIDs[0]},
		inline:       composerWorkingReadingList{rows: []composerWorkingReading{{"elapsed", true}, {"total", true}, {"speed", false}}},
	}
	for i, id := range workingMetricIDs {
		if id != "elapsed" && id != "total" && id != "speed" {
			d.inline.rows = append(d.inline.rows, composerWorkingReading{id: id})
		}
		key := workingMetricGroupKeys[i]
		if len(d.details) == 0 || d.details[len(d.details)-1].key != key {
			d.details = append(d.details, &composerWorkingDetailGroup{key: key})
		}
		group := d.details[len(d.details)-1]
		group.readings.rows = append(group.readings.rows, composerWorkingReading{id: id, visible: true})
	}
	return d
}

var defaultComposerWorkingSnapshot = newComposerWorkingSettings()

func (d *composerWorkingSettings) isDefault() bool {
	if d == nil {
		return true
	}
	def := defaultComposerWorkingSnapshot
	if d.mode != def.mode || d.showActivity != def.showActivity {
		return false
	}
	if d.data.Activity != def.data.Activity || d.data.Reduced != def.data.Reduced {
		return false
	}
	if !workingReadingRowsEqual(d.inline.rows, def.inline.rows) {
		return false
	}
	if len(d.details) != len(def.details) {
		return false
	}
	for i := range d.details {
		if d.details[i].key != def.details[i].key || !workingReadingRowsEqual(d.details[i].readings.rows, def.details[i].readings.rows) {
			return false
		}
	}
	return true
}

func workingReadingRowsEqual(a, b []composerWorkingReading) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (d *composerWorkingSettings) snapshot(locale string) working.MetricsSnapshot {
	snapshot := d.data.options(5, locale).Snapshot
	if snapshot.Metrics != nil {
		cloned := make([]working.Metric, len(snapshot.Metrics))
		copy(cloned, snapshot.Metrics)
		snapshot.Metrics = cloned
	}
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

func formatTurnElapsed(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	return fmt.Sprintf("%dm %02ds", seconds/60, seconds%60)
}

type composerWorkingMetrics struct {
	working.MetricsOptions
	Snapshot working.MetricsSnapshot
	Slot     working.MetricsRef
}

func (d *composerWorkingSettings) metrics(locale string, ref working.MetricsRef, terminal bool, outcome string, compact bool) composerWorkingMetrics {
	return d.metricsForTurn(locale, ref, terminal, outcome, compact, false, 0)
}

func (d *composerWorkingSettings) metricsForTurn(locale string, ref working.MetricsRef, terminal bool, outcome string, compact, fresh bool, tick int) composerWorkingMetrics {
	normalizedTick := max(0, tick)
	key := composerWorkingMetricsCacheKey{
		locale: locale,
		model:  d.model,
		effort: d.effort,
		fresh:  fresh,
		tick:   normalizedTick,
	}
	snapshot := d.data.options(5, locale).Snapshot
	if !d.cachedValid || d.cachedKey != key {
		derived := d.snapshot(locale).Metrics
		if fresh {
			delta, speed := 0, 38
			if normalizedTick > 0 {
				delta, speed = workingSimulatedOutput(normalizedTick)
			}
			elapsed := formatTurnElapsed(normalizedTick)
			input := 1800
			read := 1200
			write := input - read
			output := 120 + delta
			reasoning := 60 + delta/2
			total := input + output
			speedText := fmt.Sprintf("≈ %d", speed)
			hitText := fmt.Sprintf("%.1f", float64(read)*100/float64(input))
			for i := range derived {
				m := &derived[i]
				switch m.ID {
				case "elapsed":
					m.Value, m.Compact = elapsed, elapsed
				case "total":
					m.Value, m.Compact = workingInteger(total), fmt.Sprintf("%.1fk", float64(total)/1000)
				case "speed":
					m.Value, m.Compact = speedText, speedText
				case "hit":
					m.Value, m.Compact = hitText, hitText
				case "first":
					m.Value, m.Compact = "0.5", "0.5"
				case "input":
					m.Value, m.Compact = workingInteger(input), fmt.Sprintf("%.1fk", float64(input)/1000)
				case "read":
					m.Value, m.Compact = workingInteger(read), fmt.Sprintf("%.1fk", float64(read)/1000)
				case "write":
					m.Value, m.Compact = workingInteger(write), fmt.Sprint(write)
				case "output":
					m.Value, m.Compact = workingInteger(output), fmt.Sprintf("%.1fk", float64(output)/1000)
				case "reasoning":
					m.Value, m.Compact = workingInteger(reasoning), fmt.Sprintf("%.1fk", float64(reasoning)/1000)
				}
			}
		} else if normalizedTick > 0 {
			for i := range derived {
				if derived[i].ID == working.MetricIDElapsed {
					elapsed := formatTurnElapsed(workingSeedSeconds + normalizedTick)
					derived[i].Value, derived[i].Compact = elapsed, elapsed
					break
				}
			}
		}
		d.cachedKey = key
		d.cachedValid = true
		d.cachedMetrics = derived
	}
	snapshot.Metrics = d.cachedMetrics
	snapshot.Ref, snapshot.Terminal, snapshot.Outcome = ref, terminal, outcome
	// An empty non-nil list suppresses inline readings while retaining Details.
	ids := make([]string, 0, len(d.inline.rows))
	if !compact {
		ids = d.inline.appendVisible(ids)
	}
	detailIDs := make([]string, 0, len(snapshot.Metrics))
	for _, group := range d.details {
		detailIDs = group.readings.appendVisible(detailIDs)
	}
	return composerWorkingMetrics{
		MetricsOptions: working.MetricsOptions{IDs: ids, DetailIDs: detailIDs},
		Snapshot:       snapshot,
		Slot:           ref,
	}
}

func (d *composerWorkingReadingList) appendVisible(ids []string) []string {
	for _, row := range d.rows {
		if row.visible {
			ids = append(ids, row.id)
		}
	}
	return ids
}

func (d *composerWorkingReadingList) render(label string, metrics []working.Metric, reduced func() bool, tray *composerTopTray) {
	// The action slot may remount as groups move. Keep each reading's
	// switch with its owner across those changes.
	items := make([]reorderlist.Item, len(d.rows))
	for index, row := range d.rows {
		on := ui.NewSignal(row.visible)
		ui.Watch(on.Get, func(value, _ bool) {
			for i := range d.rows {
				if d.rows[i].id == row.id && d.rows[i].visible != value {
					d.rows[i].visible = value
					tray.changed.Notify()
					break
				}
			}
		})
		title := row.id
		for _, m := range metrics {
			if m.ID == row.id {
				title = m.Label
				break
			}
		}
		items[index] = reorderlist.Item{
			ID: row.id, Revision: 1, Title: title,
			Actions: func() {
				galleryWithReduced(reduced, func() {
					toggle.Switch(on, toggle.SwitchOptions{Label: prop.Str(label + " · " + title)}).Key("visible")
				})
			},
		}
	}
	order := ui.NewSignal(false)
	galleryWithReduced(reduced, func() {
		reorderlist.List(&d.order, func() []reorderlist.Item { order.Get(); return items }, reorderlist.Options{
			Surface: reorderlist.SurfaceInset, DragHandle: reorderlist.HandleRow,
			Label: prop.Str(label), HideNumbers: true, Compact: true,
			OnReorder: func(m reorderlist.Move) {
				d.rows = reorderlist.MoveSlice(d.rows, m.From, m.To)
				items = reorderlist.MoveSlice(items, m.From, m.To)
				order.Notify()
				tray.changed.Notify()
			},
		})
	}, s.Width(s.Fill), s.MinWidth(0))
}

func (d *composerWorkingSettings) render(tray *composerTopTray) {
	c := ui.Current()

	mode := ui.NewSignal(d.mode)
	show := ui.NewSignal(d.showActivity)
	activity := ui.NewSignal(d.data.Activity)
	reduced := ui.NewSignal(d.data.Reduced)
	type appearance struct {
		mode, activity string
		show, reduced  bool
	}
	readers.WatchAny(func() any { return appearance{mode.Get(), activity.Get(), show.Get(), reduced.Get()} }, func(next, _ any) {
		v := next.(appearance)
		if v == (appearance{d.mode, d.data.Activity, d.showActivity, d.data.Reduced}) {
			return
		}
		d.mode, d.data.Activity, d.showActivity, d.data.Reduced = v.mode, v.activity, v.show, v.reduced
		tray.changed.Notify()
	})
	ui.Column().Key("working-display-settings").Style(s.Width(s.Fill), s.MaxWidth(720), s.MinWidth(0), s.Gap(18)).Children(func() {
		modeLabel := liveText(composerRailCopy, "WorkingModeLabel")
		workingSettingGroup(modeLabel, func() {
			segmented.Segmented(mode, func() []segmented.SegmentOption {
				locale := c.Locale()
				return []segmented.SegmentOption{
					{ID: "minimal", Label: composerRailCopy(locale, "WorkingModeMinimal")},
					{ID: "workbench", Label: composerRailCopy(locale, "WorkingModeWorkbench")},
				}
			}, segmented.Options{
				Label: modeLabel,
				Size:  button.Small,
			}).Key("working-mode-seg")
		})
		appearanceLabel := liveText(workCopy, "AppearanceSettings")
		workingSettingGroup(appearanceLabel, func() {
			showLabel := liveText(composerRailCopy, "WorkingShowActivity")
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Text(showLabel).Style(paintutil.LabelSize(theme.TokensOf()), s.TextColor(s.Palette.Text), s.SingleLine(true))

				galleryWithReduced(reduced, func() {
					toggle.Switch(show, toggle.SwitchOptions{
						Label: showLabel,
					}).Key("show-activity")
				})
			})

			picker.Select(activity, func() []picker.SelectOption { return workingAppearanceOptions(c.Locale()) }, picker.SelectOptions{
				Label: appearanceLabel,
			}).Disabled(inverted(show)).Key("activity")

			checkbox.Checkbox(reduced, checkbox.Options{Label: liveText(workCopy, "ReduceMotion")}).Key("reduce-motion")
		})
		ui.Show(textDiffers(mode, "minimal"), func() {
			ui.DynamicOn(c.Locale, func(locale string) {
				metrics := d.snapshot(locale).Metrics
				inlineLabel := composerRailCopy(locale, "InlineReadings")

				workingSettingGroup(inlineLabel, func() {
					d.inline.render(inlineLabel, metrics, reduced.Get, tray)
				})

				workingSettingGroup(composerRailCopy(locale, "DetailGroupOrder"), func() {
					order := ui.NewSignal(false)
					groups := make(map[string]*composerWorkingDetailGroup, len(d.details))
					for _, g := range d.details {
						groups[g.key] = g
					}
					items := func() []reorderlist.Item {
						order.Get()
						details := d.details
						items := make([]reorderlist.Item, len(details))
						for i, group := range details {
							items[i] = reorderlist.Item{ID: group.key, Title: workCopy(locale, group.key)}
						}
						return items
					}
					galleryWithReduced(reduced, func() {
						reorderlist.List(&d.detailOrder, items, reorderlist.Options{
							Surface: reorderlist.SurfaceInset, DragHandle: reorderlist.HandleRow,
							Label: prop.Str(composerRailCopy(locale, "DetailGroupOrder")), HideNumbers: true, Compact: true,
							OnReorder: func(m reorderlist.Move) {
								d.details = reorderlist.MoveSlice(d.details, m.From, m.To)
								order.Notify()
								tray.changed.Notify()
							},
						})
					}, s.Width(s.Fill), s.MinWidth(0))
					ui.For(func() []string {
						order.Get()
						keys := make([]string, len(d.details))
						for i, group := range d.details {
							keys[i] = group.key
						}
						return keys
					}, stringKey, func(key string) {
						group := groups[key]
						label := workCopy(locale, group.key)
						workingSettingGroup(label, func() {
							group.readings.render(label, metrics, reduced.Get, tray)
						})
					})
				})
				tray.renderUtilitySettings(locale)
			})
		})
	})
}
