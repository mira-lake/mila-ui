package menu_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestControlMenuSwitchCheckboxVisibilityGroupActionAndOneShot(t *testing.T) {
	open := ui.NewSignal(false)
	compact := ui.NewSignal(false)
	showSub := ui.NewSignal(true)
	hideHibernated := ui.NewSignal(false)
	filterAgent := ui.NewSignal(true)
	filterAsk := ui.NewSignal(true)
	visStatus := ui.NewSignal(true)
	visAgent := ui.NewSignal(false)
	sortBy := ui.NewSignal("created")
	sortCreated := ui.NewMemo(func() bool { return sortBy.Get() == "created" })
	sortUpdated := ui.NewMemo(func() bool { return sortBy.Get() == "updated" })
	resetCount := 0
	showAllCount := 0
	actions := []string{}

	readGroups := func() []menu.MenuGroup {
		return []menu.MenuGroup{
			{
				ID:          "props",
				Label:       "Properties",
				ActionLabel: "Reset",
				OnAction: func() {
					resetCount++
					compact.Set(false)
					showSub.Set(true)
					hideHibernated.Set(false)
					sortBy.Set("created")
				},
				Items: []menu.Entry{
					{
						ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: "Created", Active: sortBy.Get() != "updated",
						Children: []menu.MenuGroup{{
							ID: "sort-opts",
							Items: []menu.Entry{
								{ID: "sort-updated", Label: "Last updated", Icon: icons.Clock(), Selected: sortUpdated, KeepOpen: true},
								{ID: "sort-created", Label: "Recently created", Icon: icons.Clock(), Selected: sortCreated, KeepOpen: true},
							},
						}},
					},
					{
						ID: "filter", Label: "Filter", Icon: icons.ListFilter(), SearchPlaceholder: "Search filters...",
						Children: []menu.MenuGroup{{
							ID:    "filter-fields",
							Label: "Filters",
							Items: []menu.Entry{
								{
									ID: "filter-type", Label: "Session type", Icon: icons.MessageSquare(),
									Children: []menu.MenuGroup{{
										ID:    "type-opts",
										Label: "Session type",
										Items: []menu.Entry{
											{ID: "type-agent", Label: "Agent", Checked: filterAgent, Control: menu.ControlCheckbox},
											{ID: "type-ask", Label: "Ask", Checked: filterAsk, Control: menu.ControlCheckbox},
										},
									}},
								},
								{ID: "filter-status", Label: "Status", Icon: icons.CircleDot(), Children: []menu.MenuGroup{{
									ID:    "status-opts",
									Items: []menu.Entry{{ID: "st-run", Label: "Running", Checked: filterAgent, Control: menu.ControlCheckbox}},
								}}},
							},
						}},
					},
					{
						ID: "visibility", Label: "Display properties", Icon: icons.Eye(), Value: "1", Active: !visAgent.Get(),
						Children: []menu.MenuGroup{{
							ID:          "vis-group",
							Label:       "Properties",
							ActionLabel: "Show all",
							OnAction: func() {
								showAllCount++
								visStatus.Set(true)
								visAgent.Set(true)
							},
							Items: []menu.Entry{
								{ID: "vis-status", Label: "Status", Icon: icons.CircleDot(), Checked: visStatus, Control: menu.ControlVisibility},
								{ID: "vis-agent", Label: "Agent", Icon: icons.Network(), Checked: visAgent, Control: menu.ControlVisibility},
							},
						}},
					},
					{ID: "compact", Label: "Compact view", Icon: icons.Minimize2(), Checked: compact, Control: menu.ControlSwitch},
					{ID: "sub", Label: "Show subtasks", Icon: icons.GitBranch(), Checked: showSub, Control: menu.ControlSwitch},
					{ID: "hide-hib", Label: "Hide hibernated", Icon: icons.Moon(), Checked: hideHibernated, Control: menu.ControlSwitch},
				},
			},
			{
				ID:    "ops",
				Label: "Actions",
				Items: []menu.Entry{
					{ID: "new-folder", Label: "New folder", Icon: icons.FolderPlus()},
				},
			},
		}
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			menu.DropdownMenu(open, readGroups, menu.Options{
				Label: prop.Str("View options"), Width: 264, MaxHeight: 480,
				OnAction: func(id string) {
					actions = append(actions, id)
					switch id {
					case "sort-updated":
						sortBy.Set("updated")
					case "sort-created":
						sortBy.Set("created")
					}
				},
			})
		})
	}, testkit.WithSize(900, 620), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")

	// Open menu and toggle inline switches without closing the menu.
	menuClick(t, tt, "View options")
	if !open.Peek() {
		t.Fatal("menu did not open")
	}
	menuClick(t, tt, "Compact view")
	menuClick(t, tt, "Hide hibernated")
	if !open.Peek() || !compact.Peek() || !hideHibernated.Peek() {
		t.Fatalf("inline switches did not toggle while keeping menu open: open=%v compact=%v hideHib=%v", open.Peek(), compact.Peek(), hideHibernated.Peek())
	}

	// Accessible descriptions expose Entry.Value for assistive technology.
	sortInfo := menuAccess(t, tt, ui.RoleMenuItem, "Sort")
	if sortInfo.Description != "Created" {
		t.Fatalf("Sort accessible description = %q, want %q", sortInfo.Description, "Created")
	}

	// Group header Reset action fires and keeps menu open (registered as native menuitem).
	resetInfo := menuAccess(t, tt, ui.RoleMenuItem, "Reset")
	tt.ClickAt(ui.Point{X: resetInfo.Bounds.X + resetInfo.Bounds.W/2, Y: resetInfo.Bounds.Y + resetInfo.Bounds.H/2})
	tt.Frame()
	if !open.Peek() || resetCount != 1 || compact.Peek() || hideHibernated.Peek() {
		t.Fatalf("group header Reset failed or closed menu: open=%v count=%d compact=%v", open.Peek(), resetCount, compact.Peek())
	}

	// Visibility submenu: hover/open Display properties, toggle eye row without closing, then click Show all.
	visRow := menuAccess(t, tt, ui.RoleMenuItem, "Display properties")
	tt.MoveTo(ui.Point{X: visRow.Bounds.X + visRow.Bounds.W/2, Y: visRow.Bounds.Y + visRow.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	menuClick(t, tt, "Status")
	if !open.Peek() || visStatus.Peek() {
		t.Fatalf("visibility eye row did not toggle while keeping menu open: open=%v visStatus=%v", open.Peek(), visStatus.Peek())
	}
	showAllInfo := menuAccess(t, tt, ui.RoleMenuItem, "Show all")
	tt.ClickAt(ui.Point{X: showAllInfo.Bounds.X + showAllInfo.Bounds.W/2, Y: showAllInfo.Bounds.Y + showAllInfo.Bounds.H/2})
	tt.Frame()
	if !open.Peek() || showAllCount != 1 || !visStatus.Peek() || !visAgent.Peek() {
		t.Fatalf("Show all header action failed: open=%v count=%d status=%v agent=%v", open.Peek(), showAllCount, visStatus.Peek(), visAgent.Peek())
	}

	// 3-level Filter submenu with live search and multi-select checkboxes.
	filterRow := menuAccess(t, tt, ui.RoleMenuItem, "Filter")
	tt.MoveTo(ui.Point{X: filterRow.Bounds.X + filterRow.Bounds.W/2, Y: filterRow.Bounds.Y + filterRow.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Session type") || !tt.HasText("Status") {
		t.Fatal("Filter submenu did not open with searchable items")
	}
	// Hover Session type -> 3rd-level checkbox submenu.
	typeRow := menuAccess(t, tt, ui.RoleMenuItem, "Session type")
	tt.MoveTo(ui.Point{X: typeRow.Bounds.X + typeRow.Bounds.W/2, Y: typeRow.Bounds.Y + typeRow.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	menuClick(t, tt, "Ask")
	if !open.Peek() || filterAsk.Peek() || !filterAgent.Peek() {
		t.Fatalf("3rd-level checkbox did not toggle independently while keeping menu open: open=%v ask=%v agent=%v", open.Peek(), filterAsk.Peek(), filterAgent.Peek())
	}

	// One-shot action closes the menu immediately.
	menuClick(t, tt, "New folder")
	if open.Peek() {
		t.Fatal("one-shot action did not close the control menu")
	}
	if len(actions) == 0 || actions[len(actions)-1] != "new-folder" {
		t.Fatalf("one-shot action not recorded: %v", actions)
	}
}

func TestControlMenuActiveAndVisibilityAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			render := func(active bool) []byte {
				open := ui.NewSignal(true)
				swOn, swOff := ui.NewSignal(true), ui.NewSignal(false)
				visOn, visOff := ui.NewSignal(true), ui.NewSignal(false)
				cbOn, cbOff := ui.NewSignal(true), ui.NewSignal(false)
				groups := []menu.MenuGroup{{
					ID: "g", Label: "Properties", ActionLabel: "Reset", OnAction: func() {},
					Items: []menu.Entry{
						{ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: "Created", Active: active},
						{ID: "sw-on", Label: "Switch on", Icon: icons.GitBranch(), Checked: swOn, Control: menu.ControlSwitch},
						{ID: "sw-off", Label: "Switch off", Icon: icons.Moon(), Checked: swOff, Control: menu.ControlSwitch},
						{ID: "vis-on", Label: "Visible prop", Icon: icons.Eye(), Checked: visOn, Control: menu.ControlVisibility},
						{ID: "vis-off", Label: "Hidden prop", Icon: icons.Eye(), Checked: visOff, Control: menu.ControlVisibility},
						{ID: "cb-on", Label: "Checked", Checked: cbOn, Control: menu.ControlCheckbox},
						{ID: "cb-off", Label: "Unchecked", Checked: cbOff, Control: menu.ControlCheckbox},
					},
				}}
				h := testkit.New(t, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						menu.DropdownMenu(open, groups, menu.Options{Label: prop.Str("Options"), Width: 264, OnAction: func(string) {}})
					})
				}, testkit.WithSize(360, 420), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.SetLocale("en")
				return append([]byte(nil), tt.Image().Pix...)
			}
			resting := render(false)
			active := render(true)
			if bytes.Equal(resting, active) {
				t.Fatalf("%s: Active=true entry rendered identically to resting entry", mode)
			}
		})
	}
}

