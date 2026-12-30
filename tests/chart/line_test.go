package chart_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func hasReadoutPair(tt *ui.Tester, label, value string) bool {
	texts := tt.Texts()
	for i := 0; i+1 < len(texts); i++ {
		if texts[i] == label && texts[i+1] == value {
			return true
		}
	}
	return false
}

func lineData() chart.LineChartSnapshot {
	return chart.LineChartSnapshot{Points: []chart.LineChartPoint{{ID: "a", Label: "10:00", X: 0}, {ID: "b", Label: "10:05", X: 5}, {ID: "c", Label: "10:15", X: 15}}, Series: []chart.LineChartSeries{{ID: "s", Label: "Output", Values: []float64{0, 42, math.NaN()}}}}
}
func TestLineChartSnapshotsAreDetachedAndAtomic(t *testing.T) {
	var s chart.LineChartState
	data := lineData()
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	s.SetSeriesVisible("s", false)
	data.Points[1].ID = "mutated"
	data.Series[0].Values[1] = 999
	if s.InspectedID() != "b" {
		t.Fatal("snapshot aliases host points")
	}
	invalid := []chart.LineChartSnapshot{lineData(), lineData(), lineData(), lineData(), lineData()}
	invalid[0].Points[1].X = 0
	invalid[1].Series[0].Values = invalid[1].Series[0].Values[:2]
	invalid[2].Series[0].Values[0] = math.Inf(1)
	invalid[3].Points[0].ID = "b"
	invalid[4].Points[1].X = math.NaN()
	for _, bad := range invalid {
		if s.Replace(bad) == nil || s.InspectedID() != "b" || s.SeriesVisible("s") {
			t.Fatal("invalid update changed accepted state")
		}
	}
	s.SetSeriesVisible("s", true)
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{HideLegend: true})
	}, 600, 400)
	if !hasReadoutPair(tt, "Output", "42") || tt.HasText("999") {
		t.Fatal("snapshot aliases host values", tt.Texts())
	}
	next := lineData()
	next.Points = next.Points[1:]
	next.Series[0].Values = next.Series[0].Values[1:]
	if err := s.Replace(next); err != nil || s.InspectedID() != "b" {
		t.Fatal("selection followed index instead of ID", err)
	}
	if err := s.Replace(chart.LineChartSnapshot{}); err != nil || s.InspectedID() != "" || s.SeriesVisible("s") {
		t.Fatal("empty snapshot retained removed state")
	}
}
func TestLineChartNativeInspectionActivationAndVisibility(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	var activated, inspected []string
	disabled := ui.NewSignal(false)
	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Trend"), OnInspect: func(id string) { inspected = append(inspected, id) }, OnActivate: func(id string) { activated = append(activated, id) }}).Disabled(disabled)
	}, 640, 450)
	tt.Key(0, ui.KeyTab) // native legend
	tt.Key(0, ui.KeySpace)
	if s.SeriesVisible("s") {
		t.Fatal("native legend did not hide series")
	}
	tt.Key(0, ui.KeySpace)
	if !s.SeriesVisible("s") {
		t.Fatal("native legend did not restore series")
	}
	tt.Key(0, ui.KeyTab) // native chart.Select focus stop
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "a" || !hasReadoutPair(tt, "Output", "0") || len(activated) != 0 {
		t.Fatal("inspection applied an action or zero disappeared", s.InspectedID(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnd)
	if s.InspectedID() != "c" || !tt.HasText("缺测") {
		t.Fatal("missing sample became zero", s.InspectedID(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 1 || activated[0] != "c" {
		t.Fatal("activation lost original point", activated)
	}
	tt.Key(0, ui.KeyEscape)
	if s.InspectedID() != "" || len(inspected) == 0 || inspected[len(inspected)-1] != "" {
		t.Fatal("Escape did not clear inspection", inspected)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if s.InspectedID() != "" || len(activated) != 1 {
		t.Fatal("disabled plot accepted input")
	}
}
func TestLineChartFiniteMotionAndStates(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	builds := 0
	reduced := ui.NewSignal(false)
	loading := ui.NewSignal(false)
	failure := ui.NewSignal("")
	tt := newPlotTester(t, func() {
		builds++
		theme.WithReducedMotion(reduced, func() {
			chart.LineChart(&s, chart.LineChartOptions{Loading: loading.Get, Error: failure.Get})
		})
	}, 600, 400)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || pending(tt) {
		t.Fatal("settled plot kept rebuilding")
	}
	next := lineData()
	next.Series[0].Values[1] = 60
	if err := s.Replace(next); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(90 * time.Millisecond)
	reduced.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	before = builds
	tt.Advance(time.Second)
	if builds != before || pending(tt) {
		t.Fatal("reduced motion kept frames alive")
	}
	reduced.Set(false)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := s.Replace(next); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if pending(tt) {
		t.Fatal("system reduced motion requested another frame")
	}
	tt.SetPreferences(ui.Preferences{})
	next.Series[0].Values[1] = 70
	if err := s.Replace(next); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Advance(time.Second)
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if pending(tt) {
		t.Fatal("hidden update kept frames alive after the window returned")
	}
	loading.Set(true)
	failure.Set("Host refresh failed")
	s.Inspect("b")
	tt.Frame()
	if !tt.HasText(failure.Peek()) || !hasReadoutPair(tt, "Output", "70") {
		t.Fatal("refresh states cleared accepted observations")
	}
}

func BenchmarkLineChart36(b *testing.B) {
	var s chart.LineChartState
	data := chart.LineChartSnapshot{Series: []chart.LineChartSeries{{ID: "s", Label: "Output"}}}
	for i := range 36 {
		data.Points = append(data.Points, chart.LineChartPoint{ID: fmt.Sprint(i), Label: fmt.Sprint(i), X: float64(i)})
		data.Series[0].Values = append(data.Series[0].Values, 40+10*math.Sin(float64(i)))
	}
	if err := s.Replace(data); err != nil {
		b.Fatal(err)
	}
	tt := newReducedPlotTester(b, func() { chart.LineChart(&s, chart.LineChartOptions{}) }, 800, 400)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func TestLineChartRefreshKeepsPlotFocusAndOriginalSelection(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	loading := ui.NewSignal(false)
	failure := ui.NewSignal("")
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Refresh trend"), HideLegend: true, Loading: loading.Get, Error: failure.Get})
	}, 640, 450)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if s.InspectedID() != "c" {
		t.Fatal("plot did not receive native focus")
	}
	loading.Set(true)
	failure.Set("Refresh failed")
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if s.InspectedID() != "b" {
		t.Fatal("status insertion replaced the native plot or lost focus")
	}
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Refresh trend")
	if !ok || !plot.Focused || !strings.Contains(plot.Value, "42") {
		t.Fatal("native reading metadata lost", plot)
	}
}

func TestLineChartOriginalActivationCanReplaceHostData(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	fired := ""
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{HideLegend: true, OnActivate: func(id string) {
			fired = id
			if err := s.Replace(chart.LineChartSnapshot{Points: []chart.LineChartPoint{{ID: "replacement", X: 0}}, Series: []chart.LineChartSeries{{ID: "next", Values: []float64{8}}}}); err != nil {
				t.Fatal(err)
			}
		}})
	}, 640, 450)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if fired != "c" {
		t.Fatal("activation lost the original snapshot target", fired)
	}
}

func TestLineChartAxesKeepWindowEndpoints(t *testing.T) {
	var s chart.LineChartState
	data := chart.LineChartSnapshot{Series: []chart.LineChartSeries{{ID: "s", Label: "Output"}}}
	for i := range 36 {
		data.Points = append(data.Points, chart.LineChartPoint{ID: fmt.Sprint(i), Label: fmt.Sprintf("sample-%d", i), X: float64(i)})
		data.Series[0].Values = append(data.Series[0].Values, float64(i))
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{HideLegend: true})
	}, 390, 400)
	if !tt.HasText("sample-0") || !tt.HasText("sample-35") {
		t.Fatal("axis hid an actual window endpoint", tt.Texts())
	}
}

