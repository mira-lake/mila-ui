package inlineedit_test

import (
	"testing"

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
