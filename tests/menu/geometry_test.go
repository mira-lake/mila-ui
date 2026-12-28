package menu_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShortMenuFitsContentAndKeepsGapAfterFlip(t *testing.T) {
	for _, bottom := range []bool{false, true} {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			attrs := []s.Attr{s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Align(s.Start)}
			if bottom {
				attrs = append(attrs, s.Justify(s.End))
			}
			ui.Column().Style(attrs...).Children(func() {
				m := button.MenuButton(open, "Actions", button.Options{})
				m.Popup(func(panel ui.Element) {
					menu.StyleMenuPanel(panel).Label("Short")
					menu.StyleMenuItem(m.Item()).Label("Open").Children(func() { ui.Text("Open") })
				})
			})
		}, testkit.WithSize(600, 300))
		tt := h.Tester
		menuClick(t, tt, "Actions")
		for frame := 0; frame < 4; frame++ {
			tt.Frame()
			trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
			panel := menuAccess(t, tt, ui.RoleMenu, "Short").Bounds
			gap := panel.Y - trigger.Y - trigger.H
			if bottom {
				gap = trigger.Y - panel.Y - panel.H
			}
			if panel.W < 120 || panel.W > 200 || math.Abs(float64(gap-4)) > .1 {
				t.Fatalf("short panel or flipped gap drifted: trigger=%v panel=%v gap=%g", trigger, panel, gap)
			}
		}
	}
}

func TestDropdownMenuKeepsExplicitAndRichWidths(t *testing.T) {
	for _, variant := range []string{"short", "rich", "explicit"} {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			groups := []menu.MenuGroup{{ID: "actions", Items: []menu.Entry{{ID: "open", Label: "Open"}}}}
			o := menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}}
			if variant == "rich" {
				groups[0].Items[0].Description = "A longer explanation of this action"
			} else if variant == "explicit" {
				o.Width = 240
			}
			ui.Column().Style(s.Padding(20)).Children(func() { menu.DropdownMenu(open, groups, o) })
		}, testkit.WithSize(600, 300))
		tt := h.Tester
		menuClick(t, tt, "Actions")
		width := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds.W
		if (variant == "short" && (width < 120 || width > 200)) || (variant == "rich" && width != 280) || (variant == "explicit" && width != 240) {
			t.Fatalf("%s panel width = %g", variant, width)
		}
	}
}

func TestDropdownMenuNaNDimensionsUseDefaults(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			menu.DropdownMenu(open, []menu.MenuGroup{{ID: "root", Items: []menu.Entry{{ID: "copy", Label: "Copy"}}}},
				menu.Options{Label: prop.Str("Actions"), Placement: menu.After, Width: float32(math.NaN()), MaxHeight: float32(math.NaN()), OnAction: func(string) {}})
		})
	}, testkit.WithSize(640, 340))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	trigger := menuAccess(t, tt, ui.RoleMenuButton, "Actions").Bounds
	popup := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	if !(popup.W == 280 && popup.X >= trigger.X+trigger.W+3.9 && popup.X+popup.W <= 628.1 && popup.H > 0 && popup.H <= 316) {
		t.Fatalf("invalid dimensions broke side attachment: trigger=%+v panel=%+v", trigger, popup)
	}
}

func TestMenuSubmenuLayoutChanges(t *testing.T) {
	for _, mode := range []string{"rtl", "height", "search"} {
		t.Run(mode, func(t *testing.T) {
			sub := menu.Entry{ID: "sub", Label: "Sub", Children: menuChoices()}
			var height float32
			if mode == "height" {
				height = float32(math.Inf(1))
			}
			if mode == "search" {
				sub.SearchPlaceholder = "Find"
				sub.Children = []menu.MenuGroup{{Items: []menu.Entry{{ID: "nested", Label: "Nested", Children: menuChoices()}}}}
				sub.Children[0].Items[0].Children[0].Items[2].Prefix = "/rename-command-with-a-long-name"
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
					menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{sub}}}, menu.Options{Width: 200, MaxHeight: height, Label: prop.Str("Actions"), OnAction: func(string) {}})
				})
			}, testkit.WithSize(1280, 620), testkit.WithReduceMotion(true))
			tt := h.Tester
			h.MustClick("Actions")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Frame()
			switch mode {
			case "height":
				if r := menuAccess(t, tt, ui.RoleMenu, "Sub").Bounds; r.H < 40 {
					t.Fatal(r)
				}
			case "rtl":
				tt.SetDirection(ui.RightToLeft)
				h.SettleFrames(4)
				p, r := menuAccess(t, tt, ui.RoleMenu, "Sub").Bounds, menuAccess(t, tt, ui.RoleMenuItem, "Sub").Bounds
				if p.X+p.W > r.X {
					t.Fatalf("not on left %v %v", p, r)
				}
			case "search":
				tt.Type("rename")
				prefix, label := h.MustFind("/rename-command-with-a-long-name"), menuAccess(t, tt, ui.RoleMenuItem, "Rename").Bounds
				if prefix.W < 100 || label.W < 320 {
					t.Fatalf("overlap %v %v", prefix, label)
				}
			}
		})
	}
}

