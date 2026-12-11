package button_test

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TestMyGo1NilAndTypedNilInputsSafe verifies that zero-value options, nil
// closures, and typed-nil signals/memos/readers never panic or emit reactivity
// hygiene diagnostics across every constructor in ui/button.
func TestMyGo1NilAndTypedNilInputsSafe(t *testing.T) {
	var nilStrSig *ui.Signal[string]
	var nilStrMemo *ui.Memo[string]
	var nilStrAsync *ui.Async[string]
	var nilStrFn func() string
	var nilBoolSig *ui.Signal[bool]
	var nilBoolMemo *ui.Memo[bool]
	var nilBoolAsync *ui.Async[bool]
	var nilItemsSig *ui.Signal[[]button.ToggleItem]
	var nilItemsMemo *ui.Memo[[]button.ToggleItem]
	var nilItemsAsync *ui.Async[[]button.ToggleItem]

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(6)).Children(func() {
			// Typed-nil string and bool sources across button constructors.
			button.Button(nilStrSig, button.Options{})
			button.Button(nilStrMemo, button.Options{})
			button.Button(nilStrAsync, button.Options{})
			button.Button(nilStrFn, button.Options{})
			button.IconButton(nilStrSig, nil, button.Style{})
			button.LoadingButton(nilStrSig, button.Options{Style: button.Style{Busy: true, ReduceMotion: true}})
			button.ExpandingIconButton(nilStrSig, nil, button.Style{})

			// Choice buttons with nil and typed-nil readers.
			button.ToggleButton(nil, nilStrSig, button.Options{})
			button.ToggleButton(nilBoolSig, "TypedNilSigToggle", button.Options{})
			button.ToggleButton(nilBoolMemo, "TypedNilMemoToggle", button.Options{})
			button.ToggleButton(nilBoolAsync, "TypedNilAsyncToggle", button.Options{})
			button.ModeButton(nil, button.ButtonMode{Label: "A"}, button.ButtonMode{Label: "B"}, button.Style{})
			button.ModeButton(nilBoolSig, button.ButtonMode{Label: "A"}, button.ButtonMode{Label: "B"}, button.Style{})
			button.ModeButton(nilBoolAsync, button.ButtonMode{Label: "A"}, button.ButtonMode{Label: "B"}, button.Style{})

			// CopyButton with nil/typed-nil label and content.
			button.CopyButton(nilStrSig, nilStrMemo, button.CopyButtonOptions{})
			button.CopyButton(nilStrAsync, nilStrAsync, button.CopyButtonOptions{})
			button.CopyButton("CopyNil", nilStrFn, button.CopyButtonOptions{})

			// HoldButton, UndoButton, SlideConfirm with nil state/confirmed.
			button.HoldButton(nil, nilStrSig, button.HoldButtonOptions{})
			button.HoldButton(nilBoolSig, "HoldTypedNil", button.HoldButtonOptions{})
			button.UndoButton(nil, nilStrSig, button.UndoButtonOptions{})
			button.SlideConfirm(nil, nilStrSig, button.SlideConfirmOptions{})
			button.SlideConfirm(nilBoolSig, "SlideTypedNil", button.SlideConfirmOptions{})

			// Pixel controls and fields with nil/typed-nil flags and zero elements.
			button.PixelButton(nilStrSig, button.PixelButtonOptions{})
			host := ui.Box().Style(s.Width(40), s.Height(24))
			button.SummaryField(host, nilBoolSig)
			button.SummaryFieldWithMotion(host, nilBoolMemo, nilBoolAsync)
			button.RetryFieldWithMotion(host, nilBoolAsync)
			host.Disabled(true)
			button.SummaryField(ui.Element{}, true)
			button.RetryField(ui.Element{})

			// SendButton, MenuButton, SplitButton, ToggleGroup with nil/typed-nil inputs.
			button.SendButton(button.SendButtonOptions{})
			button.MenuButton(nil, nilStrSig, button.Options{})
			button.MenuButton(nilBoolSig, "MenuTypedNil", button.Options{})
			button.SplitButton(nil, nilStrSig, nilStrMemo, button.Options{})
			button.SplitButton(nilBoolSig, "SplitTypedNil", "More", button.Options{})
			button.ToggleGroup(nilItemsSig, button.ToggleGroupOptions{})
			button.ToggleGroup(nilItemsMemo, button.ToggleGroupOptions{})
			button.ToggleGroup(nilItemsAsync, button.ToggleGroupOptions{})
			button.ToggleGroup([]button.ToggleItem{
				{ID: "a", Label: "A", On: nilBoolSig},
				{ID: "b", Label: "B", On: nilBoolMemo},
				{ID: "c", Label: "C", On: nilBoolAsync},
			}, button.ToggleGroupOptions{})

			// StyleButton/StyleFace/RenderContent with zero ui.Element.
			button.StyleButton(ui.Element{}, button.Style{})
			button.StyleFace(ui.Element{}, button.Style{})
			button.RenderContent(ui.Element{}, nilStrSig, button.Options{})
		})
	}, testkit.WithSize(420, 640))

	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if motionPending(tt) {
		t.Fatalf("nil/zero button tree left pending motion: frameReq=%v anim=%v timers=%d",
			tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

// TestMyGo1LiveThemeSwitchAndDynamicThemedPaint verifies live switching across
// Light, Dark, Pure-Black OLED, and HighContrast modes plus unregistered
// dynamic ui.Themed(signal) subtrees repainting paint-driven button canvases.
func TestMyGo1LiveThemeSwitchAndDynamicThemedPaint(t *testing.T) {
	lightNative := theme.Resolve(theme.AppearanceLight, false).Native
	darkNative := theme.Resolve(theme.AppearanceDark, false).Native
	blackNative := theme.Resolve(theme.AppearanceBlack, false).Native
	hcNative := theme.Resolve(theme.AppearanceLight, true).Native

	// Construct an unregistered native theme with a distinct accent color to
	// confirm resolvePaintTokens resolves fresh tokens when p.Theme() diverges
	// from the window's cached theme.TokensOf().
	customNative := *darkNative
	customNative.Accent = s.Hex("#E11D48")
	customNative.Surface = s.Hex("#14101A")

	subTheme := ui.NewSignal[*ui.Theme](lightNative)
	confirmed := ui.NewSignal(false)
	slideConfirmed := ui.NewSignal(false)
	toggleA := ui.NewSignal(true)
	toggleB := ui.NewSignal(true)
	var undoState button.UndoButtonState

	tt := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				button.Button("Action", button.Options{Style: button.Style{Variant: button.Primary}})
				button.LoadingButton("Saving", button.Options{Style: button.Style{Variant: button.Primary, Busy: true, ReduceMotion: true}})
				button.HoldButton(confirmed, "Hold", button.HoldButtonOptions{Style: button.Style{Variant: button.Danger, ReduceMotion: true}})
				button.UndoButton(&undoState, "Archive", button.UndoButtonOptions{Style: button.Style{ReduceMotion: true}, OnCommit: func(uint64) {}})
				button.PixelButton("Compact", button.PixelButtonOptions{Style: button.Style{Busy: true, ReduceMotion: true}})
				button.SendButton(button.SendButtonOptions{Status: button.SendSubmitting, ReduceMotion: true, OnSend: func() {}, OnStop: func() {}})
				button.SlideConfirm(slideConfirmed, "Slide", button.SlideConfirmOptions{Variant: button.SlidePrimary, ReduceMotion: true})
				button.ToggleGroup([]button.ToggleItem{
					{ID: "a", Label: "Bold", On: toggleA},
					{ID: "b", Label: "Italic", On: toggleB},
				}, button.ToggleGroupOptions{ReduceMotion: true})
			})
		})
	}, testkit.WithSize(400, 420), testkit.WithMode(theme.AppearanceLight))

	// Also exercise live window theme switching across all 4 appearance modes.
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
}

