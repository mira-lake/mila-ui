package button_test

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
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

func TestUndoButtonReceiptsAreIsolatedAcrossInstances(t *testing.T) {
	var first, second button.UndoButtonState
	var firstTicket, secondTicket uint64
	duration := time.Second
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			c.Key("archive")
			button.UndoButton(c, &first, "Archive", button.UndoButtonOptions{
				Duration: duration,
				OnCommit: func(ticket uint64) { firstTicket = ticket },
			})
			c.Key("remove")
			button.UndoButton(c, &second, "Remove", button.UndoButtonOptions{
				Duration: duration,
				OnCommit: func(ticket uint64) { secondTicket = ticket },
			})
		})
	}, 400, 160)
	tt.SetLocale("en")
	for _, label := range []string{"Archive", "Remove"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if first.Phase() != button.UndoPending || second.Phase() != button.UndoPending {
		t.Fatalf("expected two pending actions, got phases %v and %v", first.Phase(), second.Phase())
	}
	tt.Advance(duration)
	if first.Phase() != button.UndoCommitting || second.Phase() != button.UndoCommitting {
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
	if first.Phase() != button.UndoSucceeded || second.Phase() != button.UndoSucceeded {
		t.Fatalf("expected two successful actions, got phases %v and %v", first.Phase(), second.Phase())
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
		a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: highContrast})
		tok := theme.TokensForAppearance(a)
		for _, v := range variants {
			for _, iconOnly := range []bool{false, true} {
				t.Run(fmt.Sprintf("hc=%t/%s/iconOnly=%t", highContrast, v.name, iconOnly), func(t *testing.T) {
					var state button.UndoButtonState
					var ticket uint64
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(a.Theme)
						ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
							button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
								Style: button.Style{
									Variant:      v.variant,
									Size:         button.Small,
									IconOnly:     iconOnly,
									ReduceMotion: true,
								},
								Icon: icons.Archive(),
								OnCommit: func(id uint64) {
									ticket = id
								},
							})
						})
					}, 320, 120)
					tt.SetLocale("en")

					r, ok := tt.Find("Archive")
					if !ok {
						t.Fatal("missing undo button")
					}
					if err := tt.Click("Archive"); err != nil {
						t.Fatal(err)
					}
					if state.Phase() != button.UndoPending {
						t.Fatalf("phase = %v, want UndoPending", state.Phase())
					}
					// Move pointer off during UndoPending, then hover back over the
					// rising button: OLED Quiet icon/text buttons must change border
					// pixels on hover (Border.Subtle -> Action.GhostBorderHover).
					tt.Move(0, 0)
					tt.Advance(500 * time.Millisecond)
					if v.variant == button.Quiet || (iconOnly && v.variant != button.Primary && v.variant != button.Danger) {
						midX, topEdgeY := int(r.X+r.W/2), int(r.Y)
						unhoveredTop := tt.Image().RGBAAt(midX, topEdgeY)
						tt.Move(r.X+r.W/2, r.Y+r.H/2)
						tt.Frame()
						hoveredTop := tt.Image().RGBAAt(midX, topEdgeY)
						if unhoveredTop == hoveredTop {
							t.Fatalf("OLED pending hover produced zero border change at (%d,%d): %v", midX, topEdgeY, hoveredTop)
						}
						tt.Move(0, 0)
						tt.Frame()
					}

					// Advance to commit and supply a success receipt.
					tt.Advance(2 * time.Second)
					if state.Phase() != button.UndoCommitting {
						t.Fatalf("phase at 2.5s = %v, want UndoCommitting", state.Phase())
					}
					if !state.Complete(ticket, nil) {
						t.Fatal("success receipt rejected")
					}
					tt.Frame()
					info, ok := tt.AccessByRole(ui.RoleButton, "Done")
					if !ok || !info.Disabled || state.Phase() != button.UndoSucceeded {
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
					// Verify the check glyph / label paints in readable success ink
					// (>= 4.5:1 against Status.Success.SurfaceHover) rather than muted Disabled.Icon.
					maxContrast := 1.0
					for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
						for x := int(r.X) + 3; x < int(r.X+r.W)-3; x++ {
							p := img.RGBAAt(x, y)
							c := ui.RGB(p.R, p.G, p.B)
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
			a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
			tok := theme.TokensForAppearance(a)
			for _, iconOnly := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/hc=%t/iconOnly=%t", mode, highContrast, iconOnly), func(t *testing.T) {
					var state button.UndoButtonState
					var ticket uint64
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(a.Theme)
						ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
							button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
								Style: button.Style{
									Variant:      button.Neutral,
									Size:         button.Small,
									IconOnly:     iconOnly,
									ReduceMotion: true,
								},
								Icon:     icons.Archive(),
								OnCommit: func(id uint64) { ticket = id },
							})
						})
					}, 320, 120)
					tt.SetLocale("en")
					r, ok := tt.Find("Archive")
					if !ok {
						t.Fatal("missing undo button")
					}
					if err := tt.Click("Archive"); err != nil {
						t.Fatal(err)
					}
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
					// Top border should differ from both canvas and interior (delicate success hairline).
					topPx := img.RGBAAt(int(r.X+r.W/2), int(r.Y))
					if topPx == interior {
						t.Fatalf("%s success border missing on top edge (%v)", mode, topPx)
					}
					// Checkmark / label must keep >= 4.5:1 AA contrast against the tinted success interior.
					interiorColor := ui.RGB(interior.R, interior.G, interior.B)
					maxContrast := 1.0
					for y := int(r.Y) + 3; y < int(r.Y+r.H)-3; y++ {
						for x := int(r.X) + 3; x < int(r.X+r.W)-3; x++ {
							p := img.RGBAAt(x, y)
							if cr := theme.ContrastRatio(ui.RGB(p.R, p.G, p.B), interiorColor); cr > maxContrast {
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
			var state button.UndoButtonState
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(16).Background(theme.TokensFor(c.Theme()).Surface.Canvas).Children(func() {
					button.UndoButton(c, &state, "Archive", button.UndoButtonOptions{
						Style:    button.Style{Size: button.Small, IconOnly: true, Variant: button.Quiet, ReduceMotion: reduced},
						Icon:     icons.Archive(),
						OnCommit: func(uint64) { t.Fatal("canceled undo committed") },
					})
				})
			}, 200, 100)
			tt.SetLocale("en")
			if err := tt.Click("Archive"); err != nil {
				t.Fatal(err)
			}
			// Let the initial press spring finish so only the Draw reservoir moves.
			tt.Advance(400 * time.Millisecond)
			before := builds
			previous := bytes.Clone(tt.Image().Pix)
			// Even on a 28 DIP tall button over 2.5s (~0.19 DIP/frame at 60 Hz),
			// subpixel translation + AnimationFrame must advance on every 60 Hz
			// refresh without rebuilding the view.
			for frame := range 10 {
				tt.Advance(time.Second / 60)
				current := tt.Image().Pix
				if bytes.Equal(previous, current) {
					t.Fatalf("undo reservoir skipped 60Hz refresh %d (reduced=%t)", frame+1, reduced)
				}
				copy(previous, current)
			}
			if builds != before {
				t.Fatalf("rising reservoir rebuilt view: %d -> %d", before, builds)
			}

			// Canceling mid-window should smoothly drain when motion is enabled
			// and clear immediately when reduced motion is active.
			if err := tt.Click("Undo Archive"); err != nil {
				t.Fatal(err)
			}
			if state.Phase() != button.UndoIdle {
				t.Fatalf("phase after cancel = %v, want UndoIdle", state.Phase())
			}
			if reduced {
				if tt.FramePending() {
					t.Fatal("reduced-motion cancel should clear without scheduling drain frames")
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
			// Advance past the scaled cancel drain (220..320ms) and release spring,
			// verifying zero idle frames once settled.
			tt.Advance(450 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("completed pointer cancel drain kept requesting frames")
			}

			// Re-open via keyboard and cancel with Escape (no pointer press spring):
			// the drain must paint smoothly via repaintParts with zero view rebuilds.
			tt.Move(0, 0)
			tt.Key(0, ui.KeySpace)
			tt.Advance(700 * time.Millisecond)
			tt.Key(0, ui.KeyEscape)
			if state.Phase() != button.UndoIdle {
				t.Fatalf("phase after Escape cancel = %v, want UndoIdle", state.Phase())
			}
			escBuilds := builds
			drainPrev = bytes.Clone(tt.Image().Pix)
			drainSteps = 0
			for range 6 {
				tt.Advance(time.Second / 60)
				if !bytes.Equal(drainPrev, tt.Image().Pix) {
					drainSteps++
					copy(drainPrev, tt.Image().Pix)
				}
			}
			if drainSteps < 3 {
				t.Fatalf("Escape cancel drain painted only %d changing frames, want smooth multi-frame drain", drainSteps)
			}
			if builds != escBuilds {
				t.Fatalf("Escape cancel drain rebuilt view: %d -> %d", escBuilds, builds)
			}
			tt.Advance(450 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("completed Escape cancel drain kept requesting frames")
			}
		})
	}
}
