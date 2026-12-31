package menu_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuNavigationAfterFocusedActionChanges(t *testing.T) {
	for _, kind := range []string{"header", "footer", "disabled", "self-disable"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			changed := ui.NewSignal(false)
			h := testkit.New(t, func() {
				menu.DropdownMenu(open, func() []menu.MenuGroup {
					group := menu.MenuGroup{ID: "group", Items: []menu.Entry{
						{ID: "alpha", Label: "Alpha", Disabled: changed.Get(), KeepOpen: true},
						{ID: "beta", Label: "Beta"},
					}}
					if kind == "header" && !changed.Get() {
						group.ActionLabel = "Reset"
						group.OnAction = func() { changed.Set(true) }
					}
					return []menu.MenuGroup{group}
				}, menu.Options{
					Label:    prop.Str("Options"),
					OnAction: func(string) { changed.Set(true) },
					Footer: func() []menu.MenuFooterAction {
						if kind == "footer" && !changed.Get() {
							return []menu.MenuFooterAction{{ID: "footer", Label: "Footer"}}
						}
						return nil
					},
				})
			}, testkit.WithSize(640, 480))
			tt := h.Tester
			menuClick(t, tt, "Options")
			tt.Key(0, ui.KeyHome)
			want := "Alpha"
			if kind == "footer" {
				tt.Key(0, ui.KeyEnd)
				want = "Footer"
			} else if kind == "header" {
				want = "Reset"
			}
			if !tt.Focused(want) {
				t.Fatalf("expected focus on %s", want)
			}
			if kind == "self-disable" || kind == "header" {
				tt.Key(0, ui.KeyEnter)
			} else {
				changed.Set(true)
			}
			tt.Frame()
			tt.Frame()
			tt.Key(0, ui.KeyEnd)
			if !changed.Peek() || !tt.Focused("Beta") {
				t.Fatal("navigation stopped after action changed")
			}
			tt.Key(0, ui.KeyEscape)
			if open.Peek() || !tt.Focused("Options") {
				t.Fatal("Escape did not return focus")
			}
		})
	}
}

func TestActionMenuCancelFocus(t *testing.T) {
	for _, kind := range []string{"pointer", "keyboard", "invalidate"} {
		t.Run(kind, func(t *testing.T) {
			st := menu.NewActionMenuState()
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				menu.ActionMenu(st, menu.ActionMenuOptions{
					TriggerLabel: prop.Str("Actions"), CancelLabel: prop.Str("Cancel"),
					Actions: func() []menu.ActionItem {
						return []menu.ActionItem{
							{ID: "archive", Label: "Archive", ConfirmLabel: "Confirm", Disabled: disabled.Get(), OnInvoke: func(string) {}},
							{ID: "pin", Label: "Pin", OnInvoke: func(string) {}},
						}
					},
				}, ui.Element{})
			}, testkit.WithSize(640, 480))
			tt := h.Tester
			menuClick(t, tt, "Actions")
			menuClick(t, tt, "Archive")
			tt.Key(0, ui.KeyEnd)
			if !tt.Focused("Cancel") {
				t.Fatal("Cancel did not receive focus")
			}
			switch kind {
			case "pointer":
				menuClick(t, tt, "Cancel")
			case "keyboard":
				tt.Key(0, ui.KeyEnter)
			case "invalidate":
				disabled.Set(true)
			}
			tt.Frame()
			tt.Key(0, ui.KeyEnd)
			if st.ArmedID() != "" || !tt.Focused("Pin") {
				t.Fatal("lost keyboard navigation after Cancel disappeared")
			}
			tt.Key(0, ui.KeyEscape)
			if !tt.Focused("Actions") {
				t.Fatal("Escape did not restore focus")
			}
		})
	}
}

func TestActionMenuCallbackOwnsFocus(t *testing.T) {
	for _, kind := range []string{"stay", "dismiss"} {
		t.Run(kind, func(t *testing.T) {
			st := menu.NewActionMenuState()
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					editor := ui.TextInput(ui.NewSignal("")).Label("Editor")
					menu.ActionMenu(st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{ID: "archive", Label: "Archive", ConfirmLabel: "Confirm", OnInvoke: func(string) {
							if kind == "dismiss" {
								st.Dismiss()
							}
							editor.Focus()
						}}}
					}}, ui.Element{})
				})
			}, testkit.WithSize(640, 480))
			tt := h.Tester
			menuClick(t, tt, "Actions")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyEnter)
			if !tt.Focused("Editor") || st.IsOpen() != (kind == "stay") {
				t.Fatal("lost callback focus or open state")
			}
		})
	}
}

func TestActionMenuCallbackCanReopen(t *testing.T) {
	for _, kind := range []string{"button", "context"} {
		t.Run(kind, func(t *testing.T) {
			st := menu.NewActionMenuState()
			wasOpen, invoked, dismissed := false, false, false
			h := testkit.New(t, func() {
				row := ui.Row().TabStop(true).Label("Target")
				row.Children(func() {
					ui.Text("Row")
					menu.ActionMenu(st, menu.ActionMenuOptions{
						TriggerLabel: prop.Str("Actions"),
						OnDismiss:    func() { dismissed = true },
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{ID: "step", Label: "Step", OnInvoke: func(string) {
								invoked = true
								wasOpen = st.IsOpen() || st.IsContextOpen()
								if kind == "context" {
									st.ContextOpen.Set(true)
								} else {
									st.Open.Set(true)
								}
							}}}
						},
					}, row)
				})
			}, testkit.WithSize(640, 480))
			tt := h.Tester
			if kind == "context" {
				if err := tt.Focus("Target"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyContextMenu)
			} else {
				menuClick(t, tt, "Actions")
			}
			menuClick(t, tt, "Step")
			tt.Frame()
			if !invoked || wasOpen || dismissed || !tt.HasText("Step") || st.IsOpen() != (kind == "button") || st.IsContextOpen() != (kind == "context") {
				t.Fatalf("invoked=%t sawOpen=%t dismissed=%t open=%t context=%t", invoked, wasOpen, dismissed, st.IsOpen(), st.IsContextOpen())
			}
		})
	}
}

