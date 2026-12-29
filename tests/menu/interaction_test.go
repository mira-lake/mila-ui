package menu_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuCompetingPress(t *testing.T) {
	for _, target := range []string{"Reset", "Footer", "Run", "Arm", "Empty"} {
		t.Run(target, func(t *testing.T) {
			open := ui.NewSignal(false)
			var st menu.ActionMenuState
			calls := 0
			invoke := func(string) { calls++ }
			groups := []menu.MenuGroup{{ID: "group", Label: "Group", ActionLabel: "Reset", OnAction: func() { calls++ }, Items: []menu.Entry{{ID: "other", Label: "Other"}}}}
			h := testkit.New(t, func() {
				if target == "Run" || target == "Arm" {
					menu.ActionMenu(&st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), ObjectID: prop.Str("a"), Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{ID: "other", Label: "Other", OnInvoke: invoke}, {ID: "run", Label: "Run", OnInvoke: invoke}, {ID: "arm", Label: "Arm", ConfirmLabel: "Sure", OnInvoke: invoke}}
					}}, ui.Element{})
					open = st.Open
				} else {
					menu.DropdownMenu(open, groups, menu.Options{Label: prop.Str("Actions"), OnAction: invoke, Footer: func() []menu.MenuFooterAction { return []menu.MenuFooterAction{{ID: "footer", Label: "Footer"}} }})
				}
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.MustClick("Actions")
			if target == "Empty" {
				p := h.MustFind("Reset").Center()
				h.Press(p, 0)
				groups[0].Items = nil
				h.Release(p)
			} else {
				a, b := h.MustFind("Other").Center(), h.MustFind(target).Center()
				h.PressButton(a, 0, 1)
				h.PressButton(b, 2, 1)
				h.ReleaseButton(b, 0)
				h.ReleaseButton(b, 2)
			}
			if calls != 0 || !open.Peek() || st.ArmedID() != "" {
				t.Fatalf("calls=%d open=%v armed=%q", calls, open.Peek(), st.ArmedID())
			}
		})
	}
}

func TestActionMenuChangedTarget(t *testing.T) {
	for _, mutation := range []string{"move", "object", "duration", "click"} {
		t.Run(mutation, func(t *testing.T) {
			var st menu.ActionMenuState
			obj := "A"
			calls := 0
			invoke := func(string) { calls++ }
			list := []menu.ActionItem{{ID: "run", Label: "Run", HoldDuration: 500 * time.Millisecond, OnInvoke: invoke}, {ID: "other", Label: "Other", OnInvoke: invoke}}
			if mutation == "click" {
				list[0].HoldDuration = 0
			}
			rev := ui.NewSignal(false)
			h := testkit.New(t, func() {
				menu.ActionMenu(&st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), ObjectID: func() string { return obj }, Actions: func() []menu.ActionItem { rev.Get(); return list }}, ui.Element{})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.MustClick("Actions")
			p := h.MustFind("Run").Center()
			h.Press(p, 0)
			h.Tester.Advance(200 * time.Millisecond)
			switch mutation {
			case "move":
				list[0], list[1] = list[1], list[0]
				rev.Set(true)
			case "duration":
				list[0].HoldDuration = time.Second
			default:
				obj = "B"
			}
			h.Tester.Frame()
			h.Tester.Advance(400 * time.Millisecond)
			h.Release(p)
			if calls != 0 {
				t.Fatal("changed target invoked")
			}
		})
	}
}

