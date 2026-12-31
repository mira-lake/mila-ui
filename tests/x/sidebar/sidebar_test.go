package sidebar_test

import (
	"fmt"
	"image/color"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	menuui "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestSidebarThreeLevelSectionsRetainSelectionAndIndependentDisclosure(t *testing.T) {
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor"><rect x="3" y="6" width="18" height="12" rx="2"/></svg>`))
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			selected, outer, inner, changes := "text", true, true, 0
			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(theme.Theme(dark))
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					data.track()
					return []sidebar.SidebarNode{
						{ID: "all", Label: "All"},
						{ID: "foundation", Label: "Foundation", Section: true, Open: &outer, Children: []sidebar.SidebarNode{
							{ID: "buttons", Label: "Buttons", Section: true, Open: &inner, Icon: glyph, Children: []sidebar.SidebarNode{
								{ID: "text", Label: "Text button"},
								{ID: "icon", Label: "Icon button"},
							}},
						}},
					}
				}, sidebar.Options{
					Label:         prop.Str("Nested navigation"),
					SelectedID:    func() string { data.track(); return selected },
					SelectOnFocus: true,
					OnSelect:      func(id string) { defer data.refresh(); selected = id; changes++ },
				}).Style(s.Width(280)).Style(s.Height(440))
				ui.Button("After sidebar")
			}, testkit.WithoutTheme(), testkit.WithSize(390, 500)).Tester
			root, _ := tt.Find("Foundation")
			module, _ := tt.Find("Buttons")
			leaf, _ := tt.Find("Text button")
			if module.X-root.X < 12 || leaf.X-module.X < 12 {
				t.Fatalf("levels have no progressive indent: %v / %v / %v", root, module, leaf)
			}
			heading, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
			if !ok {
				t.Fatal("icon heading lost its accessible name")
			}
			for _, label := range []string{"Foundation", "Text button", "Icon button"} {
				row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
				if !ok || row.Bounds.X != heading.Bounds.X || row.Bounds.W != heading.Bounds.W || row.Bounds.H != heading.Bounds.H {
					t.Fatalf("row backgrounds have different bounds: %s=%v heading=%v", label, row.Bounds, heading.Bounds)
				}
			}
			// Hit the decorative icon, not only the label beside it.
			tt.ClickAt(ui.Point{X: heading.Bounds.X + 20, Y: heading.Bounds.Y + heading.Bounds.H/2})
			if inner || !outer || selected != "text" || changes != 0 {
				t.Fatal("folding a subgroup navigated or changed its parent")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After sidebar") {
				t.Fatal("icon heading added an extra Tab stop")
			}
			if err := tt.Click("Foundation"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Foundation"); err != nil {
				t.Fatal(err)
			}
			if inner || selected != "text" || changes != 0 {
				t.Fatal("reopening parent reset subgroup state")
			}
			if err := tt.Click("Buttons"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Text button"); err != nil {
				t.Fatal(err)
			}
			if changes != 0 {
				t.Fatal("selecting current leaf dispatched again")
			}
			tt.Key(0, ui.KeyDown)
			if selected != "icon" || changes != 1 {
				t.Fatalf("native keys did not traverse nested leaves: selected=%q changes=%d", selected, changes)
			}
			tt.Key(0, ui.KeyHome)
			if selected != "all" || changes != 2 {
				t.Fatalf("nested sidebar stopped acting as one native navigation list: selected=%q changes=%d", selected, changes)
			}
		})
	}
}