func TestControlMenuKeyboardOnlySearchHeaderActionAndSiblingIsolation(t *testing.T) {
	open := ui.NewSignal(false)
	resetCount := 0
	filterAgent := ui.NewSignal(true)
	filterAsk := ui.NewSignal(true)
	otherFlag := ui.NewSignal(true)

	groups := []menu.MenuGroup{{
		ID:          "props",
		Label:       "Properties",
		ActionLabel: "Reset",
		OnAction:    func() { resetCount++ },
		Items: []menu.Entry{
			{
				ID: "filter-a", Label: "Filter A", Icon: icons.ListFilter(), SearchPlaceholder: "Search A...",
				Children: []menu.MenuGroup{{
					ID: "fa-fields", Label: "Filters",
					Items: []menu.Entry{
						{
							ID: "fa-type", Label: "Session type", Icon: icons.MessageSquare(),
							Children: []menu.MenuGroup{{
								ID: "fa-type-opts",
								Items: []menu.Entry{
									{ID: "fa-agent", Label: "Agent", Checked: filterAgent, Control: menu.ControlCheckbox},
									{ID: "fa-ask", Label: "Ask", Checked: filterAsk, Control: menu.ControlCheckbox},
								},
							}},
						},
						{
							ID: "fa-status", Label: "Status", Icon: icons.CircleDot(),
							Children: []menu.MenuGroup{{
								ID:    "fa-status-opts",
								Items: []menu.Entry{{ID: "fa-run", Label: "Running", Checked: otherFlag, Control: menu.ControlCheckbox}},
							}},
						},
					},
				}},
			},
			{
				ID: "filter-b", Label: "Filter B", Icon: icons.ListFilter(), SearchPlaceholder: "Search B...",
				Children: []menu.MenuGroup{{
					ID: "fb-fields",
					Items: []menu.Entry{
						{ID: "fb-only", Label: "Workspace scope", Checked: otherFlag, Control: menu.ControlCheckbox},
					},
				}},
			},
		},
	}}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			menu.DropdownMenu(open, groups, menu.Options{
				Label: prop.Str("View options"), Width: 264, MaxHeight: 420,
				OnAction: func(string) {},
			})
		})
	}, testkit.WithSize(900, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")

	// Open strictly via keyboard from the trigger.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open.Peek() {
		t.Fatal("Enter on focused menu trigger did not open menu")
	}

	// Keyboard opening highlights the first menu item (Reset header action); Enter invokes it while keeping menu open.
	tt.Key(0, ui.KeyEnter)
	if !open.Peek() || resetCount != 1 {
		t.Fatalf("keyboard activation of Reset header action failed: open=%v resetCount=%d", open.Peek(), resetCount)
	}

	// Move to Filter A, open submenu with Right, focus search via '/', type "Ask".
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySlash)
	tt.Type("Ask")
	if !tt.HasText("Session type") || tt.HasText("Status") {
		t.Fatal("keyboard search for 'Ask' did not narrow Filter A to Session type")
	}

	// ArrowDown returns focus to filtered results; Right opens Session type showing ONLY matched descendant "Ask".
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Ask") || tt.HasText("Agent") {
		t.Fatal("descendant submenu did not filter out unmatched sibling 'Agent' when searching 'Ask'")
	}

	// Keyboard submenu open already highlights the first item ("Ask"); Space toggles it without closing the menu.
	tt.Key(0, ui.KeySpace)
	if !open.Peek() || filterAsk.Peek() || !filterAgent.Peek() {
		t.Fatalf("keyboard toggle of filtered 3rd-level checkbox failed: open=%v ask=%v agent=%v", open.Peek(), filterAsk.Peek(), filterAgent.Peek())
	}

	// Direct sibling handoff from Filter A (which has query "Ask") to Filter B must NOT leak Filter A's query.
	tt.Key(0, ui.KeyLeft) // back to Filter A
	tt.Key(0, ui.KeyLeft) // back to root
	tt.Key(0, ui.KeyDown) // highlight Filter B
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Workspace scope") {
		t.Fatal("searchable sibling Filter B leaked Filter A's search query and hid its own items")
	}
}