func TestMenuNavigationAfterChanges(t *testing.T) {
	for _, mode := range []string{"reorder", "remove", "convert", "keep", "deep", "deepPress"} {
		t.Run(mode, func(t *testing.T) {
			a, b, c := menu.Entry{ID: "a", Label: "Alpha"}, menu.Entry{ID: "b", Label: "Beta"}, menu.Entry{ID: "c", Label: "Gamma"}
			group := func(items ...menu.Entry) []menu.MenuGroup { return []menu.MenuGroup{{ID: "g", Items: items}} }
			sub := menu.Entry{ID: "sub", Label: "Sub", Children: group(a, b, c)}
			outer := menu.Entry{ID: "outer", Label: "Outer", Children: group(sub)}
			data := ui.NewSignalFunc(group(sub, c), nil)
			if mode == "reorder" {
				data.Set(group(a, b, c))
			}
			if mode == "deep" || mode == "deepPress" {
				data.Set(group(outer))
			}
			got := ""
			h := testkit.New(t, func() {
				menu.DropdownMenu(ui.NewSignal(true), data.Get, menu.Options{Width: 190, Label: prop.Str("Actions"), OnAction: func(id string) { got = id }})
			}, testkit.WithSize(960, 480), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			tt.Key(0, ui.KeyHome)
			if mode != "reorder" {
				tt.Key(0, ui.KeyRight)
			}
			want := "c"
			switch mode {
			case "reorder":
				data.Set(group(a, c, b))
			case "remove":
				data.Set(group(c))
			case "convert":
				sub.Children = nil
				data.Set(group(sub, c))
			case "keep":
				sub.KeepOpen = true
				data.Set(group(sub, c))
				want = "a"
			case "deep", "deepPress":
				tt.Key(0, ui.KeyRight)
				if mode == "deepPress" {
					p := h.MustFind("Alpha").Center()
					tt.Press(p, 0)
					data.Peek()[0].Items[0].Children[0].Items[0].Children[0].Items[0] = c
					tt.Release(p)
					if got != "" {
						t.Fatalf("changed deep command ran %s", got)
					}
					return
				}
				sub.Children = group(b, c)
				outer.Children = group(sub)
				data.Set(group(outer))
				want = "b"
			}
			tt.Frame()
			tt.Frame()
			if mode == "reorder" {
				tt.Key(0, ui.KeyDown)
			}
			if mode == "remove" || mode == "convert" {
				tt.Key(0, ui.KeyEnd)
			}
			tt.Key(0, ui.KeyEnter)
			if got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		})
	}
}

func TestMenuRevealAtStationaryPointer(t *testing.T) {
	for _, target := range []string{"Reset", "Footer", "Shift"} {
		t.Run(target, func(t *testing.T) {
			items := make([]menu.Entry, 24)
			for i := range items {
				id := fmt.Sprintf("Item %02d", i)
				items[i] = menu.Entry{ID: id, Label: id}
			}
			got := ""
			g := menu.MenuGroup{Label: "Group", ActionLabel: "Reset", OnAction: func() { got = "Reset" }, Items: items}
			h := testkit.New(t, func() {
				o := menu.Options{Label: prop.Str("Actions"), MaxHeight: 140, OnAction: func(id string) { got = id }}
				if target != "Shift" {
					o.Footer = func() []menu.MenuFooterAction { return []menu.MenuFooterAction{{ID: "Footer", Label: "Footer"}} }
				}
				menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{g}, o)
			}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			tt.MoveTo(h.MustFind("Item 01").Center())
			want := target
			if target == "Shift" {
				tt.Key(ui.Shift, ui.KeyEnd)
				want = "Item 23"
			} else {
				tt.Key(0, ui.KeyEnd)
			}
			if target == "Reset" {
				tt.Key(0, ui.KeyHome)
			}
			tt.Key(0, ui.KeyEnter)
			if got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		})
	}
}

func TestMenuCloseOwnership(t *testing.T) {
	for _, mode := range []string{"hide", "reopen", "leaf", "hover", "type", "external"} {
		t.Run(mode, func(t *testing.T) {
			open, hidden, search := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(mode == "type")
			dismiss := 0
			var st menu.ActionMenuState
			var editor *ui.TextInputElement
			h := testkit.New(t, func() {
				if mode == "leaf" {
					menu.ActionMenu(&st, menu.ActionMenuOptions{ContextOnly: true, ObjectID: prop.Str("test"), Actions: func() []menu.ActionItem {
						return []menu.ActionItem{{ID: "one", Label: "One", OnInvoke: func(string) {}}}
					}}, ui.Text("Target"))
					return
				}
				ui.Column().Hidden(hidden).Children(func() {
					trigger := menu.DropdownMenu(open, func() []menu.MenuGroup {
						sub := menu.Entry{ID: "sub", Label: "Sub", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "abc", Label: "Apple"}, {ID: "xyz", Label: "Pear"}}}}}
						if search.Get() {
							sub.SearchPlaceholder = "Find"
						}
						return []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}, sub}}}
					}, menu.Options{Hover: true, Label: prop.Str("Actions"), OnDismiss: func() { dismiss++ }, OnAction: func(string) { open.Set(true) }})
					if mode == "hover" {
						trigger.OnHover(func(bool) {})
					}
					editor = ui.TextInput(ui.NewSignal(""))
					editor.Label("Outside")
				})
			}, testkit.WithSize(820, 480), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			switch mode {
			case "leaf":
				st.ContextOpen.Set(true)
				tt.Frame()
				tt.Frame()
				if st.ContextOpen.Peek() {
					t.Fatal("leaf retained open request")
				}
				return
			case "hide":
				h.MustClick("Actions")
				hidden.Set(true)
				tt.Frame()
				tt.Frame()
				if dismiss != 0 || open.Peek() {
					t.Fatalf("hidden anchor dismissals=%d open=%v", dismiss, open.Peek())
				}
				return
			case "reopen":
				h.MustClick("Actions")
				h.MustClick("Run")
				tt.Frame()
				if !open.Peek() || !tt.HasText("Run") || dismiss != 0 {
					t.Fatal("action lost synchronous reopen")
				}
				tt.Key(0, ui.KeyEscape)
				if dismiss != 1 || open.Peek() {
					t.Fatal("action suppressed later dismissal")
				}
				return
			}
			tt.MoveTo(h.MustFind("Actions").Center())
			tt.Advance(220 * time.Millisecond)
			if !open.Peek() {
				t.Fatal("hover did not open")
			}
			if mode == "hover" {
				return
			}
			tt.MoveTo(h.MustFind("Sub").Center())
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText("Apple") {
				t.Fatal("missing submenu")
			}
			if mode == "external" {
				editor.Focus()
				tt.Frame()
				search.Set(true)
				tt.Frame()
				tt.Frame()
				if !editor.Focused() {
					t.Fatal("search took editor focus")
				}
				return
			}
			tt.Type("app")
			if tt.HasText("Pear") || !tt.HasText("Apple") {
				t.Fatal("search lost input")
			}
			tt.MoveTo(ui.Point{X: 800, Y: 450})
			tt.Advance(400 * time.Millisecond)
			if !open.Peek() || dismiss != 0 {
				t.Fatal("hover closed during editing")
			}
		})
	}
}