func TestSidebarIconsAndFixedSectionsPreserveSemantics(t *testing.T) {
	for _, icon := range []*ui.SVG{nil, glyphForSidebar()} {
		open, selected := false, "leaf"
		tt := testkit.New(t, func() {
			sidebar.Sidebar(nil, []sidebar.SidebarNode{
				{ID: "fixed", Label: "Empty Fixed", Section: true, Fixed: true, Children: []sidebar.SidebarNode{}},
				{ID: "group", Label: "Group", Section: true, Open: &open, Icon: icon, Children: []sidebar.SidebarNode{
					{ID: "leaf", Label: "Leaf"},
				}},
			}, sidebar.Options{SelectedID: prop.Str(selected)}).Style(s.Width(260)).Style(s.Height(400))
		}, testkit.WithoutTheme(), testkit.WithSize(390, 500)).Tester
		fixedHeader, ok := tt.AccessByRole(ui.RoleTreeItem, "Empty Fixed")
		if !ok || fixedHeader.Expandable {
			t.Fatalf("fixed section was marked expandable: %+v", fixedHeader)
		}
		header, ok := tt.AccessByRole(ui.RoleTreeItem, "Group")
		if !ok || !header.Expandable || header.Expanded || tt.HasText("Leaf") {
			t.Fatalf("closed group lost native disclosure: %+v", header)
		}
		if err := tt.Click("Group"); err != nil {
			t.Fatal(err)
		}
		header, _ = tt.AccessByRole(ui.RoleTreeItem, "Group")
		if !open || !header.Expandable || !header.Expanded || !tt.HasText("Leaf") {
			t.Fatal("opening lost native disclosure state")
		}
		// Unified TreeBase also supports keyboard collapse/expand on section headings.
		tt.Key(0, ui.KeyLeft)
		if open || tt.HasText("Leaf") {
			t.Fatal("keyboard Left did not fold section heading")
		}
		tt.Key(0, ui.KeyRight)
		if !open || !tt.HasText("Leaf") {
			t.Fatal("keyboard Right did not expand section heading")
		}
	}
}

func glyphForSidebar() *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><circle cx="12" cy="12" r="8"/></svg>`))
}

func TestSidebarSelectOnFocusAndSingleTabStop(t *testing.T) {
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor"><rect x="3" y="5" width="18" height="14" rx="2"/></svg>`))
	for name, icon := range map[string]*ui.SVG{"text": nil, "icons": glyph} {
		t.Run(name, func(t *testing.T) {
			selected, open, changes := "buttons", true, 0
			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					data.track()
					return []sidebar.SidebarNode{
						{ID: "all", Label: "全部组件"},
						{ID: "basic", Label: "基础控件", Section: true, Open: &open, Children: []sidebar.SidebarNode{
							{ID: "buttons", Label: "按钮", Icon: icon},
							{ID: "fields", Label: "输入框"},
						}},
					}
				}, sidebar.Options{
					Label:         prop.Str("组件导航"),
					SelectedID:    func() string { data.track(); return selected },
					SelectOnFocus: true,
					OnSelect: func(id string) {
						defer data.refresh()
						selected = id
						changes++
					},
				}).Style(s.Width(240)).Style(s.Height(400))
				ui.Button("导航之后")
			}, testkit.WithoutTheme(), testkit.WithSize(480, 500)).Tester
			if err := tt.Click("基础控件"); err != nil {
				t.Fatal(err)
			}
			if open || selected != "buttons" || changes != 0 {
				t.Fatal("folding a section changed the selected destination")
			}
			if err := tt.Click("基础控件"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("按钮"); err != nil {
				t.Fatal(err)
			}
			if changes != 0 {
				t.Fatal("choosing the current destination dispatched again")
			}
			tt.Key(0, ui.KeyDown)
			if selected != "fields" || changes != 1 {
				t.Fatalf("native keyboard choice: selected=%q callbacks=%d", selected, changes)
			}
			tt.Key(0, ui.KeyHome)
			if selected != "all" || changes != 2 {
				t.Fatal("Home did not select the first visible destination")
			}
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("导航之后") {
				t.Fatal("sidebar did not behave as one Tab stop")
			}
		})
	}
}

