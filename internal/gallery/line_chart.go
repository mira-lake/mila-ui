package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/button"
	uichart "github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	Empty                                      uichart.LineChartState
	Chart                                      uichart.LineChartState
	Missing, Reduced, Disabled, Points, Paused bool
	Mode, Tick, Update                         int
	nextTick                                   time.Time
	initialized                                bool
	fixtureKey                                 lineDemoKey
	code                                       exampleCodeCache[lineCodeKey]
}
type lineChartFamily struct{ Forms, Modules, Previews [6]lineChartDemo }

func newLineChartFamily() lineChartFamily {
	var f lineChartFamily
	f.Forms[0].Points, f.Modules[0].Points, f.Previews[0].Points = true, true, true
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

func (d *lineChartDemo) prepare(index int, language string) {
	key := lineDemoKey{language, index, d.Tick, d.Update, d.Missing}
	if !d.initialized || key != d.fixtureKey {
		if err := d.Chart.Replace(lineFixture(index, d.Tick, d.Update, d.Missing, language)); err != nil {
			panic(err)
		}
		d.fixtureKey, d.initialized = key, true
	}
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
	o := uichart.LineChartOptions{Label: lineCopy(language, "ChartLabel"), Description: lineCopy(language, "InspectHelp"), Unit: "Token/s", Height: 250, Curve: lineCurve(index), ShowPoints: d.Points, Disabled: d.Disabled, ReduceMotion: d.Reduced, FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) }}
	if index == 4 {
		o.Thresholds = []uichart.LineChartThreshold{{Label: lineCopy(language, "Target"), Value: 55}}
	}
	switch d.Mode {
	case 1:
		o.Loading = true
	case 2:
		o.Error = lineCopy(language, "Failure")
	}
	return o
}
func renderLineChart(c *ui.Context, index int, d *lineChartDemo, compact bool) {
	d.prepare(index, c.Locale())
	o := d.options(index, c.Locale())
	if compact {
		o.Label, o.Description, o.Unit = "", "", ""
		o.Height = 96
		o.HideLegend = true
		o.ReduceMotion = true
		o.Thresholds = nil
	}
	c.Key("line-chart")
	if d.Mode == 3 {
		// Empty is a separate, retained demonstration state; it never erases
		// the last accepted observation when loading or refresh fails.
		uichart.LineChart(c, &d.Empty, o)
	} else {
		uichart.LineChart(c, &d.Chart, o)
	}
}
func (d *lineChartDemo) source(index int, language string) string {
	key := lineCodeKey{language, index, d.Mode, d.Update, d.Missing, d.Reduced, d.Disabled, d.Points}
	return d.code.get(key, func() string {
		var b strings.Builder
		b.WriteString("// Initialize outside View; retain state on the original window model.\n// Replace accepts detached snapshots; NaN is a missing observation.\nsnapshot := chart.LineChartSnapshot{\n    Points: []chart.LineChartPoint{\n")
		fixture := lineFixture(index, 0, d.Update, d.Missing, language)
		if d.Mode == 3 {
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
		b.WriteString("    },\n}\nif err := model.Chart.Replace(snapshot); err != nil { return err }\n\n// View: use c.Key before construction.\n// Import mygochart \"github.com/egoist/mygo/ui/chart\" for the curve.\nc.Key(\"line-chart\")\nchart.LineChart(c, &model.Chart, chart.LineChartOptions{\n")
		curve := map[chart.Curve]string{
			chart.CurveLinear:    "mygochart.CurveLinear",
			chart.CurveMonotone:  "mygochart.CurveMonotone",
			chart.CurveStepAfter: "mygochart.CurveStepAfter",
		}[lineCurve(index)]
		o := d.options(index, language)
		fmt.Fprintf(&b, "    Label: %q, Description: %q, Unit: %q, Height: 250,\n    Curve: %s, ShowPoints: %t, Disabled: %t, ReduceMotion: %t,\n    Loading: %t, Error: %q,\n    FormatValue: func(v float64) string { return fmt.Sprintf(\"%%.0f\", v) },\n", o.Label, o.Description, o.Unit, curve, o.ShowPoints, d.Disabled, d.Reduced, o.Loading, o.Error)
		if index == 4 {
			fmt.Fprintf(&b, "    Thresholds: []chart.LineChartThreshold{{Label: %q, Value: 55}},\n", lineCopy(language, "Target"))
		}
		b.WriteString("})")
		if index == 5 {
			b.WriteString("\n// Your host supplies later observations with Chart.Replace inside Window.Update.\n// Preserve point IDs; cap retained samples at the host's intended window.\n// Stop the host's sampling job on disposal. The chart creates no timer.")
		}
		return b.String()
	})
}
func (s *State) lineChartSections(index int) []documentSection {
	d := &s.LineCharts.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.LineCharts.Modules[index]
	}
	return []documentSection{
		{ID: "usage", Title: lineCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{ID: lineChartIDs[index], Label: lineCopy(c.Locale(), "Usage"), Code: d.source(index, c.Locale()), Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(860).MinWidth(0).Children(func() { renderLineChart(c, index, d, false) })
			}, Settings: func() {
				ui.Column(c).FillWidth().Gap(12).Children(func() {
					ui.Row(c).Wrap().Gap(12).Children(func() {
						checkbox.Checkbox(c, &d.Points, checkbox.CheckboxOptions{Label: lineCopy(c.Locale(), "Points")})
						checkbox.Checkbox(c, &d.Missing, checkbox.CheckboxOptions{Label: lineCopy(c.Locale(), "Missing")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: lineCopy(c.Locale(), "Reduced")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: lineCopy(c.Locale(), "Disabled")})
					})
					ui.Row(c).Wrap().Gap(8).Children(func() {
						for mode := 0; mode < 4; mode++ {
							c.Key(fmt.Sprintf("data-mode-%d", mode))
							variant := button.Quiet
							if d.Mode == mode {
								variant = button.Neutral
							}
							button.Button(c, lineCopy(c.Locale(), fmt.Sprintf("Mode%d", mode)), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: variant}}).OnClick(func() { d.Mode = mode })
						}
						c.Key("update-line")
						button.Button(c, lineCopy(c.Locale(), "Update"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() { d.Update++ })
						if index == 5 {
							checkbox.Checkbox(c, &d.Paused, checkbox.CheckboxOptions{Label: lineCopy(c.Locale(), "Pause")})
							c.Key("reset-line")
							button.Button(c, lineCopy(c.Locale(), "Reset"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small}}).OnClick(func() { d.Tick = 0; d.nextTick = time.Time{} })
						}
					})
				})
			}})
		}},
		{ID: "contract", Title: lineCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, lineCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}
func lineChartCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 285 + index, ID: lineChartIDs[index], Name: lineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: lineCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: lineCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), Category: "数据展示", NavigationGroup: "专业组件", NavigationModule: "折线图", Doc: "docs/components/line-chart.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.lineChartSections(index) }, render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.lineChartSections(index) {
				section.Body(c, size.ContentWidth)
			}
		}}
}

func (s *State) advanceLineSimulation(c *ui.Context) {
	visible := !s.closed && c.WindowActive() && !c.WindowHidden()
	detail := s.Mode == "" && lineChartIndex(catalogEntry(s.Page).ID) == 5
	module := s.Mode == "module" && s.Browser.Module == browserModuleKey("专业组件", "折线图")
	for _, slot := range []struct {
		d     *lineChartDemo
		shown bool
	}{{&s.LineCharts.Forms[5], detail}, {&s.LineCharts.Modules[5], module}} {
		d := slot.d
		active := visible && slot.shown && !d.Paused && !d.Disabled && d.Mode == 0
		if !active {
			d.nextTick = time.Time{}
			continue
		}
		if d.nextTick.IsZero() {
			d.nextTick = c.Now().Add(time.Second)
		}
		if !c.Now().Before(d.nextTick) {
			d.Tick++
			d.nextTick = c.Now().Add(time.Second)
		}
		c.After(d.nextTick.Sub(c.Now()))
	}
}
