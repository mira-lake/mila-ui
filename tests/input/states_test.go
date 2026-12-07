package input_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisabledInputUsesTokenInkAndRetainsItsValue(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				tok := a.Tokens()
				value, disabled := "MMMM", false
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, a)
					ui.Column(c).Fill().Padding(20).Children(func() {
						input.Input(c, &value, input.Options{Label: "Draft", Disabled: disabled})
					})
				}, 320, 100)
				info, _ := tt.Access("Draft")
				if !inputContainsColor(tt.Image(), info.Bounds, tok.Text.Primary) {
					t.Fatal("enabled editor did not paint the primary text token")
				}
				disabled = true
				tt.Frame()
				info, _ = tt.Access("Draft")
				if !info.Disabled || !inputContainsColor(tt.Image(), info.Bounds, tok.Disabled.Text) {
					t.Fatal("disabled editor did not paint the disabled text token")
				}
				if err := tt.Click("Draft"); err != nil {
					t.Fatal(err)
				}
				tt.Type("changed")
				if value != "MMMM" {
					t.Fatal("disabled editor accepted input")
				}
			})
		}
	}
}

func inputColor(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func inputContainsColor(img *image.RGBA, r ui.Rect, c ui.Color) bool {
	want := inputColor(c)
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if img.RGBAAt(x, y) == want {
				return true
			}
		}
	}
	return false
}

func TestInputBoundaryAndFocusAreIndependentAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			for _, face := range []input.InputAppearance{input.InputOutlined, input.InputFilled, input.InputUnderlined} {
				t.Run(fmt.Sprintf("%s/highContrast=%t/face=%d", mode, highContrast, face), func(t *testing.T) {
					a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
					tok := a.Tokens()
					value, invalid := "", false
					tt := ui.NewTester(func(c *ui.Context) {
						theme.Adopt(c, a)
						ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(20).Children(func() {
							input.Input(c, &value, input.Options{Label: "Draft", Appearance: face, Invalid: invalid})
						})
					}, 320, 100)
					info, _ := tt.Access("Draft")
					r := info.Bounds
					x, y := int(r.X+r.W/2), int(r.Y)-1
					backdrop := tok.Surface.Inset
					if face == input.InputFilled {
						switch mode {
						case theme.AppearanceBlack:
							backdrop = tok.Surface.Canvas.Mix(tok.Text.Primary, .085)
						case theme.AppearanceDark:
							backdrop = tok.Surface.Raised.Mix(tok.Text.Primary, .045)
						default:
							backdrop = tok.Surface.Base.Mix(tok.Text.Primary, .06)
						}
					}
					if face == input.InputUnderlined {
						y = int(r.Y + r.H + .5)
						backdrop = tok.Surface.Canvas
					}
					checkBoundary := func(want ui.Color) {
						t.Helper()
						if got := tt.Image().RGBAAt(x, y); got != inputColor(want) {
							t.Fatalf("input boundary at (%d,%d) = %v, want %v", x, y, got, want)
						}
					}
					checkRing := func(want ui.Color) {
						t.Helper()
						area := ui.Rect{X: float32(x), Y: r.Y - 9, W: 1, H: 8}
						if !inputContainsColor(tt.Image(), area, want) {
							t.Fatalf("missing outer focus ring %v above %v", want, r)
						}
					}
					activeBoundary := tok.Border.Control
					if face == input.InputFilled {
						activeBoundary = tok.Border.Strong
					}
					if face == input.InputFilled && !highContrast {
						checkBoundary(backdrop)
					} else {
						checkBoundary(activeBoundary)
					}
					if got := tt.Image().RGBAAt(x, int(r.Y+r.H/2)); got != inputColor(backdrop) {
						t.Fatalf("input backdrop = %v, want %v", got, backdrop)
					}
					if contrast := theme.ContrastRatio(activeBoundary, backdrop); contrast < theme.ContrastNonText {
						t.Fatalf("input boundary contrast = %.2f", contrast)
					}
					tt.Key(0, ui.KeyTab)
					if !tt.Focused("Draft") {
						t.Fatal("native input did not take keyboard focus")
					}
					if face == input.InputUnderlined {
						topArea := ui.Rect{X: float32(x), Y: r.Y - 9, W: 1, H: 8}
						if inputContainsColor(tt.Image(), topArea, tok.Focus.Ring) {
							t.Fatalf("underlined input must not draw outer focus ring above %v", r)
						}
						underlineArea := ui.Rect{X: float32(x), Y: r.Y + r.H - 2, W: 1, H: 6}
						if !inputContainsColor(tt.Image(), underlineArea, tok.Focus.Ring) {
							t.Fatalf("underlined input missing bottom focus highlight %v near %v", tok.Focus.Ring, r)
						}
						invalid = true
						tt.Frame()
						if inputContainsColor(tt.Image(), topArea, tok.Focus.InvalidRing) {
							t.Fatalf("invalid underlined input must not draw outer focus ring above %v", r)
						}
						if !inputContainsColor(tt.Image(), underlineArea, tok.Focus.InvalidRing) {
							t.Fatalf("invalid underlined input missing bottom focus highlight %v near %v", tok.Focus.InvalidRing, r)
						}
						return
					}
					checkBoundary(activeBoundary)
					checkRing(tok.Focus.Ring)
					invalid = true
					tt.Frame()
					checkBoundary(tok.Status.Danger.Mark)
					checkRing(tok.Focus.InvalidRing)
				})
			}
		}
	}
}

func TestReadonlyInputKeepsSelectionAndFocus(t *testing.T) {
	value, readOnly := "Retained draft", true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(20).Children(func() {
			input.Input(c, &value, input.Options{Label: "Draft", ReadOnly: readOnly, Invalid: true})
		})
	}, 320, 100)
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Type("replacement")
	if value != "Retained draft" || tt.Clipboard() != value {
		t.Fatal("readonly presentation blocked copying or allowed editing")
	}
	readOnly = false
	tt.Frame()
	info, _ := tt.Access("Draft")
	if !info.Invalid || !tt.Focused("Draft") {
		t.Fatal("invalid field lost native error or focus")
	}
}
