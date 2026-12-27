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
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSparklineInvalidRangeBlocksInputAndShortenNoPanic(t *testing.T) {
	var s chart.SparklineState
	if err := s.Replace(sparklineSample()); err != nil {
		t.Fatal(err)
	}
	rng := ui.NewSignal(&chart.LineChartRange{Min: 0, Max: 100})
	activations := 0
	tt := newReducedPlotTester(t, func() {
		chart.Sparkline(&s, chart.SparklineOptions{
			Label:      prop.Str("Throughput"),
			Range:      rng.Get,
			ShowValue:  true,
			OnActivate: func(string) { activations++ },
		})
	}, 320, 140)
	area, ok := tt.AccessByRole(ui.RoleGroup, "Throughput")
	if !ok {
		t.Fatal("missing sparkline plot")
	}

	// Focus and verify valid keyboard interaction works first.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if s.InspectedID() != "p3" {
		t.Fatalf("expected p3 selected before invalid range, got %q", s.InspectedID())
	}

	// Switch to an invalid range, then shorten data from 4 points to 1 point.
	rng.Set(&chart.LineChartRange{Min: 1, Max: 0})
	tt.Frame()
	if err := s.Replace(chart.SparklineSnapshot{
		Points: []chart.SparklinePoint{{ID: "only", Label: "Now", Value: 12}},
	}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	// Moving pointer to right edge must not panic or inspect.
	r := area.Bounds
	tt.MoveTo(ui.Point{X: r.X + r.W*0.95, Y: r.Y + r.H/2})
	tt.Frame()
	if s.InspectedID() != "" {
		t.Fatalf("invalid range allowed pointer inspection: %q", s.InspectedID())
	}

	// Keyboard activation while range is invalid must be ignored.
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if activations != 0 {
		t.Fatalf("invalid range allowed activation: count=%d", activations)
	}

	// Restoring a valid range must re-enable interaction cleanly.
	rng.Set(&chart.LineChartRange{Min: 0, Max: 100})
	tt.Frame()
	tt.MoveTo(ui.Point{X: r.X + r.W*0.5, Y: r.Y + r.H/2})
	tt.Frame()
	if s.InspectedID() != "only" {
		t.Fatalf("restored valid range failed to re-enable hover: got %q", s.InspectedID())
	}
}

func TestBarChartNegativeMarkHitSeries(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mode       chart.BarChartMode
		horizontal bool
	}{
		{"grouped-vertical", chart.BarGrouped, false},
		{"grouped-horizontal", chart.BarGrouped, true},
		{"stacked-vertical", chart.BarStacked, false},
		{"stacked-horizontal", chart.BarStacked, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s chart.BarChartState
			if err := s.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{
					{ID: "c0", Label: "Mon"},
					{ID: "c1", Label: "Tue"},
				},
				Series: []chart.BarChartSeries{
					{ID: "pos", Label: "Gain", Values: []float64{20, 15}},
					{ID: "neg", Label: "Loss", Values: []float64{-25, -10}},
				},
			}); err != nil {
				t.Fatal(err)
			}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tok := app.Tokens()
			tt := newReducedPlotTester(t, func() {
				theme.AdoptAppearance(app)
				chart.BarChart(&s, chart.BarChartOptions{
					Label:      prop.Str("Delta"),
					Mode:       tc.mode,
					Horizontal: tc.horizontal,
					HideLegend: true,
					Range:      staticRange(&chart.LineChartRange{Min: -40, Max: 40}),
				})
			}, 560, 440)
			tt.SetLocale("en")

			negMark, ok := tt.AccessNamed("Mon, Loss: -25")
			if !ok || negMark.Bounds.W <= 0 || negMark.Bounds.H <= 0 {
				t.Fatalf("missing negative bar mark: %+v ok=%v", negMark.Bounds, ok)
			}
			// Hover the negative bar center and verify the "Loss" row in the floating readout gets hover emphasis.
			tt.MoveTo(negMark.Bounds.Center())
			tt.Frame()
			if s.InspectedID() != "c0" {
				t.Fatalf("expected c0 selected, got %q", s.InspectedID())
			}
			lossRect, okLoss := tt.Find("Loss")
			gainRect, okGain := tt.Find("Gain")
			if !okLoss || !okGain {
				t.Fatalf("missing readout rows: texts=%v", tt.Texts())
			}
			img := tt.Image()
			lossPx := img.RGBAAt(int(lossRect.X+lossRect.W+12), int(lossRect.Y+lossRect.H/2))
			gainPx := img.RGBAAt(int(gainRect.X+gainRect.W+12), int(gainRect.Y+gainRect.H/2))
			if colorDiff(lossPx, tok.Surface.Hover) > 4 {
				t.Fatalf("negative bar hover did not emphasize Loss row (got=%v, want=%v, lossRect=%+v, gainRect=%+v)", lossPx, tok.Surface.Hover, lossRect, gainRect)
			}
			if colorDiff(gainPx, tok.Surface.Hover) <= 4 {
				t.Fatalf("negative bar hover erroneously emphasized Gain row (got=%v, hover=%v)", gainPx, tok.Surface.Hover)
			}
		})
	}
}

