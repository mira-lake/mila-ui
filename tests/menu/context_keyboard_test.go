package menu_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestContextMenuKeyboardAnchorAndFocus(t *testing.T) {
	open := ui.NewSignal(false)
	scroll := ui.NewScrollState()
	var target ui.Element
	calls := 0
	h := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Size(s.Fill, s.Fill), s.Padding(24)).Children(func() {
			ui.Box().Style(s.Height(100), s.NoShrink(true))
			target = ui.Column().Style(s.Width(340), s.Height(120), s.NoShrink(true), s.Padding(12)).
				Focusable().Label("Target")
			target.Children(func() { ui.Button("Child") })
			menu.ContextMenu(target, open, []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "disabled", Label: "Disabled", Disabled: true},
				{ID: "run", Label: "Run"},
				{ID: "stop", Label: "Stop"},
			}}}, menu.ContextMenuOptions{
				Label: prop.Str("Commands"), Width: 200, OnAction: func(string) { calls++ },
			})
			ui.Box().Style(s.Height(700), s.NoShrink(true))
		})
	}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
	tt := h.Tester
	h.MustFocus("Target")
	check := func(owner string, mods ui.Modifiers, key ui.Key) {
		t.Helper()
		r := target.Bounds()
		tt.Key(mods, key)
		p := menuAccess(t, tt, ui.RoleMenu, "Commands").Bounds
		if p.X != r.X || p.Y != r.Y+min(r.H, 32) {
			t.Errorf("keyboard menu at %+v, want target anchor %+v", p, r)
		}
		if !open.Peek() || !tt.Focused("Run") || calls != 0 {
			t.Errorf("keyboard entry: open=%v focused=%v calls=%d", open.Peek(), tt.Focused("Run"), calls)
		}
		tt.Key(0, ui.KeyEscape)
		if open.Peek() || !tt.Focused(owner) {
			t.Fatalf("Escape did not return to %q", owner)
		}
	}
	check("Target", ui.Shift, ui.KeyF10)
	check("Target", 0, ui.KeyContextMenu)
	pt := target.Bounds().Center()
	tt.RightClickAt(pt)
	if p := menuAccess(t, tt, ui.RoleMenu, "Commands").Bounds; p.X != pt.X || p.Y != pt.Y || tt.Focused("Run") {
		t.Fatalf("pointer opening at %+v gave %+v with first item focused=%v", pt, p, tt.Focused("Run"))
	}
	tt.Key(0, ui.KeyEscape)
	tt.MoveTo(ui.Point{X: 500, Y: 20})
	check("Target", ui.Shift, ui.KeyF10)
	before := target.Bounds()
	scroll.ScrollTo(0, 60)
	tt.Frame()
	if target.Bounds().Y >= before.Y {
		t.Fatal("scroll did not move target")
	}
	check("Target", 0, ui.KeyContextMenu)
	h.MustFocus("Child")
	// A descendant invokes the bound target menu and keeps its own return focus.
	check("Child", ui.Shift, ui.KeyF10)
}

func TestContextMenuKeyboardEdges(t *testing.T) {
	for _, tc := range []struct {
		name string
		x, y float32
		dir  ui.Direction
		flip bool
	}{
		{"below", 100, 60, ui.LeftToRight, false},
		{"rtl", 280, 60, ui.RightToLeft, false},
		{"bottom right", 514, 348, ui.LeftToRight, true},
		{"bottom left", 6, 348, ui.RightToLeft, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var target ui.Element
			h := testkit.New(t, func() {
				target = ui.Box().Style(s.Position(s.Absolute), s.Left(tc.x), s.Top(tc.y), s.Size(88, 24),
					s.BorderWidth(1, 5, 2, 3)).
					Direction(tc.dir).Focusable().Label("Target")
				menu.ContextMenu(target, open, []menu.MenuGroup{{
					Label: "Actions", ActionLabel: "Reset", OnAction: func() { t.Fatal("opening ran the group action") },
					Items: []menu.Entry{{ID: "run", Label: "Run"}},
				}}, menu.ContextMenuOptions{
					Label: prop.Str("Commands"), Width: 184,
					OnAction: func(string) { t.Fatal("opening ran the command") },
				})
			}, testkit.WithSize(608, 380), testkit.WithReduceMotion(true))
			tt := h.Tester
			h.MustFocus("Target")
			tt.Key(0, ui.KeyContextMenu)
			p := menuAccess(t, tt, ui.RoleMenu, "Commands").Bounds
			r := target.Bounds()
			if p.X < 12 || p.Y < 12 || p.X+p.W > 608-12 || p.Y+p.H > 380-12 {
				t.Fatalf("unconstrained keyboard menu %+v", p)
			}
			if !tc.flip {
				if p.Y != r.Y+r.H || tc.dir == ui.LeftToRight && p.X != r.X || tc.dir == ui.RightToLeft && p.X+p.W != r.X+r.W {
					t.Fatalf("menu %+v is not aligned with %s target %+v", p, tc.dir, r)
				}
			} else if p.Y+p.H != min(r.Y+r.H, 380-12) {
				t.Fatalf("menu %+v did not flip above the anchor of %+v", p, r)
			}
			if !tt.Focused("Reset") {
				t.Fatal("first group action did not get focus")
			}
			tt.Key(0, ui.KeyEscape)
			if open.Peek() || !tt.Focused("Target") {
				t.Fatal("Escape did not return to target")
			}
		})
	}
}

