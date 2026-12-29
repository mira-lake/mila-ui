package menubar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/menubar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func barMenus(check ui.Reader[bool]) []menubar.MenuBarMenu {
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
	open := ui.NewSignal("")
	action := ""
	checked := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	menus := ui.NewSignalFunc(barMenus(checked), nil)
	h := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			menubar.MenuBar(open, menus, menubar.Options{
				Label:    prop.Str("Application"),
				OnAction: func(id string) { action = id },
			}).Disabled(disabled)
			ui.Box().Style(s.Height(260))
			ui.Button("Outside")
		})
	}, testkit.WithSize(600, 420))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("File") {
		t.Fatal("bar is not one Tab stop")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Edit") || open.Peek() != "" {
		t.Fatalf("closed roving focus %q", open.Peek())
	}
	tt.Key(0, ui.KeyDown)
	if open.Peek() != "edit" || action != "" {
		t.Fatal("keyboard opening")
	}
	tt.Key(0, ui.KeyLeft)
	if open.Peek() != "file" {
		t.Fatalf("root previous %q", open.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Project") || open.Peek() != "file" {
		t.Fatal("native submenu navigation replaced by root switch")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Notes") {
		t.Fatal("second submenu")
	}
	tt.Key(0, ui.KeyLeft)
	if tt.HasText("Notes") || open.Peek() != "file" {
		t.Fatal("native submenu return")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	if open.Peek() != "" || !tt.Focused("File") {
		t.Fatal("Escape returns surviving opener")
	}
	menuClick(t, tt, "Edit")
	menuClick(t, tt, "Show toolbar")
	if !checked.Peek() || open.Peek() != "edit" || action != "check" {
		t.Fatal("shared native check")
	}
	tt.Key(0, ui.KeyEscape)
	menuClick(t, tt, "File")
	menuClick(t, tt, "Edit")
	if open.Peek() != "edit" {
		t.Fatalf("pointer replaces open menu %q", open.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() != "" || !tt.Focused("Edit") {
		t.Fatal("replacement retained removed opener")
	}
	menuClick(t, tt, "File")
	disabled.Set(true)
	tt.Frame()
	if open.Peek() != "" {
		t.Fatal("disabled bar remains open")
	}
	disabled.Set(false)
	tt.Frame()
	menuClick(t, tt, "Edit")
	menuClick(t, tt, "Copy")
	if open.Peek() != "" || action != "copy" {
		t.Fatal("leaf dispatch")
	}
	tt.Advance(time.Second)
	h.AssertBudget("settled-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(time.Second)
	})
	if tt.Timers() != 0 {
		t.Fatalf("bar never settles: timers=%d", tt.Timers())
	}
}

func TestMenuBarHoverKeyboardTakeoverAndRemovedMenus(t *testing.T) {
	open := ui.NewSignal("")
	checked := ui.NewSignal(false)
	menus := ui.NewSignalFunc(barMenus(checked), nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			menubar.MenuBar(open, menus, menubar.Options{Label: prop.Str("Application"), OnAction: func(string) {}})
			ui.Box().Style(s.Height(200))
			ui.Button("Outside")
		})
	}, testkit.WithSize(500, 400))
	tt := h.Tester
	move := func(name string) {
		b := menuAccess(t, tt, ui.RoleMenuItem, name).Bounds
		tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		tt.Advance(time.Millisecond)
	}
	move("Edit")
	if open.Peek() != "" {
		t.Fatal("closed bar opens on hover")
	}
	menuClick(t, tt, "File")
	move("Edit")
	if open.Peek() != "edit" || !tt.HasText("Copy") {
		t.Fatalf("hover switch did not build menu: %q", open.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if open.Peek() != "file" {
		t.Fatal("stationary pointer undid keyboard switch")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open.Peek() != "" || !tt.Focused("File") {
		t.Fatal("Escape reopened under stationary pointer")
	}
	menuClick(t, tt, "Edit")
	menuClick(t, tt, "Outside")
	if open.Peek() != "" || !tt.Focused("Outside") {
		t.Fatal("outside close stole focus")
	}
	open.Set("file")
	tt.Frame()
	menus.Set(menus.Peek()[1:])
	tt.Frame()
	if open.Peek() != "" {
		t.Fatal("removed active ID retained")
	}
	menus.Set(nil)
	tt.Frame()
	tt.Advance(time.Second)
	h.AssertBudget("removed-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(time.Second)
	})
	if tt.Timers() != 0 {
		t.Fatalf("removed menu retained scheduled work: timers=%d", tt.Timers())
	}
}

func TestMenuBarNarrowRTLAndTabExit(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		open := ui.NewSignal("")
		checked := ui.NewSignal(false)
		menus := barMenus(checked)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
				menubar.MenuBar(open, menus, menubar.Options{Label: prop.Str("Application"), OnAction: func(string) {}})
				ui.Button("After")
			})
		}, testkit.WithSize(180, 360))
		tt := h.Tester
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
		if open.Peek() != "edit" {
			t.Fatal("Up did not open")
		}
		tt.Key(0, ui.KeyTab)
		if open.Peek() != "" {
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
	open := ui.NewSignal("")
	checked := ui.NewSignal(false)
	menus := ui.NewSignalFunc(barMenus(checked), nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			menubar.MenuBar(open, menus, menubar.Options{Label: prop.Str("Application"), OnAction: func(string) {}})
		})
	}, testkit.WithSize(500, 400), testkit.WithPreferences(ui.Preferences{NoHover: true, NoAnyHover: true}))
	tt := h.Tester
	menuClick(t, tt, "File")
	a := menuAccess(t, tt, ui.RoleMenuItem, "Edit").Bounds
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Advance(time.Second)
	if open.Peek() != "file" {
		t.Fatal("no-hover device switched")
	}
	h.AssertBudget("open-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(2 * time.Second)
	})
	if tt.Timers() != 0 {
		t.Fatalf("open menu schedules continuous work: timers=%d", tt.Timers())
	}
	menuClick(t, tt, "Edit")
	cur := menus.Peek()
	reordered := []menubar.MenuBarMenu{cur[2], cur[0], cur[1]}
	menus.Set(reordered)
	tt.Frame()
	if open.Peek() != "edit" || !tt.HasText("Copy") {
		t.Fatal("reordering lost original open ID")
	}
	tt.SetLocale("en")
	tt.SetDark(true)
	tt.Resize(390, 300)
	if open.Peek() != "edit" {
		t.Fatal("appearance replaced state")
	}
	reorderedCopy := append([]menubar.MenuBarMenu(nil), reordered...)
	reorderedCopy[0].Disabled = true
	menus.Set(reorderedCopy)
	tt.Frame()
	if open.Peek() != "" {
		t.Fatal("disabled active root remains open")
	}
	open.Set("missing")
	tt.Frame()
	if open.Peek() != "" {
		t.Fatal("invalid requested root remains open")
	}
}

