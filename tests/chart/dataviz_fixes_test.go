package chart_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAreaChartOLEDGradientVisibilityWithoutQuadraticFade(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(chart.AreaChartSnapshot{
		Points: []chart.AreaChartPoint{
			{ID: "p0", Label: "11/01", X: 0},
			{ID: "p1", Label: "11/02", X: 1},
			{ID: "p2", Label: "11/03", X: 2},
			{ID: "p3", Label: "11/04", X: 3},
		},
		Series: []chart.AreaChartSeries{
			{ID: "s0", Label: "Sol", Values: []float64{80, 90, 88, 84}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(blackApp)
		chart.AreaChart(&s, chart.AreaChartOptions{
			LineChartOptions: chart.LineChartOptions{
				Label:  prop.Str("OLED Area"),
				Height: 240,
				Curve:  native.CurveMonotone,
				Range:  staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
			},
			Mode:     chart.AreaOverlay,
			Gradient: true,
		})
	}, 560, 360)
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "OLED Area")
	if !ok {
		t.Fatal("missing area plot")
	}
	img := tt.Image()
	midX := int(plot.Bounds.X + plot.Bounds.W*0.5)
	// Sample inside the upper body of the area fill (well below the top stroke at ~89%).
	upperY := int(plot.Bounds.Y + plot.Bounds.H*0.25)
	upperPx := img.RGBAAt(midX, upperY)
	upperSum := int(upperPx.R) + int(upperPx.G) + int(upperPx.B)
	if upperSum < 110 {
		t.Fatalf("OLED area gradient fill is too faint at (%d,%d): got=%v (sum=%d, want >= 110)", midX, upperY, upperPx, upperSum)
	}
	// Near baseline, the fill still fades smoothly toward black.
	bottomY := int(plot.Bounds.Y+plot.Bounds.H) - 6
	bottomPx := img.RGBAAt(midX, bottomY)
	bottomSum := int(bottomPx.R) + int(bottomPx.G) + int(bottomPx.B)
	if bottomSum >= upperSum {
		t.Fatalf("OLED area gradient did not attenuate toward baseline: upper=%v bottom=%v", upperPx, bottomPx)
	}
}

func TestAreaChartSignedZeroBaselineIsSolid(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(chart.AreaChartSnapshot{
		Points: []chart.AreaChartPoint{
			{ID: "p0", Label: "11/01", X: 0},
			{ID: "p1", Label: "11/02", X: 1},
			{ID: "p2", Label: "11/03", X: 2},
			{ID: "p3", Label: "11/04", X: 3},
		},
		Series: []chart.AreaChartSeries{
			{ID: "s0", Label: "Sol", Values: []float64{-25, -18, -22, -15}},
			{ID: "s1", Label: "Orion", Values: []float64{30, 35, 28, 32}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	baseCol := tok.Chart.Baseline
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(app)
		chart.AreaChart(&s, chart.AreaChartOptions{
			LineChartOptions: chart.LineChartOptions{
				Label:  prop.Str("Signed Stack"),
				Height: 240,
				Range:  staticRange(&chart.LineChartRange{Min: -50, Max: 50}),
			},
			Mode: chart.AreaStacked,
		})
	}, 560, 360)
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Signed Stack")
	if !ok {
		t.Fatal("missing plot")
	}
	img := tt.Image()
	zeroY := int(math.Round(float64(plot.Bounds.Y + plot.Bounds.H*0.5)))
	startX := int(plot.Bounds.X + plot.Bounds.W*0.15)
	endX := int(plot.Bounds.X + plot.Bounds.W*0.85)
	// A solid 1px baseline should hit every X column along the middle span without 3px dashed gaps.
	hits := 0
	for x := startX; x < endX; x++ {
		found := false
		for dy := -1; dy <= 1; dy++ {
			px := img.RGBAAt(x, zeroY+dy)
			if absDiffU8(px.R, baseCol.R) <= 18 && absDiffU8(px.G, baseCol.G) <= 18 && absDiffU8(px.B, baseCol.B) <= 18 {
				found = true
				break
			}
		}
		if found {
			hits++
		}
	}
	span := endX - startX
	if float64(hits)/float64(span) < 0.90 {
		t.Fatalf("signed AreaChart zero baseline looks dashed/obscured: matched %d/%d columns around y=%d", hits, span, zeroY)
	}
}

func TestLineChartTinyPositiveDomainDoesNotTreatNonZeroAsZeroBaseline(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(chart.LineChartSnapshot{
		Points: []chart.LineChartPoint{
			{ID: "p0", Label: "T0", X: 0},
			{ID: "p1", Label: "T1", X: 1},
		},
		Series: []chart.LineChartSeries{
			{ID: "s0", Label: "Tiny", Values: []float64{1e-13, 5e-13}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	baseCol := tok.Chart.Baseline
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(app)
		chart.LineChart(&s, chart.LineChartOptions{
			Label:  prop.Str("Tiny Positive"),
			Height: 240,
			Range:  staticRange(&chart.LineChartRange{Min: 1e-13, Max: 5e-13}),
		})
	}, 560, 360)
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Tiny Positive")
	if !ok {
		t.Fatal("missing plot")
	}
	// Interior tick at 3e-13 (middle of 1e-13..5e-13) is nonzero and must remain dashed grid, not solid baseline.
	midY := int(math.Round(float64(plot.Bounds.Y + plot.Bounds.H*0.5)))
	img := tt.Image()
	baseHits := 0
	startX := int(plot.Bounds.X + plot.Bounds.W*0.15)
	endX := int(plot.Bounds.X + plot.Bounds.W*0.85)
	for x := startX; x < endX; x++ {
		px := img.RGBAAt(x, midY)
		if px.R == baseCol.R && px.G == baseCol.G && px.B == baseCol.B {
			baseHits++
		}
	}
	if baseHits > 12 {
		t.Fatalf("tiny positive interior tick painted %d solid baseline pixels at y=%d", baseHits, midY)
	}
}

func TestAreaChartNormalizedAccessibilityUnitOrder(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(chart.AreaChartSnapshot{
		Points: []chart.AreaChartPoint{
			{ID: "p0", Label: "11/01", X: 0},
			{ID: "p1", Label: "11/02", X: 1},
		},
		Series: []chart.AreaChartSeries{
			{ID: "sol", Label: "Sol", Values: []float64{30, math.NaN()}},
			{ID: "orion", Label: "Orion", Values: []float64{70, 40}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.AreaChart(&s, chart.AreaChartOptions{
			LineChartOptions: chart.LineChartOptions{
				Label:       prop.Str("Share"),
				Unit:        prop.Str("kToken"),
				FormatValue: func(v float64) string { return fmt.Sprintf("%.1f", v) },
			},
			Mode: chart.AreaNormalized,
		})
	}, 600, 360)
	tt.SetLocale("en")
	s.Inspect("p0")
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Share")
	if !ok {
		t.Fatal("missing plot")
	}
	if !strings.Contains(plot.Value, "Sol: 30.0 kToken · 30.0%") || !strings.Contains(plot.Value, "Orion: 70.0 kToken · 70.0%") || !strings.Contains(plot.Value, "Total: 100.0 kToken") {
		t.Fatalf("normalized accessibility text has wrong unit order or precision: %q", plot.Value)
	}
	if strings.Contains(plot.Value, "% kToken") {
		t.Fatalf("unit appeared after percent sign: %q", plot.Value)
	}
	s.Inspect("p1")
	tt.Frame()
	plot, _ = tt.AccessByRole(ui.RoleGroup, "Share")
	if strings.Contains(plot.Value, "Missing kToken") {
		t.Fatalf("missing reading appended unit: %q", plot.Value)
	}
}

func TestLineChartCrosshairGapsAroundThresholdPill(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(chart.LineChartSnapshot{
		Points: []chart.AreaChartPoint{
			{ID: "p0", Label: "08:00", X: 0},
			{ID: "p1", Label: "09:00", X: 1},
			{ID: "p2", Label: "10:00", X: 2},
			{ID: "p3", Label: "11:00", X: 3},
		},
		Series: []chart.LineChartSeries{
			{ID: "s0", Label: "Sol", Values: []float64{20, 25, 22, 24}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	cursorCol := tok.Chart.Cursor
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(app)
		chart.LineChart(&s, chart.LineChartOptions{
			Label:      prop.Str("Threshold"),
			Height:     240,
			Range:      staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
			Thresholds: staticThresholds(chart.LineChartThreshold{Label: "Target speed", Value: 60}),
		})
	}, 600, 360)
	tt.Frame()
	// Inspect the last point whose vertical crosshair X passes right through the right-aligned threshold pill.
	s.Inspect("p3")
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Threshold")
	if !ok {
		t.Fatal("missing plot")
	}
	badge, ok := tt.Find("Target speed · 60")
	if !ok {
		t.Fatal("missing threshold pill")
	}
	// Crosshair X for the last point is at 0.975 * plot.W.
	crossX := int(math.Round(float64(plot.Bounds.X + 0.975*plot.Bounds.W)))
	if crossX < int(badge.X) || crossX > int(badge.X+badge.W) {
		t.Fatalf("expected last-point crosshair x=%d to lie inside badge %+v", crossX, badge)
	}
	img := tt.Image()
	// Verify no crosshair pixel pierces the threshold pill interior along crossX.
	for y := int(badge.Y) + 2; y < int(badge.Y+badge.H)-2; y++ {
		px := img.RGBAAt(crossX, y)
		if px.R == cursorCol.R && px.G == cursorCol.G && px.B == cursorCol.B {
			t.Fatalf("crosshair pixel %v pierced threshold pill at (%d,%d) inside %+v", px, crossX, y, badge)
		}
	}
}

func TestLineChartOLEDDimmedSeriesRemainsDiscernible(t *testing.T) {
	var s chart.LineChartState
	if err := s.Replace(chart.LineChartSnapshot{
		Points: []chart.LineChartPoint{
			{ID: "p0", Label: "08:00", X: 0},
			{ID: "p1", Label: "09:00", X: 1},
			{ID: "p2", Label: "10:00", X: 2},
		},
		Series: []chart.LineChartSeries{
			{ID: "s0", Label: "Sol", Values: []float64{80, 80, 80}},
			{ID: "s1", Label: "Orion", Values: []float64{30, 30, 30}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(blackApp)
		chart.LineChart(&s, chart.LineChartOptions{
			Label:  prop.Str("Multi OLED"),
			Height: 240,
			Range:  staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
		})
	}, 600, 360)
	tt.Frame()
	solBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "Sol")
	if !ok {
		t.Fatal("missing Sol legend toggle")
	}
	// Hover Sol legend so Orion becomes dimmed.
	tt.MoveTo(ui.Point{X: solBtn.Bounds.X + solBtn.Bounds.W/2, Y: solBtn.Bounds.Y + solBtn.Bounds.H/2})
	plot, _ := tt.AccessByRole(ui.RoleGroup, "Multi OLED")
	img := tt.Image()
	orionY := int(math.Round(float64(plot.Bounds.Y + plot.Bounds.H*0.7)))
	midX := int(plot.Bounds.X + plot.Bounds.W*0.5)
	maxSum := 0
	for dy := -3; dy <= 3; dy++ {
		px := img.RGBAAt(midX, orionY+dy)
		if sum := int(px.R) + int(px.G) + int(px.B); sum > maxSum {
			maxSum = sum
		}
	}
	// Old 0.75 mix against #000000 yielded sum ~104; brightened 0.48 mix yields sum > 180.
	if maxSum < 150 {
		t.Fatalf("dimmed OLED series line is too dark at (%d,%d): max RGB sum=%d, want >= 150", midX, orionY, maxSum)
	}
}

func TestPieChartLegendHoverSynchronizesCenterAndReadout(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{
		{ID: "sol", Label: "Sol", Value: 42},
		{ID: "orion", Label: "Orion", Value: 28},
		{ID: "terra", Label: "Terra", Value: 30},
	}}); err != nil {
		t.Fatal(err)
	}
	tt := newReducedPlotTester(t, func() {
		chart.PieChart(&s, chart.PieChartOptions{
			Label:       prop.Str("Model share"),
			Unit:        prop.Str("kToken"),
			Donut:       true,
			ShowTotal:   true,
			CenterLabel: prop.Str("Visible total"),
		})
	}, 540, 460)
	tt.SetLocale("en")
	if !tt.HasText("Visible total") || !tt.HasText("100") {
		t.Fatalf("expected resting total readout: %v", tt.Texts())
	}
	orionBtn, ok := tt.AccessByRole(ui.RoleToggleButton, "Orion")
	if !ok {
		t.Fatal("missing Orion legend button")
	}
	tt.MoveTo(ui.Point{X: orionBtn.Bounds.X + orionBtn.Bounds.W/2, Y: orionBtn.Bounds.Y + orionBtn.Bounds.H/2})
	if !tt.HasText("28") || !tt.HasText("kToken · 28.0%") {
		t.Fatalf("hovering Orion legend did not update donut center readout: %v", tt.Texts())
	}
	if !hasReadoutPair(tt, "Orion", "28 kToken") {
		t.Fatalf("hovering Orion legend did not update bottom readout strip: %v", tt.Texts())
	}
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Model share")
	if !ok || !strings.Contains(plot.Value, "Orion") || !strings.Contains(plot.Value, "28.0%") {
		t.Fatalf("hovering Orion legend did not update accessible value: %+v", plot)
	}
	// Leaving legend restores resting total.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if !tt.HasText("Visible total") || !tt.HasText("100") {
		t.Fatalf("leaving legend did not restore total readout: %v", tt.Texts())
	}
}

func TestSparklineDeltaColorDecoupledAndOLEDBarContrast(t *testing.T) {
	t.Run("delta-color-uses-semantic-tokens", func(t *testing.T) {
		var posState, negState chart.SparklineState
		_ = posState.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "0", Value: 50}, {ID: "1", Value: 60}}})
		_ = negState.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{{ID: "0", Value: 60}, {ID: "1", Value: 50}}})
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tok := app.Tokens()
		tt := newReducedPlotTester(t, func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tok.Surface.Canvas), style.Padding(16), style.Gap(16)).Children(func() {
				// Accent line with positive delta must use Success.Text, not blue/gray.
				chart.Sparkline(&posState, chart.SparklineOptions{
					Label: prop.Str("Cache"), Change: prop.Str("+12.5%"), Tone: staticTone(chart.SparklineAccent),
				})
				// Warning line with negative delta must use Danger.Text, not warning amber.
				chart.Sparkline(&negState, chart.SparklineOptions{
					Label: prop.Str("Latency"), Change: prop.Str("-14.0%"), Tone: staticTone(chart.SparklineWarning),
				})
			})
		}, 420, 320)
		tt.Frame()
		posRect, okPos := tt.Find("+12.5%")
		negRect, okNeg := tt.Find("-14.0%")
		if !okPos || !okNeg {
			t.Fatalf("missing delta texts: pos=%v neg=%v", okPos, okNeg)
		}
		img := tt.Image()
		hasColorNear := func(r ui.Rect, want style.Color) bool {
			for y := int(r.Y); y <= int(r.Y+r.H); y++ {
				for x := int(r.X); x <= int(r.X+r.W); x++ {
					px := img.RGBAAt(x, y)
					if absDiffU8(px.R, want.R) <= 24 && absDiffU8(px.G, want.G) <= 24 && absDiffU8(px.B, want.B) <= 24 {
						return true
					}
				}
			}
			return false
		}
		if !hasColorNear(posRect, tok.Status.Success.Text) {
			t.Fatalf("positive delta +12.5%% did not render with Status.Success.Text %v", tok.Status.Success.Text)
		}
		if !hasColorNear(negRect, tok.Status.Danger.Text) {
			t.Fatalf("negative delta -14.0%% did not render with Status.Danger.Text %v", tok.Status.Danger.Text)
		}
	})

	t.Run("oled-bar-contrast", func(t *testing.T) {
		var s chart.SparklineState
		_ = s.Replace(chart.SparklineSnapshot{Points: []chart.SparklinePoint{
			{ID: "0", Label: "D1", Value: 80},
			{ID: "1", Label: "D2", Value: 100},
			{ID: "2", Label: "D3", Value: 90},
		}})
		blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
		tok := blackApp.Tokens()
		tt := newReducedPlotTester(t, func() {
			theme.AdoptAppearance(blackApp)
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tok.Surface.Canvas), style.Padding(16)).Children(func() {
				chart.Sparkline(&s, chart.SparklineOptions{
					Label: prop.Str("Daily"), Kind: chart.SparklineBar, Tone: staticTone(chart.SparklineAccent), Height: 60,
				})
			})
		}, 320, 180)
		tt.Frame()
		s.Inspect("1")
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Daily")
		if !ok {
			t.Fatal("missing bar sparkline plot")
		}
		img := tt.Image()
		// First bar (unselected while bar 1 is inspected) should still be clearly legible on OLED black.
		bar0X := int(plot.Bounds.X + plot.Bounds.W/6)
		barMidY := int(plot.Bounds.Y + plot.Bounds.H*0.55)
		px := img.RGBAAt(bar0X, barMidY)
		lum := theme.RelativeLuminance(style.RGB(px.R, px.G, px.B))
		if lum < 0.08 {
			t.Fatalf("OLED unselected sparkline bar too dim at (%d,%d): px=%v lum=%.3f", bar0X, barMidY, px, lum)
		}
	})
}