func TestSidebarNativeTreeDisclosureFocusAndIndependentSelection(t *testing.T) {
	for _, accordion := range []bool{false, true} {
		t.Run(fmt.Sprint(accordion), func(t *testing.T) {
			nodes := []sidebar.SidebarNode{
				{ID: "a", Label: "Project A", Expanded: true, Children: []sidebar.SidebarNode{{ID: "a1", Label: "Session A"}}},
				{ID: "b", Label: "Project B", Children: []sidebar.SidebarNode{{ID: "b1", Label: "Session B"}}},
			}
			selected := "a1"
			calls := 0
			var data hostChanges
			tt := testkit.New(t, func() {
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					data.track()
					return nodes
				}, sidebar.Options{
					Label: prop.Str("Projects"), SelectedID: func() string { data.track(); return selected }, Accordion: accordion,
					OnSelect: func(id string) { defer data.refresh(); selected = id; calls++ },
				}).Style(s.Width(280)).Style(s.Height(360))
			}, testkit.WithoutTheme(), testkit.WithSize(390, 440)).Tester
			if err := tt.Click("Project B"); err != nil {
				t.Fatal(err)
			}
			if !nodes[1].Expanded || nodes[0].Expanded == accordion || calls != 0 || selected != "a1" {
				t.Fatal("disclosure navigated or ignored sibling policy")
			}
			tt.Key(0, ui.KeyRight)
			if !tt.Focused("Session B") {
				t.Fatal("native Right did not focus child")
			}
			if selected != "a1" || calls != 0 {
				t.Fatal("moving focus navigated")
			}
			tt.Key(0, ui.KeyEnter)
			if selected != "b1" || calls != 1 {
				t.Fatal("native activation lost destination")
			}
			tt.Key(0, ui.KeyLeft)
			tt.Key(0, ui.KeyLeft)
			if nodes[1].Expanded || selected != "b1" || calls != 1 {
				t.Fatal("fold changed hidden current destination")
			}
			if err := tt.Click("Project A"); err != nil {
				t.Fatal(err)
			}
			// Native right-key opening also enforces the same sibling policy.
			if nodes[0].Expanded {
				tt.Key(0, ui.KeyLeft)
			}
			nodes[1].Expanded = true
			data.publish()
			tt.Frame()
			tt.Key(0, ui.KeyRight)
			if !nodes[0].Expanded || nodes[1].Expanded == accordion {
				t.Fatal("keyboard disclosure disagrees with pointer policy")
			}
		})
	}
}

func TestSidebarRowActionsAndContextRetainOriginalID(t *testing.T) {
	nodes := []sidebar.SidebarNode{{
		ID: "p", Label: "Project", Expanded: true,
		Children: []sidebar.SidebarNode{
			{ID: "a", Label: "Same title", Icon: icons.Bot()},
			{ID: "b", Label: "Another", Status: "Unread"},
		},
	}}
	current, last := "a", ""
	menu := new(menuui.ActionMenuState)
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			SelectedID: func() string { data.track(); return current },
			OnSelect:   func(id string) { defer data.refresh(); current = id },
			Trailing: func(id string, row ui.Element) {
				if id == "b" {
					menuui.ActionMenu(menu, menuui.ActionMenuOptions{
						ObjectID: prop.Str(id), TriggerLabel: prop.Str("Actions B"), Title: prop.Str("Another"),
						Actions: func() []menuui.ActionItem {
							return []menuui.ActionItem{{ID: "pin", Label: "Pin B", OnInvoke: func(original string) { last = original }}}
						},
					}, row)
				}
			},
		}).Style(s.Width(300)).Style(s.Height(320))
	}, testkit.WithoutTheme(), testkit.WithSize(390, 400)).Tester
	if err := tt.Click("Actions B"); err != nil {
		t.Fatal(err)
	}
	if current != "a" {
		t.Fatal("opening menu selected row")
	}
	if err := tt.Click("Pin B"); err != nil {
		t.Fatal(err)
	}
	if last != "b" || current != "a" {
		t.Fatal("action lost original object or navigated")
	}
	// Context entry uses native pointer targeting; it does not choose the row.
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Another · Unread")
	if !ok {
		t.Fatal("status missing from accessible row name")
	}
	tt.RightClickAt(ui.Point{X: row.Bounds.X + 70, Y: row.Bounds.Y + 20})
	if current != "a" || !tt.HasText("Pin B") {
		t.Fatal("context entry selected or failed to open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Click("Another")
	if current != "b" {
		t.Fatal("destination failed after menu dismissal")
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !tt.HasText("Pin B") || current != "b" {
		t.Fatal("keyboard context entry lost original row")
	}
	tt.Key(0, ui.KeyEscape)
}

func TestSidebarWidthsFooterDisabledScrollAndIdentity(t *testing.T) {
	for _, width := range []int{230, 390, 1440} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprint(width, dark), func(t *testing.T) {
				nodes := []sidebar.SidebarNode{
					{ID: "one", Label: "Very long destination title 目的地目的地目的地", Badge: "12"},
					{ID: "off", Label: "Unavailable", Disabled: true},
					{ID: "empty", Label: "Empty project", Children: []sidebar.SidebarNode{}},
				}
				for i := 0; i < 30; i++ {
					nodes = append(nodes, sidebar.SidebarNode{ID: fmt.Sprint(i), Label: fmt.Sprintf("Resource %02d", i)})
				}
				selected := "one"
				disabled := false
				scroll := ui.NewScrollState()
				var data hostChanges
				tt := testkit.New(t, func() {
					ui.Current().SetTheme(theme.Theme(dark))
					sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
						data.track()
						return nodes
					}, sidebar.Options{
						Label: prop.Str("Navigation"), SelectedID: func() string { data.track(); return selected }, Scroll: scroll,
						Header:   func() { ui.Text("Header") },
						Footer:   func() { ui.Button("Footer") },
						OnSelect: func(id string) { defer data.refresh(); selected = id },
					}).Disabled(func() bool { data.track(); return disabled }).Style(s.Width(min(float32(width), 320))).Style(s.Height(300))
				}, testkit.WithoutTheme(), testkit.WithSize(float32(width), 400)).Tester
				header, _ := tt.Find("Header")
				footer, _ := tt.Find("Footer")
				if footer.Y+footer.H > 301 || header.Y < 0 {
					t.Fatal("fixed slots escaped bounded pane")
				}
				tt.Click("Unavailable")
				if selected != "one" {
					t.Fatal("disabled row selected")
				}
				first, _ := tt.AccessByRole(ui.RoleTreeItem, nodes[0].Label+" · 12")
				tt.ClickAt(ui.Point{X: first.Bounds.X + 50, Y: first.Bounds.Y + 20})
				tt.Key(0, ui.KeyEnd)
				if selected != "one" || !tt.Focused("Resource 29") || scroll.Y() <= 0 {
					t.Fatalf("End selected, missed focus or failed to track scroll: selected=%q scrollY=%v", selected, scroll.Y())
				}
				tt.Key(0, ui.KeySpace)
				if selected != "29" {
					t.Fatalf("Space did not select focused row: %q", selected)
				}
				disabled = true
				data.publish()
				tt.Frame()
				tt.Click("Resource 28")
				if selected != "29" {
					t.Fatal("disabled sidebar navigated")
				}
			})
		}
	}
}

