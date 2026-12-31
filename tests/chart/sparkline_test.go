package chart_test

import (
	"fmt"
	"image/color"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sparklineSample() chart.SparklineSnapshot {
	return chart.SparklineSnapshot{
		Points: []chart.SparklinePoint{
			{ID: "p0", Label: "10:00", Value: 0},
			{ID: "p1", Label: "10:05", Value: math.NaN()},
			{ID: "p2", Label: "10:10", Value: 36},
			{ID: "p3", Label: "10:15", Value: 54},
		},
	}
}

func TestSparklineSnapshotsAreDetachedAndAtomic(t *testing.T) {
	var s chart.SparklineState
	src := sparklineSample()
	if err := s.Replace(src); err != nil {
		t.Fatal(err)
	}
	if !s.Inspect("p2") || s.InspectedID() != "p2" {
		t.Fatal("Inspect failed to select original sample")
	}
	if s.Inspect("nonexistent") || s.InspectedID() != "p2" {
		t.Fatal("unknown Inspect clobbered existing selection")
	}

	// Mutate caller slice in place; retained state must stay isolated.
	src.Points[2].ID = "corrupted"
	src.Points[3].Value = 9999
	if s.InspectedID() != "p2" {
		t.Fatal("SparklineState aliased caller slice")
	}

	invalid := []chart.SparklineSnapshot{
		{Points: []chart.SparklinePoint{{ID: "", Value: 1}}},
		{Points: []chart.SparklinePoint{{ID: "dup", Value: 1}, {ID: "dup", Value: 2}}},
		{Points: []chart.SparklinePoint{{ID: "inf", Value: math.Inf(1)}}},
		{Points: []chart.SparklinePoint{{ID: "ninf", Value: math.Inf(-1)}}},
		{Points: []chart.SparklinePoint{{ID: "huge", Value: math.MaxFloat64 / 2}}},
	}
	for i, bad := range invalid {
		if err := s.Replace(bad); err == nil || s.InspectedID() != "p2" {
			t.Fatalf("invalid snapshot %d was accepted or altered state", i)
		}
	}

	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		chart.Sparkline(&s, chart.SparklineOptions{
			Label:     prop.Str("Throughput"),
			Unit:      prop.Str("tok/s"),
			ShowValue: true,
		})
	}, 320, 120)
	if !tt.HasText("36 tok/s") || tt.HasText("9999 tok/s") {
		t.Fatalf("unexpected readout texts: %v", tt.Texts())
	}

	// Sliding window keeps inspected sample by ID rather than index.
	slid := chart.SparklineSnapshot{
		Points: []chart.SparklinePoint{
			{ID: "p2", Label: "10:10", Value: 36},
			{ID: "p3", Label: "10:15", Value: 54},
			{ID: "p4", Label: "10:20", Value: 61},
		},
	}
	if err := s.Replace(slid); err != nil || s.InspectedID() != "p2" {
		t.Fatalf("sliding update lost selection by ID: err=%v selected=%q", err, s.InspectedID())
	}

	if err := s.Replace(chart.SparklineSnapshot{}); err != nil || s.InspectedID() != "" {
		t.Fatal("empty snapshot did not clear state")
	}
	emptyTT := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		chart.Sparkline(&s, chart.SparklineOptions{
			Label:  prop.Str("Throughput"),
			Change: prop.Str("+18.4%"),
			Unit:   prop.Str("tok/s"),
		})
	}, 280, 120)
	if !emptyTT.HasText("—") || emptyTT.HasText("+18.4%") || (!emptyTT.HasText("暂无样本") && !emptyTT.HasText("No samples")) {
		t.Fatalf("empty sparkline leaked stale delta or missed empty state: %v", emptyTT.Texts())
	}
}

