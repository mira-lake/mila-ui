package input_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestInputFocusRingOffsetFromOuterBorder(t *testing.T) {
	for _, scale := range []float32{1, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			var slot ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Background(tok.Surface.Canvas)
				})).Children(func() {
					// A tight slot measures the whole control, including its border.
					slot = ui.Column().Style(s.Width(s.Fill))
					slot.Children(func() {
						input.Input(ui.NewSignal(""), input.Options{Label: prop.Str("Draft")})
					})
				})
			}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(320, 100))
			h.SetScale(scale)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Draft") {
				t.Fatal("input did not receive focus")
			}
			testkit.AssertOuterFocusRing(t, h, slot.Bounds(), scale)
		})
	}
}