func TestLineChartRegularAxisEqualIntervalsAndCompactTicks(t *testing.T) {
	var s chart.LineChartState
	data := chart.LineChartSnapshot{
		Series: []chart.LineChartSeries{{ID: "s", Label: "Latency", Values: make([]float64, 12)}},
	}
	for i := range 12 {
		data.Points = append(data.Points, chart.LineChartPoint{
			ID:    fmt.Sprint(i),
			Label: fmt.Sprintf("%02d:00", i+8),
			X:     float64(i),
		})
		data.Series[0].Values[i] = 0.5 + float64(i%4)*0.5
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}

	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{
			Label:      prop.Str("Hourly latency"),
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 2}),
			HideLegend: true,
		})
	}, 800, 400)

	// Regular 12-hour timeline keeps equal intervals without appending an irregular 19:00 orphan.
	checkEqualIntervals := func(label string) int {
		t.Helper()
		var indices []int
		for i, p := range data.Points {
			if _, ok := tt.Find(p.Label); ok {
				indices = append(indices, i)
			}
		}
		if len(indices) < 2 {
			t.Fatalf("%s: expected at least 2 axis ticks, got %v (texts=%v)", label, indices, tt.Texts())
		}
		step := indices[1] - indices[0]
		for k := 2; k < len(indices); k++ {
			if indices[k]-indices[k-1] != step {
				t.Fatalf("%s: regular axis broke equal spacing: indices=%v texts=%v", label, indices, tt.Texts())
			}
		}
		return step
	}
	wideStep := checkEqualIntervals("wide")
	if _, ok := tt.Find("19:00"); ok && wideStep > 1 {
		t.Fatalf("regular axis appended irregular orphan end tick 19:00 with step=%d: %v", wideStep, tt.Texts())
	}

	// Default Y-axis ticks strip trailing .0 while keeping fractional ticks.
	for _, want := range []string{"0", "0.5", "1", "1.5", "2"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("missing compact numeric tick %q: %v", want, tt.Texts())
		}
	}
	for _, bad := range []string{"0.0", "1.0", "2.0"} {
		if _, ok := tt.Find(bad); ok {
			t.Fatalf("integer Y-axis tick kept trailing .0 (%q): %v", bad, tt.Texts())
		}
	}

	// Narrowing increases stride cleanly while preserving equal spacing.
	tt.Resize(float32(240), float32(400))
	tt.Frame()
	narrowStep := checkEqualIntervals("narrow")
	if narrowStep < wideStep {
		t.Fatalf("narrowing did not reduce or maintain tick density: wideStep=%d narrowStep=%d", wideStep, narrowStep)
	}

	// All-hidden and empty snapshots remain valid.
	s.SetSeriesVisible("s", false)
	tt.Frame()
	if !tt.HasText("所有序列已隐藏") {
		t.Fatalf("all-hidden line chart missing notice: %v", tt.Texts())
	}
	if err := s.Replace(chart.LineChartSnapshot{}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func TestLineChartActivateReplaceGrowthAndResizeNoPanic(t *testing.T) {
	for _, area := range []bool{false, true} {
		name := "line"
		if area {
			name = "area"
		}
		t.Run(name, func(t *testing.T) {
			var s chart.LineChartState
			small := chart.LineChartSnapshot{
				Points: []chart.LineChartPoint{
					{ID: "p0", Label: "08:00", X: 0},
					{ID: "p1", Label: "09:00", X: 1},
					{ID: "p2", Label: "10:00", X: 2},
				},
				Series: []chart.LineChartSeries{{ID: "s", Label: "Rate", Values: []float64{10, 20, 30}}},
			}
			if err := s.Replace(small); err != nil {
				t.Fatal(err)
			}
			large := chart.LineChartSnapshot{
				Series: []chart.LineChartSeries{{ID: "s", Label: "Rate", Values: make([]float64, 20)}},
			}
			for i := range 20 {
				large.Points = append(large.Points, chart.LineChartPoint{
					ID:    fmt.Sprintf("n%d", i),
					Label: fmt.Sprintf("%02d:00", i),
					X:     float64(i),
				})
				large.Series[0].Values[i] = float64(i * 5)
			}

			colW := ui.NewSignal(float32(720))
			activated := ""
			tt := newReducedPlotTester(t, func() {
				ui.Column().Style(style.Width(colW)).Children(func() {
					o := chart.LineChartOptions{
						Label:      prop.Str("Growth"),
						HideLegend: true,
						OnActivate: func(id string) {
							activated = id
							colW.Set(240)
							if err := s.Replace(large); err != nil {
								t.Fatal(err)
							}
						},
					}
					if area {
						chart.AreaChart(&s, chart.AreaChartOptions{LineChartOptions: o})
					} else {
						chart.LineChart(&s, o)
					}
				})
			}, 800, 420)

			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			tt.Frame()
			if activated != "p0" {
				t.Fatalf("expected activation of p0, got %q", activated)
			}
			if !tt.HasText("00:00") {
				t.Fatalf("replaced 20-point chart missing first tick: %v", tt.Texts())
			}
		})
	}
}

func TestLineChartSmallStepIrregularAndUltraNarrowSingleTick(t *testing.T) {
	// Tiny-step irregular X = [0, 1e-9, 1e-6] must not be misclassified as regular.
	var irregular chart.LineChartState
	if err := irregular.Replace(chart.LineChartSnapshot{
		Points: []chart.LineChartPoint{
			{ID: "a", Label: "TinyStart", X: 0},
			{ID: "b", Label: "TinyMid", X: 1e-9},
			{ID: "c", Label: "TinyEnd", X: 1e-6},
		},
		Series: []chart.LineChartSeries{{ID: "s", Label: "Signal", Values: []float64{1, 2, 3}}},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&irregular, chart.LineChartOptions{HideLegend: true})
	}, 420, 320)
	if !tt.HasText("TinyStart") || !tt.HasText("TinyEnd") || tt.HasText("TinyMid") {
		t.Fatalf("tiny-step irregular axis misclassified intermediate colliding tick: %v", tt.Texts())
	}

	// Ultra-narrow width degrades cleanly to one start tick for both regular and irregular axes.
	for _, tc := range []struct {
		name   string
		points []chart.LineChartPoint
	}{
		{
			name: "regular",
			points: []chart.LineChartPoint{
				{ID: "a", Label: "2026-11-29 08:00", X: 0},
				{ID: "b", Label: "2026-11-29 12:00", X: 1},
				{ID: "c", Label: "2026-11-29 16:00", X: 2},
			},
		},
		{
			name: "irregular",
			points: []chart.LineChartPoint{
				{ID: "a", Label: "2026-11-29 08:00", X: 0},
				{ID: "b", Label: "2026-11-29 09:00", X: 1},
				{ID: "c", Label: "2026-11-29 18:00", X: 10},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s chart.LineChartState
			if err := s.Replace(chart.LineChartSnapshot{
				Points: tc.points,
				Series: []chart.LineChartSeries{{ID: "s", Label: "Signal", Values: []float64{1, 2, 3}}},
			}); err != nil {
				t.Fatal(err)
			}
			narrow := newReducedPlotTester(t, func() {
				ui.Column().Style(style.Width(110)).Children(func() {
					chart.LineChart(&s, chart.LineChartOptions{HideLegend: true})
				})
			}, 400, 320)
			narrow.Frame()
			if !narrow.HasText(tc.points[0].Label) {
				t.Fatalf("%s ultra-narrow chart lost start tick: %v", tc.name, narrow.Texts())
			}
			if narrow.HasText(tc.points[len(tc.points)-1].Label) {
				t.Fatalf("%s ultra-narrow chart kept overlapping end tick: %v", tc.name, narrow.Texts())
			}
		})
	}
}