func TestBarChartFirstClickAfterReorderActivates(t *testing.T) {
	var s chart.BarChartState
	snapA := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s0", Label: "Score", Values: []float64{80, 40}},
		},
	}
	snapB := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "b", Label: "Beta"},
			{ID: "a", Label: "Alpha"},
		},
		Series: []chart.BarChartSeries{
			{ID: "s0", Label: "Score", Values: []float64{90, 40}},
		},
	}
	if err := s.Replace(snapA); err != nil {
		t.Fatal(err)
	}
	var activated []string
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Label:      prop.Str("Ranking"),
			HideLegend: true,
			OnActivate: func(id string) { activated = append(activated, id) },
		})
	}, 480, 300)
	markA, ok := tt.AccessNamed("Alpha, Score: 80")
	if !ok {
		t.Fatal("missing Alpha bar")
	}
	pt := markA.Bounds.Center()
	tt.MoveTo(pt)
	tt.Frame()
	if s.InspectedID() != "a" {
		t.Fatalf("expected hover on a, got %q", s.InspectedID())
	}

	// Swap A and B while pointer stays stationary, then click once.
	if err := s.Replace(snapB); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.ClickAt(pt)
	tt.Frame()
	if len(activated) != 1 || activated[0] != "b" {
		t.Fatalf("first click after reorder activated=%v, want [b]", activated)
	}
}

func TestSparklineBarOutOfRangeDrawsNoPhantomBar(t *testing.T) {
	for _, tc := range []struct {
		name string
		rng  chart.LineChartRange
		val  float64
	}{
		{"negative-outside-nonnegative", chart.LineChartRange{Min: 0, Max: 10}, -5},
		{"positive-outside-nonpositive", chart.LineChartRange{Min: -10, Max: 0}, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s chart.SparklineState
			if err := s.Replace(chart.SparklineSnapshot{
				Points: []chart.SparklinePoint{{ID: "p0", Value: tc.val}},
			}); err != nil {
				t.Fatal(err)
			}
			barColor := style.RGB(235, 30, 60)
			negColor := style.RGB(30, 120, 240)
			bg := style.RGB(255, 255, 255)
			tt := newReducedPlotTester(t, func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(bg)).Children(func() {
					chart.Sparkline(&s, chart.SparklineOptions{
						Kind:          chart.SparklineBar,
						Width:         200,
						Height:        40,
						Static:        true,
						Color:         staticColor(barColor),
						NegativeColor: negColor,
						Range:         staticRange(&tc.rng),
					})
				})
			}, 200, 40)
			img := tt.Image()
			hits := 0
			for y := 0; y < 40; y++ {
				for x := 0; x < 200; x++ {
					px := img.RGBAAt(x, y)
					if colorDiff(px, barColor) < 40 || colorDiff(px, negColor) < 40 {
						hits++
					}
				}
			}
			if hits != 0 {
				t.Fatalf("%s painted %d phantom bar pixels outside explicit range", tc.name, hits)
			}
		})
	}
}

func TestBarChartStackedZeroHairlineFollowsCumulativeBaseline(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "c0", Label: "Only"}},
		Series: []chart.BarChartSeries{
			{ID: "s0", Label: "Base", Values: []float64{5}},
			{ID: "s1", Label: "Zero", Values: []float64{0}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Cumulative value 5 is outside [0, 3]: Zero hairline must be hidden.
	ttOut := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Mode:       chart.BarStacked,
			HideLegend: true,
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 3}),
		})
	}, 400, 260)
	if _, ok := ttOut.AccessNamed("Only, Zero: 0"); ok {
		t.Fatal("stacked zero hairline at cumulative 5 appeared outside range [0, 3]")
	}

	// Cumulative value 5 is inside [4, 6]: Zero hairline must be visible.
	ttIn := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Mode:       chart.BarStacked,
			HideLegend: true,
			Range:      staticRange(&chart.LineChartRange{Min: 4, Max: 6}),
		})
	}, 400, 260)
	if mark, ok := ttIn.AccessNamed("Only, Zero: 0"); !ok || mark.Bounds.H <= 0 {
		t.Fatalf("stacked zero hairline at cumulative 5 disappeared inside range [4, 6]: ok=%v bounds=%+v", ok, mark.Bounds)
	}
}