func TestMenuBarStationaryPointerDoesNotSwitchAfterReorder(t *testing.T) {
	open := ui.NewSignal("")
	checked := ui.NewSignal(false)
	action := ""
	menus := ui.NewSignalFunc(barMenus(checked), nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			menubar.MenuBar(open, menus, menubar.Options{
				Label: prop.Str("Application"), OnAction: func(id string) { action = id },
			})
		})
	}, testkit.WithSize(600, 400))
	tt := h.Tester
	menuClick(t, tt, "File")
	tt.Key(0, ui.KeyRight)
	if open.Peek() != "edit" {
		t.Fatalf("keyboard switch = %q, want edit", open.Peek())
	}
	// The pointer remains over the first slot. Moving another trigger beneath it
	// is not pointer entry and must not take ownership back from the keyboard.
	cur := menus.Peek()
	menus.Set([]menubar.MenuBarMenu{
		{ID: "view", Label: "View", Groups: cur[0].Groups},
		cur[2], cur[0], cur[1],
	})
	tt.Frame()
	tt.Advance(time.Second)
	if open.Peek() != "edit" || action != "" {
		t.Fatalf("stationary pointer changed menu after reorder: open=%q action=%q", open.Peek(), action)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() != "" || !tt.Focused("Edit") {
		t.Fatal("reordered menu did not return focus to its surviving trigger")
	}
	// Real pointer entry still switches an open bar after the layout change.
	menuClick(t, tt, "Edit")
	b := menuAccess(t, tt, ui.RoleMenuItem, "View").Bounds
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(time.Millisecond)
	if open.Peek() != "view" || action != "" {
		t.Fatalf("pointer entry after reorder: open=%q action=%q", open.Peek(), action)
	}
}

