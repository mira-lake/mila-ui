package button_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
)

func TestUndoButtonLateDisableCancelsDeadline(t *testing.T) {
	const duration = 200 * time.Millisecond
	for _, target := range []string{"button", "parent"} {
		for _, when := range []string{"pending", "deadline"} {
			t.Run(target+"/"+when, func(t *testing.T) {
				var state button.UndoButtonState
				var disableAt time.Time
				calls := 0
				tt := ui.NewTester(func(c *ui.Context) {
					disabled := !disableAt.IsZero() && !c.Now().Before(disableAt)
					parent := ui.Box(c)
					parent.Children(func() {
						b := button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
							Duration: duration, UndoLabel: "Undo", OnCommit: func(uint64) { calls++ },
						})
						if target == "button" && disabled {
							b.Disabled(true)
						}
					})
					if target == "parent" && disabled {
						parent.Disabled(true)
					}
				}, 240, 60)
				click := func(label string) {
					t.Helper()
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
				}
				click("Archive")
				if state.Phase() != button.UndoPending {
					t.Fatal("click did not open the undo window")
				}
				disableAt = tt.Now().Add(duration)
				if when == "pending" {
					tt.Advance(duration / 2)
					disableAt = tt.Now()
					tt.Frame()
					if state.Phase() != button.UndoIdle {
						t.Errorf("disabled pending phase = %v, want idle", state.Phase())
					}
				}
				tt.Advance(2 * duration)
				if calls != 0 || state.Phase() != button.UndoIdle {
					t.Fatalf("disabled deadline: calls=%d phase=%v", calls, state.Phase())
				}

				disableAt = time.Time{}
				tt.Frame()
				click("Archive")
				click("Undo")
				tt.Advance(duration)
				if calls != 0 || state.Phase() != button.UndoIdle {
					t.Fatal("reactivated undo window could not be canceled")
				}
				click("Archive")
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
	var disabled bool
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		b := button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
			Duration: duration, OnCommit: func(uint64) { calls++ },
		})
		if disabled {
			b.Disabled(true).Draw(nil)
		}
	}, 240, 60)
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	disabled = true
	tt.Frame()
	tt.Advance(duration)
	disabled = false
	tt.Frame()
	if calls != 0 || state.Phase() != button.UndoIdle {
		t.Fatalf("re-enabled a suppressed deadline: calls=%d phase=%v", calls, state.Phase())
	}
}

func TestHoldButtonLateDisableAtThreshold(t *testing.T) {
	const duration = 200 * time.Millisecond
	for _, target := range []string{"button", "parent"} {
		t.Run(target, func(t *testing.T) {
			var disableAt time.Time
			confirmed, calls := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				disabled := !disableAt.IsZero() && !c.Now().Before(disableAt)
				parent := ui.Box(c)
				parent.Children(func() {
					b := button.HoldButton(c, &confirmed, "Hold", button.HoldButtonOptions{
						Duration: duration, OnConfirm: func() { calls++ },
					})
					if target == "button" && disabled {
						b.Disabled(true)
					}
				})
				if target == "parent" && disabled {
					parent.Disabled(true)
				}
			}, 200, 60)
			tt.Key(0, ui.KeyTab)
			tt.KeyDown(ui.KeySpace)
			disableAt = tt.Now().Add(duration)
			tt.Advance(duration)
			if calls != 0 || confirmed {
				t.Fatalf("disabled threshold: calls=%d confirmed=%t", calls, confirmed)
			}
			tt.KeyUp(ui.KeySpace)
			disableAt = time.Time{}
			tt.Frame()
			if !tt.Focused("Hold") {
				tt.Key(0, ui.KeyTab)
			}
			tt.KeyDown(ui.KeySpace)
			tt.Advance(duration)
			if calls != 1 || !confirmed {
				t.Fatalf("fresh hold: calls=%d confirmed=%t", calls, confirmed)
			}
		})
	}
}

func TestInactiveWindowPausesHoldAndUndoPaint(t *testing.T) {
	const duration = 2 * time.Second
	for _, kind := range []string{"hold", "undo"} {
		t.Run(kind, func(t *testing.T) {
			var state button.UndoButtonState
			var confirmed bool
			paints := 0
			tt := ui.NewTester(func(c *ui.Context) {
				if kind == "hold" {
					button.HoldButton(c, &confirmed, "Action", button.HoldButtonOptions{Duration: duration})
				} else {
					button.UndoButton(c, &state, "Action", button.UndoButtonOptions{Duration: duration, OnCommit: func(uint64) {}})
				}
				observeButtonPaints(c, &paints)
			}, 260, 80)
			tt.Key(0, ui.KeyTab)
			if kind == "hold" {
				tt.KeyDown(ui.KeySpace)
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			tt.Advance(100 * time.Millisecond)
			tt.SetWindowActive(false)
			count := paints
			tt.Advance(500 * time.Millisecond)
			if tt.FramePending() || paints != count {
				t.Fatalf("inactive countdown: pending=%t extra paints=%d", tt.FramePending(), paints-count)
			}
			tt.SetWindowActive(true)
			count = paints
			tt.Advance(200 * time.Millisecond)
			if paints == count {
				t.Fatal("active countdown did not resume painting")
			}
			tt.Advance(duration)
			if kind == "hold" && !confirmed || kind == "undo" && state.Phase() != button.UndoCommitting {
				t.Fatal("pausing paint discarded an enabled deadline")
			}
		})
	}
}
