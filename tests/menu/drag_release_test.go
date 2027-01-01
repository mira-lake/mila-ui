package menu_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toolbar"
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

func TestPopupDragOwnership(t *testing.T) {
	for _, kind := range []string{"popup", "nested", "bar", "inline", "overflow", "folded"} {
		for _, reopen := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%t", kind, reopen), func(t *testing.T) {
				open := ui.NewSignal(false)
				var calls []string
				run := func(id string) { calls = append(calls, id) }
				leaf := []menu.MenuGroup{{Items: []menu.Entry{{ID: "copy", Label: "Copy"}}}}
				trigger := "Actions"
				h := testkit.New(t, func() {
					switch kind {
					case "bar":
						menubar.MenuBar(ui.NewSignal(""), []menubar.MenuBarMenu{{ID: "actions", Label: trigger, Groups: leaf}}, menubar.Options{OnAction: run})
					case "inline", "overflow", "folded":
						width := float32(400)
						item := toolbar.Item{ID: "tools", Label: "Tools", Children: leaf}
						if kind == "inline" {
							trigger = "Tools"
						} else {
							width = 40
						}
						if kind == "overflow" {
							item = toolbar.Item{ID: "copy", Label: "Copy"}
						}
						toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{item}}}, toolbar.Options{Width: width, MoreLabel: prop.Str("Actions"), OnAction: run})
					case "nested":
						menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "tools", Label: "Tools", Children: leaf}}}}, menu.Options{Label: prop.Str(trigger), OnAction: run})
					case "popup":
						parts := ui.MenuBase(open)
						parts.Trigger.Label(trigger).Children(func() { ui.Text(trigger) })
						menu.BuildPopup(parts, leaf, menu.Options{OnAction: run}, true)
					}
				}, testkit.WithSize(850, 450), testkit.WithReduceMotion(true))
				h.Press(h.MustFind(trigger).Center(), 0)
				if kind == "nested" || kind == "folded" {
					h.MoveTo(h.MustFind("Tools").Center())
					h.Advance(time.Second)
				}
				h.MoveTo(h.MustFind("Copy").Center())
				if reopen {
					h.Key(0, ui.KeyEscape)
					h.SettleFrames(2)
					if h.HasText("Copy") {
						t.Fatal("did not close")
					}
					if kind == "nested" || kind == "folded" {
						h.Key(0, ui.KeyRight)
					} else {
						h.Key(0, ui.KeyDown)
					}
					h.SettleFrames(2)
				}
				h.Release(h.MustFind("Copy").Center())
				if reopen && (len(calls) != 0 || !h.HasText("Copy")) || !reopen && len(calls) != 1 {
					t.Fatalf("actions %v, visible=%v", calls, h.HasText("Copy"))
				}
			})
		}
	}
}

func TestPopupSeparateTaps(t *testing.T) {
	for _, finger := range []bool{false, true} {
		t.Run(fmt.Sprintf("finger=%t", finger), func(t *testing.T) {
			calls := 0
			h := testkit.New(t, func() {
				menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{{ID: "save", Label: "Save"}}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) { calls++ }})
			}, testkit.WithReduceMotion(true))
			for _, name := range []string{"Actions", "Save"} {
				pt := h.MustFind(name).Center()
				if finger {
					h.FingerDown(pt)
					h.FingerUp(pt)
				} else {
					h.Press(pt, 0)
					h.Release(pt)
				}
			}
			if calls != 1 {
				t.Fatalf("got %d actions", calls)
			}
		})
	}
}

func TestActionDragInsideContextRow(t *testing.T) {
	calls := 0
	h := testkit.New(t, func() {
		row := ui.ButtonBase().Label("Object")
		row.Children(func() {
			ui.Text("Object")
			menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{
				TriggerLabel: prop.Str("Actions"),
				Actions: func() []menu.ActionItem {
					return []menu.ActionItem{{ID: "copy", Label: "Copy", OnInvoke: func(string) { calls++ }}}
				},
			}, row)
		})
	}, testkit.WithReduceMotion(true))
	h.Press(h.MustFind("Actions").Center(), 0)
	pt := h.MustFind("Copy").Center()
	h.MoveTo(pt)
	h.Release(pt)
	if calls != 1 {
		t.Fatal("drag from embedded trigger did not select")
	}
}