func TestActionMenuLocalizedLabels(t *testing.T) {
	for _, label := range []prop.Text{nil, prop.Str("")} {
		var st menu.ActionMenuState
		h := testkit.New(t, func() {
			menu.ActionMenu(&st, menu.ActionMenuOptions{ObjectID: prop.Str("obj"), TriggerLabel: label, CancelLabel: label, Actions: func() []menu.ActionItem {
				return []menu.ActionItem{{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm", OnInvoke: func(string) {}}}
			}}, ui.Element{})
		}, testkit.WithSize(420, 320))
		h.Tester.SetLocale("zh-Hans")
		h.Tester.Frame()
		menuAccess(t, h.Tester, ui.RoleMenuButton, "更多操作")
		h.Tester.SetLocale("en")
		h.Tester.Frame()
		h.MustClick("More actions")
		h.MustClick("Delete")
		h.MustClick("Cancel")
		if st.ArmedID() != "" || !st.Open.Peek() {
			t.Fatal("cancel did not disarm")
		}
	}
}

func TestMenuGuardExpiry(t *testing.T) {
	h := testkit.New(t, func() {
		menu.DropdownMenu(ui.NewSignal(true), menuChoices(), menu.Options{MaxHeight: 80, Label: prop.Str("Actions"), OnAction: func(string) {}})
	}, testkit.WithSize(420, 360))
	tt := h.Tester
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	h.SettleFrames(4)
	h.MustFocus("Open")
	if !tt.Focused("Open") {
		t.Fatal("guard outlived reveal")
	}
}

func TestMenuLongGroupAction(t *testing.T) {
	const label = "A very very long group action that should still fit in a very small space"
	h := testkit.New(t, func() {
		groups := menuChoices()
		groups[0].ActionLabel = label
		groups[0].OnAction = func() {}
		menu.DropdownMenu(ui.NewSignal(true), groups, menu.Options{Width: 210, Label: prop.Str("Actions"), OnAction: func(string) {}})
	}, testkit.WithSize(460, 320))
	if r := h.MustFind(label); r.W > 210 || r.X < 0 {
		t.Fatal(r)
	}
}

func TestMenuOffscreenHold(t *testing.T) {
	st := menu.NewActionMenuState()
	called := false
	list := placementActions(24)
	list[23].HoldDuration = time.Second
	list[23].OnInvoke = func(string) { called = true }
	h := testkit.New(t, func() {
		menu.ActionMenu(st, menu.ActionMenuOptions{MaxHeight: 100, TriggerLabel: prop.Str("Actions"), ObjectID: prop.Str("abc"), Actions: func() []menu.ActionItem { return list }}, ui.Element{})
	}, testkit.WithSize(500, 360))
	h.MustClick("Actions")
	tt := h.Tester
	const label = "Command 24"
	if !menuAccess(t, tt, ui.RoleMenuItem, label).Offscreen {
		t.Fatal("last action is already visible")
	}
	// Tester.Focus sets keyboard focus directly without requesting a reveal.
	if err := tt.Focus(label); err != nil {
		t.Fatal(err)
	}
	if row := menuAccess(t, tt, ui.RoleMenuItem, label); !row.Focused || !row.Offscreen {
		t.Fatalf("expected keyboard focus outside the viewport: %+v", row)
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(time.Second)
	tt.KeyRelease(0, ui.KeySpace)
	if called {
		t.Fatal("invoked unseen item")
	}
}

func TestMenuInvalidFooterDismiss(t *testing.T) {
	footer := []menu.MenuFooterAction{{ID: "end", Label: "End"}}
	dismissed := 0
	h := testkit.New(t, func() {
		menu.DropdownMenu(ui.NewSignal(true), menuChoices(), menu.Options{Label: prop.Str("Actions"), OnAction: func(string) { t.Error("invoked") }, OnDismiss: func() { dismissed++ }, Footer: func() []menu.MenuFooterAction { return footer }})
	}, testkit.WithSize(460, 320))
	p := h.MustFind("End").Center()
	h.Press(p, 0)
	footer = nil
	h.Release(p)
	if dismissed != 0 {
		t.Fatal("stale activation counted as dismissal")
	}
}

func TestActionMenuConfirmationEligibility(t *testing.T) {
	st := menu.NewActionMenuState()
	calls := 0
	invoke := func(string) { calls++ }
	hold := ui.NewSignal(time.Duration(0))
	h := testkit.New(t, func() {
		menu.ActionMenu(st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), ObjectID: prop.Str("x"), Actions: func() []menu.ActionItem {
			return []menu.ActionItem{
				{Label: "Missing", ConfirmLabel: "Invalid confirmation", OnInvoke: invoke},
				{ID: "a", Label: "Alpha", ConfirmLabel: "Confirm Alpha", OnInvoke: invoke, HoldDuration: hold.Get()},
				{ID: "b", Label: "Beta", ConfirmLabel: "Confirm Beta", OnInvoke: invoke},
			}
		}}, ui.Element{})
	}, testkit.WithSize(540, 480), testkit.WithReduceMotion(true))
	tt := h.Tester
	h.MustClick("Actions")
	if a, ok := tt.AccessByRole(ui.RoleMenuItem, "Missing"); !ok || !a.Disabled || tt.HasText("Invalid confirmation") {
		t.Error("missing ID must retain the original disabled label")
	}
	for _, name := range []string{"Alpha", "Beta"} {
		h.MustClick(name)
		h.MustClick("Confirm " + name)
	}
	if calls != 2 || st.DispatchedID() != "b" {
		t.Fatalf("calls=%d last=%q", calls, st.DispatchedID())
	}
	for _, name := range []string{"Alpha", "Beta", "Missing"} {
		if !menuAccess(t, tt, ui.RoleMenuItem, name).Disabled {
			t.Errorf("action remains enabled: %s", name)
		}
	}
	hold.Set(time.Second)
	h.SettleFrames(2)
	p := h.MustFind("Alpha").Center()
	h.Press(p, 0)
	tt.Advance(time.Second)
	h.Release(p)
	if calls != 2 || !st.IsOpen() {
		t.Fatal("confirmed action was dispatched again after changing to hold")
	}
	st.Dismiss()
	h.Frame()
	h.MustClick("Actions")
	if menuAccess(t, tt, ui.RoleMenuItem, "Alpha").Disabled {
		t.Fatal("new opening retained old confirmation")
	}
}

func TestMenuGroupSpaceTarget(t *testing.T) {
	label := ui.NewSignal("Reset")
	got := ""
	h := testkit.New(t, func() {
		menu.DropdownMenu(ui.NewSignal(true), func() []menu.MenuGroup {
			name := label.Get()
			return []menu.MenuGroup{{ID: "group", Label: "Group", ActionLabel: name, OnAction: func() { got = name }, Items: []menu.Entry{{ID: "other", Label: "Other"}}}}
		}, menu.Options{Label: prop.Str("Actions")})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyHome)
	if !h.Focused("Reset") {
		t.Fatal("group action not focused")
	}
	h.KeyPress(0, ui.KeySpace)
	label.Set("Clear")
	h.Frame()
	h.KeyRelease(0, ui.KeySpace)
	if got != "" {
		t.Fatalf("released on %q", got)
	}
	h.Key(0, ui.KeySpace)
	if got != "Clear" {
		t.Fatal("fresh Space failed")
	}
}

func TestNestedActionHoldReturnsFocus(t *testing.T) {
	var st menu.ActionMenuState
	calls := 0
	h := testkit.New(t, func() {
		menu.ActionMenu(&st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
			return []menu.ActionItem{{ID: "more", Label: "More", Children: []menu.ActionItem{{ID: "delete", Label: "Delete", HoldDuration: time.Second, OnInvoke: func(string) { calls++ }}}}}
		}}, ui.Element{})
	}, testkit.WithSize(800, 440), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyRight)
	if !h.Focused("Delete") {
		t.Fatal("child not focused")
	}
	h.KeyPress(0, ui.KeySpace)
	h.Advance(time.Second)
	h.KeyRelease(0, ui.KeySpace)
	if calls != 1 || !h.Focused("Actions") {
		t.Fatalf("calls=%d focus=%t", calls, h.Focused("Actions"))
	}
}