func TestSubmenuSearchEscapeDuringComposition(t *testing.T) {
	for _, query := range []string{"", "Ap"} {
		t.Run("query="+query, func(t *testing.T) {
			open := ui.NewSignal(false)
			groups := []menu.MenuGroup{{Items: []menu.Entry{{
				ID: "fruit", Label: "Fruit", SearchPlaceholder: "Find fruit",
				Children: []menu.MenuGroup{{Items: []menu.Entry{
					{ID: "apple", Label: "Apple"}, {ID: "pear", Label: "Pear"},
				}}},
			}}}}
			h := testkit.New(t, func() {
				menu.DropdownMenu(open, groups, menu.Options{Label: prop.Str("Options")})
			}, testkit.WithSize(640, 480))
			tt := h.Tester

			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyRight)
			tt.Type(query)
			checkSearch := func() {
				t.Helper()
				editing, _ := tt.TextInputActive()
				if !open.Peek() || !editing || !tt.Focused("Find fruit") || !tt.HasText("Apple") || tt.HasText("Pear") != (query == "") {
					t.Fatalf("expected focused search with results for %q, editing=%t pear=%t", query, editing, tt.HasText("Pear"))
				}
			}
			checkSearch()
			tt.Compose("ni", 2)
			// KeyPress bypasses the Tester's platform composition filter.
			for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyTab, ui.KeyPageUp, ui.KeyPageDown} {
				tt.KeyPress(0, key)
				tt.KeyRelease(0, key)
				checkSearch()
				if _, marked := tt.TextInputState().Client.MarkedRange(); !marked {
					t.Fatalf("key %v interrupted preedit", key)
				}
			}
			tt.Key(0, ui.KeyEscape)
			tt.Compose("", 0)
			checkSearch()
			if query != "" {
				tt.Key(0, ui.KeyEscape)
				editing, _ := tt.TextInputActive()
				if !open.Peek() || !editing || !tt.HasText("Pear") {
					t.Fatal("ordinary Escape did not clear the search and retain input focus")
				}
			}
			tt.Key(0, ui.KeyEscape)
			submenu := menuAccess(t, tt, ui.RoleMenu, "Fruit")
			if editing, _ := tt.TextInputActive(); !open.Peek() || editing || !submenu.Focused || !tt.HasText("Apple") {
				t.Fatalf("empty search did not return focus to the open submenu: open=%v editing=%v focused=%v", open.Peek(), editing, submenu.Focused)
			}
			tt.Key(0, ui.KeySlash)
			if editing, _ := tt.TextInputActive(); !editing || !tt.Focused("Find fruit") {
				t.Fatal("pressing '/' from open submenu did not refocus search input")
			}
		})
	}
}