func TestActionContextPlacementAfterResize(t *testing.T) {
	var target ui.Element
	st := menu.NewActionMenuState()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			target = ui.Box().Style(s.Width(180), s.Height(40))
			menu.ActionMenu(st, menu.ActionMenuOptions{ObjectID: prop.Str("obj"), ContextOnly: true, TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem { return placementActions(10) }}, target)
		})
	}, testkit.WithSize(1200, 500), testkit.WithReduceMotion(true))
	tt := h.Tester
	at := target.Bounds().Center()
	tt.RightClickAt(at)
	tt.Frame()
	tt.SetDirection(ui.RightToLeft)
	h.SettleFrames(4)
	if r := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds; r.X+r.W > at.X+1 {
		t.Errorf("side stayed on right %v", r)
	}
	tt.Resize(1200, 1400)
	h.SettleFrames(4)
	if r := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds; r.Y < at.Y-1 {
		t.Fatalf("popup stayed beside pointer %v at %v", r, at)
	}
}

func TestMenuShortcutReplacement(t *testing.T) {
	key := ui.NewSignal(ui.KeyF2)
	h := testkit.New(t, func() {
		menu.DropdownMenu(ui.NewSignal(true), func() []menu.MenuGroup {
			return []menu.MenuGroup{{Items: []menu.Entry{{ID: "open", Label: "Open", Shortcut: &menu.MenuShortcut{Key: key.Get()}}}}}
		}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}})
	})
	tt := h.Tester
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	for _, next := range []ui.Key{ui.KeyF3, ui.KeyUnknown} {
		key.Set(next)
		tt.Frame()
		tt.Frame()
		a := menuAccess(t, tt, ui.RoleMenuItem, "Open")
		want := "F3"
		if next == ui.KeyUnknown {
			want = ""
		}
		if a.KeyShortcuts != want || !a.Focused {
			t.Fatalf("shortcuts %q focused %v", a.KeyShortcuts, a.Focused)
		}
	}
}

func TestMenuSecondaryColumnsFit(t *testing.T) {
	h := testkit.New(t, func() {
		const long = "this is a very long string in a narrow menu"
		menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{{Items: []menu.Entry{{ID: "item", Label: "Main", Prefix: "/" + long, Value: long, Shortcut: &menu.MenuShortcut{Hint: "Ctrl+" + long}}}}}, menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}})
	}, testkit.WithSize(310, 300))
	r := h.MustFind("Main")
	for _, name := range []string{"/this is a very long string in a narrow menu", "Ctrl+this is a very long string in a narrow menu"} {
		if v := h.MustFind(name); v.W > r.W/2 || v.X+v.W > r.X+r.W {
			t.Errorf("secondary text %v exceeds row %v", v, r)
		}
	}
}

func TestActionMenuCommandColumnAfterResize(t *testing.T) {
	const command = "project sync --full"
	items := []menu.ActionItem{
		{
			ID: "sync", Label: "Synchronize project", Command: command,
			Icon: icons.Pencil(), TrailingIcon: icons.AppWindow(),
			ConfirmLabel: "Confirm synchronization", OnInvoke: func(string) {},
		},
		{ID: "more", Label: "More", Children: []menu.ActionItem{{ID: "run", Label: "Run", OnInvoke: func(string) {}}}},
	}
	var state menu.ActionMenuState
	h := testkit.New(t, func() {
		menu.ActionMenu(&state, menu.ActionMenuOptions{
			ObjectID: prop.Str("project"), TriggerLabel: prop.Str("Actions"),
			Actions: func() []menu.ActionItem { return items },
		}, ui.Element{})
	}, testkit.WithSize(900, 400), testkit.WithReduceMotion(true))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	full := h.MustFind(command)
	wide := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
	for _, width := range []float32{360, 220, 900} {
		tt.Resize(width, 400)
		tt.Frame()
		tt.Frame()
		panel := menuAccess(t, tt, ui.RoleMenu, "Actions").Bounds
		cmd := h.MustFind(command)
		if width < 900 && panel.W >= wide.W {
			t.Errorf("width %g: panel did not adapt: got %+v, wide %+v", width, panel, wide)
		}
		if width == 220 {
			if cmd.W >= full.W || cmd.X+cmd.W >= panel.X+panel.W {
				t.Errorf("command must yield space in a constrained panel: %+v in %+v", cmd, panel)
			}
		} else if cmd.W != full.W {
			t.Errorf("width %g: compressed command %+v, want width %g in panel %+v", width, cmd, full.W, panel)
		}
	}
}

