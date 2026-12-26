package spoiler_test

import (
	"bytes"
	"fmt"
	"image/color"
	"reflect"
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

func stateRetainedStringBytes(st *spoiler.State) int {
	if st == nil {
		return 0
	}
	v := reflect.ValueOf(st).Elem()
	total := 0
	for i := range v.NumField() {
		f := v.Field(i)
		if f.Kind() == reflect.String {
			total += f.Len()
		}
	}
	return total
}

func TestSpoilerStaleSpaceAndPostResetPointerCannotRevealReplacement(t *testing.T) {
	t.Run("space-held-across-value-replacement", func(t *testing.T) {
		state := spoiler.NewState()
		value := ui.NewSignal("initial-secret")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Field")}).Key("field")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		if !h.Focused("Show Field") {
			t.Fatal("spoiler did not take focus")
		}
		h.KeyPress(0, ui.KeySpace)
		value.Set("replacement-secret")
		h.Frame()
		h.KeyRelease(0, ui.KeySpace)
		if state.PeekRevealed() || accessContainsSecret(h, "replacement-secret") {
			t.Fatal("Space release after value replacement disclosed the new text")
		}

		h.Key(0, ui.KeySpace)
		if !state.PeekRevealed() || !accessContainsSecret(h, "replacement-secret") {
			t.Fatal("fresh Space press after rejected gesture did not reveal")
		}
	})

	t.Run("space-held-across-reset", func(t *testing.T) {
		state := spoiler.NewState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				spoiler.Text(state, "initial-secret", spoiler.Options{Label: prop.Str("Field")}).Key("field")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.KeyPress(0, ui.KeySpace)
		state.Reset()
		h.Frame()
		h.KeyRelease(0, ui.KeySpace)
		if state.PeekRevealed() || accessContainsSecret(h, "initial-secret") {
			t.Fatal("Space release after Reset disclosed the concealed text")
		}

		h.Key(0, ui.KeySpace)
		if !state.PeekRevealed() || !accessContainsSecret(h, "initial-secret") {
			t.Fatal("fresh Space press after Reset did not reveal")
		}
	})

	t.Run("concealed-reset-then-pointer-across-value-replacement", func(t *testing.T) {
		state := spoiler.NewState()
		value := ui.NewSignal("initial-secret")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Field")}).Key("field")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		state.Reset()
		h.SettleFrames(3)
		pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Show Field"))
		h.PressButton(pt, 0, 1)
		value.Set("replacement-secret")
		h.Frame()
		h.ReleaseButton(pt, 0)
		if state.PeekRevealed() || accessContainsSecret(h, "replacement-secret") {
			t.Fatal("pointer release after concealed Reset and value replacement disclosed new text")
		}

		h.ClickAt(pt)
		if !state.PeekRevealed() || !accessContainsSecret(h, "replacement-secret") {
			t.Fatal("fresh click after rejected post-reset replacement did not reveal")
		}
	})
}

func TestSpoilerSecondaryAndMiddleButtonCaptureTransferBlocked(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			stateA := spoiler.NewState()
			stateB := spoiler.NewState()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
					spoiler.Text(stateA, "secret-alpha", spoiler.Options{Label: prop.Str("Alpha")}).Key("a")
					spoiler.Text(stateB, "secret-beta", spoiler.Options{Label: prop.Str("Beta")}).Key("b")
				})
			}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			pa := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Show Alpha"))
			pb := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Show Beta"))

			h.PressButton(pa, 0, 1)
			h.PressButton(pb, btn, 1)
			h.ReleaseButton(pb, 0)
			h.ReleaseButton(pb, btn)
			if stateA.PeekRevealed() || stateB.PeekRevealed() ||
				accessContainsSecret(h, "secret-alpha") || accessContainsSecret(h, "secret-beta") {
				t.Fatalf("button=%d capture transfer disclosed a spoiler: A=%v B=%v", btn, stateA.PeekRevealed(), stateB.PeekRevealed())
			}

			h.ClickAt(pb)
			if !stateB.PeekRevealed() || !accessContainsSecret(h, "secret-beta") {
				t.Fatalf("button=%d: subsequent normal click on Beta did not reveal", btn)
			}
		})
	}
}

