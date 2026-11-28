package menu_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image/color"
	"testing"
	"time"
)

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
func menuChoices() []menu.MenuGroup {
	return []menu.MenuGroup{{ID: "edit", Label: "Edit", Items: []menu.Entry{{ID: "open", Label: "Open"}, {ID: "locked", Label: "Locked", Disabled: true, Description: "No permission"}, {ID: "rename", Label: "Rename", Prefix: "/rename", Icon: icons.Pencil(), TrailingIcon: brands.OpenAI(), Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}}}}}
}

func TestDropdownMenuNativeKeysDisabledAndCheckbox(t *testing.T) {
	open, checked, disabled := false, false, false
	calls := []string{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(20).Children(func() {
			groups := menuChoices()
			groups = append(groups, menu.MenuGroup{ID: "view", Items: []menu.Entry{{ID: "time", Label: "Show time", Checked: &checked, KeepOpen: true}}})
			menu.DropdownMenu(c, &open, groups, menu.Options{Label: "Actions", Trigger: button.Options{Style: button.Style{Disabled: disabled}}, OnAction: func(id string) { calls = append(calls, id) }})
			ui.Box(c).Height(240)
			ui.Button(c, "Outside")
		})
	}, 500, 400)
	menuClick(t, tt, "Actions")
	if !open || len(calls) != 0 {
		t.Fatal("opening invoked action")
	}
	if !menuAccess(t, tt, ui.RoleMenuItem, "Locked").Disabled {
		t.Fatal("disabled semantics")
	}
	a := menuAccess(t, tt, ui.RoleMenuItem, "Rename")
	if a.KeyShortcuts != "F2" {
		t.Fatalf("shortcut metadata %+v", a)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if open || len(calls) != 1 || calls[0] != "rename" {
		t.Fatalf("keys skip disabled open=%t calls=%v", open, calls)
	}
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Show time")
	if !checked || !open || len(calls) != 2 || !menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Show time").Checked {
		t.Fatal("checkbox intent")
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused("Actions") {
		t.Fatal("Escape/focus return")
	}
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Outside")
	if open || len(calls) != 2 {
		t.Fatal("outside dismissal")
	}
	disabled = true
	tt.Frame()
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyEnter)
	if open || len(calls) != 2 {
		t.Fatal("disabled trigger opened")
	}
	disabled = false
	tt.Frame()
	menuClick(t, tt, "Actions")
	disabled = true
	tt.Frame()
	if open {
		t.Fatal("disabled open menu stayed open")
	}
}
func TestDropdownMenuHoverGapEscapeAndIdle(t *testing.T) {
	open, builds, calls := false, 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(30).Children(func() {
			menu.DropdownMenu(c, &open, menuChoices(), menu.Options{Label: "Actions", Hover: true, OnAction: func(string) { calls++ }})
		})
	}, 600, 420)
	a := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.Move(a.X+a.W/2, a.Y+a.H/2)
	tt.Advance(159 * time.Millisecond)
	if open {
		t.Fatal("hover opened before delay")
	}
	tt.Advance(2 * time.Millisecond)
	if !open {
		t.Fatal("hover did not open")
	}
	p := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	tt.Move(p.X+p.W/2, p.Y+p.H/2)
	tt.Advance(250 * time.Millisecond)
	if !open {
		t.Fatal("transition into panel closed menu")
	}
	tt.Move(580, 400)
	tt.Advance(149 * time.Millisecond)
	if !open {
		t.Fatal("left before grace elapsed")
	}
	tt.Advance(2 * time.Millisecond)
	if open || calls != 0 {
		t.Fatal("leave did not dismiss cleanly")
	}
	before := builds
	tt.Advance(time.Second)
	if builds != before {
		t.Fatalf("idle kept scheduling frames %d→%d", before, builds)
	}
	tt.Move(a.X+a.W/2, a.Y+a.H/2)
	tt.Advance(161 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open {
		t.Fatal("Escape reopened under stationary pointer")
	}
	tt.Move(580, 400)
	tt.Move(a.X+a.W/2, a.Y+a.H/2)
	tt.Advance(161 * time.Millisecond)
	if !open {
		t.Fatal("reentry did not open")
	}
	tt.Key(0, ui.KeyDown)
	tt.Move(580, 400)
	tt.Advance(500 * time.Millisecond)
	if !open {
		t.Fatal("hover timeout dismissed keyboard-owned menu")
	}
	tt.Key(0, ui.KeyEscape)
	if calls != 0 {
		t.Fatal("navigation dispatched action")
	}
}
func TestDropdownMenuNoHoverUsesClick(t *testing.T) {
	open := false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Padding(24).Children(func() {
			menu.DropdownMenu(c, &open, menuChoices(), menu.Options{Label: "Actions", Hover: true, OnAction: func(string) {}})
		})
	}, 400, 300, ui.TesterOptions{Preferences: ui.Preferences{NoHover: true, NoAnyHover: true}})
	a := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.Move(a.X+10, a.Y+10)
	tt.Advance(time.Second)
	if open {
		t.Fatal("no-hover device opened on hover")
	}
	menuClick(t, tt, "Actions")
	if !open {
		t.Fatal("click fallback")
	}
}
func TestDropdownMenuPlacementAndWindowEdges(t *testing.T) {
	for _, placement := range []menu.MenuPlacement{menu.MenuBelowStart, menu.MenuBelowEnd, menu.MenuAboveStart, menu.MenuAboveEnd, menu.MenuAfter, menu.MenuBefore} {
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
					menu.DropdownMenu(c, &open, menuChoices(), menu.Options{Label: "Actions", Placement: placement, Width: 220, OnAction: func(string) {}})
				})
			})
		}, 1000, 700)
		menuClick(t, tt, "Actions")
		b := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
		p := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
		switch placement {
		case menu.MenuBelowStart, menu.MenuBelowEnd:
			if p.Y < b.Y+b.H-.1 {
				t.Fatalf("below: %+v %+v", b, p)
			}
		case menu.MenuAboveStart, menu.MenuAboveEnd:
			if p.Y+p.H > b.Y+.1 {
				t.Fatalf("above: %+v %+v", b, p)
			}
		case menu.MenuAfter:
			if p.X < b.X+b.W-.1 {
				t.Fatal("after")
			}
		case menu.MenuBefore:
			if p.X+p.W > b.X+.1 {
				t.Fatal("before")
			}
		}
	}
	for _, rtl := range []bool{false, true} {
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().AlignItems(ui.End).Justify(ui.End).Padding(8).Children(func() {
				menu.DropdownMenu(c, &open, menuChoices(), menu.Options{Label: "Actions", Placement: menu.MenuAfter, OnAction: func(string) {}})
			})
		}, 320, 220)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		menuClick(t, tt, "Actions")
		p := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
		if p.X < 0 || p.Y < 0 || p.X+p.W > 320.1 || p.Y+p.H > 220.1 {
			t.Fatalf("edge rtl=%t %+v", rtl, p)
		}
	}
}
func TestDropdownMenuHeightKeyboardRevealAndSubmenu(t *testing.T) {
	open := false
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		groups := []menu.MenuGroup{{ID: "long"}}
		for i := 0; i < 24; i++ {
			groups[0].Items = append(groups[0].Items, menu.Entry{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i)})
		}
		ui.Column(c).Padding(16).Children(func() {
			menu.DropdownMenu(c, &open, groups, menu.Options{Label: "Actions", MaxHeight: 140, OnAction: func(id string) { selected = id }})
		})
	}, 390, 320)
	menuClick(t, tt, "Actions")
	panel := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	if panel.H > 140.1 {
		t.Fatalf("height %v", panel.H)
	}
	first := menuAccess(t, tt, ui.RoleMenuItem, "Item 00").Bounds.Y
	tt.Scroll(panel.X+panel.W/2, panel.Y+panel.H/2, 0, 300)
	if menuAccess(t, tt, ui.RoleMenuItem, "Item 00").Bounds.Y >= first {
		t.Fatal("wheel did not scroll panel")
	}
	tt.Key(0, ui.KeyEnd)
	last := menuAccess(t, tt, ui.RoleMenuItem, "Item 23")
	if last.Offscreen || last.Bounds.Y < panel.Y || last.Bounds.Y+last.Bounds.H > panel.Y+panel.H+.1 {
		t.Fatalf("keyboard did not reveal final row: %+v panel%+v", last, panel)
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "23" || open {
		t.Fatal("last item could not be selected")
	}
	open = false
	tt = ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(16).Children(func() {
			menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{{ID: "move", Label: "Move", Children: []menu.MenuGroup{{ID: "projects", Items: []menu.Entry{{ID: "ui", Label: "Mila UI"}}}}}}}}, menu.Options{Label: "Actions", OnAction: func(id string) { selected = id }})
		})
	}, 390, 320)
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Mila UI") {
		t.Fatal("submenu")
	}
	tt.Key(0, ui.KeyEscape)
	if !open || tt.HasText("Mila UI") {
		t.Fatal("submenu Escape")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if selected != "ui" || open {
		t.Fatal("submenu choice")
	}
}
func TestDropdownMenuDangerHighlightPixels(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceLight, HighContrast: true}, {Mode: theme.AppearanceDark, HighContrast: true}, {Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		appearance := theme.NewAppearance(options)
		tok := theme.TokensForAppearance(appearance)
		open := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			ui.Column(c).Padding(20).Children(func() {
				menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{{ID: "delete", Label: "Delete", Danger: true, Icon: icons.Trash2()}}}}, menu.Options{Label: "Actions", OnAction: func(string) {}})
			})
		}, 390, 240)
		menuClick(t, tt, "Actions")
		tt.Key(0, ui.KeyHome)
		a := menuAccess(t, tt, ui.RoleMenuItem, "Delete").Bounds
		// Sample the highlighted row's empty right end, away from glyphs/radii.
		pixel := tt.Image().RGBAAt(int(a.X+a.W-12), int(a.Y+a.H/2))
		panelBg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
		want := theme.Composite(tok.Action.DangerSurfaceHover, panelBg)
		if options.Mode == theme.AppearanceBlack {
			want = tok.Surface.Canvas
		}
		if !rgbaNear(pixel, color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}, 1) {
			t.Fatalf("danger highlight %s/high contrast=%t = %v, want %v", options.Mode, options.HighContrast, pixel, want)
		}
		got := ui.RGB(pixel.R, pixel.G, pixel.B)
		if ratio := theme.ContrastRatio(tok.Action.DangerText, got); ratio < theme.ContrastNormalText {
			t.Fatalf("danger highlight text contrast %s/hc=%t = %.2f (%v on %v), want >= 4.5:1", options.Mode, options.HighContrast, ratio, tok.Action.DangerText, got)
		}
	}
}

