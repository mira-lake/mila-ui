package hovercard

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func TestInteractiveExitRetiresAttachedActions(t *testing.T) {
	for _, mode := range []string{"popup", "inline", "live"} {
		t.Run(mode, func(t *testing.T) {
			ui.TakeTurn(t)
			var card *cardController
			var scope Scope
			var anchor ui.Element
			value := ui.NewSignal("")
			query := ui.NewSignal("")
			h := ui.NewTester(func() {
				ui.Column().Style(s.Padding(24)).Children(func() {
					anchor = ui.Button("Anchor")
					HoverCard(anchor, Options{Interactive: true, Scope: &scope, Placement: EndStart}, func() {
						card = captureParentCard(ui.Current(), nil)
						if mode == "popup" {
							picker.Select(value, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{Label: prop.Str("Model"), PopupSearch: true, Query: query, SearchPlaceholder: prop.Str("Find")})
						} else {
							picker.SearchSelect(query, value, []picker.SearchOption{{ID: "a", Label: "Alpha"}}, picker.SearchOptions{Label: prop.Str("Find"), OnSelect: value.Set})
						}
					})
				})
			}, 800, 600)
			defer h.Close()
			h.MoveTo(anchor.Bounds().Center())
			h.Advance(time.Second)
			h.Advance(time.Second)
			if mode == "popup" {
				trigger, ok := h.AccessByRole(ui.RolePopUpButton, "Model")
				if !ok {
					t.Fatal("no picker trigger")
				}
				h.ClickAt(trigger.Bounds.Center())
			} else if err := h.Click("Find"); err != nil {
				t.Fatal(err)
			}
			h.Type("Al")
			h.Frame()
			if card == nil || !scope.Open() || !h.Focused("Find") || card.reducedReader.Peek() || !h.HasText("Alpha") {
				t.Fatal("missing focused interactive layer before exit")
			}
			pt, ok := h.Find("Alpha")
			if !ok {
				t.Fatal("candidate not found")
			}
			if mode != "live" {
				card.dismiss(false)
			}
			h.Frame()
			if mode != "live" && scope.Open() {
				t.Fatal("card did not exit")
			}
			if mode == "popup" {
				if card.mountedPanel.Valid() {
					t.Error("focused popup retained during fade")
				}
				h.Key(0, ui.KeyEnter)
			} else {
				h.ClickAt(pt.Center())
			}
			if mode == "live" {
				if value.Peek() != "a" {
					t.Fatal("click did not commit before exit")
				}
				return
			}
			if value.Peek() != "" {
				t.Fatal("submitted during exit")
			}
		})
	}
}
