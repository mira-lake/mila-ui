package editabletext_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func editAreaHasColor(img image.Image, r ui.Rect, want ui.Color) bool {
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
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()
	src := editabletext.Source{
		ID:       "doc/title",
		Revision: 1,
		Value:    strings.Repeat("LongHeadingSegment-", 5),
	}
	var state editabletext.State
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Gap(16).Children(func() {
			ui.Column(c).Width(240).Children(func() {
				editabletext.Text(c, &state, src, editabletext.Options{
					Label: "Title",
					OnConfirm: func(q editabletext.Change) error {
						src.Value = q.Value
						src.Revision++
						return nil
					},
				})
			})
			ui.Button(c, "Other")
		})
	}, 360, 180)

	// Start editing via keyboard Enter.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !state.Editing() {
		t.Fatal("Enter did not enter edit mode")
	}

	// Verify the left inner padding gutter stays clean (inset surface, not clipped text at 0px).
	editorInfo, ok := tt.AccessByRole(ui.RoleTextField, "Title")
	if !ok {
		t.Fatal("missing Title editor in edit mode")
	}
	er := editorInfo.Bounds
	inset := color.RGBA{R: tok.Surface.Inset.R, G: tok.Surface.Inset.G, B: tok.Surface.Inset.B, A: 255}
	gotLeft := color.RGBAModel.Convert(tt.Image().At(int(er.X+2), int(er.Y+er.H/2))).(color.RGBA)
	if gotLeft != inset {
		t.Fatalf("left inner gutter pixel at (%d,%d) = %v, want inset %v (text spilled to 0px border)", int(er.X+2), int(er.Y+er.H/2), gotLeft, inset)
	}

	// Commit with Enter, then Tab away to "Other"; display row must not keep a stale focus ring.
	tt.Key(0, ui.KeyEnter)
	if state.Editing() {
		t.Fatal("Enter did not commit edit")
	}
	if !tt.Focused("Title") {
		t.Fatal("Enter commit did not restore focus to display Title row")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Other") {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Other") {
		t.Fatal("Tab after commit did not move focus cleanly to Other button")
	}
	btnInfo, ok := tt.Access("Title")
	if !ok {
		t.Fatal("missing display Title element after commit")
	}
	topRing := ui.Rect{X: btnInfo.Bounds.X + 8, Y: btnInfo.Bounds.Y - 6, W: 24, H: 5}
	if editAreaHasColor(tt.Image(), topRing, tok.Focus.Ring) {
		t.Fatalf("blurred EditableText retained stale focus ring above %+v", btnInfo.Bounds)
	}
}
