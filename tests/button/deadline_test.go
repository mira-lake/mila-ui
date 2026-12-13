package button_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestUndoButtonLateDisableCancelsDeadline(t *testing.T) {
	const duration = 200 * time.Millisecond
	for _, target := range []string{"button", "parent"} {
		for _, when := range []string{"pending", "deadline"} {
			t.Run(target+"/"+when, func(t *testing.T) {
				var state button.UndoButtonState
				disabled := ui.NewSignal(false)
				calls := 0
				tt := testkit.New(t, func() {
					parent := ui.Box()
					if target == "parent" {
						parent.Disabled(disabled)
					}
					parent.Children(func() {
						b := button.UndoButton(&state, "Archive", button.UndoButtonOptions{
							Duration: duration, UndoLabel: prop.Str("Undo"), OnCommit: func(uint64) { calls++ },
						})
						if target == "button" {
							b.Disabled(disabled)
						}
					})
				}, testkit.WithSize(240, 60))

				tt.MustClick("Archive")
				if state.Phase() != button.UndoPending {
					t.Fatal("click did not open the undo window")
				}
				if when == "pending" {
					tt.Advance(duration / 2)
					disabled.Set(true)
					tt.Frame()
					if state.Phase() != button.UndoIdle {
						t.Errorf("disabled pending phase = %v, want idle", state.Phase())
					}
				} else {
					tt.Advance(duration - 42*time.Millisecond)
					disabled.Set(true)
				}
				tt.Advance(2 * duration)
				if calls != 0 || state.Phase() != button.UndoIdle {
					t.Fatalf("disabled deadline: calls=%d phase=%v", calls, state.Phase())
				}

				disabled.Set(false)
				tt.Frame()
				tt.MustClick("Archive")
				tt.MustClick("Undo")
				tt.Advance(duration)
				if calls != 0 || state.Phase() != button.UndoIdle {
					t.Fatal("reactivated undo window could not be canceled")
				}
				tt.MustClick("Archive")
				tt.Advance(duration)
				if calls != 1 || state.Phase() != button.UndoCommitting {
					t.Fatalf("enabled deadline: calls=%d phase=%v", calls, state.Phase())
				}
			})
		}
	}
}

func TestUndoButtonSuppressedDeadlineCannotReplay(t *testing.T) {
	const duration = 200 * time.Millisecond
	var state button.UndoButtonState
	disabled := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		b := button.UndoButton(&state, "Archive", button.UndoButtonOptions{
			Duration: duration, OnCommit: func(uint64) { calls++ },
		})
		b.Disabled(disabled)
		// Clearing caller Draw slot must not disrupt UndoButton's internal probes or painting.
		b.Draw(nil)
	}, testkit.WithSize(240, 60))
	tt.MustClick("Archive")
	disabled.Set(true)
	tt.Frame()
	tt.Advance(duration)
	disabled.Set(false)
	tt.Frame()
	if calls != 0 || state.Phase() != button.UndoIdle {
		t.Fatalf("re-enabled a suppressed deadline: calls=%d phase=%v", calls, state.Phase())
	}
}

func TestHoldButtonLateDisableAtThreshold(t *testing.T) {
	const duration = 200 * time.Millisecond
	for _, target := range []string{"button", "parent"} {
		t.Run(target, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			confirmed := ui.NewSignal(false)
			calls := 0
			tt := testkit.New(t, func() {
				parent := ui.Box()
				if target == "parent" {
					parent.Disabled(disabled)
				}
				parent.Children(func() {
					b := button.HoldButton(confirmed, "Hold", button.HoldButtonOptions{
						Duration: duration, OnConfirm: func() { calls++ },
					})
					if target == "button" {
						b.Disabled(disabled)
					}
				})
			}, testkit.WithSize(200, 60))
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(duration - 42*time.Millisecond)
			disabled.Set(true)
			tt.Advance(duration)
			if calls != 0 || confirmed.Peek() {
				t.Fatalf("disabled threshold: calls=%d confirmed=%t", calls, confirmed.Peek())
			}
			tt.KeyRelease(0, ui.KeySpace)
			disabled.Set(false)
			tt.Frame()
			if !tt.Focused("Hold") {
				tt.Key(0, ui.KeyTab)
			}
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(duration)
			if calls != 1 || !confirmed.Peek() {
				t.Fatalf("fresh hold: calls=%d confirmed=%t", calls, confirmed.Peek())
			}
		})
	}
}

func TestInactiveWindowPausesHoldAndUndoPaint(t *testing.T) {
	const duration = 2 * time.Second
	for _, kind := range []string{"hold", "undo"} {
		t.Run(kind, func(t *testing.T) {
			var state button.UndoButtonState
			confirmed := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				if kind == "hold" {
					button.HoldButton(confirmed, "Action", button.HoldButtonOptions{Duration: duration})
				} else {
					button.UndoButton(&state, "Action", button.UndoButtonOptions{Duration: duration, OnCommit: func(uint64) {}})
				}
			}, testkit.WithSize(260, 80))
			tt.Key(0, ui.KeyTab)
			if kind == "hold" {
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			tt.Advance(100 * time.Millisecond)
			tt.SetWindowActive(false)
			tt.Advance(50 * time.Millisecond) // drain any in-flight pacer tick from before deactivation
			painted := tt.Stats().Painted
			inactiveSnap := bytes.Clone(tt.Image().Pix)
			tt.Advance(500 * time.Millisecond)
			if tt.FrameRequested() || tt.Stats().Painted != painted || !bytes.Equal(inactiveSnap, tt.Image().Pix) {
				t.Fatalf("inactive countdown: frameRequested=%t extra paints=%d", tt.FrameRequested(), tt.Stats().Painted-painted)
			}
			tt.SetWindowActive(true)
			painted = tt.Stats().Painted
			resumedSnap := bytes.Clone(tt.Image().Pix)
			tt.Advance(200 * time.Millisecond)
			if tt.Stats().Painted == painted || bytes.Equal(resumedSnap, tt.Image().Pix) {
				t.Fatal("active countdown did not resume painting")
			}
			tt.Advance(duration)
			if kind == "hold" && !confirmed.Peek() || kind == "undo" && state.Phase() != button.UndoCommitting {
				t.Fatal("pausing paint discarded an enabled deadline")
			}
		})
	}
}