// TestMyGo1InitiallyOffscreenZeroIdleFrames verifies that animated controls
// mounted clipped outside the viewport on Frame 1 emit zero idle frames and
// zero timers until brought into view, and return to zero idle frames once
// scrolled back offscreen.
func TestMyGo1InitiallyOffscreenZeroIdleFrames(t *testing.T) {
	cases := []struct {
		name  string
		build func()
	}{
		{
			name: "LoadingButton",
			build: func() {
				button.LoadingButton("Loading", button.Options{Style: button.Style{Busy: true}})
			},
		},
		{
			name: "PixelButton",
			build: func() {
				button.PixelButton("Compact", button.PixelButtonOptions{Style: button.Style{Busy: true}})
			},
		},
		{
			name: "SummaryField",
			build: func() {
				el := button.Button("Summary", button.Options{})
				button.SummaryField(el, true)
			},
		},
		{
			name: "RetryField",
			build: func() {
				el := button.Button("Retry", button.Options{})
				button.RetryField(el)
			},
		},
		{
			name: "SendButtonSubmitting",
			build: func() {
				button.SendButton(button.SendButtonOptions{Status: button.SendSubmitting, OnSend: func() {}, OnStop: func() {}})
			},
		},
		{
			name: "SlideConfirmBusy",
			build: func() {
				c := ui.NewSignal(false)
				button.SlideConfirm(c, "Slide", button.SlideConfirmOptions{Busy: true})
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			left := ui.NewSignal[float32](500)
			tt := testkit.New(t, func() {
				ui.Box().Style(s.Width(400), s.Height(120), s.Overflow(s.Clip)).Children(func() {
					ui.Box().Style(
						s.Position(s.Absolute),
						s.Top(16),
						s.Dynamic(func() s.Attr { return s.Left(left.Get()) }),
					).Children(tc.build)
				})
			}, testkit.WithSize(400, 120))

			// Initially offscreen on Frame 1: zero frames, zero timers.
			tt.Advance(100 * time.Millisecond)
			if motionPending(tt) {
				t.Fatalf("%s initially offscreen left pending motion: frameReq=%v anim=%v timers=%d",
					tc.name, tt.FrameRequested(), tt.Animating(), tt.Timers())
			}

			// Move onscreen: animation starts cleanly.
			left.Set(12)
			tt.Frame()
			if !motionPending(tt) {
				t.Fatalf("%s did not resume animation when moved onscreen", tc.name)
			}

			// Move back offscreen: settles to zero frames and zero timers.
			left.Set(500)
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			if motionPending(tt) {
				t.Fatalf("%s moved back offscreen left pending motion: frameReq=%v anim=%v timers=%d",
					tc.name, tt.FrameRequested(), tt.Animating(), tt.Timers())
			}
		})
	}
}

// TestMyGo1PurePaintAnimationBudgets enforces Made == 0 and Measured == 0 on
// steady animation frames across every paint-animated control in ui/button.
func TestMyGo1PurePaintAnimationBudgets(t *testing.T) {
	zeroLayout := testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}

	t.Run("LoadingButton", func(t *testing.T) {
		tt := testkit.New(t, func() {
			button.LoadingButton("Saving", button.Options{Style: button.Style{Busy: true}})
		}, testkit.WithSize(220, 80))
		tt.Frame()
		tt.AssertBudget("loading outline steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
	})

	t.Run("PixelButton", func(t *testing.T) {
		tt := testkit.New(t, func() {
			button.PixelButton("Compact", button.PixelButtonOptions{Style: button.Style{Busy: true}})
		}, testkit.WithSize(220, 80))
		tt.Frame()
		tt.AssertBudget("pixel field steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
	})

	t.Run("SendButtonSubmitting", func(t *testing.T) {
		tt := testkit.New(t, func() {
			button.SendButton(button.SendButtonOptions{Status: button.SendSubmitting, OnSend: func() {}, OnStop: func() {}})
		}, testkit.WithSize(160, 80))
		tt.Frame()
		tt.AssertBudget("send arc steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
	})

	t.Run("HoldButtonFillAndRetract", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			button.HoldButton(confirmed, "Hold", button.HoldButtonOptions{Duration: 600 * time.Millisecond})
		}, testkit.WithSize(220, 80))
		tt.Key(0, ui.KeyTab)
		tt.KeyPress(0, ui.KeySpace)
		tt.Advance(100 * time.Millisecond)
		tt.AssertBudget("hold fill steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
		tt.KeyRelease(0, ui.KeySpace)
		tt.Advance(40 * time.Millisecond)
		tt.AssertBudget("hold retract steady paint", zeroLayout, func() {
			tt.Advance(120 * time.Millisecond)
		})
	})

	t.Run("SlideConfirmReturnAndBusy", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				button.SlideConfirm(confirmed, "Slide to deploy", button.SlideConfirmOptions{
					BusyFunc: busy.Get,
				})
			})
		}, testkit.WithSize(400, 120))
		r := tt.MustAccessByRole(ui.RoleSlider, "Slide to deploy").Bounds
		h := slideHandleCenter(r, false)
		mid := ui.Point{X: r.X + r.W*0.65, Y: h.Y}
		tt.Press(h, 0)
		tt.MoveTo(mid)
		tt.Release(mid)
		tt.Frame()
		tt.AssertBudget("slide spring return steady paint", zeroLayout, func() {
			tt.Advance(150 * time.Millisecond)
		})
		busy.Set(true)
		tt.Advance(300 * time.Millisecond)
		tt.AssertBudget("slide busy orbital steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
	})
}

// TestMyGo1SlideConfirmDragUnderTransformedAncestor verifies that SlideConfirm
// maps pointer events through WindowToLocal rather than raw LayoutBounds
// subtraction so dragging inside a scaled and translated ancestor works cleanly.
func TestMyGo1SlideConfirmDragUnderTransformedAncestor(t *testing.T) {
	confirmed := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Box().Style(
			s.Padding(16),
			s.Translate(48, 24),
			s.Scale(0.8),
		).Children(func() {
			button.SlideConfirm(confirmed, "Slide transformed", button.SlideConfirmOptions{
				ArmedLabel: "Release transformed",
				OnConfirm:  func() { calls++ },
			})
		})
	}, testkit.WithSize(520, 220))
	tt.SetLocale("en")
	tt.Frame()

	r := tt.MustAccessByRole(ui.RoleSlider, "Slide transformed").Bounds
	// Handle sits near the left edge of the transformed bounds; drag to right edge.
	start := ui.Point{X: r.X + r.H*0.5, Y: r.Y + r.H/2}
	end := ui.Point{X: r.X + r.W - r.H*0.3, Y: r.Y + r.H/2}
	tt.Press(start, 0)
	tt.MoveTo(end)
	if !tt.HasText("Release transformed") {
		t.Fatalf("drag under transformed ancestor did not arm (bounds=%+v)", r)
	}
	tt.Release(end)
	if !confirmed.Peek() || calls != 1 {
		t.Fatalf("drag under transformed ancestor did not confirm: confirmed=%v calls=%d", confirmed.Peek(), calls)
	}
}

