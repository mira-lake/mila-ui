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
	accept := false
	h := searchFromBefore(t, func() {
		tabs.Tabs(selected, rows, tabs.Options{OnClose: func(id string) {
			closed += id
			if accept {
				rows.Set(rows.Peek()[1:])
			}
		}})
	})
	h.KeyPress(0, ui.KeyRight)
	h.KeyRepeat(0, ui.KeyRight)
	h.KeyRelease(0, ui.KeyRight)
	if !h.Focused("Charlie") {
		t.Fatal("held arrow did not advance twice")
	}
	h.KeyPress(0, ui.KeyDelete)
	h.KeyRepeat(0, ui.KeyDelete)
	h.KeyRelease(0, ui.KeyDelete)
	if closed != "c" || !h.Focused("Charlie") {
		t.Fatalf("declined close received %q, want one request for Charlie", closed)
	}
	accept, closed = true, ""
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
	holdEscape := func() {
		h.KeyPress(0, ui.KeyEscape)
		h.Advance(550 * time.Millisecond)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
	}
	h.Type("al")
	holdEscape()
	if field := h.MustAccessByRole(ui.RoleTextField, "Find"); !field.Focused || field.Value != "" {
		t.Fatal("first Escape should only clear the query")
	}
	holdEscape()
	if !open.Peek() || !h.MustAccessByRole(ui.RoleButton, "Find").Focused {
		t.Fatal("held Escape should return to the search trigger inside the dialog")
	}
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("fresh Escape did not dismiss the dialog")
	}
}

func TestClearingTabSearchLeavesHostEscapeAlone(t *testing.T) {
	selected := ui.NewSignal("a")
	calls := 0
	h := searchFromBefore(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { calls++ })
		tabs.Tabs(selected, gestureItems(), tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Find")}})
	})
	h.MustClick("Find")
	h.Type("al")
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Alpha") {
		t.Fatal("Enter did not select Alpha after clearing the query")
	}
	h.KeyPress(0, ui.KeyEscape)
	if err := h.Focus("Find"); err != nil {
		t.Fatal(err)
	}
	h.KeyRepeat(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if calls != 2 {
		t.Fatalf("host received %d Escape events, want press and repeat", calls)
	}
}
