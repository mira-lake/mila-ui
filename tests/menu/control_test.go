package menu_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestControlMenuSwitchCheckboxVisibilityGroupActionAndOneShot(t *testing.T) {
	open := false
	compact := false
	showSub := true
	hideHibernated := false
	filterAgent := true
	filterAsk := true
	visStatus := true
	visAgent := false
	sortBy := "created"
	resetCount := 0
	showAllCount := 0
	actions := []string{}

	view := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		sortCreated := sortBy == "created"
		sortUpdated := sortBy == "updated"
		groups := []menu.MenuGroup{
			{
				ID:          "props",
				Label:       "Properties",
				ActionLabel: "Reset",
				OnAction: func() {
					resetCount++
					compact = false
					showSub = true
					hideHibernated = false
					sortBy = "created"
				},
				Items: []menu.Entry{
					{
						ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: "Created", Active: sortBy != "updated",
						Children: []menu.MenuGroup{{
							ID: "sort-opts",
							Items: []menu.Entry{
								{ID: "sort-updated", Label: "Last updated", Icon: icons.Clock(), Selected: &sortUpdated, KeepOpen: true},
								{ID: "sort-created", Label: "Recently created", Icon: icons.Clock(), Selected: &sortCreated, KeepOpen: true},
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
											{ID: "type-agent", Label: "Agent", Checked: &filterAgent, Control: menu.MenuControlCheckbox},
											{ID: "type-ask", Label: "Ask", Checked: &filterAsk, Control: menu.MenuControlCheckbox},
										},
									}},
								},
								{ID: "filter-status", Label: "Status", Icon: icons.CircleDot(), Children: []menu.MenuGroup{{
									ID:    "status-opts",
									Items: []menu.Entry{{ID: "st-run", Label: "Running", Checked: &filterAgent, Control: menu.MenuControlCheckbox}},
								}}},
							},
						}},
					},
					{
						ID: "visibility", Label: "Display properties", Icon: icons.Eye(), Value: "1", Active: !visAgent,
						Children: []menu.MenuGroup{{
							ID:          "vis-group",
							Label:       "Properties",
							ActionLabel: "Show all",
							OnAction: func() {
								showAllCount++
								visStatus, visAgent = true, true
							},
							Items: []menu.Entry{
								{ID: "vis-status", Label: "Status", Icon: icons.CircleDot(), Checked: &visStatus, Control: menu.MenuControlVisibility},
								{ID: "vis-agent", Label: "Agent", Icon: icons.Network(), Checked: &visAgent, Control: menu.MenuControlVisibility},
							},
						}},
					},
					{ID: "compact", Label: "Compact view", Icon: icons.Minimize2(), Checked: &compact, Control: menu.MenuControlSwitch},
					{ID: "sub", Label: "Show subtasks", Icon: icons.GitBranch(), Checked: &showSub, Control: menu.MenuControlSwitch},
					{ID: "hide-hib", Label: "Hide hibernated", Icon: icons.Moon(), Checked: &hideHibernated, Control: menu.MenuControlSwitch},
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
		ui.Column(c).Fill().Padding(20).Children(func() {
			c.Key("control-menu")
			menu.DropdownMenu(c, &open, groups, menu.Options{
				Label: "View options", Width: 264, MaxHeight: 480,
				OnAction: func(id string) {
					actions = append(actions, id)
					switch id {
					case "sort-updated":
						sortBy = "updated"
					case "sort-created":
						sortBy = "created"
					}
				},
			})
		})
	}

	tt := ui.NewTesterWith(view, 900, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// Open menu and toggle inline switches without closing the menu.
	menuClick(t, tt, "View options")
	if !open {
		t.Fatal("menu did not open")
	}
	menuClick(t, tt, "Compact view")
	menuClick(t, tt, "Hide hibernated")
	if !open || !compact || !hideHibernated {
		t.Fatalf("inline switches did not toggle while keeping menu open: open=%v compact=%v hideHib=%v", open, compact, hideHibernated)
	}

	// Accessible descriptions expose Entry.Value for assistive technology.
	sortInfo := menuAccess(t, tt, ui.RoleMenuItem, "Sort")
	if sortInfo.Description != "Created" {
		t.Fatalf("Sort accessible description = %q, want %q", sortInfo.Description, "Created")
	}

	// Group header Reset action fires and keeps menu open (registered as native menuitem).
	resetInfo := menuAccess(t, tt, ui.RoleMenuItem, "Reset")
	tt.ClickAt(resetInfo.Bounds.X+resetInfo.Bounds.W/2, resetInfo.Bounds.Y+resetInfo.Bounds.H/2)
	tt.Frame()
	if !open || resetCount != 1 || compact || hideHibernated {
		t.Fatalf("group header Reset failed or closed menu: open=%v count=%d compact=%v", open, resetCount, compact)
	}

	// Visibility submenu: hover/open Display properties, toggle eye row without closing, then click Show all.
	visRow := menuAccess(t, tt, ui.RoleMenuItem, "Display properties")
	tt.Move(visRow.Bounds.X+visRow.Bounds.W/2, visRow.Bounds.Y+visRow.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	menuClick(t, tt, "Status")
	if !open || visStatus {
		t.Fatalf("visibility eye row did not toggle while keeping menu open: open=%v visStatus=%v", open, visStatus)
	}
	showAllInfo := menuAccess(t, tt, ui.RoleMenuItem, "Show all")
	tt.ClickAt(showAllInfo.Bounds.X+showAllInfo.Bounds.W/2, showAllInfo.Bounds.Y+showAllInfo.Bounds.H/2)
	tt.Frame()
	if !open || showAllCount != 1 || !visStatus || !visAgent {
		t.Fatalf("Show all header action failed: open=%v count=%d status=%v agent=%v", open, showAllCount, visStatus, visAgent)
	}

	// 3-level Filter submenu with live search and multi-select checkboxes.
	filterRow := menuAccess(t, tt, ui.RoleMenuItem, "Filter")
	tt.Move(filterRow.Bounds.X+filterRow.Bounds.W/2, filterRow.Bounds.Y+filterRow.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Session type") || !tt.HasText("Status") {
		t.Fatal("Filter submenu did not open with searchable items")
	}
	// Hover Session type -> 3rd-level checkbox submenu.
	typeRow := menuAccess(t, tt, ui.RoleMenuItem, "Session type")
	tt.Move(typeRow.Bounds.X+typeRow.Bounds.W/2, typeRow.Bounds.Y+typeRow.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	menuClick(t, tt, "Ask")
	if !open || filterAsk || !filterAgent {
		t.Fatalf("3rd-level checkbox did not toggle independently while keeping menu open: open=%v ask=%v agent=%v", open, filterAsk, filterAgent)
	}

	// One-shot action closes the menu immediately.
	menuClick(t, tt, "New folder")
	if open {
		t.Fatal("one-shot action did not close the control menu")
	}
	if len(actions) == 0 || actions[len(actions)-1] != "new-folder" {
		t.Fatalf("one-shot action not recorded: %v", actions)
	}
}

func TestControlMenuActiveAndVisibilityAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			open := true
			swOn, swOff := true, false
			visOn, visOff := true, false
			cbOn, cbOff := true, false
			render := func(active bool) []byte {
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					groups := []menu.MenuGroup{{
						ID: "g", Label: "Properties", ActionLabel: "Reset", OnAction: func() {},
						Items: []menu.Entry{
							{ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: "Created", Active: active},
							{ID: "sw-on", Label: "Switch on", Icon: icons.GitBranch(), Checked: &swOn, Control: menu.MenuControlSwitch},
							{ID: "sw-off", Label: "Switch off", Icon: icons.Moon(), Checked: &swOff, Control: menu.MenuControlSwitch},
							{ID: "vis-on", Label: "Visible prop", Icon: icons.Eye(), Checked: &visOn, Control: menu.MenuControlVisibility},
							{ID: "vis-off", Label: "Hidden prop", Icon: icons.Eye(), Checked: &visOff, Control: menu.MenuControlVisibility},
							{ID: "cb-on", Label: "Checked", Checked: &cbOn, Control: menu.MenuControlCheckbox},
							{ID: "cb-off", Label: "Unchecked", Checked: &cbOff, Control: menu.MenuControlCheckbox},
						},
					}}
					ui.Box(c).Fill().Padding(16).Children(func() {
						menu.DropdownMenu(c, &open, groups, menu.Options{Label: "Options", Width: 264, Appearance: app, OnAction: func(string) {}})
					})
				}, 360, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
	open := false
	resetCount := 0
	filterAgent := true
	filterAsk := true
	otherFlag := true

	view := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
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
										{ID: "fa-agent", Label: "Agent", Checked: &filterAgent, Control: menu.MenuControlCheckbox},
										{ID: "fa-ask", Label: "Ask", Checked: &filterAsk, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID: "fa-status", Label: "Status", Icon: icons.CircleDot(),
								Children: []menu.MenuGroup{{
									ID:    "fa-status-opts",
									Items: []menu.Entry{{ID: "fa-run", Label: "Running", Checked: &otherFlag, Control: menu.MenuControlCheckbox}},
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
							{ID: "fb-only", Label: "Workspace scope", Checked: &otherFlag, Control: menu.MenuControlCheckbox},
						},
					}},
				},
			},
		}}
		ui.Column(c).Fill().Padding(20).Children(func() {
			c.Key("kb-control-menu")
			menu.DropdownMenu(c, &open, groups, menu.Options{
				Label: "View options", Width: 264, MaxHeight: 420,
				OnAction: func(string) {},
			})
		})
	}

	tt := ui.NewTesterWith(view, 900, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// Open strictly via keyboard from the trigger.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open {
		t.Fatal("Enter on focused menu trigger did not open menu")
	}

	// Keyboard opening highlights the first menu item (Reset header action); Enter invokes it while keeping menu open.
	tt.Key(0, ui.KeyEnter)
	if !open || resetCount != 1 {
		t.Fatalf("keyboard activation of Reset header action failed: open=%v resetCount=%d", open, resetCount)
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
	if !open || filterAsk || !filterAgent {
		t.Fatalf("keyboard toggle of filtered 3rd-level checkbox failed: open=%v ask=%v agent=%v", open, filterAsk, filterAgent)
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
			open := false
			groups := []menu.MenuGroup{{Items: []menu.Entry{{
				ID: "fruit", Label: "Fruit", SearchPlaceholder: "Find fruit",
				Children: []menu.MenuGroup{{Items: []menu.Entry{
					{ID: "apple", Label: "Apple"}, {ID: "pear", Label: "Pear"},
				}}},
			}}}}
			var tt *ui.Tester
			var send func()
			inject := false
			tt = ui.NewTester(func(c *ui.Context) {
				c.Root().ObserveInput(func(ev ui.InputEvent) {
					if inject && ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape {
						// Start preedit after the platform key filter and before the field sees Escape.
						inject = false
						tt.Compose("ni", 2)
					}
				}).DrawOver(func(*ui.Painter, ui.Rect) {
					if batch := send; batch != nil {
						send = nil
						batch()
					}
				})
				menu.DropdownMenu(c, &open, groups, menu.Options{Label: "Options"})
			}, 640, 480)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyRight)
			tt.Type(query)
			checkSearch := func() {
				t.Helper()
				editing, _ := tt.TextInputActive()
				if !open || !editing || !tt.Focused("Find fruit") || !tt.HasText("Apple") || tt.HasText("Pear") != (query == "") {
					t.Fatalf("expected focused search with results for %q, editing=%t pear=%t", query, editing, tt.HasText("Pear"))
				}
			}
			checkSearch()
			inject = true
			send = func() {
				tt.Key(0, ui.KeyEscape)
				tt.Compose("", 0)
			}
			tt.Frame()
			tt.Frame()
			if inject {
				t.Fatal("Escape did not reach the capture observer")
			}
			checkSearch()
			if query != "" {
				tt.Key(0, ui.KeyEscape)
				editing, _ := tt.TextInputActive()
				if !open || !editing || !tt.HasText("Pear") {
					t.Fatal("ordinary Escape did not clear the search and retain input focus")
				}
			}
			tt.Key(0, ui.KeyEscape)
			submenu := menuAccess(t, tt, ui.RoleMenu, "Fruit")
			if editing, _ := tt.TextInputActive(); !open || editing || !submenu.Focused || !tt.HasText("Apple") {
				t.Fatalf("empty search did not return focus to the open submenu: open=%v editing=%v focused=%v", open, editing, submenu.Focused)
			}
			tt.Key(0, ui.KeySlash)
			if editing, _ := tt.TextInputActive(); !editing || !tt.Focused("Find fruit") {
				t.Fatal("pressing '/' from open submenu did not refocus search input")
			}
		})
	}
}