func BenchmarkSidebarBuild(b *testing.B) {
	for _, count := range []int{30, 300} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			nodes := make([]sidebar.SidebarNode, count)
			for i := range nodes {
				nodes[i] = sidebar.SidebarNode{ID: fmt.Sprint(i), Label: "Session"}
			}
			tt := testkit.New(b, func() {
				sidebar.Sidebar(nil, nodes, sidebar.Options{Label: prop.Str("Sessions")}).Style(s.Width(300)).Style(s.Height(600))
			}, testkit.WithoutTheme(), testkit.WithSize(390, 700)).Tester
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func TestSidebarRTLAndReorderedOriginalNodes(t *testing.T) {
	nodes := []sidebar.SidebarNode{{
		ID: "branch", Label: "Branch",
		Children: []sidebar.SidebarNode{{ID: "one", Label: "Same"}, {ID: "two", Label: "Same"}},
	}}
	selected := "one"
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{SelectedID: func() string { data.track(); return selected }, OnSelect: func(id string) { defer data.refresh(); selected = id }}).Style(s.Width(300)).Style(s.Height(360))
	}, testkit.WithoutTheme(), testkit.WithSize(390, 440)).Tester
	tt.SetDirection(ui.RightToLeft)
	tt.Click("Branch")
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Same") || selected != "one" {
		t.Fatal("RTL child focus navigated")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if selected != "two" {
		t.Fatal("duplicate labels became identities")
	}
	nodes[0].Children[0], nodes[0].Children[1] = nodes[0].Children[1], nodes[0].Children[0]
	data.publish()
	tt.Frame()
	if selected != "two" || !nodes[0].Expanded {
		t.Fatal("reorder lost supplied identity or expansion")
	}
}

func TestSidebarDisabledBranchBlocksDescendantsAndActions(t *testing.T) {
	nodes := []sidebar.SidebarNode{{
		ID: "off", Label: "Disabled project", Disabled: true, Expanded: true,
		Children: []sidebar.SidebarNode{{ID: "child", Label: "Child"}},
	}}
	calls := 0
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			OnSelect: func(string) { defer data.refresh(); calls++ },
			Trailing: func(id string, row ui.Element) {
				ui.Button("Action " + id).OnClick(func() { calls++ })
			},
		}).Style(s.Width(300)).Style(s.Height(300))
	}, testkit.WithoutTheme(), testkit.WithSize(390, 400)).Tester
	parent, ok := tt.AccessByRole(ui.RoleTreeItem, "Disabled project")
	child, found := tt.AccessByRole(ui.RoleTreeItem, "Child")
	if !ok || !found || !child.Disabled || child.Bounds.W != parent.Bounds.W {
		t.Fatalf("disabled rows should occupy the tree width: parent=%+v child=%+v", parent, child)
	}
	tt.Click("Child")
	tt.Click("Action child")
	tt.Click("Disabled project")
	if calls != 0 || !nodes[0].Expanded {
		t.Fatal("disabled branch let child navigate, act or disclose")
	}
}