func TestLineChartAnimationMarkerCrosshairReadoutAligned(t *testing.T) {
	var s chart.LineChartState
	makeSnap := func(midX float64) chart.LineChartSnapshot {
		return chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "a", Label: "A", X: 0},
				{ID: "b", Label: "B", X: midX},
				{ID: "c", Label: "C", X: 10},
			},
			Series: []chart.LineChartSeries{
				{ID: "s0", Label: "Metric", Color: style.RGB(230, 30, 50), Values: []float64{50, 50, 50}},
			},
		}
	}
	if err := s.Replace(makeSnap(1)); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	tt := newPlotTester(t, func() {
		theme.AdoptAppearance(app)
		chart.LineChart(&s, chart.LineChartOptions{
			Label:      prop.Str("Motion"),
			HideLegend: true,
			Height:     200,
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
		})
	}, 800, 320)
	tt.Advance(time.Second)

	plot, ok := tt.AccessByRole(ui.RoleGroup, "Motion")
	if !ok {
		t.Fatal("missing plot")
	}

	// Move point "b" from X=1 to X=9 while keeping ID "b".
	if err := s.Replace(makeSnap(9)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// Advance partway through the 280ms cubic ease-out transition (~55ms -> q ≈ 0.48).
	tt.Advance(55 * time.Millisecond)
	tt.Frame()

	img := tt.Image()
	r := plot.Bounds
	markerInk := style.RGB(230, 30, 50)
	// Locate marker center X along y = midpoint (value 50) and crosshair X near top/bottom away from curve.
	midY := int(r.Y + r.H*0.5)
	var markerSum, markerCount float64
	for x := int(r.X + 40); x < int(r.X+r.W-40); x++ {
		if colorDiff(img.RGBAAt(x, midY), markerInk) < 35 {
			// Check marker thickness (selected marker is 5.5px tall vs 2.25px line).
			thick := 0
			for dy := -3; dy <= 3; dy++ {
				if colorDiff(img.RGBAAt(x, midY+dy), markerInk) < 35 {
					thick++
				}
			}
			if thick >= 5 {
				markerSum += float64(x)
				markerCount++
			}
		}
	}
	if markerCount == 0 {
		t.Fatal("could not locate animated selected marker")
	}
	markerX := markerSum / markerCount
	if markerX <= float64(r.X+r.W*0.25) || markerX >= float64(r.X+r.W*0.75) {
		t.Fatalf("expected marker to be in-flight between endpoints, got markerX=%.1f (plot X=[%.1f, %.1f])", markerX, r.X, r.X+r.W)
	}

	// Scan crosshair pixels in the bottom band (between bottom baseline and 20-tick grid line),
	// skipping any readout panel bounds and comparing against the clear plot background.
	var panelBounds ui.Rect
	panel, hasPanel := tt.AccessByRole(ui.RoleScroll, "")
	if hasPanel {
		panelBounds = panel.Bounds
	}
	inPanel := func(x, y int) bool {
		if !hasPanel {
			return false
		}
		return float32(x) >= panelBounds.X-2 && float32(x) <= panelBounds.X+panelBounds.W+2 &&
			float32(y) >= panelBounds.Y-2 && float32(y) <= panelBounds.Y+panelBounds.H+2
	}
	bgSample := img.RGBAAt(int(r.X+12), int(r.Y+r.H-20))
	bgColor := style.RGBA(bgSample.R, bgSample.G, bgSample.B, float32(bgSample.A)/255)
	var crossSum, crossCount float64
	for y := int(r.Y + r.H - 30); y < int(r.Y+r.H-10); y++ {
		for x := int(r.X + 40); x < int(r.X+r.W-40); x++ {
			if inPanel(x, y) {
				continue
			}
			px := img.RGBAAt(x, y)
			if px != bgSample && colorDiff(px, bgColor) > 8 {
				crossSum += float64(x)
				crossCount++
			}
		}
	}
	if crossCount == 0 {
		t.Fatalf("could not locate crosshair during animation (bg=%v, cursor=%v)", bgSample, tok.Chart.Cursor)
	}
	crossX := crossSum / crossCount
	if math.Abs(markerX-crossX) > 4 {
		t.Fatalf("animated marker X (%.1f) separated from crosshair X (%.1f)", markerX, crossX)
	}

	// Readout panel must not cover the animated marker X.
	if hasPanel {
		pb := panelBounds
		if markerX >= float64(pb.X)-2 && markerX <= float64(pb.X+pb.W)+2 && float64(midY) >= float64(pb.Y)-2 && float64(midY) <= float64(pb.Y+pb.H)+2 {
			t.Fatalf("floating readout %+v overlapped animated marker at (%.1f, %d)", pb, markerX, midY)
		}
	}
}

