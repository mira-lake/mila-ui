package button_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
			button.LoadingButton(nilStrSig, button.Options{Style: button.Style{Busy: prop.True}})
			button.ExpandingIconButton(nilStrSig, nil, button.Style{})

			// Choice buttons with nil and typed-nil signals.
			button.ToggleButton(nil, nilStrSig, button.Options{})
			button.ToggleButton(nilBoolSig, "TypedNilSigToggle", button.Options{})
			button.ModeButton(nil, [2]button.ButtonMode{{Label: prop.Str("A")}, {Label: prop.Str("B")}}, button.Style{})
			button.ModeButton(nilBoolSig, [2]button.ButtonMode{{Label: prop.Str("A")}, {Label: prop.Str("B")}}, button.Style{})

			// CopyButton with nil/typed-nil label and content.
			button.CopyButton(nilStrSig, nilStrMemo, button.CopyButtonOptions{})
			button.CopyButton(nilStrAsync, nilStrAsync, button.CopyButtonOptions{})
			button.CopyButton("CopyNil", nilStrFn, button.CopyButtonOptions{})

			// SendButton, MenuButton, SplitButton, ToggleGroup with nil/typed-nil inputs.
			button.SendButton(button.SendButtonOptions{})
			button.MenuButton(nil, nilStrSig, button.Options{})
			button.MenuButton(nilBoolSig, "MenuTypedNil", button.Options{})
			button.SplitButton(nil, nilStrSig, button.SplitOptions{})
			button.SplitButton(nilBoolSig, "SplitTypedNil", button.SplitOptions{MenuLabel: prop.Str("More")})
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
	}, testkit.WithSize(420, 640), testkit.WithReduceMotion(true))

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

	customNative := *darkNative
	customNative.Accent = s.Hex("#E11D48")
	customNative.Surface = s.Hex("#14101A")

	subTheme := ui.NewSignal[*ui.Theme](lightNative)
	toggleA := ui.NewSignal(true)
	toggleB := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				button.Button("Action", button.Options{Style: button.Style{Variant: button.Primary}})
				button.LoadingButton("Saving", button.Options{Style: button.Style{Variant: button.Primary, Busy: prop.True}})
				button.SendButton(button.SendButtonOptions{Status: func() button.SendStatus { return button.SendSubmitting }, OnSend: func() {}, OnStop: func() {}})
				button.ToggleGroup([]button.ToggleItem{
					{ID: "a", Label: "Bold", On: toggleA},
					{ID: "b", Label: "Italic", On: toggleB},
				}, button.ToggleGroupOptions{})
			})
		})
	}, testkit.WithSize(400, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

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
				button.LoadingButton("Loading", button.Options{Style: button.Style{Busy: prop.True}})
			},
		},
		{
			name: "SendButtonSubmitting",
			build: func() {
				button.SendButton(button.SendButtonOptions{Status: func() button.SendStatus { return button.SendSubmitting }, OnSend: func() {}, OnStop: func() {}})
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

			tt.Advance(100 * time.Millisecond)
			if motionPending(tt) {
				t.Fatalf("%s initially offscreen left pending motion: frameReq=%v anim=%v timers=%d",
					tc.name, tt.FrameRequested(), tt.Animating(), tt.Timers())
			}

			left.Set(12)
			tt.Frame()
			if !motionPending(tt) {
				t.Fatalf("%s did not resume animation when moved onscreen", tc.name)
			}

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
			button.LoadingButton("Saving", button.Options{Style: button.Style{Busy: prop.True}})
		}, testkit.WithSize(220, 80))
		tt.Frame()
		tt.AssertBudget("loading outline steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
	})

	t.Run("SendButtonSubmitting", func(t *testing.T) {
		tt := testkit.New(t, func() {
			button.SendButton(button.SendButtonOptions{Status: func() button.SendStatus { return button.SendSubmitting }, OnSend: func() {}, OnStop: func() {}})
		}, testkit.WithSize(160, 80))
		tt.Frame()
		tt.AssertBudget("send arc steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
	})
}

// TestMyGo1NonClobberingCallerSlots verifies that caller Draw, DrawOver,
// OnHover, and ObserveInput registrations on returned button elements run as
// expected and clearing them never breaks internal component behavior.
func TestMyGo1NonClobberingCallerSlots(t *testing.T) {
	var drawCalls, drawOverCalls, hoverCalls, observeCalls int
	toggleA := ui.NewSignal(true)
	toggleB := ui.NewSignal(false)

	attachSlots := func(el ui.Element) {
		el.Draw(func(*ui.Painter, ui.Rect) { drawCalls++ })
		el.DrawOver(func(*ui.Painter, ui.Rect) { drawOverCalls++ })
		el.OnHover(func(bool) { hoverCalls++ })
		el.ObserveInput(func(ui.InputEvent) { observeCalls++ })
	}

	var loadingEl, expandEl ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			b := button.Button("Basic", button.Options{})
			attachSlots(b)

			loadingEl = button.LoadingButton("BusySlot", button.Options{Style: button.Style{Busy: prop.True}})
			attachSlots(loadingEl)

			expandEl = button.ExpandingIconButton("ExpandSlot", icons.Plus(), button.Style{})
			attachSlots(expandEl)

			grp := button.ToggleGroup([]button.ToggleItem{
				{ID: "a", Label: "ToggleA", On: toggleA},
				{ID: "b", Label: "ToggleB", On: toggleB},
			}, button.ToggleGroupOptions{})
			attachSlots(grp)
		})
	}, testkit.WithSize(420, 320))

	tt.Frame()
	if drawCalls == 0 || drawOverCalls == 0 {
		t.Fatalf("caller Draw/DrawOver slots were clobbered: draw=%d drawOver=%d", drawCalls, drawOverCalls)
	}

	basicRect := tt.MustFind("Basic")
	tt.MoveTo(basicRect.Center())
	tt.ClickAt(basicRect.Center())
	if hoverCalls == 0 || observeCalls == 0 {
		t.Fatalf("caller OnHover/ObserveInput slots were clobbered: hover=%d observe=%d", hoverCalls, observeCalls)
	}

	for _, el := range []ui.Element{loadingEl, expandEl} {
		el.Draw(nil).DrawOver(nil).OnHover(nil).ObserveInput(nil)
	}
	tt.Frame()

	expBefore := tt.MustAccessByRole(ui.RoleButton, "ExpandSlot").Bounds
	tt.MoveTo(expBefore.Center())
	tt.Advance(300 * time.Millisecond)
	expAfter := tt.MustAccessByRole(ui.RoleButton, "ExpandSlot").Bounds
	if expAfter.W <= expBefore.W {
		t.Fatalf("clearing caller OnHover broke ExpandingIconButton: before=%+v after=%+v", expBefore, expAfter)
	}
}

// TestMyGo1PressThenAncestorDisableReleaseGuard verifies that disabling an
// ancestor container between PointerPress and PointerRelease never triggers
// toggles, sends, copies, or menus across component-owned button actions.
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
				button.ModeButton(on, [2]button.ButtonMode{{Label: prop.Str("Edit")}, {Label: prop.Str("Preview")}}, button.Style{})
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
}
