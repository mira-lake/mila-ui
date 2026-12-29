package chart_test

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func barData() chart.BarChartSnapshot {
	return chart.BarChartSnapshot{Categories: []chart.BarChartCategory{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}}, Series: []chart.BarChartSeries{{ID: "s", Label: "Usage", Values: []float64{10, 0, math.NaN()}}}, Targets: []chart.BarChartTarget{{CategoryID: "a", Label: "Goal", Value: 12}}}
}
func TestBarChartDetachedAtomicSnapshotsAndRankIdentity(t *testing.T) {
	var s chart.BarChartState
	data := barData()
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("a")
	data.Categories[0].ID = "changed"
	data.Series[0].Values[0] = 999
	data.Targets[0].Value = 999
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Usage plot")})
	}, 640, 450)
	if s.InspectedID() != "a" || !hasReadoutPair(tt, "Usage", "10") || !hasReadoutPair(tt, "Goal", "12") {
		t.Fatal("snapshot aliases host data", tt.Texts())
	}
	bad := barData()
	bad.Targets = append(bad.Targets, chart.BarChartTarget{CategoryID: "absent", Value: 20})
	if s.Replace(bad) == nil || s.InspectedID() != "a" {
		t.Fatal("bad target partly adopted")
	}
	bad = barData()
	bad.Targets = append(bad.Targets, bad.Targets[0])
	if s.Replace(bad) == nil {
		t.Fatal("duplicate target adopted")
	}
	data = barData()
	data.Categories[0], data.Categories[2] = data.Categories[2], data.Categories[0]
	data.Series[0].Values[0], data.Series[0].Values[2] = data.Series[0].Values[2], data.Series[0].Values[0]
	if err := s.Replace(data); err != nil || s.InspectedID() != "a" {
		t.Fatal("rank replaced original category", err)
	}
	tt.Frame()
	if !hasReadoutPair(tt, "Goal", "12") {
		t.Fatal("reordering moved target to another category")
	}
}
func TestBarChartNativeHorizontalKeysAndStatusFocus(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	loading := ui.NewSignal(false)
	failure := ui.NewSignal("")
	disabled := ui.NewSignal(false)
	activated := ""
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Ranking"), Horizontal: true, Loading: loading.Get, Error: failure.Get, OnActivate: func(id string) { activated = id }}).Disabled(disabled)
	}, 640, 450)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Ranking")
	if !ok {
		t.Fatal("native plot missing")
	}
	r := plot.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W*.6, Y: r.Y + 8})
	tt.Key(0, ui.KeyEnd)
	if s.InspectedID() != "c" || !hasReadoutPair(tt, "Usage", "缺测") {
		t.Fatal("End did not read missing last category", s.InspectedID(), tt.Texts())
	}
	loading.Set(true)
	failure.Set("Refresh failed")
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if s.InspectedID() != "b" || !hasReadoutPair(tt, "Usage", "0") {
		t.Fatal("refresh lost focus or resting pointer stole keyboard selection", s.InspectedID(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if activated != "b" {
		t.Fatal("activation used rank instead of original ID", activated)
	}
	tt.Key(0, ui.KeyEscape)
	if s.InspectedID() != "" {
		t.Fatal("Escape did not clear")
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "" {
		t.Fatal("disabled chart accepted input")
	}
}

func TestBarChartCategoryTicksFollowOrientationAndSnapshot(t *testing.T) {
	var s chart.BarChartState
	data := chart.BarChartSnapshot{
		Series: []chart.BarChartSeries{{ID: "series", Label: "Usage", Values: []float64{1, 2, 3, 4, 5, 6}}},
	}
	for i := range 6 {
		data.Categories = append(data.Categories, chart.BarChartCategory{ID: fmt.Sprint(i), Label: fmt.Sprintf("Category %d", i+1)})
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	horizontal := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		ui.DynamicOn(horizontal.Get, func(h bool) {
			chart.BarChart(&s, chart.BarChartOptions{Horizontal: h})
		})
	}, 800, 400)
	check := func(label string, visible bool) {
		t.Helper()
		if _, got := tt.Find(label); got != visible {
			t.Fatalf("axis label %q present = %v, want %v", label, got, visible)
		}
	}
	check("Category 1", true)
	check("Category 2", true)
	check("Category 6", true)

	// Narrow vertical layout reduces bottom tick density automatically to prevent overlap.
	tt.Resize(float32(240), float32(400))
	tt.Frame()
	check("Category 1", true)
	check("Category 2", false)

	horizontal.Set(true)
	tt.Frame()
	check("Category 2", true)
	data.Categories[0].Label = "New first category"
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	check("Category 1", false)
	check("New first category", true)
	check("Category 2", true)

	horizontal.Set(false)
	tt.Frame()
	check("New first category", true)
	check("Category 2", false)
	tt.Resize(float32(800), float32(400))
	tt.Frame()
	check("Category 2", true)
	check("Category 6", true)
}

func TestBarChartWideWeekdaysAndCompactDecimalTicks(t *testing.T) {
	var s chart.BarChartState
	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	data := chart.BarChartSnapshot{
		Series: []chart.BarChartSeries{{ID: "usage", Label: "Usage", Values: []float64{0.5, 1.0, 1.5, 2.0, 1.2, 0.8, 1.0}}},
	}
	for i, d := range days {
		data.Categories = append(data.Categories, chart.BarChartCategory{ID: fmt.Sprintf("d%d", i), Label: d})
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Label:      prop.Str("Weekly usage"),
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 2}),
			HideLegend: true,
		})
	}, 760, 400)

	// Wide viewport keeps every weekday label without needless thinning.
	for _, day := range days {
		if _, ok := tt.Find(day); !ok {
			t.Fatalf("wide bar chart dropped weekday label %q: %v", day, tt.Texts())
		}
	}
	// Default fractional axis trims trailing .0 on integers while keeping real decimals.
	for _, want := range []string{"0", "0.5", "1", "1.5", "2"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("missing compact numeric tick %q: %v", want, tt.Texts())
		}
	}
	for _, bad := range []string{"0.0", "1.0", "2.0"} {
		if _, ok := tt.Find(bad); ok {
			t.Fatalf("integer axis tick retained trailing .0 (%q): %v", bad, tt.Texts())
		}
	}

	// Narrow viewport automatically reduces category label density.
	tt.Resize(float32(180), float32(400))
	tt.Frame()
	shown := 0
	for _, day := range days {
		if _, ok := tt.Find(day); ok {
			shown++
		}
	}
	if shown == 0 || shown >= len(days) {
		t.Fatalf("narrow bar chart should thin weekday ticks, got %d/%d shown: %v", shown, len(days), tt.Texts())
	}

	// All-hidden and empty snapshots remain safe.
	s.SetSeriesVisible("usage", false)
	tt.Frame()
	if !tt.HasText("所有序列已隐藏") {
		t.Fatalf("all-hidden bar chart missing notice: %v", tt.Texts())
	}
	if err := s.Replace(chart.BarChartSnapshot{}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func TestBarChartDisabledAndHorizontalWidthAdaptation(t *testing.T) {
	var s chart.BarChartState
	data := chart.BarChartSnapshot{
		Series: []chart.BarChartSeries{{ID: "usage", Label: "Usage", Values: []float64{10000, 25000, 50000, 75000, 100000, 125000}}},
	}
	for i := range 6 {
		data.Categories = append(data.Categories, chart.BarChartCategory{
			ID:    fmt.Sprint(i),
			Label: fmt.Sprintf("Category %d", i+1),
		})
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}

	colW := ui.NewSignal(float32(220))
	disabled := ui.NewSignal(true)
	horizontal := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(colW)).Children(func() {
			ui.DynamicOn(horizontal.Get, func(h bool) {
				chart.BarChart(&s, chart.BarChartOptions{
					Horizontal: h,
					HideLegend: true,
				}).Disabled(disabled)
			})
		})
	}, 800, 420)
	tt.Frame()
	if pending(tt) {
		t.Fatal("disabled narrow bar chart did not settle")
	}
	if _, ok := tt.Find("Category 2"); ok {
		t.Fatalf("disabled narrow vertical bar chart did not thin category ticks: %v", tt.Texts())
	}

	// Expanding while disabled restores full category labels cleanly.
	colW.Set(760)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("Category 2"); !ok || pending(tt) {
		t.Fatalf("disabled wide vertical bar chart did not restore ticks or settle: pending=%v texts=%v", pending(tt), tt.Texts())
	}

	// Switching from wide vertical to narrow horizontal observes horizontal plot width
	// (accounting for the left category rail) instead of reusing vertical's plotW.
	disabled.Set(false)
	horizontal.Set(true)
	colW.Set(240)
	tt.Frame()
	tt.Frame()
	if pending(tt) {
		t.Fatal("narrow horizontal bar chart did not settle")
	}
	// Verify bottom numeric ticks stay non-overlapping inside the narrow horizontal plot.
	var prev ui.Rect
	found := 0
	for _, label := range []string{"0", "50000", "100000", "150000"} {
		if r, ok := tt.Find(label); ok {
			if found > 0 && r.X < prev.X+prev.W {
				t.Fatalf("narrow horizontal numeric tick %q overlapped previous tick: prev=%+v curr=%+v", label, prev, r)
			}
			prev = r
			found++
		}
	}
	if found == 0 {
		t.Fatalf("narrow horizontal bar chart lost all numeric ticks: %v", tt.Texts())
	}
}