func TestControlMenuSearchAutoFocusDrillDownAndHiddenVisibilityColor(t *testing.T) {
	open := ui.NewSignal(false)
	wsMila, wsCore := ui.NewSignal(true), ui.NewSignal(true)
	visShown, visHidden := ui.NewSignal(true), ui.NewSignal(false)
	var actions []string

	groups := []menu.MenuGroup{{
		ID: "props", Label: "Properties",
		Items: []menu.Entry{
			{
				ID: "filter", Label: "Filter", Icon: icons.ListFilter(), SearchPlaceholder: "Search filters...",
				Children: []menu.MenuGroup{{
					ID: "facets", Label: "Filter",
					Items: []menu.Entry{
						{
							ID: "facet-ws", Label: "Workspace", Icon: icons.Folder(),
							Children: []menu.MenuGroup{{
								ID: "ws-opts",
								Items: []menu.Entry{
									{ID: "ws-mila", Label: "mila-ui", Checked: wsMila, Control: menu.ControlCheckbox},
									{ID: "ws-core", Label: "core-sdk", Checked: wsCore, Control: menu.ControlCheckbox},
								},
							}},
						},
					},
				}},
			},
			{
				ID: "visibility", Label: "Display properties", Icon: icons.Eye(),
				Children: []menu.MenuGroup{{
					ID: "vis-opts",
					Items: []menu.Entry{
						{ID: "vis-shown", Label: "Status", Icon: icons.CircleDot(), Checked: visShown, Control: menu.ControlVisibility},
						{ID: "vis-hidden", Label: "Kind tag", Icon: icons.Network(), Checked: visHidden, Control: menu.ControlVisibility},
					},
				}},
			},
		},
	}}

	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			menu.DropdownMenu(open, groups, menu.Options{
				Label: prop.Str("View options"), Width: 264, MaxHeight: 420,
				OnAction: func(id string) { actions = append(actions, id) },
			})
		})
	}, testkit.WithSize(900, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")

	// 1. Opening Filter submenu by hover immediately focuses search input; pointer jiggle on Filter keeps focus.
	menuClick(t, tt, "View options")
	filterRow := menuAccess(t, tt, ui.RoleMenuItem, "Filter")
	tt.MoveTo(ui.Point{X: filterRow.Bounds.X + filterRow.Bounds.W/2, Y: filterRow.Bounds.Y + filterRow.Bounds.H/2})
	tt.Advance(200 * time.Millisecond)
	if editing, _ := tt.TextInputActive(); !editing || !tt.Focused("Search filters...") {
		t.Fatalf("opening searchable submenu did not auto-focus search input: editing=%v", editing)
	}
	// Slight pointer jiggle while still over Filter must not steal focus back to parent menu.
	tt.MoveTo(ui.Point{X: filterRow.Bounds.X + filterRow.Bounds.W/2 + 2, Y: filterRow.Bounds.Y + filterRow.Bounds.H/2})
	tt.Frame()
	if !tt.Focused("Search filters...") {
		t.Fatal("pointer jiggle over opener stole focus from submenu search input back to parent")
	}

	// 2. Typing "core" drills down into Workspace children, surfacing core-sdk with its owning category tag.
	tt.Type("core")
	if !tt.HasText("core-sdk") || !tt.HasText("Workspace") || tt.HasText("mila-ui") {
		t.Fatalf("drill-down search for 'core' did not surface core-sdk + Workspace tag: texts=%v", tt.Texts())
	}

	// 3. ArrowDown + Space operates on the submenu's matched core-sdk without controlling the parent menu.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if !open.Peek() || wsCore.Peek() || !wsMila.Peek() {
		t.Fatalf("ArrowDown+Space on drilled-down match failed or leaked to parent: open=%v wsCore=%v wsMila=%v", open.Peek(), wsCore.Peek(), wsMila.Peek())
	}
	if !tt.HasText("core-sdk") {
		t.Fatal("ArrowDown leaked to parent menu and closed Filter submenu")
	}

	// 4. Hidden visibility override items do NOT use blue accent Status.Info.Text ink across Light/Dark/OLED.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run("visibility-"+string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			openVis := ui.NewSignal(true)
			shown, hidden := ui.NewSignal(true), ui.NewSignal(false)
			visGroups := []menu.MenuGroup{{
				ID: "g",
				Items: []menu.Entry{
					{ID: "act", Label: "ActiveWWW", Active: true},
					{ID: "vis-on", Label: "VisibleWWW", Checked: shown, Control: menu.ControlVisibility},
					{ID: "vis-off", Label: "HiddenWWW", Checked: hidden, Control: menu.ControlVisibility},
				},
			}}
			vh := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					menu.DropdownMenu(openVis, visGroups, menu.Options{Label: prop.Str("Vis"), Width: 260, OnAction: func(string) {}})
				})
			}, testkit.WithSize(360, 260), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			vt := vh.Tester
			vt.Frame()
			img := vt.Image()
			infoInk := tok.Status.Info.Text
			hasInfoInk := func(label string) bool {
				box, ok := vt.Find(label)
				if !ok {
					t.Fatalf("missing %q", label)
				}
				for y := int(box.Y); y < int(box.Y+box.H); y++ {
					for x := int(box.X); x < int(box.X+box.W); x++ {
						px := img.RGBAAt(x, y)
						dr := int(px.R) - int(infoInk.R)
						dg := int(px.G) - int(infoInk.G)
						db := int(px.B) - int(infoInk.B)
						if dr*dr+dg*dg+db*db < 180 {
							return true
						}
					}
				}
				return false
			}
			if !hasInfoInk("ActiveWWW") {
				t.Fatalf("%s: Active item did not paint Status.Info.Text", mode)
			}
			if hasInfoInk("HiddenWWW") {
				t.Fatalf("%s: hidden visibility item mistakenly painted blue Status.Info.Text accent", mode)
			}
		})
	}
}