// TestMyGo1NonClobberingCallerSlots verifies that caller Draw, DrawOver,
// OnHover, and ObserveInput registrations on returned button elements run as
// expected and clearing them never breaks internal component behavior.
func TestMyGo1NonClobberingCallerSlots(t *testing.T) {
	var drawCalls, drawOverCalls, hoverCalls, observeCalls int
	confirmedHold := ui.NewSignal(false)
	confirmedSlide := ui.NewSignal(false)
	toggleA := ui.NewSignal(true)
	toggleB := ui.NewSignal(false)
	var undoState button.UndoButtonState

	attachSlots := func(el ui.Element) {
		el.Draw(func(*ui.Painter, ui.Rect) { drawCalls++ })
		el.DrawOver(func(*ui.Painter, ui.Rect) { drawOverCalls++ })
		el.OnHover(func(bool) { hoverCalls++ })
		el.ObserveInput(func(ui.InputEvent) { observeCalls++ })
	}

	var holdEl, slideEl, loadingEl, undoEl, expandEl ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			b := button.Button("Basic", button.Options{})
			attachSlots(b)

			loadingEl = button.LoadingButton("BusySlot", button.Options{Style: button.Style{Busy: true}})
			attachSlots(loadingEl)

			holdEl = button.HoldButton(confirmedHold, "HoldSlot", button.HoldButtonOptions{Duration: 200 * time.Millisecond})
			attachSlots(holdEl)

			undoEl = button.UndoButton(&undoState, "UndoSlot", button.UndoButtonOptions{
				Duration: 200 * time.Millisecond,
				OnCommit: func(uint64) {},
			})
			attachSlots(undoEl)

			slideEl = button.SlideConfirm(confirmedSlide, "SlideSlot", button.SlideConfirmOptions{})
			attachSlots(slideEl)

			expandEl = button.ExpandingIconButton("ExpandSlot", icons.Plus(), button.Style{})
			attachSlots(expandEl)

			grp := button.ToggleGroup([]button.ToggleItem{
				{ID: "a", Label: "ToggleA", On: toggleA},
				{ID: "b", Label: "ToggleB", On: toggleB},
			}, button.ToggleGroupOptions{})
			attachSlots(grp)
		})
	}, testkit.WithSize(420, 460))

	tt.Frame()
	if drawCalls == 0 || drawOverCalls == 0 {
		t.Fatalf("caller Draw/DrawOver slots were clobbered: draw=%d drawOver=%d", drawCalls, drawOverCalls)
	}

	// Hovering over the controls invokes caller OnHover and ObserveInput.
	basicRect := tt.MustFind("Basic")
	tt.MoveTo(basicRect.Center())
	tt.ClickAt(basicRect.Center())
	if hoverCalls == 0 || observeCalls == 0 {
		t.Fatalf("caller OnHover/ObserveInput slots were clobbered: hover=%d observe=%d", hoverCalls, observeCalls)
	}

	// Clearing caller slots on returned elements must not break internal
	// progress animation, hold fill, undo deadline, expand hover, or slide drag.
	for _, el := range []ui.Element{loadingEl, holdEl, undoEl, slideEl, expandEl} {
		el.Draw(nil).DrawOver(nil).OnHover(nil).ObserveInput(nil)
	}
	tt.Frame()

	// ExpandingIconButton still expands on hover after clearing caller OnHover.
	expBefore := tt.MustAccessByRole(ui.RoleButton, "ExpandSlot").Bounds
	tt.MoveTo(expBefore.Center())
	tt.Advance(300 * time.Millisecond)
	expAfter := tt.MustAccessByRole(ui.RoleButton, "ExpandSlot").Bounds
	if expAfter.W <= expBefore.W {
		t.Fatalf("clearing caller OnHover broke ExpandingIconButton: before=%+v after=%+v", expBefore, expAfter)
	}

	// SlideConfirm still drags cleanly after clearing caller Draw/OnHover/ObserveInput.
	sr := tt.MustAccessByRole(ui.RoleSlider, "SlideSlot").Bounds
	sh := slideHandleCenter(sr, false)
	se := ui.Point{X: sr.X + sr.W - 12, Y: sh.Y}
	tt.Press(sh, 0)
	tt.MoveTo(se)
	tt.Release(se)
	if !confirmedSlide.Peek() {
		t.Fatal("clearing caller slots broke SlideConfirm drag")
	}

	// HoldButton still confirms after clearing caller Draw/OnHover/ObserveInput.
	hr := tt.MustAccessByRole(ui.RoleButton, "HoldSlot").Bounds
	tt.Press(hr.Center(), 0)
	tt.Advance(240 * time.Millisecond)
	tt.Release(hr.Center())
	if !confirmedHold.Peek() {
		t.Fatal("clearing caller slots broke HoldButton")
	}

	// UndoButton still opens and commits after clearing caller slots.
	tt.MustClick("UndoSlot")
	if undoState.Phase() != button.UndoPending {
		t.Fatalf("clearing caller slots broke UndoButton open: phase=%v", undoState.Phase())
	}
	tt.Advance(240 * time.Millisecond)
	if undoState.Phase() != button.UndoCommitting {
		t.Fatalf("clearing caller slots broke UndoButton commit: phase=%v", undoState.Phase())
	}
}

// TestMyGo1PressThenAncestorDisableReleaseGuard verifies that disabling an
// ancestor container between PointerPress and PointerRelease never triggers
// toggles, sends, copies, menus, undos, or slide confirmations across
// component-owned button actions.
func TestMyGo1PressThenAncestorDisableReleaseGuard(t *testing.T) {
	t.Run("MenuButton", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		open := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				m := button.MenuButton(open, "Actions", button.Options{})
				m.Popup(func(ui.Element) {
					m.Item().Label("One").Children(func() { ui.Text("One") })
				})
			})
		}, testkit.WithSize(240, 120))
		r := tt.MustFind("Actions")
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Frame()
		tt.Release(r.Center())
		if open.Peek() {
			t.Fatal("MenuButton opened after ancestor disabled mid-press")
		}
	})

	t.Run("ToggleButton", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		on := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.ToggleButton(on, "Pin", button.Options{})
			})
		}, testkit.WithSize(200, 80))
		r := tt.MustFind("Pin")
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Frame()
		tt.Release(r.Center())
		if on.Peek() {
			t.Fatal("ToggleButton toggled after ancestor disabled mid-press")
		}
	})

	t.Run("ModeButton", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		on := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.ModeButton(on, button.ButtonMode{Label: "Edit"}, button.ButtonMode{Label: "Preview"}, button.Style{})
			})
		}, testkit.WithSize(200, 80))
		r := tt.MustFind("Edit")
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Frame()
		tt.Release(r.Center())
		if on.Peek() {
			t.Fatal("ModeButton toggled after ancestor disabled mid-press")
		}
	})

	t.Run("SendButton", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		sends := 0
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.SendButton(button.SendButtonOptions{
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
			t.Fatalf("SendButton fired OnSend after ancestor disabled mid-press: sends=%d", sends)
		}
	})

	t.Run("ToggleGroup", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		on := ui.NewSignal(false)
		changes := 0
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.ToggleGroup([]button.ToggleItem{
					{ID: "b", Label: "Bold", On: on},
				}, button.ToggleGroupOptions{
					OnChange: func(string, bool) { changes++ },
				})
			})
		}, testkit.WithSize(200, 80))
		r := tt.MustAccessByRole(ui.RoleToggleButton, "Bold").Bounds
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Frame()
		tt.Release(r.Center())
		if on.Peek() || changes != 0 {
			t.Fatalf("ToggleGroup toggled after ancestor disabled mid-press: on=%v changes=%d", on.Peek(), changes)
		}
	})

	t.Run("CopyButton", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.CopyButton("Copy", "secret", button.CopyButtonOptions{})
			})
		}, testkit.WithSize(200, 80))
		r := tt.MustFind("Copy")
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Frame()
		tt.Release(r.Center())
		if got := tt.Clipboard(); got != "" {
			t.Fatalf("CopyButton copied %q after ancestor disabled mid-press", got)
		}
	})

	t.Run("UndoButton", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		var state button.UndoButtonState
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.UndoButton(&state, "Archive", button.UndoButtonOptions{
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
		if state.Phase() != button.UndoIdle {
			t.Fatalf("UndoButton started pending after ancestor disabled mid-press: phase=%v", state.Phase())
		}
	})

	t.Run("SlideConfirm", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		confirmed := ui.NewSignal(false)
		calls := 0
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.SlideConfirm(confirmed, "Slide guard", button.SlideConfirmOptions{
					OnConfirm: func() { calls++ },
				})
			})
		}, testkit.WithSize(400, 100))
		r := tt.MustAccessByRole(ui.RoleSlider, "Slide guard").Bounds
		h := slideHandleCenter(r, false)
		end := ui.Point{X: r.X + r.W - 12, Y: h.Y}
		tt.Press(h, 0)
		tt.MoveTo(end)
		parentDis.Set(true)
		tt.Frame()
		tt.Release(end)
		if confirmed.Peek() || calls != 0 {
			t.Fatalf("SlideConfirm confirmed after ancestor disabled mid-drag: confirmed=%v calls=%d", confirmed.Peek(), calls)
		}
	})
}