func TestSparklineDataBoundariesAndSinglePointNoFakeTrend(t *testing.T) {
	cases := []struct {
		name   string
		points []chart.SparklinePoint
		opts   chart.SparklineOptions
		w, h   int
	}{
		{name: "empty-line", points: nil, opts: chart.SparklineOptions{Label: prop.Str("Empty"), ShowValue: true}, w: 240, h: 90},
		{name: "empty-bar", points: nil, opts: chart.SparklineOptions{Kind: chart.SparklineBar, Inline: true}, w: 120, h: 32},
		{name: "all-missing", points: []chart.SparklinePoint{{ID: "a", Value: math.NaN()}, {ID: "b", Value: math.NaN()}}, opts: chart.SparklineOptions{Label: prop.Str("Missing"), ShowValue: true}, w: 240, h: 90},
		{name: "constant-zero", points: []chart.SparklinePoint{{ID: "a", Value: 0}, {ID: "b", Value: 0}, {ID: "c", Value: 0}}, opts: chart.SparklineOptions{Area: true, IncludeZero: true}, w: 200, h: 60},
		{name: "constant-nonzero", points: []chart.SparklinePoint{{ID: "a", Value: 42}, {ID: "b", Value: 42}}, opts: chart.SparklineOptions{Area: true}, w: 200, h: 60},
		{name: "negative-diverging-line", points: []chart.SparklinePoint{{ID: "a", Value: -18}, {ID: "b", Value: 0}, {ID: "c", Value: 24}}, opts: chart.SparklineOptions{Area: true}, w: 200, h: 60},
		{name: "negative-diverging-bar", points: []chart.SparklinePoint{{ID: "a", Value: -12}, {ID: "b", Value: 0}, {ID: "c", Value: math.NaN()}, {ID: "d", Value: 19}}, opts: chart.SparklineOptions{Kind: chart.SparklineBar}, w: 200, h: 60},
		{name: "tiny-4x4", points: sparklineSample().Points, opts: chart.SparklineOptions{Inline: true, Width: 4, Height: 4, Area: true}, w: 16, h: 16},
		{name: "tiny-1x1", points: sparklineSample().Points, opts: chart.SparklineOptions{Kind: chart.SparklineBar, Inline: true, Width: 1, Height: 1}, w: 8, h: 8},
		{name: "invalid-range", points: sparklineSample().Points, opts: chart.SparklineOptions{Range: staticRange(&chart.LineChartRange{Min: 50, Max: 10})}, w: 240, h: 80},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var s chart.SparklineState
			if err := s.Replace(chart.SparklineSnapshot{Points: tc.points}); err != nil {
				t.Fatal(err)
			}
			opts := tc.opts
			tt := newReducedPlotTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(true))
				chart.Sparkline(&s, opts)
			}, float32(tc.w), float32(tc.h))
			_ = tt.Image()
			if pending(tt) {
				t.Fatal("settled boundary case left pending animation frame")
			}
		})
	}

	// Verify single-sample sparkline renders one centered mark without a fake horizontal line.
	var single chart.SparklineState
	if err := single.Replace(chart.SparklineSnapshot{
		Points: []chart.SparklinePoint{{ID: "only", Label: "10:00", Value: 48}},
	}); err != nil {
		t.Fatal(err)
	}
	accent := style.Hex("#3b82f6")
	bg := style.Hex("#111318")
	tt := newReducedPlotTester(t, func() {
		th := theme.Theme(true)
		th.Background = bg
		ui.Current().SetTheme(th)
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(bg)).Children(func() {
			chart.Sparkline(&single, chart.SparklineOptions{
				Inline: true,
				Static: true,
				Width:  200,
				Height: 40,
				Color:  staticColor(accent),
			})
		})
	}, 200, 40)
	img := tt.Image()
	centerInk, edgeInk := 0, 0
	for y := 0; y < 40; y++ {
		for x := 92; x <= 108; x++ {
			if colorDiff(img.RGBAAt(x, y), bg) > 40 {
				centerInk++
			}
		}
		for _, x := range []int{20, 40, 160, 180} {
			if colorDiff(img.RGBAAt(x, y), bg) > 40 {
				edgeInk++
			}
		}
	}
	if centerInk == 0 || edgeInk != 0 {
		t.Fatalf("single-point series drew fake trend or missed center mark: centerInk=%d edgeInk=%d", centerInk, edgeInk)
	}
}

func colorDiff(c color.RGBA, target style.Color) int {
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	return abs(int(c.R)-int(target.R)) + abs(int(c.G)-int(target.G)) + abs(int(c.B)-int(target.B))
}

