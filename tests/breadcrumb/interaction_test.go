package breadcrumb_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBreadcrumbFacesShareHoverPressAndOpenFeedback(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("mode=%s/direction=%v", mode, direction), func(t *testing.T) {
				disabled := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						breadcrumb.Breadcrumb([]breadcrumb.Item{
							{ID: "home", Label: "Home", URL: "https://example.com/home", Icon: icons.House()},
							{ID: "menu", Label: "Locations", Children: []breadcrumb.Item{{ID: "docs", Label: "Docs", URL: "/docs"}}},
							{ID: "plain", Label: "Plain"},
							{ID: "current", Label: "Current"},
						}, breadcrumb.Options{}).Disabled(disabled)
					})
				}, testkit.WithSize(640, 300), testkit.WithMode(mode))
				h.SetDirection(direction)
				face := func(role ui.AccessRole, label string) (ui.Rect, color.RGBA) {
					t.Helper()
					a := h.MustAccessByRole(role, label)
					return a.Bounds, h.Image().RGBAAt(int(a.Bounds.X+2), int(a.Bounds.Y+a.Bounds.H/2))
				}
				var hover color.RGBA
				for _, item := range []struct {
					role  ui.AccessRole
					label string
				}{{ui.RoleLink, "Home"}, {ui.RoleMenuButton, "Locations"}} {
					h.MoveTo(ui.Point{X: 620, Y: 280})
					bounds, rest := face(item.role, item.label)
					if bounds.H != button.Small.Height() {
						t.Fatalf("%s target height = %v, want %v", item.label, bounds.H, button.Small.Height())
					}
					pt := ui.Point{X: bounds.X + 2, Y: bounds.Y + bounds.H/2}
					h.MoveTo(pt)
					after, hot := face(item.role, item.label)
					if after != bounds || hot == rest || (hover != (color.RGBA{}) && hot != hover) {
						t.Fatalf("%s: inconsistent hover or shifted target: rest=%v hot=%v wantHover=%v", item.label, rest, hot, hover)
					}
					hover = hot
					h.Press(pt, 0)
					_, pressed := face(item.role, item.label)
					if (item.role == ui.RoleLink && pressed == hot) || len(h.OpenedURLs()) != 0 {
						t.Fatalf("%s press: hover=%v pressed=%v URLs=%v", item.label, hot, pressed, h.OpenedURLs())
					}
					// Native menu triggers open on pointer down instead of holding a press face.
					if item.role == ui.RoleMenuButton && !h.HasText("Docs") {
						t.Fatal("menu pointer down did not open destinations")
					}
					h.Release(ui.Point{X: 620, Y: 280})
					h.Key(0, ui.KeyEscape)
				}
				if err := h.Click("Locations"); err != nil {
					t.Fatal(err)
				}
				h.MoveTo(ui.Point{X: 620, Y: 280})
				_, open := face(ui.RoleMenuButton, "Locations")
				if !closeRGB(open, hover, 2) || !h.HasText("Docs") {
					t.Fatalf("open menu lost its trigger feedback when pointer left: open=%v hover=%v", open, hover)
				}
				h.Key(0, ui.KeyEscape)
				for _, label := range []string{"Plain", "Current"} {
					h.MoveTo(ui.Point{X: 620, Y: 280})
					bounds, rest := face(ui.RoleGroup, label)
					h.MoveTo(ui.Point{X: bounds.X + 2, Y: bounds.Y + bounds.H/2})
					_, hot := face(ui.RoleGroup, label)
					if hot != rest {
						t.Fatalf("%s acquired interactive hover", label)
					}
				}
				disabled.Set(true)
				h.Frame()
				h.MoveTo(ui.Point{X: 620, Y: 280})
				bounds, rest := face(ui.RoleLink, "Home")
				h.MoveTo(ui.Point{X: bounds.X + 2, Y: bounds.Y + bounds.H/2})
				_, hot := face(ui.RoleLink, "Home")
				if hot != rest {
					t.Fatal("disabled link retained hover feedback")
				}
			})
		}
	}
}

func TestBreadcrumbPaddedLinkUsesNativeKeyboardAndCurrentRouter(t *testing.T) {
	// Verify both explicit Options.Router and implicit Router.View native ui.Link routing.
	for _, explicitRouter := range []bool{false, true} {
		t.Run(fmt.Sprintf("explicitRouter=%t", explicitRouter), func(t *testing.T) {
			router := ui.NewRouter("/start")
			router.Transition = ui.PageNone
			target := ui.NewSignal("/original")
			h := testkit.New(t, func() {
				router.View(func(*ui.Route) {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						var r *ui.Router
						if explicitRouter {
							r = router
						}
						breadcrumb.Breadcrumb(func() []breadcrumb.Item {
							return []breadcrumb.Item{
								{ID: "home", Label: "Home", URL: target.Get(), Icon: icons.House()},
								{ID: "current", Label: "Current"},
							}
						}, breadcrumb.Options{Router: r})
						ui.Button("Next")
					})
				})
			}, testkit.WithSize(390, 300))
			h.Key(0, ui.KeyTab)
			if !h.Focused("Home") {
				t.Fatal("ancestor is not a native Tab stop")
			}
			h.Key(0, ui.KeySpace)
			if router.Path() != "/start" {
				t.Fatal("Space activated link")
			}
			h.Key(0, ui.KeyTab)
			if !h.Focused("Next") {
				t.Fatal("current page acquired a Tab stop")
			}
			h.Key(ui.Shift, ui.KeyTab)
			target.Set("/replacement?q=a%2Fb")
			h.Frame()
			h.Key(0, ui.KeyEnter)
			if router.Location() != target.Peek() || len(h.OpenedURLs()) != 0 {
				t.Fatalf("Enter did not dispatch current host destination through Router: loc=%q urls=%v", router.Location(), h.OpenedURLs())
			}
			router.Back()
			if router.Path() != "/start" || router.CanGoBack() {
				t.Fatal("link dispatched more than once")
			}
			h.Frame()
			a := h.MustAccessByRole(ui.RoleLink, "Home")
			h.ClickAt(ui.Point{X: a.Bounds.X + 2, Y: a.Bounds.Y + a.Bounds.H/2})
			if router.Location() != target.Peek() {
				t.Fatal("link padding is outside the navigation target")
			}
		})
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