func TestControlMenuSearchDisabledAncestorsCategoryRetentionAndActiveHiddenVisibility(t *testing.T) {
	open := ui.NewSignal(true)
	wsCore := ui.NewSignal(true)
	usWest := ui.NewSignal(true)
	richFlag := ui.NewSignal(true)
	var actions []string

	groups := []menu.MenuGroup{{
		ID: "root",
		Items: []menu.Entry{{
			ID:                "filter",
			Label:             "Filter",
			SearchPlaceholder: "Search filters...",
			Children: []menu.MenuGroup{{
				ID: "facets",
				Items: []menu.Entry{
					{
						ID:       "ws",
						Label:    "Workspace",
						Disabled: true,
						Children: []menu.MenuGroup{{
							ID: "ws-opts",
							Items: []menu.Entry{
								{ID: "ws-core", Label: "core-sdk", Checked: wsCore, Control: menu.ControlCheckbox},
							},
						}},
					},
					{
						ID:       "cloud",
						Label:    "Cloud",
						Disabled: true,
						Children: []menu.MenuGroup{{
							ID: "cloud-regions",
							Items: []menu.Entry{{
								ID:    "region",
								Label: "Region",
								Children: []menu.MenuGroup{{
									ID: "region-opts",
									Items: []menu.Entry{
										{ID: "reg-west", Label: "us-west-2", Checked: usWest, Control: menu.ControlCheckbox},
									},
								}},
							}},
						}},
					},
					{
						ID:    "labels",
						Label: "Meta",
						Children: []menu.MenuGroup{{
							ID: "label-opts",
							Items: []menu.Entry{
								{
									ID:      "rich-leaf",
									Label:   "canary-build",
									Value:   "v2",
									Badge:   &badge.Item{Text: "Beta", Tone: badge.Neutral},
									Checked: richFlag,
									Control: menu.ControlCheckbox,
								},
							},
						}},
					},
				},
			}},
		}},
	}}

	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			menu.DropdownMenu(open, groups, menu.Options{
				Label: prop.Str("Controls"), Width: 260,
				OnAction: func(id string) { actions = append(actions, id) },
			})
		})
	}, testkit.WithSize(720, 480), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Frame()

	filterRow, ok := tt.AccessByRole(ui.RoleMenuItem, "Filter")
	if !ok {
		t.Fatal("missing Filter row")
	}
	tt.MoveTo(ui.Point{X: filterRow.Bounds.X + filterRow.Bounds.W/2, Y: filterRow.Bounds.Y + filterRow.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)

	// 1. Direct disabled parent category propagates Disabled=true to promoted leaf, keeping category tag.
	tt.Type("core")
	coreItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "core-sdk")
	if !ok || !coreItem.Disabled || !tt.HasText("Workspace") {
		t.Fatalf("promoted leaf under disabled Workspace must be disabled with category tag: ok=%v disabled=%v texts=%v", ok, coreItem.Disabled, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: coreItem.Bounds.X + coreItem.Bounds.W/2, Y: coreItem.Bounds.Y + coreItem.Bounds.H/2})
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	if !wsCore.Peek() || len(actions) != 0 {
		t.Fatalf("disabled parent leaf activated via search: wsCore=%v actions=%v", wsCore.Peek(), actions)
	}

	// 2. Two-level disabled grandparent propagates Disabled=true through enabled intermediate category.
	tt.Key(0, ui.KeySlash)
	tt.Key(0, ui.KeyEscape)
	tt.Type("us-west")
	westItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "us-west-2")
	if !ok || !westItem.Disabled || !tt.HasText("Region") {
		t.Fatalf("promoted leaf under 2-level disabled ancestor must be disabled with category tag: ok=%v disabled=%v texts=%v", ok, westItem.Disabled, tt.Texts())
	}
	tt.ClickAt(ui.Point{X: westItem.Bounds.X + westItem.Bounds.W/2, Y: westItem.Bounds.Y + westItem.Bounds.H/2})
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if !usWest.Peek() || len(actions) != 0 {
		t.Fatalf("2-level disabled ancestor leaf activated via search: usWest=%v actions=%v", usWest.Peek(), actions)
	}

	// 3. Leaf with both Badge and Value keeps its Badge, Value, and search category tag simultaneously.
	tt.Key(0, ui.KeySlash)
	tt.Key(0, ui.KeyEscape)
	tt.Type("canary")
	if !tt.HasText("canary-build") || !tt.HasText("Meta") || !tt.HasText("Beta") || !tt.HasText("v2") {
		t.Fatalf("promoted rich leaf lost category, badge, or value: texts=%v", tt.Texts())
	}

	// 4. Hidden visibility item with Active=true uses muted ink across Light/Dark/OLED,
	//    while Danger and Highlight preserve their explicit overrides.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run("active-hidden-"+string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			openVis := ui.NewSignal(true)
			hidden := ui.NewSignal(false)
			visGroups := []menu.MenuGroup{{
				ID: "g",
				Items: []menu.Entry{
					{ID: "act-on", Label: "ActiveBlueWWW", Active: true},
					{ID: "vis-off-act", Label: "ActiveHiddenWWW", Active: true, Checked: hidden, Control: menu.ControlVisibility},
					{ID: "vis-off-danger", Label: "DangerHiddenWWW", Danger: true, Checked: hidden, Control: menu.ControlVisibility},
				},
			}}
			vh := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					menu.DropdownMenu(openVis, visGroups, menu.Options{Label: prop.Str("Vis"), Width: 260, OnAction: func(string) {}})
				})
			}, testkit.WithSize(360, 260), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			vt := vh.Tester
			vt.Frame()
			img := vt.Image()
			hasColor := func(label string, target s.Color) bool {
				box, ok := vt.Find(label)
				if !ok {
					t.Fatalf("missing %q", label)
				}
				for y := int(box.Y); y < int(box.Y+box.H); y++ {
					for x := int(box.X); x < int(box.X+box.W); x++ {
						px := img.RGBAAt(x, y)
						dr := int(px.R) - int(target.R)
						dg := int(px.G) - int(target.G)
						db := int(px.B) - int(target.B)
						if dr*dr+dg*dg+db*db < 180 {
							return true
						}
					}
				}
				return false
			}
			if !hasColor("ActiveBlueWWW", tok.Status.Info.Text) {
				t.Fatalf("%s: ActiveBlueWWW missing Status.Info.Text", mode)
			}
			if hasColor("ActiveHiddenWWW", tok.Status.Info.Text) {
				t.Fatalf("%s: Active=true + Checked=false visibility row painted blue Status.Info.Text", mode)
			}
			if !hasColor("DangerHiddenWWW", tok.Action.DangerText) {
				t.Fatalf("%s: Danger=true hidden visibility row lost Action.DangerText", mode)
			}
		})
	}
}