func TestMenuDragRetarget(t *testing.T) {
	for _, kind := range []string{"menu", "bar", "bar-return", "toolbar"} {
		t.Run(kind, func(t *testing.T) {
			bar := kind == "bar" || kind == "bar-return"
			var calls []string
			run := func(id string) { calls = append(calls, id) }
			other := []menu.MenuGroup{{Items: []menu.Entry{{ID: "new", Label: "New"}}}}
			target := menu.Entry{ID: "copy", Label: "Copy"}
			h := testkit.New(t, func() {
				if kind == "toolbar" {
					toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
						{ID: "tools", Label: "Tools", Children: other}, {ID: "copy", Label: "Copy"},
					}}}, toolbar.Options{Width: 40, MoreLabel: prop.Str("File"), OnAction: run})
					return
				}
				if bar {
					menubar.MenuBar(ui.NewSignal(""), []menubar.MenuBarMenu{
						{ID: "file", Label: "File", Groups: other},
						{ID: "edit", Label: "Edit", Groups: []menu.MenuGroup{{Items: []menu.Entry{target}}}},
					}, menubar.Options{OnAction: run})
					return
				}
				menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{
					{ID: "tools", Label: "Tools", Children: other}, target,
				}}}, menu.Options{Label: prop.Str("File"), OnAction: run})
			}, testkit.WithSize(850, 450), testkit.WithReduceMotion(true))
			h.Press(h.MustFind("File").Center(), 0)
			if bar {
				h.MoveTo(h.MustFind("Edit").Center())
			} else {
				h.MoveTo(h.MustFind("Tools").Center())
			}
			h.Advance(time.Second)
			if !bar && !h.HasText("New") {
				t.Fatal("submenu did not open")
			}
			label, id, previous := "Copy", "copy", "New"
			if kind == "bar-return" {
				h.MustFind("Copy")
				h.MoveTo(h.MustFind("File").Center())
				h.Advance(time.Second)
				label, id, previous = "New", "new", "Copy"
			}
			pt := h.MustFind(label).Center()
			h.MoveTo(pt)
			h.Advance(time.Second)
			if h.HasText(previous) {
				t.Fatal("previous menu stayed open")
			}
			h.Release(pt)
			if bar {
				if len(calls) != 0 || !h.HasText(label) {
					t.Fatalf("peer release invoked %v, open=%v", calls, h.HasText(label))
				}
				h.ClickAt(pt)
			}
			if len(calls) != 1 || calls[0] != id || h.HasText(label) {
				t.Fatalf("drag invoked %v, open=%v", calls, h.HasText(label))
			}
		})
	}
}

func TestMenuBarNestedDragRelease(t *testing.T) {
	for _, release := range []string{"leaf", "outside", "opener", "padding", "search", "sibling"} {
		t.Run(release, func(t *testing.T) {
			var calls []string
			groups := []menu.MenuGroup{{Items: []menu.Entry{{
				ID: "find", Label: "Find", SearchPlaceholder: "Search",
				Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "next", Label: "Find next"}}}},
			}, {ID: "paste", Label: "Paste"}}}}
			if release == "leaf" {
				groups[0].Items[0].SearchPlaceholder = ""
			}
			h := testkit.New(t, func() {
				menubar.MenuBar(ui.NewSignal(""), []menubar.MenuBarMenu{
					{ID: "file", Label: "File", Groups: []menu.MenuGroup{{Items: []menu.Entry{{ID: "new", Label: "New"}}}}},
					{ID: "edit", Label: "Edit", Groups: groups},
				}, menubar.Options{OnAction: func(id string) { calls = append(calls, id) }})
			}, testkit.WithSize(850, 450), testkit.WithReduceMotion(true))
			h.Press(h.MustFind("File").Center(), 0)
			h.MoveTo(h.MustFind("Edit").Center())
			h.Advance(time.Second)
			find := h.MustFind("Find")
			opener := find.Center()
			switch release {
			case "sibling":
				// Approach the submenu diagonally to keep the search field focused.
				opener.X = find.X + 4
			case "outside", "opener", "padding":
				pt := opener
				if release == "outside" {
					pt = ui.Point{X: 800, Y: 400}
				} else if release == "padding" {
					b := menuAccess(t, h.Tester, ui.RoleMenu, "Edit").Bounds
					pt = ui.Point{X: b.X + 3, Y: b.Center().Y}
				}
				h.MoveTo(pt)
				h.Release(pt)
			}
			h.MoveTo(opener)
			h.Advance(time.Second)
			pt := h.MustFind("Find next").Center()
			want := ""
			switch release {
			case "leaf":
				want = "next"
			case "search":
				h.Press(h.MustFind("Search").Center(), 0)
			case "sibling":
				paste := h.MustFind("Paste")
				pt = ui.Point{X: paste.X + paste.W - 8, Y: paste.Center().Y}
				want = "paste"
			}
			h.MoveTo(pt)
			if release == "sibling" && !h.Focused("Search") {
				t.Fatal("search lost focus before release")
			}
			h.Release(pt)
			h.SettleFrames(3)
			if len(calls) != 0 || !h.HasText("Find") {
				t.Fatalf("peer release invoked %v, open=%v", calls, h.HasText("Find"))
			}
			if want == "" {
				return
			}
			h.ClickAt(pt)
			h.SettleFrames(3)
			if len(calls) != 1 || calls[0] != want || !h.Focused("Edit") {
				t.Fatalf("calls=%v, focus returned=%t", calls, h.Focused("Edit"))
			}
		})
	}
}
