package undobutton_test

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func TestUndoButtonWindowReceiptsAndRetry(t *testing.T) {
	for _, iconOnly := range []bool{false, true} {
		t.Run(fmt.Sprintf("iconOnly=%v", iconOnly), func(t *testing.T) {
			var state undobutton.State
			var ticket uint64
			calls := 0
			tt := testkit.New(t, func() {
				undobutton.Button(&state, "Archive", undobutton.Options{
					Style: button.Style{IconOnly: iconOnly}, Icon: icons.Archive,
					OnCommit: func(id uint64) { calls++; ticket = id },
				})
			}, testkit.WithSize(400, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			before := tt.MustFind("Archive")
			tt.MustClick("Archive")
			if state.Phase() != undobutton.Pending || calls != 0 {
				t.Fatalf("click phase=%v calls=%d", state.Phase(), calls)
			}
			if pending := tt.MustFind("Undo Archive"); pending != before {
				t.Fatalf("label swap changed bounds: %v -> %v", before, pending)
			}
			tt.Advance(time.Second)
			pixels := bytes.Clone(tt.Image().Pix)
			tt.AssertBudget("undo fill paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				tt.Advance(200 * time.Millisecond)
			})
			if bytes.Equal(pixels, tt.Image().Pix) {
				t.Fatal("fill did not repaint during undo window")
			}
			tt.MustClick("Undo Archive")
			tt.Advance(3 * time.Second)
			if state.Phase() != undobutton.Idle || calls != 0 {
				t.Fatal("undo submitted the action")
			}
			tt.MustClick("Archive")
			tt.Advance(2460 * time.Millisecond)
			if calls != 0 {
				t.Fatal("default window ended before 2.5 seconds")
			}
			tt.Advance(40 * time.Millisecond)
			if calls != 1 || state.Phase() != undobutton.Committing {
				t.Fatalf("deadline phase=%v calls=%d", state.Phase(), calls)
			}
			info := tt.MustAccessByRole(ui.RoleButton, "Working")
			if !info.Disabled || !info.Busy {
				t.Fatalf("committing did not block duplicate activation: %+v", info)
			}
			tt.Advance(10 * time.Second)
			if calls != 1 || state.Phase() != undobutton.Committing || state.Settled() {
				t.Fatal("time or repaint claimed success or repeated submission")
			}
			first := ticket
			if !state.Complete(ticket, errors.New("unavailable")) || state.Complete(ticket, nil) {
				t.Fatal("receipt did not latch failure once")
			}
			tt.Frame()
			if failed := tt.MustAccessByRole(ui.RoleButton, "Failed, retry").Bounds; failed != before {
				t.Fatal("failure changed target geometry")
			}
			tt.MustClick("Failed, retry")
			tt.Advance(2500 * time.Millisecond)
			if calls != 2 || ticket == first || state.Complete(first, nil) {
				t.Fatal("retry reused an old ticket")
			}
			if !state.Complete(ticket, nil) {
				t.Fatal("current success rejected")
			}
			tt.Frame()
			if state.Phase() != undobutton.Succeeded || state.Settled() {
				t.Fatal("success skipped its feedback interval")
			}
			tt.Advance(560 * time.Millisecond)
			if state.Settled() {
				t.Fatal("feedback settled too soon")
			}
			tt.Advance(40 * time.Millisecond)
			if !state.Settled() || testkit.MotionPending(tt) {
				t.Fatalf("success feedback did not settle to idle rendering: settled=%v pending=%v", state.Settled(), testkit.MotionPending(tt))
			}
			state.Reset()
			tt.Frame()
			if state.Phase() != undobutton.Idle || state.Settled() || state.Complete(ticket, nil) {
				t.Fatal("reset retained old feedback")
			}
		})
	}
}

func TestUndoButtonLabelChangeKeepsDeadline(t *testing.T) {
	label := ui.NewSignal("Archive")
	var state undobutton.State
	var ticket uint64
	calls := 0
	tt := testkit.New(t, func() {
		undobutton.Button(&state, ui.NewMemo(label.Get), undobutton.Options{
			Duration: time.Second,
			OnCommit: func(id uint64) { calls++; ticket = id },
		})
	})
	tt.SetLocale("en")
	tt.Frame()
	tt.MustClick("Archive")
	tt.Advance(500 * time.Millisecond)
	label.Set("Remove")
	tt.Frame()
	tt.MustAccessByRole(ui.RoleButton, "Undo Remove")
	tt.Advance(250 * time.Millisecond)
	if state.Phase() != undobutton.Pending || calls != 0 {
		t.Fatalf("undo window ended early after a label change: phase=%v calls=%d", state.Phase(), calls)
	}
	tt.Advance(250 * time.Millisecond)
	if calls != 1 || state.Phase() != undobutton.Committing {
		t.Fatalf("undo deadline after a label change: phase=%v calls=%d", state.Phase(), calls)
	}
	if !state.Complete(ticket, nil) {
		t.Fatalf("label change interrupted commit: phase=%v ticket=%d", state.Phase(), ticket)
	}
}

func TestUndoButtonPressCannotCrossStateChange(t *testing.T) {
	for _, input := range []string{"pointer", "Space"} {
		t.Run(input, func(t *testing.T) {
			var first, second undobutton.State
			owner := ui.NewSignal(&first)
			var ticket uint64
			calls := 0
			tt := testkit.New(t, func() {
				ui.DynamicOn(owner.Get, func(st *undobutton.State) {
					undobutton.Button(st, "Archive", undobutton.Options{
						Duration: time.Second,
						OnCommit: func(id uint64) { calls++; ticket = id },
					})
				})
			})
			pt := tt.MustFind("Archive").Center()
			if input == "pointer" {
				tt.Press(pt, 0)
			} else {
				tt.MustFocus("Archive")
				tt.KeyPress(0, ui.KeySpace)
			}
			owner.Set(&second)
			tt.Frame()
			if input == "pointer" {
				tt.Release(pt)
			} else {
				tt.KeyRelease(0, ui.KeySpace)
			}
			if first.Phase() != undobutton.Idle || second.Phase() != undobutton.Idle {
				t.Errorf("stale release opened an undo window: first=%v second=%v", first.Phase(), second.Phase())
			}
			tt.Advance(2 * time.Second)
			if calls != 0 {
				t.Fatalf("stale release committed %d times", calls)
			}
			if input == "pointer" {
				tt.MustClick("Archive")
			} else {
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeySpace)
			}
			tt.Advance(time.Second)
			if calls != 1 || first.Phase() != undobutton.Idle || !second.Complete(ticket, nil) {
				t.Fatalf("fresh press: calls=%d first=%v second=%v ticket=%d", calls, first.Phase(), second.Phase(), ticket)
			}
		})
	}
}