func rgbaNear(a, b color.RGBA, tol int) bool {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol && diff(a.A, b.A) <= tol
}

func TestDropdownMenuHoverSubmenuStaysInsideNarrowWindow(t *testing.T) {
	open := false
	leaf := []menu.MenuGroup{{ID: "leaf", Items: []menu.Entry{{ID: "target", Label: "Target"}}}}
	tree := []menu.MenuGroup{{ID: "root", Items: []menu.Entry{{ID: "move", Label: "Move", Children: []menu.MenuGroup{{ID: "projects", Items: []menu.Entry{{ID: "more", Label: "More", Children: leaf}}}}}}}}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(16).Children(func() {
			menu.DropdownMenu(c, &open, tree, menu.Options{Label: "Actions", Hover: true, OnAction: func(string) {}})
		})
	}, 390, 400)
	b := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.Move(b.X+10, b.Y+10)
	tt.Advance(161 * time.Millisecond)
	for _, name := range []string{"Move", "More"} {
		a := menuAccess(t, tt, ui.RoleMenuItem, name).Bounds
		tt.Move(a.X+a.W/2, a.Y+a.H/2)
		tt.Frame()
	}
	a := menuAccess(t, tt, ui.RoleMenuItem, "Target").Bounds
	tt.Move(a.X+a.W/2, a.Y+a.H/2)
	tt.Advance(350 * time.Millisecond)
	if !open {
		t.Fatal("hovering nested panel dismissed its root")
	}
	for _, name := range []string{"Actions", "Move", "More"} {
		r := menuAccess(t, tt, ui.RoleMenu, name).Bounds
		if r.X < 0 || r.Y < 0 || r.X+r.W > 390.1 || r.Y+r.H > 400.1 {
			t.Fatalf("nested %q outside window: %+v", name, r)
		}
	}
}

