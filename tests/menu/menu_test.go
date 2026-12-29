package menu_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func menuAccess(t testing.TB, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	return a
}

func menuClick(t testing.TB, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
}

func menuChoices() []menu.MenuGroup {
	return []menu.MenuGroup{{ID: "edit", Label: "Edit", Items: []menu.Entry{
		{ID: "open", Label: "Open"},
		{ID: "locked", Label: "Locked", Disabled: true, Description: "No permission"},
		{ID: "rename", Label: "Rename", Prefix: "/rename", Icon: icons.Pencil(), TrailingIcon: brands.OpenAI(), Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2}},
	}}}
}

func TestDropdownMenuNativeKeysDisabledAndCheckbox(t *testing.T) {
	open := ui.NewSignal(false)
	checked := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	calls := []string{}
	groups := append(menuChoices(), menu.MenuGroup{ID: "view", Items: []menu.Entry{{ID: "time", Label: "Show time", Checked: checked, KeepOpen: true}}})

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			menu.DropdownMenu(open, groups, menu.Options{
				Label:    prop.Str("Actions"),
				OnAction: func(id string) { calls = append(calls, id) },
			}).Disabled(disabled.Get)
			ui.Box().Style(s.Height(240))
			ui.Button("Outside")
		})
	}, testkit.WithSize(500, 400), testkit.WithMode(theme.AppearanceDark))
	tt := h.Tester

	menuClick(t, tt, "Actions")
	if !open.Peek() || len(calls) != 0 {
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
	if open.Peek() || len(calls) != 1 || calls[0] != "rename" {
		t.Fatalf("keys skip disabled open=%t calls=%v", open.Peek(), calls)
	}
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Show time")
	if !checked.Peek() || !open.Peek() || len(calls) != 2 || !menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Show time").Checked {
		t.Fatal("checkbox intent")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Actions") {
		t.Fatal("Escape/focus return")
	}
	menuClick(t, tt, "Actions")
	menuClick(t, tt, "Outside")
	if open.Peek() || len(calls) != 2 {
		t.Fatal("outside dismissal")
	}
	disabled.Set(true)
	tt.Frame()
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || len(calls) != 2 {
		t.Fatal("disabled trigger opened")
	}
	disabled.Set(false)
	tt.Frame()
	menuClick(t, tt, "Actions")
	disabled.Set(true)
	tt.Frame()
	if open.Peek() {
		t.Fatal("disabled open menu stayed open")
	}
}

func TestDropdownMenuHoverGapEscapeAndIdle(t *testing.T) {
	open := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(30)).Children(func() {
			menu.DropdownMenu(open, menuChoices(), menu.Options{Label: prop.Str("Actions"), Hover: true, OnAction: func(string) { calls++ }})
		})
	}, testkit.WithSize(600, 420), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester

	a := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Advance(120 * time.Millisecond)
	if open.Peek() {
		t.Fatal("hover opened before delay")
	}
	tt.Advance(16 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("hover did not open")
	}
	p := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	tt.MoveTo(ui.Point{X: p.X + p.W/2, Y: p.Y + p.H/2})
	tt.Advance(250 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("transition into panel closed menu")
	}
	tt.MoveTo(ui.Point{X: 580, Y: 400})
	tt.Advance(110 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("left before grace elapsed")
	}
	tt.Advance(16 * time.Millisecond)
	if open.Peek() || calls != 0 {
		t.Fatal("leave did not dismiss cleanly")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
		t.Fatalf("idle kept scheduling work frame=%t anim=%t timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Advance(161 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open.Peek() {
		t.Fatal("Escape reopened under stationary pointer")
	}
	tt.MoveTo(ui.Point{X: 580, Y: 400})
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Advance(161 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("reentry did not open")
	}
	tt.Key(0, ui.KeyDown)
	tt.MoveTo(ui.Point{X: 580, Y: 400})
	tt.Advance(500 * time.Millisecond)
	if !open.Peek() {
		t.Fatal("hover timeout dismissed keyboard-owned menu")
	}
	tt.Key(0, ui.KeyEscape)
	if calls != 0 {
		t.Fatal("navigation dispatched action")
	}
}

