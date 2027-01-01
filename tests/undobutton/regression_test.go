package undobutton_test

import (
	"errors"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func TestUndoButtonPhaseTransitionDuringPressCancelsRelease(t *testing.T) {
	t.Run("pending-to-failed-does-not-restart-commit", func(t *testing.T) {
		var state undobutton.State
		commits := 0

		h := testkit.New(t, func() {
			undobutton.Button(&state, "Archive", undobutton.Options{
				Duration: 200 * time.Millisecond,
				OnCommit: func(ticket uint64) {
					commits++
					state.Complete(ticket, errors.New("network error"))
				},
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		btn := h.MustAccessByRole(ui.RoleButton, "Archive")
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

		h.ClickAt(pt)
		if state.Phase() != undobutton.Pending {
			t.Fatalf("expected Pending after first click, got %v", state.Phase())
		}

		// Press during Pending intending to cancel; countdown elapses and fails before release.
		h.Press(pt, 0)
		h.Advance(250 * time.Millisecond)
		if state.Phase() != undobutton.Failed || commits != 1 {
			t.Fatalf("expected Failed with 1 commit before release, got phase=%v commits=%d", state.Phase(), commits)
		}

		h.Release(pt)
		if state.Phase() != undobutton.Failed {
			t.Fatalf("releasing cancel press after phase transition changed phase to %v, want Failed", state.Phase())
		}
		h.Advance(250 * time.Millisecond)
		if commits != 1 {
			t.Fatalf("stale cancel release triggered a second commit: commits=%d", commits)
		}
	})

	t.Run("pending-to-idle-reset-does-not-restart-countdown", func(t *testing.T) {
		var state undobutton.State
		commits := 0

		h := testkit.New(t, func() {
			undobutton.Button(&state, "Archive", undobutton.Options{
				Duration: 200 * time.Millisecond,
				OnCommit: func(ticket uint64) { commits++ },
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		btn := h.MustAccessByRole(ui.RoleButton, "Archive")
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

		h.ClickAt(pt)
		h.Press(pt, 0)
		state.Reset()
		h.Release(pt)

		if state.Phase() != undobutton.Idle {
			t.Fatalf("releasing cancel press after host Reset restarted phase=%v, want Idle", state.Phase())
		}
		h.Advance(250 * time.Millisecond)
		if commits != 0 {
			t.Fatalf("stale release triggered commit=%d after Reset", commits)
		}
	})

	t.Run("idle-pointer-roundtrip-enter-cancel-blocks-release", func(t *testing.T) {
		var state undobutton.State
		commits := 0

		h := testkit.New(t, func() {
			undobutton.Button(&state, "Archive", undobutton.Options{
				Duration: 200 * time.Millisecond,
				OnCommit: func(ticket uint64) { commits++ },
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		btn := h.MustAccessByRole(ui.RoleButton, "Archive")
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

		h.Press(pt, 0)
		h.Key(0, ui.KeyEnter)
		if state.Phase() != undobutton.Pending {
			t.Fatalf("expected Pending after Enter while pointer held, got %v", state.Phase())
		}
		h.Key(0, ui.KeyEnter)
		if state.Phase() != undobutton.Idle {
			t.Fatalf("expected Idle after second Enter while pointer held, got %v", state.Phase())
		}
		h.Release(pt)

		if state.Phase() != undobutton.Idle {
			t.Fatalf("releasing pointer after Idle->Pending->Idle roundtrip started phase=%v, want Idle", state.Phase())
		}
		h.Advance(250 * time.Millisecond)
		if commits != 0 {
			t.Fatalf("stale pointer release triggered commit=%d", commits)
		}
	})

	t.Run("idle-space-roundtrip-enter-cancel-blocks-release", func(t *testing.T) {
		var state undobutton.State
		commits := 0

		h := testkit.New(t, func() {
			undobutton.Button(&state, "Archive", undobutton.Options{
				Duration: 200 * time.Millisecond,
				OnCommit: func(ticket uint64) { commits++ },
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		h.MustFocus("Archive")
		h.KeyPress(0, ui.KeySpace)
		h.Key(0, ui.KeyEnter)
		if state.Phase() != undobutton.Pending {
			t.Fatalf("expected Pending after Enter while Space held, got %v", state.Phase())
		}
		h.Key(0, ui.KeyEnter)
		if state.Phase() != undobutton.Idle {
			t.Fatalf("expected Idle after second Enter while Space held, got %v", state.Phase())
		}
		h.KeyRelease(0, ui.KeySpace)

		if state.Phase() != undobutton.Idle {
			t.Fatalf("releasing Space after Idle->Pending->Idle roundtrip started phase=%v, want Idle", state.Phase())
		}
		h.Advance(250 * time.Millisecond)
		if commits != 0 {
			t.Fatalf("stale Space release triggered commit=%d", commits)
		}
	})

	t.Run("failed-pointer-roundtrip-fast-retry-cancels-release", func(t *testing.T) {
		var state undobutton.State
		commits := 0

		h := testkit.New(t, func() {
			undobutton.Button(&state, "Archive", undobutton.Options{
				Duration: 200 * time.Millisecond,
				OnCommit: func(ticket uint64) {
					commits++
					state.Complete(ticket, errors.New("network error"))
				},
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		btn := h.MustAccessByRole(ui.RoleButton, "Archive")
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

		h.ClickAt(pt)
		h.Advance(250 * time.Millisecond)
		if state.Phase() != undobutton.Failed || commits != 1 {
			t.Fatalf("expected initial Failed with commits=1, got phase=%v commits=%d", state.Phase(), commits)
		}

		// Hold pointer on Failed, run another retry via Enter that also fails, then release.
		h.Press(pt, 0)
		h.Key(0, ui.KeyEnter)
		if state.Phase() != undobutton.Pending {
			t.Fatalf("expected Pending after Enter retry while pointer held, got %v", state.Phase())
		}
		h.Advance(250 * time.Millisecond)
		if state.Phase() != undobutton.Failed || commits != 2 {
			t.Fatalf("expected second Failed before release, got phase=%v commits=%d", state.Phase(), commits)
		}
		h.Release(pt)

		if state.Phase() != undobutton.Failed {
			t.Fatalf("releasing pointer after Failed->Pending->Failed roundtrip started phase=%v, want Failed", state.Phase())
		}
		h.Advance(250 * time.Millisecond)
		if commits != 2 {
			t.Fatalf("stale pointer release triggered extra commit: commits=%d, want 2", commits)
		}
	})

	t.Run("failed-space-roundtrip-fast-retry-cancels-release", func(t *testing.T) {
		var state undobutton.State
		commits := 0

		h := testkit.New(t, func() {
			undobutton.Button(&state, "Archive", undobutton.Options{
				Duration: 200 * time.Millisecond,
				OnCommit: func(ticket uint64) {
					commits++
					state.Complete(ticket, errors.New("network error"))
				},
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		h.MustFocus("Archive")
		h.Key(0, ui.KeyEnter)
		h.Advance(250 * time.Millisecond)
		if state.Phase() != undobutton.Failed || commits != 1 {
			t.Fatalf("expected initial Failed with commits=1, got phase=%v commits=%d", state.Phase(), commits)
		}

		h.KeyPress(0, ui.KeySpace)
		h.Key(0, ui.KeyEnter)
		if state.Phase() != undobutton.Pending {
			t.Fatalf("expected Pending after Enter retry while Space held, got %v", state.Phase())
		}
		h.Advance(250 * time.Millisecond)
		if state.Phase() != undobutton.Failed || commits != 2 {
			t.Fatalf("expected second Failed before Space release, got phase=%v commits=%d", state.Phase(), commits)
		}
		h.KeyRelease(0, ui.KeySpace)

		if state.Phase() != undobutton.Failed {
			t.Fatalf("releasing Space after Failed->Pending->Failed roundtrip started phase=%v, want Failed", state.Phase())
		}
		h.Advance(250 * time.Millisecond)
		if commits != 2 {
			t.Fatalf("stale Space release triggered extra commit: commits=%d, want 2", commits)
		}
	})
}

func TestUndoHiddenBeforeDispatch(t *testing.T) {
	for _, target := range []string{"button", "parent"} {
		t.Run(target, func(t *testing.T) {
			var state undobutton.State
			t.Cleanup(state.Reset)
			var parent, btn ui.Element
			calls := 0
			h := testkit.New(t, func() {
				parent = ui.Column().Children(func() {
					btn = undobutton.Button(&state, "Archive", undobutton.Options{Duration: 64 * time.Millisecond, OnCommit: func(uint64) { calls++ }})
				})
			}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if state.Phase() != undobutton.Pending {
				t.Fatalf("phase before hiding = %v", state.Phase())
			}
			if target == "button" {
				btn.Hidden(true)
			} else {
				parent.Hidden(true)
			}
			h.SettleFrames(4)
			if calls != 1 || state.Phase() != undobutton.Committing {
				t.Fatalf("hidden button must commit once: calls=%d phase=%v", calls, state.Phase())
			}
		})
	}
}

func TestUndoScrolledBeforeDispatch(t *testing.T) {
	var state undobutton.State
	t.Cleanup(state.Reset)
	scroll := ui.NewScrollState()
	calls := 0
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(320, 80)).TrackScroll(scroll).Children(func() {
			undobutton.Button(&state, "Archive", undobutton.Options{Duration: 64 * time.Millisecond, OnCommit: func(uint64) { calls++ }})
			ui.Box().Style(s.Size(100, 500), s.NoShrink(true))
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if state.Phase() != undobutton.Pending {
		t.Fatal("expected pending commit")
	}
	scroll.ScrollTo(0, 300)
	h.SettleFrames(4)
	if calls != 1 || state.Phase() != undobutton.Committing {
		t.Fatalf("offscreen button must commit once: calls=%d phase=%v", calls, state.Phase())
	}
}

func TestUndoDeadlineIndependentOfFocus(t *testing.T) {
	var elapsed [2]time.Duration
	var frame time.Duration
	const delay = 64 * time.Millisecond
	for i := range elapsed {
		var state undobutton.State
		var started time.Time
		h := testkit.New(t, func() {
			undobutton.Button(&state, "Archive", undobutton.Options{Duration: delay, OnCommit: func(uint64) { elapsed[i] = ui.Current().Now().Sub(started) }})
			ui.Button("Other")
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.Key(0, ui.KeyTab)
		started = h.Now()
		h.Key(0, ui.KeyEnter)
		frame = h.Now().Sub(started)
		if i == 1 {
			h.Key(0, ui.KeyTab)
		}
		h.SettleFrames(6)
	}
	if elapsed[0] != elapsed[1] || elapsed[0] < delay || elapsed[0] > delay+frame {
		t.Fatalf("commit after %v, want %v within one frame", elapsed, delay)
	}
}

func TestUndoCommitCanFocusNextField(t *testing.T) {
	show := ui.NewSignal(false)
	var state undobutton.State
	var next ui.Element
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			undobutton.Button(&state, "Archive", undobutton.Options{Duration: 64 * time.Millisecond, OnCommit: func(uint64) {
				show.Set(true)
				ui.Flush()
				next.Focus()
			}})
			ui.Show(show, func() { next = ui.Button("Next") })
		})
	}, testkit.WithSize(320, 160))
	h.MustClick("Archive")
	h.Advance(time.Second)
	if !show.Peek() || !h.Focused("Next") {
		t.Fatalf("committed=%t focus=%t", show.Peek(), h.Focused("Next"))
	}
}

// Disabling or unmounting a sibling countdown during another commit does not
// cancel it; only an explicit State.Reset withdraws a same-frame peer.
func TestUndoSameFrameCommits(t *testing.T) {
	for _, change := range []string{"disable", "remove", "reset"} {
		t.Run(change, func(t *testing.T) {
			var group, item undobutton.State
			t.Cleanup(group.Reset)
			t.Cleanup(item.Reset)
			locked := ui.NewSignal(false)
			var calls int
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					undobutton.Button(&group, "Archive group", undobutton.Options{
						Duration: 95 * time.Millisecond, OnCommit: func(uint64) {
							locked.Set(true)
							if change == "reset" {
								item.Reset()
							}
						},
					})
					ui.Show(func() bool { return change != "remove" || !locked.Get() }, func() {
						undobutton.Button(&item, "Archive item", undobutton.Options{
							Duration: 80 * time.Millisecond, OnCommit: func(uint64) { calls++ },
						}).Disabled(func() bool { return change == "disable" && locked.Get() })
					})
				})
			}, testkit.WithSize(320, 180), testkit.WithReduceMotion(true))
			// Clicks are one frame apart. Both deadlines fall in the same frame,
			// with the group first.
			h.MustClick("Archive group")
			h.MustClick("Archive item")
			if group.Phase() != undobutton.Pending || item.Phase() != undobutton.Pending {
				t.Fatal("both countdowns must be pending")
			}
			h.SettleFrames(10)
			wantCalls := 1
			if change == "reset" {
				wantCalls = 0
			}
			if !locked.Peek() || calls != wantCalls {
				t.Fatalf("%s: group committed=%t item commits=%d want=%d", change, locked.Peek(), calls, wantCalls)
			}
		})
	}
}

func TestUndoCommitThemeLifetime(t *testing.T) {
	var appearance, archive undobutton.State
	var c *ui.Context
	var archived bool
	h := testkit.New(t, func() {
		c = ui.Current()
		ui.Column().Children(func() {
			undobutton.Button(&appearance, "Apply dark theme", undobutton.Options{
				Duration: 64 * time.Millisecond, OnCommit: func(uint64) { theme.Adopt(ui.NewSignal(theme.AppearanceDark)) },
			})
			undobutton.Button(&archive, "Archive", undobutton.Options{
				Duration: 64 * time.Millisecond, OnCommit: func(uint64) { archived = true },
			})
		})
	}, testkit.WithSize(320, 180), testkit.WithReduceMotion(true))
	initial := c.Theme()
	h.MustClick("Apply dark theme")
	h.Advance(time.Second)
	dark := c.Theme()
	if dark == initial {
		t.Fatal("theme did not change")
	}
	h.MustClick("Archive")
	h.Advance(time.Second)
	if !archived || c.Theme() != dark {
		t.Fatalf("archived=%t adopted theme retained=%t", archived, c.Theme() == dark)
	}
}

func TestUndoCommitKeepsKeyboardPosition(t *testing.T) {
	for _, fail := range []bool{true, false} {
		var state undobutton.State
		var ticket uint64
		h := testkit.New(t, func() {
			ui.Column().Children(func() {
				ui.Button("Before")
				undobutton.Button(&state, "Archive", undobutton.Options{
					Duration: 200 * time.Millisecond,
					OnCommit: func(id uint64) { ticket = id },
				})
				ui.Button("After")
			})
		})
		h.MustFocus("Archive")
		h.Key(0, ui.KeyEnter)
		h.Advance(300 * time.Millisecond)
		if state.Phase() != undobutton.Committing {
			t.Fatal("commit did not start")
		}
		if fail {
			state.Complete(ticket, errors.New("offline"))
			h.Frame()
			h.Key(0, ui.KeyEnter)
			if state.Phase() != undobutton.Pending {
				t.Error("Enter did not retry the failed action")
			}
		} else {
			state.Complete(ticket, nil)
			h.Frame()
			h.Key(0, ui.KeyTab)
			if !h.Focused("After") {
				t.Error("Tab lost its position after commit")
			}
		}
	}
}
