package undobutton_test

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

// TestMyGoTimerSignalCleanupOwnership verifies the pinned MyGo runtime facts
// that undobutton's State-owned countdown relies on:
// 1. Context.After timers belong to the window engine and survive subtree unmount.
// 2. Standalone ui.Signal values survive subtree unmount and wake surviving watchers.
// 3. Context.After timers continue firing while WindowHidden is true.
// 4. Closing the window drops pending Context.After timers cleanly without firing.
// Compile-time assertion from an external package that undobutton.State remains comparable.
var _ = func() bool {
	var a, b undobutton.State
	return a == b
}

func TestMyGoTimerSignalCleanupOwnership(t *testing.T) {
	t.Run("timer-and-signal-survive-unmount-and-hidden", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		sig := ui.NewSignal(0)
		observed := 0
		timerFired := 0
		cleanedUp := false

		h := testkit.New(t, func() {
			c := ui.Current()
			ui.Watch(sig.Get, func(v, _ int) {
				observed = v
			})
			ui.Show(mounted, func() {
				ui.OnCleanup(func() { cleanedUp = true })
				ui.Button("Arm").OnClick(func() {
					c.After(200*time.Millisecond, func() {
						timerFired++
						sig.Set(42)
					})
				})
			})
		}, testkit.WithSize(240, 100), testkit.WithReduceMotion(true))

		h.MustClick("Arm")
		mounted.Set(false)
		h.SetWindowHidden(true)
		h.Frame()
		if !cleanedUp {
			t.Fatal("subtree OnCleanup did not run on unmount")
		}
		if h.Timers() != 1 {
			t.Fatalf("timers after unmount + window hide = %d, want 1", h.Timers())
		}
		h.Advance(250 * time.Millisecond)
		if timerFired != 1 || observed != 42 || sig.Peek() != 42 {
			t.Fatalf("unmounted+hidden timer failed: fired=%d observed=%d sig=%d", timerFired, observed, sig.Peek())
		}
		h.AssertClean()
		h.AssertIdle()
	})

	t.Run("window-close-drops-pending-timer-cleanly", func(t *testing.T) {
		timerFired := 0
		h := testkit.New(t, func() {
			c := ui.Current()
			ui.Button("Arm").OnClick(func() {
				c.After(200*time.Millisecond, func() { timerFired++ })
			})
		}, testkit.WithSize(240, 100), testkit.WithReduceMotion(true))

		h.MustClick("Arm")
		if h.Timers() != 1 {
			t.Fatalf("timers before close = %d, want 1", h.Timers())
		}
		h.Close()
		if timerFired != 0 {
			t.Fatalf("window close fired pending timer %d time(s)", timerFired)
		}
		h.AssertClean()
	})
}

