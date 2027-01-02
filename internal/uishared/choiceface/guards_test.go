package choiceface

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCardGroupSingularTransformEnabledAndDisabled(t *testing.T) {
	ui.TakeTurn(t)
	selected := ui.NewSignal("a")
	disabled := ui.NewSignal(false)
	var chosen string

	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Box().Style(s.Size(s.Fill), s.Skew(45, 45)).Disabled(disabled).Children(func() {
			group := ui.Column().Role(ui.RoleRadioGroup).FocusGroup(ui.Horizontal | ui.Vertical)
			g := &CardGroup{
				Label: "Choices",
				Radio: true,
				Choose: func(id string, _ ui.Element) {
					chosen = id
					selected.Set(id)
				},
			}
			opts := []CardOption{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}
			MountCards(group, g, readers.List[CardOption]{Static: opts}, func(o CardOption) CardOption { return o }, func(c *Card) {
				el := c.Input(func(blocked ui.Reader[bool]) ui.Element {
					return ui.RadioBase(selected, c.ID).OnClick(func() {
						if !blocked.Peek() {
							selected.Set(c.ID)
						}
					})
				})
				c.Configure(el, func() float32 {
					if selected.Get() == c.ID {
						return 1
					}
					return 0
				})
			})
		})
	}, 400, 200)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if err := tt.Focus("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != "b" || chosen != "b" {
		t.Fatalf("enabled CardGroup under singular transform blocked KeyRight: selected=%q chosen=%q", selected.Peek(), chosen)
	}

	// Disabling the singular-transformed ancestor must synchronously block selection.
	disabled.Set(true)
	tt.Key(0, ui.KeyLeft)
	if selected.Peek() != "b" || chosen != "b" {
		t.Fatalf("disabled CardGroup under singular transform allowed KeyLeft: selected=%q chosen=%q", selected.Peek(), chosen)
	}
}

func TestFeedbackBlockedTracksAncestorDisabled(t *testing.T) {
	t.Run("static-ancestor-disabled-snaps-mark-and-blocks-pulses", func(t *testing.T) {
		ui.TakeTurn(t)
		disabled := ui.NewSignal(true)
		shown := ui.NewSignal(false)
		var mark *ui.Animated
		var pulse *ui.Memo[float32]
		var fire func()
		var cellPulse *CellPulse
		var cell ui.Element

		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				owner := ui.Box().Style(s.Size(40, 40))
				fb := NewFeedback(owner, nil)
				mark = fb.MarkProgress(shown.Get, nil, MarkStrokeEnterSpring, MarkStrokeExitSpring)
				pulse, fire = fb.MicroPulse()

				grid := ui.Box().Style(s.Size(80, 40))
				cellPulse = NewCellPulse(grid)
				grid.Children(func() {
					cell = ui.Box().Style(s.Size(40, 40))
				})
			})
		}, 200, 120)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		shown.Set(true)
		tt.Frame()
		tt.Advance(32 * time.Millisecond)
		if !ui.Untrack(mark.Settled) || mark.Peek() != 1 {
			t.Fatalf("MarkProgress did not snap under disabled ancestor: value=%v settled=%v", mark.Peek(), ui.Untrack(mark.Settled))
		}

		fire()
		tt.Advance(32 * time.Millisecond)
		if got := pulse.Peek(); got != 0 {
			t.Fatalf("MicroPulse animated under disabled ancestor: amount=%v", got)
		}

		cellPulse.Play(cell)
		tt.Advance(32 * time.Millisecond)
		if got := cellPulse.Peek(cell); got != 0 {
			t.Fatalf("CellPulse animated under disabled ancestor: amount=%v", got)
		}
	})

	t.Run("mid-flight-feedback-snaps-on-first-disabled-frame", func(t *testing.T) {
		ui.TakeTurn(t)
		disabled := ui.NewSignal(false)
		shown := ui.NewSignal(false)
		var mark *ui.Animated
		var pulse *ui.Memo[float32]
		var fire func()
		var cellPulse *CellPulse
		var cell ui.Element

		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				owner := ui.Box().Style(s.Size(40, 40))
				fb := NewFeedback(owner, nil)
				mark = fb.MarkProgress(shown.Get, nil, MarkStrokeEnterSpring, MarkStrokeExitSpring)
				pulse, fire = fb.MicroPulse()

				grid := ui.Box().Style(s.Size(80, 40))
				cellPulse = NewCellPulse(grid)
				grid.Children(func() {
					cell = ui.Box().Style(s.Size(40, 40))
				})
			})
		}, 200, 120)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		shown.Set(true)
		fire()
		cellPulse.Play(cell)
		tt.Advance(32 * time.Millisecond)
		if ui.Untrack(mark.Settled) || pulse.Peek() == 0 || cellPulse.Peek(cell) == 0 {
			t.Fatalf("expected active mid-flight animations before disabling: mark=(%v,settled=%v) pulse=%v cell=%v",
				mark.Peek(), ui.Untrack(mark.Settled), pulse.Peek(), cellPulse.Peek(cell))
		}

		// Disabling the ancestor must snap all three feedback springs by the end of the very first Frame.
		disabled.Set(true)
		tt.Frame()
		if !ui.Untrack(mark.Settled) || mark.Peek() != 1 || pulse.Peek() != 0 || cellPulse.Peek(cell) != 0 {
			t.Fatalf("in-flight feedback did not snap on first disabled Frame: mark=(%v,settled=%v) pulse=%v cell=%v",
				mark.Peek(), ui.Untrack(mark.Settled), pulse.Peek(), cellPulse.Peek(cell))
		}

		// Advancing time afterwards must keep all springs settled with zero motion.
		tt.Advance(32 * time.Millisecond)
		if !ui.Untrack(mark.Settled) || mark.Peek() != 1 || pulse.Peek() != 0 || cellPulse.Peek(cell) != 0 {
			t.Fatalf("feedback resumed motion while disabled: mark=(%v,settled=%v) pulse=%v cell=%v",
				mark.Peek(), ui.Untrack(mark.Settled), pulse.Peek(), cellPulse.Peek(cell))
		}
	})
}

