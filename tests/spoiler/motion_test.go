package spoiler_test

import (
	"bytes"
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

func TestConcealedMotionPaintsWithoutRebuildingAndPauses(t *testing.T) {
	for _, variant := range []spoiler.Variant{spoiler.Grain, spoiler.Veil, spoiler.Pixel} {
		t.Run(variantName(variant), func(t *testing.T) {
			state := spoiler.NewState()
			disabled := ui.NewSignal(false)
			reduceOpt := ui.NewSignal(false)
			offscreen := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(300), s.Height(100)).Children(func() {
					ui.Box().Style(s.Height(func() float32 {
						if offscreen.Get() {
							return 400
						}
						return 0
					}), s.NoShrink(true))
					theme.WithReducedMotion(reduceOpt, func() {
						spoiler.Text(state, "reader@example.com", spoiler.Options{
							Label:   prop.Str("Account"),
							Variant: variant,
						}).Disabled(disabled).Key("account")
					})
				})
			}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")

			before := snapshot(t, h.Tester)
			h.AssertBudget("concealed-ambient-paint-only", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				h.Advance(240 * time.Millisecond)
			})
			if bytes.Equal(before, snapshot(t, h.Tester)) || !spoilerScheduled(h) {
				t.Fatalf("variant %d: concealed motion must repaint without rebuilding", variant)
			}
			if accessContainsSecret(h, "reader@example.com") {
				t.Fatal("moving cover exposed concealed value")
			}

			assertResting := func(reason string) {
				t.Helper()
				drainCoverPacer(h)
				still := snapshot(t, h.Tester)
				beforePainted := h.Stats().Painted
				h.Advance(time.Second)
				if !bytes.Equal(still, snapshot(t, h.Tester)) || h.Stats().Painted != beforePainted || spoilerScheduled(h) {
					t.Fatalf("variant %d: motion continued %s (paintedDelta=%d scheduled=%t)",
						variant, reason, h.Stats().Painted-beforePainted, spoilerScheduled(h))
				}
			}

			disabled.Set(true)
			h.Frame()
			assertResting("while disabled")

			disabled.Set(false)
			offscreen.Set(true)
			h.Frame()
			assertResting("outside scroll viewport")

			offscreen.Set(false)
			h.Frame()
			h.Advance(140 * time.Millisecond)
			if !spoilerScheduled(h) {
				t.Fatal("concealed motion failed to resume in view")
			}

			state.SetRevealed(true)
			h.Frame()
			h.AssertBudget("reveal-transition-paint-only", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				h.Advance(120 * time.Millisecond)
			})
			h.Advance(time.Second)
			assertResting("after reveal settled")

			state.SetRevealed(false)
			h.Frame()
			if accessContainsSecret(h, "reader@example.com") {
				t.Fatal("reconcealment left value exposed in accessibility during transition")
			}
			h.Advance(time.Second)
			if !spoilerScheduled(h) {
				t.Fatal("reconcealed cover failed to resume idle motion")
			}

			reduceOpt.Set(true)
			h.Frame()
			assertResting("with instance reduced motion")

			reduceOpt.Set(false)
			h.SetReduceMotion(true)
			h.Frame()
			assertResting("with system reduced motion")
		})
	}
}

func TestKeyboardRevealStartsAtReadingEdge(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			reveal := func(x float32, pointer bool) []byte {
				t.Helper()
				state := spoiler.NewState()
				start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						spoiler.Text(state, "A concealed field for the reveal wave", spoiler.Options{Label: prop.Str("Field")})
					})
				}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithNow(start))
				h.SetLocale("en")
				h.SetDirection(direction)
				h.Key(0, ui.KeyTab)
				if pointer {
					h.ClickAt(ui.Point{X: x, Y: 35})
				} else {
					h.MoveTo(ui.Point{X: x, Y: 35})
					h.Key(0, ui.KeyEnter)
				}
				if !state.PeekRevealed() {
					t.Fatal("activation did not disclose field")
				}
				h.MoveTo(ui.Point{X: 0, Y: 0})
				h.Advance(140 * time.Millisecond)
				out := snapshot(t, h.Tester)
				h.Close()
				return out
			}
			if !bytes.Equal(reveal(65, false), reveal(204, false)) {
				t.Fatalf("direction %v: keyboard wave followed hovering pointer", direction)
			}
			if bytes.Equal(reveal(65, true), reveal(204, true)) {
				t.Fatalf("direction %v: distinct pointer positions gave same wave", direction)
			}
		})
	}
}

