package spoiler_test

import (
	"bytes"
	"context"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spoiler"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func snapshot(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, tt.Image()); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func spoilerScheduled(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func drainCoverPacer(h *testkit.Harness) {
	if h.Timers() > 0 {
		h.Advance(60 * time.Millisecond)
	}
}

func accessContainsSecret(h *testkit.Harness, secret string) bool {
	for _, info := range h.AccessAll() {
		if strings.Contains(info.Name, secret) ||
			strings.Contains(info.Value, secret) ||
			strings.Contains(info.Description, secret) {
			return true
		}
	}
	return false
}

func TestEyeHoverLeavesClearanceAtTrailingEdge(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			state := spoiler.NewState()
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Padding(16),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					spoiler.Text(state, "Record", spoiler.Options{Label: prop.Str("Field")})
				})
			}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SetDirection(direction)

			r := h.MustFind("Show Field")
			edge, eye := int(r.X+r.W)-3, int(r.X+r.W)-20
			if direction == ui.RightToLeft {
				edge, eye = int(r.X)+2, int(r.X)+19
			}
			y := int(r.Y) + 14
			beforeEdge, beforeEye := h.Image().RGBAAt(edge, y), h.Image().RGBAAt(eye, y-8)
			h.MoveTo(ui.Point{X: float32(eye), Y: float32(y)})
			after := h.Image()
			if beforeEye == after.RGBAAt(eye, y-8) {
				t.Fatalf("direction %v: eye hover did not paint at (%d,%d), bounds=%+v, before=%v, after=%v",
					direction, eye, y-8, r, beforeEye, after.RGBAAt(eye, y-8))
			}
			if beforeEdge != after.RGBAAt(edge, y) {
				t.Fatalf("direction %v: eye hover face reaches the disclosure edge", direction)
			}
		})
	}
}

func TestDisclosureKeyboardPointerAndImmediateConcealment(t *testing.T) {
	state := spoiler.NewState()
	value := ui.NewSignal("reader@example.com")

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(16),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Account")}).Key("account")
		})
	}, testkit.WithSize(360, 160), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	info := h.MustAccessByRole(ui.RoleButton, "Show Account")
	if info.Expanded || accessContainsSecret(h, value.Peek()) {
		t.Fatalf("concealed value leaked or lost its native button: %+v", info)
	}

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if !state.PeekRevealed() || !h.Focused("Hide Account") {
		t.Fatal("Enter did not reveal in place with focus retained")
	}
	h.Advance(time.Second)
	info = h.MustAccessByRole(ui.RoleButton, "Hide Account")
	if !info.Expanded || info.Description != value.Peek() {
		t.Fatalf("revealed text missing from accessibility: %+v", info)
	}

	drainCoverPacer(h)
	beforePainted := h.Stats().Painted
	h.Advance(time.Second)
	if spoilerScheduled(h) || h.Stats().Painted != beforePainted {
		t.Fatalf("revealed control failed to settle: scheduled=%t paintedDelta=%d", spoilerScheduled(h), h.Stats().Painted-beforePainted)
	}

	// Escape conceals immediately and removes value from accessibility during closing transition.
	h.Key(0, ui.KeyEscape)
	if state.PeekRevealed() || accessContainsSecret(h, value.Peek()) {
		t.Fatal("Escape left the value exposed during the closing animation")
	}
	h.Advance(time.Second)

	h.Key(0, ui.KeySpace)
	if !state.PeekRevealed() {
		t.Fatal("Space did not reveal")
	}
	h.MustClick("Hide Account")
	if state.PeekRevealed() || accessContainsSecret(h, value.Peek()) {
		t.Fatal("pointer activation did not conceal immediately")
	}
	h.MustClick("Show Account")
	if !state.PeekRevealed() {
		t.Fatal("pointer activation did not reveal")
	}

	// Replacing the reactive value automatically conceals the new record.
	value.Set("other@example.com")
	h.Frame()
	if state.PeekRevealed() || accessContainsSecret(h, "other@example.com") || accessContainsSecret(h, "reader@example.com") {
		t.Fatal("replacing the original value did not conceal it")
	}

	state.SetRevealed(true)
	h.Frame()
	if !state.PeekRevealed() {
		t.Fatal("SetRevealed(true) did not reveal")
	}
	state.Reset()
	h.Frame()
	if state.PeekRevealed() || accessContainsSecret(h, "other@example.com") {
		t.Fatal("host Reset did not conceal")
	}
}

