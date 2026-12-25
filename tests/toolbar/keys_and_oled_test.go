package toolbar_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarOverflowFocusAcrossThemes(t *testing.T) {
	h := testkit.NewCanvas(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.Button("Before")
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "edit", Label: "Edit"}, {ID: "run", Label: "Run"},
			}}}, toolbar.Options{Width: 36, MoreLabel: prop.Str("More")})
			ui.Button("After")
		})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	h.MustFocus("Before")
	h.Key(0, ui.KeyTab)
	check := func(focused bool, offset float32) {
		t.Helper()
		button := h.MustAccessByRole(ui.RoleMenuButton, "More")
		tok := h.Tokens().Peek()
		top := button.Bounds
		// Check the straight inner edge of the expected ring. On blur both the
		// native and manually painted ring regions must be clear.
		top.X += top.W / 4
		top.W /= 2
		top.Y -= offset + 1
		top.H = 1
		if !focused {
			top.Y = button.Bounds.Y - tok.Focus.Offset - tok.Focus.Width
			top.H = button.Bounds.Y - 1 - top.Y
		}
		contrast := testkit.PeakContrast(h.Image(), top, testkit.ColorFromStyle(tok.Surface.Canvas))
		if button.Focused != focused || focused && contrast < 3 || !focused && contrast != 1 {
			t.Fatalf("overflow focus = %v, ring contrast = %.2f, want focus %v", button.Focused, contrast, focused)
		}
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceBlack, theme.AppearanceDark} {
		h.SetMode(mode)
		offset := h.Tokens().Peek().Focus.Offset
		if mode == theme.AppearanceDark {
			offset = 1
		}
		check(true, offset)
		h.Key(0, ui.KeyTab)
		check(false, offset)
		h.Key(ui.Shift, ui.KeyTab)
		check(true, offset)
	}
	h.SetMode(theme.AppearanceBlack)
	check(true, h.Tokens().Peek().Focus.Offset)
}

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
			}, toolbar.Options{Width: 112})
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