func TestBarChartHorizontalCategoryLabelsDoNotOverlap(t *testing.T) {
	const n = 40
	var s chart.BarChartState
	cats := make([]chart.BarChartCategory, n)
	vals := make([]float64, n)
	for i := range n {
		cats[i] = chart.BarChartCategory{ID: fmt.Sprintf("c%d", i), Label: fmt.Sprintf("Item %02d", i)}
		vals[i] = float64(i + 1)
	}
	if err := s.Replace(chart.BarChartSnapshot{
		Categories: cats,
		Series:     []chart.BarChartSeries{{ID: "s0", Label: "Count", Values: vals}},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Label:      prop.Str("Dense"),
			Horizontal: true,
			Height:     240,
			HideLegend: true,
		})
	}, 520, 320)

	var boxes []ui.Rect
	for i := range n {
		if b, ok := tt.Find(fmt.Sprintf("Item %02d", i)); ok {
			boxes = append(boxes, b)
		}
	}
	if len(boxes) == 0 || len(boxes) == n {
		t.Fatalf("expected thinned horizontal category labels (0 < shown < %d), got %d", n, len(boxes))
	}
	for i := 1; i < len(boxes); i++ {
		if boxes[i].Y < boxes[i-1].Y+boxes[i-1].H {
			t.Fatalf("horizontal category labels overlapped: prev=%+v cur=%+v", boxes[i-1], boxes[i])
		}
	}
}

