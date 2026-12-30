package tabs_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func searchFromBefore(t *testing.T, body func()) *testkit.Harness {
	t.Helper()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12)).Children(func() {
			ui.Button("before").AutoFocus()
			body()
			ui.Button("after")
		})
	}, testkit.WithSize(720, 480))
	h.SetLocale("en")
	h.Advance(500 * time.Millisecond)
	h.Key(0, ui.KeyTab)
	return h
}

func TestSearchFocusSurvivesResultRemoval(t *testing.T) {
	sel := ui.NewSignal("b")
	rows := ui.NewSignalFunc([]tabs.Item{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}, nil)

	sent := 0

	h := searchFromBefore(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { sent++ })

		tabs.Tabs(sel, rows, tabs.Options{
			Search: &tabs.TabSearchOptions{
				Label: prop.Str("Find"),
			},
		})
	})

	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyTab)

	if !h.MustAccessByRole(ui.RoleButton, "Alpha").Focused {
		t.Fatal("row")
	}

	rows.Set(rows.Peek()[1:])
	h.Advance(500 * time.Millisecond)

	_, open := h.AccessByRole(ui.RoleDialog, "Find")
	focused := h.MustAccessByRole(ui.RoleTextField, "Find").Focused

	h.Key(0, ui.KeyEnter)
	if sent != 0 || !focused || !open {
		t.Fatal("open", open, "focused", focused, "sent", sent)
	}
}

func TestSearchHandoffIgnoresHeldEnter(t *testing.T) {
	for _, recent := range []bool{false, true} {
		selected := ui.NewSignal("c")
		rows := ui.NewSignalFunc([]tabs.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}, nil)
		closed := ui.NewSignalFunc([]tabs.TabSearchEntry{{ID: "d", Label: "Delta"}}, nil)
		h := searchFromBefore(t, func() {
			tabs.Tabs(selected, rows, tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Find"), RecentlyClosed: closed.Get}})
		})
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeyTab)
		if recent {
			for range 3 {
				h.Key(0, ui.KeyTab)
			}
			if !h.MustAccessByRole(ui.RoleButton, "Recently closed").Focused {
				t.Fatal("toggle not focused")
			}
			closed.Set(nil)
		} else {
			if !h.MustAccessByRole(ui.RoleButton, "Alpha").Focused {
				t.Fatal("result not focused")
			}
			rows.Set(rows.Peek()[1:])
		}
		h.Advance(500 * time.Millisecond)
		if !h.MustAccessByRole(ui.RoleTextField, "Find").Focused {
			t.Errorf("recent=%v search field not focused", recent)
		}
		h.KeyRepeat(0, ui.KeyEnter)
		if _, open := h.AccessByRole(ui.RoleDialog, "Find"); !open || selected.Peek() != "c" {
			t.Errorf("recent=%v open=%v selected=%q", recent, open, selected.Peek())
		}
		h.Key(0, ui.KeyEnter)
		if selected.Peek() == "c" {
			t.Errorf("recent=%v fresh Enter did not select", recent)
		}
	}
}

func TestSearchClickDuringOtherTabUpdate(t *testing.T) {
	selected := ui.NewSignal("b")
	rows := ui.NewSignalFunc([]tabs.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, nil)
	h := searchFromBefore(t, func() {
		tabs.Tabs(selected, rows, tabs.Options{Search: &tabs.TabSearchOptions{Label: prop.Str("Find")}})
	})
	h.Key(0, ui.KeyEnter)
	p := h.MustAccessByRole(ui.RoleButton, "Alpha").Bounds.Center()
	h.Press(p, 0)
	rows.Set([]tabs.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Updated"}})
	h.Frame()
	h.Release(p)
	if selected.Peek() != "a" {
		t.Fatalf("selected %q", selected.Peek())
	}
}

func TestLastTabRemovalReturnsFocusToSearch(t *testing.T) {
	for _, overflow := range []tabs.TabOverflowMode{tabs.TabOverflowScroll, tabs.TabOverflowCompress} {
		rows := ui.NewSignalFunc(gestureItems()[:2], nil)
		selected := ui.NewSignal("a")
		h := searchFromBefore(t, func() {
			tabs.Tabs(selected, rows, tabs.Options{
				Overflow: overflow,
				OnClose:  func(string) { rows.Set(rows.Peek()[1:]) },
				Search:   &tabs.TabSearchOptions{Label: prop.Str("Find"), EnableShortcut: true},
			})
		})
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyDelete)
		if !h.Focused("Bravo") {
			t.Fatalf("overflow=%v: search took focus from the remaining tab", overflow)
		}
		h.Key(0, ui.KeyDelete)
		if len(rows.Peek()) != 0 || !h.MustAccessByRole(ui.RoleButton, "Find").Focused {
			t.Fatalf("overflow=%v: closing the last tab did not focus search", overflow)
		}
		h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
		if !h.MustAccessByRole(ui.RoleTextField, "Find").Focused {
			t.Fatalf("overflow=%v: search shortcut did not focus the field", overflow)
		}
	}
}