func TestSidebarHeaderTogglePreservesTreeFocus(t *testing.T) {
	nodes := []sidebar.SidebarNode{{
		ID: "p", Label: "Project", Expanded: true,
		Children: []sidebar.SidebarNode{{ID: "one", Label: "First"}, {ID: "two", Label: "Second"}},
	}}
	selected := "one"
	showHeader, showFooter := false, false
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return nodes
		}, sidebar.Options{
			Label:      prop.Str("Projects"),
			SelectedID: func() string { data.track(); return selected },
			Header: func() {
				ui.Show(func() bool { data.track(); return showHeader }, func() { ui.Text("Workspace") })
			},
			Footer: func() {
				ui.Show(func() bool { data.track(); return showFooter }, func() { ui.Text("Account") })
			},
			OnSelect: func(id string) { defer data.refresh(); selected = id },
		}).Style(s.Width(280)).Style(s.Height(360))
	}, testkit.WithoutTheme(), testkit.WithSize(360, 440)).Tester
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("First") {
		t.Fatal("initial focus failed")
	}
	showHeader, showFooter = true, true
	data.publish()
	tt.Frame()
	if !tt.Focused("First") {
		t.Fatal("toggling header/footer lost tree item focus")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "two" {
		t.Fatalf("keyboard navigation after header toggle failed: selected=%q", selected)
	}
}

func TestSidebarScrollerBleedKeepsScrollbarOutsideRows(t *testing.T) {
	nodes := make([]sidebar.SidebarNode, 20)
	for i := range nodes {
		nodes[i] = sidebar.SidebarNode{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i), Badge: "01"}
	}
	scroll := ui.NewScrollState()
	var scrollBounds ui.Rect
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		sidebar.Sidebar(nil, nodes, sidebar.Options{
			Label:      prop.Str("Nav"),
			SelectedID: prop.Str("0"),
			Scroll:     scroll,
		}).Style(s.Width(276)).Style(s.Height(320))

	}, testkit.WithoutTheme(), testkit.WithSize(320, 400)).Tester
	tt.Frame()
	tree, _ := tt.AccessByRole(ui.RoleTree, "Nav")
	scrollBounds = tree.Bounds
	item, ok := tt.AccessByRole(ui.RoleTreeItem, "Item 00 · 01")
	if !ok {
		t.Fatal("missing tree item")
	}
	// Scroll pane must span the full 276 DIP sidebar width so its scrollbar sits
	// at the outer right edge, while rows stay inset by ContentPadding (12 DIP).
	if scrollBounds.W != 276 {
		t.Fatalf("scroller width = %v, want full 276", scrollBounds.W)
	}
	if item.Bounds.X != 12 || item.Bounds.X+item.Bounds.W > 276-12 {
		t.Fatalf("row bounds %+v overlap outer scrollbar gutter", item.Bounds)
	}
}

func TestSidebarSelectableBranchNavigatesAndFoldsIndependently(t *testing.T) {
	selected, outer, inner, changes := "text", true, false, 0
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return []sidebar.SidebarNode{
				{ID: "foundation", Label: "Foundation", Section: true, Open: &outer, Children: []sidebar.SidebarNode{
					{ID: "buttons", Label: "Buttons", Selectable: true, Open: &inner, Children: []sidebar.SidebarNode{
						{ID: "text", Label: "Text button"},
						{ID: "icon", Label: "Icon button"},
					}},
				}},
			}
		}, sidebar.Options{
			Label:      prop.Str("Selectable subgroup"),
			SelectedID: func() string { data.track(); return selected },
			OnSelect:   func(id string) { defer data.refresh(); selected = id; changes++ },
		}).Style(s.Width(280)).Style(s.Height(440))
		ui.Button("After sidebar")
	}, testkit.WithoutTheme(), testkit.WithSize(390, 500)).Tester

	if err := tt.Click("Buttons"); err != nil {
		t.Fatal(err)
	}
	heading, ok := tt.AccessByRole(ui.RoleTreeItem, "Buttons")
	if !ok || !inner || selected != "buttons" || changes != 1 || !(heading.Selected || heading.Checked) {
		t.Fatalf("selectable branch did not open and select: open=%v selected=%q changes=%d node=%+v", inner, selected, changes, heading)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After sidebar") {
		t.Fatal("selectable branch disclosure added an extra Tab stop")
	}
	// Clicking an already-selected branch folds its children without re-dispatching OnSelect.
	if err := tt.Click("Buttons"); err != nil {
		t.Fatal(err)
	}
	if inner || selected != "buttons" || changes != 1 {
		t.Fatalf("clicking active selectable branch failed to fold cleanly: open=%v selected=%q changes=%d", inner, selected, changes)
	}
	// Clicking the trailing chevron unfolds in place even when a leaf is selected.
	inner = true
	selected = "text"
	data.publish()
	tt.Frame()
	heading, _ = tt.AccessByRole(ui.RoleTreeItem, "Buttons")
	tt.ClickAt(ui.Point{X: heading.Bounds.X + heading.Bounds.W - 16, Y: heading.Bounds.Y + heading.Bounds.H/2})
	if inner || selected != "text" || changes != 1 {
		t.Fatalf("chevron click navigated instead of folding in place: open=%v selected=%q changes=%d", inner, selected, changes)
	}
}

