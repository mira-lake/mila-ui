package colorpicker_test

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/colorpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestColorPickerDraftExitShellMatchesLiveFieldSurface(t *testing.T) {
	lightWhite := color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			st := colorpicker.NewState(false, colorpicker.FormatHex)
			col := ui.NewSignal(s.Hex("#2563EB"))
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					colorpicker.ColorPicker(st, col, colorpicker.Options{
						Label: prop.Str("Accent"),
					})
				})
			}, testkit.WithSize(440, 560), testkit.WithMode(mode))
			tt.SetLocale("en")
			tt.Frame()

			st.SetOpen(true)
			tt.Frame()
			tt.Advance(time.Second)

			field := pickerPart(t, tt, ui.RoleTextField, "Color value")
			pxX := int(field.Bounds.X + field.Bounds.W - 6)
			pxY := int(field.Bounds.Y + field.Bounds.H/2)

			tok := tt.Tokens().Peek()
			want := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 0xFF}
			if mode == theme.AppearanceLight {
				want = lightWhite
			} else if mode == theme.AppearanceBlack {
				want = color.RGBA{R: tok.Surface.Canvas.R, G: tok.Surface.Canvas.G, B: tok.Surface.Canvas.B, A: 0xFF}
			}

			livePx := tt.Image().RGBAAt(pxX, pxY)
			if livePx != want {
				t.Fatalf("%s live draft input pixel = %v, want %v", mode, livePx, want)
			}

			st.SetOpen(false)
			tt.Frame()

			exitPx := tt.Image().RGBAAt(pxX, pxY)
			if exitPx != livePx {
				t.Fatalf("%s first exit frame draft input pixel = %v, want live %v", mode, exitPx, livePx)
			}
		})
	}
}
