package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var terrainIDs = []string{"terrain-week", "terrain-tokens", "terrain-top", "terrain-states"}

const (
	terrainLoaded = iota
	terrainLoading
	terrainFailed
	terrainZero
)

func terrainCopy(language, key string) string { return galleryText(language, "terrain"+key) }

type terrainFamily struct{ Forms, Modules [4]*terrainDemo }
type terrainDemo struct {
	Chart       terrain.ActivityTerrainState
	Metric      *ui.Signal[string]
	Status      *ui.Signal[int]
	Reduced     *ui.Signal[bool]
	selected    *ui.Signal[string]
	initialized bool
}

func newTerrainDemo() *terrainDemo {
	return &terrainDemo{
		Metric: ui.NewSignal("Sessions"), Status: ui.NewSignal(terrainLoaded), Reduced: ui.NewSignal(false), selected: ui.NewSignal(""),
	}
}
func (f *terrainFamily) form(index int) *terrainDemo {
	return terrainSlot(&f.Forms, index)
}

func terrainSlot(slots *[4]*terrainDemo, index int) *terrainDemo {
	if slots[index] == nil {
		slots[index] = newTerrainDemo()
	}
	return slots[index]
}

const terrainFirstDay, terrainMissingInterval = 14, 11

func terrainDayLabels(language string) (days [7]string) {
	for day := range days {
		days[day] = terrainCopy(language, fmt.Sprintf("Day%d", day))
	}
	return days
}

func (d *terrainDemo) zeroSnapshot(status int) bool {
	if status == terrainLoading || status == terrainFailed {
		// An in-flight or failed read keeps the last successful week.
		last := d.Chart.Summary()
		return last.KnownHours > 0 && last.ActiveHours == 0
	}
	return status == terrainZero
}

func (d *terrainDemo) adopt(index int, language string) {
	metric, zero := d.Metric.Peek(), d.zeroSnapshot(d.Status.Peek())
	days := terrainDayLabels(language)
	hours := make([]terrain.TerrainHour, 0, 168)
	for day := 0; day < 7; day++ {
		for hour := 0; hour < 24; hour++ {
			if index == 3 && (day*24+hour)%terrainMissingInterval == 0 {
				continue
			}
			// Synthetic business-hour ridges, not measured account activity.
			morning := math.Exp(-math.Pow((float64(hour)-10.5)/2.7, 2))
			afternoon := math.Exp(-math.Pow((float64(hour)-15)/2.5, 2))
			evening := math.Exp(-math.Pow((float64(hour)-21)/2.2, 2)) * .17
			weight := []float64{.91, 1, 1.13, 1.04, .83, .32, .24}[day]
			value := math.Round((.035+morning*.79+afternoon+evening)*weight*3200 + float64((day*37+hour*17)%97))
			if metric == "Deploys" {
				value = math.Round(value*.026 + float64(hour%4))
			}
			if metric == "Errors" {
				value = math.Round(value * .003 * float64((hour+day)%5))
			}
			if index == 1 {
				value *= 1600
			}
			if zero {
				value = 0
			}
			hours = append(hours, terrain.TerrainHour{ID: fmt.Sprintf("2026-09-%02dT%02d", terrainFirstDay+day, hour), Day: day, Hour: hour, Value: value})
		}
	}
	if err := d.Chart.Replace(days, hours); err != nil {
		panic(err)
	}
	if !d.initialized {
		d.Chart.SetTopView(index == 2)
	}
	d.initialized = true
	d.selected.Set(d.Chart.Selected)
}

func terrainQuantity(value float64) string {
	raw := fmt.Sprintf("%.0f", value)
	var out strings.Builder
	for i, r := range raw {
		if i > 0 && (len(raw)-i)%3 == 0 {
			out.WriteByte(',')
		}
		out.WriteRune(r)
	}
	return out.String()
}

