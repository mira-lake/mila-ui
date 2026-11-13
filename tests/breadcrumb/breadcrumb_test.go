package breadcrumb_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"testing"
	"time"
)

func TestBreadcrumbCurrentLinksDisabledAndWrapping(t *testing.T) {
	for _, width := range []int{180, 390, 1440} {
		for _, dark := range []bool{false, true} {
			disabled := false
			items := []breadcrumb.BreadcrumbItem{{ID: "home", Label: "Home", URL: "https://example.com/home", Icon: icons.House()}, {ID: "long", Label: strings.Repeat("原始层级位置", 8), URL: "https://example.com/long"}, {ID: "current", Label: "Current", URL: "https://example.com/never", Children: []breadcrumb.BreadcrumbItem{{ID: "no", Label: "Never", URL: "https://example.com/no"}}}}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(12).Children(func() {
					c.Key("path")
					breadcrumb.Breadcrumb(c, items, breadcrumb.BreadcrumbOptions{Separator: "·", Disabled: disabled})
					ui.Button(c, "Next")
				})
			}, width, 520)
			if _, ok := tt.AccessByRole(ui.RoleNavigation, "页面路径"); !ok {
				t.Fatal("missing native navigation landmark")
			}
			a, ok := tt.AccessByRole(ui.RoleGroup, "Current")
			if !ok || a.Current != ui.CurrentPage || a.Focusable || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) {
				t.Fatalf("current semantics/bounds: %+v", a)
			}
			link, ok := tt.AccessByRole(ui.RoleLink, items[1].Label)
			if !ok || link.Bounds.X < 0 || link.Bounds.X+link.Bounds.W > float32(width) {
				t.Fatalf("long path overflow at %d: %+v", width, link)
			}
			if err := tt.Click("Home"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Current"); err != nil {
				t.Fatal(err)
			}
			if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != items[0].URL {
				t.Fatal("render/current page navigated or ancestor target changed")
			}
			disabled = true
			tt.Frame()
			tt.Click("Home")
			tt.Key(0, ui.KeyEnter)
			if len(tt.OpenedURLs()) != 1 {
				t.Fatal("disabled path navigated")
			}
			disabled = false
			items[0].Disabled = true
			tt.Frame()
			tt.Click("Home")
			if len(tt.OpenedURLs()) != 1 {
				t.Fatal("disabled ancestor navigated")
			}
			tt.SetDirection(ui.RightToLeft)
			a, _ = tt.AccessByRole(ui.RoleGroup, "Current")
			if a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) {
				t.Fatal("RTL current page overflow")
			}
		}
	}
}

func TestBreadcrumbDropdownKeyboardReplacementAndRouter(t *testing.T) {
	router := ui.NewRouter("/")
	router.Transition = ui.TransitionNone
	target := "/docs/original"
	items := func() []breadcrumb.BreadcrumbItem {
		return []breadcrumb.BreadcrumbItem{{ID: "home", Label: "Home", URL: "/"}, {ID: "section", Label: "Components", Children: []breadcrumb.BreadcrumbItem{{ID: "disabled", Label: "Unavailable", URL: "/never", Disabled: true}, {ID: "docs", Label: "Documentation", URL: target}}}, {ID: "current", Label: "Current"}}
	}
	tt := ui.NewTester(func(c *ui.Context) {
		router.View(c, func(r *ui.Route) {
			if r.Path() == "/" {
				breadcrumb.Breadcrumb(c, items(), breadcrumb.BreadcrumbOptions{})
			} else {
				ui.Text(c, r.Path())
			}
		})
	}, 390, 340)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Components") {
		t.Fatal("native Tab order")
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Documentation") || router.Path() != "/" {
		t.Fatal("opening menu navigated")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Documentation") || !tt.Focused("Components") {
		t.Fatal("Escape did not return focus")
	}
	target = "/docs/replaced"
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if router.Path() != target || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("menu bypassed Router or used stale target: %q", router.Path())
	}
}