func TestActionSiblingRetiresHoverBranch(t *testing.T) {
	var st menu.ActionMenuState
	h := testkit.New(t, func() {
		menu.ActionMenu(&st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
			return []menu.ActionItem{{ID: "more", Label: "More", Children: []menu.ActionItem{{ID: "child", Label: "Child", OnInvoke: func(string) {}}}}, {ID: "other", Label: "Other", OnInvoke: func(string) {}}}
		}}, ui.Element{})
	}, testkit.WithSize(800, 440), testkit.WithReduceMotion(true))
	h.MustClick("Actions")
	h.MoveTo(h.MustFind("More").Center())
	if !h.HasText("Child") {
		t.Fatal("child missing")
	}
	h.Key(0, ui.KeyDown)
	if !h.Focused("Other") || h.HasText("Child") {
		t.Fatal("sibling retained hover branch")
	}
}

func TestMenuSearchPageKeyKeepsSession(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "more", Label: "More", SearchPlaceholder: "Find", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "child", Label: "Child"}}}}}}}}, menu.Options{Label: prop.Str("Actions"), Hover: true, OnAction: func(string) {}})
	}, testkit.WithSize(900, 440), testkit.WithReduceMotion(true))
	h.MoveTo(h.MustFind("Actions").Center())
	h.Advance(250 * time.Millisecond)
	h.MoveTo(h.MustFind("More").Center())
	h.Advance(250 * time.Millisecond)
	h.MustFocus("Find")
	h.Key(0, ui.KeyPageDown)
	h.MoveTo(ui.Point{X: 890, Y: 430})
	h.Advance(400 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("PageDown lost keyboard session")
	}
}

