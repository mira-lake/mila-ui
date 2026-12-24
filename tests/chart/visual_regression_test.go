package chart_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPieChartDonutDarkHasNoBlackOutline(t *testing.T) {
	var s chart.PieChartState
	if err := s.Replace(chart.PieChartSnapshot{Items: []chart.PieChartItem{
		{ID: "a", Label: "Sol", Value: 42},
		{ID: "b", Label: "Orion", Value: 28},
		{ID: "c", Label: "Terra", Value: 18},
		{ID: "d", Label: "Luna", Value: 12},
	}}); err != nil {
		t.Fatal(err)
	}
	darkTheme := theme.Theme(true)
	tok := theme.TokensFor(darkTheme)
	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(darkTheme)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tok.Surface.Base), style.Padding(16)).Children(func() {
			chart.PieChart(&s, chart.PieChartOptions{
				Label:  prop.Str("Composition"),
				Donut:  true,
				Height: 260,
			})
		})
	}, 520, 420)
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Composition")
	if !ok {
		t.Fatal("missing pie plot group")
	}
	img := tt.Image()
	bg := color.RGBA{R: tok.Surface.Base.R, G: tok.Surface.Base.G, B: tok.Surface.Base.B, A: 255}
	bgSum := int(bg.R) + int(bg.G) + int(bg.B)
	for y := int(plot.Bounds.Y); y < int(plot.Bounds.Y+plot.Bounds.H); y++ {
		for x := int(plot.Bounds.X); x < int(plot.Bounds.X+plot.Bounds.W); x++ {
			px := img.RGBAAt(x, y)
			if int(px.R)+int(px.G)+int(px.B) < bgSum-2 {
				t.Fatalf("donut painted darker-than-surface pixel %v at (%d,%d) against surface %v", px, x, y, bg)
			}
		}
	}
}

func TestBarChartTargetLinePixelSnappedAndLegendPresent(t *testing.T) {
	var s chart.BarChartState
	if err := s.Replace(chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "q1", Label: "Q1"},
			{ID: "q2", Label: "Q2"},
			{ID: "q3", Label: "Q3"},
			{ID: "q4", Label: "Q4"},
		},
		Series: []chart.BarChartSeries{
			{ID: "rev", Label: "Actual", Values: []float64{62, 74, 81, 68}},
		},
		Targets: []chart.BarChartTarget{
			{CategoryID: "q1", Value: 75},
			{CategoryID: "q2", Value: 75},
			{CategoryID: "q3", Value: 75},
			{CategoryID: "q4", Value: 75},
		},
	}); err != nil {
		t.Fatal(err)
	}
	darkTheme := theme.Theme(true)
	tok := theme.TokensFor(darkTheme)
	threshRGBA := color.RGBA{R: tok.Chart.Threshold.R, G: tok.Chart.Threshold.G, B: tok.Chart.Threshold.B, A: 255}
	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(darkTheme)
		chart.BarChart(&s, chart.BarChartOptions{
			Label:  prop.Str("Quarterly Output"),
			Height: 243,
		})
	}, 560, 360)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("目标") {
		t.Fatalf("bar chart with targets missing target legend item: texts=%v", tt.Texts())
	}
	img := tt.Image()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Quarterly Output")
	if !ok {
		t.Fatal("missing bar plot")
	}
	// Sample vertical thickness of the target marker at the center of each category column.
	var heights []int
	for idx := range 4 {
		cx := int(plot.Bounds.X + plot.Bounds.W*(float32(idx)+0.5)/4)
		count := 0
		for y := int(plot.Bounds.Y); y < int(plot.Bounds.Y+plot.Bounds.H); y++ {
			if img.RGBAAt(cx, y) == threshRGBA {
				count++
			}
		}
		if count == 0 {
			t.Fatalf("missing target bar pixels at column %d (x=%d)", idx, cx)
		}
		heights = append(heights, count)
	}
	for i := 1; i < len(heights); i++ {
		if heights[i] != heights[0] || heights[i] != 2 {
			t.Fatalf("target bars had uneven or non-2px thickness across columns: %v", heights)
		}
	}
}

func TestBarChartMissingAndZeroWithTarget(t *testing.T) {
	var s chart.BarChartState
	data := barData()
	data.Targets = []chart.BarChartTarget{{CategoryID: "c", Label: "Goal", Value: 12}}
	if err := s.Replace(data); err != nil {
		t.Fatal(err)
	}
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := newReducedPlotTester(t, func() {
		theme.AdoptAppearance(black)
		chart.BarChart(&s, chart.BarChartOptions{Label: prop.Str("Usage plot")})
	}, 640, 420)
	target, ok := tt.AccessNamed("Goal: 12")
	if !ok {
		t.Fatal("missing target")
	}
	r := target.Bounds
	plot, _ := tt.AccessByRole(ui.RoleGroup, "Usage plot")
	zero, ok := tt.AccessNamed("Second, Usage: 0")
	if !ok {
		t.Fatal("missing zero mark")
	}
	x, y := int(r.X+r.W/4), int((r.Y+plot.Bounds.Y+plot.Bounds.H)/2)
	before := tt.Image().RGBAAt(x, y)
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y})
	if !hasReadoutPair(tt, "Usage", "缺测") || !hasReadoutPair(tt, "Goal", "12") {
		t.Fatalf("missing reading or target: %v", tt.Texts())
	}
	img := tt.Image()
	if after := img.RGBAAt(x, y); before != after {
		t.Fatalf("empty category filled on hover: %v -> %v", before, after)
	}
	bottom := int(plot.Bounds.Y+plot.Bounds.H) - 1
	if img.RGBAAt(int(zero.Bounds.Center().X), bottom) == img.RGBAAt(x, bottom) {
		t.Fatal("zero hairline indistinguishable from missing data at the baseline")
	}
}

func TestAreaChartOverlayOLEDGraduallyFadesToTransparent(t *testing.T) {
	var s chart.AreaChartState
	if err := s.Replace(chart.AreaChartSnapshot{
		Points: []chart.AreaChartPoint{
			{ID: "p1", X: 0, Label: "Mon"},
			{ID: "p2", X: 1, Label: "Tue"},
			{ID: "p3", X: 2, Label: "Wed"},
			{ID: "p4", X: 3, Label: "Thu"},
		},
		Series: []chart.AreaChartSeries{
			{ID: "s1", Label: "One", Values: []float64{80, 82, 84, 80}},
			{ID: "s2", Label: "Two", Values: []float64{70, 72, 74, 70}},
			{ID: "s3", Label: "Three", Values: []float64{60, 62, 64, 60}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := newReducedPlotTester(t, func() {
		c := ui.Current()
		c.SetTheme(blackApp.Theme)
		chart.AreaChart(&s, chart.AreaChartOptions{
			LineChartOptions: chart.LineChartOptions{
				Label:  prop.Str("OLED Overlay"),
				Height: 240,
			},
			Mode: chart.AreaOverlay,
		})
	}, 520, 360)
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "OLED Overlay")
	if !ok {
		t.Fatal("missing area plot")
	}
	img := tt.Image()
	midX := int(plot.Bounds.X + plot.Bounds.W/2)
	// Near the baseline (bottom of plot), overlaid fills should fade near pure black.
	bottomY := int(plot.Bounds.Y+plot.Bounds.H) - 6
	bottomPx := img.RGBAAt(midX, bottomY)
	if int(bottomPx.R)+int(bottomPx.G)+int(bottomPx.B) > 48 {
		t.Fatalf("OLED overlaid area fill did not fade toward black near baseline at (%d,%d): got=%v", midX, bottomY, bottomPx)
	}
}