func TestStackedChartsNoCompleteStackReportsMissingAndNoMotion(t *testing.T) {
	t.Run("stacked-area", func(t *testing.T) {
		var s chart.AreaChartState
		if err := s.Replace(chart.AreaChartSnapshot{
			Points: []chart.AreaChartPoint{{ID: "p0", Label: "Mon", X: 0}, {ID: "p1", Label: "Tue", X: 1}},
			Series: []chart.AreaChartSeries{
				{ID: "a", Label: "Alpha", Values: []float64{1, math.NaN()}},
				{ID: "b", Label: "Beta", Values: []float64{math.NaN(), 2}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt := newPlotTester(t, func() {
			chart.AreaChart(&s, chart.AreaChartOptions{
				Mode: chart.AreaStacked,
				LineChartOptions: chart.LineChartOptions{
					Label:      prop.Str("Stacked"),
					HideLegend: true,
				},
			})
		}, 480, 340)
		tt.SetLocale("en")
		tt.Frame()
		if pending(tt) {
			t.Fatal("stacked area with no complete stack started an animation")
		}
		if !tt.HasText("All observations in this range are missing.") {
			t.Fatalf("expected missing status caption for incomplete stacked area, texts=%v", tt.Texts())
		}
		// Raw observations remain inspectable.
		s.Inspect("p0")
		tt.Frame()
		if !hasReadoutPair(tt, "Alpha", "1") || !hasReadoutPair(tt, "Beta", "Missing") {
			t.Fatalf("raw observations not inspectable: texts=%v", tt.Texts())
		}
	})

	t.Run("stacked-bar", func(t *testing.T) {
		var s chart.BarChartState
		if err := s.Replace(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{{ID: "c0", Label: "Mon"}, {ID: "c1", Label: "Tue"}},
			Series: []chart.BarChartSeries{
				{ID: "a", Label: "Alpha", Values: []float64{1, math.NaN()}},
				{ID: "b", Label: "Beta", Values: []float64{math.NaN(), 2}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt := newReducedPlotTester(t, func() {
			chart.BarChart(&s, chart.BarChartOptions{
				Mode:       chart.BarStacked,
				Label:      prop.Str("StackedBar"),
				HideLegend: true,
			})
		}, 480, 340)
		tt.SetLocale("en")
		tt.Frame()
		if !tt.HasText("All observations in this range are missing.") {
			t.Fatalf("expected missing status caption for incomplete stacked bar, texts=%v", tt.Texts())
		}
		// Hiding Beta makes Alpha complete at Mon, recovering drawable marks.
		s.SetSeriesVisible("b", false)
		tt.Frame()
		if tt.HasText("All observations in this range are missing.") {
			t.Fatalf("hiding missing series did not recover stacked bar status: texts=%v", tt.Texts())
		}
	})
}

func TestPieChartDonutCenterFitsCompactRing(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(chart.PieChartSnapshot{
		Items: []chart.PieChartItem{
			{ID: "a", Label: "Alpha", Value: 60},
			{ID: "b", Label: "Beta", Value: 40},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		ui.Box().Style(style.Width(100)).Children(func() {
			chart.PieChart(&s, chart.PieChartOptions{
				Label:       prop.Str("Share"),
				Unit:        prop.Str("kToken"),
				CenterLabel: prop.Str("Visible total"),
				Height:      120,
				Donut:       true,
				ShowTotal:   true,
				HideLegend:  true,
				HideReadout: true,
			})
		})
	}, 200, 220)
	tt.SetLocale("en")
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Share")
	if !ok {
		t.Fatal("missing donut plot")
	}
	valRect, ok := tt.Find("100")
	if !ok || valRect.W <= 0 || valRect.H <= 0 {
		t.Fatalf("compact donut lost primary value: ok=%v rect=%+v texts=%v", ok, valRect, tt.Texts())
	}
	// Outer radius = min(100,120)/2 - 10 = 40; inner radius = 25.2, inner diameter = 50.4.
	innerR := (min(plot.Bounds.W, plot.Bounds.H)/2 - 10) * 0.63
	cx := plot.Bounds.X + plot.Bounds.W/2
	cy := plot.Bounds.Y + plot.Bounds.H/2
	if valRect.X < plot.Bounds.X || valRect.X+valRect.W > plot.Bounds.X+plot.Bounds.W {
		t.Fatalf("donut center value %+v overflowed plot %+v", valRect, plot.Bounds)
	}
	if valRect.X < cx-innerR || valRect.X+valRect.W > cx+innerR || valRect.Y < cy-innerR || valRect.Y+valRect.H > cy+innerR {
		t.Fatalf("donut center value %+v overflowed inner ring (center=(%.1f,%.1f) r=%.1f)", valRect, cx, cy, innerR)
	}
}

func TestBarChartEmptySnapshotReleasesCategoryTickLabels(t *testing.T) {
	bigLabel := strings.Repeat("L", 4096)
	weakLabel := weak.Make(unsafe.StringData(bigLabel))
	var s chart.BarChartState
	if err := s.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "c0", Label: bigLabel}},
		Series:     []chart.BarChartSeries{{ID: "s0", Label: "Metric", Values: []float64{10}}},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{HideLegend: true})
	}, 420, 260)
	tt.Frame()

	bigLabel = ""
	if err := s.Replace(chart.BarChartSnapshot{}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()

	for range 8 {
		runtime.GC()
		if weakLabel.Value() == nil {
			break
		}
	}
	if weakLabel.Value() != nil {
		t.Fatal("emptying bar chart snapshot retained previous category label in UI tick cache")
	}
}

func TestLineChartThresholdResizeSkipsReformat(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(lineData()); err != nil {
		t.Fatal(err)
	}
	formatCalls := 0
	tt := newReducedPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{
			Label:      prop.Str("Latency"),
			HideLegend: true,
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
			Thresholds: staticThresholds(chart.LineChartThreshold{Label: "SLO", Value: 75}),
			FormatValue: func(v float64) string {
				if v == 75 {
					formatCalls++
				}
				return fmt.Sprintf("%g", v)
			},
		})
	}, 640, 320)
	tt.Frame()
	before := formatCalls
	tt.Resize(520, 320)
	tt.Frame()
	tt.Resize(440, 320)
	tt.Frame()
	if formatCalls != before {
		t.Fatalf("resizing plot reformatted threshold %d times (want 0)", formatCalls-before)
	}
}

func TestBarChartMultiSeriesNegativeColorAppliesToAllNegativeValues(t *testing.T) {
	var s chart.BarChartState
	posColorA := style.RGB(30, 120, 230)
	posColorB := style.RGB(40, 180, 90)
	negColor := style.RGB(235, 35, 75)
	if err := s.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{{ID: "c0", Label: "Mon"}},
		Series: []chart.BarChartSeries{
			{ID: "a", Label: "Alpha", Color: posColorA, Values: []float64{-12}},
			{ID: "b", Label: "Beta", Color: posColorB, Values: []float64{-18}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Mode:          chart.BarGrouped,
			HideLegend:    true,
			NegativeColor: negColor,
			Range:         staticRange(&chart.LineChartRange{Min: -30, Max: 30}),
		})
	}, 420, 280)
	img := tt.Image()
	for _, name := range []string{"Mon, Alpha: -12", "Mon, Beta: -18"} {
		mark, ok := tt.AccessNamed(name)
		if !ok {
			t.Fatalf("missing bar mark %q", name)
		}
		c := mark.Bounds.Center()
		px := img.RGBAAt(int(c.X), int(c.Y))
		if colorDiff(px, negColor) > 20 {
			t.Fatalf("%s painted %v, want NegativeColor %v", name, px, negColor)
		}
	}
}

