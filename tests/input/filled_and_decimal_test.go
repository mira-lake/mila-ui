package input_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInputFilledDistinctFromOutlinedAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			vOut := ui.NewSignal("")
			vFill := ui.NewSignal("")
			var outEl, fillEl *ui.TextInputElement

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
					outEl = input.Input(vOut, input.Options{Label: prop.Str("Outlined"), Appearance: input.Outlined})
					fillEl = input.Input(vFill, input.Options{Label: prop.Str("Filled"), Appearance: input.Filled})
				})
			}, testkit.WithSize(340, 180), testkit.WithMode(mode))

			h.Frame()
			img := h.Image()
			outRect, fillRect := outEl.Bounds(), fillEl.Bounds()

			outBg := img.RGBAAt(int(outRect.X+outRect.W-10), int(outRect.Y+outRect.H/2))
			fillBg := img.RGBAAt(int(fillRect.X+fillRect.W-10), int(fillRect.Y+fillRect.H/2))
			if outBg == fillBg {
				t.Fatalf("mode=%s InputFilled interior (%v) matched InputOutlined (%v)", mode, fillBg, outBg)
			}

			outTop := img.RGBAAt(int(outRect.X+outRect.W/2), int(outRect.Y-1))
			fillTop := img.RGBAAt(int(fillRect.X+fillRect.W/2), int(fillRect.Y-1))
			if outTop == fillTop {
				t.Fatalf("mode=%s InputFilled resting top edge (%v) matched InputOutlined (%v)", mode, fillTop, outTop)
			}
		})
	}
}

func TestDecimalInputRendersVectorStepperButtons(t *testing.T) {
	val := ui.NewSignal("1.50")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			input.DecimalInput(val, input.DecimalInputOptions{
				Label: prop.Str("Amount"),
				Step:  "0.25",
			})
		})
	}, testkit.WithSize(320, 120))
	h.SetLocale("en")
	h.Frame()
	img := h.Image()

	for _, name := range []string{"Decrease", "Increase"} {
		btn, ok := h.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("missing %s stepper button", name)
		}
		if btn.Bounds.W <= 0 || btn.Bounds.H <= 0 {
			t.Fatalf("%s button has empty bounds %+v", name, btn.Bounds)
		}
		bg := img.RGBAAt(int(btn.Bounds.X+2), int(btn.Bounds.Y+2))
		inkPixels := 0
		for y := int(btn.Bounds.Y + 4); y < int(btn.Bounds.Y+btn.Bounds.H-4); y++ {
			for x := int(btn.Bounds.X + 4); x < int(btn.Bounds.X+btn.Bounds.W-4); x++ {
				if img.RGBAAt(x, y) != bg {
					inkPixels++
				}
			}
		}
		if inkPixels < 8 {
			t.Fatalf("%s stepper button missing rendered vector icon (inkPixels=%d)", name, inkPixels)
		}
	}

	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != "1.75" {
		t.Fatalf("Increase stepped value to %q, want 1.75", val.Peek())
	}
	if err := h.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != "1.50" {
		t.Fatalf("Decrease stepped value to %q, want 1.50", val.Peek())
	}
}

