package menubar_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func barMenus(check *bool) []menubar.MenuBarMenu {
	leaf := []menu.MenuGroup{{ID: "notes", Items: []menu.MenuEntry{{ID: "notes", Label: "Notes"}}}}
	recent := []menu.MenuGroup{{ID: "projects", Items: []menu.MenuEntry{{ID: "project", Label: "Project", Children: leaf}}}}
	return []menubar.MenuBarMenu{
		{ID: "file", Label: "File", Groups: []menu.MenuGroup{{ID: "documents", Items: []menu.MenuEntry{
			{ID: "new", Label: "New file"}, {ID: "recent", Label: "Recent", Children: recent},
		}}}},
		{ID: "blocked", Label: "Blocked", Disabled: true},
		{ID: "edit", Label: "Edit", Groups: []menu.MenuGroup{{ID: "edit", Items: []menu.MenuEntry{
			{ID: "copy", Label: "Copy"}, {ID: "check", Label: "Show toolbar", Checked: check, KeepOpen: true},
		}}}},
	}
}

func TestMenuBarSwitchFocusAndNativeSubmenus(t *testing.T) {
	open, action, checked := "", "", false
	disabled := false
	menus := barMenus(&checked)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(20).Children(func() {
			menubar.MenuBar(c, &open, menus, menubar.MenuBarOptions{Label: "Application", Disabled: disabled, OnAction: func(id string) { action = id }})
			ui.Box(c).Height(260)
			ui.Button(c, "Outside")
		})
	}, 600, 420)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("File") {
		t.Fatal("bar is not one Tab stop")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Edit") || open != "" {
		t.Fatalf("closed roving focus %q", open)
	}
	tt.Key(0, ui.KeyDown)
	if open != "edit" || action != "" {
		t.Fatal("keyboard opening")
	}
	tt.Key(0, ui.KeyLeft)
	if open != "file" {
		t.Fatalf("root previous %q", open)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Project") || open != "file" {
		t.Fatal("native submenu navigation replaced by root switch")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Notes") {
		t.Fatal("second submenu")
	}
	tt.Key(0, ui.KeyLeft)
	if tt.HasText("Notes") || open != "file" {
		t.Fatal("native submenu return")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	if open != "" || !tt.Focused("File") {
		t.Fatal("Escape returns surviving opener")
	}
	menuClick(t, tt, "Edit")
	menuClick(t, tt, "Show toolbar")
	if !checked || open != "edit" || action != "check" {
		t.Fatal("shared native check")
	}
	tt.Key(0, ui.KeyEscape)
	menuClick(t, tt, "File")
	menuClick(t, tt, "Edit")
	if open != "edit" {
		t.Fatalf("pointer replaces open menu %q", open)
	}
	tt.Key(0, ui.KeyEscape)
	if open != "" || !tt.Focused("Edit") {
		t.Fatal("replacement retained removed opener")
	}
	menuClick(t, tt, "File")
	disabled = true
	tt.Frame()
	if open != "" {
		t.Fatal("disabled bar remains open")
	}
	disabled = false
	tt.Frame()
	menuClick(t, tt, "Edit")
	menuClick(t, tt, "Copy")
	if open != "" || action != "copy" {
		t.Fatal("leaf dispatch")
	}
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("bar never settles")
	}
}

func TestMenuBarHoverKeyboardTakeoverAndRemovedMenus(t *testing.T) {
	open, checked := "", false
	menus := barMenus(&checked)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Fill().Padding(20).Children(func() {
			menubar.MenuBar(c, &open, menus, menubar.MenuBarOptions{Label: "Application", OnAction: func(string) {}})
			ui.Box(c).Height(200)
			ui.Button(c, "Outside")
		})
	}, 500, 400)
	move := func(name string) {
		b := menuAccess(t, tt, ui.RoleMenuItem, name).Bounds
		tt.Move(b.X+b.W/2, b.Y+b.H/2)
		tt.Advance(time.Millisecond)
	}
	move("Edit")
	if open != "" {
		t.Fatal("closed bar opens on hover")
	}
	menuClick(t, tt, "File")
	move("Edit")
	if open != "edit" || !tt.HasText("Copy") {
		t.Fatalf("hover switch did not build menu: %q", open)
	}
	tt.Key(0, ui.KeyLeft)
	if open != "file" {
		t.Fatal("stationary pointer undid keyboard switch")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open != "" || !tt.Focused("File") {
		t.Fatal("Escape reopened under stationary pointer")
	}
	menuClick(t, tt, "Edit")
	menuClick(t, tt, "Outside")
	if open != "" || !tt.Focused("Outside") {
		t.Fatal("outside close stole focus")
	}
	open = "file"
	tt.Frame()
	menus = menus[1:]
	tt.Frame()
	if open != "" {
		t.Fatal("removed active ID retained")
	}
	menus = nil
	tt.Frame()
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("removed menu retained scheduled work")
	}
}