func TestSpoilerEscapeHostHideAndFocusLossCancelInFlightPress(t *testing.T) {
	t.Run("concealed-space-then-escape-then-release", func(t *testing.T) {
		state := spoiler.NewState()
		escapes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
				spoiler.Text(state, "secret-token", spoiler.Options{Label: prop.Str("Token")}).Key("tok")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.KeyPress(0, ui.KeySpace)
		h.Key(0, ui.KeyEscape)
		if escapes != 1 {
			t.Fatalf("concealed Escape did not reach host shortcut: escapes=%d", escapes)
		}
		h.KeyRelease(0, ui.KeySpace)
		if state.PeekRevealed() || accessContainsSecret(h, "secret-token") {
			t.Fatal("releasing Space after Escape on concealed spoiler disclosed the secret")
		}
	})

	t.Run("concealed-pointer-then-escape-then-release", func(t *testing.T) {
		state := spoiler.NewState()
		escapes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
				spoiler.Text(state, "secret-token", spoiler.Options{Label: prop.Str("Token")}).Key("tok")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Show Token"))
		h.PressButton(pt, 0, 1)
		h.Key(0, ui.KeyEscape)
		if escapes != 1 {
			t.Fatalf("concealed Escape did not reach host shortcut: escapes=%d", escapes)
		}
		h.ReleaseButton(pt, 0)
		if state.PeekRevealed() || accessContainsSecret(h, "secret-token") {
			t.Fatal("releasing pointer after Escape on concealed spoiler disclosed the secret")
		}
	})

	t.Run("revealed-space-then-escape-then-release", func(t *testing.T) {
		state := spoiler.NewState()
		state.SetRevealed(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				spoiler.Text(state, "secret-token", spoiler.Options{Label: prop.Str("Token")}).Key("tok")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.KeyPress(0, ui.KeySpace)
		h.Key(0, ui.KeyEscape)
		if state.PeekRevealed() {
			t.Fatal("Escape did not conceal revealed spoiler")
		}
		h.KeyRelease(0, ui.KeySpace)
		if state.PeekRevealed() || accessContainsSecret(h, "secret-token") {
			t.Fatal("releasing Space after Escape re-revealed the spoiler")
		}
	})

	t.Run("revealed-pointer-then-escape-then-release", func(t *testing.T) {
		state := spoiler.NewState()
		state.SetRevealed(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				spoiler.Text(state, "secret-token", spoiler.Options{Label: prop.Str("Token")}).Key("tok")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Hide Token"))
		h.PressButton(pt, 0, 1)
		h.Key(0, ui.KeyEscape)
		if state.PeekRevealed() {
			t.Fatal("Escape did not conceal revealed spoiler")
		}
		h.ReleaseButton(pt, 0)
		if state.PeekRevealed() || accessContainsSecret(h, "secret-token") {
			t.Fatal("releasing pointer after Escape re-revealed the spoiler")
		}
	})

	t.Run("revealed-pointer-then-host-conceal-then-release", func(t *testing.T) {
		state := spoiler.NewState()
		state.SetRevealed(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				spoiler.Text(state, "secret-token", spoiler.Options{Label: prop.Str("Token")}).Key("tok")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Hide Token"))
		h.PressButton(pt, 0, 1)
		state.SetRevealed(false)
		h.Frame()
		h.ReleaseButton(pt, 0)
		if state.PeekRevealed() || accessContainsSecret(h, "secret-token") {
			t.Fatal("releasing pointer after host SetRevealed(false) re-revealed the spoiler")
		}
	})

	t.Run("concealed-pointer-then-host-conceal-then-release", func(t *testing.T) {
		state := spoiler.NewState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				spoiler.Text(state, "secret-token", spoiler.Options{Label: prop.Str("Token")}).Key("tok")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Show Token"))
		h.PressButton(pt, 0, 1)
		state.SetRevealed(false)
		h.ReleaseButton(pt, 0)
		if state.PeekRevealed() || accessContainsSecret(h, "secret-token") {
			t.Fatal("releasing pointer after explicit host SetRevealed(false) revealed the spoiler")
		}
	})

	t.Run("pointer-then-tab-focus-loss-then-release", func(t *testing.T) {
		state := spoiler.NewState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				spoiler.Text(state, "secret-token", spoiler.Options{Label: prop.Str("Token")}).Key("tok")
				ui.Button("Next")
			})
		}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Show Token"))
		h.PressButton(pt, 0, 1)
		h.Key(0, ui.KeyTab)
		if !h.Focused("Next") {
			t.Fatal("Tab did not move focus to Next button")
		}
		h.ReleaseButton(pt, 0)
		if state.PeekRevealed() || accessContainsSecret(h, "secret-token") {
			t.Fatal("releasing pointer after Tab moved focus away revealed the spoiler")
		}

		h.ClickAt(pt)
		if !state.PeekRevealed() {
			t.Fatal("fresh click after canceled press did not reveal")
		}
	})
}

