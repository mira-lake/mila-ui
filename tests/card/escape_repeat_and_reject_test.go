package card_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestExpandableCardIgnoresInheritedEscapeRepeatFromInnerPopover(t *testing.T) {
	dlg := ui.NewSignal(true)
	cardOpen := ui.NewSignal(true)
	popOpen := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			surface.Dialog(dlg, surface.DialogOptions{
				Title: prop.Str("Outer Dialog"),
			}, func() {
				card.ExpandableCard(cardOpen, card.ExpandableCardOptions{
					Title: prop.Str("Details Card"),
				}, func() {
					trig := ui.Button("Open inner").OnClick(func() { popOpen.Set(true) })
					ui.Popover(trig, popOpen, func(panel ui.Element) {
						panel.Style(s.Padding(8)).Children(func() {
							ui.Button("Inside popover")
						})
					})
				})
			}, nil, nil)
		})
	}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	h.MustFocus("Open inner")
	h.Key(0, ui.KeySpace)
	if !popOpen.Peek() {
		t.Fatal("inner popover did not open")
	}
	h.MustFocus("Inside popover")

	// Held Escape closes inner popover; inherited repeats must NOT collapse outer card.
	h.KeyPress(0, ui.KeyEscape)
	h.Advance(400 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)

	if popOpen.Peek() {
		t.Fatal("inner popover did not close on Escape")
	}
	if !cardOpen.Peek() {
		t.Fatal("inherited Escape repeat after inner popover collapsed outer ExpandableCard")
	}
	if !dlg.Peek() {
		t.Fatal("inherited Escape repeat closed outer surface.Dialog")
	}

	// Fresh Escape now collapses the card and holds off outer dialog across repeats.
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if cardOpen.Peek() || !h.Focused("Details Card") || !dlg.Peek() {
		t.Fatalf("fresh Escape on card: cardOpen=%v focusedHeader=%v dlg=%v", cardOpen.Peek(), h.Focused("Details Card"), dlg.Peek())
	}

	// Next fresh Escape dismisses outer surface.Dialog.
	h.Key(0, ui.KeyEscape)
	if dlg.Peek() {
		t.Fatal("fresh Escape after card collapsed did not close outer surface.Dialog")
	}
}