func TestLineChartDisabledAdaptsPlotWidthAndSettles(t *testing.T) {
	var s chart.LineChartState
	data := chart.LineChartSnapshot{
		Series: []chart.LineChartSeries{{ID: "s", Label: "Latency", Values: make([]float64, 12)}},
	}
	for i := range 12 {
		data.Points = append(data.Points, chart.LineChartPoint{
			ID:    fmt.Sprint(i),
			Label: fmt.Sprintf("%02d:00", i+8),
			X:     float64(i),
		})
		data.Series[0].Values[i] = float64(i + 1)
	}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	colW := ui.NewSignal(float32(210))
	tt := newReducedPlotTester(t, func() {
		ui.Column().Style(style.Width(colW)).Children(func() {
			chart.LineChart(&s, chart.LineChartOptions{
				HideLegend: true,
			}).Disabled(true)
		})
	}, 800, 400)
	tt.Frame()
	if pending(tt) {
		t.Fatal("disabled line chart did not settle after initial narrow width sync")
	}
	countTicks := func() int {
		n := 0
		for _, p := range data.Points {
			if _, ok := tt.Find(p.Label); ok {
				n++
			}
		}
		return n
	}
	narrowCount := countTicks()
	colW.Set(760)
	tt.Frame()
	tt.Frame()
	wideCount := countTicks()
	if wideCount <= narrowCount || pending(tt) {
		t.Fatalf("disabled line chart did not adapt ticks to container width: narrow=%d wide=%d pending=%v", narrowCount, wideCount, pending(tt))
	}
}