func TestMenuBarKeyboardSwitchRevealsTriggerWithoutHoverTakeover(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(map[bool]string{false: "ltr", true: "rtl"}[rtl], func(t *testing.T) {
			open := ui.NewSignal("")
			groups := []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{{ID: "run", Label: "Run"}}}}
			menus := []menubar.MenuBarMenu{
				{ID: "file", Label: "File", Groups: groups},
				{ID: "edit", Label: "Edit", Groups: groups},
				{ID: "view", Label: "View", Groups: groups},
				{ID: "help", Label: "Help", Groups: groups},
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
					menubar.MenuBar(open, menus, menubar.Options{Label: prop.Str("Application"), OnAction: func(string) {}})
				})
			}, testkit.WithSize(160, 320))
			tt := h.Tester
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
			if open.Peek() != "help" {
				t.Fatalf("keyboard switch after scroll = %q, want help", open.Peek())
			}
			b := menuAccess(t, tt, ui.RoleMenuItem, "Help").Bounds
			if b.X < 0 || b.X+b.W > 160 {
				t.Fatalf("keyboard-opened trigger not revealed: %+v", b)
			}
			tt.Key(0, ui.KeyEscape)
			if open.Peek() != "" || !tt.Focused("Help") {
				t.Fatal("Escape did not retain keyboard-selected trigger")
			}
		})
	}
}

func TestMenuBarUsesCurrentCheckedValueAndAction(t *testing.T) {
	open := ui.NewSignal("")
	checked := ui.NewSignal(false)
	replacement := ui.NewSignal(false)
	menus := barMenus(checked)
	rev := ui.NewSignal(0)
	action := ""
	hasAction := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			ui.DynamicOn(hasAction.Get, func(withAction bool) {
				var onAction func(string)
				if withAction {
					onAction = func(id string) { action = id }
				}
				menubar.MenuBar(open, func() []menubar.MenuBarMenu {
					_ = rev.Get()
					return menus
				}, menubar.Options{
					Label:    prop.Str("Application"),
					OnAction: onAction,
				})
			})
		})
	}, testkit.WithSize(500, 400))
	tt := h.Tester
	menuClick(t, tt, "Edit")
	// Keep every ID and slice length unchanged; checked signal ownership
	// must not be cached from the preceding build.
	menus[2].Groups[0].Items[1].Checked = replacement
	rev.Set(1)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	if checked.Peek() || !replacement.Peek() || action != "check" || open.Peek() != "edit" {
		t.Fatalf("current leaf ownership: old=%t replacement=%t action=%q open=%q",
			checked.Peek(), replacement.Peek(), action, open.Peek())
	}
	hasAction.Set(false)
	tt.Frame()
	menuClick(t, tt, "Edit")
	if !menuAccess(t, tt, ui.RoleMenuItem, "Copy").Disabled {
		t.Fatal("ordinary leaf without a command handler remains enabled")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeySpace)
	if replacement.Peek() || checked.Peek() {
		t.Fatal("native checked activation lost current caller ownership without an action handler")
	}
}

func TestMenuBarHostSwitchReturnsFocusToCurrentTrigger(t *testing.T) {
	open := ui.NewSignal("")
	checked := ui.NewSignal(false)
	menus := barMenus(checked)
	var actions []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			menubar.MenuBar(open, menus, menubar.Options{
				Label: prop.Str("Application"), OnAction: func(id string) { actions = append(actions, id) },
			})
		})
	}, testkit.WithSize(500, 400))
	tt := h.Tester
	menuClick(t, tt, "File")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Project") {
		t.Fatal("File submenu did not open")
	}
	open.Set("edit")
	tt.Frame()
	if !tt.HasText("Copy") || tt.HasText("Project") || len(actions) != 0 {
		t.Fatalf("host switch did not replace the open menu: open=%q actions=%v", open.Peek(), actions)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() != "" || !tt.Focused("Edit") {
		t.Fatalf("Escape did not return focus to Edit: open=%q File focused=%t", open.Peek(), tt.Focused("File"))
	}
}

