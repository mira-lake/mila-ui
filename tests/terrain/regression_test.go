package terrain_test

import (
	"bytes"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActivityTerrainSummaryStableOnIntraBreakpointResize(t *testing.T) {
	s := terrainFixture(t)
	h := testkit.New(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
			Unit:        prop.Str("sessions"),
			ShowSummary: true,
		}).Label("Activity")
	}, testkit.WithSize(1000, 600), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	before := h.Stats()
	h.Resize(1001, 600)
	h.Frame()
	if made := h.Stats().Made - before.Made; made != 0 {
		t.Fatalf("1px resize within wide breakpoint rebuilt summary nodes: made=%d", made)
	}
}

func TestActivityTerrainEscapeBubblesWhenAtRest(t *testing.T) {
	s := terrainFixture(t)
	open := ui.NewSignal(true)

	h := testkit.New(t, func() {
		surface.Dialog(open, surface.DialogOptions{Title: prop.Str("Activity Modal")}, func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
		}, nil, nil)
	}, testkit.WithSize(900, 680), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	// Focus the terrain stage inside the dialog while it is completely at rest.
	for range 12 {
		if h.Focused("活动地形舞台") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("活动地形舞台") {
		t.Fatal("could not focus terrain stage inside dialog")
	}

	// Highlight and select a cell via keyboard first: Escape resets terrain before bubbling.
	h.Key(0, ui.KeyRight)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if s.Selected == "" {
		t.Fatal("expected Enter on stage to select an hour")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if !open.Peek() {
		t.Fatal("Escape closed dialog while terrain still had active zoom/selection to reset")
	}
	// Reset camera/highlight back to full rest (second Escape if zoomed then cleared).
	if s.Selected != "" {
		h.Key(0, ui.KeyEscape)
		h.Frame()
	}

	// Now at rest, Escape must bubble up and dismiss the enclosing dialog.
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if open.Peek() {
		t.Fatal("resting ActivityTerrain swallowed Escape and blocked dialog dismissal")
	}
}

func TestActivityTerrainPointerMoveWithinSameCellSkipsRedraw(t *testing.T) {
	s := terrainFixture(t)
	h := testkit.New(t, func() {
		terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{}).Label("Activity")
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	stage := h.MustAccessByRole(ui.RoleGroup, "活动地形舞台")
	// Move into empty margin of the stage (no face picked: Highlight stays -1).
	p1 := ui.Point{X: stage.Bounds.X + 4, Y: stage.Bounds.Y + 4}
	p2 := ui.Point{X: stage.Bounds.X + 5, Y: stage.Bounds.Y + 4}
	h.MoveTo(p1)
	h.Frame()

	before := h.Stats()
	h.MoveTo(p2)
	h.Frame()
	after := h.Stats()
	if painted := after.Painted - before.Painted; painted != 0 {
		t.Fatalf("1px pointer move with unchanged Highlight triggered repaint: painted=%d bindings=%d",
			painted, after.Bindings-before.Bindings)
	}
}

func TestActivityTerrainNilStateMutatorsAreSafe(t *testing.T) {
	var nilState *terrain.ActivityTerrainState
	nilState.SetSelected("hour-0")
	nilState.SetTopView(true)
}

func TestActivityTerrainReadoutHonorsDynamicReducedMotion(t *testing.T) {
	s := terrainFixture(t)
	reduced := ui.NewSignal(false)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			terrain.ActivityTerrain(s, terrain.ActivityTerrainOptions{
				Unit: prop.Str("sessions"),
			}).Label("Activity")
		})
	}, testkit.WithSize(800, 600))
	h.SettleMotion(2 * time.Second)

	for range 12 {
		if h.Focused("活动地形舞台") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("活动地形舞台") {
		t.Fatal("could not focus terrain stage")
	}
	// Mount annotation readout while reduced motion is false.
	h.Key(0, ui.KeyRight)
	h.SettleMotion(time.Second)
	beforeReadout, ok := h.AccessByRole(ui.RoleStatus, "")
	if !ok || beforeReadout.Name == "" {
		t.Fatalf("expected non-empty terrain readout after initial KeyRight, got ok=%v name=%q", ok, beforeReadout.Name)
	}

	// Enable reduced motion dynamically via scoped theme, then change readout value.
	reduced.Set(true)
	h.Frame()
	h.Key(0, ui.KeyRight)
	h.Frame()
	afterReadout, ok := h.AccessByRole(ui.RoleStatus, "")
	if !ok || afterReadout.Name == "" || afterReadout.Name == beforeReadout.Name {
		t.Fatalf("expected terrain readout to advance on KeyRight: before=%q after=%q (ok=%v)",
			beforeReadout.Name, afterReadout.Name, ok)
	}
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("readout animated after scoped reduced motion enabled: animating=%v frameReq=%v",
			h.Animating(), h.FrameRequested())
	}
}