func TestUndoButtonCommitSurvivesNonCancelActions(t *testing.T) {
	const origDur = 400 * time.Millisecond

	cases := []string{
		"scroll-out",
		"parent-collapse",
		"row-unmount",
		"virtual-recycle",
		"page-switch",
		"window-hidden",
		"window-inactive",
		"modal-cover",
		"blur",
		"button-disabled",
		"ancestor-disabled",
		"busy-change",
		"duration-change",
		"theme-switch",
		"locale-switch",
		"escape-key",
	}

	for _, tc := range cases {
		t.Run(tc, func(t *testing.T) {
			var state undobutton.State
			t.Cleanup(state.Reset)

			parentOpen := ui.NewSignal(true)
			rows := ui.NewSignalFunc([]string{"target", "other"}, func(a, b []string) bool { return false })
			page := ui.NewSignal("main")
			modalOpen := ui.NewSignal(false)
			btnDisabled := ui.NewSignal(false)
			ancDisabled := ui.NewSignal(false)
			busy := ui.NewSignal(false)
			durSig := ui.NewSignal(origDur)
			scroll := ui.NewScrollState()
			vScroll := ui.NewScrollState()

			var vList *ui.ListElement[int, int]
			var commits int
			var commitTicket uint64
			var commitAt time.Time
			var parentEscapes int
			var virtualRecycled bool

			buildButton := func(d time.Duration) {
				undobutton.Button(&state, "Archive", undobutton.Options{
					Duration:         d,
					FeedbackDuration: 120 * time.Millisecond,
					UndoLabel:        prop.Str("Undo"),
					OnCommit: func(ticket uint64) {
						commits++
						commitTicket = ticket
						commitAt = ui.Current().Now()
					},
				}).Disabled(btnDisabled)
			}

			h := testkit.New(t, func() {
				root := ui.Column().Style(s.Size(s.Fill, s.Fill)).
					OnShortcut(0, ui.KeyEscape, func() { parentEscapes++ })
				root.Children(func() {
					ui.Button("Outside")
					switch tc {
					case "scroll-out":
						ui.ScrollView().Style(s.Size(320, 80)).TrackScroll(scroll).Children(func() {
							buildButton(origDur)
							ui.Box().Style(s.Size(100, 600), s.NoShrink(true))
						})
					case "virtual-recycle":
						items := make([]int, 100)
						for i := range items {
							items[i] = i
						}
						vList = ui.List(items, func(i int) int { return i }, func(i int, _ ui.ListRow) {
							ui.Row().Style(s.Height(40), s.NoShrink(true)).Children(func() {
								if i == 0 {
									ui.OnCleanup(func() { virtualRecycled = true })
									buildButton(origDur)
								} else {
									ui.Text(fmt.Sprintf("Row %d", i))
								}
							})
						}).RowHeight(40).Overscan(1)
						vList.Style(s.Size(320, 120)).TrackScroll(vScroll)
					case "row-unmount":
						ui.For(rows.Get, func(id string) string { return id }, func(id string) {
							if id == "target" {
								buildButton(origDur)
							} else {
								ui.Text(id)
							}
						})
					case "page-switch":
						ui.DynamicOn(page.Get, func(p string) {
							if p == "main" {
								buildButton(origDur)
							} else {
								ui.Text("Other page")
							}
						})
					case "duration-change":
						ui.DynamicOn(durSig.Get, func(d time.Duration) {
							buildButton(d)
						})
					case "modal-cover":
						buildButton(origDur)
						surface.Dialog(modalOpen, surface.DialogOptions{
							Title: prop.Str("Blocking dialog"),
						}, func() {
							ui.Text("Covering modal")
						}, nil, nil)
					default:
						ui.Column().Disabled(ancDisabled).Children(func() {
							ui.Show(parentOpen, func() {
								undobutton.Button(&state, "Archive", undobutton.Options{
									Style:            button.Style{Busy: busy.Get},
									Duration:         origDur,
									FeedbackDuration: 120 * time.Millisecond,
									UndoLabel:        prop.Str("Undo"),
									OnCommit: func(ticket uint64) {
										commits++
										commitTicket = ticket
										commitAt = ui.Current().Now()
									},
								}).Disabled(btnDisabled)
							})
						})
					}
				})
			}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			startedAt := h.Now()
			h.MustClick("Archive")
			if state.Phase() != undobutton.Pending {
				t.Fatalf("did not enter Pending: phase=%v", state.Phase())
			}
			h.Advance(100 * time.Millisecond)

			switch tc {
			case "scroll-out":
				scroll.ScrollTo(0, 400)
			case "parent-collapse":
				parentOpen.Set(false)
			case "row-unmount":
				rows.Set([]string{"other"})
			case "virtual-recycle":
				h.MustFocus("Outside")
				vList.ScrollToEnd()
				h.SettleFrames(2)
				if !virtualRecycled {
					t.Fatal("virtual list did not recycle row 0")
				}
			case "page-switch":
				page.Set("other")
			case "window-hidden":
				h.SetWindowHidden(true)
			case "window-inactive":
				h.SetWindowActive(false)
			case "modal-cover":
				modalOpen.Set(true)
			case "blur":
				h.MustFocus("Outside")
			case "button-disabled":
				btnDisabled.Set(true)
			case "ancestor-disabled":
				ancDisabled.Set(true)
			case "busy-change":
				busy.Set(true)
			case "duration-change":
				durSig.Set(50 * time.Millisecond)
			case "theme-switch":
				h.SetMode(theme.AppearanceDark)
			case "locale-switch":
				h.SetLocale("zh-Hans")
			case "escape-key":
				h.Key(0, ui.KeyEscape)
				if parentEscapes != 1 {
					t.Fatalf("Escape did not propagate to parent shortcut: got %d, want 1", parentEscapes)
				}
			}
			h.Frame()

			if state.Phase() != undobutton.Pending {
				t.Fatalf("%s canceled Pending countdown: phase=%v commits=%d", tc, state.Phase(), commits)
			}
			if tc == "duration-change" {
				// Shortening Duration to 50ms must not fire early; original 400ms still governs.
				h.Advance(100 * time.Millisecond)
				if commits != 0 || state.Phase() != undobutton.Pending {
					t.Fatalf("duration change shortened active countdown: commits=%d phase=%v", commits, state.Phase())
				}
			}

			h.Advance(origDur)
			if commits != 1 || commitTicket == 0 || state.Phase() != undobutton.Committing {
				t.Fatalf("%s did not commit once: commits=%d ticket=%d phase=%v", tc, commits, commitTicket, state.Phase())
			}
			if elapsed := commitAt.Sub(startedAt); elapsed < origDur {
				t.Fatalf("%s committed early: elapsed=%v want>=%v", tc, elapsed, origDur)
			}

			// Extra time must never commit a second time.
			h.Advance(origDur)
			if commits != 1 {
				t.Fatalf("%s committed %d times, want 1", tc, commits)
			}

			// Receipt and settlement succeed even while unmounted/hidden/disabled.
			if !state.Complete(commitTicket, nil) {
				t.Fatalf("%s rejected valid receipt", tc)
			}
			h.Advance(200 * time.Millisecond)
			if !state.Settled() {
				t.Fatalf("%s did not settle after success feedback", tc)
			}
			h.AssertClean()
		})
	}
}

func regionPixels(img *image.RGBA, r ui.Rect) []byte {
	x0 := max(int(r.X), img.Bounds().Min.X)
	y0 := max(int(r.Y), img.Bounds().Min.Y)
	x1 := min(int(r.X+r.W), img.Bounds().Max.X)
	y1 := min(int(r.Y+r.H), img.Bounds().Max.Y)
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	rowBytes := (x1 - x0) * 4
	out := make([]byte, 0, rowBytes*(y1-y0))
	for y := y0; y < y1; y++ {
		off := img.PixOffset(x0, y)
		out = append(out, img.Pix[off:off+rowBytes]...)
	}
	return out
}

func TestUndoButtonRemountPreservesProgressAndAllowsUndo(t *testing.T) {
	const (
		dur  = 1000 * time.Millisecond
		half = 300 * time.Millisecond
	)

	// Capture a continuously mounted control's exact pixels at t = 600ms.
	var ctrlPix, freshPendingPix []byte
	var ctrlT0, ctrlT1, remT0, remT1 time.Time
	t.Run("control-baseline", func(t *testing.T) {
		var control undobutton.State
		t.Cleanup(control.Reset)
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Box().Style(s.Padding(8)).Children(func() {
				undobutton.Button(&control, "Archive", undobutton.Options{
					Style:     button.Style{IconOnly: true},
					Duration:  dur,
					UndoLabel: prop.Str("Undo"),
					OnCommit:  func(uint64) {},
				})
			})
		}, testkit.WithSize(120, 80), testkit.WithReduceMotion(false))
		h.SetLocale("en")
		h.Frame()
		h.MustClick("Archive")
		ctrlT0 = h.Now()
		ctx.Blur()
		h.MoveTo(ui.Point{X: 110, Y: 70})
		h.Frame()
		freshPendingPix = regionPixels(h.Image(), h.MustFind("Undo"))
		h.Advance(2*half + 16*time.Millisecond)
		h.SetWindowActive(false)
		h.SetWindowActive(true)
		ctrlT1 = h.Now()
		ctrlPix = regionPixels(h.Image(), h.MustFind("Undo"))
		control.Reset()
		h.Advance(400 * time.Millisecond)
		h.AssertClean()
		h.AssertIdle()
	})

	var state undobutton.State
	t.Cleanup(state.Reset)
	mounted := ui.NewSignal(true)
	var calls []uint64
	var round int
	var ctx *ui.Context

	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Box().Style(s.Padding(8)).Children(func() {
			ui.Show(mounted, func() {
				r := round
				undobutton.Button(&state, "Archive", undobutton.Options{
					Style:     button.Style{IconOnly: true},
					Duration:  dur,
					UndoLabel: prop.Str("Undo"),
					OnCommit: func(ticket uint64) {
						calls = append(calls, ticket+uint64(r*100000))
					},
				})
			})
		})
	}, testkit.WithSize(120, 80), testkit.WithReduceMotion(false))
	h.SetLocale("en")
	h.Frame()

	h.MustClick("Archive")
	remT0 = h.Now()
	ctx.Blur()
	h.MoveTo(ui.Point{X: 110, Y: 70})
	h.Frame()
	h.Advance(half)
	mounted.Set(false)
	h.Frame()
	if state.Phase() != undobutton.Pending {
		t.Fatalf("unmount reset Pending phase: %v", state.Phase())
	}

	round = 1
	h.Advance(half)
	mounted.Set(true)
	h.Frame()
	remT1 = h.Now()
	if state.Phase() != undobutton.Pending {
		t.Fatalf("remount lost Pending phase: %v", state.Phase())
	}
	remPix := regionPixels(h.Image(), h.MustFind("Undo"))
	if ctrlT1.Sub(ctrlT0) != remT1.Sub(remT0) {
		t.Fatalf("control and remount sampled different elapsed durations: ctrl=%v rem=%v",
			ctrlT1.Sub(ctrlT0), remT1.Sub(remT0))
	}
	if bytes.Equal(remPix, freshPendingPix) {
		t.Fatal("remounted undo button restarted progress fill from zero")
	}
	if !bytes.Equal(remPix, ctrlPix) {
		t.Fatalf("remounted progress fill diverged from continuously mounted control at elapsed=%v", remT1.Sub(remT0))
	}

	// Activate again to cancel, then immediately re-activate before advancing time:
	// the old deadline (399ms away) must NOT commit; the new deadline (1000ms away) must commit once.
	h.MustClick("Undo")
	if state.Phase() != undobutton.Idle {
		t.Fatalf("second click after remount did not cancel: phase=%v", state.Phase())
	}
	h.MustClick("Archive")
	if state.Phase() != undobutton.Pending {
		t.Fatalf("immediate re-click did not start new round: phase=%v", state.Phase())
	}
	h.Advance(500 * time.Millisecond)
	if len(calls) != 0 || state.Phase() != undobutton.Pending {
		t.Fatalf("old deadline committed after immediate re-click: calls=%v phase=%v", calls, state.Phase())
	}
	h.Advance(500 * time.Millisecond)
	if len(calls) != 1 || state.Phase() != undobutton.Committing {
		t.Fatalf("fresh round did not commit once at new deadline: calls=%v phase=%v", calls, state.Phase())
	}
	state.Reset()
	h.MoveTo(ui.Point{X: 110, Y: 70})
	h.Advance(400 * time.Millisecond)
	h.AssertClean()
	h.AssertIdle()
}