func TestLineChartAnimationMissingFirstSeriesKeepsCrosshairAligned(t *testing.T) {
	var s chart.LineChartState
	makeSnap := func(midX float64) chart.LineChartSnapshot {
		return chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "a", Label: "A", X: 0},
				{ID: "b", Label: "B", X: midX},
				{ID: "c", Label: "C", X: 10},
			},
			Series: []chart.LineChartSeries{
				{ID: "s0", Label: "Sparse", Color: style.RGB(40, 120, 220), Values: []float64{25, math.NaN(), 25}},
				{ID: "s1", Label: "Metric", Color: style.RGB(230, 30, 50), Values: []float64{50, 50, 50}},
			},
		}
	}
	if err := s.Replace(makeSnap(1)); err != nil {
		t.Fatal(err)
	}
	s.Inspect("b")
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := newPlotTester(t, func() {
		theme.AdoptAppearance(app)
		chart.LineChart(&s, chart.LineChartOptions{
			Label:      prop.Str("MotionSparse"),
			HideLegend: true,
			Height:     200,
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
		})
	}, 800, 320)
	tt.Advance(time.Second)

	plot, ok := tt.AccessByRole(ui.RoleGroup, "MotionSparse")
	if !ok {
		t.Fatal("missing plot")
	}
	if err := s.Replace(makeSnap(9)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(55 * time.Millisecond)
	tt.Frame()

	img := tt.Image()
	r := plot.Bounds
	markerInk := style.RGB(230, 30, 50)
	midY := int(r.Y + r.H*0.5)
	var markerSum, markerCount float64
	for x := int(r.X + 40); x < int(r.X+r.W-40); x++ {
		if colorDiff(img.RGBAAt(x, midY), markerInk) < 35 {
			thick := 0
			for dy := -3; dy <= 3; dy++ {
				if colorDiff(img.RGBAAt(x, midY+dy), markerInk) < 35 {
					thick++
				}
			}
			if thick >= 5 {
				markerSum += float64(x)
				markerCount++
			}
		}
	}
	if markerCount == 0 {
		t.Fatal("could not locate animated selected marker")
	}
	markerX := markerSum / markerCount
	if markerX <= float64(r.X+r.W*0.25) || markerX >= float64(r.X+r.W*0.75) {
		t.Fatalf("expected marker in flight, got markerX=%.1f (plot X=[%.1f, %.1f])", markerX, r.X, r.X+r.W)
	}

	var panelBounds ui.Rect
	panel, hasPanel := tt.AccessByRole(ui.RoleScroll, "")
	if hasPanel {
		panelBounds = panel.Bounds
	}
	inPanel := func(x, y int) bool {
		if !hasPanel {
			return false
		}
		return float32(x) >= panelBounds.X-2 && float32(x) <= panelBounds.X+panelBounds.W+2 &&
			float32(y) >= panelBounds.Y-2 && float32(y) <= panelBounds.Y+panelBounds.H+2
	}
	bgSample := img.RGBAAt(int(r.X+12), int(r.Y+r.H-20))
	bgColor := style.RGBA(bgSample.R, bgSample.G, bgSample.B, float32(bgSample.A)/255)
	var crossSum, crossCount float64
	for y := int(r.Y + r.H - 30); y < int(r.Y+r.H-10); y++ {
		for x := int(r.X + 40); x < int(r.X+r.W-40); x++ {
			if inPanel(x, y) {
				continue
			}
			px := img.RGBAAt(x, y)
			if px != bgSample && colorDiff(px, bgColor) > 8 {
				crossSum += float64(x)
				crossCount++
			}
		}
	}
	if crossCount == 0 {
		t.Fatal("could not locate crosshair during animation")
	}
	crossX := crossSum / crossCount
	if math.Abs(markerX-crossX) > 4 {
		t.Fatalf("missing first series caused marker X (%.1f) to separate from crosshair X (%.1f)", markerX, crossX)
	}
}