func TestActivityTerrainInitiallyHiddenAndOffscreenNoSprings(t *testing.T) {
	t.Run("initially-hidden", func(t *testing.T) {
		st := terrainFixture(t)
		hidden := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Hidden(hidden).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
					Unit: prop.Str("sessions"),
				}).Label("Activity")
			})
		}, testkit.WithSize(800, 600))
		h.SettleFrames(2)

		st.SetTopView(true)
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("initially hidden ActivityTerrain launched camera springs on SetTopView: animating=%v frameRequested=%v",
				h.Animating(), h.FrameRequested())
		}

		// Revealing and toggling back to perspective resumes smooth motion.
		hidden.Set(false)
		h.SettleMotion(2 * time.Second)
		st.SetTopView(false)
		h.Frame()
		if !h.Animating() {
			t.Fatal("visible ActivityTerrain did not animate camera after unhiding")
		}
		h.SettleMotion(2 * time.Second)
		h.AssertClean()
	})

	t.Run("initially-offscreen-scrollview", func(t *testing.T) {
		st := terrainFixture(t)
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(900), s.NoShrink(true))
					terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
						Unit:   prop.Str("sessions"),
						Height: 320,
					}).Label("Activity")
				})
			})
		}, testkit.WithSize(800, 500))
		h.SettleFrames(2)

		st.SetTopView(true)
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatalf("initially offscreen ActivityTerrain launched camera springs on SetTopView: animating=%v frameRequested=%v",
				h.Animating(), h.FrameRequested())
		}

		// Scrolling into view settles cleanly and allows subsequent visible transitions.
		scroll.ScrollTo(0, 900)
		h.SettleMotion(2 * time.Second)
		st.SetTopView(false)
		h.Frame()
		if !h.Animating() {
			t.Fatal("ActivityTerrain did not animate camera after scrolling into view")
		}
		h.SettleMotion(2 * time.Second)
		h.AssertClean()
	})
}

