package menubar_test

import (
	"context"
	"github.com/mira-lake/mila-ui/ui/badge"
	"strconv"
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

func TestMenuBarInvalidID(t *testing.T) {
	menus := barMenus(nil)
	menus[0].ID = ""
	h := testkit.New(t, func() { menubar.MenuBar(ui.NewSignal(""), menus, menubar.Options{OnAction: func(string) {}}) })
	_ = h.Click("File")
	h.Frame()
	if h.HasText("New file") {
		t.Fatal("uncontrolled popup")
	}
}

func TestMenuBarSharedPrefix(t *testing.T) {
	groups := []menu.MenuGroup{{ID: "a", Items: []menu.Entry{{ID: "a", Label: "A"}}}, {ID: "b", Items: []menu.Entry{{ID: "b", Label: "B"}}}}
	groups[1].Items[0].Children = groups[:1]
	h := testkit.New(t, func() {
		menubar.MenuBar(ui.NewSignal(""), []menubar.MenuBarMenu{{ID: "file", Label: "File", Groups: groups}}, menubar.Options{OnAction: func(string) {}})
	})
	menuClick(t, h.Tester, "File")
	if menuAccess(t, h.Tester, ui.RoleMenuItem, "B").Disabled {
		t.Fatal("shared prefix rejected")
	}
}

func TestMenuBarTriggerAfterResize(t *testing.T) {
	open := ui.NewSignal("")
	h := testkit.New(t, func() { menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}}) }, testkit.WithSize(500, 320))
	menuClick(t, h.Tester, "Edit")
	h.Resize(120, 320)
	h.SettleFrames(6)
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(3)
	r := menuAccess(t, h.Tester, ui.RoleMenuItem, "Edit").Bounds
	if r.X >= 120 || r.W <= 0 {
		t.Fatal(r)
	}
}

func TestMenuBarPointerReturns(t *testing.T) {
	open := ui.NewSignal("")
	h := testkit.New(t, func() { menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}}) }, testkit.WithSize(500, 320))
	menuClick(t, h.Tester, "File")
	r := menuAccess(t, h.Tester, ui.RoleMenuItem, "Edit").Bounds
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	h.MoveTo(p)
	h.SettleFrames(3)
	if open.Peek() != "edit" {
		t.Fatal("first move")
	}
	h.Key(0, ui.KeyLeft)
	h.SettleFrames(3)
	if open.Peek() != "file" {
		t.Fatal("peer")
	}
	h.MoveTo(ui.Point{X: 490, Y: 300})
	h.MoveTo(p)
	h.SettleFrames(3)
	if open.Peek() != "edit" {
		t.Fatal("re-entry")
	}
}

type checkedCount struct{ reads int }

func (c *checkedCount) Get() bool  { c.reads++; return false }
func (c *checkedCount) Peek() bool { c.reads++; return false }

func TestMenuBarUnrelatedChange(t *testing.T) {
	for _, n := range []int{1, 20, 100, 300} {
		c := &checkedCount{}
		data := barMenus(nil)
		items := make([]menu.Entry, n)
		for i := range items {
			label := strconv.Itoa(i)
			items[i] = menu.Entry{ID: label, Label: label, Checked: c}
		}
		data[0].Groups[0].Items = items
		menus := ui.NewSignalFunc(data, nil)
		h := testkit.New(t, func() { menubar.MenuBar(ui.NewSignal(""), menus, menubar.Options{OnAction: func(string) {}}) })
		menuClick(t, h.Tester, "File")
		h.SettleFrames(4)
		c.reads = 0
		data[2].Badge = &badge.Item{Count: 2}
		menus.Set(data)
		h.Frame()
		t.Logf("%d entries: %d reads", n, c.reads)
		if c.reads != 0 {
			t.Error("unrelated change re-read checks")
		}
	}
}

func TestMenuBarInitiallyOffscreen(t *testing.T) {
	open := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Position(s.Absolute), s.Top(400), s.Width(320)).Children(func() {
			menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}})
		})
	}, testkit.WithSize(320, 200))
	h.SettleFrames(4)
	open.Set("edit")
	h.SettleFrames(4)
	if open.Peek() != "" {
		t.Fatal("opened offscreen")
	}
}

func TestMenuBarIgnoredPeer(t *testing.T) {
	ignored := ui.NewSignal(false)
	open := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().IgnoreInput(ignored).Children(func() {
			menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}})
		})
	})
	menuClick(t, h.Tester, "Edit")
	ignored.Set(true)
	h.Key(0, ui.KeyLeft)
	if open.Peek() != "" {
		t.Fatal("ignored peer opened")
	}
}

func TestMenuBarInactiveRetainsPopup(t *testing.T) {
	open := ui.NewSignal("")
	h := testkit.New(t, func() { menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}}) }, testkit.WithSize(500, 320))
	menuClick(t, h.Tester, "Edit")
	h.SetWindowActive(false)
	h.Resize(120, 320)
	h.SettleFrames(3)
	if open.Peek() != "edit" {
		t.Error("lost controlled popup")
	}
	h.SetWindowActive(true)
	h.SettleFrames(4)
	if r := menuAccess(t, h.Tester, ui.RoleMenuItem, "Edit").Bounds; r.W <= 0 || r.X >= 120 {
		t.Fatal(r)
	}
}

func TestMenuBarUnpaintedTrigger(t *testing.T) {
	open := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Opacity(0)).Children(func() {
			menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}})
		})
	})
	h.Key(0, ui.KeyTab)
	if !h.Focused("File") {
		t.Fatal("unfocused trigger")
	}
	h.Key(0, ui.KeyEnter)
	if open.Peek() != "" {
		t.Fatal("unpainted menu opened")
	}
}