func TestSpoilerEnterRepeatDoesNotRevealAfterReplaceOrReset(t *testing.T) {
	t.Run("after-value-replacement", func(t *testing.T) {
		state := spoiler.NewState()
		value := ui.NewSignal("initial-secret")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Field")}).Key("field")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		if !state.PeekRevealed() {
			t.Fatal("initial Enter did not reveal")
		}
		value.Set("replacement-secret")
		h.Frame()
		if state.PeekRevealed() {
			t.Fatal("value replacement did not conceal")
		}
		h.KeyRepeat(0, ui.KeyEnter)
		if state.PeekRevealed() || accessContainsSecret(h, "replacement-secret") {
			t.Fatal("repeated Enter disclosed replacement value")
		}

		h.Key(0, ui.KeyEnter)
		if !state.PeekRevealed() || !accessContainsSecret(h, "replacement-secret") {
			t.Fatal("fresh Enter after rejected repeat did not reveal")
		}
	})

	t.Run("after-reset", func(t *testing.T) {
		state := spoiler.NewState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				spoiler.Text(state, "initial-secret", spoiler.Options{Label: prop.Str("Field")}).Key("field")
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		if !state.PeekRevealed() {
			t.Fatal("initial Enter did not reveal")
		}
		state.Reset()
		h.Frame()
		if state.PeekRevealed() {
			t.Fatal("Reset did not conceal")
		}
		h.KeyRepeat(0, ui.KeyEnter)
		if state.PeekRevealed() || accessContainsSecret(h, "initial-secret") {
			t.Fatal("repeated Enter re-disclosed reset value")
		}

		h.Key(0, ui.KeyEnter)
		if !state.PeekRevealed() || !accessContainsSecret(h, "initial-secret") {
			t.Fatal("fresh Enter after rejected repeat did not reveal")
		}
	})
}

