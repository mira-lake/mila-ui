package sidebar_test

import (
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSidebarSelectedPathFollowsHiddenDestinations(t *testing.T) {
	for _, style := range []struct {
		name   string
		guides bool
	}{{name: "plain"}, {name: "connected", guides: true}} {
		t.Run(style.name, func(t *testing.T) {
			icon := glyphForSidebar()
			groups := []sidebar.SidebarNode{
				{ID: "first", Label: "First", Icon: icon, Children: []sidebar.SidebarNode{{ID: "a", Label: "Alpha"}}},
				{ID: "second", Label: "Second", Icon: icon, Children: []sidebar.SidebarNode{{ID: "b", Label: "Beta"}}},
			}
			nodes := []sidebar.SidebarNode{{ID: "section", Label: "Files", Section: true, Expanded: true, Children: groups}}
			selected := ""
			appearance := theme.Theme(true)
			ink := theme.TokensFor(appearance).Text
			var data hostChanges
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(appearance)
				sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
					data.track()
					return nodes
				}, sidebar.Options{
					SelectedID: func() string { data.track(); return selected },
					TreeGuides: style.guides,
				}).Style(s.Width(320)).Style(s.Height(260))
			}, testkit.WithoutTheme(), testkit.WithSize(320, 260), testkit.WithReduceMotion(true)).Tester
			check := func(change, activeID string) {
				t.Helper()
				data.publish()
				tt.Frame()
				img := tt.Image()
				for _, group := range groups {
					title, ok := tt.Find(group.Label)
					if !ok {
						t.Fatalf("%s: missing branch %q", change, group.Label)
					}
					// Sample the solid center of the icon preceding the title.
					got := img.RGBAAt(int(title.X-8-theme.IconDefault/2), int(title.Y+title.H/2))
					want := ink.Secondary
					if group.ID == activeID {
						want = ink.Primary
					}
					if got.R != want.R || got.G != want.G || got.B != want.B {
						t.Fatalf("%s: branch %q icon = %v, want %v", change, group.ID, got, want)
					}
				}
			}

			check("empty selection", "")
			selected = "b"
			check("select Beta", "second")
			selected = "a"
			check("select Alpha", "first")
			groups[0].Children[0], groups[1].Children[0] = groups[1].Children[0], groups[0].Children[0]
			check("move selected leaf", "second")
			moved := &groups[1].Children[0]
			moved.OnActivate = func() {}
			check("turn leaf into command", "")
			moved.Children = []sidebar.SidebarNode{}
			check("turn command into branch", "")
			moved.Selectable = true
			check("make branch navigable", "second")

			for depth := 3; depth <= 40; depth++ {
				id := strconv.Itoa(depth)
				groups[1].Children = []sidebar.SidebarNode{{ID: id, Disabled: true, Children: groups[1].Children}}
				check("nest selected branch at depth "+id, "second")
			}
			groups[1].Children = groups[1].Children[:0]
			check("remove selected subtree", "")
		})
	}
}