func TestDropdownMenuNoHoverUsesClick(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(24)).Children(func() {
			menu.DropdownMenu(open, menuChoices(), menu.Options{Label: prop.Str("Actions"), Hover: true, OnAction: func(string) {}})
		})
	}, testkit.WithSize(400, 300), testkit.WithPreferences(ui.Preferences{NoHover: true, NoAnyHover: true}))
	tt := h.Tester

	a := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.MoveTo(ui.Point{X: a.X + 10, Y: a.Y + 10})
	tt.Advance(time.Second)
	if open.Peek() {
		t.Fatal("no-hover device opened on hover")
	}
	menuClick(t, tt, "Actions")
	if !open.Peek() {
		t.Fatal("click fallback")
	}
}

func TestDropdownMenuPlacementAndWindowEdges(t *testing.T) {
	for _, placement := range []menu.Placement{menu.BelowStart, menu.BelowEnd, menu.AboveStart, menu.AboveEnd, menu.After, menu.Before} {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
					menu.DropdownMenu(open, menuChoices(), menu.Options{Label: prop.Str("Actions"), Placement: placement, Width: 220, OnAction: func(string) {}})
				})
			})
		}, testkit.WithSize(1000, 700))
		tt := h.Tester
		menuClick(t, tt, "Actions")
		b := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
		p := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
		switch placement {
		case menu.BelowStart, menu.BelowEnd:
			if p.Y < b.Y+b.H-.1 {
				t.Fatalf("below: %+v %+v", b, p)
			}
		case menu.AboveStart, menu.AboveEnd:
			if p.Y+p.H > b.Y+.1 {
				t.Fatalf("above: %+v %+v", b, p)
			}
		case menu.After:
			if p.X < b.X+b.W-.1 {
				t.Fatal("after")
			}
		case menu.Before:
			if p.X+p.W > b.X+.1 {
				t.Fatal("before")
			}
		}
	}
	for _, rtl := range []bool{false, true} {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.End), s.Justify(s.End), s.Padding(8)).Children(func() {
				menu.DropdownMenu(open, menuChoices(), menu.Options{Label: prop.Str("Actions"), Placement: menu.After, OnAction: func(string) {}})
			})
		}, testkit.WithSize(320, 220))
		tt := h.Tester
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
	open := ui.NewSignal(false)
	selected := ""
	groups := []menu.MenuGroup{{ID: "long"}}
	for i := 0; i < 24; i++ {
		groups[0].Items = append(groups[0].Items, menu.Entry{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i)})
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			menu.DropdownMenu(open, groups, menu.Options{Label: prop.Str("Actions"), MaxHeight: 140, OnAction: func(id string) { selected = id }})
		})
	}, testkit.WithSize(390, 320))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	panel := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	if panel.H > 140.1 {
		t.Fatalf("height %v", panel.H)
	}
	first := menuAccess(t, tt, ui.RoleMenuItem, "Item 00").Bounds.Y
	tt.Scroll(ui.Point{X: panel.X + panel.W/2, Y: panel.Y + panel.H/2}, 0, 300)
	if menuAccess(t, tt, ui.RoleMenuItem, "Item 00").Bounds.Y >= first {
		t.Fatal("wheel did not scroll panel")
	}
	tt.Key(0, ui.KeyEnd)
	last := menuAccess(t, tt, ui.RoleMenuItem, "Item 23")
	if last.Offscreen || last.Bounds.Y < panel.Y || last.Bounds.Y+last.Bounds.H > panel.Y+panel.H+.1 {
		t.Fatalf("keyboard did not reveal final row: %+v panel%+v", last, panel)
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "23" || open.Peek() {
		t.Fatal("last item could not be selected")
	}

	openSub := ui.NewSignal(false)
	h2 := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			menu.DropdownMenu(openSub, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{{ID: "move", Label: "Move", Children: []menu.MenuGroup{{ID: "projects", Items: []menu.Entry{{ID: "ui", Label: "Mila UI"}}}}}}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(id string) { selected = id }})
		})
	}, testkit.WithSize(390, 320))
	tt2 := h2.Tester
	menuClick(t, tt2, "Actions")
	tt2.Key(0, ui.KeyHome)
	tt2.Key(0, ui.KeyRight)
	if !tt2.HasText("Mila UI") {
		t.Fatal("submenu")
	}
	tt2.Key(0, ui.KeyEscape)
	if !openSub.Peek() || tt2.HasText("Mila UI") {
		t.Fatal("submenu Escape")
	}
	tt2.Key(0, ui.KeyRight)
	tt2.Key(0, ui.KeyEnter)
	if selected != "ui" || openSub.Peek() {
		t.Fatal("submenu choice")
	}
}