func TestSpoilerStateResetReleasesObservedTextReference(t *testing.T) {
	const secret = "secret-14bytes"

	t.Run("revealed-reset", func(t *testing.T) {
		state := spoiler.NewState()
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				spoiler.Text(state, secret, spoiler.Options{Label: prop.Str("Token")})
			})
		}, testkit.WithSize(300, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Show Token")
		if !state.PeekRevealed() {
			t.Fatal("spoiler did not reveal")
		}
		state.Reset()
		h.Frame()
		if got := stateRetainedStringBytes(state); got != 0 {
			t.Fatalf("State retained %d string bytes after revealed Reset(), want 0", got)
		}
		mounted.Set(false)
		h.Frame()
		if got := stateRetainedStringBytes(state); got != 0 {
			t.Fatalf("State retained %d string bytes after unmount, want 0", got)
		}
	})

	t.Run("concealed-reset-and-window-activity", func(t *testing.T) {
		state := spoiler.NewState()
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				spoiler.Text(state, secret, spoiler.Options{Label: prop.Str("Token")})
			})
		}, testkit.WithSize(300, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		state.Reset()
		h.Frame()
		h.SetWindowActive(false)
		h.Frame()
		h.SetWindowActive(true)
		h.Frame()
		if got := stateRetainedStringBytes(state); got != 0 {
			t.Fatalf("State retained %d string bytes after concealed Reset() and window activity change, want 0", got)
		}
		mounted.Set(false)
		h.Frame()
		if got := stateRetainedStringBytes(state); got != 0 {
			t.Fatalf("State retained %d string bytes after unmount, want 0", got)
		}
	})

	t.Run("remount-preserves-same-value-and-conceals-replaced-value", func(t *testing.T) {
		state := spoiler.NewState()
		mounted := ui.NewSignal(true)
		value := ui.NewSignal("secret-alpha")
		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Token")})
			})
		}, testkit.WithSize(300, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Show Token")
		mounted.Set(false)
		h.Frame()
		mounted.Set(true)
		h.Frame()
		if !state.PeekRevealed() {
			t.Fatal("remount with identical value lost revealed state")
		}

		mounted.Set(false)
		h.Frame()
		value.Set("secret-beta")
		mounted.Set(true)
		h.Frame()
		if state.PeekRevealed() || accessContainsSecret(h, "secret-beta") {
			t.Fatal("remount with different value kept prior revealed state")
		}
	})

	t.Run("same-batch-toggle-then-remount-different-value", func(t *testing.T) {
		state := spoiler.NewState()
		mounted := ui.NewSignal(true)
		value := ui.NewSignal("secret-alpha")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				ui.Show(mounted, func() {
					spoiler.Text(state, value, spoiler.Options{Label: prop.Str("Token")})
				})
				ui.Button("Bounce").OnClick(func() {
					state.SetRevealed(false)
					state.SetRevealed(true)
				})
			})
		}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustClick("Show Token")
		if !state.PeekRevealed() {
			t.Fatal("spoiler did not reveal initially")
		}
		h.MustClick("Bounce")
		h.Frame()

		mounted.Set(false)
		h.Frame()
		value.Set("secret-beta")
		mounted.Set(true)
		h.Frame()

		info := h.MustAccessByRole(ui.RoleButton, "Show Token")
		if state.PeekRevealed() || info.Expanded || accessContainsSecret(h, "secret-beta") {
			t.Fatalf("same-batch false/true toggle lost observed value identity across remount: revealed=%v info=%+v",
				state.PeekRevealed(), info)
		}
	})
}

func TestGrainLongDocumentCoversScrolledTailBands(t *testing.T) {
	state := spoiler.NewState()
	secret := strings.Repeat("Secret line\n", 1000)
	var sp ui.Element
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(240), s.Height(120),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			s.Overflow(s.ScrollBoth),
		).Scrollbars(false).Children(func() {
			ui.Column().Style(s.Width(240)).Children(func() {
				sp = spoiler.Text(state, secret, spoiler.Options{
					Label:   prop.Str("Long"),
					Variant: spoiler.Grain,
					Width:   240,
				})
			})
		})
	}, testkit.WithSize(300, 160), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	// Scroll to roughly line 925 (925 * 20 DIP = 18500 DIP) and move pointer outside the spoiler.
	h.Scroll(ui.Point{X: 120, Y: 60}, 0, 18500)
	h.MoveTo(ui.Point{X: 295, Y: 155})
	h.SettleFrames(2)

	if sp.Bounds().Y > -16500 {
		t.Fatalf("did not scroll past line 825: spoiler bounds=%+v", sp.Bounds())
	}

	tok := h.Tokens().Peek()
	bg := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}
	img := h.Image()
	nonBg := 0
	for y := 8; y < 112; y++ {
		for x := 12; x < 180; x++ {
			if img.RGBAAt(x, y) != bg {
				nonBg++
			}
		}
	}
	if nonBg < 100 {
		t.Fatalf("Grain cover painted only %d non-background pixels at scrolled tail (bounds=%+v)", nonBg, sp.Bounds())
	}
	if accessContainsSecret(h, "Secret line") || state.PeekRevealed() {
		t.Fatal("scrolled Grain cover disclosed its concealed text")
	}
	h.AssertBudget("grain-tail-paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(120 * time.Millisecond)
	})
}