func TestMenuBarRootArrowsKeepFocusWithOnlyOneEnabledMenu(t *testing.T) {
	open := ui.NewSignal("")
	action := ""
	checked := ui.NewSignal(false)
	menus := barMenus(checked)[:2] // File and a disabled peer.
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			menubar.MenuBar(open, menus, menubar.Options{
				Label: prop.Str("Application"), OnAction: func(id string) { action = id },
			})
		})
	}, testkit.WithSize(500, 400))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight} {
		tt.Key(0, key)
		if open.Peek() != "file" || action != "" || menuAccess(t, tt, ui.RoleMenuItem, "File").Focused {
			t.Fatalf("root arrow %v stole popup focus: open=%q action=%q", key, open.Peek(), action)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if open.Peek() != "" || action != "new" || !menuAccess(t, tt, ui.RoleMenuItem, "File").Focused {
		t.Fatalf("highlighted row did not activate and return focus: open=%q action=%q", open.Peek(), action)
	}
}

func TestMenuBarRootAndNestedPanelsStayInWindow(t *testing.T) {
	for _, width := range []int{390, 1440} {
		open := ui.NewSignal("")
		checked := ui.NewSignal(false)
		action := ""
		menus := barMenus(checked)
		menus = append([]menubar.MenuBarMenu{{ID: "before", Label: "Before", Groups: menus[2].Groups}}, menus...)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Justify(s.End), s.Padding(12)).Children(func() {
				menubar.MenuBar(open, menus, menubar.Options{Label: prop.Str("Application"), OnAction: func(id string) { action = id }})
			})
		}, testkit.WithSize(float32(width), 400))
		tt := h.Tester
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
		if open.Peek() != "" || action != "notes" {
			t.Fatal("nested action did not dispatch original ID and close all levels")
		}
	}
}

func menuAccess(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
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
		open := ui.NewSignal("")
		style := theme.Theme(dark)
		h := testkit.New(t, func() {
			ui.Current().SetTheme(style)
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20), s.Background(style.Background)).Children(func() {
				menubar.MenuBar(open, barMenus(nil), menubar.Options{OnAction: func(string) {}})
			})
		}, testkit.WithSize(390, 320))
		tt := h.Tester
		file := menuAccess(t, tt, ui.RoleMenuItem, "File").Bounds
		face := func(r ui.Rect) (int, int) { return int(r.X + 5), int(r.Y + r.H/2) }
		x, y := face(file)
		idle := tt.Image().RGBAAt(x, y)
		menuClick(t, tt, "File")
		tt.Key(0, ui.KeyRight)
		if open.Peek() != "edit" {
			t.Fatalf("keyboard switch opened %q", open.Peek())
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
		if got := img.RGBAAt(x, y); got != idle {
			t.Fatalf("stationary pointer stole emphasis after Escape (dark=%t): got=%v idle=%v hover=%v", dark, got, idle, style.SurfaceHover)
		}
		pixel := img.RGBAAt(int(edit.X+edit.W/2), int(edit.Y))
		if pixel.R != style.Focus.R || pixel.G != style.Focus.G || pixel.B != style.Focus.B {
			t.Fatalf("returned focus was not visible: %v", pixel)
		}
		// Moving the pointer restores normal closed-bar hover.
		tt.MoveTo(ui.Point{X: file.X + file.W/2 + 2, Y: file.Y + file.H/2})
		if tt.Image().RGBAAt(x, y) == idle {
			t.Fatal("moving the pointer did not restore hover")
		}
	}
}

func TestMenuBarRetiresOpeningWithItsMount(t *testing.T) {
	for _, interrupt := range []string{"window", "route", "unmount", "owner"} {
		t.Run(interrupt, func(t *testing.T) {
			open := ui.NewSignal("")
			replacement := ui.NewSignal("")
			owner := ui.NewSignal(open)
			hidden := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			checked := ui.NewSignal(false)
			menus := barMenus(checked)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Hidden(hidden).Children(func() {
					ui.Show(mounted, func() {
						ui.DynamicOn(owner.Get, func(sig *ui.Signal[string]) {
							menubar.MenuBar(sig, menus, menubar.Options{
								Label:    prop.Str("Application"),
								OnAction: func(string) {},
							})
						})
					})
				})
			}, testkit.WithSize(500, 320))
			tt := h.Tester
			menuClick(t, tt, "File")
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyEnter)
			if open.Peek() != "file" || !tt.HasText("Project") {
				t.Fatal("submenu did not open")
			}
			switch interrupt {
			case "window":
				tt.SetWindowHidden(true)
			case "route":
				hidden.Set(true)
				tt.Frame() // Commit the hidden route before reading its geometry.
				tt.Frame()
			case "unmount":
				mounted.Set(false)
				tt.Frame()
			case "owner":
				owner.Set(replacement)
				tt.Frame()
			}
			if open.Peek() != "" || tt.HasText("Project") {
				t.Fatalf("old bar opening retained: open=%q submenu=%t", open.Peek(), tt.HasText("Project"))
			}
			hidden.Set(false)
			mounted.Set(true)
			tt.SetWindowHidden(false)
			tt.Frame()
			menuClick(t, tt, "File")
			if owner.Peek().Peek() != "file" || tt.HasText("Project") || !tt.HasText("New file") {
				t.Fatal("fresh opening did not return to the root")
			}
		})
	}
}

