package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	uichart "github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	chartSettings
	Chart, Empty           uichart.AreaChartState
	Zero, Negative, Points *ui.Signal[bool]
	code                   exampleCodeCache
}

func (d *areaChartDemo) init() {
	if d.Mode == nil {
		d.chartSettings = newChartSettings()
		d.Zero, d.Negative, d.Points = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	}
}

type areaChartFamily struct{ Forms, Modules, Previews [5]areaChartDemo }

func areaFixture(index, update int, missing, zero, negative bool, language string) uichart.AreaChartSnapshot {
	data := uichart.AreaChartSnapshot{Points: make([]uichart.AreaChartPoint, 12)}
	for i := range data.Points {
		data.Points[i] = uichart.AreaChartPoint{ID: fmt.Sprint(i), Label: fmt.Sprintf("11/%02d", i+1), X: float64(i)}
	}
	count := 1
	if index >= 2 {
		count = 3
	}
	for k := range count {
		series := uichart.AreaChartSeries{ID: fmt.Sprintf("series-%d", k), Label: lineCopy(language, fmt.Sprintf("Series%d", k)), Values: make([]float64, 12)}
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
func (d *areaChartDemo) fixtureKey(index int, language string) areaDemoKey {
	return areaDemoKey{language, index, d.Update.Get(), d.Missing.Get(), d.Zero.Get(), d.Negative.Get()}
}

func (k areaDemoKey) snapshot() uichart.AreaChartSnapshot {
	return areaFixture(k.Index, k.Update, k.Missing, k.Zero, k.Negative, k.Language)
}

func formatAreaValue(v float64) string {
	if r := math.Round(v*10) / 10; r == math.Trunc(r) {
		return fmt.Sprintf("%.0f", r+0)
	}
	return fmt.Sprintf("%.1f", v)
}

func (d *areaChartDemo) options(index int, language string) uichart.AreaChartOptions {
	o := uichart.AreaChartOptions{LineChartOptions: uichart.LineChartOptions{Label: prop.Str(areaCopy(language, "ChartLabel")), Description: prop.Str(lineCopy(language, "InspectHelp")), Unit: prop.Str("kToken"), Height: 250, Curve: chart.CurveMonotone, Loading: d.loading, Error: func() string { return d.failure(language) }, FormatValue: formatAreaValue}, Gradient: index == 1}
	if index == 0 {
		o.Curve = chart.CurveLinear
	}
	if index == 3 {
		o.Mode = uichart.AreaStacked
	}
	if index == 4 {
		o.Mode = uichart.AreaNormalized
		o.FormatValue = func(v float64) string { return fmt.Sprintf("%.1f", v) }
	}

	return o
}

func renderAreaChart(index int, d *areaChartDemo, compact bool) {
	d.init()
	language := ui.Current().Locale()
	readers.WatchSnapshot(func() areaDemoKey { return d.fixtureKey(index, language) }, func(k, _ areaDemoKey) {
		if err := d.Chart.Replace(k.snapshot()); err != nil {
			panic(err)
		}
	})
	o := d.options(index, language)
	if compact {
		o.Label, o.Unit, o.Description = nil, nil, nil
		o.Height = 96
		o.HideLegend = true
	}
	mountChart := func() {
		ui.DynamicOn(func() uint8 {
			var bits uint8
			if d.empty() {
				bits |= 1
			}
			if d.Points.Get() {
				bits |= 2
			}
			return bits
		}, func(bits uint8) {
			state := &d.Chart
			if bits&1 != 0 {
				state = &d.Empty
			}
			opts := o
			opts.ShowPoints = bits&2 != 0
			uichart.AreaChart(state, opts).Disabled(d.Disabled.Get)
		})
	}
	if compact {
		galleryWithReduced(prop.True, mountChart, style.Width(style.Fill), style.MinWidth(0))
		return
	}
	galleryWithReduced(d.Reduced, mountChart, style.Width(style.Fill), style.MinWidth(0))
}

func (d *areaChartDemo) source(index int, language string) string {
	d.init()
	key := areaCodeKey{d.fixtureKey(index, language), d.Reduced.Get(), d.Disabled.Get(), d.Points.Get(), d.Mode.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		b.WriteString("// Import github.com/egoist/mygo/ui/chart as mygochart.\n// Retain one chart.AreaChartState per chart on the original window model.\n// Initialize or update outside View, on the UI thread.\nsnapshot := chart.AreaChartSnapshot{\n    Points: []chart.AreaChartPoint{\n")
		data := areaFixture(index, d.Update.Get(), d.Missing.Get(), d.Zero.Get(), d.Negative.Get(), language)
		if d.Mode.Get() == 3 {
			data = uichart.AreaChartSnapshot{}
		}
		for _, p := range data.Points {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q, X: %g},\n", p.ID, p.Label, p.X)
		}
		b.WriteString("    },\n    Series: []chart.AreaChartSeries{\n")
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
		b.WriteString("    },\n}\nif err := model.Chart.Replace(snapshot); err != nil { return err }\n\n// View\n")
		o := d.options(index, language)
		curve := "mygochart.CurveMonotone"
		if index == 0 {
			curve = "mygochart.CurveLinear"
		}
		formatSrc := "func(v float64) string {\n            if r := math.Round(v*10) / 10; r == math.Trunc(r) {\n                return fmt.Sprintf(\"%.0f\", r+0)\n            }\n            return fmt.Sprintf(\"%.1f\", v)\n        }"
		if index == 4 {
			formatSrc = "func(v float64) string { return fmt.Sprintf(\"%.1f\", v) }"
		}
		loadStr := "prop.False"
		if d.loading() {
			loadStr = "prop.True"
		}
		disabledSuffix := ""
		if d.Disabled.Get() {
			disabledSuffix = ".Disabled(true)"
		}
		call := fmt.Sprintf("chart.AreaChart(&model.Chart, chart.AreaChartOptions{\n    LineChartOptions: chart.LineChartOptions{\n        Label: prop.Str(%q), Description: prop.Str(%q), Unit: prop.Str(%q), Height: 250,\n        Curve: %s, ShowPoints: %t,\n        Loading: %s, Error: prop.Str(%q),\n        FormatValue: %s,\n    },\n    Mode: %s, Gradient: %t,\n})%s", prop.ReadText(o.Label), prop.ReadText(o.Description), prop.ReadText(o.Unit), curve, d.Points.Get(), loadStr, d.failure(language), formatSrc, []string{"chart.AreaOverlay", "chart.AreaStacked", "chart.AreaNormalized"}[o.Mode], o.Gradient, disabledSuffix)
		if d.Reduced.Get() {
			call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
		}
		b.WriteString(call)
		return b.String()
	})
}
func (s *State) areaChartSections(index int) documentDetail {
	d := &s.AreaCharts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.AreaCharts.Modules[index]
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: areaCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(860), style.MinWidth(0)).Children(func() { renderAreaChart(index, d, false) })
			},
			Settings: func() {
				lang := ui.Current().Locale()
				d.controls(func() {
					checkbox.Checkbox(d.Points, checkbox.Options{Label: prop.Str(lineCopy(lang, "Points"))})
					checkbox.Checkbox(d.Missing, checkbox.Options{Label: prop.Str(lineCopy(lang, "Missing"))})
					checkbox.Checkbox(d.Zero, checkbox.Options{Label: prop.Str(areaCopy(lang, "Zero"))})
					checkbox.Checkbox(d.Negative, checkbox.Options{Label: prop.Str(areaCopy(lang, "Negative"))})
				}, nil)
			},
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
	}
}

func areaChartCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 291 + index, ID: areaChartIDs[index], Name: areaCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: areaCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: areaCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), Category: "数据展示", NavigationGroup: "专业组件", NavigationModule: "面积图", Topic: "area-chart", Guide: "area-chart", sourceFile: "area_chart.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.areaChartSections(index) }, render: func(s *State, size demoSize) {
		s.renderDocumentDetail(s.areaChartSections(index), size.ContentWidth)
	}}
}