func TestMenuShortcutFitsNaturalWidth(t *testing.T) {
	for _, tc := range []struct {
		name  string
		entry menu.Entry
	}{
		{"switch", menu.Entry{
			ID: "tree", Label: "Show file tree", Icon: icons.FolderTree(),
			Control: menu.ControlSwitch, Checked: ui.NewSignal(true),
			Shortcut: &menu.MenuShortcut{Hint: "Ctrl+Shift+Y"},
		}},
		{"shortcut only", menu.Entry{
			ID: "workspace", Label: "Toggle workspace file tree",
			Shortcut: &menu.MenuShortcut{Hint: "Ctrl+Shift+K, Ctrl+Shift+Y"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hint := tc.entry.Shortcut.Hint
			var width float32
			h := testkit.New(t, func() {
				typ := theme.TokensOf().Peek().Typography
				width = ui.Current().ShapeText(hint, s.Of(s.Font(typ.UIFont), s.FontSize(typ.Caption)), 0).Width
				menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{{Items: []menu.Entry{tc.entry}}},
					menu.Options{Label: prop.Str("Actions"), OnAction: func(string) {}})
			}, testkit.WithSize(640, 360))
			got := h.MustFind(hint)
			panel := menuAccess(t, h.Tester, ui.RoleMenu, "Actions").Bounds
			if got.W+0.5 < width || got.X < panel.X || got.X+got.W > panel.X+panel.W {
				t.Fatalf("shortcut %q bounds %v, need width %g inside %v", hint, got, width, panel)
			}
		})
	}
}

func TestSearchSubmenuSharesPromotedPrefixWidth(t *testing.T) {
	width := func(swap bool) float32 {
		leaves := []menu.Entry{{ID: "a", Label: "Match", Prefix: "/long-command-prefix"}, {ID: "b", Label: "Match the longest command label", Prefix: "/s"}}
		if swap {
			leaves[0].Prefix, leaves[1].Prefix = leaves[1].Prefix, leaves[0].Prefix
		}
		sub := menu.Entry{ID: "sub", Label: "Sub", SearchPlaceholder: "Find", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "group", Label: "Category", Children: []menu.MenuGroup{{Items: leaves}}}}}}}
		h := testkit.New(t, func() {
			menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{sub}}}, menu.Options{Width: 200, Label: prop.Str("Actions"), OnAction: func(string) {}})
		}, testkit.WithSize(1280, 620), testkit.WithReduceMotion(true))
		h.MustClick("Actions")
		tt := h.Tester
		tt.Key(0, ui.KeyHome)
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		tt.Type("match")
		return menuAccess(t, tt, ui.RoleMenu, "Sub").Bounds.W
	}
	if split, combined := width(false), width(true); split != combined {
		t.Fatalf("split columns need the same panel width: got %g, want %g", split, combined)
	}
}

