package inlineedit_test

import (
	"strings"
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

func TestEscapeAfterInstructionClick(t *testing.T) {
	const doc = "A long sentence."
	var s inlineedit.State
	if err := s.Select(doc, inlineedit.Selection{End: len(doc)}); err != nil {
		t.Fatal(err)
	}
	var canceled int
	h := testkit.New(t, func() {
		inlineedit.View(&s, doc, inlineedit.Options{
			OnRequest: func(inlineedit.Request) {},
			OnCancel: func(inlineedit.Request) {
				canceled++
			},
		})
	}, testkit.WithSize(600, 480),
		testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Type("shorten")
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Stop") {
		t.Fatal("expected Stop focus")
	}
	r, ok := h.Find("shorten")
	if !ok {
		t.Fatal("missing instruction")
	}
	h.ClickAt(ui.Point{
		X: r.X + 10,
		Y: r.Center().Y,
	})
	h.Key(0, ui.KeyEscape)
	if s.Phase() != inlineedit.Prompt || canceled != 1 {
		t.Fatalf("phase=%v canceled=%d", s.Phase(), canceled)
	}
	h.Type(" it")
	if !h.Focused("Rewrite instruction") ||
		s.Instruction() != "shorten it" {
		t.Fatalf(
			"focus=%v draft=%q",
			h.Focused("Rewrite instruction"),
			s.Instruction(),
		)
	}
}

func TestReturnFocusKeepsEndOfDocumentVisible(t *testing.T) {
	doc := strings.Repeat("Line of text\n", 40) + "Finish"
	scroll := ui.NewScrollState()
	var state inlineedit.State
	h := testkit.New(t, func() {
		ui.ScrollView().Style(st.Width(st.Fill), st.Height(st.Fill)).TrackScroll(scroll).Children(func() {
			inlineedit.View(&state, doc, inlineedit.Options{}).Style(st.NoShrink(true))
		})
	}, testkit.WithSize(620, 500), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	scroll.ScrollTo(0, 10000)
	h.SettleFrames(4)
	selectText(t, &state, doc, len(doc)-6, len(doc))
	h.SettleFrames(4)
	h.MustAccessNamed("Rewrite instruction")
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(4)
	if scroll.Y() < 400 {
		t.Fatalf("focus returned to document start: %v", scroll.Y())
	}
}