func TestMenuBarFractionalShiftDoesNotSwitchOpenMenuUnderStationaryPointer(t *testing.T) {
	open := ui.NewSignal("")
	inset := ui.NewSignal[float32](12)
	menus := []menubar.MenuBarMenu{
		{ID: "a", Label: "AAAAAAAA", Groups: []menu.MenuGroup{{ID: "g", Items: []menu.Entry{{ID: "ia", Label: "Item A"}}}}},
		{ID: "b", Label: "BBBBBBBB", Groups: []menu.MenuGroup{{ID: "g", Items: []menu.Entry{{ID: "ib", Label: "Item B"}}}}},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Dynamic(func() s.Attr {
			return s.Padding(12, inset.Get())
		})).Children(func() {
			menubar.MenuBar(open, menus, menubar.Options{Label: prop.Str("App"), OnAction: func(string) {}})
		})
	}, testkit.WithSize(500, 320))
	tt := h.Tester
	menuClick(t, tt, "BBBBBBBB")
	if open.Peek() != "b" {
		t.Fatalf("expected menu b open, got %q", open.Peek())
	}
	btnB := menuAccess(t, tt, ui.RoleMenuItem, "BBBBBBBB").Bounds
	tt.MoveTo(ui.Point{X: btnB.X + 2.1, Y: btnB.Y + btnB.H/2})
	inset.Set(20.3)
	tt.Frame()
	tt.Frame()
	if open.Peek() != "b" {
		t.Fatalf("fractional layout shift switched open menu under stationary pointer: got %q, want b", open.Peek())
	}
}

func TestMenuBarDisabledReasonReadability(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			o := theme.AppearanceOptions{Mode: mode}
			tok := theme.NewAppearance(o).Tokens()
			bg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
			open := ui.NewSignal("")
			checked := ui.NewSignal(false)
			dispatched := ""
			const enabledLabel = "MMMTimestamps"
			const disabledLabel = "MMMUnavailable"
			const disabledReason = "MMMNoPermission"
			menus := []menubar.MenuBarMenu{
				{ID: "view", Label: "View", Groups: []menu.MenuGroup{{ID: "view", Items: []menu.Entry{
					{ID: "ts", Label: enabledLabel, Checked: checked, KeepOpen: true},
					{ID: "locked", Label: disabledLabel, Description: disabledReason, Disabled: true},
				}}}},
			}
			h := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(tok.Surface.Canvas), s.Padding(20)).Children(func() {
					menubar.MenuBar(open, menus, menubar.Options{
						Label:    prop.Str("Application"),
						Width:    240,
						OnAction: func(id string) { dispatched = id },
					})
				})
			}, testkit.WithSize(560, 320), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))
			tt := h.Tester
			menuClick(t, tt, "View")
			tt.Advance(time.Second)

			img := tt.Image()
			peakIn := func(b ui.Rect) float64 {
				best := 1.0
				for y := int(b.Y); y < int(b.Y+b.H); y++ {
					for x := int(b.X); x < int(b.X+b.W); x++ {
						px := img.RGBAAt(x, y)
						best = max(best, theme.ContrastRatio(s.RGB(px.R, px.G, px.B), bg))
					}
				}
				return best
			}
			findRect := func(text string) ui.Rect {
				t.Helper()
				b, ok := tt.Find(text)
				if !ok {
					t.Fatalf("missing menu text %q", text)
				}
				return b
			}
			enabledPeak := peakIn(findRect(enabledLabel))
			disabledRow := findRect(disabledLabel)
			disabledReasonBox := findRect(disabledReason)
			disabledTitlePeak := peakIn(ui.Rect{X: disabledRow.X, Y: disabledRow.Y, W: disabledRow.W, H: max(float32(0), disabledReasonBox.Y-disabledRow.Y)})
			disabledReasonPeak := peakIn(disabledReasonBox)
			if disabledReasonPeak < theme.ContrastNormalText-.1 {
				t.Errorf("%s disabled reason contrast %.2f < %.2f", mode, disabledReasonPeak, theme.ContrastNormalText)
			}
			if disabledTitlePeak < theme.ContrastNonText-.1 || disabledTitlePeak >= enabledPeak || disabledTitlePeak >= disabledReasonPeak {
				t.Errorf("%s disabled title contrast %.2f should stay in [%.2f, min(enabled %.2f, reason %.2f))",
					mode, disabledTitlePeak, theme.ContrastNonText, enabledPeak, disabledReasonPeak)
			}

			// Clicking the disabled item must not dispatch or close the menu.
			locked := menuAccess(t, tt, ui.RoleMenuItem, disabledLabel)
			if !locked.Disabled {
				t.Fatalf("%s expected disabled menu item", mode)
			}
			tt.ClickAt(locked.Bounds.Center())
			if dispatched != "" || open.Peek() != "view" {
				t.Fatalf("%s disabled item acted: dispatched=%q open=%q", mode, dispatched, open.Peek())
			}
		})
	}
}

