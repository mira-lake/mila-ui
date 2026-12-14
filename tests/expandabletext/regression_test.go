package expandabletext_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestOffButtonAbortedReleaseDoesNotSwallowKeyboardEnterAndInBoundsStillBlocks(t *testing.T) {
	open := ui.NewSignal(false)
	parentDisabled := ui.NewSignal(false)
	value := strings.Repeat("Long expandable paragraph designed to wrap past two lines cleanly. ", 10)

	h := testkit.New(t, func() {
		ui.Column().Disabled(parentDisabled.Get).Style(s.Width(280), s.Padding(12)).Children(func() {
			expandabletext.Text(open, value, expandabletext.Options{
				Lines:     2,
				MoreLabel: prop.Str("Show more"),
				LessLabel: prop.Str("Show less"),
			})
		})
	}, testkit.WithSize(340, 260), testkit.WithReduceMotion(true))
	h.Frame()

	btn := h.MustFind("Show more")
	center := ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2}

	// 1. Press -> disable ancestor -> release IN-BOUNDS (NO Frame): must NOT expand.
	h.Press(center, 0)
	parentDisabled.Set(true)
	h.Release(center)
	if open.Peek() {
		t.Fatal("in-bounds release after ancestor disable still expanded text")
	}

	// 2. Re-enable -> press -> disable ancestor -> release OFF-BUTTON -> re-enable -> Tab -> Enter:
	// must expand on the VERY FIRST keyboard Enter.
	parentDisabled.Set(false)
	h.Frame()
	h.Press(center, 0)
	parentDisabled.Set(true)
	h.Release(ui.Point{X: 2, Y: 2})
	parentDisabled.Set(false)
	h.Frame()

	for i := 0; i < 6 && !h.Focused("Show more"); i++ {
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("Show more") {
		t.Fatal("Show more button did not regain focus after re-enable")
	}
	h.Key(0, ui.KeyEnter)
	if !open.Peek() {
		t.Fatal("off-button aborted release swallowed subsequent keyboard Enter")
	}
}
