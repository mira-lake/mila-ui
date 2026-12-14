package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	uichart "github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var lineChartIDs = []string{"line-basic", "line-smooth", "line-multiple", "line-step", "line-threshold", "line-live"}

func lineChartIndex(id string) int         { return slices.Index(lineChartIDs, id) }
func lineCopy(language, key string) string { return galleryText(language, "line"+key) }

type lineDemoKey struct {
	Language            string
	Index, Tick, Update int
	Missing             bool
}
type lineCodeKey struct {
	Language                           string
	Index, Mode, Update                int
	Missing, Reduced, Disabled, Points bool
}
type lineChartDemo struct {
	chartSettings
	Chart, Empty   uichart.LineChartState
	Points, Paused *ui.Signal[bool]
	Tick, reset    *ui.Signal[int]
	code           exampleCodeCache
}

func (d *lineChartDemo) init(index int) {
	if d.Mode == nil {
		d.chartSettings = newChartSettings()
		d.Points, d.Paused = ui.NewSignal(index == 0), ui.NewSignal(false)
		d.Tick, d.reset = ui.NewSignal(0), ui.NewSignal(0)
	}
}

type lineChartFamily struct {
	Forms, Modules, Previews [6]lineChartDemo
	clock                    *lineClock
}

func newLineChartFamily() lineChartFamily {
	var f lineChartFamily
	f.Forms[0].init(0)
	f.Modules[0].init(0)
	f.Previews[0].init(0)
	f.Forms[5].init(5)
	f.Modules[5].init(5)
	f.Previews[5].init(5)
	return f
}

func lineFixture(index, tick, update int, missing bool, language string) uichart.LineChartSnapshot {
	n := 12
	if index == 5 {
		n = 36
	}
	snapshot := uichart.LineChartSnapshot{Points: make([]uichart.LineChartPoint, n)}
	count := 1
	if index == 2 {
		count = 3
	}
	for i := 0; i < n; i++ {
		at := i
		label := fmt.Sprintf("%02d:00", i+8)
		if index == 5 {
			at += tick
			label = fmt.Sprintf("%02d:%02d", at/60, at%60)
		}
		snapshot.Points[i] = uichart.LineChartPoint{ID: fmt.Sprint(at), Label: label, X: float64(at)}
	}
	for k := 0; k < count; k++ {
		series := uichart.LineChartSeries{ID: fmt.Sprintf("series-%d", k), Label: lineCopy(language, fmt.Sprintf("Series%d", k)), Values: make([]float64, n)}
		for i := range n {
			x := float64(i + tick)
			v := 42 + 12*math.Sin(x*.55+float64(k)) + 7*math.Cos(x*.9) + float64(k)*16
			if index == 3 {
				v = []float64{24, 24, 36, 36, 36, 48, 48, 42, 42, 60, 60, 60}[i]
			}
			if update%2 == 1 {
				v += 8*math.Sin(float64(i)*.7) + 5
			}
			if missing && (i == 5 || i == 6) {
				v = math.NaN()
			}
			series.Values[i] = math.Round(v*10) / 10
		}
		snapshot.Series = append(snapshot.Series, series)
	}
	return snapshot
}

func (d *lineChartDemo) fixtureKey(index int, language string) lineDemoKey {
	return lineDemoKey{language, index, d.Tick.Get(), d.Update.Get(), d.Missing.Get()}
}

func (k lineDemoKey) snapshot() uichart.LineChartSnapshot {
	return lineFixture(k.Index, k.Tick, k.Update, k.Missing, k.Language)
}

func lineCurve(index int) chart.Curve {
	if index == 1 || index == 2 || index == 5 {
		return chart.CurveMonotone
	}
	if index == 3 {
		return chart.CurveStepAfter
	}
	return chart.CurveLinear
}
func (d *lineChartDemo) options(index int, language string) uichart.LineChartOptions {
	o := uichart.LineChartOptions{Label: prop.Str(lineCopy(language, "ChartLabel")), Description: prop.Str(lineCopy(language, "InspectHelp")), Unit: prop.Str("Token/s"), Height: 250, Curve: lineCurve(index), Loading: d.loading, Error: func() string { return d.failure(language) }, FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) }}
	if index == 4 {
		o.Thresholds = func() []uichart.LineChartThreshold {
			return []uichart.LineChartThreshold{{Label: lineCopy(language, "Target"), Value: 55}}
		}
	}

	return o
}