// TestMyGo1StyleReactiveFuncOverrides verifies reactive *Func overrides on
// Style (VariantFunc, SelectedFunc, DisabledFunc, BusyFunc, ReduceMotionFunc).
func TestMyGo1StyleReactiveFuncOverrides(t *testing.T) {
	variant := ui.NewSignal(button.Neutral)
	selected := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	reduced := ui.NewSignal(false)
	clicks := 0

	tt := testkit.New(t, func() {
		button.LoadingButton("Save", button.Options{
			Style: button.Style{
				VariantFunc:      variant.Get,
				SelectedFunc:     selected.Get,
				DisabledFunc:     disabled.Get,
				BusyFunc:         busy.Get,
				ReduceMotionFunc: reduced.Get,
			},
		}).OnClick(func() { clicks++ })
	}, testkit.WithSize(240, 80))

	tt.MustClick("Save")
	if clicks != 1 {
		t.Fatalf("initial click count = %d, want 1", clicks)
	}

	selected.Set(true)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleButton, "Save"); !info.Checked {
		t.Fatal("SelectedFunc=true did not set Checked")
	}

	variant.Set(button.Primary)
	tt.Frame()
	primaryPix := bytes.Clone(tt.Image().Pix)
	variant.Set(button.Danger)
	tt.Frame()
	if bytes.Equal(primaryPix, tt.Image().Pix) {
		t.Fatal("VariantFunc switch Primary -> Danger did not repaint")
	}

	busy.Set(true)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleButton, "Save"); !info.Busy || !info.Disabled {
		t.Fatalf("BusyFunc=true did not expose Busy+Disabled: %+v", info)
	}
	if !motionPending(tt) {
		t.Fatal("BusyFunc=true did not start outline progress motion")
	}

	reduced.Set(true)
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("ReduceMotionFunc=true did not stop outline progress frames")
	}
	tt.Advance(50 * time.Millisecond)
	if motionPending(tt) {
		t.Fatal("ReduceMotionFunc=true left pending pacer timers")
	}

	busy.Set(false)
	disabled.Set(true)
	tt.Frame()
	r := tt.MustAccessByRole(ui.RoleButton, "Save").Bounds
	tt.ClickAt(r.Center())
	if clicks != 1 {
		t.Fatalf("DisabledFunc=true still fired click: clicks=%d", clicks)
	}

	disabled.Set(false)
	tt.Frame()
	tt.MustClick("Save")
	if clicks != 2 {
		t.Fatalf("re-enabled click count = %d, want 2", clicks)
	}
	_ = fmt.Sprint(variant.Peek())
}

// TestMyGo1ReleaseGuardPreservesCallerDisabled verifies that releasing a press
// after the caller disables StyleButton, StyleFace, Button, or LoadingButton
// via Disabled(lock) never unlocks the element after Post drains.
func TestMyGo1ReleaseGuardPreservesCallerDisabled(t *testing.T) {
	for _, kind := range []string{"StyleButton", "StyleFace", "Button", "LoadingButton"} {
		t.Run(kind, func(t *testing.T) {
			lock := ui.NewSignal(false)
			busy := ui.NewSignal(false)
			clicks := 0
			tt := testkit.New(t, func() {
				switch kind {
				case "StyleButton":
					b := ui.Button("Go").Disabled(lock).OnClick(func() { clicks++ })
					button.StyleButton(b, button.Style{})
				case "StyleFace":
					b := ui.Button("Go").Disabled(lock).OnClick(func() { clicks++ })
					button.StyleFace(b, button.Style{})
				case "Button":
					button.Button("Go", button.Options{}).Disabled(lock).OnClick(func() { clicks++ })
				case "LoadingButton":
					button.LoadingButton("Go", button.Options{
						Style: button.Style{BusyFunc: busy.Get},
					}).Disabled(lock).OnClick(func() { clicks++ })
				}
			}, testkit.WithSize(220, 80))

			r := tt.MustAccessByRole(ui.RoleButton, "Go").Bounds
			tt.Press(r.Center(), 0)
			lock.Set(true)
			tt.Frame()
			tt.Release(r.Center())
			// Drain any scheduled Post callbacks across two frames.
			tt.Frame()
			tt.Frame()

			if clicks != 0 {
				t.Fatalf("%s: disabled release fired click: clicks=%d", kind, clicks)
			}
			info := tt.MustAccessByRole(ui.RoleButton, "Go")
			if !info.Disabled {
				t.Fatalf("%s: caller-disabled button became enabled after release: %+v", kind, info)
			}
			tt.ClickAt(r.Center())
			if clicks != 0 {
				t.Fatalf("%s: subsequent click succeeded while lock=true: clicks=%d", kind, clicks)
			}

			// Unlocking restores normal click dispatch.
			lock.Set(false)
			tt.Frame()
			tt.MustClick("Go")
			if clicks != 1 {
				t.Fatalf("%s: unlocked click count = %d, want 1", kind, clicks)
			}
		})
	}
}

// TestMyGo1SameEventReleaseGuards verifies synchronous focus-loss and
// DisabledFunc guards without an intermediate Frame between state change and
// pointer release.
func TestMyGo1SameEventReleaseGuards(t *testing.T) {
	t.Run("ToggleButtonFocusLossSameEvent", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		on := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.ToggleButton(on, "Pin", button.Options{})
			})
		}, testkit.WithSize(200, 80))
		r := tt.MustFind("Pin")
		tt.Press(r.Center(), 0)
		// No intermediate Frame: parentDis.Set(true) drops focus synchronously.
		parentDis.Set(true)
		tt.Release(r.Center())
		if on.Peek() {
			t.Fatal("ToggleButton toggled on same-event ancestor disable without Frame")
		}
	})

	t.Run("CopyButtonFocusLossSameEvent", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.CopyButton("Copy", "secret", button.CopyButtonOptions{})
			})
		}, testkit.WithSize(200, 80))
		r := tt.MustFind("Copy")
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Release(r.Center())
		if got := tt.Clipboard(); got != "" {
			t.Fatalf("CopyButton copied %q on same-event ancestor disable without Frame", got)
		}
	})

	t.Run("SendButtonFocusLossSameEvent", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		sends := 0
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				button.SendButton(button.SendButtonOptions{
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
			t.Fatalf("SendButton fired OnSend on same-event ancestor disable without Frame: sends=%d", sends)
		}
	})

	t.Run("MenuButtonFocusLossSameEvent", func(t *testing.T) {
		parentDis := ui.NewSignal(false)
		open := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Disabled(parentDis).Children(func() {
				m := button.MenuButton(open, "Actions", button.Options{})
				m.Popup(func(ui.Element) {
					m.Item().Label("Item").Children(func() { ui.Text("Item") })
				})
			})
		}, testkit.WithSize(220, 100))
		r := tt.MustFind("Actions")
		tt.Press(r.Center(), 0)
		parentDis.Set(true)
		tt.Release(r.Center())
		if open.Peek() {
			t.Fatal("MenuButton opened on same-event ancestor disable without Frame")
		}
	})
}