func TestExpandableCardWatchRejectionKeepsInnerFocus(t *testing.T) {
	for _, watchOrder := range []string{"before-card", "after-card"} {
		t.Run(watchOrder, func(t *testing.T) {
			open := ui.NewSignal(true)

			h := testkit.New(t, func() {
				if watchOrder == "before-card" {
					ui.Watch(open.Get, func(next, _ bool) {
						if !next {
							open.Set(true)
						}
					})
				}
				card.ExpandableCard(open, card.ExpandableCardOptions{
					Title: prop.Str("Locked Card"),
				}, func() {
					ui.Button("Inner action")
				})
				if watchOrder == "after-card" {
					ui.Watch(open.Get, func(next, _ bool) {
						if !next {
							open.Set(true)
						}
					})
				}
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Inner action")
			h.Key(0, ui.KeyEscape)
			h.Frame()

			if !open.Peek() {
				t.Fatal("host watch did not keep card expanded")
			}
			if !h.Focused("Inner action") {
				t.Fatalf("%s: rejected Escape pulled focus away from Inner action (headerFocused=%v)", watchOrder, h.Focused("Locked Card"))
			}
		})
	}

	t.Run("host-redirect-on-escape-not-overridden", func(t *testing.T) {
		open := ui.NewSignal(true)
		var outside ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				outside = ui.Button("Outside")
				card.ExpandableCard(open, card.ExpandableCardOptions{
					Title: prop.Str("Closable Card"),
				}, func() {
					ui.Button("Inner action")
				})
				ui.Watch(open.Get, func(next, prev bool) {
					if prev && !next {
						outside.Focus()
					}
				})
			})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Inner action")
		h.Key(0, ui.KeyEscape)
		h.Frame()

		if open.Peek() {
			t.Fatal("card did not close")
		}
		if !outside.Focused() {
			t.Fatal("card Escape focus return overrode explicit host redirect")
		}
	})

	t.Run("host-blur-on-escape-not-overridden", func(t *testing.T) {
		for _, watchOrder := range []string{"before-card", "after-card"} {
			t.Run(watchOrder, func(t *testing.T) {
				open := ui.NewSignal(true)
				var c *ui.Context

				h := testkit.New(t, func() {
					c = ui.Current()
					if watchOrder == "before-card" {
						ui.Watch(open.Get, func(next, prev bool) {
							if prev && !next {
								c.Blur()
							}
						})
					}
					card.ExpandableCard(open, card.ExpandableCardOptions{
						Title: prop.Str("Closable Card"),
					}, func() {
						ui.Button("Inner action")
					})
					if watchOrder == "after-card" {
						ui.Watch(open.Get, func(next, prev bool) {
							if prev && !next {
								c.Blur()
							}
						})
					}
				}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
				h.Frame()

				h.MustFocus("Inner action")
				h.Key(0, ui.KeyEscape)
				h.Frame()
				h.Frame()

				if open.Peek() {
					t.Fatal("card did not close")
				}
				if ui.Untrack(c.Root().FocusWithin) {
					t.Fatalf("%s: card Escape focus return overrode host c.Blur()", watchOrder)
				}
			})
		}
	})

	t.Run("programmatic-close-flush-then-host-blur-stays-blurred", func(t *testing.T) {
		open := ui.NewSignal(true)
		var c *ui.Context

		h := testkit.New(t, func() {
			c = ui.Current()
			card.ExpandableCard(open, card.ExpandableCardOptions{
				Title: prop.Str("Closable Card"),
			}, func() {
				ui.Button("Inner action")
			})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Inner action")
		open.Set(false)
		ui.Flush()
		c.Blur()
		h.Frame()
		h.Frame()

		if open.Peek() {
			t.Fatal("card did not close")
		}
		if ui.Untrack(c.Root().FocusWithin) || h.Focused("Closable Card") {
			t.Fatal("deferred card focus return resurrected focus after Flush and c.Blur()")
		}
	})
}

func TestExpandableCardInDialogActionsEscape(t *testing.T) {
	for _, reject := range []bool{false, true} {
		name := "accept-returns-to-header"
		if reject {
			name = "watch-reject-keeps-action-focus"
		}
		t.Run(name, func(t *testing.T) {
			dlg := ui.NewSignal(true)
			open := ui.NewSignal(true)

			h := testkit.New(t, func() {
				surface.Dialog(dlg, surface.DialogOptions{
					Title: prop.Str("Dialog Host"),
				}, func() {
					card.ExpandableCard(open, card.ExpandableCardOptions{
						Title: prop.Str("Header"),
						Actions: func() {
							ui.Button("Action")
						},
					}, func() {
						ui.Button("Inner")
					})
					if reject {
						ui.Watch(open.Get, func(next, _ bool) {
							if !next {
								open.Set(true)
							}
						})
					}
				}, nil, nil)
			}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			h.MustFocus("Action")
			h.Key(0, ui.KeyEscape)
			h.Frame()
			h.Frame()

			if !dlg.Peek() {
				t.Fatal("Escape inside card closed outer surface.Dialog")
			}
			if reject {
				if !open.Peek() || !h.Focused("Action") {
					t.Fatalf("rejected Escape in Dialog: open=%v actionFocused=%v headerFocused=%v",
						open.Peek(), h.Focused("Action"), h.Focused("Header"))
				}
				return
			}
			if open.Peek() || !h.Focused("Header") {
				t.Fatalf("accepted Escape from Actions in Dialog: open=%v headerFocused=%v actionFocused=%v",
					open.Peek(), h.Focused("Header"), h.Focused("Action"))
			}
		})
	}
}

func TestExpandableCardOnDemandShowContentFoldReturnsFocus(t *testing.T) {
	for _, triggerKind := range []string{"signal", "escape"} {
		t.Run(triggerKind, func(t *testing.T) {
			open := ui.NewSignal(true)

			h := testkit.New(t, func() {
				card.ExpandableCard(open, card.ExpandableCardOptions{
					Title: prop.Str("Header"),
				}, func() {
					ui.Show(open, func() {
						ui.Button("Inner")
					})
				})
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Inner")
			if triggerKind == "signal" {
				open.Set(false)
				ui.Flush()
			} else {
				h.Key(0, ui.KeyEscape)
			}
			h.Frame()
			h.Frame()

			if open.Peek() {
				t.Fatalf("%s: card did not fold", triggerKind)
			}
			if !h.Focused("Header") {
				t.Fatalf("%s: folding card with ui.Show content dropped focus instead of focusing Header", triggerKind)
			}
		})
	}

	t.Run("host-blur-with-on-demand-content-stays-blurred", func(t *testing.T) {
		for _, mode := range []string{"before-card", "after-card", "after-flush"} {
			t.Run(mode, func(t *testing.T) {
				open := ui.NewSignal(true)
				var c *ui.Context

				h := testkit.New(t, func() {
					c = ui.Current()
					if mode == "before-card" {
						ui.Watch(open.Get, func(next, prev bool) {
							if prev && !next {
								c.Blur()
							}
						})
					}
					card.ExpandableCard(open, card.ExpandableCardOptions{
						Title: prop.Str("Header"),
					}, func() {
						ui.Show(open, func() {
							ui.Button("Inner")
						})
					})
					if mode == "after-card" {
						m := ui.NewMemo(open.Get)
						n := ui.NewMemo(m.Get)
						ui.Watch(n.Get, func(next, prev bool) {
							if prev && !next {
								c.Blur()
							}
						})
					}
				}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
				h.Frame()

				h.MustFocus("Inner")
				if mode == "after-flush" {
					open.Set(false)
					ui.Flush()
					c.Blur()
				} else {
					h.Key(0, ui.KeyEscape)
				}
				h.Frame()
				h.Frame()

				if ui.Untrack(c.Root().FocusWithin) || h.Focused("Header") {
					t.Fatalf("%s: on-demand content card overrode host c.Blur()", mode)
				}
			})
		}

		for _, triggerKind := range []string{"signal", "escape"} {
			t.Run("after-card-direct-watch/"+triggerKind, func(t *testing.T) {
				open := ui.NewSignal(true)
				var (
					c                  *ui.Context
					sawRootFocusBefore bool
					watchRuns          int
				)

				h := testkit.New(t, func() {
					c = ui.Current()
					card.ExpandableCard(open, card.ExpandableCardOptions{
						Title: prop.Str("Header"),
					}, func() {
						ui.Show(open, func() {
							ui.Button("Inner")
						})
					})
					ui.Watch(open.Get, func(next, prev bool) {
						if prev && !next {
							watchRuns++
							sawRootFocusBefore = ui.Untrack(c.Root().FocusWithin)
							c.Blur()
						}
					})
				}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
				h.Frame()

				h.MustFocus("Inner")
				if triggerKind == "signal" {
					open.Set(false)
					ui.Flush()
				} else {
					h.Key(0, ui.KeyEscape)
				}

				if watchRuns != 1 {
					t.Fatalf("after-card-direct-watch/%s: watchRuns=%d, want 1", triggerKind, watchRuns)
				}
				if !sawRootFocusBefore {
					t.Fatalf("after-card-direct-watch/%s: expected parked root focus before host c.Blur()", triggerKind)
				}
				if open.Peek() || ui.Untrack(c.Root().FocusWithin) || h.Focused("Header") {
					t.Fatalf("after-card-direct-watch/%s: immediate fold overrode host c.Blur(): open=%v rootFocus=%v header=%v",
						triggerKind, open.Peek(), ui.Untrack(c.Root().FocusWithin), h.Focused("Header"))
				}
				h.Frame()
				h.Frame()
				if open.Peek() || ui.Untrack(c.Root().FocusWithin) || h.Focused("Header") {
					t.Fatalf("after-card-direct-watch/%s: post-frame fold overrode host c.Blur(): open=%v rootFocus=%v header=%v",
						triggerKind, open.Peek(), ui.Untrack(c.Root().FocusWithin), h.Focused("Header"))
				}
			})
		}
	})
}

func TestExpandableCardContentWatchHostBlurStaysBlurred(t *testing.T) {
	for _, layout := range []string{"static-content", "before-show"} {
		for _, triggerKind := range []string{"signal", "escape"} {
			t.Run(layout+"/"+triggerKind, func(t *testing.T) {
				open := ui.NewSignal(true)
				var (
					c                     *ui.Context
					inner                 ui.Element
					sawInnerFocusedBefore bool
				)

				h := testkit.New(t, func() {
					c = ui.Current()
					card.ExpandableCard(open, card.ExpandableCardOptions{
						Title: prop.Str("Header"),
					}, func() {
						watchBlur := func() {
							ui.Watch(open.Get, func(next, prev bool) {
								if prev && !next {
									sawInnerFocusedBefore = inner.Valid() && ui.Untrack(inner.Focused)
									c.Blur()
								}
							})
						}
						switch layout {
						case "static-content":
							inner = ui.Button("Inner")
							watchBlur()
						case "before-show":
							watchBlur()
							ui.Show(open, func() {
								inner = ui.Button("Inner")
							})
						}
					})
				}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
				h.Frame()

				h.MustFocus("Inner")
				if triggerKind == "signal" {
					open.Set(false)
					ui.Flush()
				} else {
					h.Key(0, ui.KeyEscape)
				}
				if open.Peek() {
					t.Fatalf("%s/%s: card did not fold", layout, triggerKind)
				}
				if !sawInnerFocusedBefore {
					t.Fatalf("%s/%s: Inner lost focus before content Watch ran", layout, triggerKind)
				}
				if ui.Untrack(c.Root().FocusWithin) || h.Focused("Header") {
					t.Fatalf("%s/%s: immediate fold overrode content Watch c.Blur(): rootFocus=%v header=%v",
						layout, triggerKind, ui.Untrack(c.Root().FocusWithin), h.Focused("Header"))
				}
				h.Frame()
				h.Frame()
				if ui.Untrack(c.Root().FocusWithin) || h.Focused("Header") {
					t.Fatalf("%s/%s: post-frame fold overrode content Watch c.Blur(): rootFocus=%v header=%v",
						layout, triggerKind, ui.Untrack(c.Root().FocusWithin), h.Focused("Header"))
				}
			})
		}
	}

	t.Run("static-content-watch-reject-keeps-inner-focus", func(t *testing.T) {
		open := ui.NewSignal(true)
		h := testkit.New(t, func() {
			card.ExpandableCard(open, card.ExpandableCardOptions{
				Title: prop.Str("Header"),
			}, func() {
				ui.Button("Inner")
				ui.Watch(open.Get, func(next, prev bool) {
					if prev && !next {
						open.Set(true)
					}
				})
			})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Inner")
		h.Key(0, ui.KeyEscape)
		h.Frame()
		h.Frame()

		if !open.Peek() || !h.Focused("Inner") || h.Focused("Header") {
			t.Fatalf("content Watch reject did not keep Inner focus: open=%v inner=%v header=%v",
				open.Peek(), h.Focused("Inner"), h.Focused("Header"))
		}
	})
}

func TestExpandableCardOuterDynamicTracksContentSignals(t *testing.T) {
	open := ui.NewSignal(true)
	label := ui.NewSignal("A")

	h := testkit.New(t, func() {
		ui.Dynamic(func() {
			card.ExpandableCard(open, card.ExpandableCardOptions{
				Title: prop.Str("Header"),
			}, func() {
				ui.Button(label.Get())
			})
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	if _, ok := h.AccessByRole(ui.RoleButton, "A"); !ok {
		t.Fatal("initial button A missing inside outer ui.Dynamic card")
	}

	label.Set("B")
	ui.Flush()
	h.Frame()
	h.Frame()

	_, hasA := h.AccessByRole(ui.RoleButton, "A")
	_, hasB := h.AccessByRole(ui.RoleButton, "B")
	if hasA || !hasB {
		t.Fatalf("outer ui.Dynamic did not track content signal update: A=%v B=%v", hasA, hasB)
	}
}

func TestExpandableCardFocusLeaveAndReenterInSameWatchKeepsFoldReturn(t *testing.T) {
	open := ui.NewSignal(true)
	trigger := ui.NewSignal(0)
	var outside, second ui.Element

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			outside = ui.Button("Outside")
			card.ExpandableCard(open, card.ExpandableCardOptions{
				Title: prop.Str("Header"),
			}, func() {
				ui.Show(open, func() {
					ui.Button("First")
					second = ui.Button("Second")
				})
			})
		})
		ui.Watch(trigger.Get, func(next, prev int) {
			if next != prev && next > 0 {
				outside.Focus()
				second.Focus()
			}
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	h.MustFocus("First")
	trigger.Set(1)
	ui.Flush()
	h.Frame()
	h.Frame()

	if !h.Focused("Second") {
		t.Fatal("expected focus on Second after same-Watch leave and reenter")
	}

	h.Key(0, ui.KeyEscape)
	h.Frame()
	h.Frame()

	if open.Peek() || !h.Focused("Header") {
		t.Fatalf("Escape fold after same-Watch leave/reenter did not return focus to Header: open=%v header=%v",
			open.Peek(), h.Focused("Header"))
	}
}