func renderLineChart(index int, d *lineChartDemo, compact bool) {
	d.init(index)
	language := ui.Current().Locale()
	readers.WatchSnapshot(func() lineDemoKey { return d.fixtureKey(index, language) }, func(k, _ lineDemoKey) {
		if err := d.Chart.Replace(k.snapshot()); err != nil {
			panic(err)
		}
	})
	o := d.options(index, language)
	if compact {
		o.Label, o.Description, o.Unit = nil, nil, nil
		o.Height = 96
		o.HideLegend = true
		o.Thresholds = nil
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
			uichart.LineChart(state, opts).Disabled(d.Disabled.Get)
		})
	}
	if compact {
		galleryWithReduced(prop.True, mountChart, style.Width(style.Fill), style.MinWidth(0))
		return
	}
	galleryWithReduced(d.Reduced, mountChart, style.Width(style.Fill), style.MinWidth(0))
}

func (d *lineChartDemo) source(index int, language string) string {
	d.init(index)
	key := lineCodeKey{language, index, d.Mode.Get(), d.Update.Get(), d.Missing.Get(), d.Reduced.Get(), d.Disabled.Get(), d.Points.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		var b strings.Builder
		b.WriteString("// Initialize outside View; retain state on the original window model.\n// Replace accepts detached snapshots; NaN is a missing observation.\nsnapshot := chart.LineChartSnapshot{\n    Points: []chart.LineChartPoint{\n")
		fixture := lineFixture(index, 0, d.Update.Get(), d.Missing.Get(), language)
		if d.Mode.Get() == 3 {
			fixture = uichart.LineChartSnapshot{}
		}
		for _, p := range fixture.Points {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q, X: %g},\n", p.ID, p.Label, p.X)
		}
		b.WriteString("    },\n    Series: []chart.LineChartSeries{\n")
		for _, series := range fixture.Series {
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
		b.WriteString("    },\n}\nif err := model.Chart.Replace(snapshot); err != nil { return err }\n\n// View\n// Import mygochart \"github.com/egoist/mygo/ui/chart\" for the curve.\n")
		curve := map[chart.Curve]string{
			chart.CurveLinear:    "mygochart.CurveLinear",
			chart.CurveMonotone:  "mygochart.CurveMonotone",
			chart.CurveStepAfter: "mygochart.CurveStepAfter",
		}[lineCurve(index)]
		o := d.options(index, language)
		loadStr := "prop.False"
		if d.loading() {
			loadStr = "prop.True"
		}
		threshLine := ""
		if index == 4 {
			threshLine = fmt.Sprintf("    Thresholds: func() []chart.LineChartThreshold { return []chart.LineChartThreshold{{Label: %q, Value: 55}} },\n", lineCopy(language, "Target"))
		}
		disabledSuffix := ""
		if d.Disabled.Get() {
			disabledSuffix = ".Disabled(true)"
		}
		call := fmt.Sprintf("chart.LineChart(&model.Chart, chart.LineChartOptions{\n    Label: prop.Str(%q), Description: prop.Str(%q), Unit: prop.Str(%q), Height: 250,\n    Curve: %s, ShowPoints: %t,\n    Loading: %s, Error: prop.Str(%q),\n    FormatValue: func(v float64) string { return fmt.Sprintf(\"%%.0f\", v) },\n%s})%s", prop.ReadText(o.Label), prop.ReadText(o.Description), prop.ReadText(o.Unit), curve, d.Points.Get(), loadStr, d.failure(language), threshLine, disabledSuffix)
		if d.Reduced.Get() {
			call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
		}
		b.WriteString(call)
		if index == 5 {
			b.WriteString("\n// Your host supplies later observations with Chart.Replace inside Window.Update.\n// Preserve point IDs; cap retained samples at the host's intended window.\n// Stop the host's sampling job on disposal. The chart creates no timer.")
		}
		return b.String()
	})
}
func (s *State) lineChartSections(index int) documentDetail {
	d := &s.LineCharts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.LineCharts.Modules[index]
	}
	d.init(index)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: lineCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(860), style.MinWidth(0)).Children(func() { renderLineChart(index, d, false) })
			},
			Settings: func() {
				lang := ui.Current().Locale()
				d.controls(func() {
					checkbox.Checkbox(d.Points, checkbox.Options{Label: prop.Str(lineCopy(lang, "Points"))})
					checkbox.Checkbox(d.Missing, checkbox.Options{Label: prop.Str(lineCopy(lang, "Missing"))})
				}, func() {
					if index == 5 {
						checkbox.Checkbox(d.Paused, checkbox.Options{Label: prop.Str(lineCopy(lang, "Pause"))})
						button.Button(lineCopy(lang, "Reset"), button.Options{Style: button.Style{Size: button.Small}}).OnClick(d.resetSamples)
					}
				})
			},
		}},
		BuildCode: func() string { return d.source(index, s.locale) },
	}
}

func lineChartCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 285 + index, ID: lineChartIDs[index], Name: lineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: lineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: lineCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), Category: "数据展示", NavigationGroup: "专业组件", NavigationModule: "折线图", Topic: "line-chart", Guide: "line-chart", sourceFile: "line_chart.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.lineChartSections(index) }, render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.lineChartSections(index), size.ContentWidth)
		}}
}

func (d *lineChartDemo) resetSamples() {
	d.Tick.Set(0)
	d.reset.Set(d.reset.Peek() + 1)
}

// The route owns sampling, even when the module virtualizes the plot.
// No time is replayed after a pause, reset or change of owner.
type lineClock struct {
	cancel func()
}

func (clock *lineClock) stop() {
	if clock.cancel != nil {
		clock.cancel()
		clock.cancel = nil
	}
}

func (f *lineChartFamily) stop() {
	if f.clock != nil {
		f.clock.stop()
		f.clock = nil
	}
}

func (s *State) liveLineDemo() *lineChartDemo {
	if !s.closed {
		if s.Mode == "" && lineChartIndex(catalogEntry(s.Page).ID) == 5 {
			return &s.LineCharts.Forms[5]
		}
		if s.Mode == "module" && s.Browser.Module == browserModuleKey("数据可视化", "折线图") {
			return &s.LineCharts.Modules[5]
		}
	}
	return nil
}

// Call once when mounting each route. Close may also stop the family directly.
func (s *State) advanceLineSimulation() {
	f := &s.LineCharts
	f.stop()
	d := s.liveLineDemo()
	if d == nil {
		return
	}
	d.init(5)
	clock := &lineClock{}
	f.clock = clock
	ui.OnCleanup(func() {
		if f.clock == clock {
			f.stop()
		}
	})
	clock.bind(d, func() bool { return f.clock == clock && s.liveLineDemo() == d })
}

func (clock *lineClock) bind(d *lineChartDemo, owns func() bool) {
	c := ui.Current()
	active, hidden := c.WindowActive(), c.WindowHidden()
	running := func() bool {
		return active.Get() && !hidden.Get() && !d.Paused.Get() && !d.Disabled.Get() && d.Mode.Get() == 0
	}
	ui.Watch(func() int {
		if !running() {
			return -1
		}
		return d.reset.Get()
	}, func(generation, _ int) {
		if generation < 0 || !owns() {
			return
		}
		var sample func()
		sample = func() {
			clock.cancel = nil
			if !owns() || !running() || d.reset.Peek() != generation {
				return
			}
			// Publish last so a synchronous pause can cancel the next callback.
			clock.cancel = c.After(time.Second, sample)
			d.Tick.Set(d.Tick.Peek() + 1)
		}
		clock.cancel = c.After(time.Second, sample)
		ui.OnCleanup(clock.stop)
	})
}