func TestControlMenuSearchAutoFocusDrillDownAndHiddenVisibilityColor(t *testing.T) {
	open := false
	wsMila, wsCore := true, true
	visShown, visHidden := true, false
	var actions []string

	view := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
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
										{ID: "ws-mila", Label: "mila-ui", Checked: &wsMila, Control: menu.MenuControlCheckbox},
										{ID: "ws-core", Label: "core-sdk", Checked: &wsCore, Control: menu.MenuControlCheckbox},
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
							{ID: "vis-shown", Label: "Status", Icon: icons.CircleDot(), Checked: &visShown, Control: menu.MenuControlVisibility},
							{ID: "vis-hidden", Label: "Kind tag", Icon: icons.Network(), Checked: &visHidden, Control: menu.MenuControlVisibility},
						},
					}},
				},
			},
		}}
		ui.Box(c).Fill().Padding(16).Children(func() {
			menu.DropdownMenu(c, &open, groups, menu.Options{
				Label: "View options", Width: 264, MaxHeight: 420,
				OnAction: func(id string) { actions = append(actions, id) },
			})
		})
	}

	tt := ui.NewTesterWith(view, 900, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// 1. Opening Filter submenu by hover immediately focuses search input; pointer jiggle on Filter keeps focus.
	menuClick(t, tt, "View options")
	filterRow := menuAccess(t, tt, ui.RoleMenuItem, "Filter")
	tt.Move(filterRow.Bounds.X+filterRow.Bounds.W/2, filterRow.Bounds.Y+filterRow.Bounds.H/2)
	tt.Advance(200 * time.Millisecond)
	if editing, _ := tt.TextInputActive(); !editing || !tt.Focused("Search filters...") {
		t.Fatalf("opening searchable submenu did not auto-focus search input: editing=%v", editing)
	}
	// Slight pointer jiggle while still over Filter must not steal focus back to parent menu.
	tt.Move(filterRow.Bounds.X+filterRow.Bounds.W/2+2, filterRow.Bounds.Y+filterRow.Bounds.H/2)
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
	if !open || wsCore || !wsMila {
		t.Fatalf("ArrowDown+Space on drilled-down match failed or leaked to parent: open=%v wsCore=%v wsMila=%v", open, wsCore, wsMila)
	}
	if !tt.HasText("core-sdk") {
		t.Fatal("ArrowDown leaked to parent menu and closed Filter submenu")
	}

	// 4. Hidden visibility override items do NOT use blue accent Status.Info.Text ink across Light/Dark/OLED.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run("visibility-"+string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := theme.TokensForAppearance(app)
			openVis := true
			shown, hidden := true, false
			vt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				groups := []menu.MenuGroup{{
					ID: "g",
					Items: []menu.Entry{
						{ID: "act", Label: "ActiveWWW", Active: true},
						{ID: "vis-on", Label: "VisibleWWW", Checked: &shown, Control: menu.MenuControlVisibility},
						{ID: "vis-off", Label: "HiddenWWW", Checked: &hidden, Control: menu.MenuControlVisibility},
					},
				}}
				ui.Box(c).Fill().Padding(16).Children(func() {
					menu.DropdownMenu(c, &openVis, groups, menu.Options{Label: "Vis", Width: 260, Appearance: app, OnAction: func(string) {}})
				})
			}, 360, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
	open := true
	wsCore := true
	usWest := true
	richFlag := true
	var actions []string

	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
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
									{ID: "ws-core", Label: "core-sdk", Checked: &wsCore, Control: menu.MenuControlCheckbox},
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
											{ID: "reg-west", Label: "us-west-2", Checked: &usWest, Control: menu.MenuControlCheckbox},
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
										Badge:   &badge.Options{Text: "Beta", Tone: badge.BadgeNeutral},
										Checked: &richFlag,
										Control: menu.MenuControlCheckbox,
									},
								},
							}},
						},
					},
				}},
			}},
		}}
		ui.Box(c).Fill().Padding(16).Children(func() {
			menu.DropdownMenu(c, &open, groups, menu.Options{
				Label: "Controls", Width: 260,
				OnAction: func(id string) { actions = append(actions, id) },
			})
		})
	}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	filterRow, ok := tt.AccessByRole(ui.RoleMenuItem, "Filter")
	if !ok {
		t.Fatal("missing Filter row")
	}
	tt.Move(filterRow.Bounds.X+filterRow.Bounds.W/2, filterRow.Bounds.Y+filterRow.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)

	// 1. Direct disabled parent category propagates Disabled=true to promoted leaf, keeping category tag.
	tt.Type("core")
	coreItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "core-sdk")
	if !ok || !coreItem.Disabled || !tt.HasText("Workspace") {
		t.Fatalf("promoted leaf under disabled Workspace must be disabled with category tag: ok=%v disabled=%v texts=%v", ok, coreItem.Disabled, tt.Texts())
	}
	tt.ClickAt(coreItem.Bounds.X+coreItem.Bounds.W/2, coreItem.Bounds.Y+coreItem.Bounds.H/2)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	if !wsCore || len(actions) != 0 {
		t.Fatalf("disabled parent leaf activated via search: wsCore=%v actions=%v", wsCore, actions)
	}

	// 2. Two-level disabled grandparent propagates Disabled=true through enabled intermediate category.
	tt.Key(0, ui.KeySlash)
	tt.Key(0, ui.KeyEscape)
	tt.Type("us-west")
	westItem, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "us-west-2")
	if !ok || !westItem.Disabled || !tt.HasText("Region") {
		t.Fatalf("promoted leaf under 2-level disabled ancestor must be disabled with category tag: ok=%v disabled=%v texts=%v", ok, westItem.Disabled, tt.Texts())
	}
	tt.ClickAt(westItem.Bounds.X+westItem.Bounds.W/2, westItem.Bounds.Y+westItem.Bounds.H/2)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if !usWest || len(actions) != 0 {
		t.Fatalf("2-level disabled ancestor leaf activated via search: usWest=%v actions=%v", usWest, actions)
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
			tok := theme.TokensForAppearance(app)
			openVis := true
			hidden := false
			vt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				groups := []menu.MenuGroup{{
					ID: "g",
					Items: []menu.Entry{
						{ID: "act-on", Label: "ActiveBlueWWW", Active: true},
						{ID: "vis-off-act", Label: "ActiveHiddenWWW", Active: true, Checked: &hidden, Control: menu.MenuControlVisibility},
						{ID: "vis-off-danger", Label: "DangerHiddenWWW", Danger: true, Checked: &hidden, Control: menu.MenuControlVisibility},
					},
				}}
				ui.Box(c).Fill().Padding(16).Children(func() {
					menu.DropdownMenu(c, &openVis, groups, menu.Options{Label: "Vis", Width: 260, Appearance: app, OnAction: func(string) {}})
				})
			}, 360, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			vt.Frame()
			img := vt.Image()
			hasColor := func(label string, target ui.Color) bool {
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
	open, checked := false, true
	tt := ui.NewTester(func(c *ui.Context) {
		menu.DropdownMenu(c, &open, []menu.MenuGroup{{Items: []menu.Entry{{ID: "flag", Label: "Flag", Checked: &checked, IconBadge: &badge.Options{Text: "New"}}}}}, menu.Options{Label: "Actions"})
	}, 360, 240)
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
