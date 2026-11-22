package button_test

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestUndoButtonWindowReceiptsAndRetry(t *testing.T) {
	for _, iconOnly := range []bool{false, true} {
		t.Run(fmt.Sprintf("iconOnly=%v", iconOnly), func(t *testing.T) {
			var state button.UndoButtonState
			var ticket uint64
			calls, builds := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(false))
				button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
					Style: button.Style{ReduceMotion: true, IconOnly: iconOnly}, Icon: icons.Archive(),
					OnCommit: func(id uint64) { calls++; ticket = id },
				})
			}, 400, 100)
			tt.SetLocale("en")
			before, _ := tt.Find("Archive")
			if err := tt.Click("Archive"); err != nil {
				t.Fatal(err)
			}
			if state.Phase() != button.UndoPending || calls != 0 {
				t.Fatalf("click phase=%v calls=%d", state.Phase(), calls)
			}
			if pending, _ := tt.Find("Undo Archive"); pending != before {
				t.Fatalf("label swap changed bounds: %v -> %v", before, pending)
			}
			tt.Advance(time.Second)
			pixels, count := bytes.Clone(tt.Image().Pix), builds
			tt.Advance(200 * time.Millisecond)
			if bytes.Equal(pixels, tt.Image().Pix) || builds != count {
				t.Fatalf("fill must repaint without builds: %d -> %d", count, builds)
			}
			if err := tt.Click("Undo Archive"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(3 * time.Second)
			if state.Phase() != button.UndoIdle || calls != 0 {
				t.Fatal("undo submitted the action")
			}
			_ = tt.Click("Archive")
			tt.Advance(2499 * time.Millisecond)
			if calls != 0 {
				t.Fatal("default window ended before 2.5 seconds")
			}
			tt.Advance(time.Millisecond)
			if calls != 1 || state.Phase() != button.UndoCommitting {
				t.Fatalf("deadline phase=%v calls=%d", state.Phase(), calls)
			}
			info, ok := tt.AccessByRole(ui.RoleButton, "Working")
			if !ok || !info.Disabled || !info.Busy {
				t.Fatalf("committing did not block duplicate activation: %+v", info)
			}
			tt.Advance(10 * time.Second)
			if calls != 1 || state.Phase() != button.UndoCommitting || state.Settled() {
				t.Fatal("time or repaint claimed success or repeated submission")
			}
			first := ticket
			if !state.Complete(ticket, errors.New("unavailable")) || state.Complete(ticket, nil) {
				t.Fatal("receipt did not latch failure once")
			}
			tt.Frame()
			if failed, _ := tt.Find("Failed, retry"); failed != before {
				t.Fatal("failure changed target geometry")
			}
			_ = tt.Click("Failed, retry")
			tt.Advance(2500 * time.Millisecond)
			if calls != 2 || ticket == first || state.Complete(first, nil) {
				t.Fatal("retry reused an old ticket")
			}
			if !state.Complete(ticket, nil) {
				t.Fatal("current success rejected")
			}
			tt.Frame()
			if state.Phase() != button.UndoSucceeded || state.Settled() {
				t.Fatal("success skipped its feedback interval")
			}
			tt.Advance(599 * time.Millisecond)
			if state.Settled() {
				t.Fatal("feedback settled too soon")
			}
			tt.Advance(time.Millisecond)
			if !state.Settled() || tt.FramePending() {
				t.Fatal("success feedback did not settle to idle rendering")
			}
			state.Reset()
			tt.Frame()
			if state.Phase() != button.UndoIdle || state.Settled() || state.Complete(ticket, nil) {
				t.Fatal("reset retained old feedback")
			}
		})
	}
}

func TestUndoButtonCancellationAndLifetime(t *testing.T) {
	for _, mode := range []string{"disabled", "busy", "hidden", "removed", "window-hidden", "duration", "escape", "owner", "close"} {
		t.Run(mode, func(t *testing.T) {
			var original, replacement button.UndoButtonState
			owner := &original
			disabled, busy, hidden, removed, calls := false, false, false, false, 0
			duration := 2 * time.Second
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Children(func() {
					ui.Column(c).Hidden(hidden).Children(func() {
						if !removed {
							c.Key("original")
							button.UndoButton(c, owner, "Archive", button.UndoButtonOptions{
								Style: button.Style{Disabled: disabled, Busy: busy, ReduceMotion: true}, Duration: duration,
								OnCommit: func(uint64) { calls++ },
							})
						}
					})
					ui.Button(c, "Other")
				})
			}, 400, 160)
			tt.SetLocale("en")
			_ = tt.Click("Archive")
			tt.Advance(time.Second)
			switch mode {
			case "disabled":
				disabled = true
			case "busy":
				busy = true
			case "hidden":
				hidden = true
			case "removed":
				removed = true
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "duration":
				duration = time.Second
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "owner":
				owner = &replacement
			case "close":
				original.Close()
				original.Close()
			}
			tt.Frame()
			tt.Advance(3 * time.Second)
			if original.Phase() != button.UndoIdle || calls != 0 {
				t.Fatalf("%s left pending state or submitted: phase=%v calls=%d", mode, original.Phase(), calls)
			}
			disabled, busy, hidden, removed = false, false, false, false
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Advance(3 * time.Second)
			if calls != 0 || tt.FramePending() {
				t.Fatal("canceled window restarted or kept scheduling frames")
			}
		})
	}
}