func TestChartFloatingReadoutAvoidsHoveredAnchorAndStaysInBounds(t *testing.T) {
	t.Run("line-chart-avoids-peak-anchor-and-bounds", func(t *testing.T) {
		var s chart.LineChartState
		if err := s.Replace(chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "p0", Label: "08:00", X: 0},
				{ID: "p1", Label: "09:00", X: 1},
				{ID: "p2", Label: "10:00", X: 2},
				{ID: "p3", Label: "11:00", X: 3},
				{ID: "p4", Label: "12:00", X: 4},
			},
			Series: []chart.LineChartSeries{
				{ID: "s0", Label: "Sol", Values: []float64{20, 95, 92, 88, 25}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt := newReducedPlotTester(t, func() {
			chart.LineChart(&s, chart.LineChartOptions{
				Label:  prop.Str("Peak Line"),
				Height: 240,
				Range:  staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
			})
		}, 520, 360)
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Peak Line")
		if !ok {
			t.Fatal("missing plot")
		}
		r := plot.Bounds
		for i, id := range []string{"p0", "p1", "p2", "p3", "p4"} {
			s.Inspect(id)
			tt.Frame()
			panel, ok := tt.AccessByRole(ui.RoleScroll, "")
			if !ok {
				t.Fatalf("point %s: missing floating readout panel", id)
			}
			pb := panel.Bounds
			if pb.X < r.X-0.5 || pb.Y < r.Y-0.5 || pb.X+pb.W > r.X+r.W+0.5 || pb.Y+pb.H > r.Y+r.H+0.5 {
				t.Fatalf("point %s: readout %+v escaped plot bounds %+v", id, pb, r)
			}
			// Compute hovered anchor point in screen coordinates.
			xFrac := float32(0.025 + 0.95*float64(i)/4.0)
			yVal := []float64{20, 95, 92, 88, 25}[i]
			ax := r.X + xFrac*r.W
			ay := r.Y + float32(1-yVal/100)*r.H
			anchorBox := ui.Rect{X: ax - 6, Y: ay - 6, W: 12, H: 12}
			if pb.X < anchorBox.X+anchorBox.W && anchorBox.X < pb.X+pb.W && pb.Y < anchorBox.Y+anchorBox.H && anchorBox.Y < pb.Y+pb.H {
				t.Fatalf("point %s: readout %+v occluded hovered anchor %+v", id, pb, anchorBox)
			}
		}
	})

	t.Run("line-chart-flips-to-clear-opposite-side-when-preferred-side-covered-by-curve", func(t *testing.T) {
		var s chart.LineChartState
		// Preferred side for p2 (x≈0.4) is right, where two series span both top (95) and bottom (5),
		// leaving the right side covered while the left side (p0, p1 at mid ~50) has clean top/bottom space.
		if err := s.Replace(chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "p0", Label: "08:00", X: 0},
				{ID: "p1", Label: "09:00", X: 1},
				{ID: "p2", Label: "10:00", X: 2},
				{ID: "p3", Label: "11:00", X: 3},
				{ID: "p4", Label: "12:00", X: 4},
				{ID: "p5", Label: "13:00", X: 5},
			},
			Series: []chart.LineChartSeries{
				{ID: "high", Label: "High", Values: []float64{50, 50, 50, 95, 95, 95}},
				{ID: "low", Label: "Low", Values: []float64{50, 50, 50, 5, 5, 5}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt := newReducedPlotTester(t, func() {
			chart.LineChart(&s, chart.LineChartOptions{
				Label:  prop.Str("Flip Line"),
				Height: 240,
				Range:  staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
			})
		}, 680, 360)
		tt.Frame()
		// Inspect p2 (x = 0.025 + 0.95*2/5 = 0.405 < 0.5, so default preferred side is right).
		s.Inspect("p2")
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Flip Line")
		if !ok {
			t.Fatal("missing plot")
		}
		panel, ok := tt.AccessByRole(ui.RoleScroll, "")
		if !ok {
			t.Fatal("missing floating readout panel")
		}
		anchorX := plot.Bounds.X + float32(0.025+0.95*2.0/5.0)*plot.Bounds.W
		if panel.Bounds.X+panel.Bounds.W > anchorX {
			t.Fatalf("expected readout to flip left away from curve-covered right side: panel=%+v anchorX=%.1f plot=%+v", panel.Bounds, anchorX, plot.Bounds)
		}
	})

	t.Run("bar-chart-prefers-clearer-side-over-tall-neighbor", func(t *testing.T) {
		var s chart.BarChartState
		if err := s.Replace(chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: "c0", Label: "Mon"},
				{ID: "c1", Label: "Tue"},
				{ID: "c2", Label: "Wed"},
				{ID: "c3", Label: "Thu"},
				{ID: "c4", Label: "Fri"},
			},
			Series: []chart.BarChartSeries{
				// Tall bars on the right (Thu, Fri), low bars on the left (Mon, Tue).
				{ID: "s0", Label: "Tokens", Values: []float64{10, 12, 40, 98, 96}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		tt := newReducedPlotTester(t, func() {
			chart.BarChart(&s, chart.BarChartOptions{
				Label:  prop.Str("Bars"),
				Height: 240,
				Range:  staticRange(&chart.LineChartRange{Min: 0, Max: 100}),
			})
		}, 680, 380)
		tt.Frame()
		s.Inspect("c2")
		tt.Frame()
		plot, ok := tt.AccessByRole(ui.RoleGroup, "Bars")
		if !ok {
			t.Fatal("missing bar plot")
		}
		valRect, ok := tt.Find("40")
		if !ok {
			t.Fatalf("missing bar readout value: %v", tt.Texts())
		}
		centerX := plot.Bounds.X + plot.Bounds.W*0.5
		if valRect.X+valRect.W/2 > centerX {
			t.Fatalf("expected readout to flip left away from tall right-side bars: val=%+v centerX=%.1f", valRect, centerX)
		}
	})
}

func absDiffU8(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}