func TestBreadcrumbFoldKeepsAncestorsAndNativeDismissal(t *testing.T) {
	for _, width := range []int{390, 1440} {
		items := []breadcrumb.BreadcrumbItem{{ID: "home", Label: "Home", URL: "https://example.com/home"}, {ID: "folded", Label: "Workspace", URL: "https://example.com/workspace"}, {ID: "design", Label: "Design", URL: "https://example.com/design", Disabled: true}, {ID: "components", Label: "Components", URL: "https://example.com/components"}, {ID: "current", Label: "Current"}}
		disabled := false
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Fill().Padding(12).Children(func() {
				breadcrumb.Breadcrumb(c, items, breadcrumb.BreadcrumbOptions{MaxItems: 3, Disabled: disabled})
				ui.Button(c, "Outside").Margin(220, 0, 0, 0)
			})
		}, width, 400)
		if tt.HasText("Workspace") || tt.HasText("Components") {
			t.Fatal("folded ancestors still visible")
		}
		if err := tt.Click("更多层级"); err != nil {
			t.Fatal(err)
		}
		workspace, _ := tt.AccessByRole(ui.RoleMenuItem, "Workspace")
		design, _ := tt.AccessByRole(ui.RoleMenuItem, "Design")
		components, _ := tt.AccessByRole(ui.RoleMenuItem, "Components")
		if workspace.Bounds.Y >= design.Bounds.Y || design.Bounds.Y >= components.Bounds.Y || !design.Disabled {
			t.Fatal("fold lost original order or disabled state")
		}
		tt.Click("Design")
		if len(tt.OpenedURLs()) != 0 {
			t.Fatal("disabled folded item navigated")
		}
		tt.Key(0, ui.KeyEscape)
		if tt.HasText("Workspace") {
			t.Fatal("Escape left folded popup")
		}
		tt.Click("更多层级")
		tt.Click("Workspace")
		if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != items[1].URL || tt.HasText("Workspace") {
			t.Fatal("folded selection lost URL or stayed open")
		}
		tt.Click("更多层级")
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		if tt.HasText("Workspace") {
			t.Fatal("outside dismissal")
		}
		tt.Click("更多层级")
		disabled = true
		tt.Frame()
		if tt.HasText("Workspace") {
			t.Fatal("disabled path retained popup")
		}
		tt.Advance(time.Second)
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatal("idle breadcrumb rebuilds")
		}
	}
}

func TestBreadcrumbExclusiveMenusAndLiveDestinationData(t *testing.T) {
	disabled := false
	target := "https://example.com/original"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			breadcrumb.Breadcrumb(c, []breadcrumb.BreadcrumbItem{
				{ID: "first", Label: "First", Children: []breadcrumb.BreadcrumbItem{{ID: "one", Label: "First destination", URL: "https://example.com/one"}}},
				{ID: "second", Label: "Second", Children: []breadcrumb.BreadcrumbItem{{ID: "nested", Label: "Nested", Children: []breadcrumb.BreadcrumbItem{{ID: "two", Label: "Second destination", URL: target, Disabled: disabled}}}}},
				{ID: "current", Label: "Current"},
			}, breadcrumb.BreadcrumbOptions{})
		})
	}, 390, 360)
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("First destination") {
		t.Fatal("first menu did not open")
	}
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Millisecond)
	if tt.HasText("First destination") || !tt.HasText("Nested") {
		t.Fatal("two path menus remained open")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Second") || tt.HasText("Nested") {
		t.Fatal("switch lost surviving opener")
	}
	tt.Click("Second")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Second destination") {
		t.Fatal("native submenu unavailable")
	}
	target = "https://example.com/replaced"
	disabled = true
	tt.Frame()
	if err := tt.Click("Second destination"); err != nil {
		t.Fatal(err)
	}
	if len(tt.OpenedURLs()) != 0 {
		t.Fatal("newly disabled menu destination navigated")
	}
	disabled = false
	tt.Frame()
	if err := tt.Click("Second destination"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != target {
		t.Fatal("submenu dispatched stale destination")
	}
}

func TestBreadcrumbLongMenuTriggerStaysWithinHost(t *testing.T) {
	label := strings.Repeat("A long original ancestor ", 6)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			breadcrumb.Breadcrumb(c, []breadcrumb.BreadcrumbItem{{ID: "menu", Label: label, Children: []breadcrumb.BreadcrumbItem{{ID: "docs", Label: "Docs", URL: "https://example.com/docs"}}}, {ID: "current", Label: "Current"}}, breadcrumb.BreadcrumbOptions{})
		})
	}, 180, 400)
	a, ok := tt.AccessByRole(ui.RoleMenuButton, label)
	if !ok || a.Bounds.X < 12 || a.Bounds.X+a.Bounds.W > 168 {
		t.Fatalf("long menu trigger escaped host: %+v", a)
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Docs") {
		t.Fatal("long trigger became unreachable")
	}
}