func TestSparklinePointerTouchKeyboardBlurAndActivation(t *testing.T) {
	var s chart.SparklineState
	if err := s.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	var inspected, activated []string
	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Gap(12)).Children(func() {
			chart.Sparkline(&s, chart.SparklineOptions{
				Label:       prop.Str("Generation speed"),
				Change:      prop.Str("+12%"),
				Unit:        prop.Str("tok/s"),
				Area:        true,
				Tone:        staticTone(chart.SparklineSuccess),
				FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
				OnInspect:   func(id string) { inspected = append(inspected, id) },
				OnActivate:  func(id string) { activated = append(activated, id) },
			})
			ui.Button("Next control")
		})
	}, 360, 200)

	if !tt.HasText("54 tok/s") || !tt.HasText("+12%") {
		t.Fatalf("resting headline missing: %v", tt.Texts())
	}

	plot, ok := tt.AccessByRole(ui.RoleGroup, "Generation speed")
	if !ok {
		t.Fatal("interactive sparkline plot missing RoleGroup")
	}
	r := plot.Bounds

	// Hover near left edge -> inspects p0 (true zero, never missing) synchronously.
	tt.MoveTo(ui.Point{X: r.X + 4, Y: r.Y + r.H/2})
	if s.InspectedID() != "p0" || !tt.HasText("0 tok/s") || !tt.HasText("10:00") || len(activated) != 0 {
		t.Fatalf("hover p0 failed: id=%q texts=%v", s.InspectedID(), tt.Texts())
	}

	// Hover second slot -> inspects p1 (missing NaN, never zero).
	tt.MoveTo(ui.Point{X: r.X + r.W*0.36, Y: r.Y + r.H/2})
	if s.InspectedID() != "p1" || (!tt.HasText("缺测") && !tt.HasText("Missing")) || !tt.HasText("10:05") {
		t.Fatalf("hover missing sample p1 failed: id=%q texts=%v", s.InspectedID(), tt.Texts())
	}

	// Mouse leave returns to current value and clears inspection.
	tt.MoveTo(ui.Point{X: 4, Y: 4})
	if s.InspectedID() != "" || !tt.HasText("54 tok/s") || !tt.HasText("+12%") {
		t.Fatalf("mouse leave did not restore resting headline: id=%q texts=%v", s.InspectedID(), tt.Texts())
	}

	// Keyboard focus, navigation, activation, Escape, and blur.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if s.InspectedID() != "p3" {
		t.Fatalf("Left from rest expected latest p3, got %q", s.InspectedID())
	}
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "p0" {
		t.Fatalf("Home expected p0, got %q", s.InspectedID())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if s.InspectedID() != "p2" || !tt.HasText("36 tok/s") {
		t.Fatalf("Right navigation expected p2, got %q (%v)", s.InspectedID(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 1 || activated[0] != "p2" {
		t.Fatalf("Enter activation mismatch: %v", activated)
	}
	tt.Key(0, ui.KeyEscape)
	if s.InspectedID() != "" || !tt.HasText("54 tok/s") {
		t.Fatalf("Escape did not clear inspection: %q", s.InspectedID())
	}

	// Blur (Tab to next control) clears keyboard inspection back to current value.
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "p0" {
		t.Fatal("Home before blur failed")
	}
	tt.Key(0, ui.KeyTab)
	if s.InspectedID() != "" || !tt.HasText("54 tok/s") {
		t.Fatalf("blur did not restore resting headline: id=%q texts=%v", s.InspectedID(), tt.Texts())
	}

	// Touch press/drag scrubs; CancelPress (scroll takeover) clears without activating.
	tt.UsePointer(ui.PointerTouch, 0.5)
	tt.Press(ui.Point{X: r.X + r.W*0.68, Y: r.Y + r.H/2}, 0)
	if s.InspectedID() != "p2" {
		t.Fatalf("touch press expected p2, got %q", s.InspectedID())
	}
	tt.CancelPress()
	if s.InspectedID() != "" || len(activated) != 1 {
		t.Fatalf("touch CancelPress did not clear cleanly: id=%q activated=%v", s.InspectedID(), activated)
	}

	// Clean touch tap fires OnActivate and returns readout to resting current value.
	tt.Press(ui.Point{X: r.X + r.W*0.95, Y: r.Y + r.H/2}, 0)
	tt.Release(ui.Point{X: r.X + r.W*0.95, Y: r.Y + r.H/2})
	if s.InspectedID() != "" || len(activated) != 2 || activated[1] != "p3" {
		t.Fatalf("touch tap activation mismatch: selected=%q activated=%v", s.InspectedID(), activated)
	}
	if len(inspected) == 0 {
		t.Fatal("OnInspect was never invoked")
	}
}

func TestSparklineVerticalScrollAndDenseStaticTableCost(t *testing.T) {
	const rowCount = 24
	var states [rowCount]chart.SparklineState
	for i := range rowCount {
		_ = states[i].Replace(sparklineSample())
	}

	// 1a. Pure Static sparkline rows ignore pointer scrubbing and start zero hover animations.
	pureStaticTester := newPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(4), style.Padding(8)).Children(func() {
			for i := range 12 {

				chart.Sparkline(&states[i], chart.SparklineOptions{
					Label:     prop.Str(fmt.Sprintf("Static %02d", i)),
					Inline:    true,
					Static:    true,
					ShowValue: true,
					Unit:      prop.Str("ms"),
				})
			}
		})
	}, 360, 360)
	pureStaticTester.Advance(time.Second)
	pureStaticTester.MoveTo(ui.Point{X: 30, Y: 20})
	pureStaticTester.MoveTo(ui.Point{X: 60, Y: 56})
	pureStaticTester.MoveTo(ui.Point{X: 90, Y: 92})
	for i := range 12 {
		if states[i].InspectedID() != "" {
			t.Fatalf("Static sparkline %d accepted hover inspection: %q", i, states[i].InspectedID())
		}
	}
	if pending(pureStaticTester) {
		t.Fatal("hovering Static sparklines requested animation frames")
	}

	// 1b. Tab skips all Static sparklines and lands directly on the next real control.
	tabTester := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(4), style.Padding(8)).Children(func() {
			for i := range 8 {

				chart.Sparkline(&states[i], chart.SparklineOptions{
					Label:     prop.Str(fmt.Sprintf("Static %02d", i)),
					Inline:    true,
					Static:    true,
					ShowValue: true,
					Unit:      prop.Str("ms"),
				})
			}
			ui.Button("Footer action")
		})
	}, 360, 320)
	tabTester.Key(0, ui.KeyTab)
	if !tabTester.Focused("Footer action") {
		t.Fatal("Static sparklines created unwanted Tab focus stops")
	}

	// 2. Inside a scrollable container, both interactive and static sparklines pass vertical wheel scroll through cleanly.
	scroll := ui.NewScrollState()
	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.ScrollView().TrackScroll(scroll).Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(6), style.Padding(8)).Children(func() {
			for i := range rowCount {

				ui.Row().Style(style.Width(style.Fill), style.Height(32), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
					ui.Textf("Metric %02d", i)
					chart.Sparkline(&states[i], chart.SparklineOptions{
						Label:     prop.Str(fmt.Sprintf("Row %02d", i)),
						Inline:    true,
						Static:    i%2 == 0,
						ShowValue: true,
						Unit:      prop.Str("ms"),
					})
				})
			}
		})
	}, 360, 220)

	scroll.ScrollTo(0, 0)
	tt.Frame()
	tt.Scroll(ui.Point{X: 280, Y: 80}, 0, 120)
	if scroll.Y() <= 0 {
		t.Fatalf("sparkline hijacked vertical touchpad scroll: scroll.Y()=%v", scroll.Y())
	}
	prevY := scroll.Y()
	tt.Wheel(ui.Point{X: 280, Y: 110}, 0, 120, false, 0)
	tt.Advance(300 * time.Millisecond)
	if scroll.Y() <= prevY {
		t.Fatalf("sparkline hijacked vertical wheel scroll: prev=%v cur=%v", prevY, scroll.Y())
	}
}

