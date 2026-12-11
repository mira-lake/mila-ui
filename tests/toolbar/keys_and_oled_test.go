package toolbar_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarOLEDToggleContrast(t *testing.T) {
	var state toolbar.State
	terminalOn := ui.NewSignal(true)
	opt := theme.AppearanceOptions{Mode: theme.AppearanceBlack}
	app := theme.NewAppearance(opt)
	tok := app.Tokens()

	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Background(tok.Surface.Canvas)).Children(func() {
			toolbar.Toolbar(&state, []toolbar.Group{
				{ID: "tools", Items: []toolbar.Item{
					{ID: "terminal", Label: "Terminal", Icon: icons.Terminal(), Checked: terminalOn},
					{ID: "folder", Label: "Folder", Icon: icons.Folder()},
					{ID: "extra", Label: "Extra", Icon: icons.Play()},
				}},
			}, toolbar.Options{Width: 112, ReduceMotion: true})
		})
	}, testkit.WithSize(240, 80), testkit.WithAppearanceOptions(opt), testkit.WithPreferences(ui.Preferences{ReduceMotion: true}))
	tt := h.Tester
	tt.Frame()

	term, ok := tt.AccessByRole(ui.RoleToggleButton, "Terminal")
	if !ok {
		t.Fatal("missing Terminal toggle button")
	}

	// OLED toggled button must show crisp elevated fill and bright border distinct from pure black canvas.
	img := tt.Image()
	borderPix := img.RGBAAt(int(term.Bounds.X+term.Bounds.W/2), int(term.Bounds.Y))
	canvasPix := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	if borderPix == canvasPix {
		t.Fatalf("OLED toggled button border blended into pure black canvas: got %v", borderPix)
	}
	wantBorder := color.RGBA{R: tok.Selection.Mark.R, G: tok.Selection.Mark.G, B: tok.Selection.Mark.B, A: 255}
	if borderPix != wantBorder {
		t.Fatalf("OLED toggled button border = %v, want %v", borderPix, wantBorder)
	}
}
