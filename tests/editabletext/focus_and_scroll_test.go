package editabletext_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func editAreaHasColor(img image.Image, r ui.Rect, want s.Color) bool {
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

func TestEditableTextPostCommitBlurClearsFocusAndPreservesLeftGutter(t *testing.T) {
	src := ui.NewSignal(editabletext.Source{
		ID:       "doc/title",
		Revision: 1,
		Value:    strings.Repeat("LongHeadingSegment-", 5),
	})
	var state editabletext.State
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(24),
			s.Gap(16),
			s.Dynamic(func() s.Attr { return s.Background(tok.Get().Surface.Canvas) }),
		).Children(func() {
			ui.Column().Style(s.Width(240)).Children(func() {
				editabletext.Text(&state, src.Get, editabletext.Options{
					Label: prop.Str("Title"),
					OnConfirm: func(q editabletext.Change) error {
						cur := src.Peek()
						cur.Value = q.Value
						cur.Revision++
						src.Set(cur)
						return nil
					},
				})
			})
			ui.Button("Other")
		})
	}, testkit.WithSize(360, 180), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}))

	tok := h.Tokens().Peek()

	// Start editing via keyboard Enter.
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if !state.Editing() {
		t.Fatal("Enter did not enter edit mode")
	}

	// Verify the left inner padding gutter stays clean (inset surface, not clipped text at 0px).
	editorInfo := h.MustAccessByRole(ui.RoleTextField, "Title")
	er := editorInfo.Bounds
	inset := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}
	gotLeft := color.RGBAModel.Convert(h.Image().At(int(er.X+2), int(er.Y+er.H/2))).(color.RGBA)
	if gotLeft != inset {
		t.Fatalf("left inner gutter pixel at (%d,%d) = %v, want inset %v (text spilled to 0px border)", int(er.X+2), int(er.Y+er.H/2), gotLeft, inset)
	}

	// Commit with Enter, then Tab away to "Other"; display row must not keep a stale focus ring.
	h.Key(0, ui.KeyEnter)
	if state.Editing() {
		t.Fatal("Enter did not commit edit")
	}
	if !h.Focused("Title") {
		t.Fatal("Enter commit did not restore focus to display Title row")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Other") {
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("Other") {
		t.Fatal("Tab after commit did not move focus cleanly to Other button")
	}
	btnInfo := h.MustAccessNamed("Title")
	topRing := ui.Rect{X: btnInfo.Bounds.X + 8, Y: btnInfo.Bounds.Y - 6, W: 24, H: 5}
	if editAreaHasColor(h.Image(), topRing, tok.Focus.Ring) {
		t.Fatalf("blurred EditableText retained stale focus ring above %+v", btnInfo.Bounds)
	}
}