func TestVeilAmbientPaintAllocs(t *testing.T) {
	for _, lines := range []int{1, 6, 20} {
		t.Run(fmt.Sprintf("lines=%d", lines), func(t *testing.T) {
			state := spoiler.NewState()
			secret := strings.Repeat("Concealed veil line\n", lines)
			secret = strings.TrimSuffix(secret, "\n")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Padding(8)).Children(func() {
					spoiler.Text(state, secret, spoiler.Options{
						Label:   prop.Str("Veil"),
						Variant: spoiler.Veil,
						Width:   240,
					})
				})
			}, testkit.WithSize(300, float32(lines*20+40)), testkit.WithMode(theme.AppearanceDark))
			h.SetLocale("en")
			h.SettleFrames(2)
			h.Advance(90 * time.Millisecond)

			allocs := testing.AllocsPerRun(10, func() {
				h.Advance(90 * time.Millisecond)
			})
			t.Logf("Veil lines=%d allocs per 90ms advance = %.1f", lines, allocs)
			// Verify steady concealed cover stays well below per-line stops+gradient explosion.
			if lines == 20 && allocs > 80 {
				t.Fatalf("Veil lines=20 allocs per 90ms = %.1f, want <= 80", allocs)
			}
		})
	}
}

func TestSpoilerPointerMoveSkipsRepaintWhenRevealedOrNonPointerVariant(t *testing.T) {
	t.Run("grain-hidden-ignores-pointer-move", func(t *testing.T) {
		var st spoiler.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				spoiler.Text(&st, "sk-live-secret-token", spoiler.Options{
					Label:   prop.Str("API key"),
					Variant: spoiler.Grain,
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		btn := h.MustAccessByRole(ui.RoleButton, "Show API key")
		p1 := ui.Point{X: btn.Bounds.X + 20, Y: btn.Bounds.Y + btn.Bounds.H/2}
		p2 := ui.Point{X: btn.Bounds.X + 25, Y: btn.Bounds.Y + btn.Bounds.H/2}
		h.MoveTo(p1)
		h.Frame()

		before := h.Stats()
		h.MoveTo(p2)
		h.Frame()
		if painted := h.Stats().Painted - before.Painted; painted != 0 {
			t.Fatalf("Grain spoiler repainted on pointer move within bounds: painted=%d", painted)
		}
	})

	t.Run("pixel-revealed-ignores-pointer-move", func(t *testing.T) {
		var st spoiler.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				spoiler.Text(&st, "sk-live-secret-token", spoiler.Options{
					Label:   prop.Str("API key"),
					Variant: spoiler.Pixel,
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)
		h.MustClick("Show API key")
		h.SettleMotion(time.Second)

		btn := h.MustAccessByRole(ui.RoleButton, "Hide API key")
		p1 := ui.Point{X: btn.Bounds.X + 20, Y: btn.Bounds.Y + btn.Bounds.H/2}
		p2 := ui.Point{X: btn.Bounds.X + 25, Y: btn.Bounds.Y + btn.Bounds.H/2}
		h.MoveTo(p1)
		h.Frame()

		before := h.Stats()
		h.MoveTo(p2)
		h.Frame()
		if painted := h.Stats().Painted - before.Painted; painted != 0 {
			t.Fatalf("revealed Pixel spoiler repainted on pointer move: painted=%d", painted)
		}
	})
}

func TestGrainScrollStabilityAndEquality(t *testing.T) {
	t.Run("glyph-independence-at-scrolled-tail", func(t *testing.T) {
		// Ensure concealed pixels at scrolled position do not depend on concealed text glyphs.
		run := func(lineText string) []byte {
			state := spoiler.NewState()
			secret := strings.Repeat(lineText+"\n", 950)
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(260), s.Height(120)).Children(func() {
					spoiler.Text(state, secret, spoiler.Options{
						Label:   prop.Str("Long"),
						Variant: spoiler.Grain,
						Width:   240,
					})
				})
			}, testkit.WithSize(260, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Scroll(ui.Point{X: 120, Y: 60}, 0, 18000)
			h.MoveTo(ui.Point{X: 0, Y: 0})
			h.SettleFrames(2)
			out := bytes.Clone(h.Image().Pix)
			h.Close()
			return out
		}
		if !bytes.Equal(run("alpha-secret-token"), run("bravo-other-secret")) {
			t.Fatal("scrolled Grain cover pixels depended on concealed glyphs")
		}
	})

	t.Run("adjacent-scroll-offsets-keep-shared-full-bands-identical", func(t *testing.T) {
		captureAt := func(scrollY float32) []byte {
			state := spoiler.NewState()
			secret := strings.Repeat("Secret line\n", 1000)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(
					s.Width(240), s.Height(120),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Overflow(s.ScrollBoth),
				).Scrollbars(false).Children(func() {
					ui.Column().Style(s.Width(240)).Children(func() {
						spoiler.Text(state, secret, spoiler.Options{
							Label:   prop.Str("Long"),
							Variant: spoiler.Grain,
							Width:   240,
						})
					})
				})
			}, testkit.WithSize(300, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Scroll(ui.Point{X: 120, Y: 60}, 0, scrollY)
			h.MoveTo(ui.Point{X: 295, Y: 155})
			h.SettleFrames(2)
			// Crop the interior full bands (y=20..100 at scrollY=7 corresponds to y=19..99 at scrollY=8).
			img := h.Image()
			yStart := 20
			if scrollY == 8 {
				yStart = 19
			}
			var out []byte
			for y := yStart; y < yStart+80; y++ {
				for x := 8; x < 200; x++ {
					p := img.RGBAAt(x, y)
					out = append(out, p.R, p.G, p.B, p.A)
				}
			}
			h.Close()
			return out
		}
		at7 := captureAt(7)
		at8 := captureAt(8)
		if !bytes.Equal(at7, at8) {
			t.Fatal("scrolling Grain by 1 DIP across a band boundary altered specks on shared full bands")
		}
	})
}

func TestSpoilerHostHoverAndPointerMoveDoNotBreakCover(t *testing.T) {
	t.Run("host-on-hover-does-not-stick-cover-highlight", func(t *testing.T) {
		state := spoiler.NewState()
		hostHovered := false
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Column().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(16),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				spoiler.Text(state, "secret-token", spoiler.Options{
					Label:   prop.Str("Token"),
					Variant: spoiler.Grain,
				}).OnHover(func(in bool) {
					hostHovered = in
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MoveTo(ui.Point{X: 310, Y: 110})
		h.SettleFrames(2)
		resting := bytes.Clone(h.Image().Pix)

		pt := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Show Token"))
		h.MoveTo(pt)
		h.SettleFrames(2)
		if !hostHovered {
			t.Fatal("caller OnHover(true) was not delivered")
		}
		h.MoveTo(ui.Point{X: 310, Y: 110})
		h.SettleFrames(2)
		if hostHovered {
			t.Fatal("caller OnHover(false) was not delivered")
		}
		if !bytes.Equal(resting, h.Image().Pix) {
			t.Fatal("cover stayed highlighted after pointer left when caller chained OnHover")
		}
	})

	t.Run("host-on-pointer-move-does-not-break-pixel-tracking", func(t *testing.T) {
		state := spoiler.NewState()
		var el ui.Element
		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				el = spoiler.Text(state, "Hidden pixel value", spoiler.Options{
					Width:   240,
					Variant: spoiler.Pixel,
				}).OnPointerMove(func(float32, float32) {})
			})
		}, testkit.WithSize(280, 80), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		box := el.Bounds()
		y := int(box.Y + box.H/2)
		h.MoveTo(ui.Point{X: box.X + 30, Y: float32(y)})
		h.Frame()
		before := bytes.Clone(h.Image().Pix)
		h.MoveTo(ui.Point{X: box.X + 120, Y: float32(y)})
		h.Frame()
		if bytes.Equal(before, h.Image().Pix) {
			t.Fatal("chaining OnPointerMove on returned element disabled Pixel pointer glow tracking")
		}
	})
}