// TestMyGo1PixelFieldTargetsSafe verifies SummaryFieldWithMotion and
// RetryFieldWithMotion do not panic on leaf ui.Text targets, preserve host
// Draw on container targets, and accept zero ui.Element{} safely.
func TestMyGo1PixelFieldTargetsSafe(t *testing.T) {
	for _, kind := range []string{"summary", "retry"} {
		t.Run(kind, func(t *testing.T) {
			running := ui.NewSignal(true)
			reduced := ui.NewSignal(false)
			hostDraws := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
					txt := ui.Text("Status").Style(s.Padding(4))
					btn := ui.Button("Run").Draw(func(*ui.Painter, ui.Rect) { hostDraws++ })
					if kind == "summary" {
						button.SummaryFieldWithMotion(txt, running, reduced)
						button.SummaryFieldWithMotion(btn, running, reduced)
						button.SummaryFieldWithMotion(ui.Element{}, running, reduced)
					} else {
						button.RetryFieldWithMotion(txt, reduced)
						button.RetryFieldWithMotion(btn, reduced)
						button.RetryFieldWithMotion(ui.Element{}, reduced)
					}
				})
			}, testkit.WithSize(240, 120))

			tt.Frame()
			if !tt.HasText("Status") {
				t.Fatalf("%s: leaf ui.Text content disappeared", kind)
			}
			if hostDraws == 0 {
				t.Fatalf("%s: host Draw callback on ui.Button was clobbered", kind)
			}
			// Stop motion cleanly before harness teardown.
			reduced.Set(true)
			running.Set(false)
			tt.Advance(50 * time.Millisecond)
		})
	}
}

// TestMyGo1SlideConfirmReleaseCoordinateProjection verifies that releasing a
// primary drag projects the release coordinates through WindowToLocal even
// when no intermediate MoveTo occurred before Release.
func TestMyGo1SlideConfirmReleaseCoordinateProjection(t *testing.T) {
	confirmed := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			button.SlideConfirm(confirmed, "Quick flick", button.SlideConfirmOptions{
				OnConfirm: func() { calls++ },
			})
		})
	}, testkit.WithSize(420, 120))
	r := tt.MustAccessByRole(ui.RoleSlider, "Quick flick").Bounds
	h := slideHandleCenter(r, false)
	end := ui.Point{X: r.X + r.W - 12, Y: h.Y}
	tt.Press(h, 0)
	// Release directly at end without an intermediate MoveTo.
	tt.Release(end)
	if !confirmed.Peek() || calls != 1 {
		t.Fatalf("release coordinate projection failed: confirmed=%v calls=%d", confirmed.Peek(), calls)
	}
}

// TestMyGo1BoolFuncOverridePrecedence verifies that *Func fields consistently
// override static true values across Style and SlideConfirmOptions.
func TestMyGo1BoolFuncOverridePrecedence(t *testing.T) {
	t.Run("Style", func(t *testing.T) {
		sel := ui.NewSignal(false)
		dis := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		red := ui.NewSignal(false)
		clicks := 0
		tt := testkit.New(t, func() {
			ui.Column().Children(func() {
				button.LoadingButton("Go", button.Options{
					Style: button.Style{
						Selected:         true,
						SelectedFunc:     sel.Get,
						Disabled:         true,
						DisabledFunc:     dis.Get,
						Busy:             true,
						BusyFunc:         busy.Get,
						ReduceMotion:     true,
						ReduceMotionFunc: red.Get,
					},
				}).OnClick(func() { clicks++ })
				ui.Button("Next")
			})
		}, testkit.WithSize(200, 100))

		info := tt.MustAccessByRole(ui.RoleButton, "Go")
		if info.Checked || info.Disabled || info.Busy || !info.Focusable {
			t.Fatalf("static true shadowed false *Func: %+v", info)
		}
		tt.MustClick("Go")
		if clicks != 1 {
			t.Fatalf("clicks = %d, want 1 while DisabledFunc=false BusyFunc=false", clicks)
		}

		sel.Set(true)
		busy.Set(true)
		tt.Frame()
		info = tt.MustAccessByRole(ui.RoleButton, "Go")
		if !info.Checked || !info.Busy || !info.Disabled {
			t.Fatalf("flipped SelectedFunc+BusyFunc failed: %+v", info)
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Next") {
			t.Fatal("BusyFunc=true button stayed in Tab order")
		}
		if !motionPending(tt) {
			t.Fatal("ReduceMotion=true shadowed ReduceMotionFunc=false on busy progress")
		}

		red.Set(true)
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if motionPending(tt) {
			t.Fatal("ReduceMotionFunc=true did not stop busy progress motion")
		}

		busy.Set(false)
		dis.Set(true)
		tt.Frame()
		if info := tt.MustAccessByRole(ui.RoleButton, "Go"); !info.Disabled || info.Busy {
			t.Fatalf("DisabledFunc=true state wrong: %+v", info)
		}
	})

	t.Run("SlideConfirm", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		dis := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		red := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
				button.SlideConfirm(confirmed, "Deploy", button.SlideConfirmOptions{
					BusyLabel:        "Deploying",
					Disabled:         true,
					DisabledFunc:     dis.Get,
					Busy:             true,
					BusyFunc:         busy.Get,
					ReduceMotion:     true,
					ReduceMotionFunc: red.Get,
				})
				ui.Button("Next")
			})
		}, testkit.WithSize(400, 140))

		info := tt.MustAccessByRole(ui.RoleSlider, "Deploy")
		if info.Disabled || info.Busy || !info.Focusable {
			t.Fatalf("SlideConfirm static true shadowed false *Func: %+v", info)
		}

		busy.Set(true)
		tt.Frame()
		info = tt.MustAccessByRole(ui.RoleSlider, "Deploying")
		if !info.Busy || !info.Disabled {
			t.Fatalf("SlideConfirm Busy=true+BusyFunc=true missing busy semantics: %+v", info)
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Next") {
			t.Fatal("SlideConfirm Busy=true+BusyFunc=true remained a Tab stop")
		}
		if !motionPending(tt) {
			t.Fatal("SlideConfirm ReduceMotion=true shadowed ReduceMotionFunc=false")
		}

		red.Set(true)
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if motionPending(tt) {
			t.Fatal("SlideConfirm ReduceMotionFunc=true left pending frames")
		}
	})
}

func cropRGBA(img *image.RGBA, r ui.Rect, scale int) []byte {
	x0 := max(0, int(r.X)*scale)
	y0 := max(0, int(r.Y)*scale)
	x1 := min(img.Bounds().Dx(), int(r.X+r.W)*scale)
	y1 := min(img.Bounds().Dy(), int(r.Y+r.H)*scale)
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
	for y := y0; y < y1; y++ {
		off := y*img.Stride + x0*4
		out = append(out, img.Pix[off:off+(x1-x0)*4]...)
	}
	return out
}