func TestDropdownMenuResizeKeepsHighlightAndFitsWindow(t *testing.T) {
	open, selected := false, ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Center().Children(func() {
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				menu.DropdownMenu(c, &open, menuChoices(), menu.Options{Label: "Actions", Placement: menu.MenuAfter, OnAction: func(id string) { selected = id }})
			})
		})
	}, 800, 500)
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.SetSize(240, 240)
	p := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	if !open || selected != "" || p.X < 0 || p.Y < 0 || p.X+p.W > 240.1 || p.Y+p.H > 240.1 {
		t.Fatalf("resize open=%t selection=%q bounds=%+v", open, selected, p)
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "rename" {
		t.Fatalf("resize changed highlighted action %q", selected)
	}
}

func TestActionMenuCancelConfirmationActionIDDoesNotCollide(t *testing.T) {
	var state menu.ActionMenuState
	invoked := ""
	tt := ui.NewTester(func(c *ui.Context) {
		menu.ActionMenu(c, &state, menu.ActionMenuOptions{
			ObjectID: "run-1", Title: "Run 1", TriggerLabel: "Run actions", CancelLabel: "Keep running",
			Actions: []menu.ActionItem{
				{ID: "cancel-confirmation", Label: "Cancel run", Danger: true, ConfirmLabel: "Confirm cancel run", Invoke: func(id string) { invoked = id }},
			},
		}, ui.Element{})
	}, 360, 280)
	menuClick(t, tt, "Run actions")
	menuClick(t, tt, "Cancel run")
	if state.ArmedID() != "cancel-confirmation" || invoked != "" {
		t.Fatalf("expected armed confirmation, got armed=%q invoked=%q", state.ArmedID(), invoked)
	}
	menuClick(t, tt, "Keep running")
	if state.ArmedID() != "" || invoked != "" {
		t.Fatalf("cancel confirmation item failed: armed=%q invoked=%q", state.ArmedID(), invoked)
	}
}