func TestSparklineRapidUpdatesMotionContinuityAndIdle(t *testing.T) {
	var s chart.SparklineState
	makeSnap := func(v float64) chart.SparklineSnapshot {
		return chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "a", Label: "t0", Value: 10},
				{ID: "b", Label: "t1", Value: v},
				{ID: "c", Label: "t2", Value: 90},
			},
		}
	}
	if err := s.Replace(makeSnap(20)); err != nil {
		t.Fatal(err)
	}

	builds := 0
	reduced := ui.NewSignal(false)
	bg := style.Hex("#101216")
	ink := style.Hex("#22c55e")
	tt := newPlotTester(t, func() {
		builds++
		th := theme.Theme(true)
		th.Background = bg
		ui.Current().SetTheme(th)
		theme.WithReducedMotion(reduced, func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(bg)).Children(func() {
				chart.Sparkline(&s, chart.SparklineOptions{
					Inline: true,
					Static: true,
					Width:  200,
					Height: 80,
					Color:  staticColor(ink),
					Range:  staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
				})
			})
		})
	}, 200, 80)

	// Settle initial entrance completely.
	tt.Advance(time.Second)
	if pending(tt) {
		t.Fatal("sparkline failed to settle after entrance")
	}
	beforeIdle := builds
	tt.Advance(2 * time.Second)
	if builds != beforeIdle || pending(tt) {
		t.Fatal("idle sparkline kept rebuilding or requesting frames")
	}

	centerY := func() float64 {
		img := tt.Image()
		sum, count := 0, 0
		for y := 0; y < 80; y++ {
			if colorDiff(img.RGBAAt(100, y), bg) > 50 {
				sum += y
				count++
			}
		}
		if count == 0 {
			t.Fatal("expected curve ink at midpoint x=100")
		}
		return float64(sum) / float64(count)
	}

	yStart := centerY() // near v=20 (lower part of plot, larger pixel Y)

	// Trigger update to v=80, advance part-way (80ms), then retarget rapidly to v=30.
	if err := s.Replace(makeSnap(80)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	yMid := centerY()
	if !(yMid < yStart-4) {
		t.Fatalf("expected curve to move upward mid-transition: start=%v mid=%v", yStart, yMid)
	}

	// Retarget mid-flight: immediate frame after Replace must continue from yMid without snapping.
	if err := s.Replace(makeSnap(30)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	yRetarget := centerY()
	if math.Abs(yRetarget-yMid) > 2.5 {
		t.Fatalf("rapid mid-flight update snapped instead of continuing smoothly: mid=%v after=%v", yMid, yRetarget)
	}

	// Settle, then switch to an entirely new window with distinct point IDs and length.
	tt.Advance(time.Second)
	ySettled := centerY()
	if err := s.Replace(chart.SparklineSnapshot{
		Points: []chart.SparklinePoint{
			{ID: "w1", Label: "d0", Value: 90},
			{ID: "w2", Label: "d1", Value: 88},
			{ID: "w3", Label: "d2", Value: 92},
			{ID: "w4", Label: "d3", Value: 86},
			{ID: "w5", Label: "d4", Value: 90},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if math.Abs(centerY()-ySettled) > 2.5 {
		t.Fatalf("window replacement with new IDs snapped on frame 0 instead of morphing from old silhouette: before=%v frame0=%v", ySettled, centerY())
	}
	tt.Advance(90 * time.Millisecond)
	yWindowMid := centerY()
	if !(yWindowMid < ySettled-4) {
		t.Fatalf("window replacement did not morph upward mid-flight: before=%v mid=%v", ySettled, yWindowMid)
	}

	// ReduceMotion settles immediately without lingering frames.
	reduced.Set(true)
	tt.Frame()
	if pending(tt) {
		t.Fatal("ReduceMotion left pending animation frame")
	}
}

func TestSparklineBareSiblingIdentityAndNilStateIsolation(t *testing.T) {
	var states [2]chart.SparklineState
	for i := range states {
		if err := states[i].Replace(chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "a", Label: "t0", Value: float64(10 * (i + 1))},
				{ID: "b", Label: "t1", Value: float64(25 * (i + 1))},
			},
		}); err != nil {
			t.Fatal(err)
		}
	}

	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(6)).Children(func() {
			// Two bare inline static sparklines under one parent.
			for i := range states {

				chart.Sparkline(&states[i], chart.SparklineOptions{
					Inline: true,
					Static: true,
				})
			}
			// Two bare interactive block sparklines (no header) under the same parent.
			for i := range states {

				chart.Sparkline(&states[i], chart.SparklineOptions{
					Width:  160,
					Height: 32,
				})
			}
			// Two nil-state sparklines under the same parent.
			for range 2 {

				chart.Sparkline(nil, chart.SparklineOptions{
					Inline: true,
				})
			}
		})
	}, 240, 220)

	// Hovering the first interactive bare block must not select the second state.
	tt.MoveTo(ui.Point{X: 20, Y: 74})
	if states[0].InspectedID() == "" || states[1].InspectedID() != "" {
		t.Fatalf("bare sibling sparklines shared state: s0=%q s1=%q", states[0].InspectedID(), states[1].InspectedID())
	}
}