func TestUndoButtonEscapePropagatesWithoutCanceling(t *testing.T) {
	var state undobutton.State
	var escapes, modified, commits int
	tt := testkit.New(t, func() {
		ui.Column().
			OnShortcut(0, ui.KeyEscape, func() { escapes++ }).
			OnShortcut(ui.Shift, ui.KeyEscape, func() { modified++ }).
			Children(func() {
				undobutton.Button(&state, "Archive", undobutton.Options{
					OnCommit: func(uint64) { commits++ },
				})
			})
	})
	tt.MustFocus("Archive")
	tt.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Errorf("idle Escape reached parent %d times, want one", escapes)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEscape)
	if modified != 1 || state.Phase() != undobutton.Pending {
		t.Fatalf("modified Escape: parent=%d phase=%v", modified, state.Phase())
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	if escapes != 3 || state.Phase() != undobutton.Pending {
		t.Errorf("pending Escape must propagate and not cancel: parent=%d phase=%v", escapes, state.Phase())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(3 * time.Second)
	if escapes != 4 || commits != 1 || state.Phase() != undobutton.Committing {
		t.Fatalf("after Escape: parent=%d commits=%d phase=%v", escapes, commits, state.Phase())
	}
	state.Reset()
}

func TestUndoButtonReceiptsAreIsolatedAcrossInstances(t *testing.T) {
	var first, second undobutton.State
	var firstTicket, secondTicket uint64
	duration := time.Second
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			undobutton.Button(&first, "Archive", undobutton.Options{
				Duration: duration,
				OnCommit: func(ticket uint64) { firstTicket = ticket },
			})
			undobutton.Button(&second, "Remove", undobutton.Options{
				Duration: duration,
				OnCommit: func(ticket uint64) { secondTicket = ticket },
			})
		})
	}, testkit.WithSize(400, 160))
	tt.SetLocale("en")
	tt.Frame()
	for _, label := range []string{"Archive", "Remove"} {
		tt.MustClick(label)
	}
	if first.Phase() != undobutton.Pending || second.Phase() != undobutton.Pending {
		t.Fatalf("expected two pending actions, got phases %v and %v", first.Phase(), second.Phase())
	}
	tt.Advance(duration)
	if first.Phase() != undobutton.Committing || second.Phase() != undobutton.Committing {
		t.Fatalf("expected two committing actions, got phases %v and %v", first.Phase(), second.Phase())
	}
	if second.Complete(firstTicket, nil) {
		t.Fatalf("second action Complete(%d, nil) = true for first action's ticket (own ticket %d)", firstTicket, secondTicket)
	}
	if first.Complete(secondTicket, nil) {
		t.Fatalf("first action Complete(%d, nil) = true for second action's ticket (own ticket %d)", secondTicket, firstTicket)
	}
	if firstTicket == 0 || secondTicket == 0 {
		t.Fatalf("OnCommit issued a zero ticket: first=%d second=%d", firstTicket, secondTicket)
	}
	if first.Complete(0, nil) || second.Complete(0, nil) {
		t.Fatal("accepted a zero ticket while committing")
	}
	if !first.Complete(firstTicket, nil) || !second.Complete(secondTicket, nil) {
		t.Fatal("one of the actions rejected its own ticket")
	}
	if first.Phase() != undobutton.Succeeded || second.Phase() != undobutton.Succeeded {
		t.Fatalf("expected two successful actions, got phases %v and %v", first.Phase(), second.Phase())
	}
}