func TestDropdownMenuDangerHighlightPixels(t *testing.T) {
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceLight, HighContrast: true}, {Mode: theme.AppearanceDark, HighContrast: true}, {Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		appearance := theme.NewAppearance(options)
		tok := appearance.Tokens()
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(20)).Children(func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{{ID: "delete", Label: "Delete", Danger: true, Icon: icons.Trash2()}}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}})
			})
		}, testkit.WithSize(390, 240), testkit.WithAppearanceOptions(options))
		tt := h.Tester
		menuClick(t, tt, "Actions")
		tt.Key(0, ui.KeyHome)
		a := menuAccess(t, tt, ui.RoleMenuItem, "Delete").Bounds
		// Sample the highlighted row's empty right end, away from glyphs/radii.
		pixel := tt.Image().RGBAAt(int(a.X+a.W-12), int(a.Y+a.H/2))
		panelBg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
		want := theme.Composite(tok.Action.DangerSurfaceHover, panelBg)
		if options.Mode == theme.AppearanceBlack {
			want = tok.Surface.Hover
		}
		if !testkit.RGBANear(pixel, color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}, 1) {
			t.Fatalf("danger highlight %s/high contrast=%t = %v, want %v", options.Mode, options.HighContrast, pixel, want)
		}
		got := s.RGB(pixel.R, pixel.G, pixel.B)
		if ratio := theme.ContrastRatio(tok.Action.DangerText, got); ratio < theme.ContrastNormalText {
			t.Fatalf("danger highlight text contrast %s/hc=%t = %.2f (%v on %v), want >= 4.5:1", options.Mode, options.HighContrast, ratio, tok.Action.DangerText, got)
		}
	}
}

func TestDropdownMenuHoverSubmenuStaysInsideNarrowWindow(t *testing.T) {
	open := ui.NewSignal(false)
	leaf := []menu.MenuGroup{{ID: "leaf", Items: []menu.Entry{{ID: "target", Label: "Target"}}}}
	tree := []menu.MenuGroup{{ID: "root", Items: []menu.Entry{{ID: "move", Label: "Move", Children: []menu.MenuGroup{{ID: "projects", Items: []menu.Entry{{ID: "more", Label: "More", Children: leaf}}}}}}}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			menu.DropdownMenu(open, tree, menu.Options{Label: prop.Str("Actions"), Hover: true, OnAction: func(string) {}})
		})
	}, testkit.WithSize(390, 400))
	tt := h.Tester
	b := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	tt.MoveTo(ui.Point{X: b.X + 10, Y: b.Y + 10})
	tt.Advance(161 * time.Millisecond)
	for _, name := range []string{"Move", "More"} {
		a := menuAccess(t, tt, ui.RoleMenuItem, name).Bounds
		tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
		tt.Frame()
	}
	a := menuAccess(t, tt, ui.RoleMenuItem, "Target").Bounds
	tt.MoveTo(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	tt.Advance(350 * time.Millisecond)
	if !open.Peek() {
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
	open := ui.NewSignal(false)
	selected := ""
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
				menu.DropdownMenu(open, menuChoices(), menu.Options{Label: prop.Str("Actions"), Placement: menu.After, OnAction: func(id string) { selected = id }})
			})
		})
	}, testkit.WithSize(800, 500))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Resize(240, 240)
	p := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	if !open.Peek() || selected != "" || p.X < 0 || p.Y < 0 || p.X+p.W > 240.1 || p.Y+p.H > 240.1 {
		t.Fatalf("resize open=%t selection=%q bounds=%+v", open.Peek(), selected, p)
	}
	tt.Key(0, ui.KeyEnter)
	if selected != "rename" {
		t.Fatalf("resize changed highlighted action %q", selected)
	}
}

