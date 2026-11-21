package breadcrumb_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBreadcrumbFacesShareHoverPressAndOpenFeedback(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("dark=%t/direction=%v", dark, direction), func(t *testing.T) {
				disabled := false
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Fill().Padding(16).Children(func() {
						breadcrumb.Breadcrumb(c, []breadcrumb.BreadcrumbItem{
							{ID: "home", Label: "Home", URL: "https://example.com/home", Icon: icons.House()},
							{ID: "menu", Label: "Locations", Children: []breadcrumb.BreadcrumbItem{{ID: "docs", Label: "Docs", URL: "/docs"}}},
							{ID: "plain", Label: "Plain"},
							{ID: "current", Label: "Current"},
						}, breadcrumb.BreadcrumbOptions{Disabled: disabled})
					})
				}, 640, 300)
				tt.SetDirection(direction)
				face := func(role ui.Role, label string) (ui.Rect, color.RGBA) {
					t.Helper()
					a, ok := tt.AccessByRole(role, label)
					if !ok {
						t.Fatalf("missing %s", label)
					}
					return a.Bounds, tt.Image().RGBAAt(int(a.Bounds.X+2), int(a.Bounds.Y+a.Bounds.H/2))
				}
				var hover color.RGBA
				for _, item := range []struct {
					role  ui.Role
					label string
				}{{ui.RoleLink, "Home"}, {ui.RoleMenuButton, "Locations"}} {
					tt.Move(620, 280)
					bounds, rest := face(item.role, item.label)
					if bounds.H != 28 {
						t.Fatalf("%s target height = %v", item.label, bounds.H)
					}
					x, y := bounds.X+2, bounds.Y+bounds.H/2
					tt.Move(x, y)
					after, hot := face(item.role, item.label)
					if after != bounds || hot == rest || (hover != (color.RGBA{}) && hot != hover) {
						t.Fatalf("%s: inconsistent hover or shifted target", item.label)
					}
					hover = hot
					tt.Press(x, y)
					_, pressed := face(item.role, item.label)
					if (item.role == ui.RoleLink && pressed == hot) || len(tt.OpenedURLs()) != 0 {
						t.Fatalf("%s press: hover=%v pressed=%v URLs=%v", item.label, hot, pressed, tt.OpenedURLs())
					}
					// Native menu triggers open on pointer down instead of holding a press face.
					if item.role == ui.RoleMenuButton && !tt.HasText("Docs") {
						t.Fatal("menu pointer down did not open destinations")
					}
					tt.CancelPress()
					tt.Key(0, ui.KeyEscape)
				}
				if err := tt.Click("Locations"); err != nil {
					t.Fatal(err)
				}
				tt.Move(620, 280)
				_, open := face(ui.RoleMenuButton, "Locations")
				// Allow a 2-LSB margin for the open popup's V3 floating drop-shadow tail
				// extending upward across the trigger gap in RTL while verifying the
				// open trigger retains its hover fill rather than reverting to rest.
				if !closeRGB(open, hover, 2) || !tt.HasText("Docs") {
					t.Fatalf("open menu lost its trigger feedback when pointer left: open=%v hover=%v", open, hover)
				}
				tt.Key(0, ui.KeyEscape)
				for _, label := range []string{"Plain", "Current"} {
					tt.Move(620, 280)
					bounds, rest := face(ui.RoleGroup, label)
					tt.Move(bounds.X+2, bounds.Y+bounds.H/2)
					_, hot := face(ui.RoleGroup, label)
					if hot != rest {
						t.Fatalf("%s acquired interactive hover", label)
					}
				}
				disabled = true
				tt.Frame()
				tt.Move(620, 280)
				bounds, rest := face(ui.RoleLink, "Home")
				tt.Move(bounds.X+2, bounds.Y+bounds.H/2)
				_, hot := face(ui.RoleLink, "Home")
				if hot != rest {
					t.Fatal("disabled link retained hover feedback")
				}
			})
		}
	}
}

func TestBreadcrumbPaddedLinkUsesNativeKeyboardAndCurrentRouter(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.TransitionNone
	target := "/original"
	tt := ui.NewTester(func(c *ui.Context) {
		router.View(c, func(*ui.Route) {
			ui.Column(c).Fill().Padding(16).Children(func() {
				breadcrumb.Breadcrumb(c, []breadcrumb.BreadcrumbItem{
					{ID: "home", Label: "Home", URL: target, Icon: icons.House()},
					{ID: "current", Label: "Current"},
				}, breadcrumb.BreadcrumbOptions{})
				ui.Button(c, "Next")
			})
		})
	}, 390, 300)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Home") {
		t.Fatal("ancestor is not a native Tab stop")
	}
	tt.Key(0, ui.KeySpace)
	if router.Path() != "/start" {
		t.Fatal("Space activated link")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("current page acquired a Tab stop")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	target = "/replacement?q=a%2Fb"
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if router.Location() != target || len(tt.OpenedURLs()) != 0 {
		t.Fatal("Enter did not dispatch current host destination through Router")
	}
	router.Back()
	if router.Path() != "/start" || router.CanGoBack() {
		t.Fatal("link dispatched more than once")
	}
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RoleLink, "Home")
	tt.ClickAt(a.Bounds.X+2, a.Bounds.Y+a.Bounds.H/2)
	if router.Location() != target {
		t.Fatal("link padding is outside the navigation target")
	}
}

func closeRGB(a, b color.RGBA, tol int) bool {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol && a.A == b.A
}
