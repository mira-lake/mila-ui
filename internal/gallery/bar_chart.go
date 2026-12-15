package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var barChartIDs = []string{"bar-basic", "bar-ranking", "bar-grouped", "bar-stacked", "bar-normalized", "bar-diverging", "bar-target"}

func barChartIndex(id string) int         { return stringIndex(barChartIDs, id) }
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
	chartSettings
	Chart, Empty   chart.BarChartState
	Zero, Reversed *ui.Signal[bool]
	code           exampleCodeCache
}

func (d *barChartDemo) init() {
	if d.Mode == nil {
		d.chartSettings = newChartSettings()
		d.Zero, d.Reversed = ui.NewSignal(false), ui.NewSignal(false)
	}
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
		for i, j := 0, len(data.Categories)-1; i < j; i, j = i+1, j-1 {
			data.Categories[i], data.Categories[j] = data.Categories[j], data.Categories[i]
		}
		for k := range data.Series {
			vals := data.Series[k].Values
			for i, j := 0, len(vals)-1; i < j; i, j = i+1, j-1 {
				vals[i], vals[j] = vals[j], vals[i]
			}
		}
	}
	return data
}
func (d *barChartDemo) fixtureKey(index int, language string) barDemoKey {
	return barDemoKey{language, index, d.Update.Get(), d.Missing.Get(), d.Zero.Get(), d.Reversed.Get()}
}

func (k barDemoKey) snapshot() chart.BarChartSnapshot {
	return barFixture(k.Index, k.Update, k.Missing, k.Zero, k.Reversed, k.Language)
}

func formatBarValue(v float64) string {
	v = math.Round(v*10) / 10
	if v == 0 {
		v = 0
	}
	return fmt.Sprintf("%g", v)
}

func (d *barChartDemo) options(index int, language string) chart.BarChartOptions {
	o := chart.BarChartOptions{Label: prop.Str(barCopy(language, "ChartLabel")), Description: prop.Str(barCopy(language, "Keys")), Unit: prop.Str("kToken"), Height: 250, Horizontal: index == 1, Loading: d.loading, Error: func() string { return d.failure(language) }, FormatValue: formatBarValue}
	if index == 3 {
		o.Mode = chart.BarStacked
	}
	if index == 4 {
		o.Mode = chart.BarNormalized
	}
	if index == 5 {
		o.Label = prop.Str(barCopy(language, "DeltaLabel"))
		o.NegativeColor = style.Palette.Danger
	}

	return o
}

func renderBarChart(index int, d *barChartDemo, compact bool) {
	d.init()
	language := ui.Current().Locale()
	readers.WatchAny(func() any { return d.fixtureKey(index, language) }, func(next, _ any) {
		k := next.(barDemoKey)
		if err := d.Chart.Replace(k.snapshot()); err != nil {
			panic(err)
		}
	})
	o := d.options(index, language)
	if compact {
		o.Label, o.Description, o.Unit = nil, nil, nil
		o.Height = 96
		o.HideLegend = true
	}
	mountChart := func() {
		ui.DynamicOn(d.empty, func(empty bool) {
			state := &d.Chart
			if empty {
				state = &d.Empty
			}
			chart.BarChart(state, o).Disabled(d.Disabled.Get)
		})
	}
	if compact {
		galleryWithReduced(prop.True, mountChart, style.Width(style.Fill), style.MinWidth(0))
		return
	}
	galleryWithReduced(d.Reduced, mountChart, style.Width(style.Fill), style.MinWidth(0))
}

func (d *barChartDemo) source(index int, language string) string {
	d.init()
	key := barCodeKey{d.fixtureKey(index, language), d.Reduced.Get(), d.Disabled.Get(), d.Mode.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	var b strings.Builder
	b.WriteString("// Retain one chart.BarChartState per actual chart/window.\n// Adopt snapshots on the UI thread, outside View; category order belongs to the host.\nsnapshot := chart.BarChartSnapshot{\n    Categories: []chart.BarChartCategory{\n")
	data := barFixture(index, d.Update.Get(), d.Missing.Get(), d.Zero.Get(), d.Reversed.Get(), language)
	if d.Mode.Get() == 3 {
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
	b.WriteString("}\nif err := model.Chart.Replace(snapshot); err != nil { return err }\n\n// View\n")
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
	loadStr := "prop.False"
	if d.Mode.Get() == 1 {
		loadStr = "prop.True"
	}
	negLine := ""
	if index == 5 {
		negLine = "    NegativeColor: style.Palette.Danger,\n"
	}
	disabledSuffix := ""
	if d.Disabled.Get() {
		disabledSuffix = ".Disabled(true)"
	}
	call := fmt.Sprintf("chart.BarChart(&model.Chart, chart.BarChartOptions{\n    Label: prop.Str(%q), Description: prop.Str(%q), Unit: prop.Str(%q), Height: 250,\n    Mode: %s, Horizontal: %t,\n    Loading: %s, Error: prop.Str(%q),\n    FormatValue: func(v float64) string {\n        v = math.Round(v*10) / 10\n        if v == 0 { v = 0 }\n        return fmt.Sprintf(\"%%g\", v)\n    },\n%s})%s", label, barCopy(language, "Keys"), "kToken", mode, index == 1, loadStr, map[bool]string{true: lineCopy(language, "Failure")}[d.Mode.Get() == 2], negLine, disabledSuffix)
	if d.Reduced.Get() {
		call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
	}
	b.WriteString(call)
	return d.code.store(key, b.String())

}
func (s *State) barChartSections(index int) documentDetail {
	d := &s.BarCharts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.BarCharts.Modules[index]
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: barCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(860), style.MinWidth(0)).Children(func() { renderBarChart(index, d, false) })
			},
			Settings: func() {
				lang := ui.Current().Locale()
				d.controls(func() {
					checkbox.Checkbox(d.Missing, checkbox.Options{Label: prop.Str(lineCopy(lang, "Missing"))})
					checkbox.Checkbox(d.Zero, checkbox.Options{Label: prop.Str(areaCopy(lang, "Zero"))})
					checkbox.Checkbox(d.Reversed, checkbox.Options{Label: prop.Str(barCopy(lang, "Reverse"))})
				}, nil)
			},
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
	}
}

func barChartCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 296 + index, ID: barChartIDs[index], Name: barCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: barCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: barCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "专业组件", NavigationModule: "柱状图", Category: "数据展示", Topic: "bar-chart", Guide: "bar-chart", sourceFile: "bar_chart.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.barChartSections(index) }}
}
