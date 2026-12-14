package sidebar_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTopSectionBrandBarRestrictedToActiveExpandedGroup(t *testing.T) {
	nodes := []sidebar.SidebarNode{
		{ID: "active-group", Label: "Active Group", Section: true, Expanded: true, Children: []sidebar.SidebarNode{
			{ID: "item-1", Label: "Item 1"},
		}},
		{ID: "collapsed-group", Label: "Collapsed Group", Section: true, Expanded: false, Children: []sidebar.SidebarNode{
			{ID: "item-2", Label: "Item 2"},
		}},
		{ID: "inactive-group", Label: "Inactive Group", Section: true, Expanded: true, Children: []sidebar.SidebarNode{
			{ID: "item-3", Label: "Item 3"},
		}},
	}
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tok := app.Tokens()

	tt := testkit.New(t, func() {
		theme.AdoptAppearance(app)
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)).Children(func() {
			sidebar.Sidebar(nil, nodes, sidebar.Options{
				SelectedID: prop.Str("item-1"),
			})
		})
	}, testkit.WithoutTheme(), testkit.WithSize(260, 320), testkit.WithReduceMotion(true)).Tester
	tt.Frame()

	brandRGBA := color.RGBA{R: tok.Brand.Primary.R, G: tok.Brand.Primary.G, B: tok.Brand.Primary.B, A: 255}
	mutedRGBA := color.RGBA{R: tok.Text.Muted.R, G: tok.Text.Muted.G, B: tok.Text.Muted.B, A: 255}
	img := tt.Image()

	sampleBar := func(label string) color.RGBA {
		row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
		if !ok {
			t.Fatalf("missing row %q", label)
		}
		return img.RGBAAt(int(row.Bounds.X+13), int(row.Bounds.Y+row.Bounds.H/2))
	}

	if got := sampleBar("Active Group"); got != brandRGBA {
		t.Fatalf("active expanded section bar = %v, want brand %v", got, brandRGBA)
	}
	if got := sampleBar("Collapsed Group"); got != mutedRGBA {
		t.Fatalf("collapsed section bar = %v, want muted %v", got, mutedRGBA)
	}
	if got := sampleBar("Inactive Group"); got != mutedRGBA {
		t.Fatalf("inactive section bar = %v, want muted %v", got, mutedRGBA)
	}
}