func TestActionMenuCancelConfirmationActionIDDoesNotCollide(t *testing.T) {
	var state menu.ActionMenuState
	invoked := ""
	h := testkit.New(t, func() {
		menu.ActionMenu(&state, menu.ActionMenuOptions{
			ObjectID: prop.Str("run-1"), Title: prop.Str("Run 1"), TriggerLabel: prop.Str("Run actions"), CancelLabel: prop.Str("Keep running"),
			Actions: func() []menu.ActionItem {
				return []menu.ActionItem{
					{ID: "cancel-confirmation", Label: "Cancel run", Danger: true, ConfirmLabel: "Confirm cancel run", OnInvoke: func(id string) { invoked = id }},
				}
			},
		}, ui.Element{})
	}, testkit.WithSize(360, 280))
	tt := h.Tester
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
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, []menu.MenuGroup{{ID: "commands", Items: []menu.Entry{
			{ID: "cwd", Label: "切换工作目录", Prefix: "/cd", TrailingIcon: brands.OpenAI()},
			{ID: "export", Label: "导出会话", Prefix: "/export", TrailingIcon: brands.OpenAI(), Shortcut: &menu.MenuShortcut{Hint: "Alt+E", Modifiers: ui.Alt, Key: ui.KeyE}},
			{ID: "queue", Label: "原生队列", Prefix: "codex queue"},
		}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}})
	}, testkit.WithSize(600, 500))
	tt := h.Tester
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

func TestDropdownEntryRequiresMatchingPrimaryPress(t *testing.T) {
	for _, target := range []string{"Run", "Pinned"} {
		t.Run(target, func(t *testing.T) {
			open, checked := ui.NewSignal(false), ui.NewSignal(false)
			var actions []string
			h := testkit.New(t, func() {
				menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{
					{ID: "other", Label: "Other"},
					{ID: "Run", Label: "Run"},
					{ID: "Pinned", Label: "Pinned", Checked: checked, KeepOpen: true},
				}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(id string) { actions = append(actions, id) }})
			}, testkit.WithSize(480, 360))
			h.MustClick("Actions")
			a, b := h.MustFind("Other").Center(), h.MustFind(target).Center()
			for _, button := range []int{1, 2} {
				for _, start := range []ui.Point{a, b} {
					h.PressButton(start, 0, 1)
					h.PressButton(b, button, 1)
					h.ReleaseButton(b, 0)
					h.ReleaseButton(b, button)
					if !open.Peek() || len(actions) != 0 || checked.Peek() {
						t.Fatalf("button %d at %v: open=%v actions=%v checked=%v", button, start, open.Peek(), actions, checked.Peek())
					}
				}
			}
			h.ClickAt(b)
			if len(actions) != 1 || actions[0] != target || open.Peek() != (target == "Pinned") || checked.Peek() != open.Peek() {
				t.Fatalf("primary click: open=%v actions=%v checked=%v", open.Peek(), actions, checked.Peek())
			}
		})
	}
}

func TestDropdownTriggerDragSelectsEntry(t *testing.T) {
	open := ui.NewSignal(false)
	var actions []string
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, menuChoices(), menu.Options{
			Label: prop.Str("Actions"), OnAction: func(id string) { actions = append(actions, id) },
		})
	}, testkit.WithSize(480, 360))
	h.Press(h.MustFind("Actions").Center(), 0)
	h.Release(h.MustFind("Open").Center())
	if open.Peek() || len(actions) != 1 || actions[0] != "open" {
		t.Fatalf("trigger drag: open=%v actions=%v", open.Peek(), actions)
	}
}

// The tester takes a whole batch of posts before rendering. Queue the next
// input first so it runs after the unmatched release but before that
// release's posted work. Only send one input in this pre-render callback.
func releaseWithNextInput(h *testkit.Harness, post func(func()), button int, next func(ui.Point)) {
	a, b := h.MustFind("Other").Center(), h.MustFind("Run").Center()
	h.PressButton(a, 0, 1)
	h.PressButton(b, button, 1)
	post(func() { next(b) })
	h.ReleaseButton(b, 0)
	h.ReleaseButton(b, button)
}