func TestUndoButtonCancellationAndLifetime(t *testing.T) {
	for _, mode := range []string{"disabled", "busy", "hidden", "removed", "window-hidden", "duration", "escape", "owner", "close", "second-click"} {
		t.Run(mode, func(t *testing.T) {
			var original, replacement undobutton.State
			t.Cleanup(original.Reset)
			t.Cleanup(replacement.Reset)
			owner := ui.NewSignal(&original)
			disabled := ui.NewSignal(false)
			busy := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			removed := ui.NewSignal(false)
			duration := ui.NewSignal(2 * time.Second)
			calls := 0
			tt := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Column().Hidden(hidden).Children(func() {
						ui.Show(func() bool { return !removed.Get() }, func() {
							type undoKey struct {
								st  *undobutton.State
								dur time.Duration
							}
							ui.DynamicOn(func() undoKey {
								return undoKey{st: owner.Get(), dur: duration.Get()}
							}, func(k undoKey) {
								undobutton.Button(k.st, "Archive", undobutton.Options{
									Style: button.Style{
										Busy: busy.Get,
									},
									Duration: k.dur,
									OnCommit: func(uint64) { calls++ },
								}).Disabled(disabled)
							})
						})
					})
					ui.Button("Other")
				})
			}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.MustClick("Archive")
			tt.Advance(time.Second)
			cancels := false
			switch mode {
			case "disabled":
				disabled.Set(true)
			case "busy":
				busy.Set(true)
			case "hidden":
				hidden.Set(true)
			case "removed":
				removed.Set(true)
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "duration":
				duration.Set(time.Second)
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "owner":
				owner.Set(&replacement)
			case "close":
				cancels = true
				original.Reset()
				original.Reset()
			case "second-click":
				cancels = true
				tt.MustClick("Undo Archive")
			}
			tt.Frame()
			tt.Advance(3 * time.Second)
			if cancels {
				if original.Phase() != undobutton.Idle || calls != 0 {
					t.Fatalf("%s left pending state or submitted: phase=%v calls=%d", mode, original.Phase(), calls)
				}
			} else {
				if original.Phase() != undobutton.Committing || calls != 1 {
					t.Fatalf("%s canceled countdown instead of committing once: phase=%v calls=%d", mode, original.Phase(), calls)
				}
				original.Reset()
			}
			disabled.Set(false)
			busy.Set(false)
			hidden.Set(false)
			removed.Set(false)
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Advance(3 * time.Second)
			wantCalls := 1
			if cancels {
				wantCalls = 0
			}
			if calls != wantCalls || testkit.MotionPending(tt) {
				t.Fatalf("%s left extra commits or pending motion: calls=%d want=%d pending=%v", mode, calls, wantCalls, testkit.MotionPending(tt))
			}
		})
	}
}