func TestLineChartVerticalOnlyAnimationRepositionsReadoutAtEnd(t *testing.T) {
	var s chart.LineChartState
	makeSnap := func(midY float64) chart.LineChartSnapshot {
		return chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "a", Label: "A", X: 0},
				{ID: "b", Label: "B", X: 5},
				{ID: "c", Label: "C", X: 10},
			},
			Series: []chart.LineChartSeries{
				{ID: "s0", Label: "Metric", Values: []float64{50, midY, 50}},
			},
		}
	}
	if err := s.Replace(makeSnap(99)); err != nil {
		t.Fatal(err)
	}
	formatCalls := 0
	tt := newPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{
			Label:      prop.Str("VertMotion"),
			HideLegend: true,
			Height:     122,
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
			FormatValue: func(v float64) string {
				if v == 18 {
					formatCalls++
				}
				return fmt.Sprintf("%g", v)
			},
		})
	}, 340, 220)
	tt.Advance(time.Second)

	plot, ok := tt.AccessByRole(ui.RoleGroup, "VertMotion")
	if !ok {
		t.Fatal("missing plot")
	}
	// Start vertical-only animation from 99 down to 18, then inspect mid-flight at 15ms.
	if err := s.Replace(makeSnap(18)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(15 * time.Millisecond)
	s.Inspect("b")
	tt.Frame()
	formatsAfterInspect := formatCalls

	// Let animation finish completely.
	tt.Advance(time.Second)
	tt.Frame()

	settledPanel, ok := tt.AccessByRole(ui.RoleScroll, "")
	if !ok {
		t.Fatal("missing readout panel after animation settled")
	}
	// Re-inspecting at rest gives the reference settled readout placement.
	s.Inspect("")
	tt.Frame()
	s.Inspect("b")
	tt.Frame()
	freshPanel, ok := tt.AccessByRole(ui.RoleScroll, "")
	if !ok {
		t.Fatal("missing fresh readout panel")
	}

	r := plot.Bounds
	markerX := r.X + r.W*0.5
	markerY := r.Y + r.H*(1-0.18)
	sb := settledPanel.Bounds
	if markerX >= sb.X-1 && markerX <= sb.X+sb.W+1 && markerY >= sb.Y-1 && markerY <= sb.Y+sb.H+1 {
		t.Fatalf("readout %+v remained stuck covering settled marker (%.1f, %.1f); fresh=%+v", sb, markerX, markerY, freshPanel.Bounds)
	}
	if math.Abs(float64(sb.Y-freshPanel.Bounds.Y)) > 2 || math.Abs(float64(sb.X-freshPanel.Bounds.X)) > 2 {
		t.Fatalf("settled readout %+v differed from fresh settled readout %+v", sb, freshPanel.Bounds)
	}
	// Repositioning during vertical animation must not re-format readout values every frame.
	if formatCalls-formatsAfterInspect > 2 {
		t.Fatalf("vertical animation re-formatted readout %d extra times", formatCalls-formatsAfterInspect)
	}
}

func TestBarChartMultiSeriesDoubleBufferRetainsCapacity(t *testing.T) {
	const (
		nCats   = 64
		nSeries = 24
	)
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
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.BarChart(&s, chart.BarChartOptions{
			Mode:       chart.BarStacked,
			HideLegend: true,
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 1500}),
		})
	}, 640, 320)
	// Warm both double buffers.
	for step := range 4 {
		snap.Series[0].Values[nCats-1] = float64(20 + step%2)
		if err := s.Replace(snap); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	var memBefore, memAfter runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&memBefore)
	const iters = 10
	for step := range iters {
		snap.Series[0].Values[nCats-1] = float64(25 + step%2)
		if err := s.Replace(snap); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	runtime.ReadMemStats(&memAfter)
	bytesPerUpdate := (memAfter.TotalAlloc - memBefore.TotalAlloc) / iters
	// Without releasing the 1,536-mark double buffers, a single-value update allocates well under 250 KB.
	if bytesPerUpdate > 300_000 {
		t.Fatalf("multi-series bar single-value update allocated %d B/op (want <= 300000 B/op)", bytesPerUpdate)
	}
}

