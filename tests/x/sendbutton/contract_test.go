package sendbutton_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

func motionPending(tt *testkit.Harness) bool {
	return tt.FrameRequested() || tt.Animating() || tt.Timers() != 0
}

func observePaints(count *int) {
	ui.Box().Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).Draw(func(p *ui.Painter, _ ui.Rect) {
		*count++
		p.RepaintAfter(time.Hour)
	})
}

func TestMotionStopsAndResumes(t *testing.T) {
	const clipW = 160
	explicit := ui.NewSignal(false)
	ancestor := ui.NewSignal(false)
	lateParent := ui.NewSignal(false)
	chained := ui.NewSignal(false)
	offset := ui.NewSignal[float32](0)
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
				b := sendbutton.Button(sendbutton.Options{
					Status: func() sendbutton.Status { return sendbutton.Submitting },
				})
				b.Disabled(func() bool { return explicit.Get() || chained.Get() })
			})
		})
		observePaints(&paints)
	}, testkit.WithSize(clipW+64, 80))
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
		t.Fatal("visible enabled send button did not animate")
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

func TestBusyFaceBlocksInputWithinClickableParent(t *testing.T) {
	busy := ui.NewSignal(false)
	lateDisabled := ui.NewSignal(false)
	parentCalls, calls := 0, 0
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Row().Style(s.Width(240), s.Height(64)).OnClick(func() { parentCalls++ }).Children(func() {
				b := sendbutton.Button(sendbutton.Options{
					Status: func() sendbutton.Status {
						if busy.Get() {
							return sendbutton.Submitting
						}
						return sendbutton.Idle
					},
					Labels: sendbutton.Labels{Send: prop.Str("Action"), Submitting: prop.Str("Action")},
					OnSend: func() { calls++ },
				})
				b.Disabled(lateDisabled)
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceLight))
	r := tt.MustAccessByRole(ui.RoleButton, "Action").Bounds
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
	if calls != 0 || parentCalls != 0 {
		t.Fatalf("busy send button took input: calls=%d parent=%d", calls, parentCalls)
	}
	lateDisabled.Set(true)
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "Action"); !ok || !info.Disabled || info.Focusable {
		t.Fatalf("explicitly disabled semantics: %+v, found=%t", info, ok)
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Action") {
		t.Fatal("disabled send button took keyboard focus")
	}
}

func TestDisabledContract(t *testing.T) {
	status := ui.NewSignal(sendbutton.Idle)
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return sendbutton.Button(sendbutton.Options{
				Status: status.Get,
				Labels: sendLabels(),
				OnSend: func() { fires++ },
				OnStop: func() { fires++ },
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			status.Set(sendbutton.Submitting)
			h.Frame()
			status.Set(sendbutton.Idle)
		},
		Trigger: func(h *testkit.Harness) { h.MustClick("Send message") },
		Fires:   func() int { return fires },
	})
}

func TestMiniDensity(t *testing.T) {
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			sendbutton.Button(sendbutton.Options{
				Size:   button.Mini,
				Labels: sendbutton.Labels{Send: prop.Str("Send")},
				OnSend: func() {},
			})
		})
	}, testkit.WithSize(200, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	if sendBtn, ok := tt.AccessByRole(ui.RoleButton, "Send"); !ok || sendBtn.Bounds.H != theme.ControlHeightMini {
		t.Fatalf("Mini sendbutton.Button bounds = %+v, ok=%v, want H=%.0f", sendBtn.Bounds, ok, theme.ControlHeightMini)
	}
}