func TestDecimalInputFirstFrameDisplayBlurStepLocaleAndFocusRing(t *testing.T) {
	t.Run("blur normalization and stepping update display on first frame", func(t *testing.T) {
		val := ui.NewSignal("0.10")
		var changes []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				input.DecimalInput(val, input.DecimalInputOptions{
					Label: prop.Str("Amount"), Min: "0.00", Max: "1.00", Step: "0.05",
				}).OnChange(func() { changes = append(changes, val.Peek()) })
				ui.Button("Other")
			})
		}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		ed, ok := h.AccessByRole(ui.RoleTextField, "Amount")
		if !ok {
			t.Fatal("inner editor missing Label from DecimalInputOptions")
		}
		h.ClickAt(ui.Point{X: ed.Bounds.X + 10, Y: ed.Bounds.Y + 10})

		// Typing a valid non-canonical decimal and blurring via Tab must format
		// on the first frame without waiting for an extra frame.
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("0.2")
		h.Key(0, ui.KeyTab)
		if h.Animating() {
			t.Fatal("blur normalization left an unexpected animation")
		}
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.20" || val.Peek() != "0.20" {
			t.Fatalf("blur normalization lagged: editor=%q value=%q", ed.Value, val.Peek())
		}

		// Empty edit restores last canonical value on first blur frame.
		h.ClickAt(ui.Point{X: ed.Bounds.X + 10, Y: ed.Bounds.Y + 10})
		h.Key(ui.Ctrl, ui.KeyA)
		h.Key(0, ui.KeyBackspace)
		h.Key(0, ui.KeyTab)
		if h.Animating() {
			t.Fatal("empty-blur restore left an unexpected animation")
		}
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.20" || val.Peek() != "0.20" {
			t.Fatalf("empty blur did not restore on first frame: editor=%q value=%q", ed.Value, val.Peek())
		}

		// Keyboard stepping updates display immediately on the same frame.
		h.ClickAt(ui.Point{X: ed.Bounds.X + 10, Y: ed.Bounds.Y + 10})
		h.Key(0, ui.KeyUp)
		if h.Animating() {
			t.Fatal("KeyUp step left an unexpected animation")
		}
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.25" || val.Peek() != "0.25" {
			t.Fatalf("KeyUp step lagged: editor=%q value=%q", ed.Value, val.Peek())
		}

		// Stepper button click updates display immediately without extra frame.
		if err := h.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		if h.Animating() {
			t.Fatal("Increase click left an unexpected animation")
		}
		ed, _ = h.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.30" || val.Peek() != "0.30" {
			t.Fatalf("Increase click lagged: editor=%q value=%q", ed.Value, val.Peek())
		}
		if len(changes) != 3 {
			t.Fatalf("changes = %v, want 3 entries", changes)
		}
	})

	t.Run("zh-Hans stepper labels", func(t *testing.T) {
		val := ui.NewSignal("1.00")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
				input.DecimalInput(val, input.DecimalInputOptions{Label: prop.Str("金额"), Step: "0.50"})
			})
		}, testkit.WithSize(320, 120))
		h.SetLocale("zh-Hans")
		if _, ok := h.AccessByRole(ui.RoleButton, "减少"); !ok {
			t.Fatal("missing zh-Hans decrease button label")
		}
		if _, ok := h.AccessByRole(ui.RoleButton, "增加"); !ok {
			t.Fatal("missing zh-Hans increase button label")
		}
		if err := h.Click("增加"); err != nil {
			t.Fatal(err)
		}
		if val.Peek() != "1.50" {
			t.Fatalf("zh-Hans Increase stepped to %q, want 1.50", val.Peek())
		}
	})

	t.Run("outer focus ring on valid and invalid states", func(t *testing.T) {
		val := ui.NewSignal("1.00")
		var frameEl ui.Element
		h := testkit.New(t, func() {
			toks := theme.TokensOf()
			ui.Column().Style(
				s.Size(s.Fill),
				s.Padding(24),
				s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
			).Children(func() {
				frameEl = input.DecimalInput(val, input.DecimalInputOptions{
					Label: prop.Str("Amount"), Min: "0.00", Max: "5.00", Step: "0.50",
				})
			})
		}, testkit.WithSize(360, 140), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")
		h.Frame()

		tok := h.Tokens().Peek()
		frameRect := frameEl.Bounds()
		ed, ok := h.AccessByRole(ui.RoleTextField, "Amount")
		if !ok {
			t.Fatal("missing Amount editor")
		}
		h.ClickAt(ui.Point{X: ed.Bounds.X + 10, Y: ed.Bounds.Y + 10})
		h.Frame()

		hasOuterColor := func(want s.Color) bool {
			img := h.Image()
			target := color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}
			midX := int(frameRect.X + frameRect.W/2)
			for dy := 1; dy <= 6; dy++ {
				y := int(frameRect.Y) - dy
				if y >= 0 && img.RGBAAt(midX, y) == target {
					return true
				}
			}
			return false
		}
		if !hasOuterColor(tok.Focus.Ring) {
			t.Fatalf("focused DecimalInput missing outer focus ring %v above %+v", tok.Focus.Ring, frameRect)
		}
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("abc")
		h.Frame()
		if !hasOuterColor(tok.Focus.InvalidRing) {
			t.Fatalf("invalid focused DecimalInput missing outer invalid focus ring %v above %+v", tok.Focus.InvalidRing, frameRect)
		}
	})
}

