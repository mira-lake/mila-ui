package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var terrainIDs = []string{"terrain-week", "terrain-tokens", "terrain-top", "terrain-states"}

func terrainCopy(language, key string) string { return galleryText(language, "terrain"+key) }

type terrainFamily struct{ Forms [4]*terrainDemo }
type terrainDemo struct {
	Chart          terrain.ActivityTerrainState
	Metric, Status int
	Reduced        bool
	locale         string
	initialized    bool
	code           exampleCodeCache[terrainSourceKey]
}
type terrainSourceKey struct {
	Form, Metric, Status int
	Reduced              bool
	Locale               string
}

func (f *terrainFamily) form(index int) *terrainDemo {
	if f.Forms[index] == nil {
		f.Forms[index] = &terrainDemo{}
	}
	return f.Forms[index]
}

const terrainFirstDay, terrainMissingInterval = 14, 11

func terrainDayLabels(language string) (days [7]string) {
	for day := range days {
		days[day] = terrainCopy(language, fmt.Sprintf("Day%d", day))
	}
	return days
}

func (d *terrainDemo) adopt(index int, language string) {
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
			if d.Metric == 1 {
				value = math.Round(value*.026 + float64(hour%4))
			}
			if d.Metric == 2 {
				value = math.Round(value * .003 * float64((hour+day)%5))
			}
			if index == 1 {
				value *= 1600
			}
			if d.Status == 3 {
				value = 0
			}
			hours = append(hours, terrain.TerrainHour{ID: fmt.Sprintf("2026-09-%02dT%02d", terrainFirstDay+day, hour), Day: day, Hour: hour, Value: value})
		}
	}
	if err := d.Chart.Replace(days, hours); err != nil {
		panic(err)
	}
	if !d.initialized {
		d.Chart.TopView = index == 2
	}
	d.initialized, d.locale = true, language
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

func (d *terrainDemo) options(index int, c *ui.Context) terrain.ActivityTerrainOptions {
	unit := terrainCopy(c.Locale(), []string{"Sessions", "Deploys", "Errors"}[d.Metric])
	if index == 1 {
		unit = "tokens"
	}
	o := terrain.ActivityTerrainOptions{Label: terrainCopy(c.Locale(), "ChartLabel"), Unit: unit, ShowSummary: index != 2, ReduceMotion: d.Reduced, FormatValue: terrainQuantity}
	if index == 0 {
		o.LeadingControls = func(c *ui.Context) { d.metricChoices(c, index) }
	}
	if index == 3 {
		o.Loading = d.Status == 1
		if d.Status == 2 {
			o.Error = terrainCopy(c.Locale(), "Failed")
		}
	}
	return o
}

func renderTerrain(c *ui.Context, index int, d *terrainDemo) {
	if !d.initialized || d.locale != c.Locale() {
		d.adopt(index, c.Locale())
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
		ui.Text(c, terrainCopy(c.Locale(), "Heading")).FontSize(18).FontWeight(600).TextColor(c.Theme().Text)
		ui.Text(c, terrainCopy(c.Locale(), "Period")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
		c.Key("terrain")
		terrain.ActivityTerrain(c, &d.Chart, d.options(index, c))
	})
}

func (d *terrainDemo) source(index int, language string) string {
	return d.code.get(terrainSourceKey{index, d.Metric, d.Status, d.Reduced, language}, func() string {
		unit := terrainCopy(language, []string{"Sessions", "Deploys", "Errors"}[d.Metric])
		color := "ui.Color{}"
		if index == 1 {
			unit = "tokens"
		}
		dayLabels := terrainDayLabels(language)
		days := make([]string, len(dayLabels))
		for i, day := range dayLabels {
			days[i] = fmt.Sprintf("%q", day)
		}
		fixture := ""
		if index == 3 && d.Status == 3 {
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
			extra = "chart.TopView = true\n"
		}
		status := ""
		if index == 0 {
			status = "    LeadingControls: drawMetricChoices, // Host-owned native metric choices.\n"
		}
		if index == 3 {
			status = fmt.Sprintf("    Loading: %t, Error: %q,\n", d.Status == 1, map[bool]string{true: terrainCopy(language, "Failed")}[d.Status == 2])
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
terrain.ActivityTerrain(c, &chart, terrain.ActivityTerrainOptions{
    Label: %q, Unit: %q, Color: %s,
    ShowSummary: %t, ReduceMotion: %t, FormatValue: formatQuantity,
%s    OnSelect: func(hour terrain.TerrainHour) { openHour(hour.ID) },
})`, strings.Join(days, ", "), fixture, extra, terrainCopy(language, "ChartLabel"), unit, color, index != 2, d.Reduced, status)
	})
}

func (s *State) terrainSections(index int) []documentSection {
	d := s.Terrains.form(index)
	return []documentSection{{ID: "usage", Title: terrainCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		o := documentExampleOptions{ID: terrainIDs[index], Label: terrainCopy(c.Locale(), "Usage"), Code: d.source(index, c.Locale()), Preview: func() { renderTerrain(c, index, d) }, Settings: func() {
			ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
				checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: terrainCopy(c.Locale(), "ReduceMotion")})
				if index == 3 {
					for status, key := range []string{"Loaded", "Loading", "Error", "Zero"} {
						button.Button(c, terrainCopy(c.Locale(), key), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(func() { d.Status = status; d.adopt(index, c.Locale()) })
					}
				}
			})
		}}
		if d.Chart.Selected != "" {
			o.Feedback = func() {
				ui.Text(c, terrainCopy(c.Locale(), "Selected")+d.Chart.Selected).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			}
		}
		s.documentExample(c, o)
	}}, {ID: "contract", Title: terrainCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, terrainCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}

func terrainCatalogEntry(index int) CatalogEntry {
	id := terrainIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 384 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "活动地形", Category: "数据展示", Topic: "activity-terrain", sourceFile: "activity_terrain.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.terrainSections(index) {
			section.Body(c, size.ContentWidth)
		}
	}, sections: func(s *State) []documentSection { return s.terrainSections(index) }}
}

func (d *terrainDemo) metricChoices(c *ui.Context, index int) {

	seg := ui.SegmentedBase(c, &d.Metric, 3)
	seg.Track.Wrap().Gap(2).Padding(3).Radius(18).Background(c.Theme().Surface).Border(1, c.Theme().Border.Alpha(.4)).Label(terrainCopy(c.Locale(), "Metric")).OnChange(func() { d.adopt(index, c.Locale()) }).Children(func() {
		for i, key := range []string{"Sessions", "Deploys", "Errors"} {
			label := terrainCopy(c.Locale(), key)
			item := seg.Segment(i).Padding(6, 12).Radius(15).Label(label).FontSize(theme.TokensOf(c).Typography.Body)
			if d.Metric == i {
				item.Background(c.Theme().Background).TextColor(c.Theme().Text).FontWeight(500)
			} else {
				item.TextColor(c.Theme().TextMuted)
			}
			item.Children(func() { ui.Text(c, label) })
		}
	})
}