func TestLineChartDisabledReplaceThenReenableInspectReadoutAligned(t *testing.T) {
	var s chart.LineChartState
	makeSnap := func(midX, midY float64) chart.LineChartSnapshot {
		return chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "a", Label: "A", X: 0},
				{ID: "b", Label: "B", X: midX},
				{ID: "c", Label: "C", X: 10},
			},
			Series: []chart.LineChartSeries{
				{ID: "s0", Label: "Metric", Values: []float64{50, midY, 50}},
			},
		}
	}
	if err := s.Replace(makeSnap(1, 99)); err != nil {
		t.Fatal(err)
	}
	disabled := ui.NewSignal(false)
	tt := newPlotTester(t, func() {
		chart.LineChart(&s, chart.LineChartOptions{
			Label:      prop.Str("DisabledMotion"),
			HideLegend: true,
			Height:     122,
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
		}).Disabled(disabled)
	}, 800, 240)
	tt.Advance(time.Second)

	plot, ok := tt.AccessByRole(ui.RoleGroup, "DisabledMotion")
	if !ok {
		t.Fatal("missing plot")
	}

	// Disable chart and let disabled state settle before updating data.
	disabled.Set(true)
	tt.Frame()
	_ = tt.Image()
	tt.Frame()
	if err := s.Replace(makeSnap(3, 50)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	_ = tt.Image()
	disabled.Set(false)
	tt.Frame()
	_ = tt.Image()
	tt.Advance(time.Second)
	tt.Frame()
	_ = tt.Image()

	// Inspect middle point after re-enabling.
	s.Inspect("b")
	tt.Frame()
	_ = tt.Image()
	panel, ok := tt.AccessByRole(ui.RoleScroll, "")
	if !ok {
		t.Fatal("missing readout panel after re-enable")
	}

	// Compare against a fresh chart built directly at the final snapshot.
	var refState chart.LineChartState
	if err := refState.Replace(makeSnap(3, 50)); err != nil {
		t.Fatal(err)
	}
	refState.Inspect("b")
	refTT := newReducedPlotTester(t, func() {
		chart.LineChart(&refState, chart.LineChartOptions{
			Label:      prop.Str("DisabledMotionRef"),
			HideLegend: true,
			Height:     122,
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
		})
	}, 800, 240)
	refPanel, ok := refTT.AccessByRole(ui.RoleScroll, "")
	if !ok {
		t.Fatal("missing reference readout panel")
	}

	r := plot.Bounds
	markerX := r.X + r.W*(0.025+0.95*0.3)
	markerY := r.Y + r.H*0.5
	pb := panel.Bounds
	if markerX >= pb.X-1 && markerX <= pb.X+pb.W+1 && markerY >= pb.Y-1 && markerY <= pb.Y+pb.H+1 {
		t.Fatalf("readout %+v covered settled marker (%.1f, %.1f) after disabled update; ref=%+v", pb, markerX, markerY, refPanel.Bounds)
	}
	if math.Abs(float64(pb.X-refPanel.Bounds.X)) > 2 || math.Abs(float64(pb.Y-refPanel.Bounds.Y)) > 2 {
		t.Fatalf("readout %+v diverged from settled reference %+v after disabled update", pb, refPanel.Bounds)
	}
}

func TestBarChartSparseLargeSeriesBoundedInitialAlloc(t *testing.T) {
	const (
		nCats   = 2048
		nSeries = 64
	)
	for _, tc := range []struct {
		name     string
		fillVal  float64
		rangePtr *chart.LineChartRange
	}{
		{"mostly-missing", math.NaN(), &chart.LineChartRange{Min: 0, Max: 100}},
		{"mostly-out-of-range", -50, &chart.LineChartRange{Min: 0, Max: 100}},
	} {
		t.Run(tc.name, func(t *testing.T) {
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
			var s chart.BarChartState
			if err := s.Replace(snap); err != nil {
				t.Fatal(err)
			}

			tt := newReducedPlotTester(t, func() {
				chart.BarChart(&s, chart.BarChartOptions{
					Mode:       chart.BarGrouped,
					HideLegend: true,
					Range:      staticRange(tc.rangePtr),
				})
			}, 640, 320)
			// Measure warming the second mark buffer and updating the first without
			// including testkit window bootstrap overhead.
			var memBefore, memAfter runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&memBefore)
			snap.Series[0].Values[0] = 35
			if err := s.Replace(snap); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			runtime.ReadMemStats(&memAfter)
			allocated := memAfter.TotalAlloc - memBefore.TotalAlloc
			// Only 64 drawable bars exist; preallocating 2048*64 mark buffers would add ~28 MB per buffer.
			if allocated > 6_000_000 {
				t.Fatalf("%s sparse 2048x64 bar chart update allocated %d B (want <= 6000000 B)", tc.name, allocated)
			}
		})
	}
}
