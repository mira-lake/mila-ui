package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var barChartIDs = []string{"bar-basic", "bar-ranking", "bar-grouped", "bar-stacked", "bar-normalized", "bar-diverging", "bar-target"}

func barChartIndex(id string) int         { return slices.Index(barChartIDs, id) }
func barCopy(language, key string) string { return galleryText(language, "bar"+key) }

type barDemoKey struct {
	Language                string
	Index, Update           int
	Missing, Zero, Reversed bool
}
type barCodeKey struct {
	Data              barDemoKey
	Reduced, Disabled bool
	Mode              int
}
type barChartDemo struct {
	Chart, Empty                               chart.BarChartState
	Missing, Zero, Reversed, Reduced, Disabled bool
	Mode, Update                               int
	initialized                                bool
	fixtureKey                                 barDemoKey
	code                                       exampleCodeCache[barCodeKey]
}
type barChartFamily struct{ Forms, Modules, Previews [7]barChartDemo }

func barFixture(index, update int, missing, zero, reversed bool, language string) chart.BarChartSnapshot {
	n := 7
	if index == 1 {
		n = 6
	}
	data := chart.BarChartSnapshot{Categories: make([]chart.BarChartCategory, n)}
	names := []string{"Sol", "Astra", "Terra", "Luna", "Ember", "Nova"}
	for i := range n {
		label := barCopy(language, fmt.Sprintf("Day%d", i))
		if index == 1 {
			label = names[i]
		}
		data.Categories[i] = chart.BarChartCategory{ID: fmt.Sprintf("category-%d", i), Label: label}
	}
	count := 1
	if index >= 2 && index <= 4 {
		count = 3
	}
	for k := range count {
		series := chart.BarChartSeries{ID: fmt.Sprintf("series-%d", k), Label: lineCopy(language, fmt.Sprintf("Series%d", k)), Values: make([]float64, n)}
		if index == 1 {
			series.Label = barCopy(language, "UsageValue")
		}
		if index == 5 {
			series.Label = barCopy(language, "Delta")
		}
		for i := range n {
			v := 35 + 10*math.Sin(float64(i)*.75+float64(k)) + float64(k)*9
			if index == 1 {
				v = []float64{92, 84, 76, 65, 54, 39}[i]
			}
			if index == 5 {
				v = []float64{-18, 12, 26, -9, 16, -5, 22}[i]
			}
			if update%2 == 1 {
				v += 9 * math.Cos(float64(i)*.6+float64(k))
			}
			if zero {
				v = 0
			}
			if missing && k == 0 && i == 3 {
				v = math.NaN()
			}
			series.Values[i] = math.Round(v*10) / 10
		}
		data.Series = append(data.Series, series)
	}
	if index == 6 {
		for i, p := range data.Categories {
			data.Targets = append(data.Targets, chart.BarChartTarget{CategoryID: p.ID, Label: barCopy(language, "Target"), Value: 45 + float64(i%3)*5})
		}
	}
	if reversed {
		slices.Reverse(data.Categories)
		for k := range data.Series {
			slices.Reverse(data.Series[k].Values)
		}
	}
	return data
}
func (d *barChartDemo) prepare(index int, language string) {
	key := barDemoKey{language, index, d.Update, d.Missing, d.Zero, d.Reversed}
	if !d.initialized || key != d.fixtureKey {
		if err := d.Chart.Replace(barFixture(index, d.Update, d.Missing, d.Zero, d.Reversed, language)); err != nil {
			panic(err)
		}
		d.fixtureKey, d.initialized = key, true
	}
}
func formatBarValue(v float64) string {
	v = math.Round(v*10) / 10
	if v == 0 {
		v = 0
	}
	return fmt.Sprintf("%g", v)
}