func TestUndoButtonNativeInputsAndReceiptRemoval(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			var state undobutton.State
			var ticket uint64
			removed := ui.NewSignal(false)
			calls := 0
			tt := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Show(func() bool { return !removed.Get() }, func() {
						undobutton.Button(&state, "Archive", undobutton.Options{
							Duration: 2 * time.Second, Style: button.Style{IconOnly: true},
							OnCommit: func(id uint64) { calls++; ticket = id },
						})
					})
					ui.Button("Other")
				})
			}, testkit.WithSize(300, 120), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			tt.Key(0, key)
			if state.Phase() != undobutton.Pending {
				t.Fatal("native keyboard did not start window")
			}
			tt.Key(0, key)
			if state.Phase() != undobutton.Idle {
				t.Fatal("native keyboard did not undo")
			}
			tt.Key(0, key)
			tt.Key(0, ui.KeyTab) // Blur is allowed; it does not cancel a click intent.
			tt.Advance(2 * time.Second)
			if calls != 1 {
				t.Fatal("2-second window paused on blur")
			}
			if key == ui.KeySpace {
				state.Reset()
				state.Reset()
				if state.Complete(ticket, nil) || state.Phase() != undobutton.Idle {
					t.Fatal("closed state accepted a late receipt")
				}
				tt.Frame()
				tt.MustClick("Archive")
				tt.Advance(2 * time.Second)
				if calls != 2 || state.Phase() != undobutton.Committing {
					t.Fatal("remounted state did not accept a new action")
				}
			}
			removed.Set(true)
			tt.Frame()
			if !state.Complete(ticket, nil) || state.Phase() != undobutton.Succeeded {
				t.Fatal("unmounted state rejected a valid receipt")
			}
			tt.Advance(700 * time.Millisecond)
			if !state.Settled() {
				t.Fatal("unmounted receipt did not settle")
			}
			state.Reset()
		})
	}
	for _, pointer := range []ui.PointerType{ui.PointerTouch, ui.PointerPen} {
		var state undobutton.State
		tt := testkit.New(t, func() {
			undobutton.Button(&state, "Archive", undobutton.Options{OnCommit: func(uint64) {}})
		}, testkit.WithSize(300, 100))
		tt.UsePointer(pointer, .5)
		tt.MustClick("Archive")
		if state.Phase() != undobutton.Pending {
			t.Fatal("tap did not start the window")
		}
	}
}

