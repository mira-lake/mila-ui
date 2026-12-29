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

func TestEditableTextOffscreenMountRetiresAfterSameTurnWatchRerun(t *testing.T) {
	src := ui.NewSignal(editabletext.Source{ID: "doc/offscreen", Revision: 1, Value: "Alpha"})
	gen := ui.NewSignal(1)
	var state editabletext.State
	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Width(300),
			s.Height(100),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.DynamicOn(gen.Get, func(_ int) {
				ui.Box().Style(s.Translate(0, 400), s.Width(240)).Children(func() {
					editabletext.Text(&state, src.Get, editabletext.Options{
						Label:     prop.Str("Offscreen"),
						OnConfirm: func(editabletext.Change) error { return nil },
					})
				})
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))

	// Enter edit mode on the newly remounted offscreen instance before a frame advances:
	// WatchFunc schedules hiddenCheck via ui.OnFrame inside apply, then the same-turn
	// posted focusReqSig rerun disposes that FrameLoop while hiddenCheck stays non-nil.
	gen.Set(2)
	if !state.ReplaceDraft("doc/offscreen", "Draft") {
		t.Fatal("ReplaceDraft rejected matching source ID")
	}
	h.Frame()
	src.Notify()
	h.Frame()
	if state.Editing() {
		t.Fatal("offscreen-mounted editing EditableText escaped first-frame retirement after same-turn Watch rerun")
	}
}

func TestDraftSurvivesScroll(t *testing.T) {
	var st editabletext.State
	src := ui.NewSignal(editabletext.Source{ID: "doc", Revision: 1, Value: "Original"})
	var root ui.Element
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(300, 120)).Children(func() {
			ui.Column().Style(s.Height(800)).Children(func() {
				root = editabletext.Text(&st, src.Get, editabletext.Options{Label: prop.Str("Title"), OnConfirm: func(editabletext.Change) error { return nil }})
			})
		})
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("new draft")
	h.Wheel(ui.Point{X: 80, Y: 90}, 0, 400, false, 0)
	h.Frame()
	h.Frame()
	h.Frame()
	if root.LayoutBounds().Y >= 0 {
		t.Fatalf("did not scroll: %v", root.LayoutBounds())
	}
	if !st.Editing() || st.Draft() != "new draft" {
		t.Fatalf("after scroll: editing=%t draft=%q", st.Editing(), st.Draft())
	}
}
