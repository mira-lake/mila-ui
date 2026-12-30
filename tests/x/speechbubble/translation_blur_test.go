package speechbubble_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

func TestTranslationChecksMountAfterBlur(t *testing.T) {
	open := ui.NewSignal(true)
	var b ui.Element
	calls := 0
	closeOnBlur := true
	h := testkit.New(t, func() {
		ui.Show(open, func() {
			b = speechbubble.TranslationToggle(speechbubble.TranslationToggleOptions{
				OnToggle: func() { calls++ },
			}).OnFocus(func(in bool) {
				if !in && closeOnBlur {
					open.Set(false)
				}
			})
		})
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

	p := b.Bounds().Center()
	h.Press(p, 0)
	h.Release(p)
	if open.Peek() || calls != 0 {
		t.Fatalf("open=%v calls=%d", open.Peek(), calls)
	}
	closeOnBlur = false
	open.Set(true)
	h.Frame()
	p = b.Bounds().Center()
	h.Press(p, 0)
	h.Release(p)
	if calls != 1 {
		t.Fatalf("fresh click toggled %d times", calls)
	}
}