func TestHiddenTextAbsentFromPixelsSelectionAndAccessibility(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%v/highContrast=%t", options.Mode, options.HighContrast), func(t *testing.T) {
			var concealedImages [][]byte
			var revealedImages [][]byte
			for _, value := range []string{"alpha", "bravo"} {
				state := spoiler.NewState()
				var container ui.Element
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Column().Ref(&container).Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(16),
						s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					).Selectable().Children(func() {
						ui.Text("Public heading")
						spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Account")}).Key("hidden")
					})
				}, testkit.WithSize(360, 160), testkit.WithAppearanceOptions(options), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				if _, found := h.AccessNamed(value); found || accessContainsSecret(h, value) {
					t.Fatal("concealed text remained exposed to accessibility")
				}
				cb := container.Bounds()
				h.ClickAt(ui.Point{X: cb.X + 25, Y: cb.Y + 24})
				h.Key(ui.Cmd, ui.KeyA)
				h.Key(ui.Cmd, ui.KeyC)
				if strings.Contains(h.Clipboard(), value) {
					t.Fatal("parent text selection copied the concealed value")
				}
				h.MoveTo(ui.Point{X: 0, Y: 0})
				concealedImages = append(concealedImages, snapshot(t, h.Tester))

				state.SetRevealed(true)
				h.Frame()
				revealedImages = append(revealedImages, snapshot(t, h.Tester))
				h.Close()
			}
			if !bytes.Equal(concealedImages[0], concealedImages[1]) {
				t.Fatal("concealed pixels depended on the original text")
			}
			if bytes.Equal(revealedImages[0], revealedImages[1]) {
				t.Fatal("revealed pixels failed to paint distinct original values")
			}
		})
	}
}

func TestSpoilerGeometryStaysIdenticalAcrossDisclosure(t *testing.T) {
	values := []string{
		"reader@example.com",
		"https://example.com/subscription/demo-only",
		"中文与 English 长文本\n" + strings.Repeat("long-value-", 8),
	}
	for _, variant := range []spoiler.Variant{spoiler.Grain, spoiler.Veil, spoiler.Pixel} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
			for _, width := range []float32{140, 390, 850} {
				for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
					for _, val := range values {
						state := spoiler.NewState()
						h := testkit.New(t, func() {
							ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(12)).Children(func() {
								ui.Row().Style(
									s.Width(s.Fill), s.MaxWidth(352), s.MinWidth(0),
									s.Gap(4), s.Align(s.Start),
								).Children(func() {
									spoiler.Text(state, val, spoiler.Options{
										Label:   prop.Str("Field"),
										Variant: variant,
										Width:   320,
									}).Key("value")
									ui.Button("Copy").Style(s.Width(28), s.Height(28)).Disabled(func() bool {
										return !state.Revealed()
									})
								})
								ui.Button("After").Style(s.Height(28))
							})
						}, testkit.WithSize(width, 1000), testkit.WithMode(mode))
						h.SetScale(0.25)
						h.SetLocale("en")
						h.SetDirection(direction)

						hidden := h.MustAccessByRole(ui.RoleButton, "Show Field")
						copyBefore := h.MustAccessByRole(ui.RoleButton, "Copy")
						afterBefore := h.MustAccessByRole(ui.RoleButton, "After")
						h.MustClick("Show Field")

						for _, adv := range []time.Duration{0, 80 * time.Millisecond, time.Second} {
							if adv > 0 {
								h.Advance(adv)
							}
							shown := h.MustAccessByRole(ui.RoleButton, "Hide Field")
							copyAfter := h.MustAccessByRole(ui.RoleButton, "Copy")
							afterAfter := h.MustAccessByRole(ui.RoleButton, "After")
							if hidden.Bounds != shown.Bounds || copyBefore.Bounds != copyAfter.Bounds || afterBefore.Bounds != afterAfter.Bounds {
								t.Fatalf("disclosure changed layout at width %.0f dir=%v: hidden=%+v shown=%+v copy=%+v/%+v after=%+v/%+v",
									width, direction, hidden.Bounds, shown.Bounds, copyBefore.Bounds, copyAfter.Bounds, afterBefore.Bounds, afterAfter.Bounds)
							}
							if copyAfter.Bounds.Y != shown.Bounds.Y || copyAfter.Bounds.H != 28 || shown.Bounds.X < 0 || shown.Bounds.X+shown.Bounds.W > width+0.5 {
								t.Fatalf("action did not align to first line: field=%+v copy=%+v", shown.Bounds, copyAfter.Bounds)
							}
						}

						h.MustClick("Hide Field")
						h.Advance(time.Second)
						closed := h.MustAccessByRole(ui.RoleButton, "Show Field")
						if closed.Bounds != hidden.Bounds {
							t.Fatal("reconcealment changed the original bounds")
						}
						h.Close()
					}
				}
			}
		}
	}
}

