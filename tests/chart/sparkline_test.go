package chart_test

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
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
	if !s.Inspect("p2") || s.SelectedID() != "p2" {
		t.Fatal("Inspect failed to select original sample")
	}
	if s.Inspect("nonexistent") || s.SelectedID() != "p2" {
		t.Fatal("unknown Inspect clobbered existing selection")
	}

	// Mutate caller slice in place; retained state must stay isolated.
	src.Points[2].ID = "corrupted"
	src.Points[3].Value = 9999
	if s.SelectedID() != "p2" {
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
		if err := s.Replace(bad); err == nil || s.SelectedID() != "p2" {
			t.Fatalf("invalid snapshot %d was accepted or altered state", i)
		}
	}

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		chart.Sparkline(c, &s, chart.SparklineOptions{
			Label:        "Throughput",
			Unit:         "tok/s",
			ShowValue:    true,
			ReduceMotion: true,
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
	if err := s.Replace(slid); err != nil || s.SelectedID() != "p2" {
		t.Fatalf("sliding update lost selection by ID: err=%v selected=%q", err, s.SelectedID())
	}

	if err := s.Replace(chart.SparklineSnapshot{}); err != nil || s.SelectedID() != "" {
		t.Fatal("empty snapshot did not clear state")
	}
	emptyTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		chart.Sparkline(c, &s, chart.SparklineOptions{
			Label:        "Throughput",
			Change:       "+18.4%",
			Unit:         "tok/s",
			ReduceMotion: true,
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
		{name: "empty-line", points: nil, opts: chart.SparklineOptions{Label: "Empty", ShowValue: true}, w: 240, h: 90},
		{name: "empty-bar", points: nil, opts: chart.SparklineOptions{Kind: chart.SparklineBar, Inline: true}, w: 120, h: 32},
		{name: "all-missing", points: []chart.SparklinePoint{{ID: "a", Value: math.NaN()}, {ID: "b", Value: math.NaN()}}, opts: chart.SparklineOptions{Label: "Missing", ShowValue: true}, w: 240, h: 90},
		{name: "constant-zero", points: []chart.SparklinePoint{{ID: "a", Value: 0}, {ID: "b", Value: 0}, {ID: "c", Value: 0}}, opts: chart.SparklineOptions{Area: true, IncludeZero: true}, w: 200, h: 60},
		{name: "constant-nonzero", points: []chart.SparklinePoint{{ID: "a", Value: 42}, {ID: "b", Value: 42}}, opts: chart.SparklineOptions{Area: true}, w: 200, h: 60},
		{name: "negative-diverging-line", points: []chart.SparklinePoint{{ID: "a", Value: -18}, {ID: "b", Value: 0}, {ID: "c", Value: 24}}, opts: chart.SparklineOptions{Area: true}, w: 200, h: 60},
		{name: "negative-diverging-bar", points: []chart.SparklinePoint{{ID: "a", Value: -12}, {ID: "b", Value: 0}, {ID: "c", Value: math.NaN()}, {ID: "d", Value: 19}}, opts: chart.SparklineOptions{Kind: chart.SparklineBar}, w: 200, h: 60},
		{name: "tiny-4x4", points: sparklineSample().Points, opts: chart.SparklineOptions{Inline: true, Width: 4, Height: 4, Area: true}, w: 16, h: 16},
		{name: "tiny-1x1", points: sparklineSample().Points, opts: chart.SparklineOptions{Kind: chart.SparklineBar, Inline: true, Width: 1, Height: 1}, w: 8, h: 8},
		{name: "invalid-range", points: sparklineSample().Points, opts: chart.SparklineOptions{Range: &chart.LineChartRange{Min: 50, Max: 10}}, w: 240, h: 80},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var s chart.SparklineState
			if err := s.Replace(chart.SparklineSnapshot{Points: tc.points}); err != nil {
				t.Fatal(err)
			}
			opts := tc.opts
			opts.ReduceMotion = true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				chart.Sparkline(c, &s, opts)
			}, tc.w, tc.h)
			_ = tt.Image()
			if tt.FramePending() {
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
	accent := ui.Hex("#3b82f6")
	bg := ui.Hex("#111318")
	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.Theme(true)
		th.Background = bg
		c.SetTheme(th)
		ui.Box(c).Fill().Background(bg).Children(func() {
			chart.Sparkline(c, &single, chart.SparklineOptions{
				Inline:       true,
				Static:       true,
				ReduceMotion: true,
				Width:        200,
				Height:       40,
				Color:        accent,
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

func colorDiff(c color.RGBA, target ui.Color) int {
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
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			chart.Sparkline(c, &s, chart.SparklineOptions{
				Label:        "Generation speed",
				Change:       "+12%",
				Unit:         "tok/s",
				Area:         true,
				Tone:         chart.SparklineSuccess,
				ReduceMotion: true,
				FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
				OnInspect:    func(id string) { inspected = append(inspected, id) },
				OnActivate:   func(id string) { activated = append(activated, id) },
			})
			ui.Button(c, "Next control")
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
	tt.Move(r.X+4, r.Y+r.H/2)
	if s.SelectedID() != "p0" || !tt.HasText("0 tok/s") || !tt.HasText("10:00") || len(activated) != 0 {
		t.Fatalf("hover p0 failed: id=%q texts=%v", s.SelectedID(), tt.Texts())
	}

	// Hover second slot -> inspects p1 (missing NaN, never zero).
	tt.Move(r.X+r.W*0.36, r.Y+r.H/2)
	if s.SelectedID() != "p1" || (!tt.HasText("缺测") && !tt.HasText("Missing")) || !tt.HasText("10:05") {
		t.Fatalf("hover missing sample p1 failed: id=%q texts=%v", s.SelectedID(), tt.Texts())
	}

	// Mouse leave returns to current value and clears inspection.
	tt.Move(4, 4)
	if s.SelectedID() != "" || !tt.HasText("54 tok/s") || !tt.HasText("+12%") {
		t.Fatalf("mouse leave did not restore resting headline: id=%q texts=%v", s.SelectedID(), tt.Texts())
	}

	// Keyboard focus, navigation, activation, Escape, and blur.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if s.SelectedID() != "p3" {
		t.Fatalf("Left from rest expected latest p3, got %q", s.SelectedID())
	}
	tt.Key(0, ui.KeyHome)
	if s.SelectedID() != "p0" {
		t.Fatalf("Home expected p0, got %q", s.SelectedID())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if s.SelectedID() != "p2" || !tt.HasText("36 tok/s") {
		t.Fatalf("Right navigation expected p2, got %q (%v)", s.SelectedID(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if len(activated) != 1 || activated[0] != "p2" {
		t.Fatalf("Enter activation mismatch: %v", activated)
	}
	tt.Key(0, ui.KeyEscape)
	if s.SelectedID() != "" || !tt.HasText("54 tok/s") {
		t.Fatalf("Escape did not clear inspection: %q", s.SelectedID())
	}

	// Blur (Tab to next control) clears keyboard inspection back to current value.
	tt.Key(0, ui.KeyHome)
	if s.SelectedID() != "p0" {
		t.Fatal("Home before blur failed")
	}
	tt.Key(0, ui.KeyTab)
	if s.SelectedID() != "" || !tt.HasText("54 tok/s") {
		t.Fatalf("blur did not restore resting headline: id=%q texts=%v", s.SelectedID(), tt.Texts())
	}

	// Touch press/drag scrubs; CancelPress (scroll takeover) clears without activating.
	tt.UsePointer(ui.PointerTouch, 0.5)
	tt.Press(r.X+r.W*0.68, r.Y+r.H/2)
	if s.SelectedID() != "p2" {
		t.Fatalf("touch press expected p2, got %q", s.SelectedID())
	}
	tt.CancelPress()
	if s.SelectedID() != "" || len(activated) != 1 {
		t.Fatalf("touch CancelPress did not clear cleanly: id=%q activated=%v", s.SelectedID(), activated)
	}

	// Clean touch tap fires OnActivate and returns readout to resting current value.
	tt.Press(r.X+r.W*0.95, r.Y+r.H/2)
	tt.Release(r.X+r.W*0.95, r.Y+r.H/2)
	if s.SelectedID() != "" || len(activated) != 2 || activated[1] != "p3" {
		t.Fatalf("touch tap activation mismatch: selected=%q activated=%v", s.SelectedID(), activated)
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
	pureStaticTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Gap(4).Padding(8).Children(func() {
			for i := range 12 {
				c.Key(fmt.Sprintf("static-only-%d", i))
				chart.Sparkline(c, &states[i], chart.SparklineOptions{
					Label:     fmt.Sprintf("Static %02d", i),
					Inline:    true,
					Static:    true,
					ShowValue: true,
					Unit:      "ms",
				})
			}
		})
	}, 360, 360)
	pureStaticTester.Advance(time.Second)
	pureStaticTester.Move(30, 20)
	pureStaticTester.Move(60, 56)
	pureStaticTester.Move(90, 92)
	for i := range 12 {
		if states[i].SelectedID() != "" {
			t.Fatalf("Static sparkline %d accepted hover inspection: %q", i, states[i].SelectedID())
		}
	}
	if pureStaticTester.FramePending() {
		t.Fatal("hovering Static sparklines requested animation frames")
	}

	// 1b. Tab skips all Static sparklines and lands directly on the next real control.
	tabTester := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Gap(4).Padding(8).Children(func() {
			for i := range 8 {
				c.Key(fmt.Sprintf("static-row-%d", i))
				chart.Sparkline(c, &states[i], chart.SparklineOptions{
					Label:        fmt.Sprintf("Static %02d", i),
					Inline:       true,
					Static:       true,
					ShowValue:    true,
					Unit:         "ms",
					ReduceMotion: true,
				})
			}
			ui.Button(c, "Footer action")
		})
	}, 360, 320)
	tabTester.Key(0, ui.KeyTab)
	if !tabTester.Focused("Footer action") {
		t.Fatal("Static sparklines created unwanted Tab focus stops")
	}

	// 2. Inside a scrollable container, both interactive and static sparklines pass vertical wheel scroll through cleanly.
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Scroll(c).TrackScroll(&scroll).Fill().Gap(6).Padding(8).Children(func() {
			for i := range rowCount {
				c.Key(fmt.Sprintf("row-%d", i))
				ui.Row(c).FillWidth().Height(32).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("Metric %02d", i))
					chart.Sparkline(c, &states[i], chart.SparklineOptions{
						Label:        fmt.Sprintf("Row %02d", i),
						Inline:       true,
						Static:       i%2 == 0,
						ShowValue:    true,
						Unit:         "ms",
						ReduceMotion: true,
					})
				})
			}
		})
	}, 360, 220)

	scroll.Y = 0
	tt.Frame()
	tt.Scroll(280, 80, 0, 120)
	if scroll.Y <= 0 {
		t.Fatalf("sparkline hijacked vertical touchpad scroll: scroll.Y=%v", scroll.Y)
	}
	prevY := scroll.Y
	tt.Wheel(280, 110, 0, 120)
	tt.Advance(300 * time.Millisecond)
	if scroll.Y <= prevY {
		t.Fatalf("sparkline hijacked vertical wheel scroll: prev=%v cur=%v", prevY, scroll.Y)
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
	reduced := false
	bg := ui.Hex("#101216")
	ink := ui.Hex("#22c55e")
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		th := theme.Theme(true)
		th.Background = bg
		c.SetTheme(th)
		ui.Box(c).Fill().Background(bg).Children(func() {
			chart.Sparkline(c, &s, chart.SparklineOptions{
				Inline:       true,
				Static:       true,
				Width:        200,
				Height:       80,
				Color:        ink,
				Range:        &chart.LineChartRange{Min: 0, Max: 100},
				ReduceMotion: reduced,
			})
		})
	}, 200, 80)

	// Settle initial entrance completely.
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("sparkline failed to settle after entrance")
	}
	beforeIdle := builds
	tt.Advance(2 * time.Second)
	if builds != beforeIdle || tt.FramePending() {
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
	reduced = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReduceMotion left pending animation frame")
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			for i := range n {
				c.Key(i)
				chart.Sparkline(c, &states[i], chart.SparklineOptions{
					Inline:       true,
					Static:       true,
					ShowValue:    true,
					ReduceMotion: true,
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