func TestMenuBarKeyboardConfirmQuietsStationaryPointerHover(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(map[bool]string{false: "light", true: "dark"}[dark], func(t *testing.T) {
			open := ui.NewSignal("")
			action := ""
			style := theme.Theme(dark)
			h := testkit.New(t, func() {
				ui.Current().SetTheme(style)
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20), s.Background(style.Background)).Children(func() {
					menubar.MenuBar(open, barMenus(nil), menubar.Options{
						Label:    prop.Str("Application"),
						OnAction: func(id string) { action = id },
					})
				})
			}, testkit.WithSize(600, 360), testkit.WithReduceMotion(true))
			tt := h.Tester

			fileRect := menuAccess(t, tt, ui.RoleMenuItem, "File").Bounds
			fx, fy := int(fileRect.X+5), int(fileRect.Y+fileRect.H/2)
			idle := tt.Image().RGBAAt(fx, fy)

			// Click File (pointer stays stationary over File), then drill into 2nd-level submenu and confirm via Enter.
			menuClick(t, tt, "File")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyDown)  // Recent
			tt.Key(0, ui.KeyRight) // Project
			tt.Key(0, ui.KeyRight) // Notes
			tt.Key(0, ui.KeyEnter)
			if open.Peek() != "" || action != "notes" {
				t.Fatalf("keyboard submenu confirm failed: open=%q action=%q", open.Peek(), action)
			}
			if got := tt.Image().RGBAAt(fx, fy); got != idle {
				t.Fatalf("stationary pointer left hover fill on closed trigger (dark=%t): got=%v idle=%v", dark, got, idle)
			}

			// Moving the pointer explicitly restores normal hover fill.
			tt.MoveTo(ui.Point{X: fileRect.X + fileRect.W/2 + 2, Y: fileRect.Y + fileRect.H/2})
			if got := tt.Image().RGBAAt(fx, fy); got == idle {
				t.Fatalf("moving pointer did not restore hover fill (dark=%t)", dark)
			}
		})
	}
}

func TestMenuBarCheckDisablesMenu(t *testing.T) {
	for _, effect := range []string{"menu", "bar", "remove"} {
		t.Run(effect, func(t *testing.T) {
			checked := ui.NewSignal(false)
			var actions []string
			h := testkit.New(t, func() {
				bar := menubar.MenuBar(ui.NewSignal(""), func() []menubar.MenuBarMenu {
					menus := barMenus(checked)
					if effect == "remove" && checked.Get() {
						return menus[:2]
					}
					if effect == "menu" {
						menus[2].Disabled = checked.Get()
					}
					return menus
				}, menubar.Options{OnAction: func(id string) { actions = append(actions, id) }})
				if effect == "bar" {
					bar.Disabled(checked)
				}
			}, testkit.WithSize(500, 400))
			menuClick(t, h.Tester, "Edit")
			menuClick(t, h.Tester, "Show toolbar")
			if !checked.Peek() || len(actions) != 1 || actions[0] != "check" {
				t.Fatalf("checked=%t actions=%v", checked.Peek(), actions)
			}
		})
	}
}