func TestSidebarOrdinaryTooltipOnlyForClippedTitle(t *testing.T) {
	const title = "A title long enough to be clipped by a narrow navigation rail"
	currentTitle := title
	var data hostChanges
	tt := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
			data.track()
			return []sidebar.SidebarNode{
				{ID: "short", Label: "Overview"},
				{ID: "long", Label: currentTitle},
			}
		}, sidebar.Options{}).Style(s.Width(180)).Style(s.Height(180))
	}, testkit.WithoutTheme(), testkit.WithSize(390, 240)).Tester
	tt.Frame()
	check := func(label, want string) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
		if !ok || row.Description != "" {
			t.Fatalf("unexpected tree item announcement for %q: %+v", label, row)
		}
		tt.MoveTo(row.Bounds.Center())
		tt.Advance(time.Second)
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if shown := ok && !tip.Offscreen; shown != (want != "") || shown && tip.Name != want {
			t.Errorf("%q tooltip = %q, shown=%v, want %q", label, tip.Name, shown, want)
		}
	}
	check("Overview", "")
	check(title, title)
	currentTitle = "Short"
	data.publish()
	tt.Frame()
	tt.Frame()
	check(currentTitle, "")
}

func TestSidebarHeadingIsNonInteractiveAndSkippedByTree(t *testing.T) {
	for _, guides := range []bool{false, true} {
		name := "default"
		if guides {
			name = "guides"
		}
		t.Run(name, func(t *testing.T) {
			openB := false
			selected := "home"
			selectedEvents := 0
			scroll := ui.NewScrollState()
			var data hostChanges
			tt := testkit.New(t, func() {
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					data.track()
					return []sidebar.SidebarNode{
						{ID: "p-core", Label: "Core UI", Heading: true},
						{ID: "home", Label: "Overview"},
						{ID: "p-ai", Label: "AI Workbench", Heading: true},
						{ID: "b", Label: "Conversation", Section: true, Selectable: true, Open: &openB, Children: []sidebar.SidebarNode{{ID: "chat", Label: "Chat"}}},
						{ID: "disabled-item", Label: "Disabled Row", Disabled: true},
					}
				}, sidebar.Options{
					SelectedID:     func() string { data.track(); return selected },
					TreeGuides:     guides,
					RevealSelected: true,
					Scroll:         scroll,
					OnSelect: func(id string) {
						defer data.refresh()
						selected = id
						selectedEvents++
					},
				}).Style(s.Width(260)).Style(s.Height(320))
			}, testkit.WithoutTheme(), testkit.WithSize(320, 360)).Tester
			tt.Frame()
			if !tt.HasText("Core UI") || !tt.HasText("AI Workbench") {
				t.Fatal("partition headings did not render")
			}
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Core UI"); ok {
				t.Fatal("partition heading should not be a tree item")
			}
			if _, ok := tt.AccessByRole(ui.RoleTreeItem, "AI Workbench"); ok {
				t.Fatal("second partition heading should not be a tree item")
			}
			// Clicking a heading produces zero selection callbacks.
			if rect, ok := tt.Find("AI Workbench"); !ok {
				t.Fatal("missing AI Workbench heading bounds")
			} else {
				tt.ClickAt(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
			}
			if selected != "home" || selectedEvents != 0 {
				t.Fatalf("clicking heading changed selection: selected=%q events=%d", selected, selectedEvents)
			}

			// Arrow-down from first destination row skips the heading and lands on the next destination row.
			if err := tt.Click("Overview"); err != nil {
				t.Fatalf("click Overview: %v", err)
			}
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			rowB, ok := tt.AccessByRole(ui.RoleTreeItem, "Conversation")
			if !ok || !rowB.Focused {
				t.Fatalf("Down arrow did not skip heading to Conversation: row=%+v ok=%v", rowB, ok)
			}

			// Setting SelectedID to a heading ID does not mark it selected or scroll.
			selected = "p-ai"
			prevEvents := selectedEvents
			prevScroll := scroll.Y()
			data.publish()
			tt.Frame()
			if selectedEvents != prevEvents || scroll.Y() != prevScroll {
				t.Fatalf("selecting heading ID caused events=%d->%d scroll=%g->%g", prevEvents, selectedEvents, prevScroll, scroll.Y())
			}
		})
	}
}