func TestUndoButtonRapidClickDoesNotTriggerSiblingRow(t *testing.T) {
	var first, second undobutton.State
	t.Cleanup(first.Reset)
	t.Cleanup(second.Reset)
	rows := ui.NewSignalFunc([]string{"first", "second"}, func(a, b []string) bool { return false })
	var firstCommits, secondCommits int

	h := testkit.New(t, func() {
		ui.Watch(first.Settled, func(settled, _ bool) {
			if settled {
				rows.Set([]string{"second"})
			}
		})
		ui.Column().Style(s.Gap(0)).Children(func() {
			ui.For(rows.Get, func(id string) string { return id }, func(id string) {
				st := &first
				label := "Archive first"
				onCommit := func(ticket uint64) {
					firstCommits++
					first.Complete(ticket, nil)
				}
				if id == "second" {
					st = &second
					label = "Archive second"
					onCommit = func(uint64) { secondCommits++ }
				}
				undobutton.Button(st, label, undobutton.Options{
					Duration:         150 * time.Millisecond,
					FeedbackDuration: 80 * time.Millisecond,
					OnCommit:         onCommit,
				})
			})
		})
	}, testkit.WithSize(320, 160), testkit.WithReduceMotion(true))

	pt := h.MustFind("Archive first").Center()
	h.ClickAt(pt)
	// Hold pointer on the first row while it commits, settles, and removes itself
	// so the second row shifts under the same coordinates before release.
	h.Press(pt, 0)
	h.Advance(300 * time.Millisecond)
	if firstCommits != 1 || !first.Settled() {
		t.Fatalf("first row did not commit and settle: commits=%d settled=%v", firstCommits, first.Settled())
	}
	h.Release(pt)
	h.MoveTo(ui.Point{X: 310, Y: 150})
	h.Advance(300 * time.Millisecond)
	if secondCommits != 0 || second.Phase() != undobutton.Idle {
		t.Fatalf("releasing on shifted sibling triggered it: commits=%d phase=%v", secondCommits, second.Phase())
	}
	h.AssertClean()
	h.AssertIdle()
}