func TestDropdownImmediateInputAfterCaptureTransfer(t *testing.T) {
	for _, kind := range []string{"ordinary", "keep open", "submenu"} {
		for _, input := range []string{"enter", "space", "click"} {
			t.Run(kind+"/"+input, func(t *testing.T) {
				open, checked := ui.NewSignal(true), ui.NewSignal(false)
				entry := menu.Entry{ID: "run", Label: "Run"}
				if kind == "keep open" {
					entry.Checked, entry.KeepOpen = checked, true
				}
				groups := []menu.MenuGroup{{Items: []menu.Entry{{ID: "other", Label: "Other"}, entry}}}
				if kind == "submenu" {
					groups = []menu.MenuGroup{{Items: []menu.Entry{{ID: "more", Label: "More", Children: groups}}}}
				}
				var actions []string
				var post func(func())
				h := testkit.New(t, func() {
					post = ui.Current().Post
					menu.DropdownMenu(open, groups, menu.Options{
						Label: prop.Str("Actions"), OnAction: func(id string) { actions = append(actions, id) },
					})
				}, testkit.WithSize(760, 360), testkit.WithReduceMotion(true))
				if kind == "submenu" {
					h.MustClick("More")
				}
				releaseWithNextInput(h, post, 1, func(b ui.Point) {
					if !open.Peek() || checked.Peek() || len(actions) != 0 {
						t.Fatalf("unmatched release: open=%t checked=%t actions=%v", open.Peek(), checked.Peek(), actions)
					}
					switch input {
					case "enter":
						h.Key(0, ui.KeyEnter)
					case "space":
						h.Key(0, ui.KeySpace)
					case "click":
						h.ClickAt(b)
					}
				})
				if len(actions) != 1 || actions[0] != "run" || open.Peek() != entry.KeepOpen || checked.Peek() != entry.KeepOpen {
					t.Fatalf("next input: open=%t checked=%t actions=%v", open.Peek(), checked.Peek(), actions)
				}
			})
		}
	}
}

func TestDropdownRemountAroundPostedRestore(t *testing.T) {
	version := ui.NewSignal(0)
	var trigger ui.Element
	var post func(func())
	var actions []int
	h := testkit.New(t, func() {
		post = ui.Current().Post
		ui.Dynamic(func() {
			owner := version.Get()
			trigger = menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "other", Label: "Other"},
				{ID: "run", Label: "Run", KeepOpen: true},
			}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(id string) {
				if id != "run" {
					t.Errorf("unexpected action %q", id)
				}
				actions = append(actions, owner)
			}})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	for i, when := range []string{"before", "after", "before"} {
		old := trigger
		remount := func() { version.Set(i + 1) }
		releaseWithNextInput(h, post, 2, func(ui.Point) {
			if when == "before" {
				remount()
			} else {
				// The next batch runs after the old restore in this batch.
				post(remount)
			}
		})
		if old.Valid() || !trigger.Valid() || len(actions) != i {
			t.Fatalf("remount %d %s restore: old=%t new=%t actions=%v", i, when, old.Valid(), trigger.Valid(), actions)
		}
		h.MustClick("Run")
		if len(actions) != i+1 || actions[i] != i+1 {
			t.Fatalf("remount %d %s restore: actions=%v", i, when, actions)
		}
	}
}

func TestDropdownMenuReduceMotionPreservesCustomIconOnly(t *testing.T) {
	render := func(reduceMotion bool) []byte {
		open := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Row().Style(s.Padding(12)).Children(func() {
				menu.DropdownMenu(open, menuChoices(), menu.Options{
					Label: prop.Str("More"),
					Trigger: button.Options{
						Icon: icons.Ellipsis,
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Small,
							IconOnly: true,
						},
					},
					OnAction: func(string) {},
				})
			})
		}, testkit.WithSize(240, 200), testkit.WithReduceMotion(reduceMotion))
		r := menuAccess(t, h.Tester, ui.RoleMenuButton, "More").Bounds
		img := h.Image()
		x0, y0 := int(r.X), int(r.Y)
		x1, y1 := int(r.X+r.W), int(r.Y+r.H)
		out := make([]byte, 0, (x1-x0)*(y1-y0)*4)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				cr, cg, cb, ca := img.At(x, y).RGBA()
				out = append(out, byte(cr>>8), byte(cg>>8), byte(cb>>8), byte(ca>>8))
			}
		}
		return out
	}

	normal := render(false)
	reduced := render(true)
	if string(normal) != string(reduced) {
		t.Fatal("ReduceMotion branch altered custom IconOnly DropdownMenu trigger icon while open")
	}
}