func BenchmarkSidebarTreeGuides(b *testing.B) {
	groups := make([]sidebar.SidebarNode, 30)
	for i := range groups {
		group := &groups[i]
		group.ID = fmt.Sprint(i)
		group.Label = "Group"
		group.Expanded = true
		for j := range 9 {
			group.Children = append(group.Children, sidebar.SidebarNode{ID: fmt.Sprintf("%d-%d", i, j), Label: "Session"})
		}
	}
	tt := testkit.New(b, func() {
		sidebar.Sidebar(nil, groups, sidebar.Options{TreeGuides: true}).Style(s.Width(300)).Style(s.Height(600))
	}, testkit.WithoutTheme(), testkit.WithSize(800, 700)).Tester
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Frame()
	}
}

func TestSidebarTreeGuidesPruneReplacedSubtreesAndClearWhenDisabled(t *testing.T) {
	makeSubtree := func(prefix string, childID string) []sidebar.SidebarNode {
		return []sidebar.SidebarNode{
			{
				ID:       prefix + "-root",
				Label:    "Group",
				Expanded: true,
				Children: []sidebar.SidebarNode{
					{ID: childID, Label: "Selected Child"},
					{ID: prefix + "-other", Label: "Sibling"},
				},
			},
		}
	}

	childA := strings.Repeat("a", 4096)
	weakA := weak.Make(unsafe.StringData(childA))
	nodes := makeSubtree("g0", childA)
	selected := childA
	treeGuides := true

	var data hostChanges
	tt := testkit.New(t, func() {
		ui.DynamicOn(func() bool { data.track(); return treeGuides }, func(tg bool) {
			sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
				data.track()
				return nodes
			}, sidebar.Options{
				SelectedID: func() string { data.track(); return selected },
				TreeGuides: tg,
			}).Style(s.Width(280)).Style(s.Height(320))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(360, 400)).Tester
	tt.Frame()

	// Replace with an entirely new selected subtree; old childID must be pruned and GC'd.
	childA = ""
	childB := strings.Repeat("b", 4096)
	weakB := weak.Make(unsafe.StringData(childB))
	nodes = makeSubtree("g1", childB)
	selected = childB
	data.publish()
	tt.Frame()
	tt.Frame()

	for range 6 {
		runtime.GC()
		if weakA.Value() == nil {
			break
		}
	}
	if weakA.Value() != nil {
		t.Fatal("replaced subtree childID remained retained by sidebar tree-guide animation state")
	}

	// Disabling TreeGuides on the same mounted Sidebar root must clear active guide maps too.
	childB = ""
	nodes = []sidebar.SidebarNode{{ID: "flat", Label: "Flat"}}
	selected = "flat"
	treeGuides = false
	data.publish()
	tt.Frame()
	tt.Frame()

	for range 6 {
		runtime.GC()
		if weakB.Value() == nil {
			break
		}
	}
	if weakB.Value() != nil {
		t.Fatal("disabling TreeGuides failed to release retained tree-guide animation state")
	}

	// Repeatedly replacing selected subtrees on one Sidebar root must keep frame allocations bounded.
	treeGuides = true
	nodes = makeSubtree("s0", "s0-c")
	selected = "s0-c"
	data.publish()
	tt.Frame()
	tt.Frame()
	baseAllocs := testing.AllocsPerRun(10, func() { tt.Frame() })

	for i := 1; i <= 80; i++ {
		prefix := fmt.Sprintf("sub-%d", i)
		cid := fmt.Sprintf("sub-%d-leaf", i)
		nodes = makeSubtree(prefix, cid)
		selected = cid
		data.publish()
		tt.Frame()
	}
	tt.Frame()
	afterAllocs := testing.AllocsPerRun(10, func() { tt.Frame() })
	if afterAllocs > baseAllocs+20 {
		t.Fatalf("warm-frame allocations grew with replaced subtree history: base=%.1f after=%.1f", baseAllocs, afterAllocs)
	}
}

func TestSidebarTreeGuidesDrawMiddleElbowWhenLastChildPositionedAboveViewport(t *testing.T) {
	children := make([]sidebar.SidebarNode, 12)
	for i := range children {
		children[i] = sidebar.SidebarNode{
			ID:    fmt.Sprintf("c%d", i),
			Label: fmt.Sprintf("Child %d", i),
		}
	}
	nodes := []sidebar.SidebarNode{{
		ID:       "branch",
		Label:    "Branch",
		Expanded: true,
		Children: children,
	}}
	scroll := ui.NewScrollState()
	var canvasBg s.Color
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		canvasBg = theme.TokensOf().Peek().Surface.Canvas
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(canvasBg)).Children(func() {
			sidebar.Sidebar(nil, nodes, sidebar.Options{

				TreeGuides: true,
				Scroll:     scroll,
				Trailing: func(id string, row ui.Element) {
					if id == "c11" {
						// Position the last direct child above the normal stack so its center
						// falls above the scrolled viewport while middle children stay visible.
						row.Style(s.Position(s.Absolute), s.Top(0))
					}
				},
			}).Style(s.Width(260)).Style(s.Height(160))
		})
	}, testkit.WithoutTheme(), testkit.WithSize(300, 200), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	// Scroll down so the branch header and top-pinned c11 are above the viewport, while c6 is visible.
	scroll.ScrollTo(0, 180)
	tt.Frame()
	tt.Frame()

	c6, ok := tt.AccessByRole(ui.RoleTreeItem, "Child 6")
	if !ok || c6.Bounds.H <= 0 {
		t.Fatalf("missing visible middle child c6: %+v ok=%v", c6, ok)
	}

	img := tt.Image()
	bg := color.NRGBAModel.Convert(color.RGBA{R: canvasBg.R, G: canvasBg.G, B: canvasBg.B, A: canvasBg.A}).(color.NRGBA)
	cy := int(c6.Bounds.Y + c6.Bounds.H/2)
	if color.NRGBAModel.Convert(img.At(int(c6.Bounds.X)+14, cy-6)) == bg {
		t.Error("missing trunk above middle elbow")
	}
	// Elbow runs horizontally from trunk (x ~ 14) to child marker inset (x ~ 32) at cy.
	foundElbow := false
	for x := int(c6.Bounds.X) + 16; x <= int(c6.Bounds.X)+30; x++ {
		for y := cy - 1; y <= cy+1; y++ {
			px := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if px.R != bg.R || px.G != bg.G || px.B != bg.B {
				foundElbow = true
				break
			}
		}
		if foundElbow {
			break
		}
	}
	if !foundElbow {
		t.Fatalf("expected middle child c6 elbow to paint when last child is above viewport (c6=%+v)", c6.Bounds)
	}
}

func TestSidebarRevealsFocusedDisclosure(t *testing.T) {
	nodes := []sidebar.SidebarNode{{ID: "start", Label: "Start"}}
	for i := range 7 {
		nodes = append(nodes, sidebar.SidebarNode{ID: fmt.Sprint(i), Label: fmt.Sprintf("Group %d", i), Children: []sidebar.SidebarNode{{ID: fmt.Sprintf("leaf%d", i), Label: "Child"}}})
	}
	h := testkit.New(t, func() {
		sidebar.Sidebar(nil, func() []sidebar.SidebarNode { return nodes }, sidebar.Options{}).Style(s.Size(240, 140))
	}, testkit.WithSize(240, 300))
	h.MustFocus("Start")
	h.Key(0, ui.KeyEnd)
	h.SettleFrames(3)
	if r := h.MustAccessByRole(ui.RoleTreeItem, "Group 6"); !r.Focused || r.Offscreen || r.Bounds.H < r.UnclippedBounds.H {
		t.Fatalf("last disclosure not in view with focus: %v", r)
	}
}