func TestBarChartNormalizedMissingAndLegend(t *testing.T) {
	var s chart.BarChartState
	data := chart.BarChartSnapshot{Categories: []chart.BarChartCategory{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, Series: []chart.BarChartSeries{{ID: "first", Label: "Input", Values: []float64{10, math.NaN()}}, {ID: "second", Label: "Output", Values: []float64{30, 5}}}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Shares"), Mode: chart.BarNormalized})
	}, 640, 450)
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyHome)
	if !hasReadoutPair(tt, "Input", "10 · 25.0%") || !hasReadoutPair(tt, "Output", "30 · 75.0%") {
		t.Fatal("shares disagree with values", tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	plot, _ := tt.AccessByRole(ui.RoleGroup, "Shares")
	if !strings.Contains(plot.Value, "占比未知") || !hasReadoutPair(tt, "合计", "缺测") {
		t.Fatal("missing share became zero", tt.Texts())
	}
	if err := tt.Click("Input"); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	tt.Frame()
	if !hasReadoutPair(tt, "Output", "5 · 100.0%") {
		t.Fatal("hidden source remained in denominator", tt.Texts())
	}
}
func TestBarChartTransitionsSettleAndActivationCanReplaceData(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(barData()); err != nil {
		t.Fatal(err)
	}
	builds := 0
	reduced := ui.NewSignal(false)
	activated := ""
	tt := newPlotTester(t, func() {
		builds++
		theme.WithReducedMotion(reduced, func() {
			chart.BarChart(&s, chart.BarChartOptions{OnActivate: func(id string) {
				activated = id
				if err := s.Replace(chart.BarChartSnapshot{}); err != nil {
					t.Fatal(err)
				}
			}})
		})
	}, 640, 450)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || pending(tt) {
		t.Fatal("idle chart keeps rebuilding")
	}
	data := barData()
	data.Series[0].Values[0] = 20
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(70 * time.Millisecond)
	reduced.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	if pending(tt) {
		t.Fatal("reduced transition did not settle")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if activated != "a" {
		t.Fatal("activation lost original ID", activated)
	}
}

func TestBarChartReducedMotionSnapsBarsAndTargets(t *testing.T) {
	for _, mode := range []struct {
		name               string
		scoped, preference bool
	}{
		{name: "motion enabled"},
		{name: "scoped reduced motion", scoped: true},
		{name: "system preference", preference: true},
	} {
		for _, mark := range []struct {
			name, before, after string
			update              func(*chart.BarChartSnapshot, *ui.Theme)
		}{
			{"bar", "First, Usage: 10", "First, Usage: -20", func(data *chart.BarChartSnapshot, _ *ui.Theme) {
				data.Series[0].Values[0] = -20
			}},
			{"target", "Goal: 12", "Goal: 30", func(data *chart.BarChartSnapshot, palette *ui.Theme) {
				data.Targets[0].Value = 30
				// Native transitions can still animate colors under the system preference.
				palette.Warning = style.RGB(255, 0, 255)
			}},
		} {
			t.Run(mode.name+"/"+mark.name, func(t *testing.T) {
				var state chart.BarChartState
				data := barData()
				if err := state.Replace(data); err != nil {
					t.Fatal(err)
				}
				palette := ui.LightTheme()
				tt := testkit.New(t, func() {
					c := ui.Current()
					c.SetTheme(palette)
					build := func() {
						chart.BarChart(&state, chart.BarChartOptions{
							HideLegend:    true,
							Range:         staticRange(&chart.LineChartRange{Min: -50, Max: 50}),
							NegativeColor: style.RGB(255, 0, 255),
						})
					}
					if mode.scoped {
						theme.WithReducedMotion(ui.NewSignal(true), build)
					} else {
						build()
					}
				}, testkit.WithSize(640, 450), testkit.WithoutTheme(), testkit.WithReduceMotion(mode.preference)).Tester
				tt.Frame()
				tt.Frame()
				before, ok := tt.Find(mark.before)
				if !ok || before.H <= 0 {
					t.Fatalf("initial %s mark missing: %v", mark.name, before)
				}
				mark.update(&data, palette)
				if err := state.Replace(data); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				snap := mode.scoped || mode.preference
				if pending, want := pending(tt), !snap; pending != want {
					t.Errorf("pending animation frame = %v, want %v", pending, want)
				}
				after, ok := tt.Find(mark.after)
				if !ok {
					t.Fatalf("updated %s mark missing", mark.name)
				}
				tt.Advance(time.Second)
				settled, ok := tt.Find(mark.after)
				if !ok || settled == before {
					t.Fatalf("%s mark did not move: before %v, settled %v", mark.name, before, settled)
				}
				if snap && after != settled {
					t.Errorf("%s mark did not snap: first frame %v, settled %v", mark.name, after, settled)
				}
			})
		}
	}
}

func TestBarChartNegativeReadoutSwatchMatchesNegativeColor(t *testing.T) {
	var state chart.BarChartState
	if err := state.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "mon", Label: "Mon"},
			{ID: "tue", Label: "Tue"},
			{ID: "thu", Label: "Thu"},
		},
		Series: []chart.BarChartSeries{
			{ID: "delta", Label: "Delta", Values: []float64{12, 18, -9}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	negColor := style.RGB(232, 108, 146)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := app.Tokens()
	posColor := tok.Chart.Series[0]
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Label:         prop.Str("Daily Delta"),
				NegativeColor: negColor,
			})
		})
	}, 640, 360)
	tt.Frame()

	colorMatches := func(a, b style.Color) bool {
		dr := int(a.R) - int(b.R)
		dg := int(a.G) - int(b.G)
		db := int(a.B) - int(b.B)
		return dr >= -12 && dr <= 12 && dg >= -12 && dg <= 12 && db >= -12 && db <= 12
	}
	hasSwatchColor := func(want style.Color) bool {
		// Locate the readout value text and scan the swatch area immediately to the left of the series label on the same row.
		labelBox, ok := tt.Find("-9")
		if !ok {
			labelBox, ok = tt.Find("18")
		}
		if !ok {
			return false
		}
		img := tt.Image()
		// Scan across the readout row to the left of the numeric value.
		x0 := max(0, int(labelBox.X-160))
		x1 := int(labelBox.X)
		y0 := max(0, int(labelBox.Y-4))
		y1 := min(img.Bounds().Dy(), int(labelBox.Y+labelBox.H+4))
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				if colorMatches(style.RGB(px.R, px.G, px.B), want) {
					return true
				}
			}
		}
		return false
	}

	// Inspect negative category ("Thu", value -9) by moving pointer onto its bar.
	negBar, ok := tt.Find("Thu, Delta: -9")
	if !ok {
		t.Fatal("missing negative bar mark")
	}
	tt.MoveTo(ui.Point{X: negBar.X + negBar.W/2, Y: negBar.Y + negBar.H/2})
	tt.Frame()
	if !hasSwatchColor(negColor) {
		t.Fatalf("negative bar readout swatch did not use NegativeColor %v", negColor)
	}
	if hasSwatchColor(posColor) {
		t.Fatalf("negative bar readout swatch erroneously painted positive series color %v", posColor)
	}

	// Inspect positive category ("Tue", value +18).
	posBar, ok := tt.Find("Tue, Delta: 18")
	if !ok {
		t.Fatal("missing positive bar mark")
	}
	tt.MoveTo(ui.Point{X: posBar.X + posBar.W/2, Y: posBar.Y + posBar.H/2})
	tt.Frame()
	if !hasSwatchColor(posColor) {
		t.Fatalf("positive bar readout swatch did not use positive series color %v", posColor)
	}
}

