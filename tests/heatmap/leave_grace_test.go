package heatmap_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func regionHasNonBackground(h *testkit.Harness, rect ui.Rect, bg color.RGBA) bool {
	img := h.Image()
	b := img.Bounds()
	x0 := max(b.Min.X, int(rect.X)+2)
	x1 := min(b.Max.X, int(rect.X+rect.W)-2)
	y0 := max(b.Min.Y, int(rect.Y)+2)
	y1 := min(b.Max.Y, int(rect.Y+rect.H)-2)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != bg {
				return true
			}
		}
	}
	return false
}

func TestActivityHeatmapReadoutLeaveGraceAndExitFade(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-01-31", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 7}}); err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		tok := themeui.TokensOf()
		ui.Column().Style(s.Dynamic(func() s.Attr {
			return s.Of(s.Size(s.Fill), s.Padding(24), s.Background(tok.Get().Surface.Canvas))
		})).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
		})
	}, testkit.WithSize(640, 300), testkit.WithMode(themeui.AppearanceLight))
	// Let the initial sweep wave finish so FrameRequested reflects only the readout.
	h.Advance(time.Second)
	bg := h.Image().RGBAAt(630, 290)

	cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-02 · 7")
	if !ok {
		t.Fatal("target cell missing")
	}
	pt := ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2}
	h.MoveTo(pt)
	tip, ok := h.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7")
	if !ok {
		t.Fatal("hovering cell did not show readout")
	}

	// Leaving into empty gap/outside holds readout across the unified 80ms leave grace.
	h.MoveTo(ui.Point{X: 600, Y: 270})
	h.Advance(45 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7"); !ok {
		t.Fatal("readout disappeared before 80ms leave grace expired")
	}

	// Re-entering a cell during leave grace keeps the readout smoothly active.
	h.MoveTo(pt)
	h.Advance(120 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7"); !ok {
		t.Fatal("readout did not stay open on return within leave grace")
	}

	// Leaving past 80ms closes logically and enters the 110ms fade-out, then settles idle.
	h.MoveTo(ui.Point{X: 600, Y: 270})
	h.Advance(105 * time.Millisecond) // 80ms grace + 25ms into 110ms fade
	if _, ok := h.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7"); ok {
		t.Fatal("readout should be logically closed after 80ms leave grace")
	}
	if !regionHasNonBackground(h, tip.Bounds, bg) {
		t.Fatal("readout vanished abruptly instead of fading over 110ms")
	}
	h.Advance(140 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("readout stayed mounted after leave grace + 110ms exit fade")
	}
	if regionHasNonBackground(h, tip.Bounds, bg) {
		t.Fatal("readout left painted pixels after 110ms exit fade completed")
	}
	if testkit.MotionPending(h) {
		t.Fatal("heatmap kept requesting frames after readout exit settled")
	}
	h.AssertBudget("idle-after-readout-exit", testkit.Budget{
		Made:     testkit.AtMost(0),
		Measured: testkit.AtMost(0),
	}, func() {
		h.Advance(time.Second)
	})
	if testkit.MotionPending(h) {
		t.Fatal("idle heatmap requested frames after readout exit settled")
	}
}

func TestActivityHeatmapReadoutLeaveGraceEscapeWindowHiddenAndReducedMotion(t *testing.T) {
	t.Run("escape-and-window-hidden-clear-mid-grace", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		if err := st.Replace("2025-01-01", "2025-01-31", nil); err != nil {
			t.Fatal(err)
		}
		h := testkit.New(t, func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
		}, testkit.WithSize(640, 300), testkit.WithMode(themeui.AppearanceLight))
		h.Advance(time.Second)

		cell, _ := h.AccessByRole(ui.RoleButton, "2025-01-02 · 0")
		pt := ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2}
		h.MoveTo(pt)
		h.MoveTo(ui.Point{X: 600, Y: 270})
		h.Advance(40 * time.Millisecond)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("expected readout still held during leave grace")
		}
		h.Key(0, ui.KeyEscape)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("Escape during leave grace did not dismiss readout immediately")
		}

		// Re-hover, leave into grace, then hide window.
		h.MoveTo(pt)
		h.MoveTo(ui.Point{X: 600, Y: 270})
		h.Advance(40 * time.Millisecond)
		h.SetWindowHidden(true)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("window hidden during leave grace did not clear readout")
		}
		if testkit.MotionPending(h) {
			t.Fatal("window hidden left pending leave-grace timer")
		}
	})

	t.Run("reduced-motion-bridges-grace-and-skips-fade", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		if err := st.Replace("2025-01-01", "2025-01-31", nil); err != nil {
			t.Fatal(err)
		}
		h := testkit.New(t, func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
		}, testkit.WithSize(640, 300), testkit.WithMode(themeui.AppearanceLight), testkit.WithReduceMotion(true))

		cell, _ := h.AccessByRole(ui.RoleButton, "2025-01-02 · 0")
		h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
		h.MoveTo(ui.Point{X: 600, Y: 270})
		h.Advance(45 * time.Millisecond)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("reduced-motion readout dropped before 80ms leave grace")
		}
		h.Advance(45 * time.Millisecond) // 90ms total: past 80ms grace, immediate hide
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("reduced-motion readout stayed mounted past 80ms leave grace")
		}
		if testkit.MotionPending(h) {
			t.Fatal("reduced-motion readout left pending fade frames")
		}
	})
}

func TestActivityHeatmapStateSwapClearsReadoutGraceAndExitGhost(t *testing.T) {
	for _, tc := range []struct {
		name  string
		after time.Duration
	}{
		{name: "during-leave-grace", after: 40 * time.Millisecond},
		{name: "during-exit-fade", after: 105 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stateA, stateB heatmap.ActivityHeatmapState
			if err := stateA.Replace("2025-01-01", "2025-01-31", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 7}}); err != nil {
				t.Fatal(err)
			}
			if err := stateB.Replace("2025-06-01", "2025-06-30", []heatmap.HeatmapDay{{Date: "2025-06-02", Value: 3}}); err != nil {
				t.Fatal(err)
			}
			activeSig := ui.NewSignal(&stateA)
			h := testkit.New(t, func() {
				tok := themeui.TokensOf()
				ui.Column().Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Size(s.Fill), s.Padding(24), s.Background(tok.Get().Surface.Canvas))
				})).Children(func() {
					ui.DynamicOn(activeSig.Get, func(st *heatmap.ActivityHeatmapState) {
						heatmap.ActivityHeatmap(st, heatmap.ActivityHeatmapOptions{
							Label: prop.Str("Activity"),
						})
					})
				})
			}, testkit.WithSize(640, 300), testkit.WithMode(themeui.AppearanceLight))
			h.Advance(time.Second)
			bg := h.Image().RGBAAt(630, 290)

			cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-02 · 7")
			if !ok {
				t.Fatal("stateA cell missing")
			}
			h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
			tip, ok := h.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7")
			if !ok {
				t.Fatal("stateA readout missing")
			}

			// Move off grid into leave grace or exit fade, then swap state pointer in the same slot.
			h.MoveTo(ui.Point{X: 600, Y: 270})
			h.Advance(tc.after)
			activeSig.Set(&stateB)
			h.Frame()

			if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Fatal("swapping ActivityHeatmapState retained stale tooltip")
			}
			if regionHasNonBackground(h, tip.Bounds, bg) {
				t.Fatal("swapping ActivityHeatmapState left stale readout ghost pixels on frame 1")
			}
		})
	}
}
