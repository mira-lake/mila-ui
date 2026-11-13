package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	mila "github.com/mira-lake/mila-ui"
)

var areaChartIDs = []string{"area-basic", "area-gradient", "area-overlay", "area-stacked", "area-normalized"}

func areaChartIndex(id string) int         { return slices.Index(areaChartIDs, id) }
func areaCopy(language, key string) string { return galleryText(language, "area"+key) }

type areaDemoKey struct {
	Language                string
	Index, Update           int
	Missing, Zero, Negative bool
}
type areaCodeKey struct {
	Fixture                   areaDemoKey
	Reduced, Disabled, Points bool
	Mode                      int
}
type areaChartDemo struct {
	Chart, Empty                                       mila.AreaChartState
	Missing, Zero, Negative, Reduced, Disabled, Points bool
	Update, Mode                                       int
	initialized                                        bool
	fixtureKey                                         areaDemoKey
	code                                               exampleCodeCache[areaCodeKey]
}
type areaChartFamily struct{ Forms, Modules, Previews [5]areaChartDemo }

func areaFixture(index, update int, missing, zero, negative bool, language string) mila.AreaChartSnapshot {
	data := mila.AreaChartSnapshot{Points: make([]mila.AreaChartPoint, 12)}
	for i := range data.Points {
		data.Points[i] = mila.AreaChartPoint{ID: fmt.Sprint(i), Label: fmt.Sprintf("11/%02d", i+1), X: float64(i)}
	}
	count := 1
	if index >= 2 {
		count = 3
	}
	for k := range count {
		series := mila.AreaChartSeries{ID: fmt.Sprintf("series-%d", k), Label: lineCopy(language, fmt.Sprintf("Series%d", k)), Values: make([]float64, 12)}
		for i := range series.Values {
			v := 32 + 12*math.Sin(float64(i)*.5+float64(k)*.8) + float64(k)*7
			if update%2 == 1 {
				v += 8 * math.Cos(float64(i)*.7+float64(k))
			}
			if negative && k == 0 {
				v -= 45
			}
			if zero {
				v = 0
			}
			if missing && k == 0 && (i == 5 || i == 6) {
				v = math.NaN()
			}
			series.Values[i] = math.Round(v*10) / 10
		}
		data.Series = append(data.Series, series)
	}
	return data
}
func (d *areaChartDemo) prepare(index int, language string) {
	key := areaDemoKey{language, index, d.Update, d.Missing, d.Zero, d.Negative}
	if !d.initialized || key != d.fixtureKey {
		if err := d.Chart.Replace(areaFixture(index, d.Update, d.Missing, d.Zero, d.Negative, language)); err != nil {
			panic(err)
		}
		d.fixtureKey, d.initialized = key, true
	}
}
func (d *areaChartDemo) options(index int, language string) mila.AreaChartOptions {
	o := mila.AreaChartOptions{LineChartOptions: mila.LineChartOptions{Label: areaCopy(language, "ChartLabel"), Description: lineCopy(language, "InspectHelp"), Unit: "kToken", Height: 250, Curve: chart.CurveMonotone, ShowPoints: d.Points, Disabled: d.Disabled, ReduceMotion: d.Reduced, FormatValue: func(v float64) string { return fmt.Sprintf("%.1f", v) }}, Gradient: index == 1}
	if index == 0 {
		o.Curve = chart.CurveLinear
	}
	if index == 3 {
		o.Mode = mila.AreaStacked
	}
	if index == 4 {
		o.Mode = mila.AreaNormalized
	}
	if d.Mode == 1 {
		o.Loading = true
	}
	if d.Mode == 2 {
		o.Error = lineCopy(language, "Failure")
	}
	return o
}
func renderAreaChart(c *ui.Context, index int, d *areaChartDemo, compact bool) {
	d.prepare(index, c.Locale())
	o := d.options(index, c.Locale())
	if compact {
		o.Label, o.Unit, o.Description = "", "", ""
		o.Height = 96
		o.HideLegend = true
		o.ReduceMotion = true
	}
	c.Key("area-chart")
	state := &d.Chart
	if d.Mode == 3 {
		state = &d.Empty
	}
	mila.AreaChart(c, state, o)
}
func (d *areaChartDemo) source(index int, language string) string {
	key := areaCodeKey{areaDemoKey{language, index, d.Update, d.Missing, d.Zero, d.Negative}, d.Reduced, d.Disabled, d.Points, d.Mode}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain one mila.AreaChartState per chart on the original window model.\n// Initialize or update outside View, on the UI thread.\nsnapshot := mila.AreaChartSnapshot{\n    Points: []mila.AreaChartPoint{\n")
		data := areaFixture(index, d.Update, d.Missing, d.Zero, d.Negative, language)
		if d.Mode == 3 {
			data = mila.AreaChartSnapshot{}
		}
		for _, p := range data.Points {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q, X: %g},\n", p.ID, p.Label, p.X)
		}
		b.WriteString("    },\n    Series: []mila.AreaChartSeries{\n")
		for _, s := range data.Series {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q, Values: []float64{", s.ID, s.Label)
			for _, v := range s.Values {
				if math.IsNaN(v) {
					b.WriteString("math.NaN(), ")
				} else {
					fmt.Fprintf(&b, "%g, ", v)
				}
			}
			b.WriteString("}},\n")
		}
		b.WriteString("    },\n}\nif err := model.Chart.Replace(snapshot); err != nil { return err }\n\n// View\nc.Key(\"area-chart\")\nmila.AreaChart(c, &model.Chart, mila.AreaChartOptions{\n    LineChartOptions: mila.LineChartOptions{\n")
		o := d.options(index, language)
		curve := "chart.CurveMonotone"
		if index == 0 {
			curve = "chart.CurveLinear"
		}
		fmt.Fprintf(&b, "        Label: %q, Description: %q, Unit: %q, Height: 250,\n        Curve: %s, ShowPoints: %t, Disabled: %t, ReduceMotion: %t,\n        Loading: %t, Error: %q,\n        FormatValue: func(v float64) string { return fmt.Sprintf(\"%%.1f\", v) },\n    },\n    Mode: %s, Gradient: %t,\n})", o.Label, o.Description, o.Unit, curve, o.ShowPoints, o.Disabled, o.ReduceMotion, o.Loading, o.Error, []string{"mila.AreaOverlay", "mila.AreaStacked", "mila.AreaNormalized"}[o.Mode], o.Gradient)
		return b.String()
	})
}
func (s *State) areaChartSections(index int) []documentSection {
	d := &s.AreaCharts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.AreaCharts.Modules[index]
	}
	return []documentSection{
		{ID: "usage", Title: areaCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{ID: areaChartIDs[index], Label: areaCopy(c.Locale(), "Usage"), Code: d.source(index, c.Locale()), Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(860).MinWidth(0).Children(func() { renderAreaChart(c, index, d, false) })
			}, Settings: func() {
				ui.Column(c).FillWidth().Gap(12).Children(func() {
					ui.Row(c).Wrap().Gap(12).Children(func() {
						mila.Checkbox(c, &d.Points, mila.CheckboxOptions{Label: lineCopy(c.Locale(), "Points")})
						mila.Checkbox(c, &d.Missing, mila.CheckboxOptions{Label: lineCopy(c.Locale(), "Missing")})
						mila.Checkbox(c, &d.Zero, mila.CheckboxOptions{Label: areaCopy(c.Locale(), "Zero")})
						mila.Checkbox(c, &d.Negative, mila.CheckboxOptions{Label: areaCopy(c.Locale(), "Negative")})
						mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: lineCopy(c.Locale(), "Reduced")})
						mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: lineCopy(c.Locale(), "Disabled")})
					})
					ui.Row(c).Wrap().Gap(8).Children(func() {
						for mode := range 4 {
							c.Key(fmt.Sprintf("area-mode-%d", mode))
							variant := mila.Quiet
							if mode == d.Mode {
								variant = mila.Neutral
							}
							mila.Button(c, lineCopy(c.Locale(), fmt.Sprintf("Mode%d", mode)), mila.ButtonOptions{Style: mila.ButtonStyle{Variant: variant, Size: mila.Small}}).OnClick(func() { d.Mode = mode })
						}
						c.Key("update-area")
						mila.Button(c, lineCopy(c.Locale(), "Update"), mila.ButtonOptions{Style: mila.ButtonStyle{Size: mila.Small}}).OnClick(func() { d.Update++ })
					})
				})
			}})
		}},
		{ID: "contract", Title: lineCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, areaCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
	}
}
func areaChartCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 291 + index, ID: areaChartIDs[index], Name: areaCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: areaCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: areaCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), Category: "数据展示", NavigationGroup: "专业组件", NavigationModule: "面积图", Doc: "docs/area-chart.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) []documentSection { return s.areaChartSections(index) }, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.areaChartSections(index) {
			section.Body(c, size.ContentWidth)
		}
	}}
}