func TestMenuSideChangePreservesSearch(t *testing.T) {
	children := []menu.MenuGroup{{Items: []menu.Entry{
		{ID: "a", Label: "Apple"}, {ID: "p", Label: "Pear"},
	}}}
	groups := []menu.MenuGroup{{Items: []menu.Entry{{
		ID: "more", Label: "More", SearchPlaceholder: "Find", Children: children,
	}}}}
	for _, placement := range []menu.Placement{menu.Before, menu.After} {
		for _, alignment := range []s.Alignment{s.Center, s.Start} {
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(alignment), s.Padding(16)).Children(func() {
					menu.DropdownMenu(ui.NewSignal(false), groups, menu.Options{
						Label: prop.Str("Options"), Width: 220, Placement: placement, OnAction: func(string) {},
					})
				})
			}, testkit.WithSize(1400, 420), testkit.WithReduceMotion(true))
			tt := h.Tester
			menuClick(t, tt, "Options")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Type("App")
			if !tt.Focused("Find") || tt.HasText("Pear") {
				t.Fatal("search not active")
			}
			for _, direction := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
				tt.SetDirection(direction)
				h.SettleFrames(5)
				if !tt.Focused("Find") || !tt.HasText("Apple") || tt.HasText("Pear") {
					t.Fatalf("search lost at alignment %v placement %v", alignment, placement)
				}
				anchor := menuAccess(t, tt, ui.RoleMenuButton, "Options").Bounds
				root := menuAccess(t, tt, ui.RoleMenu, "Options").Bounds
				right := (placement == menu.After) == (direction == ui.LeftToRight)
				if alignment == s.Start {
					right = anchor.X < 700
				}
				if right && root.X < anchor.X+anchor.W || !right && root.X+root.W > anchor.X {
					t.Errorf("wrong side: anchor=%v root=%v placement=%v direction=%v", anchor, root, placement, direction)
				}
				field, ok := tt.Find("Find")
				sub := menuAccess(t, tt, ui.RoleMenu, "More").Bounds
				if !ok || !sub.Contains(field.Center()) {
					t.Fatalf("search %v outside submenu %v", field, sub)
				}
			}
		}
	}
}

func TestMenuIdentityBusyBlocksArrowOpening(t *testing.T) {
	for _, k := range []ui.Key{ui.KeyDown, ui.KeyUp} {
		busy := false
		reads := 0
		tt := testkit.New(t, func() {
			menu.DropdownMenu(ui.NewSignal(false), func() []menu.MenuGroup { reads++; return menuChoices() }, menu.Options{
				Label: prop.Str("Account"), TriggerIdentity: func() *menu.MenuIdentity { return &menu.MenuIdentity{Name: "Sam"} },
				Trigger: button.Options{Style: button.Style{Busy: func() bool { return busy }}},
			})
		}).Tester
		if err := tt.Focus("Account"); err != nil {
			t.Fatal(err)
		}
		before := reads
		busy = true
		tt.Key(0, k)
		if reads != before || !tt.Focused("Account") {
			t.Errorf("busy arrow mounted menu or lost focus, reads=%d", reads-before)
		}
	}
}

func TestActionMenuScopedReasonPlacement(t *testing.T) {
	list := placementActions(3)
	for i := range list {
		list[i].Reason = "Switch to a different project before removing this workspace and its saved configuration files."
	}
	scoped := ui.NewSignal(theme.Theme(false))
	tt := testkit.New(t, func() {
		ui.Themed(scoped).Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			menu.ActionMenu(menu.NewActionMenuState(), menu.ActionMenuOptions{TriggerLabel: prop.Str("Actions"), Actions: func() []menu.ActionItem { return list }}, ui.Element{})
		})
	}, testkit.WithSize(1000, 680), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	menuClick(t, tt, "Actions")
	checkActionPlacement(t, tt, ui.SideBottom)
	large := theme.Theme(false)
	large.FontSize = 22
	scoped.Set(large)
	for range 4 {
		tt.Frame()
	}
	checkActionPlacement(t, tt, ui.SideRight)
}

func TestMenuFirstFrameAfterClosedDirectionChange(t *testing.T) {
	for _, placement := range []menu.Placement{menu.Before, menu.After} {
		open := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
				menu.DropdownMenu(open, menuChoices(), menu.Options{
					Label: prop.Str("Options"), Width: 220, Placement: placement, OnAction: func(string) {},
				})
			})
		}, testkit.WithSize(1200, 480), testkit.WithReduceMotion(true)).Tester
		tt.SetDirection(ui.RightToLeft)
		open.Set(true)
		tt.Frame()
		anchor := menuAccess(t, tt, ui.RoleMenuButton, "Options").Bounds
		first := menuAccess(t, tt, ui.RoleMenu, "Options").Bounds
		tt.Frame()
		next := menuAccess(t, tt, ui.RoleMenu, "Options").Bounds
		if math.Abs(float64(first.X-next.X)) > 1 || placement == menu.After && first.X+first.W > anchor.X || placement == menu.Before && first.X < anchor.X+anchor.W {
			t.Errorf("placement %v, anchor %v, first %v, next %v", placement, anchor, first, next)
		}
	}
}
