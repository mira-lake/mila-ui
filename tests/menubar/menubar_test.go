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
	leaf := []menu.MenuGroup{{ID: "notes", Items: []menu.Entry{{ID: "notes", Label: "Notes"}}}}
	recent := []menu.MenuGroup{{ID: "projects", Items: []menu.Entry{{ID: "project", Label: "Project", Children: leaf}}}}
	return []menubar.MenuBarMenu{
		{ID: "file", Label: "File", Groups: []menu.MenuGroup{{ID: "documents", Items: []menu.Entry{
			{ID: "new", Label: "New file"}, {ID: "recent", Label: "Recent", Children: recent},
		}}}},
		{ID: "blocked", Label: "Blocked", Disabled: true},
		{ID: "edit", Label: "Edit", Groups: []menu.MenuGroup{{ID: "edit", Items: []menu.Entry{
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
			menubar.MenuBar(c, &open, menus, menubar.Options{Label: "Application", Disabled: disabled, OnAction: func(id string) { action = id }})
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
			menubar.MenuBar(c, &open, menus, menubar.Options{Label: "Application", OnAction: func(string) {}})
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
				menubar.MenuBar(c, &open, menus, menubar.Options{Label: "Application", OnAction: func(string) {}})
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
			menubar.MenuBar(c, &open, menus, menubar.Options{Label: "Application", OnAction: func(string) {}})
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

func TestMenuBarStationaryPointerDoesNotSwitchAfterReorder(t *testing.T) {
	open, checked, action := "", false, ""
	menus := barMenus(&checked)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			menubar.MenuBar(c, &open, menus, menubar.Options{
				Label: "Application", OnAction: func(id string) { action = id },
			})
		})
	}, 600, 400)
	menuClick(t, tt, "File")
	tt.Key(0, ui.KeyRight)
	if open != "edit" {
		t.Fatalf("keyboard switch = %q, want edit", open)
	}
	// The pointer remains over the first slot. Moving another trigger beneath it
	// is not pointer entry and must not take ownership back from the keyboard.
	menus = []menubar.MenuBarMenu{
		{ID: "view", Label: "View", Groups: menus[0].Groups},
		menus[2], menus[0], menus[1],
	}
	tt.Frame()
	tt.Advance(time.Second)
	if open != "edit" || action != "" {
		t.Fatalf("stationary pointer changed menu after reorder: open=%q action=%q", open, action)
	}
	tt.Key(0, ui.KeyEscape)
	if open != "" || !tt.Focused("Edit") {
		t.Fatal("reordered menu did not return focus to its surviving trigger")
	}
	// Real pointer entry still switches an open bar after the layout change.
	menuClick(t, tt, "Edit")
	b := menuAccess(t, tt, ui.RoleMenuItem, "View").Bounds
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(time.Millisecond)
	if open != "view" || action != "" {
		t.Fatalf("pointer entry after reorder: open=%q action=%q", open, action)
	}
}

func TestMenuBarKeyboardSwitchRevealsTriggerWithoutHoverTakeover(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(map[bool]string{false: "ltr", true: "rtl"}[rtl], func(t *testing.T) {
			open := ""
			groups := []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{{ID: "run", Label: "Run"}}}}
			menus := []menubar.MenuBarMenu{
				{ID: "file", Label: "File", Groups: groups},
				{ID: "edit", Label: "Edit", Groups: groups},
				{ID: "view", Label: "View", Groups: groups},
				{ID: "help", Label: "Help", Groups: groups},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(12).Children(func() {
					menubar.MenuBar(c, &open, menus, menubar.Options{Label: "Application", OnAction: func(string) {}})
				})
			}, 160, 320)
			back := ui.KeyLeft
			if rtl {
				tt.SetDirection(ui.RightToLeft)
				back = ui.KeyRight
			}
			menuClick(t, tt, "File")
			// Wrap to the opposite end: revealing Help scrolls other triggers
			// beneath the stationary pointer that opened File.
			tt.Key(0, back)
			tt.Advance(time.Second)
			if open != "help" {
				t.Fatalf("keyboard switch after scroll = %q, want help", open)
			}
			b := menuAccess(t, tt, ui.RoleMenuItem, "Help").Bounds
			if b.X < 0 || b.X+b.W > 160 {
				t.Fatalf("keyboard-opened trigger not revealed: %+v", b)
			}
			tt.Key(0, ui.KeyEscape)
			if open != "" || !tt.Focused("Help") {
				t.Fatal("Escape did not retain keyboard-selected trigger")
			}
		})
	}
}