func TestMenuSubmenuDisableRespectsExternalFocus(t *testing.T) {
	disabled := ui.NewSignal(false)
	var editor ui.Element
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			editor = ui.TextInput(ui.NewSignal("")).Label("Editor")
			menu.DropdownMenu(ui.NewSignal(false), func() []menu.MenuGroup {
				return []menu.MenuGroup{{Items: []menu.Entry{{
					ID: "projects", Label: "Projects", Disabled: disabled.Get(),
					Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "one", Label: "Project One"}}}},
				}}}}
			}, menu.Options{Label: prop.Str("Options"), OnAction: func(string) {}})
		})
	}, testkit.WithSize(640, 480))
	tt := h.Tester
	menuClick(t, tt, "Options")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	editor.Focus()
	tt.Frame()
	if !tt.Focused("Editor") || !tt.HasText("Project One") {
		t.Fatal("expected editor and open submenu")
	}
	disabled.Set(true)
	tt.Frame()
	if !tt.Focused("Editor") || tt.HasText("Project One") {
		t.Fatal("closing submenu stole focus")
	}
}

func TestActionMenuHomeClearsHeader(t *testing.T) {
	h := testkit.New(t, func() {
		menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{
			TriggerLabel: prop.Str("Actions"), Title: prop.Str("Project"), Detail: prop.Str("Description"), MaxHeight: 180,
			Actions: func() []menu.ActionItem {
				var items []menu.ActionItem
				for _, name := range []string{"First", "Second", "Third", "Fourth", "Fifth", "Last"} {
					items = append(items, menu.ActionItem{ID: name, Label: name, OnInvoke: func(string) {}})
				}
				return items
			},
		}, ui.Element{})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	menuClick(t, h.Tester, "Actions")
	h.Key(0, ui.KeyEnd)
	if last, ok := h.AccessNamed("Last"); !ok || last.Offscreen || !last.Focused {
		t.Fatal("End did not show the last action")
	}
	h.Key(0, ui.KeyHome)
	h.SettleFrames(2)
	header, first := h.MustFind("Description"), h.MustFind("First")
	if !h.Focused("First") || first.Y < header.Y+header.H {
		t.Fatalf("first action %v hidden by header %v", first, header)
	}
	panel := menuAccess(t, h.Tester, ui.RoleMenu, "Actions").Bounds
	y := panel.Y + panel.H - 20
	h.Scroll(ui.Point{X: panel.X + 2, Y: y}, 0, 400)
	h.Frame()
	if h.MustFind("First").Y >= first.Y {
		t.Fatal("left edge did not scroll down")
	}
	h.Scroll(ui.Point{X: panel.X + panel.W - 2, Y: y}, 0, -400)
	h.Frame()
	if h.MustFind("First").Y != first.Y {
		t.Fatal("right edge did not scroll back")
	}
}

func TestMenuHomeClearsHeader(t *testing.T) {
	for _, header := range []string{"Description", "Search"} {
		t.Run(header, func(t *testing.T) {
			groups := []menu.MenuGroup{{}}
			for _, name := range []string{"First", "Second", "Third", "Fourth", "Fifth", "Sixth", "Last"} {
				groups[0].Items = append(groups[0].Items, menu.Entry{ID: name, Label: name})
			}
			h := testkit.New(t, func() {
				opts := menu.Options{Label: prop.Str("Actions"), MaxHeight: 180, OnAction: func(string) {}}
				if header == "Search" {
					groups = []menu.MenuGroup{{Items: []menu.Entry{{ID: "tools", Label: "Tools", SearchPlaceholder: header, Children: groups}}}}
				} else {
					opts.Title, opts.Detail = prop.Str("Project"), prop.Str(header)
				}
				menu.DropdownMenu(ui.NewSignal(false), groups, opts)
			}, testkit.WithSize(850, 480), testkit.WithReduceMotion(true))
			menuClick(t, h.Tester, "Actions")
			if header == "Search" {
				h.Key(0, ui.KeyHome)
				h.Key(0, ui.KeyRight)
				h.Key(0, ui.KeyDown)
			}
			h.Key(0, ui.KeyEnd)
			if last, ok := h.AccessNamed("Last"); !ok || last.Offscreen || !last.Focused {
				t.Fatal("End did not show the last item")
			}
			h.Key(0, ui.KeyHome)
			h.SettleFrames(2)
			top, first := h.MustFind(header), h.MustFind("First")
			if !h.Focused("First") || first.Y < top.Y+top.H {
				t.Fatalf("first item %v hidden by %v", first, top)
			}
		})
	}
}

func TestMenuNavigationBeforeResizedFrame(t *testing.T) {
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{
			{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"},
		}}}, menu.Options{Label: prop.Str("Options"), OnAction: func(string) {}})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	menuClick(t, h.Tester, "Options")
	h.Key(0, ui.KeyHome)
	if !h.Focused("Alpha") {
		t.Fatal("missing initial focus")
	}
	// Change the content size without presenting the next frame yet.
	c.SetZoom(1.1)
	h.Key(0, ui.KeyDown)
	if !h.Focused("Beta") {
		t.Fatal("navigation lost during resize")
	}
}