func TestMenuBarDisableBeforeDispatch(t *testing.T) {
	for _, scope := range []string{"menu", "bar"} {
		for _, cmd := range []string{"Copy", "Show toolbar"} {
			for _, input := range []string{"pointer", "enter"} {
				t.Run(scope+"/"+cmd+"/"+input, func(t *testing.T) {
					var c *ui.Context
					checked, disabled := ui.NewSignal(false), ui.NewSignal(false)
					var actions []string
					h := testkit.New(t, func() {
						c = ui.Current()
						bar := menubar.MenuBar(ui.NewSignal(""), func() []menubar.MenuBarMenu {
							menus := barMenus(checked)
							if scope == "menu" {
								menus[2].Disabled = disabled.Get()
							}
							return menus
						}, menubar.Options{OnAction: func(id string) { actions = append(actions, id) }})
						if scope == "bar" {
							bar.Disabled(disabled)
						}
					}, testkit.WithSize(500, 400))
					menuClick(t, h.Tester, "Edit")
					p := h.MustFind(cmd).Center()
					if input == "pointer" {
						h.Press(p, 0)
					} else {
						h.MustFocus(cmd)
					}
					c.Post(func() {
						disabled.Set(true)
						if input == "pointer" {
							h.Release(p)
						} else {
							h.Key(0, ui.KeyEnter)
						}
					})
					h.Frame()
					if checked.Peek() || len(actions) > 0 {
						t.Fatalf("checked=%v actions=%v", checked.Peek(), actions)
					}
				})
			}
		}
	}
}

func TestMenuBarSecondaryCaptureDoesNotToggleCheck(t *testing.T) {
	checked := ui.NewSignal(false)
	h := testkit.New(t, func() {
		menubar.MenuBar(ui.NewSignal(""), barMenus(checked), menubar.Options{OnAction: func(string) {}})
	}, testkit.WithSize(500, 400))
	menuClick(t, h.Tester, "Edit")
	p := h.MustFind("Show toolbar").Center()
	h.Press(h.MustFind("Copy").Center(), 0)
	h.PressButton(p, 1, 0)
	h.Release(p)
	h.ReleaseButton(p, 1)
	if checked.Peek() {
		t.Fatal("secondary capture toggled check")
	}
}

func TestMenuBarActionReopensSameMenu(t *testing.T) {
	open := ui.NewSignal("")
	var seen []string
	h := testkit.New(t, func() {
		menubar.MenuBar(open, barMenus(ui.NewSignal(false)), menubar.Options{
			OnAction: func(id string) {
				seen = append(seen, open.Peek())
				open.Set("edit")
			},
		})
	}, testkit.WithSize(500, 400))
	h.MustClick("Edit")
	h.MustClick("Copy")
	h.SettleFrames(3)
	if len(seen) != 1 || seen[0] != "" || open.Peek() != "edit" || !h.HasText("Copy") {
		t.Fatalf("open in callback %q, final %q", seen, open.Peek())
	}
}

func TestMenuBarActionUnmount(t *testing.T) {
	for _, mode := range []string{"check", "close"} {
		t.Run(mode, func(t *testing.T) {
			open, visible := ui.NewSignal(""), ui.NewSignal(true)
			calls := 0
			h := testkit.New(t, func() {
				ui.Show(visible, func() {
					menus := barMenus(visible)
					menubar.MenuBar(open, menus, menubar.Options{OnAction: func(string) { calls++ }})
				})
				if mode == "close" {
					ui.Watch(open.Get, func(id, prev string) {
						if id == "" && prev != "" {
							visible.Set(false)
						}
					})
				}
			})
			h.MustClick("Edit")
			if mode == "close" {
				h.MustClick("Copy")
			} else {
				h.MustClick("Show toolbar")
			}
			if visible.Peek() || calls != 1 {
				t.Fatalf("visible=%v calls=%d", visible.Peek(), calls)
			}
		})
	}
}
