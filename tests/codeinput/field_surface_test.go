package codeinput_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeInputEditableWhiteAndLockedGrayAcrossModes(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			editCode := codeinput.NewState(2)
			roCode := codeinput.NewState(2)
			disCode := codeinput.NewState(2)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					codeinput.Input(editCode, codeinput.Options{Label: prop.Str("EditCode")})
					codeinput.Input(roCode, codeinput.Options{Label: prop.Str("ROCode"), ReadOnly: prop.True})
					codeinput.Input(disCode, codeinput.Options{Label: prop.Str("DisCode")}).Disabled(true)
				})
			}, testkit.WithSize(260, 220), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			tok := h.Tokens().Peek()
			img := h.Image()
			inset := testkit.ColorFromStyle(tok.Surface.Inset)
			dis := testkit.ColorFromStyle(tok.Disabled.Surface)
			wantEdit := inset
			if mode == theme.AppearanceLight {
				wantEdit = white
			}

			sampleCell := func(label string) color.RGBA {
				t.Helper()
				cell := h.MustAccessByRole(ui.RoleTextField, label)
				return img.RGBAAt(int(cell.Bounds.X+5), int(cell.Bounds.Y+5))
			}

			if got := sampleCell("EditCode, digit 1"); got != wantEdit {
				t.Errorf("%s editable codeinput = %v, want %v", mode, got, wantEdit)
			}
			if got := sampleCell("ROCode, digit 1"); got != dis {
				t.Errorf("%s readonly codeinput = %v, want Disabled.Surface %v", mode, got, dis)
			}
			if got := sampleCell("DisCode, digit 1"); got != dis {
				t.Errorf("%s disabled codeinput = %v, want Disabled.Surface %v", mode, got, dis)
			}
		})
	}
}
