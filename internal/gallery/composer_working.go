package gallery

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/ui/working"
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
	if !slices.Equal(d.inline.rows, def.inline.rows) {
		return false
	}
	if len(d.details) != len(def.details) {
		return false
	}
	for i := range d.details {
		if d.details[i].key != def.details[i].key || !slices.Equal(d.details[i].readings.rows, def.details[i].readings.rows) {
			return false
		}
	}
	return true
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

func formatTurnElapsed(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	return fmt.Sprintf("%dm %02ds", seconds/60, seconds%60)
}

func (d *composerWorkingSettings) metrics(locale string, ref working.MetricsRef, terminal bool, outcome string, compact bool) working.MetricsOptions {
	return d.metricsForTurn(locale, ref, terminal, outcome, compact, false, 0)
}

func (d *composerWorkingSettings) metricsForTurn(locale string, ref working.MetricsRef, terminal bool, outcome string, compact, fresh bool, tick int) working.MetricsOptions {
	normalizedTick := 0
	if fresh && tick > 0 {
		normalizedTick = tick
	}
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
	return working.MetricsOptions{Snapshot: snapshot, Slot: ref, IDs: ids, DetailIDs: detailIDs}
}

func (d *composerWorkingReadingList) appendVisible(ids []string) []string {
	for _, row := range d.rows {
		if row.visible {
			ids = append(ids, row.id)
		}
	}
	return ids
}

func (d *composerWorkingReadingList) render(c *ui.Context, label string, metrics []working.Metric, reduceMotion bool) {
	items := make([]reorderlist.Item, len(d.rows))
	for i := range d.rows {
		row := &d.rows[i]
		title := row.id
		if j := slices.IndexFunc(metrics, func(m working.Metric) bool { return m.ID == row.id }); j >= 0 {
			title = metrics[j].Label
		}
		items[i] = reorderlist.Item{
			ID: row.id, Title: title,
			Actions: func(c *ui.Context) {
				c.Key("visible")
				toggle.Switch(c, &row.visible, toggle.SwitchOptions{Label: label + " · " + title, ReduceMotion: reduceMotion})
			},
		}
	}
	reorderlist.List(c, &d.order, items, reorderlist.Options{
		Surface: reorderlist.SurfaceInset, DragHandle: reorderlist.HandleRow,
		Label: label, HideNumbers: true, Compact: true, ReduceMotion: reduceMotion,
		OnReorder: func(m reorderlist.Move) {
			d.rows = reorderlist.MoveSlice(d.rows, m.From, m.To)
		},
	})
}

func (d *composerWorkingSettings) render(c *ui.Context, tray *composerTopTray) {
	locale := c.Locale()
	c.Key("working-display-settings")
	ui.Column(c).FillWidth().MaxWidth(720).MinWidth(0).Gap(18).Children(func() {
		workingSettingGroup(c, composerRailCopy(locale, "WorkingModeLabel"), func() {
			c.Key("working-mode-seg")
			segmented.Segmented(c, &d.mode, []segmented.SegmentOption{
				{ID: "minimal", Label: composerRailCopy(locale, "WorkingModeMinimal")},
				{ID: "workbench", Label: composerRailCopy(locale, "WorkingModeWorkbench")},
			}, segmented.Options{
				Label: composerRailCopy(locale, "WorkingModeLabel"),
				Size:  button.Small,
			})
		})
		workingSettingGroup(c, workCopy(locale, "AppearanceSettings"), func() {
			showLabel := composerRailCopy(locale, "WorkingShowActivity")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, showLabel).FontSize(theme.TokensOf(c).Typography.Label).TextColor(c.Theme().Text).SingleLine()
				c.Key("show-activity")
				toggle.Switch(c, &d.showActivity, toggle.SwitchOptions{
					Label:        showLabel,
					ReduceMotion: d.data.Reduced,
				})
			})
			c.Key("activity")
			picker.Select(c, &d.data.Activity, workingAppearanceOptions(locale), picker.SelectOptions{
				Label:    workCopy(locale, "AppearanceSettings"),
				Disabled: !d.showActivity,
			})
			c.Key("reduce-motion")
			checkbox.Checkbox(c, &d.data.Reduced, checkbox.Options{Label: workCopy(locale, "ReduceMotion")})
		})
		if d.mode == "minimal" {
			return
		}
		metrics := d.snapshot(locale).Metrics
		inlineLabel := composerRailCopy(locale, "InlineReadings")
		c.Key("inline-readings")
		workingSettingGroup(c, inlineLabel, func() {
			d.inline.render(c, inlineLabel, metrics, d.data.Reduced)
		})
		c.Key("detail-groups")
		workingSettingGroup(c, composerRailCopy(locale, "DetailGroupOrder"), func() {
			items := make([]reorderlist.Item, len(d.details))
			for i, group := range d.details {
				items[i] = reorderlist.Item{ID: group.key, Title: workCopy(locale, group.key)}
			}
			reorderlist.List(c, &d.detailOrder, items, reorderlist.Options{
				Surface: reorderlist.SurfaceInset, DragHandle: reorderlist.HandleRow,
				Label: composerRailCopy(locale, "DetailGroupOrder"), HideNumbers: true, Compact: true, ReduceMotion: d.data.Reduced,
				OnReorder: func(m reorderlist.Move) {
					d.details = reorderlist.MoveSlice(d.details, m.From, m.To)
				},
			})
			for _, group := range d.details {
				c.Key(group.key)
				label := workCopy(locale, group.key)
				workingSettingGroup(c, label, func() {
					group.readings.render(c, label, metrics, d.data.Reduced)
				})
			}
		})
		tray.renderUtilitySettings(c, locale)
	})
}
