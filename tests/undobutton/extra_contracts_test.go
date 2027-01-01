package undobutton_test

import (
	"bytes"
	"fmt"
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

func observePaints(count *int) {
	ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).Draw(func(p *ui.Painter, _ ui.Rect) {
		*count++
		p.RepaintAfter(time.Hour)
	})
}

func TestUndoButtonLateDisableCancelsDeadline(t *testing.T) {
	const duration = 200 * time.Millisecond
	for _, target := range []string{"button", "parent"} {
		for _, when := range []string{"pending", "deadline"} {
			t.Run(target+"/"+when, func(t *testing.T) {
				var state undobutton.State
				t.Cleanup(state.Reset)
				disabled := ui.NewSignal(false)
				calls := 0
				tt := testkit.New(t, func() {
					parent := ui.Box()
					if target == "parent" {
						parent.Disabled(disabled)
					}
					parent.Children(func() {
						b := undobutton.Button(&state, "Archive", undobutton.Options{
							Duration: duration, UndoLabel: prop.Str("Undo"), OnCommit: func(uint64) { calls++ },
						})
						if target == "button" {
							b.Disabled(disabled)
						}
					})
				}, testkit.WithSize(240, 60))

				tt.MustClick("Archive")
				if state.Phase() != undobutton.Pending {
					t.Fatal("click did not open the undo window")
				}
				if when == "pending" {
					tt.Advance(duration / 2)
					disabled.Set(true)
					tt.Frame()
					if state.Phase() != undobutton.Pending {
						t.Errorf("disabled pending phase = %v, want pending", state.Phase())
					}
				} else {
					tt.Advance(duration - 42*time.Millisecond)
					disabled.Set(true)
				}
				tt.Advance(2 * duration)
				if calls != 1 || state.Phase() != undobutton.Committing {
					t.Fatalf("disabled deadline must commit once: calls=%d phase=%v", calls, state.Phase())
				}

				state.Reset()
				disabled.Set(false)
				tt.Frame()
				tt.MustClick("Archive")
				tt.MustClick("Undo")
				tt.Advance(duration)
				if calls != 1 || state.Phase() != undobutton.Idle {
					t.Fatal("reactivated undo window could not be canceled")
				}
				tt.MustClick("Archive")
				tt.Advance(duration)
				if calls != 2 || state.Phase() != undobutton.Committing {
					t.Fatalf("enabled deadline: calls=%d phase=%v", calls, state.Phase())
				}
			})
		}
	}
}

func TestUndoButtonSuppressedDeadlineCannotReplay(t *testing.T) {
	const duration = 200 * time.Millisecond
	var state undobutton.State
	t.Cleanup(state.Reset)
	disabled := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		b := undobutton.Button(&state, "Archive", undobutton.Options{
			Duration: duration, OnCommit: func(uint64) { calls++ },
		})
		b.Disabled(disabled)
		// Clearing caller Draw slot must not disrupt internal probes or painting.
		b.Draw(nil)
	}, testkit.WithSize(240, 60))
	tt.MustClick("Archive")
	disabled.Set(true)
	tt.Frame()
	tt.Advance(duration)
	disabled.Set(false)
	tt.Frame()
	tt.Advance(duration)
	if calls != 1 || state.Phase() != undobutton.Committing {
		t.Fatalf("disabled deadline must commit exactly once: calls=%d phase=%v", calls, state.Phase())
	}
}

func TestInactiveWindowPausesUndoPaint(t *testing.T) {
	const duration = 2 * time.Second
	var state undobutton.State
	tt := testkit.New(t, func() {
		undobutton.Button(&state, "Action", undobutton.Options{Duration: duration, OnCommit: func(uint64) {}})
	}, testkit.WithSize(260, 80))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(100 * time.Millisecond)
	tt.SetWindowActive(false)
	tt.Advance(50 * time.Millisecond)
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
	if state.Phase() != undobutton.Committing {
		t.Fatal("pausing paint discarded an enabled deadline")
	}
}

