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
	tt.SetLocale("en")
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

func TestDecimalInputFirstFrameDisplayBlurStepLocaleAndFocusRing(t *testing.T) {
	t.Run("blur normalization and stepping update display on first frame", func(t *testing.T) {
		val := "0.10"
		var changes []string
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
				c.Key("amount")
				input.DecimalInput(c, &val, input.DecimalInputOptions{
					Label: "Amount", Min: "0.00", Max: "1.00", Step: "0.05",
				}).OnChange(func() { changes = append(changes, val) })
				ui.Button(c, "Other")
			})
		}, 360, 140)
		tt.SetLocale("en")
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})

		ed, ok := tt.AccessByRole(ui.RoleTextField, "Amount")
		if !ok {
			t.Fatal("inner editor missing Label from DecimalInputOptions")
		}
		tt.ClickAt(ed.Bounds.X+10, ed.Bounds.Y+10)

		// Typing a valid non-canonical decimal and blurring via Tab must format
		// on the first frame without waiting for an extra frame.
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("0.2")
		tt.Key(0, ui.KeyTab)
		if tt.FramePending() {
			t.Fatal("blur normalization left an unexpected pending frame")
		}
		ed, _ = tt.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.20" || val != "0.20" {
			t.Fatalf("blur normalization lagged: editor=%q value=%q", ed.Value, val)
		}

		// Empty edit restores last canonical value on first blur frame.
		tt.ClickAt(ed.Bounds.X+10, ed.Bounds.Y+10)
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Key(0, ui.KeyTab)
		if tt.FramePending() {
			t.Fatal("empty-blur restore left an unexpected pending frame")
		}
		ed, _ = tt.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.20" || val != "0.20" {
			t.Fatalf("empty blur did not restore on first frame: editor=%q value=%q", ed.Value, val)
		}

		// Keyboard stepping updates display immediately on the same frame.
		tt.ClickAt(ed.Bounds.X+10, ed.Bounds.Y+10)
		tt.Key(0, ui.KeyUp)
		if tt.FramePending() {
			t.Fatal("KeyUp step left an unexpected pending frame")
		}
		ed, _ = tt.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.25" || val != "0.25" {
			t.Fatalf("KeyUp step lagged: editor=%q value=%q", ed.Value, val)
		}

		// Stepper button click updates display immediately without extra frame.
		if err := tt.Click("Increase"); err != nil {
			t.Fatal(err)
		}
		if tt.FramePending() {
			t.Fatal("Increase click left an unexpected pending frame")
		}
		ed, _ = tt.AccessByRole(ui.RoleTextField, "Amount")
		if ed.Value != "0.30" || val != "0.30" {
			t.Fatalf("Increase click lagged: editor=%q value=%q", ed.Value, val)
		}
		if len(changes) != 3 {
			t.Fatalf("changes = %v, want 3 entries", changes)
		}
	})

	t.Run("zh-Hans stepper labels", func(t *testing.T) {
		val := "1.00"
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(16).Children(func() {
				input.DecimalInput(c, &val, input.DecimalInputOptions{Label: "金额", Step: "0.50"})
			})
		}, 320, 120)
		tt.SetLocale("zh-Hans")
		if _, ok := tt.AccessByRole(ui.RoleButton, "减少"); !ok {
			t.Fatal("missing zh-Hans decrease button label")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "增加"); !ok {
			t.Fatal("missing zh-Hans increase button label")
		}
		if err := tt.Click("增加"); err != nil {
			t.Fatal(err)
		}
		if val != "1.50" {
			t.Fatalf("zh-Hans Increase stepped to %q, want 1.50", val)
		}
	})

	t.Run("outer focus ring on valid and invalid states", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tok := app.Tokens()
		val := "1.00"
		var frameHandle ui.Handle
		var frameRect ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Children(func() {
				input.DecimalInput(c, &val, input.DecimalInputOptions{
					Label: "Amount", Min: "0.00", Max: "5.00", Step: "0.50",
				}).Bind(&frameHandle)
				frameRect = frameHandle.Bounds(c)
			})
		}, 360, 140)
		tt.SetLocale("en")
		tt.Frame()

		ed, ok := tt.AccessByRole(ui.RoleTextField, "Amount")
		if !ok {
			t.Fatal("missing Amount editor")
		}
		tt.ClickAt(ed.Bounds.X+10, ed.Bounds.Y+10)
		tt.Frame()

		hasOuterColor := func(want ui.Color) bool {
			img := tt.Image()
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
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("abc")
		tt.Frame()
		if !hasOuterColor(tok.Focus.InvalidRing) {
			t.Fatalf("invalid focused DecimalInput missing outer invalid focus ring %v above %+v", tok.Focus.InvalidRing, frameRect)
		}
	})
}

func TestInputFilledReadOnlyKeepsVisibleControlBorderAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			compositeFill := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
			wantFill := color.RGBA{R: compositeFill.R, G: compositeFill.G, B: compositeFill.B, A: 255}
			compositeEdge := theme.Composite(tok.Disabled.Border, compositeFill)
			wantEdge := color.RGBA{R: compositeEdge.R, G: compositeEdge.G, B: compositeEdge.B, A: 255}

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

			// Each unfocused InputFilled + ReadOnly control reuses the quiet Disabled
			// box surface and border tokens across all 3 appearances.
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