func TestLineChartRemovalDuringInspection(t *testing.T) {
	var state chart.LineChartState
	if err := state.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	var events []string
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&state, chart.LineChartOptions{HideLegend: true, OnInspect: func(id string) {
			events = append(events, id)
			if id != "" {
				if err := state.Replace(chart.LineChartSnapshot{}); err != nil {
					t.Fatal(err)
				}
				if got := state.InspectedID(); got != "" {
					t.Fatalf("inspected ID immediately after replacement = %q, want empty", got)
				}
			}
		}})
	}, 640, 450)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if state.InspectedID() != "" || len(events) != 1 || events[0] != "a" {
		t.Fatalf("inspected=%q events=%q", state.InspectedID(), events)
	}
}

func inspectionPlot(t *testing.T, reduced bool) (*ui.Tester, *chart.LineChartState, ui.Rect) {
	t.Helper()
	var s chart.LineChartState
	var snap chart.LineChartSnapshot
	for i := range 24 {
		id := fmt.Sprint(i)
		snap.Points = append(snap.Points, chart.LineChartPoint{ID: id, Label: id, X: float64(i)})
	}
	for k := range 3 {
		values := make([]float64, 24)
		for i := range values {
			values[i] = float64(20 + k*30 + i%5)
		}
		values[15] = math.NaN()
		snap.Series = append(snap.Series, chart.LineChartSeries{ID: fmt.Sprint(k), Label: fmt.Sprint(k), Values: values})
	}
	if err := s.Replace(snap); err != nil {
		t.Fatal(err)
	}
	build := func() {
		chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Inspection"), HideLegend: true, Height: 260})
	}
	newView := newPlotTester
	if reduced {
		newView = newReducedPlotTester
	}
	tt := newView(t, build, 820, 400)
	tt.Advance(time.Second)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Inspection")
	if !ok {
		t.Fatal("missing plot")
	}
	return tt, &s, plot.Bounds
}