func TestActivityTerrainInactiveReadoutAndDisableAnimations(t *testing.T) {
	t.Run("inactive-readout-no-content-transition", func(t *testing.T) {
		st := terrainFixture(t)
		st.SetSelected("hour-16")
		hours := slices.Clone(st.Hours[:])

		h := testkit.New(t, func() {
			terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
				Unit: prop.Str("sessions"),
			}).Label("Activity")
		}, testkit.WithSize(800, 600))
		h.SettleMotion(2 * time.Second)

		if _, ok := h.AccessByRole(ui.RoleStatus, ""); !ok {
			t.Fatal("expected mounted readout for selected hour")
		}

		h.SetWindowActive(false)
		h.Frame()
		hours[16].Value = 99
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("inactive ActivityTerrain scheduled frames/timers on Replace: animating=%v frameRequested=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		if _, ok := h.AccessByRole(ui.RoleStatus, "Mon 16:00 · 99 sessions"); !ok {
			t.Fatal("inactive readout did not reflect updated value")
		}

		// Reactivating restores animated transitions on subsequent updates.
		h.SetWindowActive(true)
		h.Frame()
		hours[16].Value = 123
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if !h.Animating() && !h.FrameRequested() && h.Timers() == 0 {
			t.Fatal("reactivated ActivityTerrain did not resume animation")
		}
		h.SettleMotion(2 * time.Second)
		h.AssertClean()
	})

	t.Run("disable-animations-no-rise-timer", func(t *testing.T) {
		st := terrainFixture(t)
		hours := slices.Clone(st.Hours[:])
		var ctx *ui.Context

		h := testkit.New(t, func() {
			ctx = ui.Current()
			terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
				Unit: prop.Str("sessions"),
			}).Label("Activity")
		}, testkit.WithSize(800, 600))
		h.SettleMotion(2 * time.Second)

		hours[16].Value = 88
		ctx.DisableAnimations()
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if h.Timers() > 0 || h.Animating() || h.FrameRequested() {
			t.Fatalf("DisableAnimations still scheduled rise-wave work: timers=%d animating=%v frameRequested=%v",
				h.Timers(), h.Animating(), h.FrameRequested())
		}
		h.AssertClean()
	})

	t.Run("mid-rise-disable-animations-settles-to-final-pixels", func(t *testing.T) {
		st := terrainFixture(t)
		hours := slices.Clone(st.Hours[:])
		note := ui.NewSignal("a")
		var (
			ctx   *ui.Context
			chart ui.Element
		)

		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Text(note)
				chart = terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
					Unit: prop.Str("sessions"),
				}).Label("Activity")
			})
		}, testkit.WithSize(800, 600))
		h.SettleMotion(2 * time.Second)

		hours[16].Value = 99
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()

		// Disable animations mid-rise and paint a frame, then repaint again.
		ctx.DisableAnimations()
		note.Set("b")
		chart.Repaint()
		h.Frame()
		chart.Repaint()
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("mid-rise DisableAnimations left work pending: animating=%v frameRequested=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		afterInstant := bytes.Clone(h.Image().Pix)

		// Advance past full rise duration and force a repaint to capture true final state.
		h.Advance(time.Second)
		chart.Repaint()
		h.Frame()
		settledFinal := bytes.Clone(h.Image().Pix)
		if !bytes.Equal(afterInstant, settledFinal) {
			t.Fatal("mid-rise DisableAnimations froze terrain at an intermediate rise frame instead of final heights")
		}
		h.AssertClean()
	})

	t.Run("mid-rise-disable-animations-settles-selected-readout", func(t *testing.T) {
		st := terrainFixture(t)
		st.SetSelected("hour-16")
		hours := slices.Clone(st.Hours[:])
		var ctx *ui.Context

		h := testkit.New(t, func() {
			ctx = ui.Current()
			terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
				Unit: prop.Str("sessions"),
			}).Label("Activity")
		}, testkit.WithSize(800, 600))
		h.SettleMotion(2 * time.Second)

		hours[16].Value = 99
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()

		ctx.DisableAnimations()
		h.Frame()
		h.Advance(80 * time.Millisecond)
		if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("selected readout kept animating after mid-rise DisableAnimations: animating=%v frameRequested=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}

		// Subsequent normal Replace still animates smoothly.
		hours[16].Value = 123
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if !h.Animating() && !h.FrameRequested() && h.Timers() == 0 {
			t.Fatal("terrain did not resume normal animation after mid-rise DisableAnimations settled")
		}
		h.SettleMotion(2 * time.Second)
		h.AssertClean()
	})

	t.Run("mid-rise-disable-animations-maxfps-30-settles-to-final-pixels", func(t *testing.T) {
		st := terrainFixture(t)
		hours := slices.Clone(st.Hours[:])
		note := ui.NewSignal("a")
		var (
			ctx   *ui.Context
			chart ui.Element
		)

		h := testkit.New(t, func() {
			ctx = ui.Current()
			motion.Adopt(motion.Policy{MaxFPS: 30})
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Text(note)
				chart = terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
					Unit: prop.Str("sessions"),
				}).Label("Activity")
			})
		}, testkit.WithSize(800, 600))
		h.Advance(2 * time.Second)
		h.Frame()

		hours[16].Value = 99
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()

		ctx.DisableAnimations()
		note.Set("b")
		chart.Repaint()
		h.Frame()
		chart.Repaint()
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("30fps mid-rise DisableAnimations left work pending: animating=%v frameRequested=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		afterInstant := bytes.Clone(h.Image().Pix)

		h.Advance(time.Second)
		chart.Repaint()
		h.Frame()
		settledFinal := bytes.Clone(h.Image().Pix)
		if !bytes.Equal(afterInstant, settledFinal) {
			t.Fatal("30fps mid-rise DisableAnimations did not settle terrain to final heights")
		}

		// Subsequent normal Replace still animates smoothly and settles cleanly.
		hours[16].Value = 123
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if !h.Animating() && !h.FrameRequested() && h.Timers() == 0 {
			t.Fatal("30fps terrain did not resume normal animation after DisableAnimations settled")
		}
		h.Advance(2 * time.Second)
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("30fps resumed animation did not settle: animating=%v frameRequested=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		h.AssertClean()
	})

	t.Run("mid-rise-disable-animations-maxfps-30-selected-readout", func(t *testing.T) {
		st := terrainFixture(t)
		st.SetSelected("hour-16")
		hours := slices.Clone(st.Hours[:])
		var (
			ctx   *ui.Context
			chart ui.Element
		)

		h := testkit.New(t, func() {
			ctx = ui.Current()
			motion.Adopt(motion.Policy{MaxFPS: 30})
			chart = terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
				Unit: prop.Str("sessions"),
			}).Label("Activity")
		}, testkit.WithSize(800, 600))
		h.Advance(2 * time.Second)
		h.Frame()

		hours[16].Value = 99
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()

		ctx.DisableAnimations()
		h.Frame()
		h.Advance(80 * time.Millisecond)
		if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("30fps selected readout kept animating after mid-rise DisableAnimations: animating=%v frameRequested=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		afterInstant := bytes.Clone(h.Image().Pix)

		h.Advance(time.Second)
		chart.Repaint()
		h.Frame()
		if !bytes.Equal(afterInstant, h.Image().Pix) {
			t.Fatal("30fps selected readout mid-rise DisableAnimations did not match final pixels")
		}

		// Subsequent normal Replace still animates smoothly and settles cleanly.
		hours[16].Value = 123
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if !h.Animating() && !h.FrameRequested() && h.Timers() == 0 {
			t.Fatal("30fps selected terrain did not resume normal animation after DisableAnimations settled")
		}
		h.Advance(2 * time.Second)
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("30fps selected resumed animation did not settle: animating=%v frameRequested=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		h.AssertClean()
	})

	t.Run("mid-rise-disable-animations-offset-frame-selected-readout", func(t *testing.T) {
		st := terrainFixture(t)
		st.SetSelected("hour-16")
		hours := slices.Clone(st.Hours[:])
		var (
			ctx   *ui.Context
			chart ui.Element
		)

		h := testkit.New(t, func() {
			ctx = ui.Current()
			chart = terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
				Unit: prop.Str("sessions"),
			}).Label("Activity")
		}, testkit.WithSize(800, 600))
		h.Advance(2 * time.Second)
		h.Frame()

		hours[16].Value = 99
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		h.Advance(8 * time.Millisecond)

		ctx.DisableAnimations()
		h.Frame()
		h.Advance(80 * time.Millisecond)
		if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("offset-frame selected readout kept animating after mid-rise DisableAnimations: animating=%v frameRequested=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		afterInstant := bytes.Clone(h.Image().Pix)

		h.Advance(time.Second)
		chart.Repaint()
		h.Frame()
		if !bytes.Equal(afterInstant, h.Image().Pix) {
			t.Fatal("offset-frame selected readout mid-rise DisableAnimations did not match final pixels")
		}

		// Subsequent normal Replace still animates smoothly and settles cleanly.
		hours[16].Value = 123
		if err := st.Replace(st.Days, hours); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if !h.Animating() && !h.FrameRequested() && h.Timers() == 0 {
			t.Fatal("offset-frame terrain did not resume normal animation after DisableAnimations settled")
		}
		h.Advance(2 * time.Second)
		h.Frame()
		if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
			t.Fatalf("offset-frame resumed animation did not settle: animating=%v frameRequested=%v timers=%d",
				h.Animating(), h.FrameRequested(), h.Timers())
		}
		h.AssertClean()
	})

	for _, tc := range []struct {
		name     string
		selected string
	}{
		{name: "mid-rise-consecutive-replace-midpoint-unselected"},
		{name: "mid-rise-consecutive-replace-midpoint-selected", selected: "hour-16"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := terrainFixture(t)
			if tc.selected != "" {
				st.SetSelected(tc.selected)
			}
			hours := slices.Clone(st.Hours[:])
			reduced := ui.NewSignal(true)
			var (
				ctx   *ui.Context
				chart ui.Element
			)

			h := testkit.New(t, func() {
				ctx = ui.Current()
				motion.Adopt(motion.Policy{MaxFPS: 30})
				theme.WithReducedMotion(reduced, func() {
					chart = terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
						Unit: prop.Str("sessions"),
					}).Label("Activity")
				})
			}, testkit.WithSize(800, 600))
			h.Advance(2 * time.Second)
			reduced.Set(false)
			h.Frame()
			h.Frame()

			update := func(v float64) {
				hours[16].Value = v
				if err := st.Replace(st.Days, hours); err != nil {
					t.Fatal(err)
				}
			}

			// Two back-to-back updates without an intervening frame, then a third
			// at the 400ms midpoint before calling DisableAnimations alone.
			update(77)
			update(99)
			ctx.After(400*time.Millisecond, func() { update(110) })
			for range 25 {
				h.Frame()
			}

			ctx.DisableAnimations()
			h.Frame()
			if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
				t.Fatalf("%s left work pending after DisableAnimations: animating=%v frameRequested=%v timers=%d",
					tc.name, h.Animating(), h.FrameRequested(), h.Timers())
			}
			afterInstant := bytes.Clone(h.Image().Pix)

			h.Advance(time.Second)
			chart.Repaint()
			h.Frame()
			if !bytes.Equal(afterInstant, h.Image().Pix) {
				t.Fatalf("%s did not settle terrain to final pixels", tc.name)
			}

			// Subsequent normal Replace still resumes animation and settles cleanly.
			update(123)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() && h.Timers() == 0 {
				t.Fatalf("%s did not resume normal animation after DisableAnimations settled", tc.name)
			}
			h.Advance(2 * time.Second)
			h.Frame()
			if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
				t.Fatalf("%s resumed animation did not settle: animating=%v frameRequested=%v timers=%d",
					tc.name, h.Animating(), h.FrameRequested(), h.Timers())
			}
			h.AssertClean()
		})
	}
}