func TestUndoButtonUnmountedCommitReceiptsAndSettle(t *testing.T) {
	const dur = 300 * time.Millisecond
	const fbDur = 150 * time.Millisecond

	t.Run("unmounted-commit-uses-click-callback-and-settles", func(t *testing.T) {
		var state undobutton.State
		t.Cleanup(state.Reset)
		mounted := ui.NewSignal(true)
		mountGen := 1
		var gotGen int
		var gotTicket uint64
		settledWatched := false

		h := testkit.New(t, func() {
			ui.Watch(state.Settled, func(settled, _ bool) {
				if settled {
					settledWatched = true
				}
			})
			ui.Show(mounted, func() {
				gen := mountGen
				undobutton.Button(&state, "Archive", undobutton.Options{
					Duration:         dur,
					FeedbackDuration: fbDur,
					OnCommit: func(ticket uint64) {
						gotGen = gen
						gotTicket = ticket
					},
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))

		h.MustClick("Archive")
		mounted.Set(false)
		h.Frame()

		// Remounting with a newer callback before deadline still commits with the click-time callback.
		mountGen = 2
		mounted.Set(true)
		h.Frame()
		mounted.Set(false)
		h.Frame()

		h.Advance(dur)
		if gotGen != 1 || gotTicket == 0 || state.Phase() != undobutton.Committing {
			t.Fatalf("unmounted commit: gen=%d ticket=%d phase=%v", gotGen, gotTicket, state.Phase())
		}
		if !state.Complete(gotTicket, nil) {
			t.Fatal("Complete(ticket, nil) rejected while unmounted")
		}
		if state.Phase() != undobutton.Succeeded || state.Settled() {
			t.Fatalf("after Complete(nil): phase=%v settled=%v", state.Phase(), state.Settled())
		}
		h.Advance(fbDur)
		if !state.Settled() || !settledWatched {
			t.Fatalf("unmounted success did not settle: settled=%v watched=%v", state.Settled(), settledWatched)
		}
		h.AssertClean()
		h.AssertIdle()
	})

	t.Run("unmounted-failure-and-remount-retry", func(t *testing.T) {
		var state undobutton.State
		t.Cleanup(state.Reset)
		mounted := ui.NewSignal(true)
		var ticket uint64
		commits := 0

		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				undobutton.Button(&state, "Archive", undobutton.Options{
					Duration:         dur,
					FeedbackDuration: fbDur,
					OnCommit: func(id uint64) {
						commits++
						ticket = id
					},
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustClick("Archive")
		mounted.Set(false)
		h.Frame()
		h.Advance(dur)
		if commits != 1 || !state.Complete(ticket, errors.New("boom")) {
			t.Fatalf("unmounted failure receipt failed: commits=%d phase=%v", commits, state.Phase())
		}
		if state.Phase() != undobutton.Failed || state.Settled() {
			t.Fatalf("after failure: phase=%v settled=%v", state.Phase(), state.Settled())
		}
		h.AssertIdle()

		// Remount shows Failed and lets user retry.
		mounted.Set(true)
		h.Frame()
		h.MustClick("Failed, retry")
		h.Advance(dur)
		if commits != 2 || state.Phase() != undobutton.Committing {
			t.Fatalf("retry after unmounted failure: commits=%d phase=%v", commits, state.Phase())
		}
		state.Reset()
		h.Frame()
		h.AssertClean()
		h.AssertIdle()
	})

	t.Run("reset-invalidates-old-ticket", func(t *testing.T) {
		var state undobutton.State
		var ticket uint64
		mounted := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				undobutton.Button(&state, "Archive", undobutton.Options{
					Duration: dur,
					OnCommit: func(id uint64) { ticket = id },
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))

		h.MustClick("Archive")
		mounted.Set(false)
		h.Frame()
		h.Advance(dur)
		if ticket == 0 || state.Phase() != undobutton.Committing {
			t.Fatalf("expected committing ticket, got %d phase=%v", ticket, state.Phase())
		}
		state.Reset()
		if state.Complete(ticket, nil) || state.Phase() != undobutton.Idle {
			t.Fatalf("Reset did not invalidate ticket: phase=%v", state.Phase())
		}
		h.AssertClean()
		h.AssertIdle()
	})
}

func TestUndoButtonLifecycleCleanAndIdle(t *testing.T) {
	for _, stage := range []string{"pending-close", "unmounted-pending-close", "committing-close", "succeeded-close"} {
		t.Run(stage, func(t *testing.T) {
			var state undobutton.State
			mounted := ui.NewSignal(true)
			var ticket uint64
			commits := 0

			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					undobutton.Button(&state, "Archive", undobutton.Options{
						Duration:         300 * time.Millisecond,
						FeedbackDuration: 300 * time.Millisecond,
						OnCommit: func(id uint64) {
							commits++
							ticket = id
						},
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))

			h.MustClick("Archive")
			switch stage {
			case "pending-close":
				h.Advance(100 * time.Millisecond)
			case "unmounted-pending-close":
				mounted.Set(false)
				h.Frame()
			case "committing-close":
				h.Advance(350 * time.Millisecond)
			case "succeeded-close":
				h.Advance(350 * time.Millisecond)
				if !state.Complete(ticket, nil) {
					t.Fatal("Complete failed")
				}
				h.Frame()
			}

			beforeCommits := commits
			h.Close()
			if commits != beforeCommits {
				t.Fatalf("%s committed during window close: %d -> %d", stage, beforeCommits, commits)
			}
			h.AssertClean()
		})
	}
}

func TestUndoButtonClosedWindowContextReclaimed(t *testing.T) {
	for _, stage := range []string{"pending", "unmounted-pending", "committing", "succeeded-feedback"} {
		t.Run(stage, func(t *testing.T) {
			var state undobutton.State
			var weakCtx weak.Pointer[ui.Context]
			t.Run("run", func(t *testing.T) {
				mounted := ui.NewSignal(true)
				var ticket uint64
				h := testkit.New(t, func() {
					if weakCtx.Value() == nil {
						weakCtx = weak.Make(ui.Current())
					}
					ui.Show(mounted, func() {
						undobutton.Button(&state, "Archive", undobutton.Options{
							Duration:         300 * time.Millisecond,
							FeedbackDuration: 300 * time.Millisecond,
							OnCommit:         func(id uint64) { ticket = id },
						})
					})
				}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
				h.MustClick("Archive")
				switch stage {
				case "pending":
					h.Advance(100 * time.Millisecond)
				case "unmounted-pending":
					mounted.Set(false)
					h.Frame()
				case "committing":
					h.Advance(350 * time.Millisecond)
				case "succeeded-feedback":
					h.Advance(350 * time.Millisecond)
					if !state.Complete(ticket, nil) {
						t.Fatal("Complete failed")
					}
					h.Frame()
				}
				mounted.Set(false)
				h.Frame()
				h.Close()
			})
			for range 8 {
				runtime.GC()
			}
			if weakCtx.Value() != nil {
				t.Fatalf("%s retained closed window context while holding undobutton.State without Reset", stage)
			}
			runtime.KeepAlive(&state)
		})
	}
}

func TestUndoButtonDisabledAndBusyHideUndoHint(t *testing.T) {
	for _, mode := range []string{"disabled", "busy"} {
		t.Run(mode, func(t *testing.T) {
			var state undobutton.State
			t.Cleanup(state.Reset)
			flag := ui.NewSignal(false)
			commits := 0

			h := testkit.New(t, func() {
				opts := undobutton.Options{
					Duration:  400 * time.Millisecond,
					UndoLabel: prop.Str("Undo"),
					OnCommit:  func(uint64) { commits++ },
				}
				if mode == "busy" {
					opts.Style.Busy = flag.Get
				}
				b := undobutton.Button(&state, "Archive", opts)
				if mode == "disabled" {
					b.Disabled(flag)
				}
			}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustClick("Archive")
			node := h.MustAccessByRole(ui.RoleButton, "Undo")
			if node.Description == "" {
				t.Fatal("active Pending button should expose undo hint description")
			}

			flag.Set(true)
			h.Frame()
			node = h.MustAccessByRole(ui.RoleButton, "Undo")
			if node.Description != "" {
				t.Fatalf("%s Pending button must hide undo hint description, got %q", mode, node.Description)
			}
			flag.Set(false)
			h.Frame()
			node = h.MustAccessByRole(ui.RoleButton, "Undo")
			if node.Description == "" {
				t.Fatalf("re-enabled %s Pending button did not restore undo hint description", mode)
			}
			h.MustClick("Undo")
			h.Advance(600 * time.Millisecond)
			if commits != 0 || state.Phase() != undobutton.Idle {
				t.Fatalf("re-enabled undo failed: commits=%d phase=%v", commits, state.Phase())
			}
			h.AssertClean()
			h.AssertIdle()
		})
	}
}