func TestFiniteRevealAndOriginalRecordIdentity(t *testing.T) {
	states := [2]*spoiler.State{spoiler.NewState(), spoiler.NewState()}
	order := ui.NewSignalFunc([]int{0, 1}, nil)
	visible := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			ui.Show(visible, func() {
				ui.For(order, func(i int) int { return i }, func(i int) {
					label := []string{"First", "Second"}[i]
					// Keep the second record static via scoped reduced motion so active frames measure only the first reveal.
					mountItem := func() {
						spoiler.Text(states[i], "Shared value", spoiler.Options{
							Label: prop.Str(label),
						}).Key(i)
					}
					if i == 1 {
						theme.WithReducedMotion(ui.NewSignal(true), mountItem)
					} else {
						mountItem()
					}
				})
			})
		})
	}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	h.MustClick("Show First")
	h.MoveTo(ui.Point{X: 0, Y: 0})
	h.Advance(80 * time.Millisecond)
	during := snapshot(t, h.Tester)
	h.Advance(time.Second)
	drainCoverPacer(h)
	if bytes.Equal(during, snapshot(t, h.Tester)) || spoilerScheduled(h) {
		t.Fatalf("reveal did not animate to a finite resting state (scheduled=%t)", spoilerScheduled(h))
	}
	if !states[0].PeekRevealed() || states[1].PeekRevealed() {
		t.Fatal("identical values shared disclosure state")
	}

	order.Set([]int{1, 0})
	h.Frame()
	if !h.Focused("Hide First") {
		t.Fatal("reordering records lost original focus")
	}

	visible.Set(false)
	h.Frame()
	h.Frame()
	visible.Set(true)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Hide First"); !ok {
		t.Fatal("remount discarded caller-owned visibility")
	}
}

