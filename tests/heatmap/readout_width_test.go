package heatmap_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func heatmapRectsOverlap(a, b ui.Rect) bool {
	return a.W > 0 && a.H > 0 && b.W > 0 && b.H > 0 &&
		a.X < b.X+b.W && b.X < a.X+a.W &&
		a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func quarterHeatmapDays(labelSuffix string) []heatmap.HeatmapDay {
	start, _ := time.Parse(time.DateOnly, "2025-09-01")
	end, _ := time.Parse(time.DateOnly, "2025-11-30")
	days := make([]heatmap.HeatmapDay, 0, 91)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		key := d.Format(time.DateOnly)
		val := 10.0
		if key == "2025-11-30" {
			val = 4
		}
		days = append(days, heatmap.HeatmapDay{
			Date:  key,
			Value: val,
			Label: fmt.Sprintf("%s · %.0f %s", key, val, labelSuffix),
		})
	}
	return days
}

func TestActivityHeatmapReadoutShrinkWrapsContent(t *testing.T) {
	var state heatmap.ActivityHeatmapState
	state.SetCellSize(14)
	if err := state.Replace("2025-01-01", "2025-01-03", []heatmap.HeatmapDay{
		{Date: "2025-01-01", Value: 2},
		{Date: "2025-01-02", Value: 7},
		{Date: "2025-01-03", Value: 4},
	}); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		heatmap.ActivityHeatmap(&state, heatmap.ActivityHeatmapOptions{
			Label: prop.Str("Activity"),
		})
	}, testkit.WithSize(480, 260), testkit.WithReduceMotion(true))
	h.Frame()
	cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-02 · 7")
	if !ok {
		t.Fatal("missing heatmap cell")
	}
	h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
	h.Frame()
	tip, ok := h.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7")
	if !ok {
		t.Fatal("hovering heatmap cell did not show readout tooltip")
	}
	if tip.Bounds.W >= 180 {
		t.Fatalf("heatmap readout tooltip kept overly wide fixed width %.1f for short label", tip.Bounds.W)
	}
	if tip.Bounds.W < 60 {
		t.Fatalf("heatmap readout tooltip collapsed too narrowly: %.1f", tip.Bounds.W)
	}
}