func TestBreadcrumbAncestorAndDisabledContrastSeparation(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := app.Tokens()
			h := testkit.New(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Background(tok.Surface.Canvas)).Children(func() {
					breadcrumb.Breadcrumb([]breadcrumb.Item{
						{ID: "home", Label: "WWWMMM", URL: "https://example.com/home"},
						{ID: "disabled", Label: "MMMNNN", URL: "https://example.com/disabled", Disabled: true},
						{ID: "current", Label: "Current"},
					}, breadcrumb.Options{})
				})
			}, testkit.WithoutTheme(), testkit.WithSize(480, 120))
			h.MoveTo(ui.Point{X: 460, Y: 100})
			h.Frame()

			img := h.Image()
			hasInk := func(r ui.Rect, want s.Color) bool {
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						if closeRGB(img.RGBAAt(x, y), color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}, 2) {
							return true
						}
					}
				}
				return false
			}
			ancRect := h.MustFind("WWWMMM")
			disRect := h.MustFind("MMMNNN")
			if !hasInk(ancRect, tok.Text.Secondary) {
				t.Fatalf("%s: enabled ancestor did not use readable Text.Secondary ink %v", mode, tok.Text.Secondary)
			}
			if !hasInk(disRect, tok.Disabled.Text) {
				t.Fatalf("%s: disabled ancestor did not use Disabled.Text ink %v", mode, tok.Disabled.Text)
			}
			ancCR := theme.ContrastRatio(tok.Text.Secondary, tok.Surface.Canvas)
			disCR := theme.ContrastRatio(tok.Disabled.Text, tok.Surface.Canvas)
			if ancCR-disCR < 4.0 {
				t.Fatalf("%s: ancestor (%.2f:1) and disabled (%.2f:1) contrast separation too narrow", mode, ancCR, disCR)
			}
		})
	}
}

func TestBreadcrumbKeyboardContinuesFromNewCurrentPage(t *testing.T) {
	parent := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			breadcrumb.Breadcrumb(func() []breadcrumb.Item {
				items := []breadcrumb.Item{{ID: "home", Label: "Home", URL: "/"}, {ID: "folder", Label: "Folder", URL: "/folder"}}
				if parent.Get() {
					return items
				}
				return append(items, breadcrumb.Item{ID: "file", Label: "File"})
			}, breadcrumb.Options{})
			ui.Button("After")
		})
	})
	h.MustFocus("Folder")
	parent.Set(true)
	h.Frame()
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Home") {
		t.Fatal("reverse traversal lost the remaining parent")
	}
}

func TestBreadcrumbFocusFollowsCurrentPageAndBackToLink(t *testing.T) {
	router := ui.NewRouter("/start")
	parent := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			breadcrumb.Breadcrumb(func() []breadcrumb.Item {
				items := []breadcrumb.Item{{ID: "home", Label: "Home", URL: "/"}, {ID: "folder", Label: "Folder", URL: "/folder"}}
				if parent.Get() {
					return items
				}
				return append(items, breadcrumb.Item{ID: "file", Label: "File"})
			}, breadcrumb.Options{Router: router})
			ui.Button("After")
		})
	}, testkit.WithMode(theme.AppearanceLight), testkit.WithSize(400, 120))
	h.ClickAt(h.MustFind("File").Center())
	if h.MustAccessByRole(ui.RoleGroup, "File").Focused {
		t.Fatal("static current page took pointer focus")
	}
	h.MustFocus("Folder")
	parent.Set(true)
	h.Frame()
	page := h.MustAccessByRole(ui.RoleGroup, "Folder")
	if !page.Focused || page.Current != ui.CurrentPage {
		t.Errorf("focus did not follow Folder to the current page")
	}
	img := h.Image()
	for x := int(page.Bounds.X); x < int(page.Bounds.X+page.Bounds.W); x++ {
		p := img.RGBAAt(x, int(page.Bounds.Y)-2)
		if int(p.B)-int(p.R) > 30 {
			t.Error("current page painted a focus ring")
			break
		}
	}
	parent.Set(false)
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if router.Path() != "/folder" {
		t.Fatal("restored link did not receive Enter")
	}
	parent.Set(true)
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.ClickAt(h.MustFind("Folder").Center())
	if h.MustAccessByRole(ui.RoleGroup, "Folder").Focused {
		t.Fatal("current page took back focus on click")
	}
}
