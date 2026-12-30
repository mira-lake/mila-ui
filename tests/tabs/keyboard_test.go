package tabs_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestDeleteClosesOneTabPerPress(t *testing.T) {
	rows := ui.NewSignalFunc(gestureItems(), nil)
	selected := ui.NewSignal("a")
	var closed string
	h := searchFromBefore(t, func() {
		tabs.Tabs(selected, rows, tabs.Options{OnClose: func(id string) {
			closed += id
			rows.Set(rows.Peek()[1:])
		}})
	})
	h.KeyPress(0, ui.KeyRight)
	h.KeyRepeat(0, ui.KeyRight)
	h.KeyRelease(0, ui.KeyRight)
	if !h.Focused("Charlie") {
		t.Fatal("held arrow did not advance twice")
	}
	h.Key(0, ui.KeyHome)
	h.KeyPress(0, ui.KeyDelete)
	h.Advance(550 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyDelete)
	h.KeyRelease(0, ui.KeyDelete)
	if closed != "a" || !h.Focused("Bravo") {
		t.Fatalf("held Delete closed %q, want only Alpha and focus on Bravo", closed)
	}
	h.Key(0, ui.KeyDelete)
	h.Key(0, ui.KeyDelete)
	if closed != "abc" {
		t.Fatalf("three presses closed %q", closed)
	}
}

func TestHeldEscapeDismissesOnlyTabSearch(t *testing.T) {
	open := ui.NewSignal(false)
	selected := ui.NewSignal("a")
	h := searchFromBefore(t, func() {
		ui.Button("Launch").OnClick(func() { open.Set(true) })
		surface.Dialog(open, surface.DialogOptions{}, func() {
			ui.Button("First").AutoFocus()
			tabs.Tabs(selected, gestureItems(), tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Find")}})
		}, nil, nil)
	})
	h.Key(0, ui.KeyEnter)
	h.Advance(500 * time.Millisecond)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if !h.MustAccessByRole(ui.RoleTextField, "Find").Focused {
		t.Fatal("search did not open")
	}
	h.KeyPress(0, ui.KeyEscape)
	h.Advance(550 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !open.Peek() || !h.MustAccessByRole(ui.RoleButton, "Find").Focused {
		t.Fatal("held Escape should return to the search trigger inside the dialog")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("fresh Escape did not dismiss the dialog")
	}
}