func TestMenuEnterOwnership(t *testing.T) {
	for _, kind := range []string{"keep open", "dropdown", "action"} {
		t.Run(kind, func(t *testing.T) {
			st := menu.NewActionMenuState()
			calls := 0
			run := func(string) { calls++ }
			keep := kind == "keep open"
			h := testkit.New(t, func() {
				if kind == "action" {
					menu.ActionMenu(st, menu.ActionMenuOptions{
						ObjectID: prop.Str("row"), TriggerLabel: prop.Str("Actions"),
						Actions: func() []menu.ActionItem {
							return []menu.ActionItem{{ID: "run", Label: "Run", OnInvoke: run}}
						},
					}, ui.Element{})
					return
				}
				menu.DropdownMenu(st.Open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run", KeepOpen: keep}}}}, menu.Options{Label: prop.Str("Actions"), OnAction: run})
			}, testkit.WithSize(480, 340), testkit.WithReduceMotion(true))
			h.MustFocus("Actions")
			h.Key(0, ui.KeyEnter)
			h.MustFocus("Run")
			h.KeyPress(0, ui.KeyEnter)
			if keep {
				h.KeyRepeat(0, ui.KeyEnter)
				h.KeyRelease(0, ui.KeyEnter)
			} else if !h.Focused("Actions") {
				t.Fatal("trigger did not regain focus")
			}
			want := 1
			if keep {
				want++
			}
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			if calls != want || st.IsOpen() != keep {
				t.Fatalf("repeat calls=%d open=%t", calls, st.IsOpen())
			}
			h.Key(0, ui.KeyEnter)
			if !st.IsOpen() || (keep && calls != want+1) {
				t.Fatal("fresh Enter lost")
			}
		})
	}
}

func TestMenuOverflowReleaseAfterCaptureLoss(t *testing.T) {
	open, checked := ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		entry := menu.Entry{
			ID: "run", Label: "Run", Icon: icons.Pencil(), Value: "Value",
			TrailingIcon: brands.OpenAI(), Shortcut: &menu.MenuShortcut{Hint: "F2", Key: ui.KeyF2},
			Control: menu.ControlVisibility, Checked: checked, KeepOpen: true,
		}
		menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{entry}}}, menu.Options{Width: 116, Label: prop.Str("Actions")})
	}, testkit.WithSize(620, 360))
	h.MustClick("Actions")
	rect := h.MustFind("Run")
	pt := rect.Center()
	h.PressButton(pt, 0, 1)
	h.PressButton(pt, 2, 1)
	pt.X = rect.X + rect.W + 4
	h.MoveTo(pt)
	h.ReleaseButton(pt, 0)
	h.ReleaseButton(pt, 2)
	if checked.Peek() {
		t.Fatal("cancelled release toggled item")
	}
}

