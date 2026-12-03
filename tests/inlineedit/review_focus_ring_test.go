package inlineedit_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInlineEditReviewAcceptFocusRingSymmetrical(t *testing.T) {
	const doc = "This opening sentence can be tightened for clarity in review."
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			var state inlineedit.State
			if err := state.Select(doc, inlineedit.Selection{Start: 0, End: 21}); err != nil {
				t.Fatal(err)
			}
			state.Instruction = "Make it concise"
			req, err := state.Begin()
			if err != nil {
				t.Fatal(err)
			}
			cmp, err := textdiff.Compare(req.Text, "This sentence", textdiff.Words)
			if err != nil {
				t.Fatal(err)
			}
			if err := state.Resolve(req, cmp); err != nil {
				t.Fatal(err)
			}
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			ring := color.RGBA{R: tok.Focus.Ring.R, G: tok.Focus.Ring.G, B: tok.Focus.Ring.B, A: 255}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).Fill().Padding(24).Children(func() {
					inlineedit.View(c.Key("ie"), &state, inlineedit.Options{
						Text:         doc,
						ReduceMotion: true,
						OnRequest:    func(inlineedit.Request) {},
						OnAccept:     func(inlineedit.Change) {},
					})
				})
			}, 640, 420)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()
			// Activate keyboard focus visibility on the focused Accept button.
			tt.Key(0, ui.KeyTab)
			tt.Key(ui.Shift, ui.KeyTab)
			tt.Frame()
			accept, ok := tt.AccessByRole(ui.RoleButton, "Accept")
			if !ok || !accept.Focused {
				t.Fatalf("expected Accept button focused, got %+v", accept)
			}
			img := tt.Image()
			midY := int(accept.Bounds.Y + accept.Bounds.H/2)
			foundLeft := false
			for dx := 1; dx <= 5; dx++ {
				if img.RGBAAt(int(accept.Bounds.X)-dx, midY) == ring {
					foundLeft = true
					break
				}
			}
			foundRight := false
			for dx := 1; dx <= 5; dx++ {
				if img.RGBAAt(int(accept.Bounds.X+accept.Bounds.W)+dx, midY) == ring {
					foundRight = true
					break
				}
			}
			if !foundLeft || !foundRight {
				t.Fatalf("mode=%s: Accept button focus ring asymmetrical or clipped (left=%v right=%v bounds=%+v ring=%v)",
					mode, foundLeft, foundRight, accept.Bounds, ring)
			}
		})
	}
}