func TestSwitchFaceAndCheckboxBoxDefensiveGuards(t *testing.T) {
	t.Run("switch-thumb-geometry-non-finite", func(t *testing.T) {
		nan := float32(math.NaN())
		inf := float32(math.Inf(1))
		for _, tc := range []struct {
			name       string
			pos, swell float32
		}{
			{"nan-pos", nan, 0.2},
			{"nan-swell", 0.5, nan},
			{"inf-pos", inf, 0.2},
			{"inf-swell", 0.5, inf},
			{"both-nan", nan, nan},
		} {
			start, top, w, h := switchThumbGeometry(tc.pos, tc.swell, 16, 16, 2)
			for _, v := range []float32{start, top, w, h} {
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
					t.Fatalf("%s produced non-finite geometry: start=%v top=%v w=%v h=%v", tc.name, start, top, w, h)
				}
			}
		}
	})

	t.Run("checkbox-box-nan-size-uses-default", func(t *testing.T) {
		ui.TakeTurn(t)
		var mark ui.Element
		tt := ui.NewTester(func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceLight))
			owner := ui.Box().Style(s.Size(s.Fill))
			owner.Children(func() {
				mark = CheckboxBox(owner, CheckboxBoxOptions{
					Size: float32(math.NaN()),
				})
			})
		}, 120, 80)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		b := mark.LayoutBounds()
		if b.W != defaultCheckboxSize || b.H != defaultCheckboxSize {
			t.Fatalf("CheckboxBox(Size: NaN) bounds = %+v, want %gx%g", b, defaultCheckboxSize, defaultCheckboxSize)
		}
	})

	t.Run("paint-switch-face-nil-painter", func(t *testing.T) {
		PaintSwitchFace(nil, ui.Rect{W: 36, H: 20}, 16, SwitchPaintState{TravelPos: 0.5, ColorPos: 0.5, Swell: 0.5}, SwitchColors{}, false, false, false)
	})
}

