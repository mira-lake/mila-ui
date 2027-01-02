package menu_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDropdownMenuHoverPreservesEditorFocus(t *testing.T) {
	for _, tc := range []struct {
		name      string
		keepFocus bool
		byEscape  bool
	}{
		{name: "plain/leave_grace", keepFocus: false, byEscape: false},
		{name: "plain/escape", keepFocus: false, byEscape: true},
		{name: "keepfocus/leave_grace", keepFocus: true, byEscape: false},
		{name: "keepfocus/escape", keepFocus: true, byEscape: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			draft := ui.NewSignal("hi")
			var editor, trigger ui.Element
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(24)).Children(func() {
					editor = ui.TextInput(draft).Label("Editor").Style(s.Width(220))
					row := ui.Row().Style(s.Gap(12))
					if tc.keepFocus {
						row.KeepFocus()
					}
					row.Children(func() {
						trigger = menu.DropdownMenu(open, []menu.MenuGroup{{
							Items: []menu.Entry{{ID: "one", Label: "One"}},
						}}, menu.Options{
							Label: prop.Str("Actions"),
							Hover: true,
						})
						if tc.keepFocus {
							trigger.KeepFocus()
						}
					})
					ui.Button("Parking")
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true)).Tester

			if err := tt.Focus("Editor"); err != nil {
				t.Fatal(err)
			}
			if !editor.Focused() {
				t.Fatal("setup: editor not focused")
			}

			if err := tt.Hover("Actions"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(600 * time.Millisecond)
			if !open.Peek() {
				t.Fatal("hover dwell did not open menu")
			}

			if tc.byEscape {
				tt.Key(0, ui.KeyEscape)
			} else {
				if err := tt.Hover("Parking"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(1200 * time.Millisecond)
			}
			tt.Frame()

			if open.Peek() {
				t.Fatal("menu did not close")
			}
			if !editor.Focused() || trigger.Focused() {
				t.Fatalf("editor focus not restored after hover menu close: editorFocused=%t triggerFocused=%t", editor.Focused(), trigger.Focused())
			}
			tt.Type("!")
			if got := draft.Peek(); got != "hi!" {
				t.Fatalf("editor input after hover close = %q, want %q", got, "hi!")
			}
		})
	}

	t.Run("trigger_focused_returns_to_trigger", func(t *testing.T) {
		open := ui.NewSignal(false)
		var trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(24)).Children(func() {
				trigger = menu.DropdownMenu(open, []menu.MenuGroup{{
					Items: []menu.Entry{{ID: "one", Label: "One"}},
				}}, menu.Options{
					Label: prop.Str("Actions"),
					Hover: true,
				})
				ui.Button("Parking")
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true)).Tester

		if err := tt.Focus("Actions"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Hover("Actions"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(600 * time.Millisecond)
		if !open.Peek() {
			t.Fatal("hover dwell did not open menu")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if open.Peek() || !trigger.Focused() {
			t.Fatalf("trigger focus not restored: open=%t triggerFocused=%t", open.Peek(), trigger.Focused())
		}
	})

	t.Run("unfocused_typeahead_returns_to_trigger", func(t *testing.T) {
		open := ui.NewSignal(false)
		activated := ""
		var trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(24)).Children(func() {
				trigger = menu.DropdownMenu(open, []menu.MenuGroup{{
					Items: []menu.Entry{
						{ID: "rename", Label: "Rename"},
						{ID: "export", Label: "Export session"},
					},
				}}, menu.Options{
					Label: prop.Str("Actions"),
					Hover: true,
					OnAction: func(id string) {
						activated = id
					},
				})
				ui.Button("Parking")
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true)).Tester

		if err := tt.Hover("Actions"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(600 * time.Millisecond)
		if !open.Peek() {
			t.Fatal("hover dwell did not open menu")
		}
		tt.Key(0, ui.KeyE)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if open.Peek() || activated != "export" || !trigger.Focused() {
			t.Fatalf("unfocused hover typeahead activation failed: open=%t activated=%q triggerFocused=%t", open.Peek(), activated, trigger.Focused())
		}
	})

	t.Run("unfocused_hover_focus_unmount_skips_open", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		open := ui.NewSignal(false)
		var trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(24)).Children(func() {
				ui.Show(mounted.Get, func() {
					trigger = menu.DropdownMenu(open, []menu.MenuGroup{{
						Items: []menu.Entry{{ID: "one", Label: "One"}},
					}}, menu.Options{
						Label: prop.Str("Actions"),
						Hover: true,
					})
					trigger.OnFocus(func(focused bool) {
						if focused {
							mounted.Set(false)
							ui.Flush()
						}
					})
				})
				ui.Button("Parking")
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true)).Tester

		if err := tt.Hover("Actions"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		if mounted.Peek() || trigger.Valid() || open.Peek() {
			t.Fatalf("unmounted hover trigger reopened menu: mounted=%t triggerValid=%t open=%t", mounted.Peek(), trigger.Valid(), open.Peek())
		}
	})
}

func TestSubmenuSearchRootCloseRestoresFocus(t *testing.T) {
	searchableGroups := func() []menu.MenuGroup {
		return []menu.MenuGroup{{Items: []menu.Entry{{
			ID:                "more",
			Label:             "More",
			SearchPlaceholder: "Find",
			Children: []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "alpha", Label: "Alpha"},
				{ID: "beta", Label: "Beta"},
			}}},
		}}}}
	}

	t.Run("programmatic_close_plain", func(t *testing.T) {
		open := ui.NewSignal(false)
		var trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
				trigger = menu.DropdownMenu(open, searchableGroups(), menu.Options{
					Label: prop.Str("Actions"),
					Width: 200,
				})
				ui.Button("After")
			})
		}, testkit.WithSize(900, 420), testkit.WithReduceMotion(true)).Tester

		if err := tt.Focus("Actions"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if !tt.Focused("Find") {
			t.Fatal("setup: submenu search input not focused")
		}

		open.Set(false)
		tt.Frame()
		if open.Peek() || !trigger.Focused() {
			t.Fatalf("programmatic close lost trigger focus: open=%t triggerFocused=%t", open.Peek(), trigger.Focused())
		}
	})

	t.Run("programmatic_close_keepfocus_editor", func(t *testing.T) {
		open := ui.NewSignal(false)
		draft := ui.NewSignal("abc")
		var editor, trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
				editor = ui.TextInput(draft).Label("Editor").Style(s.Width(220))
				ui.Row().KeepFocus().Children(func() {
					trigger = menu.DropdownMenu(open, searchableGroups(), menu.Options{
						Label: prop.Str("Actions"),
						Width: 200,
					}).KeepFocus()
				})
			})
		}, testkit.WithSize(900, 420), testkit.WithReduceMotion(true)).Tester

		if err := tt.Focus("Editor"); err != nil {
			t.Fatal(err)
		}
		menuClick(t, tt, "Actions")
		more := menuAccess(t, tt, ui.RoleMenuItem, "More").Bounds
		tt.MoveTo(more.Center())
		tt.Frame()
		if !tt.Focused("Find") {
			t.Fatal("setup: submenu search input not focused")
		}

		open.Set(false)
		tt.Frame()
		if open.Peek() || !editor.Focused() || trigger.Focused() {
			t.Fatalf("programmatic close lost editor focus: open=%t editorFocused=%t triggerFocused=%t", open.Peek(), editor.Focused(), trigger.Focused())
		}
	})

	t.Run("keepfocus_trigger_reclick", func(t *testing.T) {
		open := ui.NewSignal(false)
		draft := ui.NewSignal("abc")
		var editor, trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
				editor = ui.TextInput(draft).Label("Editor").Style(s.Width(220))
				ui.Row().KeepFocus().Children(func() {
					trigger = menu.DropdownMenu(open, searchableGroups(), menu.Options{
						Label: prop.Str("Actions"),
						Width: 200,
					}).KeepFocus()
				})
			})
		}, testkit.WithSize(900, 420), testkit.WithReduceMotion(true)).Tester

		if err := tt.Focus("Editor"); err != nil {
			t.Fatal(err)
		}
		menuClick(t, tt, "Actions")
		more := menuAccess(t, tt, ui.RoleMenuItem, "More").Bounds
		tt.MoveTo(more.Center())
		tt.Frame()
		if !tt.Focused("Find") {
			t.Fatal("setup: submenu search input not focused")
		}

		menuClick(t, tt, "Actions")
		tt.Frame()
		if open.Peek() || !editor.Focused() || trigger.Focused() {
			t.Fatalf("KeepFocus trigger reclick lost editor focus: open=%t editorFocused=%t triggerFocused=%t", open.Peek(), editor.Focused(), trigger.Focused())
		}
		tt.Type("d")
		if got := draft.Peek(); got != "abcd" {
			t.Fatalf("editor input after trigger reclick = %q, want %q", got, "abcd")
		}
	})

	t.Run("outside_keepfocus_click_plain", func(t *testing.T) {
		open := ui.NewSignal(false)
		var trigger, keepAux ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(24)).Children(func() {
				ui.Row().Style(s.Gap(160)).Children(func() {
					trigger = menu.DropdownMenu(open, searchableGroups(), menu.Options{
						Label: prop.Str("Actions"),
						Width: 200,
					})
					keepAux = ui.Button("KeepAux").KeepFocus()
				})
			})
		}, testkit.WithSize(900, 420), testkit.WithReduceMotion(true)).Tester

		menuClick(t, tt, "Actions")
		more := menuAccess(t, tt, ui.RoleMenuItem, "More").Bounds
		tt.MoveTo(more.Center())
		tt.Frame()
		if !tt.Focused("Find") {
			t.Fatal("setup: submenu search input not focused")
		}

		tt.ClickAt(keepAux.Bounds().Center())
		tt.Frame()
		if open.Peek() || !trigger.Focused() || keepAux.Focused() {
			t.Fatalf("outside KeepFocus click dropped focus: open=%t triggerFocused=%t keepAuxFocused=%t", open.Peek(), trigger.Focused(), keepAux.Focused())
		}
	})

	t.Run("outside_keepfocus_click_editor", func(t *testing.T) {
		open := ui.NewSignal(false)
		draft := ui.NewSignal("abc")
		var editor, trigger, keepAux ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(24)).Children(func() {
				editor = ui.TextInput(draft).Label("Editor").Style(s.Width(220))
				ui.Row().Style(s.Gap(160)).KeepFocus().Children(func() {
					trigger = menu.DropdownMenu(open, searchableGroups(), menu.Options{
						Label: prop.Str("Actions"),
						Width: 200,
					}).KeepFocus()
					keepAux = ui.Button("KeepAux").KeepFocus()
				})
			})
		}, testkit.WithSize(900, 420), testkit.WithReduceMotion(true)).Tester

		if err := tt.Focus("Editor"); err != nil {
			t.Fatal(err)
		}
		menuClick(t, tt, "Actions")
		more := menuAccess(t, tt, ui.RoleMenuItem, "More").Bounds
		tt.MoveTo(more.Center())
		tt.Frame()
		if !tt.Focused("Find") {
			t.Fatal("setup: submenu search input not focused")
		}

		tt.ClickAt(keepAux.Bounds().Center())
		tt.Frame()
		if open.Peek() || !editor.Focused() || trigger.Focused() || keepAux.Focused() {
			t.Fatalf("outside KeepFocus click lost editor focus: open=%t editorFocused=%t triggerFocused=%t keepAuxFocused=%t",
				open.Peek(), editor.Focused(), trigger.Focused(), keepAux.Focused())
		}
	})

	t.Run("nested_two_level_outside_keepfocus_click", func(t *testing.T) {
		open := ui.NewSignal(false)
		var trigger, keepAux ui.Element
		deepGroups := []menu.MenuGroup{{Items: []menu.Entry{{
			ID:    "level1",
			Label: "Level1",
			Children: []menu.MenuGroup{{Items: []menu.Entry{{
				ID:                "level2",
				Label:             "Level2",
				SearchPlaceholder: "FindDeep",
				Children:          []menu.MenuGroup{{Items: []menu.Entry{{ID: "leaf", Label: "Leaf"}}}},
			}}}},
		}}}}
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(24)).Children(func() {
				ui.Row().Style(s.Gap(480)).Children(func() {
					trigger = menu.DropdownMenu(open, deepGroups, menu.Options{
						Label: prop.Str("Actions"),
						Width: 160,
					})
					keepAux = ui.Button("KeepAux").KeepFocus()
				})
			})
		}, testkit.WithSize(1000, 420), testkit.WithReduceMotion(true)).Tester

		if err := tt.Focus("Actions"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if !tt.Focused("FindDeep") {
			t.Fatal("setup: deep submenu search input not focused")
		}

		tt.ClickAt(keepAux.Bounds().Center())
		tt.Frame()
		if open.Peek() || !trigger.Focused() || keepAux.Focused() {
			t.Fatalf("nested outside KeepFocus click dropped focus: open=%t triggerFocused=%t keepAuxFocused=%t", open.Peek(), trigger.Focused(), keepAux.Focused())
		}
	})

	t.Run("escape_left_tab_progression", func(t *testing.T) {
		open := ui.NewSignal(false)
		var trigger ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
				trigger = menu.DropdownMenu(open, searchableGroups(), menu.Options{
					Label: prop.Str("Actions"),
					Width: 200,
				})
			})
		}, testkit.WithSize(900, 420), testkit.WithReduceMotion(true)).Tester

		// Step-by-step Escape: clear query -> exit search -> close submenu -> close root.
		if err := tt.Focus("Actions"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyRight)
		tt.Type("al")
		if !tt.Focused("Find") {
			t.Fatal("setup: Find not focused")
		}
		tt.Key(0, ui.KeyEscape)
		if !tt.Focused("Find") || !tt.HasText("Beta") {
			t.Fatal("first Escape should clear query and stay in search")
		}
		tt.Key(0, ui.KeyEscape)
		if tt.Focused("Find") || !open.Peek() || !tt.HasText("Alpha") {
			t.Fatal("second Escape should leave search to submenu panel")
		}
		tt.Key(0, ui.KeyEscape)
		if !open.Peek() || !tt.Focused("More") || tt.HasText("Alpha") {
			t.Fatal("third Escape should close submenu and return to More")
		}
		tt.Key(0, ui.KeyEscape)
		if open.Peek() || !trigger.Focused() {
			t.Fatalf("fourth Escape should close root and focus trigger: open=%t focused=%t", open.Peek(), trigger.Focused())
		}

		// Left from submenu panel returns to More.
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEscape)
		tt.Key(0, ui.KeyLeft)
		if !open.Peek() || !tt.Focused("More") || tt.HasText("Alpha") {
			t.Fatal("Left should close submenu and return to More")
		}

		// Tab from Find closes entire menu and returns focus to trigger.
		tt.Key(0, ui.KeyRight)
		if !tt.Focused("Find") {
			t.Fatal("reopen submenu did not focus Find")
		}
		tt.Key(0, ui.KeyTab)
		if open.Peek() || !trigger.Focused() {
			t.Fatalf("Tab from search did not close menu and return focus: open=%t focused=%t", open.Peek(), trigger.Focused())
		}
	})
}

