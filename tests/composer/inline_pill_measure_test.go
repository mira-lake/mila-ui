package composer_test

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInlinePillUpdatesGeometryWhenFontSizeChanges(t *testing.T) {
	small := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 12}})
	large := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16}})
	newComposer := func(app **theme.Appearance) *ui.Tester {
		state := composer.NewState()
		t.Cleanup(state.Close)
		const token = "@example.go"
		state.ReplaceDraftWithReferences(token, []composer.Reference{{
			ID: "example", Trigger: composer.TriggerMention, Category: "file",
			Label: "example.go", Token: token, FullToken: "@src/example.go", RuneEnd: len(token),
		}})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, *app)
			composer.Composer(c, state, composer.Options{ReduceMotion: true})
		}, 720, 300)
		tt.SetLocale("en")
		tt.Frame()
		return tt
	}
	editorPixels := func(tt *ui.Tester) []byte {
		t.Helper()
		r, ok := tt.Find("Message composer")
		if !ok || r.W < 150 || r.H < 20 {
			t.Fatalf("missing or clipped editor: %+v", r)
		}
		// Compare the region containing the inline pill, independently of the
		// editor's total height and the surrounding controls.
		box := image.Rect(int(r.X), int(r.Y), int(r.X)+150, int(r.Y)+20)
		img := tt.Image()
		var pixels []byte
		for y := box.Min.Y; y < box.Max.Y; y++ {
			offset := img.PixOffset(box.Min.X, y)
			pixels = append(pixels, img.Pix[offset:offset+4*box.Dx()]...)
		}
		return pixels
	}
	app := small
	warm := newComposer(&app)
	before := editorPixels(warm)
	app = large
	warm.Frame()
	after := editorPixels(warm)
	want := editorPixels(newComposer(&large))
	if bytes.Equal(before, after) || !bytes.Equal(after, want) {
		t.Fatal("inline pill pixels after changing the font size differ from a fresh composer")
	}
}
