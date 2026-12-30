package list_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestActivateOnClick(t *testing.T) {
	var state list.State
	selected := ui.NewSignal("a")
	var calls []string
	items := []list.Item{
		{ID: "a", Title: "Alpha", Context: "context",
			Actions:  func() { ui.Button("More").OnClick(func() { calls = append(calls, "action") }) },
			Trailing: func() { ui.Button("Star").OnClick(func() { calls = append(calls, "star") }) },
		},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Disabled", Disabled: true},
	}
	h := testkit.New(t, func() {
		list.List(&state, items, list.Options{
			Label: prop.Str("Records"), SelectedID: selected.Get, ActivateOnClick: true,
			ActionsWidth: 90, TrailingWidth: 80,
			OnSelect: selected.Set, OnActivate: func(id string) { calls = append(calls, id) },
		})
	}, testkit.WithSize(450, 180))
	for _, p := range []ui.Point{
		h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds.Center(),
		h.MustAccessByRole(ui.RoleButton, "Alpha").Bounds.Center(),
	} {
		h.ClickAt(p)
		if !slices.Equal(calls, []string{"a"}) {
			t.Fatalf("first click at %v: %v", p, calls)
		}
		h.ClickCount(p, 2)
		h.ClickCount(p, 3)
		if !slices.Equal(calls, []string{"a"}) {
			t.Fatalf("multiple clicks at %v: %v", p, calls)
		}
		calls = nil
	}
	h.MustClick("More")
	h.MustClick("Star")
	h.ClickAt(h.MustAccessByRole(ui.RoleListItem, "Disabled").Bounds.Center())
	if !slices.Equal(calls, []string{"action", "star"}) {
		t.Fatalf("child or disabled click: %v", calls)
	}
	state.Focus()
	h.Frame()
	h.Key(0, ui.KeyDown)
	h.Frame()
	if selected.Peek() != "b" || len(calls) != 2 {
		t.Fatalf("arrow selected %q, calls %v", selected.Peek(), calls)
	}
	h.KeyRepeat(0, ui.KeyUp)
	h.Frame()
	if selected.Peek() != "a" || len(calls) != 2 {
		t.Fatal("held arrow did not move selection independently")
	}
	h.KeyRepeat(0, ui.KeyDown)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(calls, []string{"action", "star", "b"}) {
		t.Fatalf("enter: %v", calls)
	}
}

func TestTimelineRowClickSelectsBeforeActivation(t *testing.T) {
	var state list.State
	var calls []string
	h := testkit.New(t, func() {
		list.List(&state, []list.Item{{ID: "a", Title: "Alpha"}}, list.Options{
			Timeline: true, ActivateOnClick: true,
			OnSelect:   func(id string) { calls = append(calls, "select "+id) },
			OnActivate: func(id string) { calls = append(calls, "activate "+id) },
		})
	})
	h.ClickAt(h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds.Center())
	if !slices.Equal(calls, []string{"select a", "activate a"}) {
		t.Fatalf("calls %v", calls)
	}
}

func TestActivateOnClickAllowsTouchScroll(t *testing.T) {
	var state list.State
	var items []list.Item
	for id := 'a'; id <= 'z'; id++ {
		items = append(items, list.Item{ID: string(id), Title: string(id)})
	}
	h := testkit.New(t, func() {
		list.List(&state, items, list.Options{ActivateOnClick: true, OnActivate: func(id string) { t.Errorf("swipe activated %q", id) }})
	}, testkit.WithSize(330, 160))
	start := h.MustAccessByRole(ui.RoleListItem, "e").Bounds.Center()
	end := ui.Point{X: start.X, Y: start.Y - 95}
	h.FingerDown(start)
	h.FingerMove(end)
	h.FingerUp(end)
	h.Frame()
	if r, ok := h.AccessByRole(ui.RoleListItem, "a"); ok && r.Bounds.H > 0 {
		t.Fatal("swipe did not scroll list")
	}
}
