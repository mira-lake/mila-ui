package hovercard

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDelayedSiblingAfterPanelFocus(t *testing.T) {
	ui.TakeTurn(t)
	var scope Scope
	var first *cardController
	var second ui.Element
	h := ui.NewTester(func() {
		ui.Column().Style(s.Padding(24), s.Gap(20)).Children(func() {
			opts := Options{Interactive: true, Scope: &scope, WarmDelay: SlowWarmDelay, Placement: EndStart}
			HoverCard(ui.Button("First"), opts, func() {
				first = captureParentCard(ui.Current(), nil)
				ui.Button("Inspect")
			})
			second = ui.Button("Second")
			HoverCard(second, opts, func() { ui.Text("Next") })
		})
	}, 720, 300)
	defer h.Close()
	h.Key(0, ui.KeyTab)
	h.Frame()
	if err := h.Focus("Inspect"); err != nil {
		t.Fatal(err)
	}
	h.MoveTo(second.Bounds().Center())
	if scope.pendingToken == 0 {
		t.Fatal("no pending sibling")
	}
	h.Advance(time.Second)
	if scope.pendingToken != 0 || scope.pendingCB != nil {
		t.Error("blocked sibling still pending")
	}
	if first == nil || !h.Focused("Inspect") {
		t.Fatal("first panel lost focus")
	}
	h.MoveTo(ui.Point{X: 680, Y: 270})
	scope.Dismiss()
	h.Frame()
	if first.anchorHoveredSig.Peek() {
		t.Error("keyboard dismissal synthesized hover")
	}
}

func TestInteractiveDismissWithoutPointer(t *testing.T) {
	ui.TakeTurn(t)
	var scope Scope
	var card *cardController
	h := ui.NewTester(func() {
		ui.Column().Style(s.Padding(24)).Children(func() {
			HoverCard(ui.Button("Anchor"), Options{Interactive: true, Scope: &scope, Placement: EndStart}, func() {
				card = captureParentCard(ui.Current(), nil)
				ui.Button("Inspect").OnClick(scope.Dismiss)
			})
		})
	}, 720, 300)
	defer h.Close()
	h.Key(0, ui.KeyTab)
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.Frame()
	if card == nil || !h.Focused("Inspect") {
		t.Fatal("missing keyboard focus in panel")
	}
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if !h.Focused("Anchor") || scope.Open() || card.anchorHoveredSig.Peek() {
		t.Errorf("restored=%t open=%t hovered=%t", h.Focused("Anchor"), scope.Open(), card.anchorHoveredSig.Peek())
	}
}