func TestActivityTerrainFastRecoveryNoCameraBounce(t *testing.T) {
	for _, kind := range []string{"inactive", "hidden", "disabled"} {
		t.Run(kind, func(t *testing.T) {
			st := terrainFixture(t)
			hidden := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Hidden(hidden).Disabled(disabled).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					terrain.ActivityTerrain(st, terrain.ActivityTerrainOptions{
						Unit: prop.Str("sessions"),
					}).Label("Activity")
				})
			}, testkit.WithSize(800, 600))
			h.SettleMotion(2 * time.Second)

			// Enter policy-snapped state, switch to TopView, then restore within <100ms.
			switch kind {
			case "inactive":
				h.SetWindowActive(false)
			case "hidden":
				hidden.Set(true)
			case "disabled":
				disabled.Set(true)
			}
			h.Frame()
			st.SetTopView(true)
			h.Frame()
			if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
				t.Fatalf("%s SetTopView scheduled work: animating=%v frameRequested=%v timers=%d",
					kind, h.Animating(), h.FrameRequested(), h.Timers())
			}

			switch kind {
			case "inactive":
				h.SetWindowActive(true)
				h.Frame()
			case "hidden":
				hidden.Set(false)
				h.SettleFrames(2)
			case "disabled":
				disabled.Set(false)
				h.SettleFrames(2)
			}
			if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
				t.Fatalf("fast recovery from %s bounced camera spring: animating=%v frameRequested=%v timers=%d",
					kind, h.Animating(), h.FrameRequested(), h.Timers())
			}
			restored := bytes.Clone(h.Image().Pix)
			h.Advance(80 * time.Millisecond)
			if h.Animating() || h.FrameRequested() || h.Timers() > 0 || !bytes.Equal(restored, h.Image().Pix) {
				t.Fatalf("camera drifted after fast recovery from %s: animating=%v frameRequested=%v timers=%d",
					kind, h.Animating(), h.FrameRequested(), h.Timers())
			}

			// Changing to a new target afterward still animates smoothly.
			st.SetTopView(false)
			h.Frame()
			if !h.Animating() {
				t.Fatalf("subsequent SetTopView after %s recovery did not animate", kind)
			}
			h.SettleMotion(2 * time.Second)
			h.AssertClean()
		})
	}
}