func TestMenuRefreshViewport(t *testing.T) {
	for _, mode := range []string{"move", "browse", "replace", "branch", "hover", "dismiss", "repeat", "deep", "right", "enter"} {
		t.Run(mode, func(t *testing.T) {
			open := ui.NewSignal(false)
			items := make([]menu.Entry, 40)
			for i := range items {
				items[i] = menu.Entry{ID: fmt.Sprint(i), Label: fmt.Sprintf("Cmd%d", i)}
			}
			branch := mode == "branch" || mode == "repeat" || mode == "deep"
			if branch || mode == "enter" || mode == "right" {
				items[1].Children = []menu.MenuGroup{{Items: []menu.Entry{{ID: "job", Label: "Job"}}}}
				if mode == "deep" {
					items[1].Children = []menu.MenuGroup{{Items: []menu.Entry{{ID: "sub", Label: "Sub", Children: items[1].Children}}}}
				}
			}
			data := ui.NewSignalFunc([]menu.MenuGroup{{Items: items}}, nil)
			chosen := ""
			tt := testkit.New(t, func() {
				menu.DropdownMenu(open, data.Get, menu.Options{Label: prop.Str("Actions"), MaxHeight: 170, OnAction: func(id string) { chosen = id }})
			}, testkit.WithSize(720, 540), testkit.WithReduceMotion(true)).Tester
			menuClick(t, tt, "Actions")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyDown)
			row := func() ui.AccessInfo { return menuAccess(t, tt, ui.RoleMenuItem, "Cmd1") }
			if !row().Focused || row().Offscreen {
				t.Fatal("no initial focus")
			}
			if mode == "right" || mode == "enter" {
				b := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
				tt.Scroll(ui.Point{X: b.X + 2, Y: b.Center().Y}, 0, 600)
				tt.Frame()
				if !row().Focused || !row().Offscreen {
					t.Fatal("opener did not scroll away with focus")
				}
				key := ui.KeyRight
				if mode == "enter" {
					key = ui.KeyEnter
				}
				tt.Key(0, key)
				if row().Offscreen {
					t.Fatalf("opener remained offscreen, child=%t", tt.HasText("Job"))
				}
				if !tt.HasText("Job") {
					tt.Key(0, key)
				}
				if !tt.Focused("Job") {
					t.Fatal("cannot reopen child")
				}
				return
			}
			if branch {
				tt.Key(0, ui.KeyRight)
				if mode == "deep" {
					tt.Key(0, ui.KeyRight)
				}
				if !tt.Focused("Job") {
					t.Fatal("missing child")
				}
			}
			switch mode {
			case "repeat":
				tt.KeyPress(0, ui.KeyEscape)
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyRelease(0, ui.KeyEscape)
				if !open.Peek() {
					t.Fatal("repeat dismissed parent")
				}
				return
			case "browse", "replace":
				b := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
				tt.Scroll(ui.Point{X: b.X + 2, Y: b.Center().Y}, 0, 600)
				tt.Frame()
			case "hover":
				tt.MoveTo(menuAccess(t, tt, ui.RoleMenuItem, "Cmd2").Bounds.Center())
			case "dismiss":
				open.Set(false)
			}
			idx := 1
			if mode == "hover" {
				idx = 2
			}
			if mode == "replace" {
				items = append(items[:1], items[2:]...)
			} else {
				items[idx], items[39] = items[39], items[idx]
			}
			data.Set([]menu.MenuGroup{{Items: items}})
			tt.Frame()
			switch mode {
			case "move":
				if row().Offscreen || !row().Focused {
					t.Fatal("lost visible focus")
				}
			case "replace":
				tt.Frame()
				if !menuAccess(t, tt, ui.RoleMenuItem, "Cmd0").Offscreen {
					t.Fatal("deletion interrupted browsing")
				}
				tt.Key(0, ui.KeyEnter)
				if chosen != "" {
					t.Fatalf("committed hidden replacement %q", chosen)
				}
			case "branch", "deep":
				tt.Frame()
				if !row().Offscreen {
					t.Fatal("focus restoration pulled opener into view")
				}
				if tt.HasText("Job") || tt.HasText("Sub") || !menuAccess(t, tt, ui.RoleMenu, "Actions").Focused {
					t.Fatal("branch still active or parent not focused")
				}
				tt.Key(0, ui.KeyEnter)
				if chosen != "" || tt.HasText("Job") {
					t.Fatalf("orphaned submenu committed %q", chosen)
				}
			case "hover":
				if !menuAccess(t, tt, ui.RoleMenuItem, "Cmd2").Offscreen {
					t.Fatal("followed hover")
				}
			case "browse":
				if !row().Offscreen || !menuAccess(t, tt, ui.RoleMenuItem, "Cmd0").Offscreen {
					t.Fatal("interrupted browsing")
				}
			case "dismiss":
				if open.Peek() {
					t.Fatal("reopened")
				}
			}
		})
	}
}

func TestMenuEscapeReturnsToHostAfterRelease(t *testing.T) {
	open := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Row().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape {
				calls++
				return true
			}
			return false
		}).Children(func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "b", Label: "Zero"}, {ID: "a", Label: "One"}}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}})
		})
	}, testkit.WithSize(720, 540), testkit.WithReduceMotion(true)).Tester
	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	if !menuAccess(t, tt, ui.RoleMenuItem, "One").Focused {
		t.Fatal("menu item not focused")
	}
	tt.KeyPress(0, ui.KeyEscape)
	if open.Peek() || calls != 0 {
		t.Fatal("first press did not close just the menu")
	}
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	if calls != 0 {
		t.Fatal("repeat reached host")
	}
	tt.Key(0, ui.KeyEscape)
	if calls != 1 {
		t.Fatal("new press did not reach host")
	}
}