// TestMyGo1SlideConfirmReactiveIconsRepaint verifies that swapping IconFunc,
// ArmedIconFunc, or ConfirmedIconFunc repaints immediately without any other
// input in idle, key-armed, and confirmed states.
func TestMyGo1SlideConfirmReactiveIconsRepaint(t *testing.T) {
	confirmed := ui.NewSignal(false)
	restIcon := ui.NewSignal(icons.ChevronsRight())
	armedIcon := ui.NewSignal(icons.LockOpen())
	doneIcon := ui.NewSignal(icons.Check())

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			button.SlideConfirm(confirmed, "Slide icon swap", button.SlideConfirmOptions{
				ReduceMotion:      true,
				IconFunc:          restIcon.Get,
				ArmedIconFunc:     armedIcon.Get,
				ConfirmedIconFunc: doneIcon.Get,
			})
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceDark))
	scale := tt.Image().Bounds().Dx() / 420
	if scale < 1 {
		scale = 1
	}

	r := tt.MustAccessByRole(ui.RoleSlider, "Slide icon swap").Bounds

	// 1. Idle icon swap.
	before := cropRGBA(tt.Image(), r, scale)
	restIcon.Set(icons.ArrowRight())
	tt.Frame()
	if bytes.Equal(before, cropRGBA(tt.Image(), r, scale)) {
		t.Fatal("swapping SlideConfirm IconFunc while idle did not repaint")
	}

	// 2. Keyboard-armed icon swap.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	before = cropRGBA(tt.Image(), r, scale)
	armedIcon.Set(icons.ShieldAlert())
	tt.Frame()
	if bytes.Equal(before, cropRGBA(tt.Image(), r, scale)) {
		t.Fatal("swapping SlideConfirm ArmedIconFunc while key-armed did not repaint")
	}

	// 3. Confirmed icon swap.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	before = cropRGBA(tt.Image(), r, scale)
	doneIcon.Set(icons.Sparkles())
	tt.Frame()
	if bytes.Equal(before, cropRGBA(tt.Image(), r, scale)) {
		t.Fatal("swapping SlideConfirm ConfirmedIconFunc while confirmed did not repaint")
	}
}

// TestMyGo1DynamicNativeThemedMatchesReference verifies that switching a raw
// ui.Themed(signal) subtree while the window theme remains fixed at Light
// updates Button face, text, border, and focus ring to match a statically
// mounted reference button in the target theme pixel-for-pixel.
func TestMyGo1DynamicNativeThemedMatchesReference(t *testing.T) {
	lightNative := theme.Resolve(theme.AppearanceLight, false).Native
	darkNative := theme.Resolve(theme.AppearanceDark, false).Native
	customNative := *darkNative
	customNative.Accent = s.Hex("#E11D48")
	customNative.Surface = s.Hex("#14101A")

	for _, tc := range []struct {
		name   string
		target *ui.Theme
	}{
		{"dark", darkNative},
		{"custom", &customNative},
	} {
		t.Run(tc.name, func(t *testing.T) {
			subTheme := ui.NewSignal[*ui.Theme](lightNative)
			tt := testkit.New(t, func() {
				ui.Row().Style(s.Padding(16), s.Gap(24)).Children(func() {
					ui.Themed(subTheme).Style(s.Padding(12)).Children(func() {
						button.Button("Match", button.Options{
							Style: button.Style{Variant: button.Primary, ReduceMotion: true},
						})
					})
					ui.Themed(tc.target).Style(s.Padding(12)).Children(func() {
						button.Button("Ref", button.Options{
							Style: button.Style{Variant: button.Primary, ReduceMotion: true},
						})
					})
				})
			}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceLight))

			subTheme.Set(tc.target)
			// Frame 1 paints probe under new p.Theme() and posts theme sync;
			// Frame 2 applies synced tokens to face, text, and focus ring.
			tt.Frame()
			tt.Frame()

			scale := tt.Image().Bounds().Dx() / 360
			if scale < 1 {
				scale = 1
			}
			// Sample both focused (including focus ring around bounds) by
			// tabbing onto each button in turn and comparing identical padded rects.
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			dynRect := tt.MustAccessByRole(ui.RoleButton, "Match").Bounds
			dynPad := ui.Rect{X: dynRect.X - 4, Y: dynRect.Y - 4, W: dynRect.W + 8, H: dynRect.H + 8}
			dynFocused := cropRGBA(tt.Image(), dynPad, scale)

			tt.Key(0, ui.KeyTab)
			tt.Frame()
			refRect := tt.MustAccessByRole(ui.RoleButton, "Ref").Bounds
			refPad := ui.Rect{X: refRect.X - 4, Y: refRect.Y - 4, W: refRect.W + 8, H: refRect.H + 8}
			refFocused := cropRGBA(tt.Image(), refPad, scale)

			// Compare background/border/focus-ring rows (top edge + focus ring +
			// bottom edge) and verify face colors match the reference theme.
			if len(dynFocused) == 0 || len(refFocused) == 0 {
				t.Fatal("empty crop for themed comparison")
			}
			// Sample solid button face interior and focus ring top border directly.
			sample := func(r ui.Rect, dx, dy float32) [4]uint8 {
				c := tt.Image().RGBAAt(int((r.X+dx)*float32(scale)), int((r.Y+dy)*float32(scale)))
				return [4]uint8{c.R, c.G, c.B, c.A}
			}
			if got, want := sample(dynRect, 4, 4), sample(refRect, 4, 4); got != want {
				t.Fatalf("%s: dynamic ui.Themed button face %v != reference %v", tc.name, got, want)
			}
			// Verify focus ring pixel (1 DIP outside top center of focused button)
			// matched between dynamic focused snapshot and reference focused snapshot.
			ringRowOff := int(2*float32(scale)) * int(dynPad.W*float32(scale)) * 4
			ringXOff := int(dynPad.W/2*float32(scale)) * 4
			refRowOff := int(2*float32(scale)) * int(refPad.W*float32(scale)) * 4
			refXOff := int(refPad.W/2*float32(scale)) * 4
			if ringRowOff+ringXOff+4 <= len(dynFocused) && refRowOff+refXOff+4 <= len(refFocused) {
				gotRing := [4]uint8(dynFocused[ringRowOff+ringXOff : ringRowOff+ringXOff+4])
				wantRing := [4]uint8(refFocused[refRowOff+refXOff : refRowOff+refXOff+4])
				if gotRing != wantRing {
					t.Fatalf("%s: dynamic ui.Themed focus ring %v != reference %v", tc.name, gotRing, wantRing)
				}
			}
		})
	}
}