func TestUndoButtonNativeInputsAndReceiptRemoval(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			var state button.UndoButtonState
			var ticket uint64
			calls, removed := 0, false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Children(func() {
					if !removed {
						c.Key("undo")
						button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
							Duration: 2 * time.Second, Style: button.Style{IconOnly: true, ReduceMotion: true},
							OnCommit: func(id uint64) { calls++; ticket = id },
						})
					}
					ui.Button(c, "Other")
				})
			}, 300, 120)
			tt.SetLocale("en")
			tt.Key(0, ui.KeyTab)
			tt.Key(0, key)
			if state.Phase() != button.UndoPending {
				t.Fatal("native keyboard did not start window")
			}
			tt.Key(0, key)
			if state.Phase() != button.UndoIdle {
				t.Fatal("native keyboard did not undo")
			}
			tt.Key(0, key)
			tt.Key(0, ui.KeyTab) // Blur is allowed; it does not cancel a click intent.
			tt.Advance(2 * time.Second)
			if calls != 1 {
				t.Fatal("2-second window paused on blur")
			}
			if key == ui.KeySpace {
				state.Close()
				state.Close()
				if state.Complete(ticket, nil) || state.Phase() != button.UndoIdle {
					t.Fatal("closed state accepted a late receipt")
				}
				tt.Frame()
				if err := tt.Click("Archive"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(2 * time.Second)
				if calls != 2 || state.Phase() != button.UndoCommitting {
					t.Fatal("remounted state did not accept a new action")
				}
			}
			removed = true
			tt.Frame()
			if state.Complete(ticket, nil) || state.Phase() != button.UndoIdle {
				t.Fatal("detached control accepted a late receipt")
			}
		})
	}
	for _, pointer := range []ui.PointerType{ui.PointerTouch, ui.PointerPen} {
		var state button.UndoButtonState
		tt := ui.NewTester(func(c *ui.Context) {
			button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{OnCommit: func(uint64) {}})
		}, 300, 100)
		tt.UsePointer(pointer, .5)
		_ = tt.Click("Archive")
		if state.Phase() != button.UndoPending {
			t.Fatal("tap did not start the window")
		}
	}
}

func TestUndoButtonOffscreenAndSynchronousReceipt(t *testing.T) {
	var state button.UndoButtonState
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(10).Children(func() {
			button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
				Style:    button.Style{Size: button.Large, IconOnly: true, ReduceMotion: true},
				OnCommit: func(ticket uint64) { calls++; state.Complete(ticket, nil) },
			})
		})
	}, 200, 120)
	if r, _ := tt.Find("Archive"); r.W != 44 || r.H != 44 {
		t.Fatalf("large icon target=%v, want 44 square", r)
	}
	_ = tt.Click("Archive")
	tt.Advance(time.Second)
	tt.SetSize(200, 5)
	tt.Advance(3 * time.Second)
	tt.SetSize(200, 120)
	tt.Advance(3 * time.Second)
	if calls != 0 || state.Phase() != button.UndoIdle {
		t.Fatal("offscreen button submitted on re-entry")
	}
	_ = tt.Click("Archive")
	tt.Advance(2500 * time.Millisecond)
	if calls != 1 || state.Phase() != button.UndoSucceeded {
		t.Fatal("synchronous receipt was lost")
	}
	tt.Advance(600 * time.Millisecond)
	if !state.Settled() {
		t.Fatal("synchronous receipt never settled")
	}
}

func TestUndoButtonUnavailableDoesNotStart(t *testing.T) {
	for _, reason := range []string{"nil-state", "nil-action", "disabled", "busy"} {
		t.Run(reason, func(t *testing.T) {
			var state button.UndoButtonState
			owner, calls := &state, 0
			opts := button.UndoButtonOptions{OnCommit: func(uint64) { calls++ }}
			switch reason {
			case "nil-state":
				owner = nil
			case "nil-action":
				opts.OnCommit = nil
			case "disabled":
				opts.Style.Disabled = true
			case "busy":
				opts.Style.Busy = true
			}
			tt := ui.NewTester(func(c *ui.Context) {
				button.UndoButton(c, owner, "Archive", opts)
			}, 300, 100)
			_ = tt.Click("Archive")
			tt.Advance(4 * time.Second)
			if calls != 0 || state.Phase() != button.UndoIdle {
				t.Fatal("unavailable button started work")
			}
		})
	}
}

func TestUndoButtonSynchronousOutcomes(t *testing.T) {
	for _, outcome := range []string{"success", "failure", "reset"} {
		t.Run(outcome, func(t *testing.T) {
			var state button.UndoButtonState
			calls := 0
			tt := ui.NewTester(func(c *ui.Context) {
				button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
					Style: button.Style{IconOnly: true, ReduceMotion: true},
					OnCommit: func(ticket uint64) {
						calls++
						if state.Phase() != button.UndoCommitting {
							t.Fatal("callback did not receive a committing attempt")
						}
						if outcome == "reset" {
							state.Reset()
							return
						}
						var err error
						if outcome == "failure" {
							err = errors.New("unavailable")
						}
						if !state.Complete(ticket, err) {
							t.Fatal("current synchronous receipt was rejected")
						}
					},
				})
			}, 300, 100)
			tt.SetLocale("en")
			if err := tt.Click("Archive"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(2500 * time.Millisecond)
			label, phase, disabled := "Done", button.UndoSucceeded, true
			if outcome == "failure" {
				label, phase, disabled = "Failed, retry", button.UndoFailed, false
			} else if outcome == "reset" {
				label, phase, disabled = "Archive", button.UndoIdle, false
			}
			info, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || info.Busy || info.Disabled != disabled || state.Phase() != phase {
				t.Fatalf("synchronous %s left incorrect state: phase=%v control=%+v", outcome, state.Phase(), info)
			}
			tt.Advance(3 * time.Second)
			if calls != 1 {
				t.Fatal("synchronous outcome repeated submission")
			}
		})
	}
}