func BenchmarkBarChartGrouped(b *testing.B) {
	benchmarkBarChart(b, chart.BarGrouped)
}

func BenchmarkBarChartStacked(b *testing.B) {
	benchmarkBarChart(b, chart.BarStacked)
}

func BenchmarkBarChartSingleValueUpdate(b *testing.B) {
	for _, n := range []int{12, 256, 2048} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var s chart.BarChartState
			data := chart.BarChartSnapshot{
				Categories: make([]chart.BarChartCategory, n),
				Series: []chart.BarChartSeries{
					{ID: "a", Label: "Alpha", Values: make([]float64, n)},
					{ID: "b", Label: "Beta", Values: make([]float64, n)},
					{ID: "c", Label: "Gamma", Values: make([]float64, n)},
				},
			}
			for i := range n {
				data.Categories[i] = chart.BarChartCategory{ID: fmt.Sprintf("c%d", i), Label: fmt.Sprintf("Cat %d", i)}
				for k := range data.Series {
					data.Series[k].Values[i] = float64((i+k)%20 + 1)
				}
			}
			if err := s.Replace(data); err != nil {
				b.Fatal(err)
			}
			tt := newReducedPlotTester(b, func() {
				chart.BarChart(&s, chart.BarChartOptions{
					Mode:       chart.BarGrouped,
					HideLegend: true,
					Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
				})
			}, 800, 320)
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				data.Series[0].Values[n-1] = 100 - data.Series[0].Values[n-1]
				if err := s.Replace(data); err != nil {
					b.Fatal(err)
				}
				tt.Frame()
			}
		})
	}
}

