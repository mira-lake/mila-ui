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

func TestActivityHeatmapAncestorDisabledBetweenPressAndReleaseBlocksNoFrame(t *testing.T) {
	var st heatmap.ActivityHeatmapState
	if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{{Date: "2025-01-05", Value: 4}}); err != nil {
		t.Fatal(err)
	}
	parentDisabled := ui.NewSignal(false)
	var selects []string

	h := testkit.New(t, func() {
		ui.Column().Disabled(parentDisabled.Get).Style(s.Padding(12)).Children(func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				Label: prop.Str("Activity"),
				OnSelect: func(day heatmap.HeatmapDay) {
					selects = append(selects, day.Date)
				},
			})
		})
	}, testkit.WithSize(640, 300), testkit.WithMode(themeui.AppearanceLight), testkit.WithReduceMotion(true))
	h.Frame()

	cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-05 · 4")
	if !ok {
		t.Fatal("target day cell not found")
	}
	pt := ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2}

	// Press -> disable ancestor -> release on cell with NO intervening Frame().
	h.Press(pt, 0)
	parentDisabled.Set(true)
	h.Release(pt)
	if len(selects) != 0 || st.Selected != "" {
		t.Fatalf("same-frame ancestor disable before release selected cell: selects=%v selected=%q", selects, st.Selected)
	}

	// Re-enable, press, disable ancestor, release OFF-cell, re-enable, then Tab->Enter selects on first press.
	parentDisabled.Set(false)
	h.Frame()
	h.Press(pt, 0)
	parentDisabled.Set(true)
	h.Release(ui.Point{X: 2, Y: 2})
	parentDisabled.Set(false)
	h.Frame()
	if err := h.Focus("2025-01-05 · 4"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnter)
	if len(selects) != 1 || selects[0] != "2025-01-05" || st.Selected != "2025-01-05" {
		t.Fatalf("off-cell aborted release swallowed subsequent keyboard Enter: selects=%v selected=%q", selects, st.Selected)
	}
}

func TestActivityHeatmapTitleTotalStopsRollingWhenOffscreenOrWindowInactive(t *testing.T) {
	t.Run("offscreen-replace-and-mid-roll-scroll", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 10}}); err != nil {
			t.Fatal(err)
		}
		spacerH := ui.NewSignal(float32(0))
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Width(600), s.Height(240)).Children(func() {
				ui.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
					return s.Height(spacerH.Get())
				}))
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
					Label: prop.Str("Activity"),
					Unit:  prop.Str("runs"),
				})
			})
		}, testkit.WithSize(640, 260), testkit.WithMode(themeui.AppearanceLight))
		h.Advance(time.Second)

		// Move heatmap offscreen, then Replace total 10 -> 42.
		spacerH.Set(800)
		h.Frame()
		h.Frame()
		if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 42}}); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("offscreen Replace started title animation or timers: anim=%v req=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		before := h.Stats().Frames
		h.Advance(500 * time.Millisecond)
		if h.Stats().Frames != before {
			t.Fatalf("offscreen Replace rendered %d extra frames", h.Stats().Frames-before)
		}

		// Bring back onscreen, trigger live rolling 42 -> 99, then scroll offscreen mid-roll.
		spacerH.Set(0)
		h.Frame()
		h.Frame()
		if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 99}}); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if !h.Animating() {
			t.Fatal("expected onscreen Replace to start rolling animation")
		}
		spacerH.Set(800)
		h.Frame()
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("mid-roll offscreen scroll left title animation or timers running: anim=%v req=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		before = h.Stats().Frames
		h.Advance(500 * time.Millisecond)
		if h.Stats().Frames != before {
			t.Fatalf("mid-roll offscreen scroll rendered %d extra frames", h.Stats().Frames-before)
		}
	})

	t.Run("window-inactive-stops-and-skips-title-roll", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 10}}); err != nil {
			t.Fatal(err)
		}
		h := testkit.New(t, func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				Label: prop.Str("Activity"),
				Unit:  prop.Str("runs"),
			})
		}, testkit.WithSize(640, 260), testkit.WithMode(themeui.AppearanceLight))
		h.Advance(time.Second)

		// Replace while window is inactive must jump immediately with zero timers/frames.
		h.SetWindowActive(false)
		h.Frame()
		if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 88}}); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("inactive-window Replace started animation/timers: anim=%v req=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}

		// Reactivate, start roll mid-flight, then deactivate mid-roll.
		h.SetWindowActive(true)
		h.Frame()
		if err := st.Replace("2025-01-01", "2025-01-14", []heatmap.HeatmapDay{{Date: "2025-01-02", Value: 120}}); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if !h.Animating() {
			t.Fatal("expected active-window Replace to animate")
		}
		h.SetWindowActive(false)
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("deactivating window mid-roll left animation/timers running: anim=%v req=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
	})
}

