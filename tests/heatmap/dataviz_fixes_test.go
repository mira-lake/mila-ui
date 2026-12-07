package heatmap_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestActivityHeatmapClickThenLeaveGridDismissesTooltip(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	if err := s.Replace("2025-01-01", "2025-01-31", []heatmap.HeatmapDay{
		{Date: "2025-01-05", Value: 7},
	}); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(false))
		ui.Column(c).Fill().Padding(24).Background(c.Theme().Background).Children(func() {
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{
				Label:        "Activity",
				ReduceMotion: true,
			})
		})
	}, 640, 300)

	cell, ok := tt.AccessByRole(ui.RoleButton, "2025-01-05 · 7")
	if !ok {
		t.Fatal("target cell missing")
	}
	cx, cy := cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2
	// Click focuses the cell via pointer (not keyboard).
	tt.ClickAt(cx, cy)
	if s.Selected != "2025-01-05" {
		t.Fatalf("clicking cell did not select it: %q", s.Selected)
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "2025-01-05 · 7"); !ok {
		t.Fatal("expected tooltip while pointer is over clicked cell")
	}

	// Leaving the grid must dismiss the tooltip cleanly instead of lingering on the focused cell.
	tt.Move(600, 270)
	tt.Advance(120 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tooltip lingered after pointer left heatmap grid following click")
	}
}

func TestActivityHeatmapTopRowNearTopEdgeFlipsTooltipBelowMonths(t *testing.T) {
	var s heatmap.ActivityHeatmapState
	if err := s.Replace("2025-01-01", "2025-03-31", []heatmap.HeatmapDay{
		{Date: "2025-01-05", Value: 12},
	}); err != nil {
		t.Fatal(err)
	}
	// Place the heatmap inside a scrolled container so its month header sits right near the top edge (y ≈ 0).
	var scroll ui.ScrollState
	scroll.Y = 58
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(false))
		ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() {
			ui.Column(c).FillWidth().Padding(0, 16, 200, 16).Children(func() {
				heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{
					Label:        "Activity",
					CellSize:     14,
					ReduceMotion: true,
				})
			})
		})
	}, 640, 260)
	tt.SetLocale("en")
	tt.Frame()

	// 2025-01-05 is a Sunday (row 0, top row).
	cell, ok := tt.AccessByRole(ui.RoleButton, "2025-01-05 · 12")
	if !ok {
		t.Fatal("missing top-row cell")
	}
	month, ok := tt.Find("Jan")
	if !ok {
		t.Fatal("missing Jan month label")
	}
	tt.Move(cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "2025-01-05 · 12")
	if !ok {
		t.Fatal("tooltip did not appear on top-row hover")
	}
	// Tooltip must NOT overlap the month header and must flip below the top-row cell.
	overlapsMonth := tip.Bounds.X < month.X+month.W && month.X < tip.Bounds.X+tip.Bounds.W &&
		tip.Bounds.Y < month.Y+month.H && month.Y < tip.Bounds.Y+tip.Bounds.H
	if overlapsMonth {
		t.Fatalf("tooltip %+v overlapped month header %+v", tip.Bounds, month)
	}
	if tip.Bounds.Y < cell.Bounds.Y+cell.Bounds.H {
		t.Fatalf("expected tooltip %+v to flip below top-row cell %+v when near top edge", tip.Bounds, cell.Bounds)
	}
}

func TestActivityHeatmapDarkAndOLEDLevel1DistinctFromLevel0(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode themeui.AppearanceMode
	}{
		{"dark", themeui.AppearanceDark},
		{"oled", themeui.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := themeui.NewAppearance(themeui.AppearanceOptions{Mode: tc.mode})
			var s heatmap.ActivityHeatmapState
			// Peak = 20, thresholds = {5, 10, 15} -> value 2 is level 1, value 0 is level 0.
			if err := s.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{
				{Date: "2025-01-02", Value: 2},
				{Date: "2025-01-03", Value: 20},
			}); err != nil {
				t.Fatal(err)
			}
			tt := ui.NewTester(func(c *ui.Context) {
				themeui.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Children(func() {
					heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{
						CellSize:     16,
						ReduceMotion: true,
					})
				})
			}, 480, 260)
			tt.Move(2, 2)
			tt.Frame()

			c0, ok0 := tt.Find("2025-01-01 · 0")
			c1, ok1 := tt.Find("2025-01-02 · 2")
			if !ok0 || !ok1 {
				t.Fatalf("missing cells: ok0=%t ok1=%t", ok0, ok1)
			}
			img := tt.Image()
			px0 := img.RGBAAt(int(c0.X+c0.W/2), int(c0.Y+c0.H/2))
			px1 := img.RGBAAt(int(c1.X+c1.W/2), int(c1.Y+c1.H/2))
			col0 := ui.RGB(px0.R, px0.G, px0.B)
			col1 := ui.RGB(px1.R, px1.G, px1.B)
			ratio := themeui.ContrastRatio(col1, col0)
			if ratio < 1.8 {
				t.Fatalf("%s: level-1 cell %v not sufficiently distinct from level-0 cell %v (contrast=%.2f, want >= 1.8)", tc.name, px1, px0, ratio)
			}
		})
	}
}
