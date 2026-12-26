package modelpicker_test

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestReasoningSlidersAmbientRepaintSteadyStateAllocsAndInPlaceNotify(t *testing.T) {
	t.Run("steady-state-ambient-frames-avoid-per-frame-slice-clones", func(t *testing.T) {
		const stopCount = 500
		big := make([]modelpicker.Level, stopCount)
		for i := range big {
			big[i] = modelpicker.Level{
				ID:    fmt.Sprintf("s%d", i),
				Label: fmt.Sprintf("Stop %d", i),
				Ultra: i == stopCount-1,
			}
		}
		levelsSig := ui.NewSignalFunc(big, nil)
		selCapsule := ui.NewSignal(big[stopCount-1].ID)
		selBasic := ui.NewSignal(big[stopCount-1].ID)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
				modelpicker.ReasoningSlider(selCapsule, levelsSig, modelpicker.ReasoningSliderOptions{
					Label: prop.Str("BigCapsule"),
					Speed: func() modelpicker.Speed { return modelpicker.SpeedUltrafast },
				})
				modelpicker.BasicSlider(selBasic, levelsSig, modelpicker.BasicSliderOptions{
					Label: prop.Str("BigBasic"),
				})
			})
		}, testkit.WithSize(420, 180), testkit.WithMode(theme.AppearanceDark))

		// Warm up initial layout, text measurement, and scratch buffers.
		for range 8 {
			h.Advance(16 * time.Millisecond)
		}

		// Steady-state ambient frames must remain pure-paint and O(1) allocation
		// (a single 500-stop modelpicker.Level slice clone alone would be ~28 KB/frame).
		const frames = 100
		h.AssertBudget("ambient-100-frames-pure-paint", testkit.Budget{
			Made:     testkit.Zero,
			Measured: testkit.Zero,
		}, func() {
			var m0, m1 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m0)
			for range frames {
				h.Advance(16 * time.Millisecond)
			}
			runtime.ReadMemStats(&m1)
			var delta uint64
			if m1.TotalAlloc > m0.TotalAlloc {
				delta = m1.TotalAlloc - m0.TotalAlloc
			}
			perFrame := delta / frames
			// Two 500-element []modelpicker.Level clones per frame would allocate ~56 KB/frame.
			if perFrame > 8192 {
				t.Fatalf("steady-state ambient allocation too high: %d bytes/frame across %d frames (expected no per-frame O(N) slice clone)", perFrame, frames)
			}
		})
	})

	t.Run("in-place-slice-mutation-with-notify-updates-both-sliders", func(t *testing.T) {
		levels := []modelpicker.Level{
			{ID: "low", Label: "InitialLow"},
			{ID: "mid", Label: "InitialMid", Ultra: false},
			{ID: "high", Label: "InitialHigh"},
		}
		levelsSig := ui.NewSignalFunc(levels, nil)
		selR := ui.NewSignal("mid")
		selB := ui.NewSignal("mid")

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				modelpicker.ReasoningSlider(selR, levelsSig, modelpicker.ReasoningSliderOptions{
					Label: prop.Str("NotifyReason"),
				})
				modelpicker.BasicSlider(selB, levelsSig, modelpicker.BasicSliderOptions{
					Label: prop.Str("NotifyBasic"),
				})
			})
		}, testkit.WithSize(420, 180), testkit.WithReduceMotion(true))

		if !h.HasText("InitialMid") {
			t.Fatal("expected initial label InitialMid before in-place mutation")
		}

		// Mutate the backing slice in place and notify the signal.
		levels[1].Label = "BoostedMid"
		levels[1].Ultra = true
		levelsSig.Notify()
		h.Frame()

		if !h.HasText("BoostedMid") {
			t.Fatal("expected BoostedMid label after in-place slice mutation + Notify()")
		}
		if h.HasText("InitialMid") {
			t.Fatal("stale InitialMid label remained after in-place slice mutation + Notify()")
		}
	})
}

func TestReasoningSlidersDynamicSingleStopAccessibilityDisabled(t *testing.T) {
	for _, kind := range []string{"capsule", "basic"} {
		t.Run(kind, func(t *testing.T) {
			multi := []modelpicker.Level{
				{ID: "low", Label: "Low"},
				{ID: "mid", Label: "Mid"},
				{ID: "high", Label: "High"},
			}
			singleSelected := []modelpicker.Level{
				{ID: "low", Label: "Low"},
			}
			singleUnselected := []modelpicker.Level{
				{ID: "only", Label: "Only"},
			}
			expanded := []modelpicker.Level{
				{ID: "only", Label: "Only"},
				{ID: "extra", Label: "Extra"},
			}

			levelsSig := ui.NewSignalFunc(multi, slices.Equal)
			sel := ui.NewSignal("low")
			callerDis := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					var el ui.Element
					if kind == "basic" {
						el = modelpicker.BasicSlider(sel, levelsSig, modelpicker.BasicSliderOptions{
							Label: prop.Str("DynStop"),
						})
					} else {
						el = modelpicker.ReasoningSlider(sel, levelsSig, modelpicker.ReasoningSliderOptions{
							Label: prop.Str("DynStop"),
						})
					}
					el.Disabled(callerDis)
				})
			}, testkit.WithSize(380, 140), testkit.WithReduceMotion(true))

			assertDisabled := func(want bool, phase string) {
				t.Helper()
				if a := h.MustAccessByRole(ui.RoleSlider, "DynStop"); a.Disabled != want {
					t.Fatalf("%s (%s): Disabled=%v, want %v", kind, phase, a.Disabled, want)
				}
			}

			// 1. Multi-stop -> interactive (Disabled=false).
			assertDisabled(false, "multi-initial")

			// 2. Shrink to single already-selected stop -> Disabled=true.
			levelsSig.Set(singleSelected)
			h.Frame()
			assertDisabled(true, "single-selected")

			// 3. Switch to single unselected stop -> Disabled=false; clicking activates it -> Disabled=true.
			levelsSig.Set(singleUnselected)
			h.Frame()
			assertDisabled(false, "single-unselected")
			a := h.MustAccessByRole(ui.RoleSlider, "DynStop")
			h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
			h.Frame()
			if sel.Peek() != "only" {
				t.Fatalf("%s: clicking single unselected stop yielded %q, want only", kind, sel.Peek())
			}
			assertDisabled(true, "single-after-activation")

			// 4. Expand back to multi-stop -> Disabled=false.
			levelsSig.Set(expanded)
			h.Frame()
			assertDisabled(false, "re-expanded-multi")

			// 5. Caller-chained Disabled(true) stays disabled across every transition.
			callerDis.Set(true)
			h.Frame()
			for _, tc := range []struct {
				name   string
				levels []modelpicker.Level
			}{
				{"caller-multi", multi},
				{"caller-single-selected", []modelpicker.Level{{ID: "only", Label: "Only"}}},
				{"caller-single-unselected", singleSelected},
				{"caller-expanded", expanded},
			} {
				levelsSig.Set(tc.levels)
				h.Frame()
				assertDisabled(true, tc.name)
			}
		})
	}
}