func TestCheckedIconlessRowHasOneIconBadge(t *testing.T) {
	open := ui.NewSignal(false)
	checked := ui.NewSignal(true)
	h := testkit.New(t, func() {
		menu.DropdownMenu(open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "flag", Label: "Flag", Checked: checked, IconBadge: &badge.Item{Text: "New"}}}}}, menu.Options{Label: prop.Str("Actions")})
	}, testkit.WithSize(360, 240))
	tt := h.Tester
	menuClick(t, tt, "Actions")
	count := 0
	for _, v := range tt.Texts() {
		if v == "New" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("checked row rendered %d badges", count)
	}
}

func TestMenuTrailingControlBadgeStaysInline(t *testing.T) {
	for _, control := range []menu.MenuControl{menu.ControlSwitch, menu.ControlVisibility} {
		checked := ui.NewSignal(false)
		h := testkit.New(t, func() {
			menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{{Items: []menu.Entry{{ID: "flag", Label: "Flag", Checked: checked, Control: control, IconBadge: &badge.Item{Text: "New"}}}}}, menu.Options{Label: prop.Str("Actions")})
		}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
		x := h.MustFind("New").X
		checked.Set(true)
		h.SettleFrames(2)
		if after := h.MustFind("New").X; after != x {
			t.Fatalf("control %v badge moved from %g to %g", control, x, after)
		}
	}
}