func TestVariantsLayoutDisabledNilAndReducedMotion(t *testing.T) {
	for _, variant := range []spoiler.Variant{spoiler.Grain, spoiler.Veil, spoiler.Pixel} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			for _, width := range []float32{140, 420} {
				for _, systemReduced := range []bool{false, true} {
					state := spoiler.NewState()
					disabled := ui.NewSignal(false)
					value := strings.Repeat("长账号 / very-long-value ", 5) + "\nSecond line"

					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
							mountSpoiler := func() {
								spoiler.Text(state, value, spoiler.Options{
									Label:   prop.Str("Account"),
									Variant: variant,
									Width:   float32(math.NaN()),
								}).Disabled(disabled).Key("value")
							}
							if !systemReduced {
								theme.WithReducedMotion(ui.NewSignal(true), mountSpoiler)
							} else {
								mountSpoiler()
							}
						})
					}, testkit.WithSize(width, 900), testkit.WithMode(mode), testkit.WithReduceMotion(systemReduced))
					h.SetLocale("en")

					before := snapshot(t, h.Tester)
					h.Advance(time.Second)
					if !bytes.Equal(before, snapshot(t, h.Tester)) || spoilerScheduled(h) {
						t.Fatalf("variant=%d mode=%v: concealed cover did not rest under ReduceMotion", variant, mode)
					}

					disabled.Set(true)
					h.Frame()
					info := h.MustAccessByRole(ui.RoleButton, "Show Account")
					h.ClickAt(ui.Point{X: info.Bounds.X + 4, Y: info.Bounds.Y + 4})
					if state.PeekRevealed() || !info.Disabled {
						t.Fatal("disabled value revealed")
					}

					disabled.Set(false)
					h.SetDirection(ui.RightToLeft)
					h.MustClick("Show Account")
					info = h.MustAccessByRole(ui.RoleButton, "Hide Account")
					if !state.PeekRevealed() || info.Description != value || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > width+1 || info.Bounds.H < 50 {
						t.Fatalf("revealed text failed to wrap within parent: %+v", info.Bounds)
					}

					beforePainted := h.Stats().Painted
					h.Advance(time.Second)
					if spoilerScheduled(h) || h.Stats().Painted != beforePainted {
						t.Fatal("reduced motion still scheduled a transition")
					}
					h.Close()
				}
			}
		}
	}

	// Nil State, zero-value State, empty value, nil func, typed-nil Signal/Memo/Async, named ~string, and locale switching.
	type secretString string
	var nilSig *ui.Signal[string]
	var nilMemo *ui.Memo[string]
	var nilAsync *ui.Async[string]
	var nilFn func() string
	var zeroState spoiler.State

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			spoiler.Text(nil, "secret", spoiler.Options{Label: prop.Str("Missing state")})
			spoiler.Text(&zeroState, "", spoiler.Options{Label: prop.Str("Empty")}).Key("empty")
			spoiler.Text(spoiler.NewState(), nilSig, spoiler.Options{Label: prop.Str("Typed nil signal")}).Key("nil-sig")
			spoiler.Text(spoiler.NewState(), nilMemo, spoiler.Options{Label: prop.Str("Typed nil memo")}).Key("nil-memo")
			spoiler.Text(spoiler.NewState(), nilAsync, spoiler.Options{Label: prop.Str("Typed nil async")}).Key("nil-async")
			spoiler.Text(spoiler.NewState(), nilFn, spoiler.Options{Label: prop.Str("Nil func")}).Key("nil-fn")
			spoiler.Text(spoiler.NewState(), secretString("named-secret"), spoiler.Options{Label: prop.Str("Named")}).Key("named")
		})
	}, testkit.WithSize(300, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for _, name := range []string{"Show Missing state", "Show Empty", "Show Typed nil signal", "Show Typed nil memo", "Show Typed nil async", "Show Nil func"} {
		info := h.MustAccessByRole(ui.RoleButton, name)
		if !info.Disabled || info.Expanded {
			t.Fatalf("missing data must be disabled and concealed: %+v", info)
		}
	}
	h.MustClick("Show Named")
	if info := h.MustAccessByRole(ui.RoleButton, "Hide Named"); !info.Expanded || info.Description != "named-secret" {
		t.Fatalf("named string spoiler failed to reveal: %+v", info)
	}
	h.SetLocale("zh-Hans")
	if _, ok := h.AccessByRole(ui.RoleButton, "显示Empty"); !ok {
		t.Fatal("default control chrome did not follow locale switch")
	}

	// Async value source starts disabled while pending and enables once resolved.
	ready := make(chan struct{})
	asyncState := spoiler.NewState()
	hAsync := testkit.New(t, func() {
		val := ui.NewAsync(func() int { return 1 }, func(ctx context.Context, _ int) (string, error) {
			select {
			case <-ready:
				return "async-secret", nil
			case <-ctx.Done():
				return "", ctx.Err()
			}
		})
		spoiler.Text(asyncState, val, spoiler.Options{Label: prop.Str("Async")})
	}, testkit.WithSize(300, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	hAsync.SetLocale("en")
	close(ready)
	testkit.WaitUntil(t, nil, 2*time.Second, func() bool {
		if hAsync.FrameRequested() {
			hAsync.Frame()
		}
		info, ok := hAsync.AccessByRole(ui.RoleButton, "Show Async")
		return ok && !info.Disabled
	})
	hAsync.MustClick("Show Async")
	if info := hAsync.MustAccessByRole(ui.RoleButton, "Hide Async"); !info.Expanded || info.Description != "async-secret" {
		t.Fatalf("async spoiler failed to reveal resolved value: %+v", info)
	}
}

func TestConcealedShortcutLeavesEscapeToHost(t *testing.T) {
	state := spoiler.NewState()
	escapes := 0
	h := testkit.New(t, func() {
		ui.Column().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			spoiler.Text(state, "Original value", spoiler.Options{Label: prop.Str("Field")})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeySpace)
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if state.PeekRevealed() || escapes != 0 || !h.Focused("Show Field") {
		t.Fatal("focused, revealed control failed to conceal and retain focus")
	}
	h.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatal("already concealed control consumed the host's Escape")
	}
}

func TestNarrowSpoilerClipsToItsWidth(t *testing.T) {
	state := spoiler.NewState()
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			ui.Column().Style(s.Width(18), s.MinWidth(0)).Children(func() {
				ui.Show(mounted, func() {
					spoiler.Text(state, "Field", spoiler.Options{Label: prop.Str("Field")})
				})
			})
		})
	}, testkit.WithSize(150, 60), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	info := h.MustAccessByRole(ui.RoleButton, "Show Field")
	if info.Bounds.W != 18 {
		t.Fatalf("unexpected disclosure bounds: %+v", info)
	}
	with := h.Image()
	mounted.Set(false)
	h.Frame()
	without := h.Image()
	for y := range with.Bounds().Dy() {
		for x := 30; x < with.Bounds().Dx(); x++ {
			if with.RGBAAt(x, y) != without.RGBAAt(x, y) {
				t.Fatalf("disclosure painted past layout boundary at (%d, %d)", x, y)
			}
		}
	}
}