func TestMenuBarUsesCurrentCheckedValueAndAction(t *testing.T) {
	open, checked, replacement := "", false, false
	menus := barMenus(&checked)
	oldCalls, action := 0, ""
	onAction := func(string) { oldCalls++ }
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			menubar.MenuBar(c, &open, menus, menubar.Options{Label: "Application", OnAction: onAction})
		})
	}, 500, 400)
	menuClick(t, tt, "Edit")
	// Keep every ID and slice length unchanged; neither callback nor bool
	// ownership may be cached from the preceding build.
	menus[2].Groups[0].Items[1].Checked = &replacement
	onAction = func(id string) { action = id }
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	if checked || !replacement || oldCalls != 0 || action != "check" || open != "edit" {
		t.Fatalf("current leaf ownership: old=%t replacement=%t oldCalls=%d action=%q open=%q",
			checked, replacement, oldCalls, action, open)
	}
	onAction = nil
	tt.Frame()
	if !menuAccess(t, tt, ui.RoleMenuItem, "Copy").Disabled {
		t.Fatal("ordinary leaf without a current command handler remains enabled")
	}
	tt.Key(0, ui.KeySpace)
	if replacement || checked || oldCalls != 0 {
		t.Fatal("native checked activation lost current caller ownership without an action handler")
	}
}

func TestMenuBarHostSwitchReturnsFocusToCurrentTrigger(t *testing.T) {
	open, checked := "", false
	menus := barMenus(&checked)
	var actions []string
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			menubar.MenuBar(c, &open, menus, menubar.Options{
				Label: "Application", OnAction: func(id string) { actions = append(actions, id) },
			})
		})
	}, 500, 400)
	menuClick(t, tt, "File")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Project") {
		t.Fatal("File submenu did not open")
	}
	open = "edit"
	tt.Frame()
	if !tt.HasText("Copy") || tt.HasText("Project") || len(actions) != 0 {
		t.Fatalf("host switch did not replace the open menu: open=%q actions=%v", open, actions)
	}
	tt.Key(0, ui.KeyEscape)
	if open != "" || !tt.Focused("Edit") {
		t.Fatalf("Escape did not return focus to Edit: open=%q File focused=%t", open, tt.Focused("File"))
	}
}

