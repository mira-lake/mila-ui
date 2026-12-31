package speechbubble_test

import (
	"testing"
	"time"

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
		rest := button.Bounds()
		h.MoveTo(rest.Center())
		h.Advance(time.Second)
		r := h.MustAccessByRole(ui.RoleTooltip, "").Bounds
		if button.Bounds() != rest || r.W < 50 || r.X < 0 || r.X+r.W > 820 {
			t.Fatalf("%v floating label outside window or moved its anchor: %v", dir, r)
		}
		h.MoveTo(ui.Point{X: 410, Y: 400})
		h.SettleFrames(2)
	}
}
