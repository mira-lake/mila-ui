package breadcrumb_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func motionPending(h *testkit.Harness) bool {
	return h.FrameRequested() || h.Animating() || h.Timers() > 0
}

func TestBreadcrumbCurrentLinksDisabledAndWrapping(t *testing.T) {
	for _, width := range []float32{180, 390, 1440} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
			disabled := ui.NewSignal(false)
			items := []breadcrumb.Item{
				{ID: "home", Label: "Home", URL: "https://example.com/home", Icon: icons.House()},
				{ID: "long", Label: strings.Repeat("原始层级位置", 8), URL: "https://example.com/long"},
				{ID: "current", Label: "Current", URL: "https://example.com/never", Children: []breadcrumb.Item{{ID: "no", Label: "Never", URL: "https://example.com/no"}}},
			}
			rev := ui.NewSignal(0)
			bump := func() { rev.Set(rev.Peek() + 1) }

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					breadcrumb.Breadcrumb(func() []breadcrumb.Item { rev.Get(); return items }, breadcrumb.Options{
						Separator:    "·",
						DisabledFunc: disabled.Get,
					})
					ui.Button("Next")
				})
			}, testkit.WithSize(width, 520), testkit.WithMode(mode))

			h.MustAccessByRole(ui.RoleNavigation, "页面路径")
			a := h.MustAccessByRole(ui.RoleGroup, "Current")
			if a.Current != ui.CurrentPage || a.Focusable || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width {
				t.Fatalf("current semantics/bounds: %+v", a)
			}
			link := h.MustAccessByRole(ui.RoleLink, items[1].Label)
			if link.Bounds.X < 0 || link.Bounds.X+link.Bounds.W > width {
				t.Fatalf("long path overflow at %v: %+v", width, link)
			}
			if err := h.Click("Home"); err != nil {
				t.Fatal(err)
			}
			if err := h.Click("Current"); err != nil {
				t.Fatal(err)
			}
			if urls := h.OpenedURLs(); len(urls) != 1 || urls[0] != items[0].URL {
				t.Fatal("render/current page navigated or ancestor target changed")
			}
			disabled.Set(true)
			h.Frame()
			_ = h.Click("Home")
			h.Key(0, ui.KeyEnter)
			if len(h.OpenedURLs()) != 1 {
				t.Fatal("disabled path navigated")
			}
			disabled.Set(false)
			items[0].Disabled = true
			bump()
			h.Frame()
			_ = h.Click("Home")
			if len(h.OpenedURLs()) != 1 {
				t.Fatal("disabled ancestor navigated")
			}
			h.SetDirection(ui.RightToLeft)
			a = h.MustAccessByRole(ui.RoleGroup, "Current")
			if a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width {
				t.Fatal("RTL current page overflow")
			}
		}
	}
}

func TestBreadcrumbDropdownKeyboardReplacementAndRouter(t *testing.T) {
	router := ui.NewRouter("/")
	router.Transition = ui.PageNone
	target := ui.NewSignal("/docs/original")
	itemsFn := func() []breadcrumb.Item {
		return []breadcrumb.Item{
			{ID: "home", Label: "Home", URL: "/"},
			{ID: "section", Label: "Components", Children: []breadcrumb.Item{
				{ID: "disabled", Label: "Unavailable", URL: "/never", Disabled: true},
				{ID: "docs", Label: "Documentation", URL: target.Get()},
			}},
			{ID: "current", Label: "Current"},
		}
	}
	h := testkit.New(t, func() {
		router.View(func(r *ui.Route) {
			if r.Path() == "/" {
				breadcrumb.Breadcrumb(itemsFn, breadcrumb.Options{Router: router})
			} else {
				ui.Text(r.Path())
			}
		})
	}, testkit.WithSize(390, 340))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Components") {
		t.Fatal("native Tab order")
	}
	h.Key(0, ui.KeyEnter)
	if !h.HasText("Documentation") || router.Path() != "/" {
		t.Fatal("opening menu navigated")
	}
	h.Key(0, ui.KeyEscape)
	if h.HasText("Documentation") || !h.Focused("Components") {
		t.Fatal("Escape did not return focus")
	}
	target.Set("/docs/replaced")
	h.Frame()
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if router.Path() != target.Peek() || len(h.OpenedURLs()) != 0 {
		t.Fatalf("menu bypassed Router or used stale target: %q", router.Path())
	}
}

