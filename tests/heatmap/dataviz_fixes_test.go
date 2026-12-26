package heatmap_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestActivityHeatmapClickThenLeaveGridDismissesTooltip(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-01-31", []heatmap.HeatmapDay{
		{Date: "2025-01-05", Value: 7},
	}); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		tok := themeui.TokensOf()
		ui.Column().Style(s.Dynamic(func() s.Attr {
			return s.Of(s.Size(s.Fill), s.Padding(24), s.Background(tok.Get().Surface.Canvas))
		})).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				Label: prop.Str("Activity"),
			})
		})
	}, testkit.WithSize(640, 300), testkit.WithMode(themeui.AppearanceLight), testkit.WithReduceMotion(true))

	cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-05 · 7")
	if !ok {
		t.Fatal("target cell missing")
	}
	pt := ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2}
	// Click focuses the cell via pointer (not keyboard).
	h.ClickAt(pt)
	if st.Selected != "2025-01-05" {
		t.Fatalf("clicking cell did not select it: %q", st.Selected)
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, "2025-01-05 · 7"); !ok {
		t.Fatal("expected tooltip while pointer is over clicked cell")
	}

	// Leaving the grid must dismiss the tooltip cleanly instead of lingering on the focused cell.
	h.MoveTo(ui.Point{X: 600, Y: 270})
	h.Advance(120 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tooltip lingered after pointer left heatmap grid following click")
	}
}

func TestActivityHeatmapTopRowNearTopEdgeFlipsTooltipBelowMonths(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-03-31", []heatmap.HeatmapDay{
		{Date: "2025-01-05", Value: 12},
	}); err != nil {
		t.Fatal(err)
	}
	st.SetCellSize(14)
	// Place the heatmap inside a scrolled container so its month header sits right near the top edge (y ≈ 0).
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(scroll).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 16, 200, 16)).Children(func() {
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
					Label: prop.Str("Activity"),
				})
			})
		})
	}, testkit.WithSize(640, 260), testkit.WithMode(themeui.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	scroll.ScrollTo(0, 58)
	h.Frame()

	// 2025-01-05 is a Sunday (row 0, top row).
	cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-05 · 12")
	if !ok {
		t.Fatal("missing top-row cell")
	}
	month, ok := h.Find("Jan")
	if !ok {
		t.Fatal("missing Jan month label")
	}
	h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
	tip, ok := h.AccessByRole(ui.RoleTooltip, "2025-01-05 · 12")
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
			var st heatmap.ActivityHeatmapState
			// Peak = 20, thresholds = {5, 10, 15} -> value 2 is level 1, value 0 is level 0.
			if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{
				{Date: "2025-01-02", Value: 2},
				{Date: "2025-01-03", Value: 20},
			}); err != nil {
				t.Fatal(err)
			}
			st.SetCellSize(16)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
				})
			}, testkit.WithSize(480, 260), testkit.WithMode(tc.mode), testkit.WithReduceMotion(true))
			h.MoveTo(ui.Point{X: 2, Y: 2})
			h.Frame()

			c0, ok0 := h.Find("2025-01-01 · 0")
			c1, ok1 := h.Find("2025-01-02 · 2")
			if !ok0 || !ok1 {
				t.Fatalf("missing cells: ok0=%t ok1=%t", ok0, ok1)
			}
			img := h.Image()
			px0 := img.RGBAAt(int(c0.X+c0.W/2), int(c0.Y+c0.H/2))
			px1 := img.RGBAAt(int(c1.X+c1.W/2), int(c1.Y+c1.H/2))
			col0 := s.RGB(px0.R, px0.G, px0.B)
			col1 := s.RGB(px1.R, px1.G, px1.B)
			ratio := themeui.ContrastRatio(col1, col0)
			if ratio < 1.8 {
				t.Fatalf("%s: level-1 cell %v not sufficiently distinct from level-0 cell %v (contrast=%.2f, want >= 1.8)", tc.name, px1, px0, ratio)
			}
		})
	}
}

func TestActivityHeatmapCustomEqualBackgroundSurfaceHasNoSpuriousZeroOutline(t *testing.T) {
	for _, tc := range []struct {
		name string
		dark bool
		bg   s.Color
	}{
		{"light-equal-bg-surface", false, s.RGB(244, 243, 238)},
		{"dark-equal-bg-surface", true, s.RGB(30, 30, 32)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var custom ui.Theme
			if tc.dark {
				custom = *ui.DarkTheme()
			} else {
				custom = *ui.LightTheme()
			}
			custom.Background = tc.bg
			custom.Surface = tc.bg
			// Give Border a high-contrast color so any spurious Hairline outline stands out unmistakably.
			custom.Border = s.RGB(220, 40, 40)

			var st heatmap.ActivityHeatmapState
			if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{
				{Date: "2025-01-02", Value: 2},
				{Date: "2025-01-03", Value: 20},
			}); err != nil {
				t.Fatal(err)
			}
			st.SetCellSize(16)
			thSig := ui.NewSignal(&custom)
			h := testkit.New(t, func() {
				ui.Themed(thSig).Style(s.Size(s.Fill)).Children(func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Background(custom.Background)).Children(func() {
						heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
							ShowLegend: true,
						})
					})
				})
			}, testkit.WithSize(480, 260), testkit.WithReduceMotion(true))
			h.MoveTo(ui.Point{X: 2, Y: 2})
			h.Frame()

			c0, ok0 := h.Find("2025-01-01 · 0")
			if !ok0 {
				t.Fatal("missing zero-level cell")
			}
			img := h.Image()
			for y := int(c0.Y); y < int(c0.Y+c0.H); y++ {
				for x := int(c0.X); x < int(c0.X+c0.W); x++ {
					px := img.RGBAAt(x, y)
					if px.R != tc.bg.R || px.G != tc.bg.G || px.B != tc.bg.B {
						t.Fatalf("%s: non-black zero cell drew spurious outline pixel %v at (%d,%d), want uniform background %v",
							tc.name, px, x, y, tc.bg)
					}
				}
			}
		})
	}
}
