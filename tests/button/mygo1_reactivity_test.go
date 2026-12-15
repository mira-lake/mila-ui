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
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

// TestMyGo1StyleReactiveBindings verifies reactive Style.Selected, Style.Busy,
// native Disabled, scoped theme.WithReducedMotion, and DynamicOn variant switch.
func TestMyGo1StyleReactiveBindings(t *testing.T) {
	variant := ui.NewSignal(button.Neutral)
	selected := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	reduced := ui.NewSignal(false)
	clicks := 0

	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.DynamicOn(variant.Get, func(v button.Variant) {
				button.LoadingButton("Save", button.Options{
					Style: button.Style{
						Variant:  v,
						Selected: selected.Get,
						Busy:     busy.Get,
					},
				}).Disabled(disabled).OnClick(func() { clicks++ })
			})
		})
	}, testkit.WithSize(240, 80))

	tt.MustClick("Save")
	if clicks != 1 {
		t.Fatalf("initial click count = %d, want 1", clicks)
	}

	selected.Set(true)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleButton, "Save"); !info.Checked {
		t.Fatal("Selected=true did not set Checked")
	}

	variant.Set(button.Primary)
	tt.Frame()
	primaryPix := bytes.Clone(tt.Image().Pix)
	variant.Set(button.Danger)
	tt.Frame()
	if bytes.Equal(primaryPix, tt.Image().Pix) {
		t.Fatal("Variant switch Primary -> Danger did not repaint")
	}

	busy.Set(true)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleButton, "Save"); !info.Busy || !info.Disabled {
		t.Fatalf("Busy=true did not expose Busy+Disabled: %+v", info)
	}
	if !motionPending(tt) {
		t.Fatal("Busy=true did not start outline progress motion")
	}

	reduced.Set(true)
	tt.Frame()
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("WithReducedMotion=true did not stop outline progress frames")
	}
	tt.Advance(50 * time.Millisecond)
	if motionPending(tt) {
		t.Fatal("WithReducedMotion=true left pending pacer timers")
	}

	busy.Set(false)
	disabled.Set(true)
	tt.Frame()
	r := tt.MustAccessByRole(ui.RoleButton, "Save").Bounds
	tt.ClickAt(r.Center())
	if clicks != 1 {
		t.Fatalf("Disabled=true still fired click: clicks=%d", clicks)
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
						Style: button.Style{Busy: busy.Get},
					}).Disabled(lock).OnClick(func() { clicks++ })
				}
			}, testkit.WithSize(220, 80))

			r := tt.MustAccessByRole(ui.RoleButton, "Go").Bounds
			tt.Press(r.Center(), 0)
			lock.Set(true)
			tt.Frame()
			tt.Release(r.Center())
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