func benchmarkBarChart(b *testing.B, mode chart.BarChartMode) {
	var s chart.BarChartState
	data := chart.BarChartSnapshot{Series: []chart.BarChartSeries{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}}}
	for i := range 12 {
		data.Categories = append(data.Categories, chart.BarChartCategory{ID: fmt.Sprint(i), Label: fmt.Sprint(i)})
		for k := range data.Series {
			v := float64(i + k + 1)
			if mode == chart.BarStacked && k == 1 {
				v = -v
			}
			data.Series[k].Values = append(data.Series[k].Values, v)
		}
	}
	if err := s.Replace(data); err != nil {
		b.Fatal(err)
	}
	tt := newReducedPlotTester(b, func() { chart.BarChart(&s, chart.BarChartOptions{Mode: mode}) }, 800, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func TestBarChartLazyCacheSparseHiddenCustomFormatAndClear(t *testing.T) {
	t.Run("sparse-hidden-custom-format", func(t *testing.T) {
		const (
			numCats   = 120
			numSeries = 24
		)
		buildSnapshot := func(offset float64) chart.BarChartSnapshot {
			cats := make([]chart.BarChartCategory, numCats)
			for i := range cats {
				cats[i] = chart.BarChartCategory{ID: fmt.Sprintf("c%d", i), Label: fmt.Sprintf("Cat %d", i)}
			}
			series := make([]chart.BarChartSeries, numSeries)
			for k := range series {
				vals := make([]float64, numCats)
				for i := range vals {
					vals[i] = math.NaN()
				}
				if k == 0 {
					vals[0] = 10 + offset
					vals[40] = 25 + offset
					vals[80] = 40 + offset
					vals[119] = 55 + offset
				} else {
					for i := range vals {
						vals[i] = float64(i+k) + offset
					}
				}
				series[k] = chart.BarChartSeries{
					ID:     fmt.Sprintf("s%d", k),
					Label:  fmt.Sprintf("Series %d", k),
					Values: vals,
				}
			}
			return chart.BarChartSnapshot{Categories: cats, Series: series}
		}

		var s chart.BarChartState
		if err := s.Replace(buildSnapshot(0)); err != nil {
			t.Fatal(err)
		}
		for k := 1; k < numSeries; k++ {
			s.SetSeriesVisible(fmt.Sprintf("s%d", k), false)
		}
		customCalls := 0
		opts := chart.BarChartOptions{
			Mode: chart.BarStacked,
			FormatValue: func(v float64) string {
				customCalls++
				return fmt.Sprintf("custom=%.0f", v)
			},
		}
		tt := newReducedPlotTester(t, func() {
			chart.BarChart(&s, opts)
		}, 720, 360)
		tt.Frame()

		if _, ok := tt.Find("Cat 0, Series 0: custom=10"); !ok {
			t.Fatal("missing custom-formatted visible sparse mark")
		}
		if customCalls == 0 {
			t.Fatal("expected custom FormatValue to be invoked for visible marks")
		}

		// Updating data with 23 hidden series and 116 NaN categories must not
		// eagerly allocate keys/labels for all 2,880 matrix cells.
		step := 0.0
		allocs := testing.AllocsPerRun(5, func() {
			step++
			if err := s.Replace(buildSnapshot(step)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
		})
		if allocs > 2000 {
			t.Fatalf("sparse/hidden Replace+Frame allocated %.0f objects (looks like eager full-matrix caching)", allocs)
		}
	})

	t.Run("shrink-and-empty-release-references", func(t *testing.T) {
		bigIDA := strings.Repeat("A", 4096)
		weakA := weak.Make(unsafe.StringData(bigIDA))
		bigIDB := strings.Repeat("B", 4096)
		weakB := weak.Make(unsafe.StringData(bigIDB))

		var s chart.BarChartState
		if err := s.Replace(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: bigIDA, Label: "First"},
				{ID: "c1", Label: "Second"},
			},
			Series: []chart.BarChartSeries{
				{ID: "s0", Label: "Metric", Values: []float64{12, 24}},
			},
		}); err != nil {
			t.Fatal(err)
		}

		tt := newReducedPlotTester(t, func() {
			chart.BarChart(&s, chart.BarChartOptions{Mode: chart.BarStacked})
		}, 600, 320)
		tt.Frame()

		// Shrink to 1 category with a new ID; bigIDA must not remain retained in cache tail.
		bigIDA = ""
		if err := s.Replace(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: bigIDB, Label: "Only"},
			},
			Series: []chart.BarChartSeries{
				{ID: "s0", Label: "Metric", Values: []float64{7}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()

		for range 6 {
			runtime.GC()
			if weakA.Value() == nil {
				break
			}
		}
		if weakA.Value() != nil {
			t.Fatal("shrinking bar chart snapshot left previous category ID retained in cache")
		}

		// Replace with empty snapshot; bigIDB must be cleared immediately even on early return.
		bigIDB = ""
		if err := s.Replace(chart.BarChartSnapshot{}); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()

		for range 6 {
			runtime.GC()
			if weakB.Value() == nil {
				break
			}
		}
		if weakB.Value() != nil {
			t.Fatal("emptying bar chart snapshot left previous category ID retained in cache")
		}
	})
}