func TestMenuBarNarrowRTLAndTabExit(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		open, checked := "", false
		menus := barMenus(&checked)
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(12).Children(func() {
				menubar.MenuBar(c, &open, menus, menubar.MenuBarOptions{Label: "Application", OnAction: func(string) {}})
				ui.Button(c, "After")
			})
		}, 180, 360)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.Key(0, ui.KeyTab)
		next := ui.KeyRight
		if rtl {
			next = ui.KeyLeft
		}
		tt.Key(0, next)
		if !tt.Focused("Edit") {
			t.Fatal("direction-aware roving focus")
		}
		b := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds
		if b.X < 0 || b.X+b.W > 180 {
			t.Fatalf("focused top-level item not revealed: %+v", b)
		}
		tt.Key(0, ui.KeyUp)
		if open != "edit" {
			t.Fatal("Up did not open")
		}
		tt.Key(0, ui.KeyTab)
		if open != "" {
			t.Fatal("Tab did not close")
		}
		// Native menu dismissal returns to the opener; another Tab leaves the group.
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("After") {
			t.Fatal("Tab cannot leave menu group")
		}
		tt.Key(ui.Shift, ui.KeyTab)
		if !tt.Focused("Edit") {
			t.Fatal("group did not remember its entry")
		}
	}
}

func TestMenuBarNoHoverDynamicIdentityAndOpenIdle(t *testing.T) {
	open, checked := "", false
	menus := barMenus(&checked)
	builds := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		ui.Column(c).Fill().Padding(20).Children(func() {
			menubar.MenuBar(c, &open, menus, menubar.MenuBarOptions{Label: "Application", OnAction: func(string) {}})
		})
	}, 500, 400, ui.TesterOptions{Preferences: ui.Preferences{NoHover: true, NoAnyHover: true}})
	menuClick(t, tt, "File")
	a := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds
	tt.Move(a.X+a.W/2, a.Y+a.H/2)
	tt.Advance(time.Second)
	if open != "file" {
		t.Fatal("no-hover device switched")
	}
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("open menu schedules continuous work")
	}
	menuClick(t, tt, "Edit")
	menus = []menubar.MenuBarMenu{menus[2], menus[0], menus[1]}
	tt.Frame()
	if open != "edit" || !tt.HasText("Copy") {
		t.Fatal("reordering lost original open ID")
	}
	tt.SetLocale("en")
	tt.SetDark(true)
	tt.SetSize(390, 300)
	if open != "edit" {
		t.Fatal("appearance replaced state")
	}
	menus[0].Disabled = true
	tt.Frame()
	if open != "" {
		t.Fatal("disabled active root remains open")
	}
	open = "missing"
	tt.Frame()
	if open != "" {
		t.Fatal("invalid requested root remains open")
	}
}

func TestMenuBarRootAndNestedPanelsStayInWindow(t *testing.T) {
	for _, width := range []int{390, 1440} {
		open, checked := "", false
		action := ""
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Justify(ui.End).Padding(12).Children(func() {
				menus := barMenus(&checked)
				menus = append([]menubar.MenuBarMenu{{ID: "before", Label: "Before", Groups: menus[2].Groups}}, menus...)
				menubar.MenuBar(c, &open, menus, menubar.MenuBarOptions{Label: "Application", OnAction: func(id string) { action = id }})
			})
		}, width, 400)
		menuClick(t, tt, "File")
		menuClick(t, tt, "Recent")
		menuClick(t, tt, "Project")
		for _, name := range []string{"File", "Recent", "Project"} {
			b := menuAccess(t, tt, ui.RoleMenu, name).Bounds
			if b.X < 0 || b.Y < 0 || b.X+b.W > float32(width)+.5 || b.Y+b.H > 400.5 {
				t.Fatalf("%d %s overflow: %+v", width, name, b)
			}
		}
		menuClick(t, tt, "Notes")
		if open != "" || action != "notes" {
			t.Fatal("nested action did not dispatch original ID and close all levels")
		}
	}
}

func menuAccess(t *testing.T, tt *ui.Tester, role ui.Role, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	return a
}

func menuClick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
}