func TestUndoButtonSmoothstepMeniscusContinuityAcrossThemes(t *testing.T) {
	configs := []struct {
		name     string
		size     button.Size
		variant  button.Variant
		iconOnly bool
	}{
		{"small-quiet-icon", button.Small, button.Quiet, true},
		{"medium-neutral-text", button.Medium, button.Neutral, false},
	}
	for _, cfg := range configs {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(fmt.Sprintf("%s/%s", cfg.name, mode), func(t *testing.T) {
				var state undobutton.State
				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						undobutton.Button(&state, "Archive", undobutton.Options{
							Style:    button.Style{Size: cfg.size, Variant: cfg.variant, IconOnly: cfg.iconOnly},
							Icon:     icons.Archive,
							OnCommit: func(uint64) { t.Fatal("canceled undo committed") },
						})
					})
				}, testkit.WithSize(320, 120), testkit.WithMode(mode))
				tt.SetLocale("en")
				tt.Frame()
				r := tt.MustFind("Archive")
				tt.MustClick("Archive")
				tt.MoveTo(ui.Point{})
				tt.Advance(1250 * time.Millisecond)

				img := tt.Image()
				probeX := int(r.X + 4)
				yStart, yEnd := int(r.Y+3), int(r.Y+r.H-4)
				topPx := img.RGBAAt(probeX, yStart)
				botPx := img.RGBAAt(probeX, yEnd)
				topLum := theme.RelativeLuminance(s.RGB(topPx.R, topPx.G, topPx.B))
				botLum := theme.RelativeLuminance(s.RGB(botPx.R, botPx.G, botPx.B))
				if topPx == botPx {
					t.Fatalf("undo reservoir showed no vertical fill difference at 50%% (%v)", topPx)
				}
				increasing := botLum > topLum
				distinctMid := map[s.Color]struct{}{}
				prevLum := topLum
				const eps = 0.002
				for y := yStart; y <= yEnd; y++ {
					p := img.RGBAAt(probeX, y)
					c := s.RGB(p.R, p.G, p.B)
					lum := theme.RelativeLuminance(c)
					if increasing && lum < prevLum-eps {
						t.Fatalf("non-monotonic meniscus luminance dip at y=%d: %.4f -> %.4f (seam artifact)", y, prevLum, lum)
					}
					if !increasing && lum > prevLum+eps {
						t.Fatalf("non-monotonic meniscus luminance spike at y=%d: %.4f -> %.4f (seam artifact)", y, prevLum, lum)
					}
					prevLum = lum
					if p != topPx && p != botPx {
						distinctMid[c] = struct{}{}
					}
				}
				if len(distinctMid) < 3 {
					t.Fatalf("smoothstep meniscus had only %d intermediate rows between top (%v) and bottom (%v), want >= 3", len(distinctMid), topPx, botPx)
				}

				tt.MustClick("Undo Archive")
				tt.MoveTo(ui.Point{})
				tt.Advance(450 * time.Millisecond)
				if state.Phase() != undobutton.Idle || testkit.MotionPending(tt) {
					t.Fatalf("unhovered cancel drain did not settle cleanly: phase=%v pending=%v", state.Phase(), testkit.MotionPending(tt))
				}
			})
		}
	}
}

func TestUndoBusyFaceBlocksInputWithinClickableParent(t *testing.T) {
	busy := ui.NewSignal(false)
	lateDisabled := ui.NewSignal(false)
	var undo undobutton.State
	parentCalls, calls := 0, 0
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Row().Style(s.Width(240), s.Height(64)).OnClick(func() { parentCalls++ }).Children(func() {
				undobutton.Button(&undo, "Action", undobutton.Options{
					Style:    button.Style{Busy: busy.Get},
					OnCommit: func(uint64) { calls++ },
				}).Disabled(lateDisabled)
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceLight))
	r := tt.MustFind("Action")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	busy.Set(true)
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	info, ok := tt.AccessByRole(ui.RoleButton, "Action")
	if !ok || !info.Disabled || !info.Busy {
		t.Fatalf("busy semantics: %+v, found=%t", info, ok)
	}
	for _, px := range []float32{r.X + 2, x, r.X + r.W - 2} {
		tt.ClickAt(ui.Point{X: px, Y: y})
	}
	if calls != 0 || parentCalls != 0 || undo.Phase() != undobutton.Idle {
		t.Fatalf("busy action took input: calls=%d parent=%d undo=%v", calls, parentCalls, undo.Phase())
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("busy action took a tab stop")
	}
	lateDisabled.Set(true)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "Action"); !ok || !info.Disabled || info.Focusable {
		t.Fatalf("explicitly disabled semantics: %+v, found=%t", info, ok)
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Action") {
		t.Fatal("disabled action took keyboard focus")
	}
}

func TestActiveUndoCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var undoState undobutton.State
	t.Cleanup(undoState.Reset)
	commits := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				undobutton.Button(&undoState, "Purge cache", undobutton.Options{
					Duration: 2 * time.Second,
					OnCommit: func(ticket uint64) {
						commits++
						undoState.Complete(ticket, nil)
					},
				}).Key("active-undo")
			})
		})
	}, testkit.WithSize(360, 160))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("Purge cache")
	h.SettleFrames(6)
	if undoState.Phase() != undobutton.Pending {
		t.Fatalf("undo phase = %v, want Pending", undoState.Phase())
	}
	// Unmounting stops painting immediately while State keeps its single countdown timer.
	mounted.Set(false)
	h.SettleFrames(4)
	if h.Timers() != 1 || h.FrameRequested() || h.Animating() {
		t.Fatalf("unmounted active undo: timers=%d frameReq=%v animating=%v", h.Timers(), h.FrameRequested(), h.Animating())
	}
	h.AssertZeroIdleRepaints(20)
	// Deadline commits and settles while unmounted, returning to zero timers.
	h.Advance(2 * time.Second)
	if commits != 1 || undoState.Phase() != undobutton.Succeeded {
		t.Fatalf("unmounted countdown did not commit: commits=%d phase=%v", commits, undoState.Phase())
	}
	h.Advance(700 * time.Millisecond)
	if !undoState.Settled() {
		t.Fatal("unmounted success did not settle")
	}
	h.AssertClean()
	h.AssertIdle()

	// Remount and reset, then verify full clean unmount on an idle button.
	undoState.Reset()
	mounted.Set(true)
	h.Frame()
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestUndoCommittingMotionStopsAndResumes(t *testing.T) {
	const clipW = 160
	explicit := ui.NewSignal(false)
	ancestor := ui.NewSignal(false)
	lateParent := ui.NewSignal(false)
	chained := ui.NewSignal(false)
	offset := ui.NewSignal[float32](0)
	var undo undobutton.State
	paints := 0
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(clipW), s.Height(64), s.Overflow(s.ScrollX)).Scrollbars(false).Children(func() {
			parent := ui.Box().Style(
				s.Position(s.Absolute),
				s.Width(clipW),
				s.Height(64),
				s.Dynamic(func() s.Attr { return s.Left(offset.Get()) }),
			).Disabled(func() bool { return ancestor.Get() || lateParent.Get() })
			parent.Children(func() {
				undobutton.Button(&undo, "Archive", undobutton.Options{
					Duration: time.Millisecond, OnCommit: func(uint64) {},
				}).Disabled(func() bool { return explicit.Get() || chained.Get() })
			})
		})
		observePaints(&paints)
	}, testkit.WithSize(clipW+64, 80))
	tt.MustClick("Archive")
	tt.MoveTo(ui.Point{X: clipW + 48, Y: 72})
	tt.Advance(time.Second)
	moving := func(t *testing.T) {
		t.Helper()
		frame := bytes.Clone(tt.Image().Pix)
		for range 48 {
			tt.Advance(100 * time.Millisecond)
			if !bytes.Equal(frame, tt.Image().Pix) {
				return
			}
		}
		t.Fatal("visible enabled control did not animate")
	}
	moving(t)
	for _, stop := range []string{"inactive", "hidden", "clip margin", "explicit", "ancestor", "late parent", "chained"} {
		t.Run(stop, func(t *testing.T) {
			switch stop {
			case "inactive":
				tt.SetWindowActive(false)
			case "hidden":
				tt.SetWindowHidden(true)
			case "clip margin":
				offset.Set(clipW + 2)
			case "explicit":
				explicit.Set(true)
			case "ancestor":
				ancestor.Set(true)
			case "late parent":
				lateParent.Set(true)
			case "chained":
				chained.Set(true)
			}
			tt.Frame()
			tt.Frame()
			count := paints
			tt.Advance(4 * time.Second)
			if tt.FrameRequested() || paints != count {
				t.Errorf("paused: frameRequested=%t extra paints=%d", tt.FrameRequested(), paints-count)
			}
			offset.Set(0)
			explicit.Set(false)
			ancestor.Set(false)
			lateParent.Set(false)
			chained.Set(false)
			tt.SetWindowActive(true)
			tt.SetWindowHidden(false)
			tt.Frame()
			moving(t)
		})
	}
}

func TestUndoButtonDisabledContract(t *testing.T) {
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			var st undobutton.State
			return undobutton.Button(&st, "Archive", undobutton.Options{
				Duration: 120 * time.Millisecond,
				OnCommit: func(uint64) {
					fires++
					st.Reset()
				},
			})
		},
		Trigger: func(h *testkit.Harness) {
			h.MustClick("Archive")
			h.Advance(150 * time.Millisecond)
		},
		Fires: func() int { return fires },
	})
}

