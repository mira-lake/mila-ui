package editabletext_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestEditableTextEditFaceWhiteInLightAndUnchangedInDarkOLED(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var state editabletext.State
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(16),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					editabletext.Text(&state, editabletext.Source{ID: "title", Value: "TitleValue"}, editabletext.Options{
						Label:     prop.Str("Title"),
						OnConfirm: func(editabletext.Change) error { return nil },
					})
				})
			}, testkit.WithSize(300, 120), testkit.WithMode(mode))
			h.MustClick("Title")
			if !state.Editing() {
				t.Fatal("EditableText did not enter editing state")
			}

			tok := h.Tokens().Peek()
			want := testkit.ColorFromStyle(tok.Surface.Inset)
			if mode == theme.AppearanceLight {
				want = white
			}
			ed := h.MustAccessByRole(ui.RoleTextField, "Title")
			img := h.Image()
			// Check both interior fill and left inner gutter mask.
			if got := img.RGBAAt(int(ed.Bounds.X+ed.Bounds.W-10), int(ed.Bounds.Y+4)); got != want {
				t.Errorf("%s editing interior = %v, want %v", mode, got, want)
			}
			if got := img.RGBAAt(int(ed.Bounds.X+2), int(ed.Bounds.Y+ed.Bounds.H/2)); got != want {
				t.Errorf("%s editing left gutter mask = %v, want %v", mode, got, want)
			}
		})
	}
}