func TestUndoButtonOffscreenAndSynchronousReceipt(t *testing.T) {
	var state undobutton.State
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			undobutton.Button(&state, "Archive", undobutton.Options{
				Style:    button.Style{Size: button.Large, IconOnly: true},
				OnCommit: func(ticket uint64) { calls++; state.Complete(ticket, nil) },
			})
		})
	}, testkit.WithSize(200, 120), testkit.WithReduceMotion(true))
	if r := tt.MustFind("Archive"); r.W != 44 || r.H != 44 {
		t.Fatalf("large icon target=%v, want 44 square", r)
	}
	tt.MustClick("Archive")
	tt.Advance(time.Second)
	tt.Resize(200, 5)
	tt.Advance(3 * time.Second)
	tt.Resize(200, 120)
	if calls != 1 || state.Phase() != undobutton.Succeeded || !state.Settled() {
		t.Fatalf("offscreen button did not commit and settle once: calls=%d phase=%v settled=%v", calls, state.Phase(), state.Settled())
	}
	state.Reset()
	tt.Frame()
	tt.MustClick("Archive")
	tt.Advance(2500 * time.Millisecond)
	if calls != 2 || state.Phase() != undobutton.Succeeded {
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
			var state undobutton.State
			owner, calls := &state, 0
			dis := false
			opts := undobutton.Options{OnCommit: func(uint64) { calls++ }}
			switch reason {
			case "nil-state":
				owner = nil
			case "nil-action":
				opts.OnCommit = nil
			case "disabled":
				dis = true
			case "busy":
				opts.Style.Busy = prop.True
			}
			tt := testkit.New(t, func() {
				b := undobutton.Button(owner, "Archive", opts)
				if dis {
					b.Disabled(true)
				}
			}, testkit.WithSize(300, 100))
			_ = tt.Click("Archive")
			tt.Advance(4 * time.Second)
			if calls != 0 || state.Phase() != undobutton.Idle {
				t.Fatal("unavailable button started work")
			}
		})
	}
}

