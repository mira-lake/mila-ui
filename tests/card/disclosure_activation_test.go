package card_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestExpandableCardSaveHeldEnter(t *testing.T) {
	open := ui.NewSignal(true)
	saves := 0

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("before")
			card.ExpandableCard(open, card.ExpandableCardOptions{
				Title: prop.Str("C"),
			}, func() {
				ui.Button("save").OnClick(func() {
					saves++
					open.Set(false)
				})
			})
			ui.Button("after")
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("save") {
		t.Fatal("expected focus on save button inside card")
	}

	h.KeyPress(0, ui.KeyEnter)
	if saves != 1 || open.Peek() || !h.Focused("C") {
		t.Fatalf("save did not fold and return focus to header: saves=%d open=%t focusedC=%t", saves, open.Peek(), h.Focused("C"))
	}

	h.Advance(500 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)

	if open.Peek() {
		t.Fatal("held Enter repeat re-expanded card after save collapsed it")
	}
	h.Key(0, ui.KeyEnter)
	if !open.Peek() {
		t.Fatal("fresh Enter did not reopen card")
	}
}
