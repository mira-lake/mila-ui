package menubar_test

import (
	"context"
	"testing"
	"testing/synctest"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMenuBarMemoReplacesSubmenuWhileOpen(t *testing.T) {
	open := ui.NewSignal("")
	name := ui.NewSignal("First")
	var actions []string
	h := testkit.New(t, func() {
		menus := ui.NewMemoFunc(func() []menubar.MenuBarMenu {
			cmd := name.Get()
			children := []menu.MenuGroup{{Items: []menu.Entry{{ID: cmd, Label: cmd}}}}
			items := []menu.Entry{{ID: "recent", Label: "Recent", Children: children}}
			return []menubar.MenuBarMenu{{ID: "file", Label: "File", Groups: []menu.MenuGroup{{Items: items}}}}
		}, nil)
		menubar.MenuBar(open, menus, menubar.Options{OnAction: func(id string) { actions = append(actions, id) }})
	}, testkit.WithSize(500, 320))

	menuClick(t, h.Tester, "File")
	menuClick(t, h.Tester, "Recent")
	if !h.HasText("First") {
		t.Fatal("initial submenu did not open")
	}
	name.Set("Second")
	h.Frame()
	if h.HasText("First") || !h.HasText("Second") {
		t.Fatalf("open submenu retained old commands: %v", h.Texts())
	}
	if len(actions) != 0 {
		t.Fatalf("navigation or menu update invoked %v", actions)
	}
	menuClick(t, h.Tester, "Second")
	if len(actions) != 1 || actions[0] != "Second" || open.Peek() != "" {
		t.Fatalf("updated submenu actions=%v open=%q", actions, open.Peek())
	}
}

func TestMenuBarRebindWhileMenusPending(t *testing.T) {
	for _, test := range []struct {
		name    string
		key     ui.Key
		pointer bool
	}{
		{"escape", ui.KeyEscape, false},
		{"tab", ui.KeyTab, false},
		{"left", ui.KeyLeft, false},
		{"right", ui.KeyRight, false},
		{"pointer", ui.KeyLeft, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				first, next := ui.NewSignal("file"), ui.NewSignal("edit")
				owner := ui.NewSignal(first)
				ready := make(chan struct{})
				h := testkit.New(t, func() {
					menus := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) ([]menubar.MenuBarMenu, error) {
						select {
						case <-ready:
							return barMenus(nil), nil
						case <-ctx.Done():
							return nil, ctx.Err()
						}
					})
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
						ui.DynamicOn(owner.Get, func(sig *ui.Signal[string]) {
							menubar.MenuBar(sig, menus, menubar.Options{OnAction: func(string) {}})
						})
						ui.Button("Outside")
					})
				}, testkit.WithSize(500, 320))

				if first.Peek() != "file" || h.HasText("File") {
					t.Fatalf("pending menus changed the initial request: open=%q texts=%v", first.Peek(), h.Texts())
				}
				if err := h.Focus("Outside"); err != nil {
					t.Fatal(err)
				}
				owner.Set(next)
				h.Frame()
				if first.Peek() != "" || next.Peek() != "edit" {
					t.Fatalf("binding change while pending: first=%q next=%q", first.Peek(), next.Peek())
				}
				if !h.Focused("Outside") {
					t.Fatal("a pending popup took focus before loading")
				}
				close(ready)
				synctest.Wait()
				h.Frame()
				if !h.HasText("Copy") || h.HasText("New file") {
					t.Fatalf("resolved menus missed the current request: %v", h.Texts())
				}
				if test.pointer {
					copyItem := menuAccess(t, h.Tester, ui.RoleMenuItem, "Copy").Bounds
					h.MoveTo(ui.Point{X: copyItem.X + copyItem.W/2, Y: copyItem.Y + copyItem.H/2})
					if !h.Focused("Copy") {
						t.Fatal("pointer did not focus the loaded command")
					}
				} else if !menuAccess(t, h.Tester, ui.RoleMenu, "Edit").Focused || h.Focused("Copy") {
					t.Fatal("loaded popup did not start with keyboard focus on the panel")
				}
				h.Key(0, test.key)
				if test.key == ui.KeyEscape || test.key == ui.KeyTab {
					if next.Peek() != "" || !h.Focused("Edit") || h.HasText("Copy") {
						t.Fatalf("dismissal after loading: open=%q focusedEdit=%v", next.Peek(), h.Focused("Edit"))
					}
					return
				}
				if first.Peek() != "" || next.Peek() != "file" || !h.HasText("New file") {
					t.Fatalf("peer switch after loading: first=%q next=%q texts=%v", first.Peek(), next.Peek(), h.Texts())
				}
				h.Key(0, ui.KeyEscape)
				if next.Peek() != "" || !h.Focused("File") {
					t.Fatalf("Escape after loading: open=%q focused=%v", next.Peek(), h.Focused("File"))
				}
			})
		})
	}
}

func TestMissingBindingRendersNoControl(t *testing.T) {
	testkit.New(t, func() {
		if menubar.MenuBar(nil, []menubar.MenuBarMenu(nil), menubar.Options{}).Valid() {
			t.Error("unexpected control for missing binding")
		}
	}, testkit.WithSize(200, 120))
}

func TestRemovingBindingRemovesLayoutSlot(t *testing.T) {
	id := ui.NewSignal("")
	binding := ui.NewSignal(id)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Text("Before")
			ui.DynamicOn(binding.Get, func(sig *ui.Signal[string]) {
				menubar.MenuBar(sig, []menubar.MenuBarMenu(nil), menubar.Options{
					Label: prop.Str("Commands"),
				})
			})
			ui.Text("After")
		})
	}, testkit.WithSize(320, 200))
	tt := h.Tester
	if _, ok := tt.AccessByRole(ui.RoleMenuBar, "Commands"); !ok {
		t.Fatal("bound control is missing")
	}
	id.Set("file")
	binding.Set(nil)
	tt.Frame()
	if id.Peek() != "" {
		t.Error("removing binding did not retire open state")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuBar, ""); ok {
		t.Error("unbound control remains accessible")
	}
	before, foundBefore := tt.Find("Before")
	after, foundAfter := tt.Find("After")
	if !foundBefore || !foundAfter || after.Y-before.Y-before.H != 10 {
		t.Fatalf("unbound control occupies space between %+v and %+v", before, after)
	}
}
