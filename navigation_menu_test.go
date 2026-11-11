package mila_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
	"testing"
)

func TestNavigationMenuNativeDisclosureFocusAndIndependentSelection(t *testing.T) {
	for _, accordion := range []bool{false, true} {
		t.Run(fmt.Sprint(accordion), func(t *testing.T) {
			nodes := []mila.NavigationNode{{ID: "a", Label: "Project A", Expanded: true, Children: []mila.NavigationNode{{ID: "a1", Label: "Session A"}}}, {ID: "b", Label: "Project B", Children: []mila.NavigationNode{{ID: "b1", Label: "Session B"}}}}
			selected := "a1"
			calls := 0
			tt := ui.NewTester(func(c *ui.Context) {
				mila.NavigationMenu(c, nodes, mila.NavigationMenuOptions{Label: "Projects", SelectedID: selected, Accordion: accordion, OnSelect: func(id string) { selected = id; calls++ }}).Width(280).Height(360)
			}, 390, 440)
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
			tt.Frame()
			tt.Key(0, ui.KeyRight)
			if !nodes[0].Expanded || nodes[1].Expanded == accordion {
				t.Fatal("keyboard disclosure disagrees with pointer policy")
			}
		})
	}
}
func TestNavigationMenuRowActionsAndContextRetainOriginalID(t *testing.T) {
	nodes := []mila.NavigationNode{{ID: "p", Label: "Project", Expanded: true, Children: []mila.NavigationNode{{ID: "a", Label: "Same title", Icon: icons.Bot()}, {ID: "b", Label: "Another", Status: "Unread"}}}}
	current, last := "a", ""
	menu := new(mila.ObjectMenuState)
	tt := ui.NewTester(func(c *ui.Context) {
		mila.NavigationMenu(c, nodes, mila.NavigationMenuOptions{SelectedID: current, OnSelect: func(id string) { current = id }, Trailing: func(c *ui.Context, id string, row ui.Element) {
			if id == "b" {
				mila.ObjectMenu(c, menu, mila.ObjectMenuOptions{ObjectID: id, TriggerLabel: "Actions B", Title: "Another", Actions: []mila.ObjectAction{{ID: "pin", Label: "Pin B", Invoke: func(original string) { last = original }}}}, row)
			}
		}}).Width(300).Height(320)
	}, 390, 400)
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
	tt.RightClickAt(row.Bounds.X+70, row.Bounds.Y+20)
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
func TestNavigationMenuWidthsFooterDisabledAndIdentity(t *testing.T) {
	for _, width := range []int{230, 390, 1440} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprint(width, dark), func(t *testing.T) {
				nodes := []mila.NavigationNode{{ID: "one", Label: "Very long destination title 目的地目的地目的地", Badge: "12"}, {ID: "off", Label: "Unavailable", Disabled: true}, {ID: "empty", Label: "Empty project", Children: []mila.NavigationNode{}}}
				for i := 0; i < 30; i++ {
					nodes = append(nodes, mila.NavigationNode{ID: fmt.Sprint(i), Label: fmt.Sprintf("Resource %02d", i)})
				}
				selected := "one"
				disabled := false
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(mila.Theme(dark))
					mila.NavigationMenu(c, nodes, mila.NavigationMenuOptions{Label: "Navigation", SelectedID: selected, Disabled: disabled, Header: func(c *ui.Context) { ui.Text(c, "Header") }, Footer: func(c *ui.Context) { ui.Button(c, "Footer") }, OnSelect: func(id string) { selected = id }}).Width(min(float32(width), 320)).Height(300)
				}, width, 400)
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
				tt.ClickAt(first.Bounds.X+50, first.Bounds.Y+20)
				tt.Key(0, ui.KeyEnd)
				if selected != "one" || !tt.Focused("Resource 29") {
					t.Fatal("End selected or did not move focus")
				}
				tt.Key(0, ui.KeySpace)
				if selected != "29" {
					t.Fatal("space did not activate revealed target")
				}
				footer2, _ := tt.Find("Footer")
				if footer2 != footer {
					t.Fatal("footer scrolled with rows")
				}
				disabled = true
				tt.Frame()
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyEnter)
				if selected != "29" {
					t.Fatal("disabled pane activated")
				}
			})
		}
	}
}
func BenchmarkNavigationMenuExpanded(b *testing.B) {
	for _, count := range []int{30, 300} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			nodes := make([]mila.NavigationNode, count)
			for i := range nodes {
				nodes[i] = mila.NavigationNode{ID: fmt.Sprint(i), Label: "Session"}
			}
			tt := ui.NewTester(func(c *ui.Context) {
				mila.NavigationMenu(c, nodes, mila.NavigationMenuOptions{Label: "Sessions"}).Width(300).Height(600)
			}, 390, 700)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func TestNavigationMenuRTLAndReorderedOriginalNodes(t *testing.T) {
	nodes := []mila.NavigationNode{{ID: "branch", Label: "Branch", Children: []mila.NavigationNode{{ID: "one", Label: "Same"}, {ID: "two", Label: "Same"}}}}
	selected := "one"
	tt := ui.NewTester(func(c *ui.Context) {
		mila.NavigationMenu(c, nodes, mila.NavigationMenuOptions{SelectedID: selected, OnSelect: func(id string) { selected = id }}).Width(300).Height(360)
	}, 390, 440)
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
	tt.Frame()
	if selected != "two" || !nodes[0].Expanded {
		t.Fatal("reorder lost supplied identity or expansion")
	}
}

func TestNavigationMenuDisabledBranchBlocksDescendantsAndActions(t *testing.T) {
	nodes := []mila.NavigationNode{{ID: "off", Label: "Disabled project", Disabled: true, Expanded: true, Children: []mila.NavigationNode{{ID: "child", Label: "Child"}}}}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		mila.NavigationMenu(c, nodes, mila.NavigationMenuOptions{OnSelect: func(string) { calls++ }, Trailing: func(c *ui.Context, id string, row ui.Element) { ui.Button(c, "Action "+id).OnClick(func() { calls++ }) }}).Width(300).Height(300)
	}, 390, 400)
	tt.Click("Child")
	tt.Click("Action child")
	tt.Click("Disabled project")
	if calls != 0 || !nodes[0].Expanded {
		t.Fatal("disabled branch let child navigate, act or disclose")
	}
}

func TestNavigationMenuHeaderTogglePreservesTreeFocus(t *testing.T) {
	nodes := []mila.NavigationNode{{ID: "p", Label: "Project", Expanded: true, Children: []mila.NavigationNode{{ID: "one", Label: "First"}, {ID: "two", Label: "Second"}}}}
	selected := "one"
	showHeader, showFooter := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		var header, footer func(*ui.Context)
		if showHeader {
			header = func(c *ui.Context) { ui.Text(c, "Workspace") }
		}
		if showFooter {
			footer = func(c *ui.Context) { ui.Text(c, "Account") }
		}
		mila.NavigationMenu(c, nodes, mila.NavigationMenuOptions{
			Label: "Projects", SelectedID: selected, Header: header, Footer: footer,
			OnSelect: func(id string) { selected = id },
		}).Width(280).Height(360)
	}, 360, 440)
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("First") {
		t.Fatal("initial focus failed")
	}
	showHeader, showFooter = true, true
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
