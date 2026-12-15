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

func TestInputFilledReadOnlyKeepsVisibleControlBorderAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			vInput := ui.NewSignal("Alpha")
			var inputEl *ui.TextInputElement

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
				})
			}, testkit.WithSize(360, 140), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.Frame()

			tok := h.Tokens().Peek()
			compositeFill := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
			wantFill := color.RGBA{R: compositeFill.R, G: compositeFill.G, B: compositeFill.B, A: 255}
			compositeEdge := theme.Composite(tok.Disabled.Border, compositeFill)
			wantEdge := color.RGBA{R: compositeEdge.R, G: compositeEdge.G, B: compositeEdge.B, A: 255}
			img := h.Image()
			rect := inputEl.Bounds()

			midX := int(rect.X + rect.W/2)
			foundBorder := false
			for dy := -2; dy <= 14; dy++ {
				y := int(rect.Y+rect.H) + dy
				if y >= 0 && y < img.Bounds().Max.Y && img.RGBAAt(midX, y) == wantEdge {
					foundBorder = true
					break
				}
			}
			if !foundBorder {
				t.Fatalf("mode=%s Input (Filled+ReadOnly) missing quiet border %v near bottom of %+v", mode, wantEdge, rect)
			}

			bg := img.RGBAAt(int(rect.X+rect.W-12), int(rect.Y+rect.H/2))
			if bg != wantFill {
				t.Fatalf("mode=%s Input (Filled+ReadOnly) interior = %v, want quiet disabled surface %v", mode, bg, wantFill)
			}
		})
	}
}