func TestSparklineModeSwitchClearsInspectionAndMatchesAccessibility(t *testing.T) {
	var s chart.SparklineState
	if err := s.Replace(chart.SparklineSnapshot{
		Points: []chart.SparklinePoint{
			{ID: "a", Label: "old", Value: 10},
			{ID: "b", Label: "latest", Value: 20},
		},
	}); err != nil {
		t.Fatal(err)
	}

	staticMode := ui.NewSignal(false)
	disabledMode := ui.NewSignal(false)
	var events []string
	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.DynamicOn(staticMode.Get, func(static bool) {
			chart.Sparkline(&s, chart.SparklineOptions{
				Label:     prop.Str("metric"),
				Static:    static,
				ShowValue: true,
				OnInspect: func(id string) { events = append(events, id) },
			}).Disabled(disabledMode.Get)
		})
	}, 300, 100)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "a" || !tt.HasText("old") {
		t.Fatalf("expected historical point a inspected: id=%q texts=%v", s.InspectedID(), tt.Texts())
	}

	// Switching to Static clears active inspection and aligns visual text with RoleImage summary.
	staticMode.Set(true)
	tt.Frame()
	imgNode, ok := tt.AccessByRole(ui.RoleImage, "metric: 20")
	if !ok || s.InspectedID() != "" || tt.HasText("old") || !tt.HasText("20") {
		t.Fatalf("Static switch left stale inspection: ok=%t name=%q selected=%q texts=%v", ok, imgNode.Name, s.InspectedID(), tt.Texts())
	}
	if len(events) == 0 || events[len(events)-1] != "" {
		t.Fatalf("Static switch did not report cleared inspection via OnInspect: %v", events)
	}

	// Returning to interactive mode works cleanly, and switching Disabled also clears inspection.
	staticMode.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if s.InspectedID() != "a" {
		t.Fatalf("failed to re-inspect after leaving Static: %q", s.InspectedID())
	}

	disabledMode.Set(true)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleImage, "metric: 20"); !ok || s.InspectedID() != "" || tt.HasText("old") {
		t.Fatalf("Disabled switch left stale inspection: selected=%q texts=%v", s.InspectedID(), tt.Texts())
	}
	if events[len(events)-1] != "" {
		t.Fatalf("Disabled switch did not report cleared inspection: %v", events)
	}
}