func TestSubmenuIgnoresLeafControls(t *testing.T) {
	checked := ui.NewSignal(false)
	h := testkit.New(t, func() {
		menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{{Items: []menu.Entry{{ID: "sub", Label: "Options", Children: menuChoices(), Control: menu.ControlSwitch, Checked: checked}}}}, menu.Options{Label: prop.Str("Actions")})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	before := bytes.Clone(h.Tester.Image().Pix)
	checked.Set(true)
	h.SettleFrames(3)
	if !bytes.Equal(before, h.Tester.Image().Pix) {
		t.Fatal("submenu rendered leaf check state")
	}
}

func TestSubmenuSearchKeepsTypingFocus(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{
		{"letter", ui.KeyA}, {"digit", ui.Key1}, {"page up", ui.KeyPageUp}, {"page down", ui.KeyPageDown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := testkit.New(t, func() {
				menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{{
					ID: "fruit", Label: "Fruit", SearchPlaceholder: "Find fruit",
					Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "apple", Label: "Apple"}, {ID: "one", Label: "1 pear"}}}},
				}}}}, menu.Options{Label: prop.Str("Options"), OnAction: func(string) {}})
			}, testkit.WithSize(640, 480))
			tt := h.Tester
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyRight)
			if !tt.Focused("Find fruit") {
				t.Fatal("search did not open")
			}
			tt.Key(0, tc.key)
			if !tt.Focused("Find fruit") {
				t.Fatal("menu stole search focus")
			}
			tt.Type("Ap")
			if !tt.HasText("Apple") || tt.HasText("1 pear") {
				t.Fatal("search did not filter")
			}
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Apple") {
				t.Fatal("Down did not hand off to matching row")
			}
			tt.Key(ui.Ctrl, ui.KeyF)
			if !tt.Focused("Find fruit") {
				t.Fatal("Ctrl+F did not restore editor focus")
			}
			tt.Key(0, ui.KeyTab)
			if tt.HasText("Apple") || !tt.Focused("Options") {
				t.Fatal("Tab did not close menu and restore trigger")
			}
		})
	}
}

func TestSubmenuSearchFieldLifecycle(t *testing.T) {
	for _, scenario := range []string{"remove", "remove clear", "add and dismiss", "external focus"} {
		t.Run(scenario, func(t *testing.T) {
			placeholder := ui.NewSignal("Find fruit")
			if scenario == "add and dismiss" {
				placeholder.Set("")
			}
			tt := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.TextInput(ui.NewSignal("")).Label("Editor")
					menu.DropdownMenu(ui.NewSignal(false), func() []menu.MenuGroup {
						return []menu.MenuGroup{{Items: []menu.Entry{
							{ID: "fruit", Label: "Fruit", SearchPlaceholder: placeholder.Get(), Children: []menu.MenuGroup{{Items: []menu.Entry{
								{ID: "apple", Label: "Apple"}, {ID: "pear", Label: "Pear"},
							}}}},
							{ID: "other", Label: "Other"},
						}}}
					}, menu.Options{Label: prop.Str("Options"), OnAction: func(string) {}})
				})
			}, testkit.WithSize(850, 480), testkit.WithReduceMotion(true)).Tester
			menuClick(t, tt, "Options")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			if scenario == "add and dismiss" {
				if !tt.Focused("Apple") {
					t.Fatal("missing initial child focus")
				}
				placeholder.Set("Find fruit")
				tt.Frame()
				tt.Key(ui.Ctrl, ui.KeyF)
			}
			if !tt.Focused("Find fruit") {
				t.Fatal("missing search focus")
			}
			tt.Type("Ap")
			switch scenario {
			case "remove clear", "add and dismiss":
				clear := menuAccess(t, tt, ui.RoleButton, "")
				if err := tt.Focus(clear.Name); err != nil {
					t.Fatal(err)
				}
				if !tt.Focused(clear.Name) {
					t.Fatal("clear button did not take focus")
				}
			case "external focus":
				if err := tt.Focus("Editor"); err != nil {
					t.Fatal(err)
				}
			}
			if scenario == "add and dismiss" {
				// A keyboard-focused clear button shows its own tooltip.
				if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
					tt.Key(0, ui.KeyEscape)
				}
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if tt.HasText("Apple") || !tt.Focused("Fruit") {
					t.Fatalf("lost parent focus on dismissal, child visible=%t", tt.HasText("Apple"))
				}
				tt.Key(0, ui.KeyEnd)
				if !tt.Focused("Other") {
					t.Fatal("parent navigation stopped")
				}
				return
			}
			placeholder.Set("")
			tt.Frame()
			if scenario == "external focus" {
				if !tt.Focused("Editor") {
					t.Fatal("field removal stole editor focus")
				}
				return
			}
			tt.Key(0, ui.KeyEnd)
			if !tt.Focused("Pear") {
				t.Fatalf("lost child navigation, parent focused=%t", tt.Focused("Other"))
			}
		})
	}
}

