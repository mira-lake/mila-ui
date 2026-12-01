package gallery

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var heatmapIDs = []string{"heatmap-year", "heatmap-tokens", "heatmap-levels", "heatmap-colors", "heatmap-quarter", "heatmap-states"}

func heatmapCopy(language, key string) string { return galleryText(language, "heatmap"+key) }

type heatmapFamily struct{ Forms [6]*heatmapDemo }
type heatmapDemo struct {
	Chart        heatmap.ActivityHeatmapState
	Year         int
	CellSize     float32
	Reduced      bool
	Tone, Status int
	locale       string
	code         exampleCodeCache[heatmapSourceKey]
	initialized  bool
	zeroSnapshot bool
}
type heatmapSourceKey struct {
	Year, Form, Tone, Status int
	Reduced, ZeroSnapshot    bool
	CellSize                 float32
	Locale                   string
}

func (f *heatmapFamily) form(index int) *heatmapDemo {
	forms := &f.Forms
	if forms[index] == nil {
		cellSize := float32(9)
		if index == 0 || index == 1 {
			cellSize = 24
		}
		forms[index] = &heatmapDemo{Year: 2025, CellSize: cellSize}
	}
	return forms[index]
}
func heatmapDateRange(index, year int) (first, last string) {
	if index == 4 {
		return fmt.Sprintf("%d-09-01", year), fmt.Sprintf("%d-11-30", year)
	}
	return fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year)
}