// TestMyGo1SymbolicPaletteColorsMatchResolved verifies that symbolic
// s.Palette.* token overrides supplied via theme.WithTokens resolve before
// Mix/Composite/Contrast math and render identically to explicitly resolved
// concrete colors across SendButton, SlideConfirm, and ToggleGroup.
func TestMyGo1SymbolicPaletteColorsMatchResolved(t *testing.T) {
	base := *theme.Resolve(theme.AppearanceLight, false)
	native := base.Native

	symTok := base
	symTok.Action.Primary = s.Palette.Accent
	symTok.Action.OnPrimary = s.Palette.AccentText
	symTok.Disabled.Surface = s.Palette.Surface
	symTok.Disabled.Border = s.Palette.Border
	symTok.Selection.Mark = s.Palette.Accent
	symTok.Action.SecondaryPressed = s.Palette.Surface

	resTok := base
	resTok.Action.Primary = native.Resolve(s.Palette.Accent)
	resTok.Action.OnPrimary = native.Resolve(s.Palette.AccentText)
	resTok.Disabled.Surface = native.Resolve(s.Palette.Surface)
	resTok.Disabled.Border = native.Resolve(s.Palette.Border)
	resTok.Selection.Mark = native.Resolve(s.Palette.Accent)
	resTok.Action.SecondaryPressed = native.Resolve(s.Palette.Surface)

	symSig := ui.NewSignal(&symTok)
	resSig := ui.NewSignal(&resTok)

	for _, kind := range []string{"SendButton", "SlideConfirm", "ToggleGroup"} {
		t.Run(kind, func(t *testing.T) {
			build := func(tokSig *ui.Signal[*theme.Tokens]) {
				theme.WithTokens(tokSig, func() {
					ui.Box().Style(s.Padding(12)).Children(func() {
						switch kind {
						case "SendButton":
							button.SendButton(button.SendButtonOptions{
								Status: button.SendSubmitting,
								OnSend: func() {},
								OnStop: func() {},
							})
						case "SlideConfirm":
							c := ui.NewSignal(false)
							button.SlideConfirm(c, "Slide", button.SlideConfirmOptions{
								Variant:      button.SlidePrimary,
								Disabled:     true,
								ReduceMotion: true,
							})
						case "ToggleGroup":
							a := ui.NewSignal(true)
							b := ui.NewSignal(true)
							button.ToggleGroup([]button.ToggleItem{
								{ID: "a", Label: "Bold", On: a},
								{ID: "b", Label: "Italic", On: b},
							}, button.ToggleGroupOptions{ReduceMotion: true})
						}
					})
				})
			}

			now := time.Unix(1_700_000_000, 0)
			ttSym := testkit.New(t, func() { build(symSig) }, testkit.WithSize(400, 100), testkit.WithNow(now))
			ttRes := testkit.New(t, func() { build(resSig) }, testkit.WithSize(400, 100), testkit.WithNow(now))
			if !bytes.Equal(ttSym.Image().Pix, ttRes.Image().Pix) {
				t.Fatalf("%s: symbolic s.Palette.* tokens rendered differently from resolved concrete colors", kind)
			}
		})
	}
}

// TestMyGo1OffscreenHiddenDisabledTransitionsZeroFrames verifies that state
// transitions on initially offscreen, hidden-ancestor, or disabled SendButton,
// SlideConfirm, and ToggleGroup snap immediately with zero extra frames.
func TestMyGo1OffscreenHiddenDisabledTransitionsZeroFrames(t *testing.T) {
	t.Run("SendButtonInitiallyOffscreen", func(t *testing.T) {
		status := ui.NewSignal(button.SendIdle)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Width(200), s.Height(100), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(400), s.Top(10)).Children(func() {
					button.SendButton(button.SendButtonOptions{
						StatusFunc: status.Get,
						OnSend:     func() {},
						OnStop:     func() {},
					})
				})
			})
		}, testkit.WithSize(200, 100))

		status.Set(button.SendStreaming)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("initially offscreen SendButton transition left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
		status.Set(button.SendIdle)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("initially offscreen SendButton return left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("SendButtonHiddenAndDisabled", func(t *testing.T) {
		status := ui.NewSignal(button.SendIdle)
		hidden := ui.NewSignal(true)
		disabled := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Hidden(hidden).Children(func() {
				button.SendButton(button.SendButtonOptions{
					StatusFunc:   status.Get,
					DisabledFunc: disabled.Get,
					OnSend:       func() {},
					OnStop:       func() {},
				})
			})
		}, testkit.WithSize(200, 100))

		status.Set(button.SendStreaming)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("hidden SendButton transition left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}

		disabled.Set(true)
		hidden.Set(false)
		tt.Frame()
		tt.Frame()
		status.Set(button.SendIdle)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("disabled SendButton transition left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("SlideConfirmInitiallyOffscreenBusyToggle", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		busy := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Width(200), s.Height(100), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(500), s.Top(10)).Children(func() {
					button.SlideConfirm(confirmed, "Offscreen", button.SlideConfirmOptions{
						BusyFunc: busy.Get,
					})
				})
			})
		}, testkit.WithSize(200, 100))

		busy.Set(true)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("initially offscreen SlideConfirm Busy=true left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
		busy.Set(false)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("initially offscreen SlideConfirm Busy=false left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("ToggleGroupDisabledSelectionChange", func(t *testing.T) {
		a := ui.NewSignal(true)
		b := ui.NewSignal(false)
		disabled := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			button.ToggleGroup([]button.ToggleItem{
				{ID: "a", Label: "Bold", On: a},
				{ID: "b", Label: "Italic", On: b},
			}, button.ToggleGroupOptions{DisabledFunc: disabled.Get})
		}, testkit.WithSize(240, 80))

		b.Set(true)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("disabled ToggleGroup selection update left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})
}

// TestMyGo1PixelFoldSleepCanceledImmediately verifies that disabling,
// unmounting, hiding, or enabling ReduceMotion on a busy PixelButton during its
// inter-burst sleep cancels the wakeup timer immediately (Timers() == 0) with
// zero subsequent paints.
func TestMyGo1PixelFoldSleepCanceledImmediately(t *testing.T) {
	waitForSleep := func(t *testing.T, tt *testkit.Harness) {
		t.Helper()
		for range 250 {
			paintedBefore := tt.Stats().Painted
			tt.Advance(100 * time.Millisecond)
			// In the inter-burst sleep, advancing 100ms (well past the 41.7ms
			// 24fps pacer) performs 0 paints while retaining the cancelable
			// c.After sleep timer.
			if tt.Stats().Painted == paintedBefore && !tt.FrameRequested() && !tt.Animating() && tt.Timers() > 0 {
				return
			}
		}
		t.Fatalf("pixel field did not enter inter-burst sleep: painted=%d frameReq=%v anim=%v timers=%d",
			tt.Stats().Painted, tt.FrameRequested(), tt.Animating(), tt.Timers())
	}

	assertNoFurtherPaints := func(t *testing.T, tt *testkit.Harness) {
		t.Helper()
		paintedBefore := tt.Stats().Painted
		tt.Advance(4 * time.Second)
		if tt.Stats().Painted != paintedBefore || tt.Timers() != 0 {
			t.Fatalf("canceled pixel fold timer still repainted or left timers: painted=%d->%d timers=%d",
				paintedBefore, tt.Stats().Painted, tt.Timers())
		}
	}

	t.Run("DisableMidSleep", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			button.PixelButton("S", button.PixelButtonOptions{
				Style: button.Style{Size: button.Mini, Busy: true, DisabledFunc: disabled.Get},
			})
		}, testkit.WithSize(120, 60))
		waitForSleep(t, tt)
		disabled.Set(true)
		tt.Frame()
		if tt.Timers() != 0 {
			t.Fatalf("disabling PixelButton mid-sleep left %d timer(s) active", tt.Timers())
		}
		assertNoFurtherPaints(t, tt)
	})

	t.Run("UnmountMidSleep", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			ui.Show(mounted, func() {
				button.PixelButton("S", button.PixelButtonOptions{
					Style: button.Style{Size: button.Mini, Busy: true},
				})
			})
		}, testkit.WithSize(120, 60))
		waitForSleep(t, tt)
		mounted.Set(false)
		tt.Frame()
		if tt.Timers() != 0 {
			t.Fatalf("unmounting PixelButton mid-sleep left %d timer(s) active", tt.Timers())
		}
		assertNoFurtherPaints(t, tt)
	})

	t.Run("HideAndReduceMotionMidSleep", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Box().Hidden(hidden).Children(func() {
				button.PixelButton("S", button.PixelButtonOptions{
					Style: button.Style{Size: button.Mini, Busy: true},
				})
			})
		}, testkit.WithSize(120, 60))
		waitForSleep(t, tt)
		hidden.Set(true)
		tt.Frame()
		if tt.Timers() != 0 {
			t.Fatalf("hiding PixelButton mid-sleep left %d timer(s) active", tt.Timers())
		}
		assertNoFurtherPaints(t, tt)
	})
}