func TestSparklineHeaderAccessibilityOrderMatchesVisualOrder(t *testing.T) {
	var s chart.SparklineState
	if err := s.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		chart.Sparkline(&s, chart.SparklineOptions{
			Label:     prop.Str("Throughput"),
			Unit:      prop.Str("tok/s"),
			ShowValue: true,
		})
	}, 300, 110)

	first, okFirst := tt.AccessNamed("Throughput")
	plot, okPlot := tt.AccessByRole(ui.RoleGroup, "Throughput")
	if !okFirst || !okPlot {
		t.Fatalf("missing accessibility nodes: first=%t plot=%t", okFirst, okPlot)
	}
	if first.Role == ui.RoleGroup || !(first.Bounds.Y < plot.Bounds.Y) {
		t.Fatalf("accessibility tree visited plot before visual header: first=%+v plot=%+v", first, plot)
	}
	texts := tt.Texts()
	if len(texts) < 2 || texts[0] != "Throughput" || texts[1] != "54 tok/s" {
		t.Fatalf("expected header texts first in tree order, got %v", texts)
	}

	// Pointer scrub still updates the header on the exact same frame.
	tt.MoveTo(ui.Point{X: plot.Bounds.X + 4, Y: plot.Bounds.Y + plot.Bounds.H/2})
	if !tt.HasText("0 tok/s") || !tt.HasText("10:00") {
		t.Fatalf("header failed same-frame update during hover: %v", tt.Texts())
	}
}

func TestSparklineDivergingBarCrossZeroAndBaselineMotion(t *testing.T) {
	var s chart.SparklineState
	snap := func(v float64) chart.SparklineSnapshot {
		return chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "a", Value: v}}}
	}
	if err := s.Replace(snap(-50)); err != nil {
		t.Fatal(err)
	}
	bg := style.Hex("#101216")
	posInk := style.Hex("#00ff00")
	negInk := style.Hex("#ff3355")
	tt := newPlotTester(t, func() {
		th := theme.Theme(true)
		th.Background = bg
		ui.Current().SetTheme(th)
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(bg)).Children(func() {
			chart.Sparkline(&s, chart.SparklineOptions{
				Inline:        true,
				Static:        true,
				Kind:          chart.SparklineBar,
				Width:         100,
				Height:        100,
				Range:         staticRange(&chart.LineChartRange{Min: -100, Max: 100}),
				Color:         staticColor(posInk),
				NegativeColor: negInk,
			})
		})
	}, 100, 100)

	countRegions := func() (above, below int) {
		im := tt.Image()
		for y := range 100 {
			for x := range 100 {
				p := im.RGBAAt(x, y)
				isBar := (p.G > 180 && p.R < 60) || (p.R > 180 && p.G < 90)
				if !isBar {
					continue
				}
				if y < 49 {
					above++
				} else if y > 51 {
					below++
				}
			}
		}
		return
	}

	tt.Advance(time.Second)
	aboveBefore, belowBefore := countRegions()
	if aboveBefore != 0 || belowBefore == 0 {
		t.Fatalf("expected settled negative bar strictly below zero: above=%d below=%d", aboveBefore, belowBefore)
	}

	// Updating -50 -> +50 must NOT flip above zero on frame 0.
	if err := s.Replace(snap(50)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	aboveF0, belowF0 := countRegions()
	if aboveF0 != 0 || belowF0 != belowBefore {
		t.Fatalf("cross-zero bar flipped on frame 0: before=(%d,%d) frame0=(%d,%d)", aboveBefore, belowBefore, aboveF0, belowF0)
	}

	tt.Advance(time.Second)
	aboveEnd, belowEnd := countRegions()
	if aboveEnd == 0 || belowEnd != 0 {
		t.Fatalf("expected settled positive bar strictly above zero: above=%d below=%d", aboveEnd, belowEnd)
	}
}

