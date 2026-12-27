package enveditor_test

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/enveditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func envAreaHasColor(img image.Image, r ui.Rect, want st.Color) bool {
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

func TestEnvEditorFocusRingAndAdversarialEntryKeys(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			h := fnv.New64a()
			_, _ = h.Write([]byte("bad\x00key"))
			hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())
			entries := []enveditor.Variable{
				{ID: "editor", Key: "API_HOST", Value: "https://example.com"},
				{ID: "bad\x00key", Key: "TIMEOUT", Value: "30"},
				{ID: hashLookalike, Key: "LOOKALIKE", Value: "40"},
				{ID: strings.Repeat("longid", 16), Key: "DEBUG", Value: "true"},
			}
			var state enveditor.State
			source := ui.NewSignalFunc(entries, nil)
			tt := testkit.New(t, func() {
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Background(tok.Surface.Canvas)).Style(st.Padding(24)).Children(func() {
					enveditor.Editor(&state, source, enveditor.Options{
						OnChange: func(next []enveditor.Variable) {
							source.Set(next)
						},
					})
				})
			}, testkit.WithSize(640, 320), testkit.WithMode(mode)).Tester

			foundFocusedValue := false
			for range 6 {
				tt.Key(0, ui.KeyTab)
				for _, info := range tt.AccessAll() {
					if info.Role == ui.RoleTextField && info.Focused && info.Value == "https://example.com" {
						foundFocusedValue = true
						r := info.Bounds
						topEdge := ui.Rect{X: r.X + 12, Y: r.Y - 2, W: 24, H: 4}
						botEdge := ui.Rect{X: r.X + 12, Y: r.Y + r.H - 2, W: 24, H: 4}
						outerGap := ui.Rect{X: r.X + 12, Y: r.Y - 6, W: 24, H: 2}
						img := tt.Image()
						if !envAreaHasColor(img, topEdge, tok.Focus.Ring) {
							t.Fatalf("mode=%s EnvEditor value field missing single-ring focus border on top edge of %+v", mode, r)
						}
						if !envAreaHasColor(img, botEdge, tok.Focus.Ring) {
							t.Fatalf("mode=%s EnvEditor value field missing single-ring focus border on bottom edge of %+v", mode, r)
						}
						if envAreaHasColor(img, outerGap, tok.Focus.Ring) {
							t.Fatalf("mode=%s EnvEditor value field drew unexpected outer focus ring above %+v", mode, r)
						}
						break
					}
				}
				if foundFocusedValue {
					break
				}
			}
			if !foundFocusedValue {
				t.Fatalf("mode=%s did not reach EnvEditor value field via Tab", mode)
			}
		})
	}
}