func TestZeroOptionsAndPurePaintContracts(t *testing.T) {
	t.Run("ZeroOptionsSafe", func(t *testing.T) {
		tt := testkit.New(t, func() {
			sendbutton.Button(sendbutton.Options{})
		}, testkit.WithSize(160, 80), testkit.WithReduceMotion(true))
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if motionPending(tt) {
			t.Fatalf("zero options left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("InitiallyOffscreenZeroIdleFrames", func(t *testing.T) {
		left := ui.NewSignal[float32](500)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Width(400), s.Height(120), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Top(16),
					s.Dynamic(func() s.Attr { return s.Left(left.Get()) }),
				).Children(func() {
					sendbutton.Button(sendbutton.Options{
						Status: func() sendbutton.Status { return sendbutton.Submitting },
						OnSend: func() {},
						OnStop: func() {},
					})
				})
			})
		}, testkit.WithSize(400, 120))

		tt.Advance(100 * time.Millisecond)
		if motionPending(tt) {
			t.Fatalf("initially offscreen submitting left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
		left.Set(12)
		tt.Frame()
		if !motionPending(tt) {
			t.Fatal("submitting button did not resume animation when moved onscreen")
		}
		left.Set(500)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		if motionPending(tt) {
			t.Fatalf("moved back offscreen left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("PurePaintSubmittingBudget", func(t *testing.T) {
		zeroLayout := testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}
		tt := testkit.New(t, func() {
			sendbutton.Button(sendbutton.Options{
				Status: func() sendbutton.Status { return sendbutton.Submitting },
				OnSend: func() {},
				OnStop: func() {},
			})
		}, testkit.WithSize(160, 80))
		tt.Frame()
		tt.AssertBudget("send arc steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
	})
}

func TestAncestorDisableAndOffscreenTransitions(t *testing.T) {
	t.Run("PressThenAncestorDisableWithFrame", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		sends := 0
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				sendbutton.Button(sendbutton.Options{
					Labels: sendLabels(),
					OnSend: func() { sends++ },
				})
			})
		}, testkit.WithSize(200, 80))
		r := tt.MustAccessByRole(ui.RoleButton, "Send message").Bounds
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Frame()
		tt.Release(r.Center())
		if sends != 0 {
			t.Fatalf("fired OnSend after ancestor disabled mid-press: sends=%d", sends)
		}
	})

	t.Run("FocusLossSameEvent", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		sends := 0
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				sendbutton.Button(sendbutton.Options{
					Labels: sendLabels(),
					OnSend: func() { sends++ },
				})
			})
		}, testkit.WithSize(200, 80))
		r := tt.MustAccessByRole(ui.RoleButton, "Send message").Bounds
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Release(r.Center())
		if sends != 0 {
			t.Fatalf("fired OnSend on same-event ancestor disable without Frame: sends=%d", sends)
		}
	})

	t.Run("SymbolicPaletteColorsMatchResolved", func(t *testing.T) {
		base := *theme.Resolve(theme.AppearanceLight, false)
		native := base.Native

		symTok := base
		symTok.Action.Primary = s.Palette.Accent
		symTok.Action.OnPrimary = s.Palette.AccentText
		symTok.Disabled.Surface = s.Palette.Surface
		symTok.Disabled.Border = s.Palette.Border

		resTok := base
		resTok.Action.Primary = native.Resolve(s.Palette.Accent)
		resTok.Action.OnPrimary = native.Resolve(s.Palette.AccentText)
		resTok.Disabled.Surface = native.Resolve(s.Palette.Surface)
		resTok.Disabled.Border = native.Resolve(s.Palette.Border)

		symSig := ui.NewSignal(&symTok)
		resSig := ui.NewSignal(&resTok)
		build := func(tokSig *ui.Signal[*theme.Tokens]) {
			theme.WithTokens(tokSig, func() {
				ui.Box().Style(s.Padding(12)).Children(func() {
					sendbutton.Button(sendbutton.Options{
						Status: func() sendbutton.Status { return sendbutton.Submitting },
						OnSend: func() {},
						OnStop: func() {},
					})
				})
			})
		}
		now := time.Unix(1_700_000_000, 0)
		ttSym := testkit.New(t, func() { build(symSig) }, testkit.WithSize(200, 100), testkit.WithNow(now), testkit.WithReduceMotion(true))
		ttRes := testkit.New(t, func() { build(resSig) }, testkit.WithSize(200, 100), testkit.WithNow(now), testkit.WithReduceMotion(true))
		if !bytes.Equal(ttSym.Image().Pix, ttRes.Image().Pix) {
			t.Fatal("symbolic s.Palette.* tokens rendered differently from resolved concrete colors")
		}
	})

	t.Run("InitiallyOffscreenTransitionZeroFrames", func(t *testing.T) {
		status := ui.NewSignal(sendbutton.Idle)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Width(200), s.Height(100), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(400), s.Top(10)).Children(func() {
					sendbutton.Button(sendbutton.Options{
						Status: status.Get,
						OnSend: func() {},
						OnStop: func() {},
					})
				})
			})
		}, testkit.WithSize(200, 100))

		status.Set(sendbutton.Streaming)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("initially offscreen transition left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
		status.Set(sendbutton.Idle)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("initially offscreen return left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("HiddenAndDisabledTransitionZeroFrames", func(t *testing.T) {
		status := ui.NewSignal(sendbutton.Idle)
		hidden := ui.NewSignal(true)
		disabled := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Hidden(hidden).Children(func() {
				sendbutton.Button(sendbutton.Options{
					Status: status.Get,
					OnSend: func() {},
					OnStop: func() {},
				}).Disabled(disabled)
			})
		}, testkit.WithSize(200, 100))

		status.Set(sendbutton.Streaming)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("hidden transition left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}

		disabled.Set(true)
		hidden.Set(false)
		tt.Frame()
		tt.Frame()
		status.Set(sendbutton.Idle)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("disabled transition left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})
}