func TestUndoButtonSynchronousOutcomes(t *testing.T) {
	for _, outcome := range []string{"success", "failure", "reset"} {
		t.Run(outcome, func(t *testing.T) {
			var state undobutton.State
			calls := 0
			tt := testkit.New(t, func() {
				undobutton.Button(&state, "Archive", undobutton.Options{
					Style: button.Style{IconOnly: true},
					OnCommit: func(ticket uint64) {
						calls++
						if state.Phase() != undobutton.Committing {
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
			}, testkit.WithSize(300, 100), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()
			tt.MustClick("Archive")
			tt.Advance(2500 * time.Millisecond)
			label, phase, disabled := "Done", undobutton.Succeeded, true
			if outcome == "failure" {
				label, phase, disabled = "Failed, retry", undobutton.Failed, false
			} else if outcome == "reset" {
				label, phase, disabled = "Archive", undobutton.Idle, false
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

func TestUndoButtonOLEDPendingHoverAndSuccessReceipt(t *testing.T) {
	variants := []struct {
		name    string
		variant button.Variant
	}{
		{"quiet", button.Quiet},
		{"neutral", button.Neutral},
		{"primary", button.Primary},
		{"danger", button.Danger},
	}
	for _, highContrast := range []bool{false, true} {
		for _, v := range variants {
			for _, iconOnly := range []bool{false, true} {
				t.Run(fmt.Sprintf("hc=%t/%s/iconOnly=%t", highContrast, v.name, iconOnly), func(t *testing.T) {
					var state undobutton.State
					var ticket uint64
					tt := testkit.New(t, func() {
						tokens := theme.TokensOf()
						ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Padding(20),
							s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
						).Children(func() {
							undobutton.Button(&state, "Archive", undobutton.Options{
								Style: button.Style{
									Variant:  v.variant,
									Size:     button.Small,
									IconOnly: iconOnly,
								},
								Icon: icons.Archive,
								OnCommit: func(id uint64) {
									ticket = id
								},
							})
						})
					}, testkit.WithSize(320, 120), testkit.WithAppearanceOptions(theme.AppearanceOptions{
						Mode:         theme.AppearanceBlack,
						HighContrast: highContrast,
					}), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
					tok := tt.Tokens().Peek()
					tt.SetLocale("en")
					tt.Frame()

					r := tt.MustFind("Archive")
					tt.MustClick("Archive")
					if state.Phase() != undobutton.Pending {
						t.Fatalf("phase = %v, want Pending", state.Phase())
					}
					tt.MoveTo(ui.Point{})
					tt.Advance(500 * time.Millisecond)
					if v.variant == button.Quiet || (iconOnly && v.variant != button.Primary && v.variant != button.Danger) {
						midX, topEdgeY := int(r.X+r.W/2), int(r.Y)
						unhoveredTop := tt.Image().RGBAAt(midX, topEdgeY)
						tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
						tt.Frame()
						hoveredTop := tt.Image().RGBAAt(midX, topEdgeY)
						if unhoveredTop == hoveredTop {
							t.Fatalf("OLED pending hover produced zero border change at (%d,%d): %v", midX, topEdgeY, hoveredTop)
						}
						tt.MoveTo(ui.Point{})
						tt.Frame()
					}

					tt.Advance(2 * time.Second)
					if state.Phase() != undobutton.Committing {
						t.Fatalf("phase at 2.5s = %v, want Committing", state.Phase())
					}
					if !state.Complete(ticket, nil) {
						t.Fatal("success receipt rejected")
					}
					tt.Frame()
					info := tt.MustAccessByRole(ui.RoleButton, "Done")
					if !info.Disabled || state.Phase() != undobutton.Succeeded {
						t.Fatalf("success state must remain disabled: phase=%v info=%+v", state.Phase(), info)
					}

					img := tt.Image()
					wantBorder := color.RGBA{R: tok.Status.Success.Border.R, G: tok.Status.Success.Border.G, B: tok.Status.Success.Border.B, A: 255}
					wantFill := color.RGBA{R: tok.Status.Success.SurfaceHover.R, G: tok.Status.Success.SurfaceHover.G, B: tok.Status.Success.SurfaceHover.B, A: 255}
					borderHits := 0
					for x := int(r.X) + 6; x < int(r.X+r.W)-6; x++ {
						if img.RGBAAt(x, int(r.Y)) == wantBorder || img.RGBAAt(x, int(r.Y)+1) == wantBorder {
							borderHits++
						}
					}
					if borderHits < 4 {
						t.Fatalf("OLED success border covered by fill: borderHits=%d want >= 4 (%v) topPx=%v",
							borderHits, wantBorder, img.RGBAAt(int(r.X+r.W/2), int(r.Y)))
					}
					if px := img.RGBAAt(int(r.X)+3, int(r.Y)+3); px != wantFill {
						t.Fatalf("OLED success interior = %v, want Status.Success.SurfaceHover %v", px, wantFill)
					}
					maxContrast := 1.0
					for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
						for x := int(r.X) + 3; x < int(r.X+r.W)-3; x++ {
							p := img.RGBAAt(x, y)
							c := s.RGB(p.R, p.G, p.B)
							if ratio := theme.ContrastRatio(c, tok.Status.Success.SurfaceHover); ratio > maxContrast {
								maxContrast = ratio
							}
						}
					}
					if maxContrast < theme.ContrastNormalText {
						t.Fatalf("OLED success foreground peak contrast = %.2f, want >= 4.5:1", maxContrast)
					}
				})
			}
		}
	}
}

func TestUndoButtonLightDarkSuccessReceipt(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, highContrast := range []bool{false, true} {
			for _, iconOnly := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/hc=%t/iconOnly=%t", mode, highContrast, iconOnly), func(t *testing.T) {
					var state undobutton.State
					var ticket uint64
					tt := testkit.New(t, func() {
						tokens := theme.TokensOf()
						ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Padding(20),
							s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
						).Children(func() {
							undobutton.Button(&state, "Archive", undobutton.Options{
								Style: button.Style{
									Variant:  button.Neutral,
									Size:     button.Small,
									IconOnly: iconOnly,
								},
								Icon:     icons.Archive,
								OnCommit: func(id uint64) { ticket = id },
							})
						})
					}, testkit.WithSize(320, 120), testkit.WithAppearanceOptions(theme.AppearanceOptions{
						Mode:         mode,
						HighContrast: highContrast,
					}), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
					tok := tt.Tokens().Peek()
					tt.SetLocale("en")
					tt.Frame()
					r := tt.MustFind("Archive")
					tt.MustClick("Archive")
					tt.Advance(2500 * time.Millisecond)
					if !state.Complete(ticket, nil) {
						t.Fatal("success receipt rejected")
					}
					tt.Frame()
					img := tt.Image()
					interior := img.RGBAAt(int(r.X)+3, int(r.Y)+3)
					wantFill := theme.Composite(tok.Status.Success.Surface, tok.Surface.Canvas)
					diff := func(x, y uint8) int {
						if x > y {
							return int(x - y)
						}
						return int(y - x)
					}
					if diff(interior.R, wantFill.R) > 1 || diff(interior.G, wantFill.G) > 1 || diff(interior.B, wantFill.B) > 1 {
						t.Fatalf("%s success interior = %v, want clean tinted Status.Success.Surface over canvas %v", mode, interior, wantFill)
					}
					topPx := img.RGBAAt(int(r.X+r.W/2), int(r.Y))
					if topPx == interior {
						t.Fatalf("%s success border missing on top edge (%v)", mode, topPx)
					}
					interiorColor := s.RGB(interior.R, interior.G, interior.B)
					maxContrast := 1.0
					for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
						for x := int(r.X) + 3; x < int(r.X+r.W)-3; x++ {
							p := img.RGBAAt(x, y)
							if cr := theme.ContrastRatio(s.RGB(p.R, p.G, p.B), interiorColor); cr > maxContrast {
								maxContrast = cr
							}
						}
					}
					if maxContrast < theme.ContrastNormalText {
						t.Fatalf("%s success foreground peak contrast = %.2f, want >= 4.5:1", mode, maxContrast)
					}
				})
			}
		}
	}
}

func TestUndoButtonSubpixelRefreshAndCancelDrain(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			var state undobutton.State
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Padding(16),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					undobutton.Button(&state, "Archive", undobutton.Options{
						Style:    button.Style{Size: button.Small, IconOnly: true, Variant: button.Quiet},
						Icon:     icons.Archive,
						OnCommit: func(uint64) { t.Fatal("canceled undo committed") },
					})
				})
			}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(reduced))
			tt.SetLocale("en")
			tt.Frame()
			tt.MustClick("Archive")
			// Let the initial press spring finish so only the Draw reservoir moves.
			tt.Advance(400 * time.Millisecond)
			previous := bytes.Clone(tt.Image().Pix)
			tt.AssertBudget("undo rising 60Hz", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				for frame := range 10 {
					tt.Advance(time.Second / 60)
					current := tt.Image().Pix
					if bytes.Equal(previous, current) {
						t.Fatalf("undo reservoir skipped 60Hz refresh %d (reduced=%t)", frame+1, reduced)
					}
					copy(previous, current)
				}
			})

			tt.MustClick("Undo Archive")
			if state.Phase() != undobutton.Idle {
				t.Fatalf("phase after cancel = %v, want Idle", state.Phase())
			}
			if reduced {
				if tt.FrameRequested() || tt.Animating() {
					t.Fatal("reduced-motion cancel should clear without scheduling drain frames")
				}
				tt.Advance(50 * time.Millisecond)
				if testkit.MotionPending(tt) {
					t.Fatal("reduced-motion cancel retained a pacer timer")
				}
				return
			}
			drainPrev := bytes.Clone(tt.Image().Pix)
			drainSteps := 0
			for range 6 {
				tt.Advance(time.Second / 60)
				if !bytes.Equal(drainPrev, tt.Image().Pix) {
					drainSteps++
					copy(drainPrev, tt.Image().Pix)
				}
			}
			if drainSteps < 3 {
				t.Fatalf("pointer cancel drain painted only %d changing frames, want smooth multi-frame drain", drainSteps)
			}
			tt.Advance(450 * time.Millisecond)
			if testkit.MotionPending(tt) {
				t.Fatal("completed pointer cancel drain kept requesting frames")
			}

			// Re-open via keyboard, confirm Escape does not cancel, then cancel
			// via a second Space activation (no pointer press spring): the drain
			// must paint smoothly with zero layout/rebuild work.
			tt.MoveTo(ui.Point{})
			tt.Key(0, ui.KeySpace)
			tt.Advance(700 * time.Millisecond)
			tt.Key(0, ui.KeyEscape)
			if state.Phase() != undobutton.Pending {
				t.Fatalf("Escape canceled pending undo window: phase=%v", state.Phase())
			}
			tt.Key(0, ui.KeySpace)
			if state.Phase() != undobutton.Idle {
				t.Fatalf("phase after Space cancel = %v, want Idle", state.Phase())
			}
			drainPrev = bytes.Clone(tt.Image().Pix)
			drainSteps = 0
			tt.AssertBudget("undo keyboard drain", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				for range 6 {
					tt.Advance(time.Second / 60)
					if !bytes.Equal(drainPrev, tt.Image().Pix) {
						drainSteps++
						copy(drainPrev, tt.Image().Pix)
					}
				}
			})
			if drainSteps < 3 {
				t.Fatalf("keyboard cancel drain painted only %d changing frames, want smooth multi-frame drain", drainSteps)
			}
			tt.Advance(450 * time.Millisecond)
			if testkit.MotionPending(tt) {
				t.Fatal("completed keyboard cancel drain kept requesting frames")
			}
		})
	}
}