func TestMenuCommandsStayLeadingAndPreserveHints(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		menu.DropdownMenu(c, &open, []menu.MenuGroup{{ID: "commands", Items: []menu.Entry{
			{ID: "cwd", Label: "切换工作目录", Prefix: "/cd", TrailingIcon: brands.OpenAI()},
			{ID: "export", Label: "导出会话", Prefix: "/export", TrailingIcon: brands.OpenAI(), Shortcut: &menu.MenuShortcut{Hint: "Alt+E", Modifiers: ui.Alt, Key: ui.KeyE}},
			{ID: "queue", Label: "原生队列", Prefix: "codex queue"},
		}}}, menu.Options{Label: "Actions", OnAction: func(string) {}})
	}, 600, 500)
	var start float32
	for _, pair := range [][2]string{{"/cd", "切换工作目录"}, {"/export", "导出会话"}, {"codex queue", "原生队列"}} {
		command, cok := tt.Find(pair[0])
		label, lok := tt.Find(pair[1])
		if !cok || !lok || command.W <= 0 || label.W <= 0 {
			t.Fatalf("missing command/label: %v %v", command, label)
		}
		if start == 0 {
			start = command.X
		}
		if command.X != start {
			t.Fatal("commands no longer share the leading anchor")
		}
	}
	if _, ok := tt.Find("Alt+E"); !ok {
		t.Fatal("shortcut lost")
	}
}
