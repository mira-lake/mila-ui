package heatmap_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func regionHasNonBackground(tt *ui.Tester, rect ui.Rect, bg color.RGBA) bool {
	img := tt.Image()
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
	var s heatmap.ActivityHeatmapState
	if err := s.Replace("2025-01-01", "2025-01-31", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 7}}); err != nil {
		t.Fatal(err)
	}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(themeui.Theme(false))
		ui.Column(c).Fill().Padding(24).Background(c.Theme().Background).Children(func() {
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity"})
		})
	}, 640, 300)
	// Let the initial sweep wave finish so FramePending reflects only the readout.
	tt.Advance(time.Second)
	bg := tt.Image().RGBAAt(630, 290)

	cell, ok := tt.AccessByRole(ui.RoleButton, "2025-01-02 · 7")
	if !ok {
		t.Fatal("target cell missing")
	}
	cx, cy := cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2
	tt.Move(cx, cy)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7")
	if !ok {
		t.Fatal("hovering cell did not show readout")
	}

	// Leaving into empty gap/outside holds readout across the unified 80ms leave grace.
	tt.Move(600, 270)
	tt.Advance(45 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7"); !ok {
		t.Fatal("readout disappeared before 80ms leave grace expired")
	}

	// Re-entering a cell during leave grace keeps the readout smoothly active.
	tt.Move(cx, cy)
	tt.Advance(120 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7"); !ok {
		t.Fatal("readout did not stay open on return within leave grace")
	}

	// Leaving past 80ms closes logically and enters the 110ms fade-out, then settles idle.
	tt.Move(600, 270)
	tt.Advance(105 * time.Millisecond) // 80ms grace + 25ms into 110ms fade
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7"); ok {
		t.Fatal("readout should be logically closed after 80ms leave grace")
	}
	if !regionHasNonBackground(tt, tip.Bounds, bg) {
		t.Fatal("readout vanished abruptly instead of fading over 110ms")
	}
	tt.Advance(140 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("readout stayed mounted after leave grace + 110ms exit fade")
	}
	if regionHasNonBackground(tt, tip.Bounds, bg) {
		t.Fatal("readout left painted pixels after 110ms exit fade completed")
	}
	if tt.FramePending() {
		t.Fatal("heatmap kept requesting frames after readout exit settled")
	}
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("idle heatmap rebuilt after readout exit settled")
	}
}

func TestActivityHeatmapReadoutLeaveGraceEscapeWindowHiddenAndReducedMotion(t *testing.T) {
	t.Run("escape-and-window-hidden-clear-mid-grace", func(t *testing.T) {
		var s heatmap.ActivityHeatmapState
		if err := s.Replace("2025-01-01", "2025-01-31", nil); err != nil {
			t.Fatal(err)
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(themeui.Theme(false))
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity"})
		}, 640, 300)
		tt.Advance(time.Second)

		cell, _ := tt.AccessByRole(ui.RoleButton, "2025-01-02 · 0")
		cx, cy := cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2
		tt.Move(cx, cy)
		tt.Move(600, 270)
		tt.Advance(40 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("expected readout still held during leave grace")
		}
		tt.Key(0, ui.KeyEscape)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("Escape during leave grace did not dismiss readout immediately")
		}

		// Re-hover, leave into grace, then hide window.
		tt.Move(cx, cy)
		tt.Move(600, 270)
		tt.Advance(40 * time.Millisecond)
		tt.SetWindowHidden(true)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("window hidden during leave grace did not clear readout")
		}
		if tt.FramePending() {
			t.Fatal("window hidden left pending leave-grace timer")
		}
	})

	t.Run("reduced-motion-bridges-grace-and-skips-fade", func(t *testing.T) {
		var s heatmap.ActivityHeatmapState
		if err := s.Replace("2025-01-01", "2025-01-31", nil); err != nil {
			t.Fatal(err)
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(themeui.Theme(false))
			heatmap.ActivityHeatmap(c, &s, heatmap.ActivityHeatmapOptions{Label: "Activity", ReduceMotion: true})
		}, 640, 300)

		cell, _ := tt.AccessByRole(ui.RoleButton, "2025-01-02 · 0")
		tt.Move(cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2)
		tt.Move(600, 270)
		tt.Advance(45 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("reduced-motion readout dropped before 80ms leave grace")
		}
		tt.Advance(45 * time.Millisecond) // 90ms total: past 80ms grace, immediate hide
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("reduced-motion readout stayed mounted past 80ms leave grace")
		}
		if tt.FramePending() {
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
			active := &stateA
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(themeui.Theme(false))
				ui.Column(c).Fill().Padding(24).Background(c.Theme().Background).Children(func() {
					heatmap.ActivityHeatmap(c.Key("slot"), active, heatmap.ActivityHeatmapOptions{Label: "Activity"})
				})
			}, 640, 300)
			tt.Advance(time.Second)
			bg := tt.Image().RGBAAt(630, 290)

			cell, ok := tt.AccessByRole(ui.RoleButton, "2025-01-02 · 7")
			if !ok {
				t.Fatal("stateA cell missing")
			}
			tt.Move(cell.Bounds.X+cell.Bounds.W/2, cell.Bounds.Y+cell.Bounds.H/2)
			tip, ok := tt.AccessByRole(ui.RoleTooltip, "2025-01-02 · 7")
			if !ok {
				t.Fatal("stateA readout missing")
			}

			// Move off grid into leave grace or exit fade, then swap state pointer in the same slot.
			tt.Move(600, 270)
			tt.Advance(tc.after)
			active = &stateB
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Fatal("swapping ActivityHeatmapState retained stale tooltip")
			}
			if regionHasNonBackground(tt, tip.Bounds, bg) {
				t.Fatal("swapping ActivityHeatmapState left stale readout ghost pixels on frame 1")
			}
		})
	}
}