func TestInputFilledReadOnlyKeepsVisibleControlBorderAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			vInput := ui.NewSignal("Alpha")
			vFloatNotch := ui.NewSignal("Beta")
			vFloatInside := ui.NewSignal("Gamma")
			vNumber := ui.NewSignal("42")
			var inputEl, floatNotchEl, floatInsideEl, numberEl *ui.TextInputElement

			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(16),
					s.Gap(16),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					inputEl = input.Input(vInput, input.Options{
						Label:      prop.Str("ReadOnlyInput"),
						Appearance: input.Filled,
						ReadOnly:   prop.True,
					})
					floatNotchEl = input.FloatInput(vFloatNotch, input.FloatOptions{
						Label:      prop.Str("ReadOnlyNotch"),
						Appearance: input.Filled,
						Style:      input.FloatNotch,
						ReadOnly:   prop.True,
					})
					floatInsideEl = input.FloatInput(vFloatInside, input.FloatOptions{
						Label:      prop.Str("ReadOnlyInside"),
						Appearance: input.Filled,
						Style:      input.FloatInside,
						ReadOnly:   prop.True,
					})
					numberEl = input.NumberInput(vNumber, input.NumberOptions{
						Label:      prop.Str("ReadOnlyNumber"),
						Appearance: input.Filled,
						ReadOnly:   prop.True,
					})
				})
			}, testkit.WithSize(360, 320), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.Frame()

			tok := h.Tokens().Peek()
			compositeFill := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
			wantFill := color.RGBA{R: compositeFill.R, G: compositeFill.G, B: compositeFill.B, A: 255}
			compositeEdge := theme.Composite(tok.Disabled.Border, compositeFill)
			wantEdge := color.RGBA{R: compositeEdge.R, G: compositeEdge.G, B: compositeEdge.B, A: 255}
			img := h.Image()

			for _, tc := range []struct {
				name string
				rect ui.Rect
			}{
				{"Input", inputEl.Bounds()},
				{"FloatInput(Notch)", floatNotchEl.Bounds()},
				{"FloatInput(Inside)", floatInsideEl.Bounds()},
				{"NumberInput", numberEl.Bounds()},
			} {
				midX := int(tc.rect.X + tc.rect.W/2)
				foundBorder := false
				for dy := -2; dy <= 14; dy++ {
					y := int(tc.rect.Y+tc.rect.H) + dy
					if y >= 0 && y < img.Bounds().Max.Y && img.RGBAAt(midX, y) == wantEdge {
						foundBorder = true
						break
					}
				}
				if !foundBorder {
					t.Fatalf("mode=%s %s (InputFilled+ReadOnly) missing quiet border %v near bottom of %+v", mode, tc.name, wantEdge, tc.rect)
				}

				bg := img.RGBAAt(int(tc.rect.X+tc.rect.W-12), int(tc.rect.Y+tc.rect.H/2))
				if bg != wantFill {
					t.Fatalf("mode=%s %s (InputFilled+ReadOnly) interior = %v, want quiet disabled surface %v", mode, tc.name, bg, wantFill)
				}
			}
		})
	}
}