func TestFeedbackSharedProbeIndependentPredicatesAndExternalDisabled(t *testing.T) {
	t.Run("shared-feedback-reuses-single-probe-with-independent-predicates", func(t *testing.T) {
		ui.TakeTurn(t)
		disabled := ui.NewSignal(false)
		shown := ui.NewSignal(false)
		markInstant := ui.NewSignal(false)
		pulseBlocked := ui.NewSignal(true)
		var mark *ui.Animated
		var pulse *ui.Memo[float32]
		var fire func()

		countMade := func(shared bool) int {
			var made int
			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
					owner := ui.Box().Style(s.Size(40, 40))
					if shared {
						fb := NewFeedback(owner, nil)
						mark = fb.MarkProgress(shown.Get, markInstant.Get, MarkStrokeEnterSpring, MarkStrokeExitSpring)
						pulse, fire = fb.MicroPulse(pulseBlocked.Get)
					} else {
						NewFeedback(owner, nil).MarkProgress(shown.Get, markInstant.Get, MarkStrokeEnterSpring, MarkStrokeExitSpring)
						MicroPulse(owner, pulseBlocked.Get)
					}
				})
			}, 160, 100)
			made = tt.Stats().Made
			if !shared {
				internaltest.AssertClean(t, tt)
				tt.Close()
				return made
			}
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			// Pulse is blocked independently while MarkProgress animates.
			shown.Set(true)
			fire()
			tt.Advance(32 * time.Millisecond)
			if ui.Untrack(mark.Settled) || pulse.Peek() != 0 {
				t.Fatalf("independent predicates failed: mark=(%v,settled=%v) pulse=%v", mark.Peek(), ui.Untrack(mark.Settled), pulse.Peek())
			}

			// Unblocking pulse starts it; disabling ancestor snaps both on the first Frame.
			pulseBlocked.Set(false)
			tt.Frame()
			fire()
			tt.Advance(16 * time.Millisecond)
			if pulse.Peek() == 0 {
				t.Fatal("expected unblocked MicroPulse to animate")
			}
			disabled.Set(true)
			tt.Frame()
			if !ui.Untrack(mark.Settled) || mark.Peek() != 1 || pulse.Peek() != 0 {
				t.Fatalf("shared Feedback did not snap on first disabled Frame: mark=(%v,settled=%v) pulse=%v",
					mark.Peek(), ui.Untrack(mark.Settled), pulse.Peek())
			}
			return made
		}

		separateMade := countMade(false)
		sharedMade := countMade(true)
		if sharedMade != separateMade-1 {
			t.Fatalf("shared Feedback Made=%d, separate Made=%d, want exactly 1 fewer probe element", sharedMade, separateMade)
		}
	})

	t.Run("external-disabled-reader-avoids-duplicate-probe-and-snaps-first-frame", func(t *testing.T) {
		ui.TakeTurn(t)
		disabled := ui.NewSignal(false)
		shown := ui.NewSignal(false)
		var mark *ui.Animated

		mountCount := func(reuse bool) int {
			tt := ui.NewTester(func() {
				theme.Adopt(ui.NewSignal(theme.AppearanceLight))
				ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
					owner := ui.Box().Style(s.Size(40, 40))
					dis, _ := paintutil.ObserveDisabled(owner)
					if reuse {
						mark = NewFeedbackWithDisabled(owner, dis, nil).MarkProgress(shown.Get, nil, MarkStrokeEnterSpring, MarkStrokeExitSpring)
					} else {
						NewFeedback(owner, nil).MarkProgress(shown.Get, nil, MarkStrokeEnterSpring, MarkStrokeExitSpring)
					}
				})
			}, 160, 100)
			made := tt.Stats().Made
			if !reuse {
				internaltest.AssertClean(t, tt)
				tt.Close()
				return made
			}
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			shown.Set(true)
			tt.Advance(32 * time.Millisecond)
			if ui.Untrack(mark.Settled) {
				t.Fatalf("expected MarkProgress mid-flight before disabling, got value=%v", mark.Peek())
			}
			disabled.Set(true)
			tt.Frame()
			if !ui.Untrack(mark.Settled) || mark.Peek() != 1 {
				t.Fatalf("external-disabled Feedback did not snap on first disabled Frame: value=%v settled=%v",
					mark.Peek(), ui.Untrack(mark.Settled))
			}
			return made
		}

		dupMade := mountCount(false)
		reusedMade := mountCount(true)
		if reusedMade != dupMade-1 {
			t.Fatalf("reused disabled reader Made=%d, duplicate Made=%d, want exactly 1 fewer probe element", reusedMade, dupMade)
		}
	})
}