func TestPointerGestureDoesNotCrossValueReplacement(t *testing.T) {
	state := spoiler.NewState()
	value := ui.NewSignal("Original value")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Field")}).Key("field")
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Show Field"))
	h.PressButton(pt, 0, 1)
	value.Set("Replacement value")
	h.Frame()
	h.ReleaseButton(pt, 0)
	if state.PeekRevealed() || accessContainsSecret(h, "Replacement value") {
		t.Fatal("release from previous value disclosed replacement")
	}

	h.PressButton(pt, 0, 1)
	h.CancelPress()
	if state.PeekRevealed() {
		t.Fatal("canceled press disclosed the field")
	}

	h.ClickAt(pt)
	if !state.PeekRevealed() || !accessContainsSecret(h, "Replacement value") {
		t.Fatal("replacement did not accept fresh native click")
	}
}

func TestVeilSpoilerClipsBlurVerticallyToPillBounds(t *testing.T) {
	state := spoiler.NewState()
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(24),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			spoiler.Text(state, "Secret token value", spoiler.Options{
				Label:   prop.Str("Token"),
				Variant: spoiler.Veil,
				Width:   240,
			}).Key("veil")
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	tok := h.Tokens().Peek()
	bg := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	btn := h.MustAccessByRole(ui.RoleButton, "Show Token")
	img := h.Image()
	// Above and below the pill (top 2px and bottom 2px of the 28px box, where
	// coverBandTop=7 leaves 7px vertical padding) must remain clean canvas bg.
	for _, y := range []int{int(btn.Bounds.Y) + 1, int(btn.Bounds.Y+btn.Bounds.H) - 2} {
		for x := int(btn.Bounds.X) + 16; x < int(btn.Bounds.X)+120; x += 8 {
			if got := img.RGBAAt(x, y); got != bg {
				t.Fatalf("Veil blur bled outside pill bounds at (%d,%d): got %v, want %v", x, y, got, bg)
			}
		}
	}
}