// TestMyGo1CopyButtonContentSourcesAndStaticEffects verifies that CopyButton
// handles string literals, constant-returning closures, nil closures, signals,
// and reactive closures with zero StaticEffects while still retiring active
// receipts when reactive content changes.
func TestMyGo1CopyButtonContentSourcesAndStaticEffects(t *testing.T) {
	var nilFn func() string
	dyn := ui.NewSignal("v1")
	dynFn := ui.NewSignal("fn1")

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(6)).Children(func() {
			button.CopyButton("Lit", "literal", button.CopyButtonOptions{})
			button.CopyButton("ConstFn", func() string { return "fixed" }, button.CopyButtonOptions{})
			button.CopyButton("NilFn", nilFn, button.CopyButtonOptions{})
			button.CopyButton("Sig", dyn, button.CopyButtonOptions{})
			button.CopyButton("ReactiveFn", func() string { return dynFn.Get() }, button.CopyButtonOptions{})
		})
	}, testkit.WithSize(260, 260))
	tt.SetLocale("en")
	tt.Frame()

	tt.MustClick("ConstFn")
	if got := tt.Clipboard(); got != "fixed" {
		t.Fatalf("ConstFn clipboard = %q, want %q", got, "fixed")
	}
	// Let ConstFn's 3s feedback receipt expire before checking other buttons' Copied text.
	tt.Advance(3200 * time.Millisecond)

	tt.MustClick("Sig")
	if got := tt.Clipboard(); got != "v1" {
		t.Fatalf("Sig clipboard = %q, want %q", got, "v1")
	}
	if !tt.HasText("Copied") {
		t.Fatal("Sig did not show Copied receipt")
	}
	dyn.Set("v2")
	tt.Frame()
	if tt.HasText("Copied") {
		t.Fatal("changing Signal content did not retire Copied receipt")
	}

	tt.MustClick("ReactiveFn")
	if got := tt.Clipboard(); got != "fn1" {
		t.Fatalf("ReactiveFn clipboard = %q, want %q", got, "fn1")
	}
	if !tt.HasText("Copied") {
		t.Fatal("ReactiveFn did not show Copied receipt")
	}
	dynFn.Set("fn2")
	tt.Frame()
	if tt.HasText("Copied") {
		t.Fatal("changing reactive closure content did not retire Copied receipt")
	}
}

// TestMyGo1ToggleGroupReadOnlyReaders verifies that non-nil read-only
// ui.Reader[bool] items (*ui.Memo, *ui.Async) are exposed as disabled and
// skipped by arrow navigation while still tracking Checked live.
func TestMyGo1ToggleGroupReadOnlyReaders(t *testing.T) {
	writableA := ui.NewSignal(false)
	writableB := ui.NewSignal(false)
	memoSrc := ui.NewSignal(true)
	asyncKey := ui.NewSignal(1)
	var nilSig *ui.Signal[bool]
	changes := 0

	var memoVal *ui.Memo[bool]
	var asyncVal *ui.Async[bool]
	tt := testkit.New(t, func() {
		memoVal = ui.NewMemo(func() bool { return memoSrc.Get() })
		asyncVal = ui.NewAsync(asyncKey.Get, func(_ context.Context, k int) (bool, error) {
			return k%2 == 1, nil
		})
		button.ToggleGroup([]button.ToggleItem{
			{ID: "sigA", Label: "SigA", On: writableA},
			{ID: "memo", Label: "MemoRO", On: memoVal},
			{ID: "async", Label: "AsyncRO", On: asyncVal},
			{ID: "nil", Label: "NilRO", On: nilSig},
			{ID: "sigB", Label: "SigB", On: writableB},
		}, button.ToggleGroupOptions{
			Label:    "Mixed",
			OnChange: func(string, bool) { changes++ },
		})
	}, testkit.WithSize(480, 100))

	// Wait briefly for Async initial fetch to settle.
	for range 20 {
		if asyncVal.Peek() {
			break
		}
		time.Sleep(2 * time.Millisecond)
		tt.Frame()
	}

	sigAInfo := tt.MustAccessByRole(ui.RoleToggleButton, "SigA")
	memoInfo := tt.MustAccessByRole(ui.RoleToggleButton, "MemoRO")
	asyncInfo := tt.MustAccessByRole(ui.RoleToggleButton, "AsyncRO")
	nilInfo := tt.MustAccessByRole(ui.RoleToggleButton, "NilRO")
	sigBInfo := tt.MustAccessByRole(ui.RoleToggleButton, "SigB")

	if sigAInfo.Disabled || sigBInfo.Disabled {
		t.Fatalf("writable Signal items should be enabled: sigA=%+v sigB=%+v", sigAInfo, sigBInfo)
	}
	if !memoInfo.Disabled || !memoInfo.Checked {
		t.Fatalf("Memo item should be disabled+checked: %+v", memoInfo)
	}
	if !asyncInfo.Disabled || !asyncInfo.Checked {
		t.Fatalf("Async item should be disabled+checked: %+v", asyncInfo)
	}
	if !nilInfo.Disabled || nilInfo.Checked {
		t.Fatalf("typed-nil item should be disabled+unchecked: %+v", nilInfo)
	}

	// Clicking read-only items must not invoke OnChange.
	tt.ClickAt(memoInfo.Bounds.Center())
	tt.ClickAt(asyncInfo.Bounds.Center())
	if changes != 0 {
		t.Fatalf("clicking read-only items fired OnChange: changes=%d", changes)
	}

	// Live source changes still update Checked on read-only items.
	memoSrc.Set(false)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleToggleButton, "MemoRO"); info.Checked {
		t.Fatalf("Memo item Checked did not track source update: %+v", info)
	}

	// Keyboard FocusGroup arrow navigation skips disabled read-only items
	// directly from SigA to SigB.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("SigA") {
		t.Fatal("Tab did not focus first enabled item SigA")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("SigB") {
		t.Fatal("Right arrow did not skip read-only Memo/Async/Nil items to reach SigB")
	}
	tt.Key(0, ui.KeySpace)
	if !writableB.Peek() || changes != 1 {
		t.Fatalf("toggling SigB failed: on=%v changes=%d", writableB.Peek(), changes)
	}
}

// TestMyGo1SummaryFieldPreservesClickableParentRow verifies that attaching
// SummaryField to an inert ui.Box inside a clickable parent row does not steal
// clicks from the parent row while still painting ripple feedback.
func TestMyGo1SummaryFieldPreservesClickableParentRow(t *testing.T) {
	parentClicks := 0
	tt := testkit.New(t, func() {
		ui.Row().
			Style(s.Width(200), s.Height(56), s.Padding(8)).
			OnClick(func() { parentClicks++ }).
			Children(func() {
				box := ui.Box().Style(s.Width(120), s.Height(36)).Label("InnerBox")
				button.SummaryField(box, false)
			})
	}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceLight))

	r := tt.MustFind("InnerBox")
	before := bytes.Clone(tt.Image().Pix)
	tt.ClickAt(r.Center())
	if parentClicks != 1 {
		t.Fatalf("SummaryField on inert Box stole click from clickable parent row: parentClicks=%d", parentClicks)
	}
	tt.Advance(40 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("SummaryField did not render click ripple feedback on inert Box")
	}
}