func TestMyGo1UndoButtonContracts(t *testing.T) {
	t.Run("NilAndTypedNilSafe", func(t *testing.T) {
		var nilStrSig *ui.Signal[string]
		tt := testkit.New(t, func() {
			undobutton.Button(nil, nilStrSig, undobutton.Options{})
		}, testkit.WithSize(240, 80), testkit.WithReduceMotion(true))
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if testkit.MotionPending(tt) {
			t.Fatalf("nil undobutton left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("LiveThemeSwitch", func(t *testing.T) {
		lightNative := theme.Resolve(theme.AppearanceLight, false).Native
		darkNative := theme.Resolve(theme.AppearanceDark, false).Native
		blackNative := theme.Resolve(theme.AppearanceBlack, false).Native
		hcNative := theme.Resolve(theme.AppearanceLight, true).Native
		customNative := *darkNative
		customNative.Accent = s.Hex("#E11D48")
		customNative.Surface = s.Hex("#14101A")
		subTheme := ui.NewSignal[*ui.Theme](lightNative)
		var undoState undobutton.State
		tt := testkit.New(t, func() {
			ui.Themed(subTheme).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					undobutton.Button(&undoState, "Archive", undobutton.Options{OnCommit: func(uint64) {}})
				})
			})
		}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		snapshots := make(map[string][]byte)
		for _, step := range []struct {
			name string
			fn   func()
		}{
			{"light", func() { tt.SetMode(theme.AppearanceLight); subTheme.Set(lightNative) }},
			{"dark", func() { tt.SetMode(theme.AppearanceDark); subTheme.Set(darkNative) }},
			{"black", func() { tt.SetMode(theme.AppearanceBlack); subTheme.Set(blackNative) }},
			{"high-contrast", func() {
				tt.SetPreferences(ui.Preferences{HighContrast: true})
				tt.SetMode(theme.AppearanceLight)
				subTheme.Set(hcNative)
			}},
			{"unregistered-themed", func() {
				tt.SetPreferences(ui.Preferences{})
				tt.SetMode(theme.AppearanceDark)
				subTheme.Set(&customNative)
			}},
		} {
			step.fn()
			tt.Frame()
			pix := bytes.Clone(tt.Image().Pix)
			for prevName, prevPix := range snapshots {
				if bytes.Equal(prevPix, pix) {
					t.Errorf("theme %q rendered identical pixels to %q", step.name, prevName)
				}
			}
			snapshots[step.name] = pix
		}
	})

	t.Run("NonClobberingCallerSlots", func(t *testing.T) {
		var drawCalls, drawOverCalls, hoverCalls, observeCalls int
		var undoState undobutton.State
		var undoEl ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				undoEl = undobutton.Button(&undoState, "UndoSlot", undobutton.Options{
					Duration: 200 * time.Millisecond,
					OnCommit: func(uint64) {},
				})
				undoEl.Draw(func(*ui.Painter, ui.Rect) { drawCalls++ })
				undoEl.DrawOver(func(*ui.Painter, ui.Rect) { drawOverCalls++ })
				undoEl.OnHover(func(bool) { hoverCalls++ })
				undoEl.ObserveInput(func(ui.InputEvent) { observeCalls++ })
			})
		}, testkit.WithSize(300, 100))
		tt.Frame()
		if drawCalls == 0 || drawOverCalls == 0 {
			t.Fatalf("caller Draw/DrawOver slots were clobbered: draw=%d drawOver=%d", drawCalls, drawOverCalls)
		}
		r := tt.MustAccessByRole(ui.RoleButton, "UndoSlot").Bounds
		tt.MoveTo(r.Center())
		tt.Press(r.Center(), 0)
		tt.Release(r.Center())
		undoState.Reset()
		tt.Frame()
		if hoverCalls == 0 || observeCalls == 0 {
			t.Fatalf("caller OnHover/ObserveInput slots were clobbered: hover=%d observe=%d", hoverCalls, observeCalls)
		}
		secondHover := 0
		undoEl.Draw(nil).DrawOver(nil).OnHover(func(bool) { secondHover++ }).ObserveInput(nil)
		before := hoverCalls
		tt.MoveTo(ui.Point{X: -1, Y: -1})
		tt.MoveTo(r.Center())
		if secondHover == 0 || hoverCalls-before != secondHover {
			t.Fatalf("hover listeners received %d and %d events", hoverCalls-before, secondHover)
		}
		tt.Frame()
		tt.MustClick("UndoSlot")
		if undoState.Phase() != undobutton.Pending {
			t.Fatalf("clearing caller slots broke open: phase=%v", undoState.Phase())
		}
		tt.Advance(240 * time.Millisecond)
		if undoState.Phase() != undobutton.Committing {
			t.Fatalf("clearing caller slots broke commit: phase=%v", undoState.Phase())
		}
	})

	t.Run("PressThenAncestorDisableReleaseGuard", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		var state undobutton.State
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				undobutton.Button(&state, "Archive", undobutton.Options{
					Duration: 200 * time.Millisecond,
					OnCommit: func(uint64) {},
				})
			})
		}, testkit.WithSize(220, 80))
		r := tt.MustFind("Archive")
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Frame()
		tt.Release(r.Center())
		if state.Phase() != undobutton.Idle {
			t.Fatalf("started pending after ancestor disabled mid-press: phase=%v", state.Phase())
		}
	})
}
