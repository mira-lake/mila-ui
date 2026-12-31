package list_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFocusedRowControlDoesNotSubmitAnotherSelectedItem(t *testing.T) {
	var state list.State
	var activated []string
	items := []list.Item{
		{ID: "a", Title: "Alpha"},
		{
			ID: "b", Title: "Beta", Actions: func() {
				ui.Button("Other action").OnClick(func() {})
			},
		},
	}
	h := testkit.New(t, func() {
		list.List(&state, items, list.Options{
			SelectedID:   prop.Str("a"),
			ActionsWidth: 100,
			OnActivate:   func(id string) { activated = append(activated, id) },
		})
	}, testkit.WithSize(320, 180))
	h.MustClick("Other action")
	h.Key(0, ui.KeyEnter)
	if len(activated) != 0 {
		t.Fatalf("child action submitted the selected native row: %v", activated)
	}
	title := h.MustAccessByRole(ui.RoleButton, "Beta")
	h.ClickAt(ui.Point{X: title.Bounds.X + title.Bounds.W/2, Y: title.Bounds.Y + title.Bounds.H/2})
	activated = nil
	h.Key(0, ui.KeyEnter)
	if len(activated) != 1 || activated[0] != "b" {
		t.Fatalf("focused title did not own Enter: %v", activated)
	}
}

func TestDeferredFocusAppliesWhenListBecomesVisible(t *testing.T) {
	var state list.State
	hidden := ui.NewSignal(false)
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
			list.List(&state, items, list.Options{Label: prop.Str("Deferred"), SelectedID: prop.Str("a")})
		})
	}, testkit.WithSize(320, 180))
	hidden.Set(true)
	state.Focus()
	h.Frame()
	if h.Focused("Deferred") {
		t.Fatal("hidden list took focus before becoming visible")
	}
	hidden.Set(false)
	h.Frame()
	if !h.Focused("Deferred") {
		node, _ := h.AccessByRole(ui.RoleList, "Deferred")
		t.Fatalf("deferred focus did not land on revealed list: %+v", node)
	}
}

func TestTitleNavigationActivatesSelectedRow(t *testing.T) {
	items := numberedItems(32)
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd, ui.KeyPageDown, ui.KeyPageUp} {
		var state list.State
		selected := ui.NewSignal(items[1].ID)
		var activated []string
		h := testkit.New(t, func() {
			list.List(&state, items, list.Options{
				SelectedID: selected.Get,
				OnSelect:   selected.Set,
				OnActivate: func(id string) { activated = append(activated, id) },
			}).Style(s.Size(320, 140))
		}, testkit.WithSize(340, 160))
		state.Focus()
		h.Frame()
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		if !h.MustAccessByRole(ui.RoleButton, items[1].Title).Focused {
			t.Fatal("Tab did not reach the second title")
		}
		h.Key(0, key)
		h.SettleFrames(3)
		id := selected.Peek()
		row := h.MustAccessByRole(ui.RoleListItem, "Record "+id)
		if id == items[1].ID || !row.Selected || row.Offscreen || len(activated) != 0 {
			t.Fatalf("key %v did not navigate independently: selection=%q calls=%v", key, id, activated)
		}
		h.Key(0, ui.KeyEnter)
		if len(activated) != 1 || activated[0] != id {
			t.Errorf("key %v selected %q but Enter activated %v", key, id, activated)
		}
	}
}

func TestTitleTypeAheadActivatesMatchAndRespectsShortcut(t *testing.T) {
	items := numberedItems(32)
	items[0].Title, items[1].Title, items[31].Title = "Alpha", "Beta", "Zebra"
	for _, tc := range []struct {
		key  ui.Key
		want list.Item
	}{{ui.KeyB, items[1]}, {ui.KeyZ, items[31]}} {
		t.Run(tc.want.Title, func(t *testing.T) {
			var state list.State
			selected := ui.NewSignal(items[0].ID)
			var activated []string
			var shortcut bool
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyR, func() { shortcut = true })
				list.List(&state, items, list.Options{
					SelectedID: selected.Get,
					OnSelect:   selected.Set,
					OnActivate: func(id string) { activated = append(activated, id) },
				}).Style(s.Size(320, 140))
			}, testkit.WithSize(340, 160))
			state.Focus()
			h.Frame()
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyR)
			if !shortcut || selected.Peek() != items[0].ID || !h.MustAccessByRole(ui.RoleButton, "Alpha").Focused {
				t.Fatal("window shortcut changed the selection or took title focus")
			}
			h.Key(0, tc.key)
			h.SettleFrames(3)
			row := h.MustAccessByRole(ui.RoleListItem, tc.want.Title)
			if !row.Selected || row.Offscreen || len(activated) != 0 {
				t.Fatalf("type-ahead did not select and reveal %q independently", tc.want.Title)
			}
			h.Key(0, ui.KeyEnter)
			if len(activated) != 1 || activated[0] != tc.want.ID {
				t.Fatalf("Enter after selecting %q activated %v", tc.want.ID, activated)
			}
		})
	}
}