func TestSparklineDisjointWindowMorphPreservesSilhouetteAndGaps(t *testing.T) {
	bg := style.Hex("#101216")
	ink := style.Hex("#00ff00")

	t.Run("three-to-two-peak-and-single-point", func(t *testing.T) {
		var s chart.SparklineState
		if err := s.Replace(chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "a", Value: 0},
				{ID: "b", Value: 100},
				{ID: "c", Value: 0},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt := newPlotTester(t, func() {
			th := theme.Theme(true)
			th.Background = bg
			ui.Current().SetTheme(th)
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(bg)).Children(func() {
				chart.Sparkline(&s, chart.SparklineOptions{
					Inline: true,
					Static: true,
					Width:  200,
					Height: 80,
					Range:  staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
					Color:  staticColor(ink),
				})
			})
		}, 200, 80)

		peakInk := func() int {
			im := tt.Image()
			n := 0
			for y := range 40 {
				for x := 80; x < 120; x++ {
					p := im.RGBAAt(x, y)
					if p.G > 200 && p.R < 50 && p.B < 50 {
						n++
					}
				}
			}
			return n
		}

		tt.Advance(time.Second)
		before := peakInk()
		if before < 30 {
			t.Fatalf("expected strong peak ink before morph, got %d", before)
		}

		// Replace 3-point arch with 2-point flat line using distinct IDs.
		if err := s.Replace(chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "x", Value: 10},
				{ID: "y", Value: 10},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		f0 := peakInk()
		if f0 < before-6 {
			t.Fatalf("3->2 new-window morph lost peak on frame 0: before=%d frame0=%d", before, f0)
		}
		tt.Advance(time.Second)
		if after := peakInk(); after != 0 {
			t.Fatalf("settled low flat line still had top peak ink: %d", after)
		}

		// Restore 3-point arch, settle, then morph 3-point -> 1-point.
		_ = s.Replace(chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{{ID: "p0", Value: 0}, {ID: "p1", Value: 100}, {ID: "p2", Value: 0}},
		})
		tt.Frame()
		tt.Advance(time.Second)
		beforeSingle := peakInk()
		_ = s.Replace(chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{{ID: "only", Value: 50}},
		})
		tt.Frame()
		if f0Single := peakInk(); f0Single < beforeSingle-6 {
			t.Fatalf("3->1 morph lost curve silhouette on frame 0: before=%d frame0=%d", beforeSingle, f0Single)
		}
		tt.Advance(time.Second)
		if pending(tt) {
			t.Fatal("3->1 morph left pending frame after settling")
		}
	})

	t.Run("step-and-missing-gap-preservation", func(t *testing.T) {
		var s chart.SparklineState
		curveMode := chart.SparklineStep
		_ = s.Replace(chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "s0", Value: 0},
				{ID: "s1", Value: 100},
			},
		})
		tt := newPlotTester(t, func() {
			th := theme.Theme(true)
			th.Background = bg
			ui.Current().SetTheme(th)
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(bg)).Children(func() {
				chart.Sparkline(&s, chart.SparklineOptions{
					Inline: true,
					Static: true,
					Curve:  curveMode,
					Width:  200,
					Height: 80,
					Range:  staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
					Color:  staticColor(ink),
				})
			})
		}, 200, 80)

		boxInk := func(x0, x1, y0, y1 int) int {
			im := tt.Image()
			n := 0
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					p := im.RGBAAt(x, y)
					if p.G > 180 && p.R < 50 {
						n++
					}
				}
			}
			return n
		}

		tt.Advance(time.Second)
		// CurveStepAfter holds y=0 (bottom) across almost the entire width before stepping at x=1.
		if topMid := boxInk(70, 130, 0, 35); topMid != 0 {
			t.Fatalf("step curve unexpectedly drew ink in upper middle: %d", topMid)
		}
		_ = s.Replace(chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{{ID: "u0", Value: 90}, {ID: "u1", Value: 90}, {ID: "u2", Value: 90}},
		})
		tt.Frame()
		if topMidF0 := boxInk(70, 130, 0, 35); topMidF0 != 0 {
			t.Fatalf("step morph jumped to upper middle on frame 0: %d", topMidF0)
		}
		tt.Advance(time.Second)

		// Missing NaN gap must NOT be bridged on frame 0 when recovering to a full series.
		curveMode = chart.SparklineSmooth
		_ = s.Replace(chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "g0", Value: 90},
				{ID: "g1", Value: math.NaN()},
				{ID: "g2", Value: 90},
			},
		})
		tt.Frame()
		tt.Advance(time.Second)
		if gapBefore := boxInk(80, 120, 0, 40); gapBefore != 0 {
			t.Fatalf("expected open NaN gap before recovery, got ink=%d", gapBefore)
		}
		_ = s.Replace(chart.SparklineSnapshot{
			Points: []chart.SparklinePoint{
				{ID: "r0", Value: 90},
				{ID: "r1", Value: 90},
				{ID: "r2", Value: 90},
			},
		})
		tt.Frame()
		if gapF0 := boxInk(80, 120, 0, 40); gapF0 != 0 {
			t.Fatalf("NaN recovery bridged missing gap on frame 0: ink=%d", gapF0)
		}
		tt.Advance(time.Second)
		if gapRecovered := boxInk(80, 120, 0, 40); gapRecovered == 0 {
			t.Fatal("recovered series failed to draw continuous line after settling")
		}
	})
}