func TestTrendReadoutSweep(t *testing.T) {
	tt, s, r := inspectionPlot(t, true)
	gap := (r.W - 8) * .028
	left := false
	for _, step := range []int{1, -1} {
		flips := 0
		if step < 0 {
			tt.PressButton(ui.Point{X: r.X + .975*r.W, Y: r.Y + r.H/2}, 0, 1)
		}
		for j := range 24 {
			i := j
			if step < 0 {
				i = 23 - j
			}
			x := r.X + r.W*(.025+.95*float32(i)/23)
			// Cross the midpoint by just two pixels on the forward pass.
			pointerX := x
			if step > 0 && (i == 11 || i == 12) {
				pointerX = r.X + r.W/2 + float32(2*i-23)
			}
			tt.MoveTo(ui.Point{X: pointerX, Y: r.Y + r.H/2})
			panel, ok := tt.AccessByRole(ui.RoleScroll, "")
			b := panel.Bounds
			if !ok || s.InspectedID() != fmt.Sprint(i) || math.Abs(float64(b.Y-r.Y-4)) > 1 {
				t.Fatalf("point %d selected %q panel %v in %v", i, s.InspectedID(), b, r)
			}
			if left != (b.X < x) {
				left = !left
				flips++
			}
			d := b.X - x
			if left {
				d = x - b.X - b.W
			}
			if math.Abs(float64(d-gap)) > 1 || flips > 1 || step > 0 && i <= 12 && left || pending(tt) {
				t.Fatalf("point %d step %d gap %v want %v flips %d panel %v pending %v", i, step, d, gap, flips, b, pending(tt))
			}
		}
	}
	tt.ReleaseButton(ui.Point{X: r.X + .025*r.W, Y: r.Y + r.H/2}, 0)
}