func (d *terrainDemo) options(index int) terrain.ActivityTerrainOptions {
	c := ui.Current()
	o := terrain.ActivityTerrainOptions{
		ShowSummary: index != 2,
		Unit:        liveText(terrainCopy, "Sessions"),
		FormatValue: terrainQuantity,
		OnSelect:    func(hour terrain.TerrainHour) { d.selected.Set(hour.ID) },
	}
	switch index {
	case 0:
		o.Unit = func() string { return terrainCopy(c.Locale(), d.Metric.Get()) }
		o.LeadingControls = d.metricChoices
	case 1:
		o.Unit = prop.Str("tokens")
	case 3:
		o.LeadingControls = d.statusChoices
		o.Loading = func() bool { return d.Status.Get() == terrainLoading }
		o.Error = func() string {
			if d.Status.Get() == terrainFailed {
				return terrainCopy(c.Locale(), "Failed")
			}
			return ""
		}
	}
	return o
}

func renderTerrain(index int, d *terrainDemo) {
	c := ui.Current()
	type data struct {
		metric string
		zero   bool
		lang   string
	}
	readers.WatchAny(func() any { return data{d.Metric.Get(), d.zeroSnapshot(d.Status.Get()), c.Locale()} }, func(next, _ any) {
		k := next.(data)
		d.adopt(index, k.lang)
	})
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
		ui.Text(liveText(terrainCopy, "Heading")).Style(theme.TextRoleStyle(theme.TextSection), style.TextColor(style.Palette.Text))
		ui.Text(liveText(terrainCopy, "Period")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
		if index == 1 {
			ui.Text(liveText(terrainCopy, "FocusReadingNote")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
		}
		var root ui.Element
		galleryWithReduced(d.Reduced, func() {
			root = terrain.ActivityTerrain(&d.Chart, d.options(index)).Label(liveText(terrainCopy, "ChartLabel"))
		}, style.Width(style.Fill), style.MinWidth(0))
		// Reset and Escape can clear the selection without selecting another hour.
		pending := false
		root.ObserveInput(func(event ui.InputEvent) {
			if pending || d.selected.Peek() == "" {
				return
			}
			switch event.Kind {
			case ui.InputPointerUp, ui.InputKeyDown, ui.InputKeyUp:
				pending = true
				c.Post(func() {
					pending = false
					if root.Valid() {
						d.selected.Set(d.Chart.Selected)
					}
				})
			}
		})
	})
}

func (s *State) terrainSections(index int) documentDetail {
	slots := &s.Terrains.Forms
	if s.Browser.ModuleStageOnly {
		slots = &s.Terrains.Modules
	}
	d := terrainSlot(slots, index)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: terrainCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderTerrain(index, d)
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return terrainCopy(c.Locale(), "ReduceMotion") }})
				})
			},
			Feedback: func() { chartSelectionFeedback(d.selected, liveText(terrainCopy, "Selected")) },
		}},
		Code: compiledExample(fmt.Sprintf("ActivityTerrain-%02d", index+1)),
	}
}

func terrainCatalogEntry(index int) CatalogEntry {
	id := terrainIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 384 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "活动地形", Category: "数据展示", Topic: "activity-terrain", Guide: "terrain", sourceFile: "activity_terrain.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, sections: func(s *State) documentDetail { return s.terrainSections(index) }}
}

// Keep the actions above the status message and the variable-height summary.
func (d *terrainDemo) statusChoices() {
	for status, key := range []string{"Loaded", "Loading", "Error", "Zero"} {
		status, key := status, key
		button.Button(liveText(terrainCopy, key), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).
			OnClick(func() { d.Status.Set(status) })
	}
}

func (d *terrainDemo) metricChoices() {
	c := ui.Current()
	keys := []string{"Sessions", "Deploys", "Errors"}
	opts := func() []segmented.SegmentOption {
		locale := c.Locale()
		out := make([]segmented.SegmentOption, len(keys))
		for i, key := range keys {
			out[i] = segmented.SegmentOption{ID: key, Label: terrainCopy(locale, key)}
		}
		return out
	}
	galleryWithReduced(d.Reduced, func() {
		segmented.Segmented(d.Metric, opts, segmented.Options{
			Label: func() string { return terrainCopy(c.Locale(), "Metric") }, Size: button.Small,
		})
	})
}