func TestActionMenuSwitchPreservesKeepFocusEditor(t *testing.T) {
	for _, tc := range []struct {
		name      string
		startCtx  bool
		clickTrig bool
	}{
		{name: "context_to_button_programmatic", startCtx: true, clickTrig: false},
		{name: "context_to_button_click_trigger", startCtx: true, clickTrig: true},
		{name: "button_to_context_programmatic", startCtx: false, clickTrig: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := menu.NewActionMenuState()
			draft := ui.NewSignal("hi")
			var editor, row, trigger ui.Element
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(20)).Children(func() {
					editor = ui.TextInput(draft).Label("Editor").Style(s.Width(220))
					row = ui.Row().Style(s.Width(360), s.Height(40), s.Align(s.Center), s.Justify(s.SpaceBetween)).KeepFocus().Label("TargetRow")
					row.Children(func() {
						ui.Text("Target")
						trigger = menu.ActionMenu(st, menu.ActionMenuOptions{
							ObjectID:     prop.Str("item-1"),
							TriggerLabel: prop.Str("Actions"),
							Actions: func() []menu.ActionItem {
								return []menu.ActionItem{
									{ID: "copy", Label: "Copy", OnInvoke: func(string) {}},
								}
							},
						}, row).KeepFocus()
					})
				})
			}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true)).Tester

			if err := tt.Focus("Editor"); err != nil {
				t.Fatal(err)
			}
			if !editor.Focused() {
				t.Fatal("setup: editor not focused")
			}

			if tc.startCtx {
				rb := row.Bounds()
				tt.RightClickAt(ui.Point{X: rb.X + 8, Y: rb.Center().Y})
				tt.Frame()
				if !st.IsContextOpen() {
					t.Fatal("setup: context menu did not open")
				}
				if tc.clickTrig {
					tt.ClickAt(trigger.Bounds().Center())
				} else {
					st.Open.Set(true)
				}
				tt.Frame()
				if !st.IsOpen() || st.IsContextOpen() {
					t.Fatalf("switch to button menu failed: open=%t ctx=%t", st.IsOpen(), st.IsContextOpen())
				}
			} else {
				tt.ClickAt(trigger.Bounds().Center())
				tt.Frame()
				if !st.IsOpen() {
					t.Fatal("setup: button menu did not open")
				}
				st.ContextOpen.Set(true)
				tt.Frame()
				if st.IsOpen() || !st.IsContextOpen() {
					t.Fatalf("switch to context menu failed: open=%t ctx=%t", st.IsOpen(), st.IsContextOpen())
				}
			}

			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if st.IsOpen() || st.IsContextOpen() {
				t.Fatalf("Escape did not close menu: open=%t ctx=%t", st.IsOpen(), st.IsContextOpen())
			}
			if !editor.Focused() || trigger.Focused() {
				t.Fatalf("ActionMenu switch stole focus from editor: editorFocused=%t triggerFocused=%t", editor.Focused(), trigger.Focused())
			}
			tt.Type("!")
			if got := draft.Peek(); got != "hi!" {
				t.Fatalf("editor input after Escape = %q, want %q", got, "hi!")
			}
		})
	}
}

