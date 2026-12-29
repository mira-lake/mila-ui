package input_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisabledInputUsesTokenInkAndRetainsItsValue(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				value := ui.NewSignal("MMMM")
				disabled := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
						input.Input(value, input.Options{Label: prop.Str("Draft")}).Disabled(disabled)
					})
				}, testkit.WithSize(320, 100), testkit.WithMode(mode), testkit.WithHighContrast(highContrast))

				tok := h.Tokens().Peek()
				info, _ := h.AccessNamed("Draft")
				if !inputContainsColor(h.Image(), info.Bounds, tok.Text.Primary) {
					t.Fatal("enabled editor did not paint the primary text token")
				}
				disabled.Set(true)
				h.Frame()
				info, _ = h.AccessNamed("Draft")
				if !info.Disabled || !inputContainsColor(h.Image(), info.Bounds, tok.Disabled.Text) {
					t.Fatal("disabled editor did not paint the disabled text token")
				}
				if err := h.Click("Draft"); err != nil {
					t.Fatal(err)
				}
				h.Type("changed")
				if value.Peek() != "MMMM" {
					t.Fatal("disabled editor accepted input")
				}
			})
		}
	}
}

func inputColor(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func inputContainsColor(img *image.RGBA, r ui.Rect, c s.Color) bool {
	want := inputColor(c)
	x0 := max(img.Bounds().Min.X, int(r.X))
	y0 := max(img.Bounds().Min.Y, int(r.Y))
	x1 := min(img.Bounds().Max.X, int(r.X+r.W))
	y1 := min(img.Bounds().Max.Y, int(r.Y+r.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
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
			for _, face := range []input.Appearance{input.Outlined, input.Filled, input.Underlined} {
				t.Run(fmt.Sprintf("%s/highContrast=%t/face=%d", mode, highContrast, face), func(t *testing.T) {
					value := ui.NewSignal("")
					invalid := ui.NewSignal(false)
					h := testkit.New(t, func() {
						toks := theme.TokensOf()
						ui.Column().Style(
							s.Size(s.Fill),
							s.Padding(20),
							s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
						).Children(func() {
							input.Input(value, input.Options{Label: prop.Str("Draft"), Appearance: face, Invalid: invalid.Get})
						})
					}, testkit.WithSize(320, 100), testkit.WithMode(mode), testkit.WithHighContrast(highContrast))

					tok := h.Tokens().Peek()
					info, _ := h.AccessNamed("Draft")
					r := info.Bounds
					x, y := int(r.X+r.W/2), int(r.Y)-1
					backdrop := tok.FieldSurface()
					if face == input.Filled {
						switch mode {
						case theme.AppearanceBlack:
							backdrop = tok.Surface.Hover
						case theme.AppearanceDark:
							backdrop = tok.Surface.Raised.Mix(tok.Text.Primary, .045)
						default:
							backdrop = tok.Surface.Base.Mix(tok.Text.Primary, .06)
						}
					}
					if face == input.Underlined {
						y = int(r.Y + r.H + .5)
						backdrop = tok.Surface.Canvas
					}
					checkBoundary := func(want s.Color) {
						t.Helper()
						if got := h.Image().RGBAAt(x, y); got != inputColor(want) {
							t.Fatalf("input boundary at (%d,%d) = %v, want %v", x, y, got, want)
						}
					}
					checkSingleRing := func(want s.Color) {
						t.Helper()
						// Single-ring focus paints flush on the border edge (2 DIP std, 3 DIP HC)
						// with no outer gapped focus ring above the frame.
						if got := h.Image().RGBAAt(x, y); got != inputColor(want) {
							t.Fatalf("missing single-ring focus border %v at (%d,%d), got %v", want, x, y, got)
						}
						if got := h.Image().RGBAAt(x, y+1); got != inputColor(want) {
							t.Fatalf("single-ring focus border thinner than 2 DIP at (%d,%d): got %v, want %v", x, y+1, got, want)
						}
						outerArea := ui.Rect{X: float32(x), Y: float32(y) - 6, W: 1, H: 5}
						if inputContainsColor(h.Image(), outerArea, want) {
							t.Fatalf("unexpected outer gap focus ring %v above single-ring input %v", want, r)
						}
					}
					activeBoundary := tok.Border.Control
					if face == input.Filled {
						activeBoundary = tok.Border.Strong
					}
					if face == input.Filled && !highContrast {
						checkBoundary(backdrop)
					} else {
						checkBoundary(activeBoundary)
					}
					if got := h.Image().RGBAAt(x, int(r.Y+r.H/2)); got != inputColor(backdrop) {
						t.Fatalf("input backdrop = %v, want %v", got, backdrop)
					}
					if contrast := theme.ContrastRatio(activeBoundary, backdrop); contrast < theme.ContrastNonText {
						t.Fatalf("input boundary contrast = %.2f", contrast)
					}
					h.Key(0, ui.KeyTab)
					if !h.Focused("Draft") {
						t.Fatal("native input did not take keyboard focus")
					}
					if face == input.Underlined {
						topArea := ui.Rect{X: float32(x), Y: r.Y - 9, W: 1, H: 8}
						if inputContainsColor(h.Image(), topArea, tok.Focus.Ring) {
							t.Fatalf("underlined input must not draw outer focus ring above %v", r)
						}
						underlineArea := ui.Rect{X: float32(x), Y: r.Y + r.H - 2, W: 1, H: 6}
						if !inputContainsColor(h.Image(), underlineArea, tok.Focus.Ring) {
							t.Fatalf("underlined input missing bottom focus highlight %v near %v", tok.Focus.Ring, r)
						}
						invalid.Set(true)
						h.Frame()
						if inputContainsColor(h.Image(), topArea, tok.Focus.InvalidRing) {
							t.Fatalf("invalid underlined input must not draw outer focus ring above %v", r)
						}
						if !inputContainsColor(h.Image(), underlineArea, tok.Focus.InvalidRing) {
							t.Fatalf("invalid underlined input missing bottom focus highlight %v near %v", tok.Focus.InvalidRing, r)
						}
						return
					}
					checkSingleRing(tok.Focus.Ring)
					invalid.Set(true)
					h.Frame()
					checkSingleRing(tok.Focus.InvalidRing)
				})
			}
		}
	}
}

func TestReadonlyInputKeepsSelectionAndFocus(t *testing.T) {
	value := ui.NewSignal("Retained draft")
	readOnly := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			input.Input(value, input.Options{Label: prop.Str("Draft"), ReadOnly: readOnly.Get, Invalid: prop.True})
		})
	}, testkit.WithSize(320, 100), testkit.WithMode(theme.AppearanceDark))

	if err := h.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyC)
	h.Type("replacement")
	if value.Peek() != "Retained draft" || h.Clipboard() != value.Peek() {
		t.Fatal("readonly presentation blocked copying or allowed editing")
	}
	readOnly.Set(false)
	h.Frame()
	info, _ := h.AccessNamed("Draft")
	if !info.Invalid || !h.Focused("Draft") {
		t.Fatal("invalid field lost native error or focus")
	}
}