func BenchmarkBarChartMultiSeriesUpdate(b *testing.B) {
	const nCats = 64
	for _, nSeries := range []int{8, 16, 24, 32} {
		b.Run(fmt.Sprintf("64x%d", nSeries), func(b *testing.B) {
			cats := make([]chart.BarChartCategory, nCats)
			for i := range nCats {
				cats[i] = chart.BarChartCategory{ID: fmt.Sprintf("c%d", i), Label: fmt.Sprintf("C%d", i)}
			}
			series := make([]chart.BarChartSeries, nSeries)
			for k := range nSeries {
				vals := make([]float64, nCats)
				for i := range nCats {
					vals[i] = float64(10 + (i+k)%40)
				}
				series[k] = chart.BarChartSeries{ID: fmt.Sprintf("s%d", k), Label: fmt.Sprintf("S%d", k), Values: vals}
			}
			snap := chart.BarChartSnapshot{Categories: cats, Series: series}
			var s chart.BarChartState
			if err := s.Replace(snap); err != nil {
				b.Fatal(err)
			}
			tt := newReducedPlotTester(b, func() {
				chart.BarChart(&s, chart.BarChartOptions{
					Mode:       chart.BarStacked,
					HideLegend: true,
					Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 2000}),
				})
			}, 640, 320)
			// Warm both double buffers.
			for step := range 4 {
				snap.Series[0].Values[nCats-1] = float64(20 + step%2)
				if err := s.Replace(snap); err != nil {
					b.Fatal(err)
				}
				tt.Frame()
			}
			step := 0
			b.ReportAllocs()
			for b.Loop() {
				step++
				snap.Series[0].Values[nCats-1] = float64(25 + step%2)
				if err := s.Replace(snap); err != nil {
					b.Fatal(err)
				}
				tt.Frame()
			}
		})
	}
}

