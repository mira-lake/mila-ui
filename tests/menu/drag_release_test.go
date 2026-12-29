package menu_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuDragReleaseAfterReopen(t *testing.T) {
	for _, tc := range []struct {
		name                string
		action, right, down bool
	}{
		{"dropdown/down", false, false, true},
		{"dropdown/open", false, false, false},
		{"context/open", false, true, false},
		{"action/down", true, false, true},
		{"action/open", true, false, false},
		{"action/context", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := menu.NewActionMenuState()
			open, label, button := st.Open, "Actions", 0
			if tc.right {
				open, label, button = st.ContextOpen, "Target", 1
			}

			item := ui.NewSignal(&menu.Entry{
				ID: "copy", Label: "Copy",
			})
			groups := func() []menu.MenuGroup {
				return []menu.MenuGroup{{
					Items: []menu.Entry{*item.Get()},
				}}
			}

			called := ""
			run := func(id string) { called += id }

			h := testkit.New(t, func() {
				if tc.action {
					menu.ActionMenu(st, menu.ActionMenuOptions{
						ObjectID:     prop.Str("A"),
						TriggerLabel: prop.Str("Actions"),
						Actions: func() []menu.ActionItem {
							e := item.Get()
							return []menu.ActionItem{{
								ID: e.ID, Label: e.Label,
								OnInvoke: func(obj string) {
									run(e.ID + "(" + obj + ")")
								},
							}}
						},
					}, ui.Button("Target"))
				} else if tc.right {
					menu.ContextMenu(
						ui.Button("Target"), open, groups,
						menu.ContextMenuOptions{OnAction: run},
					)
				} else {
					menu.DropdownMenu(open, groups, menu.Options{
						Label: prop.Str("Actions"), OnAction: run,
					})
				}
			})

			h.PressButton(h.MustFind(label).Center(), button, 1)
			pt := h.MustFind("Copy").Center()
			h.MoveTo(pt)

			h.Key(0, ui.KeyEscape)
			h.Frame()
			h.Frame()

			if open.Peek() || h.HasText("Copy") {
				t.Fatal("old panel still open")
			}

			item.Set(&menu.Entry{ID: "delete", Label: "Delete"})
			h.Frame()

			if tc.down {
				h.Key(0, ui.KeyDown)
			} else {
				open.Set(true)
			}
			h.Frame()

			if !open.Peek() || !h.HasText("Delete") || called != "" {
				t.Fatal("bad reopen", called)
			}

			h.ReleaseButton(pt, button)
			if called != "" {
				t.Fatalf("stale release invoked %q", called)
			}
			if !open.Peek() {
				t.Fatal("stale release closed the new popup")
			}
			h.Key(0, ui.KeyEscape)
			h.Frame()
			h.PressButton(h.MustFind(label).Center(), button, 1)
			pt = h.MustFind("Delete").Center()
			h.MoveTo(pt)
			h.ReleaseButton(pt, button)
			if called == "" {
				t.Fatal("fresh drag did not select the item")
			}
		})
	}
}