func TestActivityHeatmapHoverReadoutEscapeDoesNotPreemptHostFocusOrModal(t *testing.T) {
	t.Run("host-window-escape-shortcut-not-preempted", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		if err := st.Replace("2025-01-01", "2025-01-21", []heatmap.HeatmapDay{{Date: "2025-01-04", Value: 7}}); err != nil {
			t.Fatal(err)
		}
		filterVal := ui.NewSignal("active-filter")
		filterCleared := 0
		h := testkit.New(t, func() {
			// Host window Escape filter-clear registered BEFORE heatmap.
			ui.Shortcut(0, ui.KeyEscape, func() {
				filterCleared++
				filterVal.Set("")
			})
			ui.Column().Style(s.Gap(8), s.Padding(8)).Children(func() {
				ui.TextInput(filterVal).Label("Filter")
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
			})
		}, testkit.WithSize(640, 340), testkit.WithMode(themeui.AppearanceLight))
		h.Advance(time.Second)

		if err := h.Focus("Filter"); err != nil {
			t.Fatal(err)
		}
		cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-04 · 7")
		if !ok {
			t.Fatal("day cell not found")
		}
		pt := ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2}
		h.MoveTo(pt)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("expected hover readout visible")
		}

		// Escape must reach host window filter-clear AND dismiss the hover readout.
		h.Key(0, ui.KeyEscape)
		if filterCleared != 1 || filterVal.Peek() != "" {
			t.Fatalf("hover readout preempted host window Escape shortcut: cleared=%d val=%q", filterCleared, filterVal.Peek())
		}
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("hover readout remained visible after Escape")
		}

		// Also verify during leave-grace window.
		filterVal.Set("second-filter")
		h.Frame()
		h.MoveTo(ui.Point{X: 620, Y: 320})
		h.Advance(200 * time.Millisecond)
		h.MoveTo(pt)
		h.MoveTo(ui.Point{X: 620, Y: 320})
		h.Advance(30 * time.Millisecond)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("expected readout held during leave grace")
		}
		h.Key(0, ui.KeyEscape)
		if filterCleared != 2 || filterVal.Peek() != "" {
			t.Fatalf("leave-grace readout preempted host window Escape shortcut: cleared=%d", filterCleared)
		}
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("leave-grace readout remained visible after Escape")
		}
	})

	t.Run("focused-input-explicit-escape-not-preempted", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		if err := st.Replace("2025-01-01", "2025-01-21", []heatmap.HeatmapDay{{Date: "2025-01-04", Value: 3}}); err != nil {
			t.Fatal(err)
		}
		draft := ui.NewSignal("editing")
		editorCancels := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Gap(8), s.Padding(8)).Children(func() {
				in := ui.TextInput(draft)
				in.Label("Editor").OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						editorCancels++
						draft.Set("canceled")
						return true
					}
					return false
				})
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
			})
		}, testkit.WithSize(640, 340), testkit.WithMode(themeui.AppearanceLight))
		h.Advance(time.Second)

		if err := h.Focus("Editor"); err != nil {
			t.Fatal(err)
		}
		cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-04 · 3")
		if !ok {
			t.Fatal("day cell not found")
		}
		h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("expected hover readout visible")
		}
		h.Key(0, ui.KeyEscape)
		if editorCancels != 1 || draft.Peek() != "canceled" {
			t.Fatalf("hover readout preempted focused editor Escape: cancels=%d draft=%q", editorCancels, draft.Peek())
		}
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("hover readout stayed open after Escape")
		}
	})

	t.Run("modal-layer-escape-not-preempted", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		if err := st.Replace("2025-01-01", "2025-01-21", []heatmap.HeatmapDay{{Date: "2025-01-04", Value: 5}}); err != nil {
			t.Fatal(err)
		}
		modalOpen := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(8)).Children(func() {
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
				ui.Dialog(modalOpen, func(_ ui.Element) {
					ui.Text("Modal body")
				})
			})
		}, testkit.WithSize(640, 340), testkit.WithMode(themeui.AppearanceLight))
		h.Advance(time.Second)

		cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-04 · 5")
		if !ok {
			t.Fatal("day cell not found")
		}
		h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
		modalOpen.Set(true)
		h.Frame()
		if !h.HasText("Modal body") {
			t.Fatal("modal did not open")
		}
		h.Key(0, ui.KeyEscape)
		if modalOpen.Peek() || h.HasText("Modal body") {
			t.Fatal("hover readout preempted modal Escape dismissal")
		}
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("hover readout remained visible after modal Escape")
		}
	})

	t.Run("pure-hover-and-modified-escape", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		if err := st.Replace("2025-01-01", "2025-01-21", []heatmap.HeatmapDay{{Date: "2025-01-04", Value: 9}}); err != nil {
			t.Fatal(err)
		}
		h := testkit.New(t, func() {
			heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{Label: prop.Str("Activity")})
		}, testkit.WithSize(640, 300), testkit.WithMode(themeui.AppearanceLight))
		h.Advance(time.Second)

		cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-04 · 9")
		if !ok {
			t.Fatal("day cell not found")
		}
		h.MoveTo(ui.Point{X: cell.Bounds.X + cell.Bounds.W/2, Y: cell.Bounds.Y + cell.Bounds.H/2})
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("expected hover readout visible")
		}
		// Shift+Escape must not dismiss the readout.
		h.Key(ui.Shift, ui.KeyEscape)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("Shift+Escape dismissed hover readout")
		}
		// Unmodified Escape dismisses pure hover readout.
		h.Key(0, ui.KeyEscape)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("unmodified Escape did not dismiss pure hover readout")
		}
	})
}
