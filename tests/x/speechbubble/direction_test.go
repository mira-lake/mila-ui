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
	h.SetLocale("en")
	h.SettleFrames(3)

	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		h.SettleFrames(3)
		rest := button.Bounds()
		h.MoveTo(rest.Center())
		h.Advance(time.Second)
		if button.Bounds() != rest || !expandedText(h.Tester, "Show original") {
			t.Fatalf("%v caption missing or anchor moved: %v", dir, button.Bounds())
		}
		caption := h.MustFind("Show original")
		gap := caption.X - rest.X - rest.W
		if dir == ui.RightToLeft {
			gap = rest.X - caption.X - caption.W
		}
		if caption.X < 0 || caption.X+caption.W > 820 || gap < 0 || gap > 10 {
			t.Fatalf("%v caption %v not beside %v within window", dir, caption, rest)
		}
		h.MoveTo(ui.Point{X: 410, Y: 400})
		h.SettleFrames(2)
	}
}