func TestSubmenuSearchHoverAndNestedKeys(t *testing.T) {
	for _, entry := range []string{"hover", "nested"} {
		t.Run(entry, func(t *testing.T) {
			fruit := menu.Entry{ID: "fruit", Label: "Fruit", SearchPlaceholder: "Find fruit", Children: []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "apple", Label: "Apple"}, {ID: "one", Label: "1 pear"},
			}}}}
			root := fruit
			if entry == "nested" {
				root = menu.Entry{ID: "food", Label: "Food", SearchPlaceholder: "Find food", Children: []menu.MenuGroup{{Items: []menu.Entry{fruit}}}}
			}
			tt := testkit.New(t, func() {
				menu.DropdownMenu(ui.NewSignal(false), []menu.MenuGroup{{Items: []menu.Entry{root}}}, menu.Options{
					Label: prop.Str("Options"), OnAction: func(string) {},
				})
			}, testkit.WithSize(1120, 480), testkit.WithReduceMotion(true)).Tester
			menuClick(t, tt, "Options")
			if entry == "hover" {
				tt.MoveTo(menuAccess(t, tt, ui.RoleMenuItem, "Fruit").Bounds.Center())
				tt.Advance(250 * time.Millisecond)
			} else {
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyRight)
				if !tt.Focused("Find food") {
					t.Fatal("outer field did not take focus")
				}
				tt.Key(0, ui.KeyDown)
				tt.Key(0, ui.KeyRight)
			}
			for _, key := range []ui.Key{ui.KeyA, ui.Key1, ui.KeyPageUp, ui.KeyPageDown} {
				tt.Key(0, key)
				if !tt.Focused("Find fruit") {
					t.Fatalf("lost field focus after %v", key)
				}
			}
			tt.Type("Ap")
			if !tt.HasText("Apple") || tt.HasText("1 pear") {
				t.Fatal("inner field did not filter")
			}
			tt.Key(0, ui.KeyEscape)
			if !tt.Focused("Find fruit") || !tt.HasText("1 pear") {
				t.Fatal("Escape did not clear the inner filter")
			}
			tt.Key(0, ui.KeyDown)
			if !tt.Focused("Apple") {
				t.Fatal("Down did not enter inner menu")
			}
			tt.Key(ui.Ctrl, ui.KeyF)
			if !tt.Focused("Find fruit") {
				t.Fatal("shortcut did not return to inner editor")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Options") || tt.HasText("Fruit") {
				t.Fatal("Tab did not close the whole menu")
			}
		})
	}
}

func TestNestedSearchRestoresFocusWhenAncestorRetires(t *testing.T) {
	for _, change := range []string{"remove", "clear children", "remove with clear focused", "external focus"} {
		t.Run(change, func(t *testing.T) {
			fruit := menu.Entry{ID: "fruit", Label: "Fruit", SearchPlaceholder: "Find fruit", Children: []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "apple", Label: "Apple"}, {ID: "pear", Label: "Pear"},
			}}}}
			changed := ui.NewSignal(false)
			open := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.TextInput(ui.NewSignal("")).Label("Editor")
					menu.DropdownMenu(open, func() []menu.MenuGroup {
						food := menu.Entry{ID: "food", Label: "Food", Children: []menu.MenuGroup{{Items: []menu.Entry{fruit}}}}
						items := []menu.Entry{food, {ID: "other", Label: "Other"}}
						if changed.Get() {
							if change == "clear children" {
								items[0].Children = nil
							} else {
								items = items[1:]
							}
						}
						return []menu.MenuGroup{{ID: "root", Items: items}}
					}, menu.Options{Label: prop.Str("Options"), OnAction: func(string) {}})
				})
			}, testkit.WithSize(1120, 480), testkit.WithReduceMotion(true)).Tester
			menuClick(t, tt, "Options")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyRight)
			if !tt.Focused("Find fruit") {
				t.Fatal("inner search did not take focus")
			}
			tt.Type("Ap")
			switch change {
			case "remove with clear focused":
				clear := menuAccess(t, tt, ui.RoleButton, "")
				if err := tt.Focus(clear.Name); err != nil || !tt.Focused(clear.Name) {
					t.Fatalf("could not focus clear button: %v", err)
				}
			case "external focus":
				if err := tt.Focus("Editor"); err != nil {
					t.Fatal(err)
				}
			}
			changed.Set(true)
			tt.Frame()
			tt.Frame()
			if !open.Peek() || tt.HasText("Apple") || !tt.HasText("Other") {
				t.Fatal("expected only the root menu to remain open")
			}
			if change == "external focus" {
				if !tt.Focused("Editor") {
					t.Fatal("ancestor removal stole editor focus")
				}
				return
			}
			tt.Key(0, ui.KeyEnd)
			if !tt.Focused("Other") {
				t.Error("root menu lost keyboard navigation")
			}
			tt.Key(0, ui.KeyEscape)
			if open.Peek() || !tt.Focused("Options") {
				t.Error("Escape failed to restore trigger focus")
			}
		})
	}
}
