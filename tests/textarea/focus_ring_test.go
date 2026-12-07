package textarea_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func areaHasColor(img image.Image, r ui.Rect, want ui.Color) bool {
	b := img.Bounds()
	target := color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}
	for y := max(b.Min.Y, int(r.Y)); y < min(b.Max.Y, int(r.Y+r.H)); y++ {
		for x := max(b.Min.X, int(r.X)); x < min(b.Max.X, int(r.X+r.W)); x++ {
			if color.RGBAModel.Convert(img.At(x, y)) == target {
				return true
			}
		}
	}
	return false
}

func TestTextAreaFocusRingAndReadOnlyAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			val := "Notes"
			invalid := false
			readOnly := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Children(func() {
					textarea.TextArea(c, &val, textarea.Options{
						Label:    "Notes",
						Invalid:  invalid,
						ReadOnly: readOnly,
					})
				})
			}, 360, 180)

			tt.Key(0, ui.KeyTab)
			info, ok := tt.AccessByRole(ui.RoleTextField, "Notes")
			if !ok || !info.Focused {
				t.Fatalf("mode=%s TextArea not focused", mode)
			}
			r := info.Bounds
			ringArea := ui.Rect{X: r.X + 20, Y: r.Y - 9, W: 24, H: 8}
			if !areaHasColor(tt.Image(), ringArea, tok.Focus.Ring) {
				t.Fatalf("mode=%s TextArea missing outer focus ring %v above %+v", mode, tok.Focus.Ring, r)
			}

			invalid = true
			tt.Frame()
			if !areaHasColor(tt.Image(), ringArea, tok.Focus.InvalidRing) {
				t.Fatalf("mode=%s invalid TextArea missing outer invalid focus ring %v above %+v", mode, tok.Focus.InvalidRing, r)
			}

			invalid = false
			readOnly = true
			tt.Frame()
			wantFill := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
			gotFill := color.RGBAModel.Convert(tt.Image().At(int(r.X+r.W-16), int(r.Y+r.H-16))).(color.RGBA)
			if gotFill != (color.RGBA{R: wantFill.R, G: wantFill.G, B: wantFill.B, A: 255}) {
				t.Fatalf("mode=%s ReadOnly TextArea interior = %v, want %v", mode, gotFill, wantFill)
			}
		})
	}
}
