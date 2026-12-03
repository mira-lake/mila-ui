package input_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInputFilledDistinctFromOutlinedAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			vOut, vFill := "", ""
			var outRect, fillRect ui.Rect
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Padding(16).Gap(16).Children(func() {
					outRect = input.Input(c, &vOut, input.Options{Label: "Outlined", Appearance: input.InputOutlined}).Bounds()
					fillRect = input.Input(c, &vFill, input.Options{Label: "Filled", Appearance: input.InputFilled}).Bounds()
				})
			}, 340, 180)
			tt.Frame()
			img := tt.Image()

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
	val := "1.50"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(16).Children(func() {
			input.DecimalInput(c, &val, input.DecimalInputOptions{
				Label: "Amount",
				Step:  "0.25",
			})
		})
	}, 320, 120)
	tt.Frame()
	img := tt.Image()

	for _, name := range []string{"Decrease", "Increase"} {
		btn, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("missing %s stepper button", name)
		}
		if btn.Bounds.W <= 0 || btn.Bounds.H <= 0 {
			t.Fatalf("%s button has empty bounds %+v", name, btn.Bounds)
		}
		// Ensure vector icon strokes paint distinct foreground pixels inside the button bounds.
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

	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if val != "1.75" {
		t.Fatalf("Increase stepped value to %q, want 1.75", val)
	}
	if err := tt.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if val != "1.50" {
		t.Fatalf("Decrease stepped value to %q, want 1.50", val)
	}
}

func TestInputFilledReadOnlyKeepsVisibleControlBorderAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			wantEdge := color.RGBA{R: tok.Border.Control.R, G: tok.Border.Control.G, B: tok.Border.Control.B, A: 255}
			wantCanvas := color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 255}

			vInput := "Alpha"
			vFloatNotch := "Beta"
			vFloatInside := "Gamma"
			vNumber := "42"
			var inputRect, floatNotchRect, floatInsideRect, numberRect ui.Rect

			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(16).Gap(16).Children(func() {
					inputRect = input.Input(c, &vInput, input.Options{
						Label:      "ReadOnlyInput",
						Appearance: input.InputFilled,
						ReadOnly:   true,
					}).Bounds()
					floatNotchRect = input.FloatInput(c, &vFloatNotch, input.FloatOptions{
						Label:        "ReadOnlyNotch",
						Appearance:   input.InputFilled,
						Style:        input.FloatNotch,
						ReadOnly:     true,
						ReduceMotion: true,
					}).Bounds()
					floatInsideRect = input.FloatInput(c, &vFloatInside, input.FloatOptions{
						Label:        "ReadOnlyInside",
						Appearance:   input.InputFilled,
						Style:        input.FloatInside,
						ReadOnly:     true,
						ReduceMotion: true,
					}).Bounds()
					numberRect = input.NumberInput(c, &vNumber, input.NumberOptions{
						Label:      "ReadOnlyNumber",
						Appearance: input.InputFilled,
						ReadOnly:   true,
					}).Bounds()
				})
			}, 360, 320)
			tt.Frame()
			img := tt.Image()

			// Each unfocused InputFilled + ReadOnly control keeps a transparent (canvas) interior
			// AND paints a visible tok.Border.Control bottom border across all 3 appearances.
			for _, tc := range []struct {
				name string
				rect ui.Rect
			}{
				{"Input", inputRect},
				{"FloatInput(Notch)", floatNotchRect},
				{"FloatInput(Inside)", floatInsideRect},
				{"NumberInput", numberRect},
			} {
				// Probe bottom border along the horizontal center of each control frame.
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
					t.Fatalf("mode=%s %s (InputFilled+ReadOnly) missing visible border %v near bottom of %+v", mode, tc.name, wantEdge, tc.rect)
				}

				// Interior trailing space stays transparent over canvas (not filledInputSurface).
				bg := img.RGBAAt(int(tc.rect.X+tc.rect.W-12), int(tc.rect.Y+tc.rect.H/2))
				if bg != wantCanvas {
					t.Fatalf("mode=%s %s (InputFilled+ReadOnly) interior = %v, want canvas %v", mode, tc.name, bg, wantCanvas)
				}
			}
		})
	}
}