func TestSparklineWarmReplaceZeroAllocs(t *testing.T) {
	var s chart.SparklineState
	snap := sparklineSample()
	if err := s.Replace(snap); err != nil {
		t.Fatal(err)
	}
	allocs := testing.AllocsPerRun(50, func() {
		if err := s.Replace(snap); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("expected 0 allocations on warm SparklineState.Replace, got %v", allocs)
	}
}

func BenchmarkSparklineTable24(b *testing.B) {
	const n = 24
	var states [n]chart.SparklineState
	snap := sparklineSample()
	for i := range n {
		if err := states[i].Replace(snap); err != nil {
			b.Fatal(err)
		}
	}
	tt := newReducedPlotTester(b, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			for i := range n {

				chart.Sparkline(&states[i], chart.SparklineOptions{
					Inline:    true,
					Static:    true,
					ShowValue: true,
				})
			}
		})
	}, 400, 800)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func BenchmarkSparklineReplace(b *testing.B) {
	var s chart.SparklineState
	snap := sparklineSample()
	if err := s.Replace(snap); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = s.Replace(snap)
	}
}

func BenchmarkSparklineScrubRedraw(b *testing.B) {
	var s chart.SparklineState
	if err := s.Replace(sparklineSample()); err != nil {
		b.Fatal(err)
	}
	tt := newReducedPlotTester(b, func() {
		chart.Sparkline(&s, chart.SparklineOptions{
			Label:     prop.Str("Throughput"),
			Area:      true,
			ShowValue: true,
		})
	}, 320, 120)
	tt.Advance(time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		tt.MoveTo(ui.Point{X: float32(20 + (i % 240)), Y: 80})
	}
}

func TestSparklineShrinkingReleasesRemovedLabels(t *testing.T) {
	var state chart.SparklineState
	var data chart.SparklineSnapshot
	for i := range 4 {
		data.Points = append(data.Points, chart.SparklinePoint{ID: fmt.Sprint(i), Label: strings.Repeat("x", 2<<20)})
	}
	if err := state.Replace(data); err != nil {
		t.Fatal(err)
	}
	if err := state.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "kept"}}}); err != nil {
		t.Fatal(err)
	}
	heap := func() int64 {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return int64(m.HeapAlloc)
	}
	withState := heap()
	runtime.KeepAlive(&state)
	if extra := withState - heap(); extra > 1<<20 {
		t.Fatalf("shrunk snapshot retained %d bytes of removed labels", extra)
	}
}

func TestSparklineTouchHostTakeover(t *testing.T) {
	for _, id := range []string{"p0", "p1"} {
		for _, cancel := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/cancel=%t", id, cancel), func(t *testing.T) {
				var s chart.SparklineState
				if err := s.Replace(sparklineSample()); err != nil {
					t.Fatal(err)
				}
				var events []string
				tt := newReducedPlotTester(t, func() {
					chart.Sparkline(&s, chart.SparklineOptions{Label: prop.Str("Rate"), OnInspect: func(id string) { events = append(events, id) }})
				}, 360, 200)
				plot, ok := tt.AccessByRole(ui.RoleGroup, "Rate")
				if !ok {
					t.Fatal("missing plot")
				}
				r := plot.Bounds
				p := ui.Point{X: r.X + 4, Y: r.Y + r.H/2}
				tt.UsePointer(ui.PointerTouch, 0.5)
				tt.Press(p, 0)
				if s.InspectedID() != "p0" || !s.Inspect(id) {
					t.Fatalf("selection: %q", s.InspectedID())
				}
				n := len(events)
				if cancel {
					tt.CancelPress()
				} else {
					tt.Release(p)
				}
				if s.InspectedID() != id || len(events) != n {
					t.Fatalf("host selected %q, got %q, events %q", id, s.InspectedID(), events)
				}
			})
		}
	}
}

func TestSparklineInspectedValuePaintsWithTime(t *testing.T) {
	var state chart.SparklineState
	if err := state.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	tt := newPlotTester(t, func() { chart.Sparkline(&state, chart.SparklineOptions{Label: prop.Str("Speed"), ShowValue: true}) }, 360, 200)
	tt.Advance(time.Second)
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Speed")
	if !ok {
		t.Fatal("missing plot")
	}
	tt.MoveTo(ui.Point{X: plot.Bounds.X + 1, Y: plot.Bounds.Center().Y})
	tt.Advance(time.Second)
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W - 1, Y: plot.Bounds.Center().Y})
	if !tt.HasText("10:15") {
		t.Fatal(tt.Texts())
	}
	first := tt.Image()
	tt.Advance(time.Second)
	last := tt.Image()
	for y := 0; y < int(plot.Bounds.Y); y++ {
		for x := 0; x < first.Bounds().Dx(); x++ {
			if first.RGBAAt(x, y) != last.RGBAAt(x, y) {
				t.Fatal("value still changing after the timestamp switched")
			}
		}
	}
}
