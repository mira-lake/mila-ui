package inputframe_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The filled field already has the strong stroke at rest in high contrast.
// Hovering the automatic value must leave that stroke in place.
func TestFilledAutoValueHighContrastHover(t *testing.T) {
	ui.TakeTurn(t)
	var field ui.Element
	var tokens *ui.Memo[*theme.Tokens]
	tt := ui.NewTesterWith(func() {
		tokens = theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
			field = numberinput.AutoValue(nil, numberinput.AutoValueOptions{
				Label: prop.Str("Draft"), AutoValue: prop.Str("Default"), Appearance: input.Filled,
			})
		})
	}, 300, 100, ui.TesterOptions{Preferences: ui.Preferences{HighContrast: true}, ReduceMotion: true})
	t.Cleanup(func() { internaltest.AssertClean(t, tt); tt.Close() })
	tt.Frame()
	edge := tokens.Peek().Border.Strong
	want := color.RGBAModel.Convert(color.NRGBA{R: edge.R, G: edge.G, B: edge.B, A: edge.A}).(color.RGBA)
	for _, hover := range []bool{false, true} {
		if hover {
			tt.MoveTo(field.Bounds().Center())
			tt.Frame()
		}
		r := field.Bounds()
		if got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)); got != want {
			t.Fatalf("hover %t: top edge = %v, want %v", hover, got, want)
		}
	}
}