func TestActivityHeatmapReadoutAvoidsHeaderMonthsAndHotspot(t *testing.T) {
	assertClear := func(t *testing.T, h *testkit.Harness, tip, cell ui.Rect, winW, winH float32) {
		t.Helper()
		if tip.X < -0.5 || tip.X+tip.W > winW+0.5 || tip.Y < -0.5 || tip.Y+tip.H > winH+0.5 {
			t.Fatalf("readout %+v escaped viewport %.0fx%.0f", tip, winW, winH)
		}
		for _, text := range []string{"904", "activities · 2025", "Sep", "Oct", "Nov"} {
			if r, ok := h.Find(text); ok && heatmapRectsOverlap(tip, r) {
				t.Fatalf("readout %+v overlapped %q %+v", tip, text, r)
			}
		}
		if heatmapRectsOverlap(tip, cell) {
			t.Fatalf("readout %+v overlapped hovered cell %+v", tip, cell)
		}
	}
	mountQuarter := func(t *testing.T, suffix string, winW, winH, maxW float32) (*heatmap.ActivityHeatmapState, *testkit.Harness) {
		t.Helper()
		var st heatmap.ActivityHeatmapState
		st.SetCellSize(9)
		if err := st.Replace("2025-09-01", "2025-11-30", quarterHeatmapDays(suffix)); err != nil {
			t.Fatal(err)
		}
		h := testkit.New(t, func() {
			padY, padX := float32(48), float32(24)
			if maxW == 0 {
				padY, padX = 16, 8
			}
			ui.Column().Style(s.Width(s.Fill), s.Padding(padY, padX), s.Align(s.Center)).Children(func() {
				col := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
				if maxW > 0 {
					col.Style(s.MaxWidth(maxW))
				}
				col.Children(func() {
					heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
						Label: prop.Str("Activity heatmap"), Unit: prop.Str("activities · 2025"), ShowLegend: true,
					})
				})
			})
		}, testkit.WithSize(winW, winH), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		return &st, h
	}

	for _, tc := range []struct {
		name       string
		suffix     string
		winW, winH float32
		maxW       float32
		singleLine bool
		labels     []string
	}{
		{
			name: "side-room-single-line", suffix: "activities", winW: 960, winH: 400, maxW: 212, singleLine: true,
			labels: []string{"2025-11-30 · 4 activities", "2025-09-01 · 10 activities", "2025-11-29 · 10 activities"},
		},
		{
			name: "narrow-window-wrapped", suffix: "activities logged", winW: 196, winH: 320, maxW: 0,
			labels: []string{"2025-09-07 · 10 activities logged", "2025-09-06 · 10 activities logged"},
		},
		{
			name: "long-label-wide-window", suffix: "recorded workspace activities completed", winW: 960, winH: 400, maxW: 212,
			labels: []string{
				"2025-11-30 · 4 recorded workspace activities completed",
				"2025-09-01 · 10 recorded workspace activities completed",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, h := mountQuarter(t, tc.suffix, tc.winW, tc.winH, tc.maxW)
			for _, label := range tc.labels {
				cell, ok := h.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing cell %q", label)
				}
				h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
				h.Frame()
				tip, ok := h.AccessByRole(ui.RoleTooltip, label)
				if !ok {
					t.Fatalf("missing readout for %q", label)
				}
				if tc.singleLine && tip.Bounds.H > 36 {
					t.Fatalf("%q wrapped unexpectedly: %+v", label, tip.Bounds)
				}
				assertClear(t, h, tip.Bounds, cell.Bounds, tc.winW, tc.winH)
				if st.Selected != "" {
					t.Fatalf("hovering %q altered selection %q", label, st.Selected)
				}
			}
			if tc.maxW == 0 {
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyEnd)
				h.Frame()
				const endLabel = "2025-11-30 · 4 activities logged"
				endCell, ok1 := h.AccessByRole(ui.RoleButton, endLabel)
				tip, ok2 := h.AccessByRole(ui.RoleTooltip, endLabel)
				if !ok1 || !ok2 {
					t.Fatalf("missing final cell/readout after End key: cell=%v tip=%v", ok1, ok2)
				}
				assertClear(t, h, tip.Bounds, endCell.Bounds, tc.winW, tc.winH)
			}
		})
	}

	t.Run("equal-length-range-shift-updates-focused-readout-column", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		st.SetCellSize(14)
		if err := st.Replace("2025-02-02", "2025-05-03", []heatmap.HeatmapDay{{Date: "2025-03-15", Value: 6}}); err != nil {
			t.Fatal(err)
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity heatmap"), Unit: prop.Str("runs")})
			})
		}, testkit.WithSize(720, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		if err := h.Focus("2025-03-15 · 6"); err != nil {
			t.Fatal(err)
		}
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyUp)
		h.Frame()
		beforeCell, _ := h.AccessByRole(ui.RoleButton, "2025-03-15 · 6")
		beforeTip, ok := h.AccessByRole(ui.RoleTooltip, "2025-03-15 · 6")
		if !ok {
			t.Fatal("missing initial focused readout")
		}

		// Shift equal-length window 5 weeks earlier so 2025-03-15 moves 5 columns right without scroll/resize.
		if err := st.Replace("2024-12-29", "2025-03-29", []heatmap.HeatmapDay{{Date: "2025-03-15", Value: 6}}); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		afterCell, ok1 := h.AccessByRole(ui.RoleButton, "2025-03-15 · 6")
		afterTip, ok2 := h.AccessByRole(ui.RoleTooltip, "2025-03-15 · 6")
		if !ok1 || !ok2 {
			t.Fatalf("missing shifted cell/readout: cell=%v tip=%v", ok1, ok2)
		}
		cellShift := afterCell.Bounds.X - beforeCell.Bounds.X
		tipShift := afterTip.Bounds.X - beforeTip.Bounds.X
		if cellShift < 60 || tipShift < cellShift-16 {
			t.Fatalf("readout stayed on stale column: cellShift=%.1f tipShift=%.1f (beforeTip=%+v afterTip=%+v)",
				cellShift, tipShift, beforeTip.Bounds, afterTip.Bounds)
		}
	})
}