func TestEnablingAndRevealingTogetherStartsTransition(t *testing.T) {
	for _, ancestor := range []bool{false, true} {
		t.Run(boolLabel("ancestor", ancestor), func(t *testing.T) {
			state := spoiler.NewState()
			disabled := ui.NewSignal(true)
			h := testkit.New(t, func() {
				o := spoiler.Options{Variant: spoiler.Veil}
				if ancestor {
					ui.Box().Disabled(disabled).Children(func() {
						spoiler.Text(state, "A concealed field", o)
					})
				} else {
					spoiler.Text(state, "A concealed field", o).Disabled(disabled)
				}
			}, testkit.WithSize(250, 60), testkit.WithMode(theme.AppearanceLight))

			disabled.Set(false)
			state.SetRevealed(true)
			h.Frame()
			if !h.Animating() {
				t.Fatalf("ancestor=%t: previous disabled cover suppressed the new reveal", ancestor)
			}
			h.Advance(time.Second)
			drainCoverPacer(h)
			if spoilerScheduled(h) || !state.PeekRevealed() {
				t.Fatal("enabled reveal did not finish cleanly")
			}
		})
	}
}

func TestRevealSettlesWhenMotionIsSuppressed(t *testing.T) {
	for _, scenario := range []string{"reduced", "disabled", "late disabled", "inactive", "retained hidden", "offscreen", "unmounted"} {
		t.Run(scenario, func(t *testing.T) {
			state := spoiler.NewState()
			reduceOpt := ui.NewSignal(false)
			disabledOpt := ui.NewSignal(false)
			lateDisabled := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			offscreen := ui.NewSignal(false)
			mounted := ui.NewSignal(true)

			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Show(mounted, func() {
						ui.Box().Key("spacer").Style(s.Height(func() float32 {
							if offscreen.Get() {
								return 400
							}
							return 0
						}), s.NoShrink(true))
						ui.Column().Key("host").Hidden(hidden).Disabled(disabledOpt).Children(func() {
							theme.WithReducedMotion(reduceOpt, func() {
								control := spoiler.Text(state, "Original value", spoiler.Options{
									Label:   prop.Str("Field"),
									Variant: spoiler.Veil,
								})
								control.Disabled(lateDisabled)
							})
						})
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")

			h.MustClick("Show Field")
			h.MoveTo(ui.Point{X: 0, Y: 0})
			h.Advance(80 * time.Millisecond)

			switch scenario {
			case "reduced":
				reduceOpt.Set(true)
			case "disabled":
				disabledOpt.Set(true)
			case "late disabled":
				lateDisabled.Set(true)
			case "inactive":
				h.SetWindowActive(false)
			case "retained hidden":
				hidden.Set(true)
			case "offscreen":
				offscreen.Set(true)
			case "unmounted":
				mounted.Set(false)
			}
			h.Frame()
			// Allow one frame/tick for InView or paint-time disabled probe to snap.
			h.Advance(60 * time.Millisecond)
			beforePainted := h.Stats().Painted
			h.Advance(100 * time.Millisecond)
			if spoilerScheduled(h) || h.Stats().Painted != beforePainted {
				t.Fatalf("interrupted reveal kept running: scheduled=%t paintedDelta=%d", spoilerScheduled(h), h.Stats().Painted-beforePainted)
			}

			reduceOpt.Set(false)
			disabledOpt.Set(false)
			lateDisabled.Set(false)
			h.SetWindowActive(true)
			hidden.Set(false)
			offscreen.Set(false)
			mounted.Set(true)
			h.Frame()

			info := h.MustAccessByRole(ui.RoleButton, "Hide Field")
			if !info.Expanded || !state.PeekRevealed() {
				t.Fatal("host visibility was lost when control returned")
			}
			drainCoverPacer(h)
			if h.FrameRequested() {
				h.Frame()
			}
			if spoilerScheduled(h) {
				t.Fatal("stale reveal animation resumed")
			}
		})
	}
}

func TestPixelCoverLargeDocumentStaysPaintOnlyAndConcealed(t *testing.T) {
	state := spoiler.NewState()
	secret := strings.Repeat("Concealed material for a long document.\n", 450)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(260), s.Height(120), s.Overflow(s.ScrollBoth)).Children(func() {
			ui.Column().Style(s.Width(1400)).Children(func() {
				spoiler.Text(state, secret, spoiler.Options{
					Label:   prop.Str("Field"),
					Width:   1400,
					Variant: spoiler.Pixel,
				})
			})
		})
	}, testkit.WithSize(270, 130), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	h.AssertBudget("pixel-large-doc-paint-only", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(240 * time.Millisecond)
	})
	if accessContainsSecret(h, secret) || state.PeekRevealed() || !spoilerScheduled(h) {
		t.Fatal("large Pixel spoiler did not stay concealed with ambient paint enabled")
	}
}