func TestUndoInitialOffscreen(t *testing.T) {
	var st undobutton.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			undobutton.Button(&st, "Archive", undobutton.Options{OnCommit: func(uint64) { t.Error("invisible commit") }})
		})
	}, testkit.WithSize(250, 5))
	tt.SettleFrames(3)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(3 * time.Second)
	tt.Resize(250, 100)
	tt.SettleFrames(3)
	if st.Phase() != undobutton.Idle {
		t.Fatal(st.Phase())
	}
	tt.MustClick("Archive")
	if st.Phase() != undobutton.Pending {
		t.Fatal(st.Phase())
	}
}

func TestUndoReceiptLifetime(t *testing.T) {
	for _, mode := range []string{"removed", "removed-after", "hidden", "hidden-after", "failed"} {
		t.Run(mode, func(t *testing.T) {
			var st undobutton.State
			var b ui.Element
			var ticket uint64
			hidden := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Hidden(hidden).Children(func() {
					b = undobutton.Button(&st, "Archive", undobutton.Options{Duration: 200 * time.Millisecond, FeedbackDuration: 100 * time.Millisecond, OnCommit: func(v uint64) { ticket = v }})
				})
			}, testkit.WithSize(320, 100))
			tt.MustClick("Archive")
			tt.Advance(300 * time.Millisecond)
			if ticket == 0 {
				t.Fatal("no ticket")
			}
			if mode == "removed" {
				b.Remove()
				if !st.Complete(ticket, nil) || st.Phase() != undobutton.Succeeded {
					t.Fatal("removed button rejected valid receipt")
				}
				tt.Advance(time.Second)
				if !st.Settled() {
					t.Fatal("removed button receipt did not settle")
				}
				return
			}
			if mode == "hidden" {
				hidden.Set(true)
				tt.SettleFrames(3)
			}
			var err error
			if mode == "failed" {
				err = errors.New("retry")
			}
			if !st.Complete(ticket, err) {
				t.Fatal("receipt rejected")
			}
			tt.Frame()
			if mode == "removed-after" {
				b.Remove()
			}
			if mode == "hidden-after" {
				hidden.Set(true)
				tt.SettleFrames(3)
			}
			tt.Advance(time.Second)
			switch mode {
			case "failed":
				if st.Phase() != undobutton.Failed || st.Settled() {
					t.Fatal("failure expired")
				}
			default:
				if !st.Settled() || st.Phase() != undobutton.Succeeded {
					t.Fatalf("%s success did not settle: phase=%v settled=%v", mode, st.Phase(), st.Settled())
				}
			}
		})
	}
}

func TestUndoWidthFitsParent(t *testing.T) {
	var st undobutton.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(10)).Children(func() {
			undobutton.Button(&st, "Archive", undobutton.Options{UndoLabel: prop.Str(string(bytes.Repeat([]byte("W"), 120))), OnCommit: func(uint64) {}})
		})
	}, testkit.WithSize(250, 100))
	r := tt.MustFind("Archive")
	if r.W > 230 {
		t.Fatal(r)
	}
	tt.MustClick("Archive")
}
