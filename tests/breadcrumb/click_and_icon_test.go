package breadcrumb_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBreadcrumbRouterLinkRejectsMidPressTargetURLChange(t *testing.T) {
	itemsSig := ui.NewSignalFunc([]breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "/old"},
		{ID: "cur", Label: "Current"},
	}, nil)
	router := ui.NewRouter("/start")
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			breadcrumb.Breadcrumb(itemsSig.Get, breadcrumb.Options{
				Router: router,
			})
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()

	pt := tt.MustFind("Home").Center()
	tt.Press(pt, 0)
	itemsSig.Set([]breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "/new"},
		{ID: "cur", Label: "Current"},
	})
	tt.Frame()
	tt.Release(pt)
	tt.Frame()

	if router.Location() == "/new" {
		t.Fatalf("releasing a press started on /old navigated to changed destination %q", router.Location())
	}
}

func TestBreadcrumbNativeLinkHoverUpdatesIconInk(t *testing.T) {
	items := []breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "https://example.com/home", Icon: icons.House()},
		{ID: "cur", Label: "Current"},
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			breadcrumb.Breadcrumb(items, breadcrumb.Options{})
		})
	}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceLight))
	tt.Frame()

	link := tt.MustAccessByRole(ui.RoleLink, "Home")
	before := tt.Image()
	x0, y0 := int(link.Bounds.X+6), int(link.Bounds.Y+4)
	x1, y1 := int(link.Bounds.X+24), int(link.Bounds.Y+link.Bounds.H-4)

	tt.MoveTo(ui.Point{X: link.Bounds.X + link.Bounds.W/2, Y: link.Bounds.Y + link.Bounds.H/2})
	tt.Frame()
	after := tt.Image()

	darkBefore, darkAfter := 255*3, 255*3
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			cb := before.RGBAAt(x, y)
			if sum := int(cb.R) + int(cb.G) + int(cb.B); sum < darkBefore {
				darkBefore = sum
			}
			ca := after.RGBAAt(x, y)
			if sum := int(ca.R) + int(ca.G) + int(ca.B); sum < darkAfter {
				darkAfter = sum
			}
		}
	}
	if darkAfter >= darkBefore-15 {
		t.Fatalf("native link icon ink did not darken to primary on hover: darkBefore=%d darkAfter=%d", darkBefore, darkAfter)
	}
}

func TestBreadcrumbOverflowMenuCompetingPressAllowsImmediateEnterAndReopen(t *testing.T) {
	items := []breadcrumb.Item{
		{ID: "root", Label: "Root", URL: "/root"},
		{ID: "alpha", Label: "Alpha", URL: "/alpha"},
		{ID: "beta", Label: "Beta", URL: "/beta"},
		{ID: "gamma", Label: "Gamma", URL: "/gamma"},
		{ID: "cur", Label: "Current"},
	}
	router := ui.NewRouter("/start")
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			breadcrumb.Breadcrumb(items, breadcrumb.Options{
				Router:   router,
				MaxItems: 3,
			})
		})
	}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	openMenu := func() (ui.Point, ui.Point) {
		t.Helper()
		trigger, ok := tt.AccessByRole(ui.RoleMenuButton, "More ancestors")
		if !ok {
			t.Fatalf("overflow trigger not found; texts=%v", tt.Texts())
		}
		tt.ClickAt(trigger.Bounds.Center())
		tt.Frame()
		alpha, ok := tt.AccessByRole(ui.RoleMenuItem, "Alpha")
		if !ok {
			t.Fatalf("Alpha menu item not found; texts=%v", tt.Texts())
		}
		beta, ok := tt.AccessByRole(ui.RoleMenuItem, "Beta")
		if !ok {
			t.Fatalf("Beta menu item not found; texts=%v", tt.Texts())
		}
		return alpha.Bounds.Center(), beta.Bounds.Center()
	}

	// 1. Left-press Alpha, right-press Beta (capture steal), release Left on Alpha:
	// must NOT navigate, and immediate keyboard Enter queued before Release's own
	// c.Post cleanup runs must still activate Alpha.
	pAlpha, pBeta := openMenu()
	tt.Press(pAlpha, 0)
	tt.PressButton(pBeta, 1, 1)
	var locBeforeEnter string
	ctx.Post(func() {
		locBeforeEnter = router.Location()
		tt.Key(0, ui.KeyEnter)
	})
	tt.Release(pAlpha)
	tt.ReleaseButton(pBeta, 1)
	if locBeforeEnter != "/start" {
		t.Fatalf("competing secondary press hijack navigated to %q", locBeforeEnter)
	}
	if router.Location() != "/alpha" {
		t.Fatalf("immediate Enter before Post cleanup did not navigate to /alpha: got %q", router.Location())
	}

	// 2. Reopen menu after competing press steal before Release's Post cleanup:
	// stale block state must not leak into the reopened panel.
	pAlpha, pBeta = openMenu()
	tt.Press(pAlpha, 0)
	tt.PressButton(pBeta, 1, 1)
	ctx.Post(func() {
		tt.Key(0, ui.KeyEscape)
		trigger, ok := tt.AccessByRole(ui.RoleMenuButton, "More ancestors")
		if !ok {
			return
		}
		tt.ClickAt(trigger.Bounds.Center())
		beta, ok := tt.AccessByRole(ui.RoleMenuItem, "Beta")
		if !ok {
			return
		}
		tt.ClickAt(beta.Bounds.Center())
	})
	tt.Release(pAlpha)
	tt.ReleaseButton(pBeta, 1)
	if router.Location() != "/beta" {
		t.Fatalf("reopened overflow menu failed to navigate to /beta: got %q", router.Location())
	}
}