func BenchmarkBarChartSparseInitialBuild(b *testing.B) {
	const (
		nCats   = 2048
		nSeries = 64
	)
	for _, tc := range []struct {
		name    string
		fillVal float64
	}{
		{"2048x64_missing", math.NaN()},
		{"2048x64_out_of_range", -50},
	} {
		b.Run(tc.name, func(b *testing.B) {
			cats := make([]chart.BarChartCategory, nCats)
			for i := range nCats {
				cats[i] = chart.BarChartCategory{ID: fmt.Sprintf("c%d", i), Label: fmt.Sprintf("C%d", i)}
			}
			series := make([]chart.BarChartSeries, nSeries)
			for k := range nSeries {
				vals := make([]float64, nCats)
				for i := range nCats {
					vals[i] = tc.fillVal
				}
				vals[k] = float64(20 + k%50)
				series[k] = chart.BarChartSeries{ID: fmt.Sprintf("s%d", k), Label: fmt.Sprintf("S%d", k), Values: vals}
			}
			snap := chart.BarChartSnapshot{Categories: cats, Series: series}
			rng := &chart.LineChartRange{Min: 0, Max: 100}
			b.ReportAllocs()
			for b.Loop() {
				var s chart.BarChartState
				if err := s.Replace(snap); err != nil {
					b.Fatal(err)
				}
				tt := newReducedPlotTester(b, func() {
					chart.BarChart(&s, chart.BarChartOptions{
						Mode:       chart.BarGrouped,
						HideLegend: true,
						Range:      staticRange(rng),
					})
				}, 640, 320)
				snap.Series[0].Values[0] = 35
				if err := s.Replace(snap); err != nil {
					b.Fatal(err)
				}
				tt.Frame()
				snap.Series[0].Values[0] = 20
			}
		})
	}
}