func TestBreadcrumbFoldKeepsAncestorsAndNativeDismissal(t *testing.T) {
	for _, width := range []float32{390, 1440} {
		items := []breadcrumb.Item{
			{ID: "home", Label: "Home", URL: "https://example.com/home"},
			{ID: "folded", Label: "Workspace", URL: "https://example.com/workspace"},
			{ID: "design", Label: "Design", URL: "https://example.com/design", Disabled: true},
			{ID: "components", Label: "Components", URL: "https://example.com/components"},
			{ID: "current", Label: "Current"},
		}
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				breadcrumb.Breadcrumb(items, breadcrumb.Options{MaxItems: 3, DisabledFunc: disabled.Get})
				ui.Button("Outside").Style(s.MarginTop(220))
			})
		}, testkit.WithSize(width, 400))
		if h.HasText("Workspace") || h.HasText("Components") {
			t.Fatal("folded ancestors still visible")
		}
		if err := h.Click("更多层级"); err != nil {
			t.Fatal(err)
		}
		workspace := h.MustAccessByRole(ui.RoleMenuItem, "Workspace")
		design := h.MustAccessByRole(ui.RoleMenuItem, "Design")
		components := h.MustAccessByRole(ui.RoleMenuItem, "Components")
		if workspace.Bounds.Y >= design.Bounds.Y || design.Bounds.Y >= components.Bounds.Y || !design.Disabled {
			t.Fatal("fold lost original order or disabled state")
		}
		_ = h.Click("Design")
		if len(h.OpenedURLs()) != 0 {
			t.Fatal("disabled folded item navigated")
		}
		h.Key(0, ui.KeyEscape)
		if h.HasText("Workspace") {
			t.Fatal("Escape left folded popup")
		}
		_ = h.Click("更多层级")
		_ = h.Click("Workspace")
		if urls := h.OpenedURLs(); len(urls) != 1 || urls[0] != items[1].URL || h.HasText("Workspace") {
			t.Fatal("folded selection lost URL or stayed open")
		}
		_ = h.Click("更多层级")
		if err := h.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		if h.HasText("Workspace") {
			t.Fatal("outside dismissal")
		}
		_ = h.Click("更多层级")
		disabled.Set(true)
		h.Frame()
		if h.HasText("Workspace") {
			t.Fatal("disabled path retained popup")
		}
		h.Advance(time.Second)
		h.AssertBudget("idle breadcrumb", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			h.Advance(time.Second)
		})
		if motionPending(h) {
			t.Fatal("idle breadcrumb kept scheduling frames")
		}
	}
}

func TestBreadcrumbExclusiveMenusAndLiveDestinationData(t *testing.T) {
	disabled := ui.NewSignal(false)
	target := ui.NewSignal("https://example.com/original")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			breadcrumb.Breadcrumb(func() []breadcrumb.Item {
				return []breadcrumb.Item{
					{ID: "first", Label: "First", Children: []breadcrumb.Item{{ID: "one", Label: "First destination", URL: "https://example.com/one"}}},
					{ID: "second", Label: "Second", Children: []breadcrumb.Item{{ID: "nested", Label: "Nested", Children: []breadcrumb.Item{{ID: "two", Label: "Second destination", URL: target.Get(), Disabled: disabled.Get()}}}}},
					{ID: "current", Label: "Current"},
				}
			}, breadcrumb.Options{})
		})
	}, testkit.WithSize(390, 360))
	if err := h.Click("First"); err != nil {
		t.Fatal(err)
	}
	if !h.HasText("First destination") {
		t.Fatal("first menu did not open")
	}
	if err := h.Click("Second"); err != nil {
		t.Fatal(err)
	}
	h.Advance(time.Millisecond)
	if h.HasText("First destination") || !h.HasText("Nested") {
		t.Fatal("two path menus remained open")
	}
	h.Key(0, ui.KeyEscape)
	if !h.Focused("Second") || h.HasText("Nested") {
		t.Fatal("switch lost surviving opener")
	}
	_ = h.Click("Second")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	if !h.HasText("Second destination") {
		t.Fatal("native submenu unavailable")
	}
	target.Set("https://example.com/replaced")
	disabled.Set(true)
	h.Frame()
	disRow := h.MustAccessByRole(ui.RoleMenuItem, "Second destination")
	h.ClickAt(ui.Point{X: disRow.Bounds.X + disRow.Bounds.W/2, Y: disRow.Bounds.Y + disRow.Bounds.H/2})
	if len(h.OpenedURLs()) != 0 {
		t.Fatal("newly disabled menu destination navigated")
	}
	disabled.Set(false)
	h.Frame()
	if err := h.Click("Second destination"); err != nil {
		t.Fatal(err)
	}
	if got := h.OpenedURLs(); len(got) != 1 || got[0] != target.Peek() {
		t.Fatal("submenu dispatched stale destination")
	}
}

func TestBreadcrumbLongMenuTriggerStaysWithinHost(t *testing.T) {
	label := strings.Repeat("A long original ancestor ", 6)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			breadcrumb.Breadcrumb([]breadcrumb.Item{
				{ID: "menu", Label: label, Children: []breadcrumb.Item{{ID: "docs", Label: "Docs", URL: "https://example.com/docs"}}},
				{ID: "current", Label: "Current"},
			}, breadcrumb.Options{})
		})
	}, testkit.WithSize(180, 400))
	a := h.MustAccessByRole(ui.RoleMenuButton, label)
	if a.Bounds.X < 12 || a.Bounds.X+a.Bounds.W > 168 {
		t.Fatalf("long menu trigger escaped host: %+v", a)
	}
	if err := h.Click(label); err != nil {
		t.Fatal(err)
	}
	if !h.HasText("Docs") {
		t.Fatal("long trigger became unreachable")
	}
}