func TestPixelHoverFollowsPointerInRTL(t *testing.T) {
	state := spoiler.NewState()
	var el ui.Element
	h := testkit.New(t, func() {
		ui.Row().Direction(ui.RightToLeft).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			el = spoiler.Text(state, "Hidden", spoiler.Options{
				Width:   240,
				Variant: spoiler.Pixel,
			})
		})
	}, testkit.WithSize(260, 60), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	box := el.Bounds()
	x, y := int(box.X)+135, int(box.Y)+14
	h.MoveTo(ui.Point{X: float32(x - 60), Y: float32(y)})
	before := bytes.Clone(h.Image().Pix)
	h.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
	img := h.Image()
	change := func(center int) int {
		sum := 0
		for py := y - 6; py < y+6; py++ {
			for px := center - 8; px < center+8; px++ {
				i := img.PixOffset(px, py)
				sum += int(max(before[i], img.Pix[i]) - min(before[i], img.Pix[i]))
			}
		}
		return sum
	}
	if at, offset := change(x), change(x+32); at <= offset {
		t.Fatalf("hover intensity change at pointer = %d, at offset = %d", at, offset)
	}
}

func TestInitiallyHiddenAndOffscreenRevealStartsZeroAnimation(t *testing.T) {
	for _, tc := range []string{"initially_hidden", "initially_offscreen"} {
		t.Run(tc, func(t *testing.T) {
			state := spoiler.NewState()
			hidden := ui.NewSignal(tc == "initially_hidden")
			offscreen := ui.NewSignal(tc == "initially_offscreen")

			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(300), s.Height(100)).Children(func() {
					ui.Box().Style(s.Height(func() float32 {
						if offscreen.Get() {
							return 400
						}
						return 0
					}))
					ui.Box().Hidden(hidden).Children(func() {
						spoiler.Text(state, "Secret token", spoiler.Options{
							Label:   prop.Str("Field"),
							Variant: spoiler.Grain,
						})
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")

			if spoilerScheduled(h) {
				t.Fatalf("%s: initially unseen spoiler scheduled frames before reveal", tc)
			}

			// Programmatic SetRevealed(true) while never-seen hidden/offscreen must
			// update state cleanly without starting a window reveal frame loop.
			state.SetRevealed(true)
			h.Frame()
			if !state.PeekRevealed() {
				t.Fatalf("%s: SetRevealed(true) did not persist", tc)
			}
			if spoilerScheduled(h) {
				t.Fatalf("%s: SetRevealed(true) on unseen spoiler started animation/frame loop (anim=%v frameReq=%v timers=%d)",
					tc, h.Animating(), h.FrameRequested(), h.Timers())
			}

			// Bringing the spoiler into view later must show the already-revealed
			// state at rest without resuming a stale reveal animation.
			hidden.Set(false)
			offscreen.Set(false)
			h.Frame()
			info := h.MustAccessByRole(ui.RoleButton, "Hide Field")
			if !info.Expanded || info.Description != "Secret token" {
				t.Fatalf("%s: revealed state lost on becoming visible: expanded=%v desc=%q", tc, info.Expanded, info.Description)
			}
			drainCoverPacer(h)
			if h.FrameRequested() {
				h.Frame()
			}
			if spoilerScheduled(h) {
				t.Fatalf("%s: stale reveal animation resumed after becoming visible", tc)
			}
		})
	}
}

func TestRevealRippleOriginMatchesTranslatedAncestor(t *testing.T) {
	// Compare a mid-reveal snapshot of the spoiler's body when positioned at
	// screen (40, 20) via layout offset vs via a s.Translate(40, 20) pose,
	// clicking the exact same visual point (40+140, 20+14):
	// - With WindowToLocal, both resolve to local x=140 and match closely.
	// - With LayoutBounds subtraction, the translated pose would shift the
	//   ripple origin by +40px to local x=180.
	runCase := func(usePose bool, localClickX float32, step time.Duration) []byte {
		state := spoiler.NewState()
		var el ui.Element
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				var wrapAttr s.Attr
				if usePose {
					wrapAttr = s.Translate(40, 20)
				} else {
					wrapAttr = s.Of(s.MarginLeft(40), s.MarginTop(20))
				}
				ui.Box().Style(wrapAttr).Children(func() {
					el = spoiler.Text(state, "Translated ripple check", spoiler.Options{
						Label:   prop.Str("Secret"),
						Width:   240,
						Variant: spoiler.Pixel,
					})
				})
			})
		}, testkit.WithSize(340, 120), testkit.WithMode(theme.AppearanceDark))
		h.SetLocale("en")

		box := el.Bounds()
		h.ClickAt(ui.Point{X: box.X + localClickX, Y: box.Y + box.H/2})
		h.MoveTo(ui.Point{X: 335, Y: 115})
		h.Advance(step)

		img := h.Image()
		x0, y0 := int(box.X), int(box.Y)
		w, hh := int(box.W)-32, int(box.H)
		out := make([]byte, 0, w*hh*4)
		for y := y0; y < y0+hh; y++ {
			for x := x0; x < x0+w; x++ {
				px := img.RGBAAt(x, y)
				out = append(out, px.R, px.G, px.B, px.A)
			}
		}
		return out
	}

	diffSum := func(a, b []byte) int {
		n := min(len(a), len(b))
		sum := 0
		for i := range n {
			if a[i] > b[i] {
				sum += int(a[i] - b[i])
			} else {
				sum += int(b[i] - a[i])
			}
		}
		return sum
	}

	for _, step := range []time.Duration{80 * time.Millisecond, 210 * time.Millisecond} {
		layoutSame := runCase(false, 140, step)
		poseSame := runCase(true, 140, step)
		layoutShifted := runCase(false, 180, step)

		sameDiff := diffSum(layoutSame, poseSame)
		shiftedDiff := diffSum(layoutSame, layoutShifted)
		if shiftedDiff == 0 {
			t.Fatalf("step=%v: control check failed (+40px shifted click produced zero diff)", step)
		}
		if sameDiff*10 >= shiftedDiff {
			t.Fatalf("step=%v: translated ancestor shifted mid-reveal ripple origin: sameDiff=%d, shifted(+40px)Diff=%d",
				step, sameDiff, shiftedDiff)
		}
	}
}

func TestVeilCoverLargeDocumentStaysPaintOnlyAndConcealed(t *testing.T) {
	state := spoiler.NewState()
	secret := strings.Repeat("Concealed veil material for a long document.\n", 450)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(260), s.Height(120), s.Overflow(s.ScrollBoth)).Children(func() {
			ui.Column().Style(s.Width(240)).Children(func() {
				spoiler.Text(state, secret, spoiler.Options{
					Label:   prop.Str("Field"),
					Width:   240,
					Variant: spoiler.Veil,
				})
			})
		})
	}, testkit.WithSize(270, 130), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	h.AssertBudget("veil-large-doc-paint-only", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(240 * time.Millisecond)
	})
	if accessContainsSecret(h, secret) || state.PeekRevealed() || !spoilerScheduled(h) {
		t.Fatal("large Veil spoiler did not stay concealed with ambient paint enabled")
	}
}

func variantName(v spoiler.Variant) string {
	switch v {
	case spoiler.Veil:
		return "veil"
	case spoiler.Pixel:
		return "pixel"
	default:
		return "grain"
	}
}

func boolLabel(prefix string, v bool) string {
	if v {
		return prefix + "=true"
	}
	return prefix + "=false"
}
