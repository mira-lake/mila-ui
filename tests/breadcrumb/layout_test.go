package breadcrumb_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestBreadcrumbMenuTargetsInVeryNarrowHost(t *testing.T) {
	const destination = "https://example.com/a%2Fb?q=c%20d"
	longLabel := strings.Repeat("Long location name ", 20)
	items := []breadcrumb.BreadcrumbItem{
		{ID: "home", Label: "Home", Icon: icons.House()},
		{ID: "branch", Label: longLabel, Icon: icons.BookOpen(), Children: []breadcrumb.BreadcrumbItem{
			{ID: "destination", Label: "Destination", URL: destination},
		}},
		{ID: "plain", Label: "Plain"},
		{ID: "current", Label: "Current", Icon: icons.BookOpen()},
	}
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, width := range []float32{12, 28, 42} {
			for _, folded := range []bool{false, true} {
				t.Run(fmt.Sprintf("%v/%g/folded=%t", direction, width, folded), func(t *testing.T) {
					options := breadcrumb.BreadcrumbOptions{}
					label := longLabel
					if folded {
						options.MaxItems = 3
						label = "更多层级"
					}
					tt := ui.NewTester(func(c *ui.Context) {
						ui.Column(c).Width(width).MarginX(20).Children(func() {
							breadcrumb.Breadcrumb(c, items, options)
						})
					}, 640, 480)
					tt.SetDirection(direction)
					nav, _ := tt.AccessByRole(ui.RoleNavigation, "")
					trigger, ok := tt.AccessByRole(ui.RoleMenuButton, label)
					const tolerance = .01
					b := trigger.Bounds
					if !ok || b.H != 28 || b.W <= 0 || b.X < nav.Bounds.X-tolerance ||
						b.X+b.W > nav.Bounds.X+width+tolerance || (folded && b.W != min(width, 28)) {
						t.Fatalf("menu target %+v extends beyond navigation %v or lost its target size", b, nav.Bounds)
					}
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
					if folded {
						if err := tt.Click(longLabel); err != nil {
							t.Fatal(err)
						}
					}
					if err := tt.Click("Destination"); err != nil {
						t.Fatal(err)
					}
					if got := tt.OpenedURLs(); len(got) != 1 || got[0] != destination {
						t.Fatalf("narrow path dispatched %v", got)
					}
				})
			}
		}
	}
}