func TestSubmenuSearchUnmountRestoresSurvivingEditorFocus(t *testing.T) {
	searchableGroups := func() []menu.MenuGroup {
		return []menu.MenuGroup{{Items: []menu.Entry{{
			ID:                "more",
			Label:             "More",
			SearchPlaceholder: "Find",
			Children: []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "alpha", Label: "Alpha"},
				{ID: "beta", Label: "Beta"},
			}}},
		}}}}
	}

	for _, kind := range []string{"dropdown", "context"} {
		t.Run(kind, func(t *testing.T) {
			mounted := ui.NewSignal(true)
			open := ui.NewSignal(false)
			draft := ui.NewSignal("abc")
			var editor, target ui.Element
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
					editor = ui.TextInput(draft).Label("Editor").Style(s.Width(220))
					ui.Show(mounted, func() {
						row := ui.Row().Style(s.Width(260), s.Height(36)).KeepFocus().Label("TargetRow")
						row.Children(func() {
							if kind == "dropdown" {
								target = menu.DropdownMenu(open, searchableGroups(), menu.Options{
									Label: prop.Str("Actions"),
									Width: 200,
								}).KeepFocus()
							} else {
								ui.Text("Target")
								target = row
								menu.ContextMenu(row, open, searchableGroups(), menu.ContextMenuOptions{
									Label: prop.Str("Context"),
									Width: 200,
								})
							}
						})
					})
				})
			}, testkit.WithSize(900, 420), testkit.WithReduceMotion(true)).Tester

			if err := tt.Focus("Editor"); err != nil {
				t.Fatal(err)
			}
			if !editor.Focused() {
				t.Fatal("setup: editor not focused")
			}

			if kind == "dropdown" {
				menuClick(t, tt, "Actions")
			} else {
				if err := tt.RightClick("TargetRow"); err != nil {
					t.Fatal(err)
				}
			}
			more := menuAccess(t, tt, ui.RoleMenuItem, "More").Bounds
			tt.MoveTo(more.Center())
			tt.Frame()
			if !tt.Focused("Find") {
				t.Fatal("setup: submenu search input not focused")
			}

			mounted.Set(false)
			tt.Frame()
			if open.Peek() || target.Valid() || !editor.Focused() {
				t.Fatalf("unmounting %s menu while submenu search focused lost editor focus: open=%t targetValid=%t editorFocused=%t",
					kind, open.Peek(), target.Valid(), editor.Focused())
			}
			tt.Type("d")
			if got := draft.Peek(); got != "abcd" {
				t.Fatalf("editor input after %s menu unmount = %q, want %q", kind, got, "abcd")
			}
		})
	}
}
