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

func terrainCopy(language, key string) string { return galleryText(language, "terrain"+key) }

type terrainFamily struct{ Forms, Modules [4]*terrainDemo }
type terrainDemo struct {
	Chart       terrain.ActivityTerrainState
	Metric      *ui.Signal[string]
	Status      *ui.Signal[int]
	Reduced     *ui.Signal[bool]
	selected    *ui.Signal[string]
	initialized bool
	code        exampleCodeCache
}
type terrainSourceKey struct {
	Form, Status int
	Metric       string
	Reduced      bool
	Locale       string
}

func newTerrainDemo() *terrainDemo {
	return &terrainDemo{
		Metric: ui.NewSignal("Sessions"), Status: ui.NewSignal(0), Reduced: ui.NewSignal(false), selected: ui.NewSignal(""),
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

func (d *terrainDemo) adopt(index int, language string) {
	metric, zero := d.Metric.Peek(), d.Status.Peek() == 3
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
	lang := ui.Current().Locale()
	o := terrain.ActivityTerrainOptions{
		ShowSummary: index != 2,
		Unit:        prop.Str(terrainCopy(lang, "Sessions")),
		FormatValue: terrainQuantity,
		OnSelect:    func(hour terrain.TerrainHour) { d.selected.Set(hour.ID) },
	}
	switch index {
	case 0:
		o.Unit = func() string { return terrainCopy(lang, d.Metric.Get()) }
		o.LeadingControls = d.metricChoices
	case 1:
		o.Unit = prop.Str("tokens")
	case 3:
		o.Loading = func() bool { return d.Status.Get() == 1 }
		o.Error = func() string {
			if d.Status.Get() == 2 {
				return terrainCopy(lang, "Failed")
			}
			return ""
		}
	}
	return o
}

func renderTerrain(index int, d *terrainDemo) {
	c := ui.Current()
	lang := c.Locale()
	type data struct {
		metric string
		zero   bool
	}
	readers.WatchSnapshot(func() data { return data{d.Metric.Get(), d.Status.Get() == 3} }, func(_, _ data) { d.adopt(index, lang) })
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
		ui.Text(terrainCopy(lang, "Heading")).Style(theme.TextRoleStyle(theme.TextSection), style.TextColor(style.Palette.Text))
		ui.Text(terrainCopy(lang, "Period")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
		var root ui.Element
		galleryWithReduced(d.Reduced, func() {
			root = terrain.ActivityTerrain(&d.Chart, d.options(index)).Label(terrainCopy(lang, "ChartLabel"))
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

func (d *terrainDemo) source(index int, language string) string {
	cacheKey := terrainSourceKey{index, d.Status.Get(), d.Metric.Get(), d.Reduced.Get(), language}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		unit := terrainCopy(language, d.Metric.Get())
		if index == 1 {
			unit = "tokens"
		}
		dayLabels := terrainDayLabels(language)
		days := make([]string, len(dayLabels))
		for i, day := range dayLabels {
			days[i] = fmt.Sprintf("%q", day)
		}
		fixture := ""
		if index == 3 && d.Status.Get() == 3 {
			fixture = fmt.Sprintf(`var hours []terrain.TerrainHour
for day := range days {
    for hour := 0; hour < 24; hour++ {
        if (day*24+hour)%%%d == 0 {
            continue
        }
        hours = append(hours, terrain.TerrainHour{
            ID: fmt.Sprintf("2026-09-%%02dT%%02d", %d+day, hour), Day: day, Hour: hour, Value: 0,
        })
    }
}
`, terrainMissingInterval, terrainFirstDay)
		}
		var extra string
		if index == 2 {
			extra = "chart.SetTopView(true)\n"
		}
		status := ""
		unitOption := fmt.Sprintf("Unit: prop.Str(%q)", unit)
		if index == 0 {
			extra = fmt.Sprintf("unit := ui.NewSignal(%q)\n", unit)
			unitOption = "Unit: unit.Get"
			status = "    LeadingControls: drawMetricChoices, // Update unit when the host adopts another metric.\n"
		}
		if index == 3 {
			loadStr := "prop.False"
			if d.Status.Get() == 1 {
				loadStr = "prop.True"
			}
			status = fmt.Sprintf("    Loading: %s, Error: prop.Str(%q),\n", loadStr, map[bool]string{true: terrainCopy(language, "Failed")}[d.Status.Get() == 2])
		}
		call := fmt.Sprintf(`terrain.ActivityTerrain(&chart, terrain.ActivityTerrainOptions{
    %s,
    ShowSummary: %t, FormatValue: formatQuantity,
%s    OnSelect: func(hour terrain.TerrainHour) { openHour(hour.ID) },
}).Label(%q)`, unitOption, index != 2, status, terrainCopy(language, "ChartLabel"))
		if d.Reduced.Get() {
			call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
		}
		return fmt.Sprintf(`// Retain chart on the window model. Adopt host snapshots outside rendering.
var chart terrain.ActivityTerrainState
days := [7]string{%s}
// Each known hour supplies its original ID, Day (0–6), Hour (0–23) and Value.
// Omitted coordinates remain unknown; explicit zero means no activity.
%sif err := chart.Replace(days, hours); err != nil {
    return err
}
%s
// In the view; the host owns timezone aggregation and real data reads.
%s`, strings.Join(days, ", "), fixture, extra, call)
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
					if index == 3 {
						for status, key := range []string{"Loaded", "Loading", "Error", "Zero"} {
							button.Button(terrainCopy(c.Locale(), key), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(func() { d.Status.Set(status) })
						}
					}
				})
			},
			Feedback: func() { chartSelectionFeedback(d.selected, terrainCopy(ui.Current().Locale(), "Selected")) },
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
	}
}

func terrainCatalogEntry(index int) CatalogEntry {
	id := terrainIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 384 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "活动地形", Category: "数据展示", Topic: "activity-terrain", Guide: "terrain", sourceFile: "activity_terrain.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.terrainSections(index), size.ContentWidth)
	}, sections: func(s *State) documentDetail { return s.terrainSections(index) }}
}

func (d *terrainDemo) metricChoices() {
	c := ui.Current()
	keys := []string{"Sessions", "Deploys", "Errors"}
	opts := make([]segmented.SegmentOption, len(keys))
	for i, key := range keys {
		opts[i] = segmented.SegmentOption{ID: key, Label: terrainCopy(c.Locale(), key)}
	}
	galleryWithReduced(d.Reduced, func() {
		segmented.Segmented(d.Metric, opts, segmented.Options{
			Label: func() string { return terrainCopy(c.Locale(), "Metric") }, Size: button.Small,
		})
	})
}