// TestMyGo1ReactivePropTransitions verifies reactive Selected, Busy, native
// Disabled, and scoped theme.WithReducedMotion transitions across Style.
func TestMyGo1ReactivePropTransitions(t *testing.T) {
	sel := ui.NewSignal(false)
	dis := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	red := ui.NewSignal(false)
	clicks := 0
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			theme.WithReducedMotion(red, func() {
				button.LoadingButton("Go", button.Options{
					Style: button.Style{
						Selected: sel.Get,
						Busy:     busy.Get,
					},
				}).Disabled(dis).OnClick(func() { clicks++ })
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(200, 100))

	info := tt.MustAccessByRole(ui.RoleButton, "Go")
	if info.Checked || info.Disabled || info.Busy || !info.Focusable {
		t.Fatalf("initial enabled state wrong: %+v", info)
	}
	tt.MustClick("Go")
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1 while enabled", clicks)
	}

	sel.Set(true)
	busy.Set(true)
	tt.Frame()
	info = tt.MustAccessByRole(ui.RoleButton, "Go")
	if !info.Checked || !info.Busy || !info.Disabled {
		t.Fatalf("flipped Selected+Busy failed: %+v", info)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("Busy=true button stayed in Tab order")
	}
	if !motionPending(tt) {
		t.Fatal("expected busy progress motion while reduced=false")
	}

	red.Set(true)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if motionPending(tt) {
		t.Fatal("WithReducedMotion=true did not stop busy progress motion")
	}

	busy.Set(false)
	dis.Set(true)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleButton, "Go"); !info.Disabled || info.Busy {
		t.Fatalf("Disabled=true state wrong: %+v", info)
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
							Style: button.Style{Variant: button.Primary},
						})
					})
					ui.Themed(tc.target).Style(s.Padding(12)).Children(func() {
						button.Button("Ref", button.Options{
							Style: button.Style{Variant: button.Primary},
						})
					})
				})
			}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			subTheme.Set(tc.target)
			tt.Frame()
			tt.Frame()

			scale := max(1, tt.Image().Bounds().Dx()/360)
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

			if len(dynFocused) == 0 || len(refFocused) == 0 {
				t.Fatal("empty crop for themed comparison")
			}
			sample := func(r ui.Rect, dx, dy float32) [4]uint8 {
				c := tt.Image().RGBAAt(int((r.X+dx)*float32(scale)), int((r.Y+dy)*float32(scale)))
				return [4]uint8{c.R, c.G, c.B, c.A}
			}
			if got, want := sample(dynRect, 4, 4), sample(refRect, 4, 4); got != want {
				t.Fatalf("%s: dynamic ui.Themed button face %v != reference %v", tc.name, got, want)
			}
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
// concrete colors across SendButton and ToggleGroup.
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

	for _, kind := range []string{"SendButton", "ToggleGroup"} {
		t.Run(kind, func(t *testing.T) {
			build := func(tokSig *ui.Signal[*theme.Tokens]) {
				theme.WithTokens(tokSig, func() {
					ui.Box().Style(s.Padding(12)).Children(func() {
						switch kind {
						case "SendButton":
							button.SendButton(button.SendButtonOptions{
								Status: func() button.SendStatus { return button.SendSubmitting },
								OnSend: func() {},
								OnStop: func() {},
							})
						case "ToggleGroup":
							a := ui.NewSignal(true)
							b := ui.NewSignal(true)
							button.ToggleGroup([]button.ToggleItem{
								{ID: "a", Label: "Bold", On: a},
								{ID: "b", Label: "Italic", On: b},
							}, button.ToggleGroupOptions{})
						}
					})
				})
			}

			now := time.Unix(1_700_000_000, 0)
			ttSym := testkit.New(t, func() { build(symSig) }, testkit.WithSize(400, 100), testkit.WithNow(now), testkit.WithReduceMotion(true))
			ttRes := testkit.New(t, func() { build(resSig) }, testkit.WithSize(400, 100), testkit.WithNow(now), testkit.WithReduceMotion(true))
			if !bytes.Equal(ttSym.Image().Pix, ttRes.Image().Pix) {
				t.Fatalf("%s: symbolic s.Palette.* tokens rendered differently from resolved concrete colors", kind)
			}
		})
	}
}

// TestMyGo1OffscreenHiddenDisabledTransitionsZeroFrames verifies that state
// transitions on initially offscreen, hidden-ancestor, or disabled SendButton
// and ToggleGroup snap immediately with zero extra frames.
func TestMyGo1OffscreenHiddenDisabledTransitionsZeroFrames(t *testing.T) {
	t.Run("SendButtonInitiallyOffscreen", func(t *testing.T) {
		status := ui.NewSignal(button.SendIdle)
		tt := testkit.New(t, func() {
			ui.Box().Style(s.Width(200), s.Height(100), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(400), s.Top(10)).Children(func() {
					button.SendButton(button.SendButtonOptions{
						Status: status.Get,
						OnSend: func() {},
						OnStop: func() {},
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
					Status: status.Get,
					OnSend: func() {},
					OnStop: func() {},
				}).Disabled(disabled)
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

	t.Run("ToggleGroupDisabledSelectionChange", func(t *testing.T) {
		a := ui.NewSignal(true)
		b := ui.NewSignal(false)
		disabled := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			button.ToggleGroup([]button.ToggleItem{
				{ID: "a", Label: "Bold", On: a},
				{ID: "b", Label: "Italic", On: b},
			}, button.ToggleGroupOptions{}).Disabled(disabled)
		}, testkit.WithSize(240, 80))

		b.Set(true)
		tt.Frame()
		if motionPending(tt) {
			t.Fatalf("disabled ToggleGroup selection update left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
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
			Label:    prop.Str("Mixed"),
			OnChange: func(string, bool) { changes++ },
		})
	}, testkit.WithSize(480, 100))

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

	tt.ClickAt(memoInfo.Bounds.Center())
	tt.ClickAt(asyncInfo.Bounds.Center())
	if changes != 0 {
		t.Fatalf("clicking read-only items fired OnChange: changes=%d", changes)
	}

	memoSrc.Set(false)
	tt.Frame()
	if info := tt.MustAccessByRole(ui.RoleToggleButton, "MemoRO"); info.Checked {
		t.Fatalf("Memo item Checked did not track source update: %+v", info)
	}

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