func TestArmedActionMovesSection(t *testing.T) {
	var st menu.ActionMenuState
	section := ui.NewSignal(0)
	h := testkit.New(t, func() {
		menu.ActionMenu(&st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem {
			return []menu.ActionItem{{ID: "delete", Label: "Delete", Section: section.Get(), ConfirmLabel: "Confirm", OnInvoke: func(string) { t.Fatal("unexpected invocation") }}}
		}}, ui.Element{})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	h.MustClick("Actions")
	h.MustClick("Delete")
	if st.ArmedID() != "delete" {
		t.Fatal("action not armed")
	}
	section.Set(1)
	h.Frame()
	if st.ArmedID() != "" || h.HasText("Confirm") {
		t.Fatal("confirmation followed a different path")
	}
}

func TestArmedActionSubmenuIdentity(t *testing.T) {
	var st menu.ActionMenuState
	calls := 0
	actions := func(reorder, move bool) []menu.ActionItem {
		del := menu.ActionItem{ID: "delete", Label: "Delete", ConfirmLabel: "Confirm", OnInvoke: func(string) { calls++ }}
		first := menu.ActionItem{ID: "first", Label: "First", Children: []menu.ActionItem{{ID: "copy", Label: "Copy", OnInvoke: func(string) {}}}}
		second := menu.ActionItem{ID: "second", Label: "Second", Children: []menu.ActionItem{{ID: "pin", Label: "Pin", OnInvoke: func(string) {}}}}
		if move {
			second.Children = append(second.Children, del)
		} else if reorder {
			first.Children = append(first.Children, del)
		} else {
			first.Children = append([]menu.ActionItem{del}, first.Children...)
		}
		return []menu.ActionItem{first, second}
	}
	source := ui.NewSignalFunc(actions(false, false), nil)
	h := testkit.New(t, func() {
		menu.ActionMenu(&st, menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: source.Get}, ui.Element{})
	}, testkit.WithSize(800, 420), testkit.WithReduceMotion(true))
	h.MustClick("Actions")
	h.MustClick("First")
	h.MustClick("Delete")
	for _, reorder := range []bool{false, true} {
		source.Set(actions(reorder, false))
		h.Frame()
		if st.ArmedID() != "delete" || !h.HasText("Confirm") || calls != 0 {
			t.Fatalf("same path lost confirmation after replacement, reorder=%t", reorder)
		}
	}
	source.Set(actions(false, true))
	h.Frame()
	if st.ArmedID() != "" {
		t.Fatal("confirmation followed the action to another submenu")
	}
	h.MustClick("Second")
	h.MustClick("Delete")
	if st.ArmedID() != "delete" || calls != 0 {
		t.Fatal("new path did not require separate confirmation")
	}
	h.MustClick("Confirm")
	if calls != 1 {
		t.Fatalf("confirmed calls=%d", calls)
	}
}

func TestPopupPreservesTriggerKeyUp(t *testing.T) {
	open := ui.NewSignal(false)
	down, up := 0, 0

	h := testkit.New(t, func() {
		btn := ui.Button("Actions")
		btn.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyF2 {
				down++
			}
			return k.Key == ui.KeyF2
		})
		btn.OnKeyUp(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyF2 {
				up++
			}
			return k.Key == ui.KeyF2
		})

		parts := btn.MenuBase(open)
		menu.BuildPopup(parts, []menu.MenuGroup{
			{Items: []menu.Entry{{ID: "run", Label: "Run"}}},
		}, menu.Options{}, true)
	})

	h.MustFocus("Actions")
	h.Key(0, ui.KeyF2)

	if down != 1 || up != 1 || open.Peek() {
		t.Fatalf("down=%d up=%d open=%v", down, up, open.Peek())
	}
}