func TestContextMenuKeyboardRebind(t *testing.T) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(false)
	bound := ui.NewSignal(ui.Element{}).OwnedWrite()
	var a, b ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(36), s.Gap(40)).Children(func() {
			a = ui.Button("First")
			b = ui.Button("Second")
			bound.Set(a)
			ui.DynamicOn(bound.Get, func(target ui.Element) {
				menu.ContextMenu(target, open, []menu.MenuGroup{{Items: []menu.Entry{
					{ID: "copy", Label: "Copy"},
				}}}, menu.ContextMenuOptions{
					Label: prop.Str("Commands"), Disabled: disabled.Get,
					OnAction:  func(string) { t.Fatal("rebinding invoked a command") },
					OnDismiss: func() { t.Fatal("retiring a binding invoked dismissal") },
				})
			})
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	tt := h.Tester
	keyOpen := func(name string, target ui.Element) {
		t.Helper()
		h.MustFocus(name)
		tt.Key(ui.Shift, ui.KeyF10)
		p := menuAccess(t, tt, ui.RoleMenu, "Commands").Bounds
		if r := target.Bounds(); p.Y != r.Y+min(r.H, 32) {
			t.Fatalf("new target opened at %+v for %+v", p, r)
		}
		if !tt.Focused("Copy") {
			t.Fatal("new binding did not focus the first available command")
		}
	}
	checkClosed := func() {
		t.Helper()
		tt.Frame()
		if open.Peek() || tt.HasText("Copy") {
			t.Fatal("keyboard popup survived retirement")
		}
	}
	keyOpen("First", a)
	bound.Set(b)
	checkClosed()
	keyOpen("Second", b)
	disabled.Set(true)
	checkClosed()
	tt.Key(0, ui.KeyContextMenu)
	checkClosed()
	disabled.Set(false)
	tt.Frame()
	keyOpen("Second", b)
	bound.Set(ui.Element{})
	checkClosed()
	tt.Key(0, ui.KeyContextMenu)
	checkClosed()
	bound.Set(a)
	tt.Frame()
	keyOpen("First", a)
}

func TestContextMenuKeyboardReopen(t *testing.T) {
	open, checked := ui.NewSignal(false), ui.NewSignal(false)
	dismisses, clicks := 0, 0
	var target ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(48)).Children(func() {
			target = ui.ButtonBase().Style(s.Size(300, 100)).Label("Target").OnClick(func() { clicks++ })
			menu.ContextMenu(target, open, []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "show", Label: "Show", Checked: checked, KeepOpen: true},
			}}}, menu.ContextMenuOptions{
				Label: prop.Str("Settings"),
				OnDismiss: func() {
					dismisses++
					open.Set(dismisses == 1)
				},
			})
		})
	}, testkit.WithSize(640, 380), testkit.WithReduceMotion(true))
	tt := h.Tester
	h.MustFocus("Target")
	tt.Key(ui.Shift, ui.KeyF10)
	p := menuAccess(t, tt, ui.RoleMenu, "Settings").Bounds
	tt.Key(0, ui.KeyEscape)
	if dismisses != 1 || !open.Peek() || !tt.Focused("Show") || menuAccess(t, tt, ui.RoleMenu, "Settings").Bounds != p {
		t.Fatal("synchronous reopen lost keyboard placement or focus")
	}
	tt.Key(0, ui.KeySpace)
	if !checked.Peek() || !open.Peek() || dismisses != 1 {
		t.Fatal("check action did not stay open")
	}
	r := target.Bounds()
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + 10})
	if clicks != 1 || dismisses != 2 || open.Peek() {
		t.Fatalf("outside press on target: clicks=%d dismisses=%d open=%v", clicks, dismisses, open.Peek())
	}
	tt.Key(0, ui.KeyContextMenu)
	open.Set(false)
	tt.Frame()
	if dismisses != 2 || !tt.Focused("Target") || tt.HasText("Show") {
		t.Fatal("programmatic close did not silently restore focus")
	}
	tt.RightClickAt(r.Center())
	if q := menuAccess(t, tt, ui.RoleMenu, "Settings").Bounds; q.X != r.Center().X || q.Y != r.Center().Y {
		t.Fatalf("pointer inherited keyboard position %+v", q)
	}
}

func TestNestedContextMenuKeyboardOwnership(t *testing.T) {
	for _, innerAction := range []bool{false, true} {
		outerOpen, innerOpen := ui.NewSignal(false), ui.NewSignal(false)
		action := menu.NewActionMenuState()
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			outer := ui.Column().Style(s.Width(450), s.Height(240))
			outer.Children(func() {
				inner := ui.Column().Style(s.Width(200), s.Height(100))
				inner.Children(func() { ui.Button("Child") })
				if innerAction {
					menu.ActionMenu(action, menu.ActionMenuOptions{ContextOnly: true, Disabled: disabled.Get, Actions: func() []menu.ActionItem { return placementActions(1) }}, inner)
				} else {
					menu.ContextMenu(inner, innerOpen, menuChoices(), menu.ContextMenuOptions{Disabled: disabled.Get})
				}
			})
			menu.ContextMenu(outer, outerOpen, menuChoices(), menu.ContextMenuOptions{})
		}, testkit.WithSize(600, 400))
		h.MustFocus("Child")
		tt := h.Tester
		for _, key := range []ui.Key{ui.KeyContextMenu, ui.KeyF10} {
			var mods ui.Modifiers
			if key == ui.KeyF10 {
				mods = ui.Shift
			}
			tt.Key(mods, key)
			if outerOpen.Peek() || !(innerOpen.Peek() || action.IsContextOpen()) {
				t.Errorf("wrong menu for key %v, action=%v", key, innerAction)
			}
			tt.Key(0, ui.KeyEscape)
		}
		disabled.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyContextMenu)
		if !outerOpen.Peek() {
			t.Error("disabled child did not defer to outer menu")
		}
	}
}