func TestDenseBarsRemainVisible(t *testing.T) {
	const n = 2000
	data := chart.BarChartSnapshot{
		Categories: make([]chart.BarChartCategory, n),
		Series:     []chart.BarChartSeries{{ID: "s", Label: "Usage", Values: make([]float64, n)}},
	}
	for i := range n {
		id := fmt.Sprint(i)
		data.Categories[i] = chart.BarChartCategory{ID: id, Label: id}
		data.Series[0].Values[i] = -10
	}
	var state chart.BarChartState
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	for _, horizontal := range []bool{false, true} {
		tt := newReducedPlotTester(t, func() {
			chart.BarChart(&state, chart.BarChartOptions{
				Height: 260, Horizontal: horizontal, HideValueAxis: true, HideLegend: true,
				NegativeColor: style.RGB(255, 0, 255),
			})
		}, 508, 400)
		img := tt.Image()
		ink := 0
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				c := img.RGBAAt(x, y)
				if c.R > 240 && c.B > 240 && c.G < 20 {
					ink++
				}
			}
		}
		if ink < 10000 {
			t.Errorf("horizontal=%v: only %d bar pixels", horizontal, ink)
		}
		state.Inspect("0")
		tt.Frame()
		first, ok := tt.AccessNamed("0, Usage: -10")
		if !ok {
			t.Fatal("missing first bar")
		}
		point := first.Bounds.Center()
		c := tt.Image().RGBAAt(int(point.X), int(point.Y))
		if c.R < 240 || c.B < 240 || c.G > 20 {
			t.Errorf("horizontal=%v: selected bar covered at %v: %v", horizontal, point, c)
		}
		state.Inspect("")
		tt.Close()
	}
}

func TestDenseGroupedBarsKeepLegendHighlight(t *testing.T) {
	const n = 1000
	data := chart.BarChartSnapshot{
		Categories: make([]chart.BarChartCategory, n),
		Series: []chart.BarChartSeries{
			{ID: "a", Label: "First", Color: style.RGB(255, 0, 255), Values: make([]float64, n)},
			{ID: "b", Label: "Second", Color: style.RGB(0, 255, 0), Values: make([]float64, n)},
		},
	}
	for i := range n {
		id := fmt.Sprint(i)
		data.Categories[i] = chart.BarChartCategory{ID: id, Label: id}
		data.Series[0].Values[i], data.Series[1].Values[i] = 10, 10
	}
	var state chart.BarChartState
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&state, chart.BarChartOptions{Mode: chart.BarGrouped, HideValueAxis: true})
	}, 508, 400)
	legend, ok := tt.AccessByRole(ui.RoleToggleButton, "First")
	if !ok {
		t.Fatal("missing legend")
	}
	tt.MoveTo(legend.Bounds.Center())
	tt.Frame()
	first, ok := tt.AccessNamed("0, First: 10")
	if !ok {
		t.Fatal("missing bar")
	}
	p := first.Bounds.Center()
	if c := tt.Image().RGBAAt(int(p.X), int(p.Y)); c.R < 240 || c.B < 240 || c.G > 20 {
		t.Errorf("highlighted series covered at %v: %v", p, c)
	}
}