func TestSpoilerLiveThemeSwitchSubtreeDirectionAndNonClobberingCallbacks(t *testing.T) {
	state := spoiler.NewState()
	callerDraw := 0
	callerDrawOver := 0
	callerObserve := 0

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(16),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			ui.Box().Direction(ui.RightToLeft).Children(func() {
				el := spoiler.Text(state, "Scoped secret", spoiler.Options{
					Label:   prop.Str("Secret"),
					Variant: spoiler.Grain,
				})
				el.Draw(func(*ui.Painter, ui.Rect) { callerDraw++ })
				el.DrawOver(func(*ui.Painter, ui.Rect) { callerDrawOver++ })
				el.ObserveInput(func(ui.InputEvent) { callerObserve++ })
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	lightPix := snapshot(t, h.Tester)
	if callerDraw == 0 || callerDrawOver == 0 {
		t.Fatalf("caller Draw/DrawOver callbacks were clobbered: draw=%d drawOver=%d", callerDraw, callerDrawOver)
	}

	// Live theme switches across Light -> Dark -> Black OLED repaint cleanly.
	h.SetMode(theme.AppearanceDark)
	darkPix := snapshot(t, h.Tester)
	if bytes.Equal(lightPix, darkPix) {
		t.Fatal("switching Light -> Dark did not repaint spoiler")
	}
	h.SetMode(theme.AppearanceBlack)
	oledPix := snapshot(t, h.Tester)
	if bytes.Equal(darkPix, oledPix) {
		t.Fatal("switching Dark -> Pure Black OLED did not repaint spoiler")
	}

	// Explicit RTL subtree stays honored across window direction toggles.
	h.SetDirection(ui.LeftToRight)
	h.MustClick("Show Secret")
	if !state.PeekRevealed() || callerObserve == 0 {
		t.Fatalf("caller ObserveInput or click failed: revealed=%t observe=%d", state.PeekRevealed(), callerObserve)
	}
}

func TestConcealedResetAllowsImmediateNextRevealAndProtectsMidPress(t *testing.T) {
	t.Run("first-click-after-concealed-reset", func(t *testing.T) {
		state := spoiler.NewState()
		h := testkit.New(t, func() {
			spoiler.Text(state, "same-secret-value", spoiler.Options{
				Label: prop.Str("Token"),
			})
		}, testkit.WithSize(300, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		// Reset while already concealed must not swallow the very next user click.
		state.Reset()
		h.Frame()
		h.MustClick("Show Token")
		if !state.PeekRevealed() {
			t.Fatal("first click after concealed Reset() was swallowed")
		}
		info := h.MustAccessByRole(ui.RoleButton, "Hide Token")
		if info.Description != "same-secret-value" {
			t.Fatalf("revealed description = %q, want %q", info.Description, "same-secret-value")
		}
	})

	t.Run("programmatic-reveal-after-concealed-reset", func(t *testing.T) {
		state := spoiler.NewState()
		h := testkit.New(t, func() {
			spoiler.Text(state, "same-secret-value", spoiler.Options{
				Label: prop.Str("Token"),
			})
		}, testkit.WithSize(300, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		state.Reset()
		state.SetRevealed(true)
		h.Frame()
		if !state.PeekRevealed() {
			t.Fatal("programmatic SetRevealed(true) after concealed Reset() was swallowed")
		}
		info := h.MustAccessByRole(ui.RoleButton, "Hide Token")
		if info.Description != "same-secret-value" {
			t.Fatalf("revealed description = %q, want %q", info.Description, "same-secret-value")
		}
	})

	t.Run("mid-press-reset-rejects-stale-gesture-then-accepts-fresh-click", func(t *testing.T) {
		state := spoiler.NewState()
		h := testkit.New(t, func() {
			spoiler.Text(state, "same-secret-value", spoiler.Options{
				Label: prop.Str("Token"),
			})
		}, testkit.WithSize(300, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		center := h.MustAccessByRole(ui.RoleButton, "Show Token").Bounds.Center()
		h.PressButton(center, 0, 1)
		state.Reset()
		h.Frame()
		h.ReleaseButton(center, 0)
		if state.PeekRevealed() {
			t.Fatal("release from press started before Reset() must not reveal")
		}
		h.MustClick("Show Token")
		if !state.PeekRevealed() {
			t.Fatal("fresh click after stale mid-press Reset() should reveal")
		}
	})
}

func TestSpoilerDynamicNativeThemedSiblingSubtrees(t *testing.T) {
	themeA := ui.NewSignal(ui.LightTheme())
	themeB := ui.NewSignal(ui.LightTheme())
	concA, revA := spoiler.NewState(), spoiler.NewState()
	concB, revB := spoiler.NewState(), spoiler.NewState()
	revA.SetRevealed(true)
	revB.SetRevealed(true)

	var paneA, paneB, boxConcA, boxRevA, boxConcB, boxRevB ui.Element
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8), s.Padding(8)).Children(func() {
			paneA = ui.Themed(themeA).Style(s.Grow(1), s.Height(s.Fill), s.Padding(10), s.Gap(8)).Children(func() {
				boxConcA = spoiler.Text(concA, "Alpha secret", spoiler.Options{
					Label:   prop.Str("ConcA"),
					Width:   180,
					Variant: spoiler.Grain,
				})
				boxRevA = spoiler.Text(revA, "Alpha visible", spoiler.Options{
					Label:   prop.Str("RevA"),
					Width:   180,
					Variant: spoiler.Grain,
				})
			})
			paneB = ui.Themed(themeB).Style(s.Grow(1), s.Height(s.Fill), s.Padding(10), s.Gap(8)).Children(func() {
				boxConcB = spoiler.Text(concB, "Beta secret", spoiler.Options{
					Label:   prop.Str("ConcB"),
					Width:   180,
					Variant: spoiler.Grain,
				})
				boxRevB = spoiler.Text(revB, "Beta visible", spoiler.Options{
					Label:   prop.Str("RevB"),
					Width:   180,
					Variant: spoiler.Grain,
				})
			})
		})
	}, testkit.WithSize(460, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	paneBG := func(pane ui.Element) color.RGBA {
		r := pane.Bounds()
		return h.Image().RGBAAt(int(r.X+r.W)-6, int(r.Y+r.H)-6)
	}
	maxContrastIn := func(el ui.Element, bg color.RGBA) float64 {
		img := h.Image()
		r := el.Bounds()
		bgCol := s.RGB(bg.R, bg.G, bg.B)
		best := 1.0
		for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
			for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
				px := img.RGBAAt(x, y)
				if ratio := theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bgCol); ratio > best {
					best = ratio
				}
			}
		}
		return best
	}

	lightBG := paneBG(paneA)
	if c := maxContrastIn(boxConcA, lightBG); c < 2.0 {
		t.Fatalf("initial Light subtree A concealed cover contrast = %.2f, want >= 2.0", c)
	}
	if c := maxContrastIn(boxRevA, lightBG); c < 4.5 {
		t.Fatalf("initial Light subtree A revealed text contrast = %.2f, want >= 4.5", c)
	}

	// Toggle ONLY subtree A to Dark while subtree B stays Light.
	themeA.Set(ui.DarkTheme())
	h.SettleFrames(3)

	darkBG := paneBG(paneA)
	stillLightBG := paneBG(paneB)
	if darkBG == lightBG {
		t.Fatalf("subtree A background did not switch to Dark: got %v", darkBG)
	}
	if stillLightBG != lightBG {
		t.Fatalf("subtree B background changed unexpectedly: got %v, want %v", stillLightBG, lightBG)
	}
	if c := maxContrastIn(boxConcA, darkBG); c < 2.0 {
		t.Fatalf("Dark subtree A concealed cover contrast = %.2f, want >= 2.0 (stale Light ink?)", c)
	}
	if c := maxContrastIn(boxRevA, darkBG); c < 4.5 {
		t.Fatalf("Dark subtree A revealed text contrast = %.2f, want >= 4.5 (stale Light ink?)", c)
	}
	if c := maxContrastIn(boxConcB, stillLightBG); c < 2.0 {
		t.Fatalf("unchanged Light subtree B concealed cover contrast = %.2f, want >= 2.0", c)
	}
	if c := maxContrastIn(boxRevB, stillLightBG); c < 4.5 {
		t.Fatalf("unchanged Light subtree B revealed text contrast = %.2f, want >= 4.5", c)
	}

	// Focus subtree A's spoiler and verify its focus ring is visible against Dark,
	// then swap subtree A back to Light and subtree B to Dark independently.
	h.Key(0, ui.KeyTab)
	h.SettleFrames(2)
	themeA.Set(ui.LightTheme())
	themeB.Set(ui.DarkTheme())
	h.SettleFrames(3)

	bgA2 := paneBG(paneA)
	bgB2 := paneBG(paneB)
	if c := maxContrastIn(boxConcA, bgA2); c < 2.0 {
		t.Fatalf("reverted Light subtree A concealed cover contrast = %.2f, want >= 2.0", c)
	}
	if c := maxContrastIn(boxRevA, bgA2); c < 4.5 {
		t.Fatalf("reverted Light subtree A revealed text contrast = %.2f, want >= 4.5", c)
	}
	if c := maxContrastIn(boxConcB, bgB2); c < 2.0 {
		t.Fatalf("toggled Dark subtree B concealed cover contrast = %.2f, want >= 2.0", c)
	}
	if c := maxContrastIn(boxRevB, bgB2); c < 4.5 {
		t.Fatalf("toggled Dark subtree B revealed text contrast = %.2f, want >= 4.5", c)
	}
	if spoilerScheduled(h) {
		t.Fatalf("dynamic ui.Themed settle left frames scheduled (anim=%v frameReq=%v timers=%d)",
			h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func TestSpoilerDisabledContract(t *testing.T) {
	var state *spoiler.State
	var value *ui.Signal[string]
	var fires int
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			state = spoiler.NewState()
			value = ui.NewSignal("secret-token-1")
			fires = 0
			ui.Watch(state.Revealed, func(next, prev bool) {
				if next != prev {
					fires++
				}
			})
			return spoiler.Text(state, value, spoiler.Options{
				Label: prop.Str("Secret"),
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			value.Set("secret-token-2")
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			label := "Show Secret"
			if state.PeekRevealed() {
				label = "Hide Secret"
			}
			if info, ok := h.AccessByRole(ui.RoleButton, label); ok {
				h.ClickAt(testkit.AccessCenter(info))
			} else if info, ok := h.AccessByRole(ui.RoleButton, "显示Secret"); ok {
				h.ClickAt(testkit.AccessCenter(info))
			} else if info, ok := h.AccessByRole(ui.RoleButton, "隐藏Secret"); ok {
				h.ClickAt(testkit.AccessCenter(info))
			}
		},
		Fires: func() int { return fires },
	})
}

func TestDisclosureUnmountBeforeValueChange(t *testing.T) {
	for _, click := range []bool{true, false} {
		state := spoiler.NewState()
		show := ui.NewSignal(true)
		value := ui.NewSignal("original")
		h := testkit.New(t, func() {
			ui.Show(func() bool { return show.Get() && !state.Revealed() }, func() {
				spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Field")})
			})
			ui.Show(func() bool { return !show.Get() }, func() {
				spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Field")})
			})
		}, testkit.WithSize(300, 80))
		h.SetLocale("en")
		if click {
			h.MustClick("Show Field")
		} else {
			state.SetRevealed(true)
			h.Frame()
		}
		if !state.PeekRevealed() {
			t.Fatal("click failed to reveal")
		}
		value.Set("replacement")
		show.Set(false)
		h.Frame()
		if accessContainsSecret(h, "replacement") || state.PeekRevealed() {
			t.Errorf("click=%t: replacement disclosed on remount", click)
		}
	}
}