func TestTrendReadoutKeyboardRetarget(t *testing.T) {
	tt, s, r := inspectionPlot(t, false)
	x := func(i int) float32 { return r.X + r.W*(.025+.95*float32(i)/23) }
	gap := (r.W - 8) * .028
	read := func(i int) ui.Rect {
		t.Helper()
		panel, ok := tt.AccessByRole(ui.RoleScroll, "")
		if !ok || s.InspectedID() != fmt.Sprint(i) {
			t.Fatalf("want %d got %q panel %v", i, s.InspectedID(), panel.Bounds)
		}
		return panel.Bounds
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if b := read(0); math.Abs(float64(b.X-x(0)-gap)) > 1 || pending(tt) {
		t.Fatalf("initial placement %v pending %v", b, pending(tt))
	}
	tt.Key(0, ui.KeyRight)
	first := read(1)
	tt.Advance(16 * time.Millisecond)
	mid := read(1)
	if first.X < x(1)+9 || mid.X <= first.X || mid.X >= x(1)+gap || mid.Y != first.Y {
		t.Fatalf("first %v mid %v target %v", first, mid, x(1)+gap)
	}
	tt.Key(0, ui.KeyRight)
	if b := read(2); b.X < x(2)+9 {
		t.Fatalf("retarget covered the inspected point: %v", b)
	}
	tt.Advance(theme.DurationPress)
	if b := read(2); math.Abs(float64(b.X-x(2)-gap)) > 1 || pending(tt) {
		t.Fatalf("retarget did not settle: %v pending %v", b, pending(tt))
	}
	s.Inspect("17")
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if b := read(18); math.Abs(float64(x(18)-b.X-b.W-gap)) > 1 || pending(tt) {
		t.Fatalf("side switch did not snap: %v", b)
	}
	tt.Key(0, ui.KeyLeft)
	if b := read(17); b.X+b.W > x(17)-9 {
		t.Fatalf("flipped back at the boundary: %v", b)
	}
	tt.Key(0, ui.KeyEscape)
	if pending(tt) {
		t.Fatal("hidden readout still animating")
	}
	s.Inspect("17")
	tt.Frame()
	if b := read(17); math.Abs(float64(b.X-x(17)-gap)) > 1 {
		t.Fatalf("reopened on the wrong side: %v", b)
	}
}

func TestTrendReadoutResume(t *testing.T) {
	for _, mode := range []string{"offscreen", "disabled ancestor"} {
		t.Run(mode, func(t *testing.T) {
			offscreen := mode == "offscreen"
			var s chart.LineChartState
			if err := s.Replace(lineData()); err != nil {
				t.Fatal(err)
			}
			scroll := ui.NewScrollState()
			disabled := ui.NewSignal(false)
			tt := newPlotTester(t, func() {
				ui.ScrollView().Style(style.Size(style.Fill, 260)).Scrollbars(false).TrackScroll(scroll).Children(func() {
					if offscreen {
						ui.Box().Style(style.Height(260))
					}
					ui.Column().Style(style.Width(style.Fill)).Disabled(disabled).Children(func() {
						chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true, Height: 180})
					})
				})
			}, 820, 300)
			tt.Advance(time.Second)
			plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
			if !ok || plot.Offscreen != offscreen {
				t.Fatalf("initial plot %+v", plot)
			}
			if offscreen {
				scroll.ScrollTo(0, scroll.MaxY())
			} else {
				disabled.Set(true)
				tt.Frame()
				tt.Frame()
				disabled.Set(false)
			}
			tt.Frame()
			tt.Frame()
			s.Inspect("a")
			tt.Frame()
			s.Inspect("b")
			tt.Frame()
			first, ok := tt.Find("Output")
			tt.Advance(theme.DurationPress / 3)
			mid, _ := tt.Find("Output")
			tt.Advance(theme.DurationPress)
			last, _ := tt.Find("Output")
			if !ok || first.X >= mid.X || mid.X >= last.X || pending(tt) {
				t.Fatalf("resumed positions %v -> %v -> %v", first, mid, last)
			}
		})
	}
}

func TestTrendReadoutMissingReindex(t *testing.T) {
	var s chart.LineChartState
	data := lineData()
	data.Series[0].Values = []float64{math.NaN(), math.NaN(), math.NaN()}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	tt := newPlotTester(t, func() { chart.LineChart(&s, chart.LineChartOptions{HideLegend: true}) }, 820, 400)
	tt.Advance(time.Second)
	data.Points = append([]chart.LineChartPoint{{ID: "first", X: -5}}, data.Points...)
	data.Series[0].Values = append(data.Series[0].Values, math.NaN())
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleScroll, ""); !ok || s.InspectedID() != "b" || pending(tt) {
		t.Fatalf("reindexed selection %q visible %v pending %v", s.InspectedID(), ok, pending(tt))
	}
}

func TestTrendReadoutNoAvailableWidth(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{Label: prop.Str("Trend"), HideLegend: true})
	}, 600, 400)
	// Leave four pixels after accounting for the measured axis and padding.
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok || plot.Bounds.W <= 8 {
		t.Fatalf("missing initial plot: %v", plot.Bounds)
	}
	tt.Resize(600-plot.Bounds.W+4, 400)
	tt.Frame()
	plot, ok = tt.AccessByRole(ui.RoleGroup, "Trend")
	if !ok || plot.Bounds.W <= 0 || plot.Bounds.W > 8 {
		t.Fatalf("expected narrow plot, got %v", plot.Bounds)
	}
	if panel, visible := tt.AccessByRole(ui.RoleScroll, ""); visible {
		t.Fatalf("empty space mounted panel %v", panel.Bounds)
	}
}