func (d *heatmapDemo) adopt(index int, language string) {
	first, last := heatmapDateRange(index, d.Year)
	start, _ := time.Parse(time.DateOnly, first)
	end, _ := time.Parse(time.DateOnly, last)
	points := []heatmap.HeatmapDay{}
	rng := rand.New(rand.NewPCG(uint64(d.Year), 19))
	for date := start; !date.After(end); date = date.AddDate(0, 0, 1) {
		value := float64(1 + rng.IntN(19))
		if index == 1 {
			value *= 12000
		}
		if d.zeroSnapshot {
			value = 0
		}
		unit := heatmapCopy(language, "Activities")
		if index == 1 {
			unit = "tokens"
		}
		key := date.Format(time.DateOnly)
		exact := fmt.Sprintf("%.0f", value)
		for at := len(exact) - 3; at > 0; at -= 3 {
			exact = exact[:at] + "," + exact[at:]
		}
		points = append(points, heatmap.HeatmapDay{Date: key, Value: value, Label: fmt.Sprintf("%s · %s %s", key, exact, unit)})
	}
	if err := d.Chart.Replace(first, last, points); err != nil {
		panic(err)
	}
	d.locale = language
	d.initialized = true
}
func heatmapNumber(value float64) string {
	if value >= 1000000 {
		return fmt.Sprintf("%.2fM", value/1000000)
	}
	if value >= 1000 {
		return fmt.Sprintf("%.1fk", value/1000)
	}
	return fmt.Sprintf("%.0f", value)
}
func renderHeatmap(c *ui.Context, index int, d *heatmapDemo) {
	if !d.initialized || d.locale != c.Locale() {
		d.adopt(index, c.Locale())
	}
	unit := heatmapCopy(c.Locale(), "Activities") + fmt.Sprintf(" · %d", d.Year)
	if index == 1 {
		unit = fmt.Sprintf("tokens · %d", d.Year)
	}
	o := heatmap.ActivityHeatmapOptions{Label: heatmapCopy(c.Locale(), "ChartLabel"), Unit: unit, ShowLegend: true, ReduceMotion: d.Reduced, FormatValue: heatmapNumber, CellSize: d.CellSize}
	if index == 2 {
		o.Thresholds = [3]float64{3, 6, 10}
		o.WeekStartsOn = time.Monday
	}
	if index == 3 {
		switch d.Tone {
		case 0:
			o.Color = c.Theme().Focus
		case 1:
			o.Color = theme.TokensOf(c).Brand.Primary
		case 2:
			o.Color = ui.Hex("#9671c9")
		}
	}
	if index == 5 {
		o.Loading = d.Status == 1
		if d.Status == 2 {
			o.Error = heatmapCopy(c.Locale(), "Failed")
		}
	}
	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceControl).Children(func() {
		if index == 0 || index == 1 {
			ui.Row(c).Wrap().Gap(theme.SpaceMicro).Children(func() {
				for _, year := range []int{2025, 2024, 2023} {
					style := button.Quiet
					if d.Year == year {
						style = button.Primary
					}
					c.Key(year)
					button.Button(c, fmt.Sprint(year), button.Options{Style: button.Style{Size: button.Small, Variant: style}}).OnClick(func() {
						if d.Year != year {
							d.Year = year
							d.adopt(index, c.Locale())
						}
					})
				}
			})
		}
		c.Key("calendar")
		if index == 4 {
			ui.Column(c).FillWidth().MaxWidth(212).MinWidth(0).Children(func() { heatmap.ActivityHeatmap(c, &d.Chart, o) })
		} else if index == 2 || index == 3 || index == 5 {
			ui.Column(c).FillWidth().MaxWidth(676).MinWidth(0).Children(func() { heatmap.ActivityHeatmap(c, &d.Chart, o) })
		} else {
			heatmap.ActivityHeatmap(c, &d.Chart, o)
		}
		if index == 1 {
			summary := d.Chart.Summary()
			ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
				for _, text := range []string{fmt.Sprintf("%s %d", heatmapCopy(c.Locale(), "ActiveDays"), summary.ActiveDays), fmt.Sprintf("%s %d", heatmapCopy(c.Locale(), "Streak"), summary.LongestStreak), fmt.Sprintf("%s %s", heatmapCopy(c.Locale(), "Peak"), heatmapNumber(summary.Peak.Value))} {
					ui.Text(c, text).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				}
			})
		}
	})
}
func (d *heatmapDemo) source(index int, language string) string {
	return d.code.get(heatmapSourceKey{Year: d.Year, Form: index, Tone: d.Tone, Status: d.Status, Reduced: d.Reduced, ZeroSnapshot: d.zeroSnapshot, CellSize: d.CellSize, Locale: language}, func() string {
		start, end := heatmapDateRange(index, d.Year)
		fixture := ""
		if d.zeroSnapshot {
			fixture = fmt.Sprintf(`start, _ := time.Parse(time.DateOnly, %q)
end, _ := time.Parse(time.DateOnly, %q)
var days []heatmap.HeatmapDay
for date := start; !date.After(end); date = date.AddDate(0, 0, 1) {
    key := date.Format(time.DateOnly)
    days = append(days, heatmap.HeatmapDay{Date: key, Value: 0, Label: key + %q})
}
`, start, end, " · 0 "+heatmapCopy(language, "Activities"))
		}
		extra := fmt.Sprintf("    Unit: %q, FormatValue: formatQuantity,\n", heatmapCopy(language, "Activities")+fmt.Sprintf(" · %d", d.Year))
		switch index {
		case 1:
			extra = fmt.Sprintf("    Unit: %q, FormatValue: formatTokens,\n", fmt.Sprintf("tokens · %d", d.Year))
		case 2:
			extra += "    Thresholds: [3]float64{3, 6, 10}, WeekStartsOn: time.Monday,\n"
		case 3:
			extra += []string{"    Color: c.Theme().Focus,\n", "    Color: theme.TokensOf(c).Brand.Primary,\n", "    Color: ui.Hex(\"#9671c9\"),\n"}[d.Tone]
		case 5:
			extra += fmt.Sprintf("    Loading: %t, Error: %q,\n", d.Status == 1, map[bool]string{true: heatmapCopy(language, "Failed")}[d.Status == 2])
		}
		if d.CellSize > 0 {
			extra += fmt.Sprintf("    CellSize: %g,\n", d.CellSize)
		}
		return fmt.Sprintf(`// Keep chart on the window model. Adopt host data outside rendering.
var chart heatmap.ActivityHeatmapState
%sif err := chart.Replace(%q, %q, days); err != nil {
    return err
}

// In the view; missing dates in days mean zero activity.
heatmap.ActivityHeatmap(c, &chart, heatmap.ActivityHeatmapOptions{
    Label: %q, ShowLegend: true, ReduceMotion: %t,
%s    OnSelect: func(day heatmap.HeatmapDay) { openDay(day.Date) },
})`, fixture, start, end, heatmapCopy(language, "ChartLabel"), d.Reduced, extra)
	})
}
func (s *State) heatmapSections(index int) []documentSection {
	d := s.Heatmaps.form(index)
	return []documentSection{{ID: "usage", Title: heatmapCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
		o := documentExampleOptions{ID: heatmapIDs[index], Label: heatmapCopy(c.Locale(), "Usage"), Code: d.source(index, c.Locale()), Preview: func() { renderHeatmap(c, index, d) }, Settings: func() {
			ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
				if index == 0 || index == 1 {
					for i, size := range []float32{9, 16, 24} {
						variant := button.Quiet
						if d.CellSize == size {
							variant = button.Primary
						}
						label := heatmapCopy(c.Locale(), []string{"Compact", "Comfortable", "Large"}[i])
						c.Key(size)
						button.Button(c, label, button.Options{Style: button.Style{Size: button.Small, Variant: variant}}).OnClick(func() { d.CellSize = size })
					}
				}
				checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: heatmapCopy(c.Locale(), "ReduceMotion")})
				if index == 3 {
					for tone, key := range []string{"Blue", "Clay", "Violet"} {
						button.Button(c, heatmapCopy(c.Locale(), key), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Tone = tone })
					}
				}
				if index == 5 {
					for status, key := range []string{"Loaded", "Loading", "Error", "Empty"} {
						button.Button(c, heatmapCopy(c.Locale(), key), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() {
							d.Status = status
							if status == 0 || status == 3 {
								zero := status == 3
								if d.zeroSnapshot != zero {
									d.zeroSnapshot = zero
									d.adopt(index, c.Locale())
								}
							}
						})
					}
				}
			})
		}}
		if d.Chart.Selected != "" {
			o.Feedback = func() {
				ui.Text(c, heatmapCopy(c.Locale(), "Selected")+d.Chart.Selected).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
			}
		}
		s.documentExample(c, o)
	}}, {ID: "contract", Title: heatmapCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, heatmapCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}
func heatmapCatalogEntry(index int) CatalogEntry {
	id := heatmapIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 378 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "专业组件", NavigationModule: "活动热力图", Category: "数据展示", Topic: "activity-heatmap", sourceFile: "activity_heatmap.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.heatmapSections(index) {
			section.Body(c, size.ContentWidth)
		}
	}, sections: func(s *State) []documentSection { return s.heatmapSections(index) }}
}