func (d *barChartDemo) options(c *ui.Context, index int, language string) chart.BarChartOptions {
	o := chart.BarChartOptions{Label: barCopy(language, "ChartLabel"), Description: barCopy(language, "Keys"), Unit: "kToken", Height: 250, Horizontal: index == 1, Disabled: d.Disabled, ReduceMotion: d.Reduced, FormatValue: formatBarValue}
	if index == 3 {
		o.Mode = chart.BarStacked
	}
	if index == 4 {
		o.Mode = chart.BarNormalized
	}
	if index == 5 {
		o.Label = barCopy(language, "DeltaLabel")
		o.NegativeColor = c.Theme().Danger
	}
	if d.Mode == 1 {
		o.Loading = true
	}
	if d.Mode == 2 {
		o.Error = lineCopy(language, "Failure")
	}
	return o
}
func renderBarChart(c *ui.Context, index int, d *barChartDemo, compact bool) {
	d.prepare(index, c.Locale())
	o := d.options(c, index, c.Locale())
	if compact {
		o.Label, o.Description, o.Unit = "", "", ""
		o.Height = 96
		o.HideLegend = true
		o.ReduceMotion = true
	}
	c.Key("bar-chart")
	state := &d.Chart
	if d.Mode == 3 {
		state = &d.Empty
	}
	chart.BarChart(c, state, o)
}
func (d *barChartDemo) source(index int, language string) string {
	key := barCodeKey{barDemoKey{language, index, d.Update, d.Missing, d.Zero, d.Reversed}, d.Reduced, d.Disabled, d.Mode}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Retain one chart.BarChartState per actual chart/window.\n// Adopt snapshots on the UI thread, outside View; category order belongs to the host.\nsnapshot := chart.BarChartSnapshot{\n    Categories: []chart.BarChartCategory{\n")
		data := barFixture(index, d.Update, d.Missing, d.Zero, d.Reversed, language)
		if d.Mode == 3 {
			data = chart.BarChartSnapshot{}
		}
		for _, p := range data.Categories {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q},\n", p.ID, p.Label)
		}
		b.WriteString("    },\n    Series: []chart.BarChartSeries{\n")
		for _, series := range data.Series {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q, Values: []float64{", series.ID, series.Label)
			for _, v := range series.Values {
				if math.IsNaN(v) {
					b.WriteString("math.NaN(), ")
				} else {
					fmt.Fprintf(&b, "%g, ", v)
				}
			}
			b.WriteString("}},\n")
		}
		b.WriteString("    },\n")
		if len(data.Targets) > 0 {
			b.WriteString("    Targets: []chart.BarChartTarget{\n")
			for _, target := range data.Targets {
				fmt.Fprintf(&b, "        {CategoryID: %q, Label: %q, Value: %g},\n", target.CategoryID, target.Label, target.Value)
			}
			b.WriteString("    },\n")
		}
		b.WriteString("}\nif err := model.Chart.Replace(snapshot); err != nil { return err }\n\n// View\nc.Key(\"bar-chart\")\nchart.BarChart(c, &model.Chart, chart.BarChartOptions{\n")
		mode := "chart.BarGrouped"
		if index == 3 {
			mode = "chart.BarStacked"
		}
		if index == 4 {
			mode = "chart.BarNormalized"
		}
		label := barCopy(language, "ChartLabel")
		if index == 5 {
			label = barCopy(language, "DeltaLabel")
		}
		fmt.Fprintf(&b, "    Label: %q, Description: %q, Unit: %q, Height: 250,\n    Mode: %s, Horizontal: %t, Disabled: %t, ReduceMotion: %t,\n    Loading: %t, Error: %q,\n    FormatValue: func(v float64) string {\n        v = math.Round(v*10) / 10\n        if v == 0 { v = 0 }\n        return fmt.Sprintf(\"%%g\", v)\n    },\n", label, barCopy(language, "Keys"), "kToken", mode, index == 1, d.Disabled, d.Reduced, d.Mode == 1, map[bool]string{true: lineCopy(language, "Failure")}[d.Mode == 2])
		if index == 5 {
			b.WriteString("    NegativeColor: c.Theme().Danger,\n")
		}
		b.WriteString("})")
		return b.String()
	})
}
func (s *State) barChartSections(index int) []documentSection {
	d := &s.BarCharts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.BarCharts.Modules[index]
	}
	return []documentSection{
		{ID: "usage", Title: barCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{ID: barChartIDs[index], Label: barCopy(c.Locale(), "Usage"), Code: d.source(index, c.Locale()), Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(860).MinWidth(0).Children(func() { renderBarChart(c, index, d, false) })
			}, Settings: func() {
				ui.Column(c).FillWidth().Gap(12).Children(func() {
					ui.Row(c).Wrap().Gap(12).Children(func() {
						checkbox.Checkbox(c, &d.Missing, checkbox.Options{Label: lineCopy(c.Locale(), "Missing")})
						checkbox.Checkbox(c, &d.Zero, checkbox.Options{Label: areaCopy(c.Locale(), "Zero")})
						checkbox.Checkbox(c, &d.Reversed, checkbox.Options{Label: barCopy(c.Locale(), "Reverse")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: lineCopy(c.Locale(), "Reduced")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: lineCopy(c.Locale(), "Disabled")})
					})
					ui.Row(c).Wrap().Gap(8).Children(func() {
						for mode := range 4 {
							c.Key(fmt.Sprintf("mode-%d", mode))
							variant := button.Quiet
							if mode == d.Mode {
								variant = button.Neutral
							}
							button.Button(c, lineCopy(c.Locale(), fmt.Sprintf("Mode%d", mode)), button.Options{Style: button.Style{Variant: variant, Size: button.Small}}).OnClick(func() { d.Mode = mode })
						}
						c.Key("update-bar")
						button.Button(c, lineCopy(c.Locale(), "Update"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(func() { d.Update++ })
					})
				})
			}})
		}},
		{ID: "contract", Title: lineCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, barCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}
func barChartCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 296 + index, ID: barChartIDs[index], Name: barCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: barCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: barCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "专业组件", NavigationModule: "柱状图", Category: "数据展示", Topic: "bar-chart", sourceFile: "bar_chart.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) []documentSection { return s.barChartSections(index) }, render: func(s *State, c *ui.Context, size demoSize) {
		for _, section := range s.barChartSections(index) {
			section.Body(c, size.ContentWidth)
		}
	}}
}