func TestMenuBarRootArrowsKeepFocusWithOnlyOneEnabledMenu(t *testing.T) {
	open, action, checked := "", "", false
	menus := barMenus(&checked)[:2] // File and a disabled peer.
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			menubar.MenuBar(c, &open, menus, menubar.Options{
				Label: "Application", OnAction: func(id string) { action = id },
			})
		})
	}, 500, 400)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight} {
		tt.Key(0, key)
		if open != "file" || action != "" || menuAccess(t, tt, ui.RoleMenuItem, "File").Focused {
			t.Fatalf("root arrow %v stole popup focus: open=%q action=%q", key, open, action)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if open != "" || action != "new" || !menuAccess(t, tt, ui.RoleMenuItem, "File").Focused {
		t.Fatalf("highlighted row did not activate and return focus: open=%q action=%q", open, action)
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
				menubar.MenuBar(c, &open, menus, menubar.Options{Label: "Application", OnAction: func(id string) { action = id }})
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

func TestMenuBarPaintsOnlyActiveTriggerAfterKeyboardSwitch(t *testing.T) {
	for _, dark := range []bool{false, true} {
		open := ""
		style := theme.Theme(dark)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(style)
			ui.Column(c).Fill().Padding(20).Background(style.Background).Children(func() {
				menubar.MenuBar(c, &open, barMenus(nil), menubar.Options{OnAction: func(string) {}})
			})
		}, 390, 320)
		file := menuAccess(t, tt, ui.RoleMenuItem, "File").Bounds
		face := func(r ui.Rect) (int, int) { return int(r.X + 5), int(r.Y + r.H/2) }
		x, y := face(file)
		idle := tt.Image().RGBAAt(x, y)
		menuClick(t, tt, "File")
		tt.Key(0, ui.KeyRight)
		if open != "edit" {
			t.Fatalf("keyboard switch opened %q", open)
		}
		img := tt.Image()
		if img.RGBAAt(x, y) != idle {
			t.Fatalf("stationary pointer retained a second active face in dark=%t", dark)
		}
		edit := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds
		ex, ey := face(edit)
		if img.RGBAAt(ex, ey) == idle {
			t.Fatal("open trigger has no active face")
		}
		tt.Key(0, ui.KeyEscape)
		if !tt.Focused("Edit") {
			t.Fatal("closing the menu lost its keyboard target")
		}
		img = tt.Image()
		if img.RGBAAt(x, y) != idle {
			t.Fatal("stationary pointer stole emphasis after Escape")
		}
		pixel := img.RGBAAt(int(edit.X+edit.W/2), int(edit.Y))
		if pixel.R != style.Focus.R || pixel.G != style.Focus.G || pixel.B != style.Focus.B {
			t.Fatalf("returned focus was not visible: %v", pixel)
		}
		// Moving the pointer restores normal closed-bar hover.
		tt.Move(file.X+file.W/2+2, file.Y+file.H/2)
		if tt.Image().RGBAAt(x, y) == idle {
			t.Fatal("moving the pointer did not restore hover")
		}
	}
}

func TestMenuBarRetiresOpeningWithItsMount(t *testing.T) {
	for _, interrupt := range []string{"window", "route", "unmount", "owner"} {
		t.Run(interrupt, func(t *testing.T) {
			open, replacement := "", ""
			owner := &open
			hidden, mounted := false, true
			checked := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Hidden(hidden).Children(func() {
					if mounted {
						menubar.MenuBar(c, owner, barMenus(&checked), menubar.Options{Label: "Application", OnAction: func(string) {}})
					}
				})
			}, 500, 320)
			menuClick(t, tt, "File")
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyEnter)
			if open != "file" || !tt.HasText("Project") {
				t.Fatal("submenu did not open")
			}
			switch interrupt {
			case "window":
				tt.SetWindowHidden(true)
			case "route":
				hidden = true
				tt.Frame() // Commit the hidden route before reading its geometry.
				tt.Frame()
			case "unmount":
				mounted = false
				tt.Frame()
			case "owner":
				owner = &replacement
				tt.Frame()
			}
			if open != "" || tt.HasText("Project") {
				t.Fatalf("old bar opening retained: open=%q submenu=%t", open, tt.HasText("Project"))
			}
			hidden, mounted = false, true
			tt.SetWindowHidden(false)
			tt.Frame()
			menuClick(t, tt, "File")
			if *owner != "file" || tt.HasText("Project") || !tt.HasText("New file") {
				t.Fatal("fresh opening did not return to the root")
			}
		})
	}
}

func TestMenuBarFractionalShiftDoesNotSwitchOpenMenuUnderStationaryPointer(t *testing.T) {
	open := ""
	inset := float32(12)
	menus := []menubar.MenuBarMenu{
		{ID: "a", Label: "AAAAAAAA", Groups: []menu.MenuGroup{{ID: "g", Items: []menu.Entry{{ID: "ia", Label: "Item A"}}}}},
		{ID: "b", Label: "BBBBBBBB", Groups: []menu.MenuGroup{{ID: "g", Items: []menu.Entry{{ID: "ib", Label: "Item B"}}}}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12, inset).Children(func() {
			menubar.MenuBar(c, &open, menus, menubar.Options{Label: "App", OnAction: func(string) {}})
		})
	}, 500, 320)
	menuClick(t, tt, "BBBBBBBB")
	if open != "b" {
		t.Fatalf("expected menu b open, got %q", open)
	}
	btnB := menuAccess(t, tt, ui.RoleMenuItem, "BBBBBBBB").Bounds
	tt.Move(btnB.X+2.1, btnB.Y+btnB.H/2)
	inset = 20.3
	tt.Frame()
	tt.Frame()
	if open != "b" {
		t.Fatalf("fractional layout shift switched open menu under stationary pointer: got %q, want b", open)
	}
}
