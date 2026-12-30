package card_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestExpandableCardHeldEscape(t *testing.T) {
	dlg := ui.NewSignal(false)
	open := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Button("before")
			ui.Button("open").OnClick(func() { dlg.Set(true) })
			ui.Dialog(dlg, func(ui.Element) {
				card.ExpandableCard(open, card.ExpandableCardOptions{
					Title: prop.Str("C"),
				}, func() {
					ui.Button("inside")
				})
			})
			ui.Button("after")
		})
	}, testkit.WithSize(520, 400), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("open") {
		t.Fatal("expected focus on open")
	}
	h.Key(0, ui.KeySpace)
	if !dlg.Peek() {
		t.Fatal("expected Dialog to open")
	}
	for range 4 {
		if h.Focused("inside") {
			break
		}
		h.Key(0, ui.KeyTab)
	}
	if !h.Focused("inside") {
		t.Fatal("expected focus on inside button")
	}

	h.KeyPress(0, ui.KeyEscape)
	if open.Peek() || !dlg.Peek() || !h.Focused("C") {
		t.Fatalf("first Escape failed: open=%t dlg=%t focusedC=%t", open.Peek(), dlg.Peek(), h.Focused("C"))
	}

	h.Advance(500 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)

	if !dlg.Peek() {
		t.Fatal("held Escape repeat closed parent Dialog")
	}
	h.Key(0, ui.KeyEscape)
	if dlg.Peek() {
		t.Fatal("fresh Escape did not close dialog")
	}
}
