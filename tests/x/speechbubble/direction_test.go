package speechbubble_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

func TestTranslationAncestorDirection(t *testing.T) {
	var button ui.Element
	var parent ui.Element
	h := testkit.New(t, func() {
		parent = ui.Column().Style(s.Size(s.Fill))
		parent.Children(func() {
			button = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{OnToggle: func() {}})
		})
	}, testkit.WithSize(820, 510), testkit.WithReduceMotion(true))
	h.SettleFrames(3)

	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		h.SettleFrames(3)
		h.MoveTo(button.Bounds().Center())
		h.SettleFrames(3)
		r := button.Bounds()
		if r.W < 50 || r.X < 0 || r.X+r.W > 820 {
			t.Fatalf("%v expanded translation button outside window or collapsed: %v", dir, r)
		}
		h.MoveTo(ui.Point{X: 410, Y: 400})
		h.SettleFrames(2)
	}
}
