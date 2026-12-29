package breadcrumb_test

import (
	"bytes"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBreadcrumbNativeLinkRejectsReleaseAfterFocusLeaves(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone

	h := testkit.New(t, func() {
		router.View(func(*ui.Route) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				breadcrumb.Breadcrumb([]breadcrumb.Item{
					{ID: "alpha", Label: "Alpha", URL: "/alpha"},
					{ID: "beta", Label: "Beta", URL: "/beta"},
					{ID: "cur", Label: "Current"},
				}, breadcrumb.Options{})
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceLight))

	ptAlpha := h.MustAccessByRole(ui.RoleLink, "Alpha").Bounds.Center()
	h.Press(ptAlpha, 0)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Beta") {
		t.Fatal("Tab did not move focus to Beta during press")
	}
	h.Release(ptAlpha)

	if router.Location() != "/start" {
		t.Fatalf("native link navigated to %q after losing focus before release", router.Location())
	}
	if !h.Focused("Beta") {
		t.Fatal("suppressing stale native link release stole focus from Beta")
	}

	// KeepFocus containers must still allow clicking implicit-Router native links without stealing focus.
	routerKeep := ui.NewRouter("/start")
	routerKeep.Transition = ui.PageNone
	hKeep := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			ui.Button("FocusHost")
			routerKeep.View(func(*ui.Route) {
				ui.Column().KeepFocus().Children(func() {
					breadcrumb.Breadcrumb([]breadcrumb.Item{
						{ID: "alpha", Label: "Alpha", URL: "/alpha"},
						{ID: "cur", Label: "Current"},
					}, breadcrumb.Options{})
				})
			})
		})
	}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceLight))

	hKeep.Key(0, ui.KeyTab)
	if !hKeep.Focused("FocusHost") {
		t.Fatal("FocusHost did not take initial focus")
	}
	if err := hKeep.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	if routerKeep.Location() != "/alpha" {
		t.Fatalf("KeepFocus native link did not navigate: loc=%q", routerKeep.Location())
	}
	if !hKeep.Focused("FocusHost") {
		t.Fatal("KeepFocus native link disturbed FocusHost")
	}
}

func TestBreadcrumbNativeLinkCompetingPressPreservesFocus(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone

	h := testkit.New(t, func() {
		router.View(func(*ui.Route) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				breadcrumb.Breadcrumb([]breadcrumb.Item{
					{ID: "alpha", Label: "Alpha", URL: "/alpha"},
					{ID: "cur", Label: "Current"},
				}, breadcrumb.Options{})
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceLight))

	h.Key(0, ui.KeyTab)
	if !h.Focused("Alpha") {
		t.Fatal("Alpha did not receive initial keyboard focus")
	}
	ptAlpha := h.MustAccessByRole(ui.RoleLink, "Alpha").Bounds.Center()

	h.Press(ptAlpha, 0)
	h.PressButton(ptAlpha, 1, 0)
	h.Release(ptAlpha)
	h.ReleaseButton(ptAlpha, 1)

	if router.Location() != "/start" {
		t.Fatalf("competing secondary press on native link navigated to %q", router.Location())
	}
	if !h.Focused("Alpha") {
		t.Fatal("suppressing competing press cleared keyboard focus from Alpha")
	}
	h.Key(0, ui.KeyEnter)
	if router.Location() != "/alpha" {
		t.Fatalf("Enter after suppressed competing press did not navigate to /alpha: loc=%q", router.Location())
	}
}

func TestBreadcrumbLinkCancelsPressWhenWindowHides(t *testing.T) {
	for _, explicitRouter := range []bool{false, true} {
		t.Run(fmt.Sprintf("explicitRouter=%t", explicitRouter), func(t *testing.T) {
			router := ui.NewRouter("/start")
			router.Transition = ui.PageNone

			h := testkit.New(t, func() {
				router.View(func(*ui.Route) {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						var r *ui.Router
						if explicitRouter {
							r = router
						}
						breadcrumb.Breadcrumb([]breadcrumb.Item{
							{ID: "alpha", Label: "Alpha", URL: "/alpha"},
							{ID: "cur", Label: "Current"},
						}, breadcrumb.Options{Router: r})
					})
				})
			}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceLight))

			pt := h.MustAccessByRole(ui.RoleLink, "Alpha").Bounds.Center()

			// Hide and restore before release: press must be invalidated.
			h.Press(pt, 0)
			h.SetWindowHidden(true)
			h.SetWindowHidden(false)
			h.Release(pt)
			if router.Location() != "/start" {
				t.Fatalf("release after window hide/show navigated to %q", router.Location())
			}

			// Release while hidden: must not navigate.
			h.Press(pt, 0)
			h.SetWindowHidden(true)
			h.Release(pt)
			h.SetWindowHidden(false)
			if router.Location() != "/start" {
				t.Fatalf("release while window hidden navigated to %q", router.Location())
			}

			// A fresh press after restore must work normally.
			if err := h.Click("Alpha"); err != nil {
				t.Fatal(err)
			}
			if router.Location() != "/alpha" {
				t.Fatalf("fresh click after restore failed: loc=%q", router.Location())
			}
		})
	}
}

func TestBreadcrumbMenuRejectsMidPressTargetURLChange(t *testing.T) {
	for _, folded := range []bool{false, true} {
		for _, useRouter := range []bool{false, true} {
			for _, midKey := range []ui.Key{0, ui.KeyF2} {
				name := fmt.Sprintf("folded=%t/router=%t/key=%v", folded, useRouter, midKey)
				t.Run(name, func(t *testing.T) {
					initialURL := "https://example.com/initial"
					changedURL := "https://example.com/changed"
					if useRouter {
						initialURL = "/initial"
						changedURL = "/changed"
					}
					targetURL := ui.NewSignal(initialURL)
					router := ui.NewRouter("/start")
					router.Transition = ui.PageNone

					buildItems := func() []breadcrumb.Item {
						if folded {
							return []breadcrumb.Item{
								{ID: "root", Label: "Root", URL: initialURL},
								{ID: "alpha", Label: "Alpha", URL: targetURL.Get()},
								{ID: "beta", Label: "Beta", URL: initialURL},
								{ID: "cur", Label: "Current"},
							}
						}
						return []breadcrumb.Item{
							{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
								{ID: "alpha", Label: "Alpha", URL: targetURL.Get()},
								{ID: "beta", Label: "Beta", URL: initialURL},
							}},
							{ID: "cur", Label: "Current"},
						}
					}

					var opts breadcrumb.Options
					if folded {
						opts.MaxItems = 3
					}
					if useRouter {
						opts.Router = router
					}

					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
							breadcrumb.Breadcrumb(buildItems, opts)
						})
					}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
					h.SetLocale("en")
					h.Frame()

					triggerLabel := "Docs"
					if folded {
						triggerLabel = "More ancestors"
					}
					openMenu := func() ui.Point {
						t.Helper()
						tr := h.MustAccessByRole(ui.RoleMenuButton, triggerLabel)
						h.ClickAt(tr.Bounds.Center())
						h.Frame()
						return h.MustAccessByRole(ui.RoleMenuItem, "Alpha").Bounds.Center()
					}

					ptAlpha := openMenu()
					h.Press(ptAlpha, 0)
					targetURL.Set(changedURL)
					h.Frame()
					if midKey != 0 {
						h.Key(0, midKey)
					}
					h.Release(ptAlpha)
					h.Frame()

					if useRouter {
						if router.Location() != "/start" {
							t.Fatalf("mid-press menu URL change (key=%v) navigated router to %q", midKey, router.Location())
						}
					} else if got := h.OpenedURLs(); len(got) != 0 {
						t.Fatalf("mid-press menu URL change (key=%v) opened %v", midKey, got)
					}

					// Keyboard Enter must continue using the latest target URL.
					openMenu()
					h.Key(0, ui.KeyDown)
					h.Key(0, ui.KeyEnter)
					if useRouter {
						if router.Location() != changedURL {
							t.Fatalf("keyboard Enter did not use latest URL %q: got %q", changedURL, router.Location())
						}
					} else if got := h.OpenedURLs(); !slices.Equal(got, []string{changedURL}) {
						t.Fatalf("keyboard Enter opened %v, want [%s]", got, changedURL)
					}
				})
			}
		}
	}
}

func TestBreadcrumbMenuSurvivingItemKeyboardNavAfterRemovalOrDisable(t *testing.T) {
	for _, mode := range []string{"remove-root-leaf", "disable-root-leaf", "remove-nested-parent", "remove-deep-parent", "remove-nested-leaf"} {
		t.Run(mode, func(t *testing.T) {
			router := ui.NewRouter("/start")
			router.Transition = ui.PageNone

			var items []breadcrumb.Item
			switch mode {
			case "remove-root-leaf", "disable-root-leaf":
				items = []breadcrumb.Item{
					{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
						{ID: "alpha", Label: "Alpha", URL: "/alpha"},
						{ID: "beta", Label: "Beta", URL: "/beta"},
					}},
					{ID: "cur", Label: "Current"},
				}
			case "remove-nested-parent", "remove-nested-leaf":
				items = []breadcrumb.Item{
					{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
						{ID: "mid", Label: "Mid", Children: []breadcrumb.Item{
							{ID: "leaf-a", Label: "LeafA", URL: "/leaf-a"},
							{ID: "leaf-b", Label: "LeafB", URL: "/leaf-b"},
						}},
						{ID: "beta", Label: "Beta", URL: "/beta"},
					}},
					{ID: "cur", Label: "Current"},
				}
			case "remove-deep-parent":
				items = []breadcrumb.Item{
					{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
						{ID: "l1", Label: "Level1", Children: []breadcrumb.Item{
							{ID: "l2", Label: "Level2", Children: []breadcrumb.Item{
								{ID: "leaf-a", Label: "LeafA", URL: "/leaf-a"},
							}},
						}},
						{ID: "beta", Label: "Beta", URL: "/beta"},
					}},
					{ID: "cur", Label: "Current"},
				}
			}
			rev := ui.NewSignal(0)
			bump := func() { rev.Set(rev.Peek() + 1) }

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					breadcrumb.Breadcrumb(func() []breadcrumb.Item {
						rev.Get()
						return items
					}, breadcrumb.Options{Router: router})
				})
			}, testkit.WithSize(560, 280), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeyHome)

			switch mode {
			case "remove-root-leaf":
				if !h.Focused("Alpha") {
					t.Fatal("Alpha did not take focus")
				}
				items[0].Children = items[0].Children[1:]
				bump()
				h.Frame()
				h.Key(0, ui.KeyDown)
				h.Key(0, ui.KeyEnter)
				if router.Location() != "/beta" {
					t.Fatalf("keyboard nav after removing Alpha got %q, want /beta", router.Location())
				}
			case "disable-root-leaf":
				if !h.Focused("Alpha") {
					t.Fatal("Alpha did not take focus")
				}
				items[0].Children[0].Disabled = true
				bump()
				h.Frame()
				h.Key(0, ui.KeyDown)
				h.Key(0, ui.KeyEnter)
				if router.Location() != "/beta" {
					t.Fatalf("keyboard nav after disabling Alpha got %q, want /beta", router.Location())
				}
			case "remove-nested-parent":
				if !h.Focused("Mid") {
					t.Fatal("Mid did not take focus")
				}
				h.Key(0, ui.KeyRight)
				if !h.Focused("LeafA") {
					t.Fatal("LeafA did not take focus in submenu")
				}
				items[0].Children = items[0].Children[1:]
				bump()
				h.Frame()
				h.Key(0, ui.KeyDown)
				h.Key(0, ui.KeyEnter)
				if router.Location() != "/beta" {
					t.Fatalf("keyboard nav after removing parent branch Mid got %q, want /beta", router.Location())
				}
			case "remove-deep-parent":
				if !h.Focused("Level1") {
					t.Fatal("Level1 did not take focus")
				}
				h.Key(0, ui.KeyRight)
				if !h.Focused("Level2") {
					t.Fatal("Level2 did not take focus")
				}
				h.Key(0, ui.KeyRight)
				if !h.Focused("LeafA") {
					t.Fatal("LeafA did not take focus in level 3")
				}
				items[0].Children[0].Children = nil
				bump()
				h.Frame()
				h.Key(0, ui.KeyEnd)
				h.Key(0, ui.KeyEnter)
				if router.Location() != "/beta" {
					t.Fatalf("keyboard nav after removing level-2 parent branch got %q, want /beta", router.Location())
				}
			case "remove-nested-leaf":
				if !h.Focused("Mid") {
					t.Fatal("Mid did not take focus")
				}
				h.Key(0, ui.KeyRight)
				if !h.Focused("LeafA") {
					t.Fatal("LeafA did not take focus in submenu")
				}
				items[0].Children[0].Children = items[0].Children[0].Children[1:]
				bump()
				h.Frame()
				h.Key(0, ui.KeyEnd)
				h.Key(0, ui.KeyEnter)
				if router.Location() == "/start" {
					t.Fatal("keyboard navigation stalled completely after removing focused submenu leaf")
				}
			}
		})
	}
}

func TestBreadcrumbPrefixSubsliceNotTreatedAsCycle(t *testing.T) {
	t.Run("acyclic prefix subslice expands and navigates", func(t *testing.T) {
		children := []breadcrumb.Item{
			{ID: "leaf", Label: "Leaf", URL: "https://example.com/leaf"},
			{ID: "parent", Label: "Parent"},
		}
		children[1].Children = children[:1:1]

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				breadcrumb.Breadcrumb([]breadcrumb.Item{
					{ID: "root", Label: "Root", Children: children},
					{ID: "cur", Label: "Current"},
				}, breadcrumb.Options{})
			})
		}, testkit.WithSize(520, 260), testkit.WithReduceMotion(true))

		if err := h.Click("Root"); err != nil {
			t.Fatal(err)
		}
		parent := h.MustAccessByRole(ui.RoleMenuItem, "Parent")
		if parent.Disabled {
			t.Fatal("acyclic prefix subslice was falsely disabled as a cycle")
		}
		if err := h.Click("Parent"); err != nil {
			t.Fatal(err)
		}
		if err := h.Click("Leaf"); err != nil {
			t.Fatal(err)
		}
		if got := h.OpenedURLs(); !slices.Equal(got, []string{"https://example.com/leaf"}) {
			t.Fatalf("prefix subslice leaf navigated %v", got)
		}
	})

	t.Run("cyclic prefix subslice still terminates and disables back-edge", func(t *testing.T) {
		children := []breadcrumb.Item{
			{ID: "parent", Label: "Parent"},
			{ID: "leaf", Label: "Leaf", URL: "https://example.com/leaf"},
		}
		children[0].Children = children[:1:1]

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				breadcrumb.Breadcrumb([]breadcrumb.Item{
					{ID: "root", Label: "Root", Children: children},
					{ID: "cur", Label: "Current"},
				}, breadcrumb.Options{})
			})
		}, testkit.WithSize(520, 260), testkit.WithReduceMotion(true))

		if err := h.Click("Root"); err != nil {
			t.Fatal(err)
		}
		if err := h.Click("Parent"); err != nil {
			t.Fatal(err)
		}
		// Inside the submenu (len=1 slice), Parent points to the exact same (ptr, len=1) slice -> disabled cycle.
		items := h.AccessAll()
		disabledParents := 0
		for _, it := range items {
			if it.Role == ui.RoleMenuItem && it.Name == "Parent" && it.Disabled {
				disabledParents++
			}
		}
		if disabledParents == 0 {
			t.Fatalf("expected nested cyclic prefix subslice item to be disabled; items=%+v", items)
		}
	})
}

func TestBreadcrumbNativeLinkDynamicIconLifecycle(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone
	iconSig := ui.NewSignal[*ui.SVG](nil)

	h := testkit.New(t, func() {
		router.View(func(*ui.Route) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				breadcrumb.Breadcrumb(func() []breadcrumb.Item {
					return []breadcrumb.Item{
						{ID: "home", Label: "Home", URL: "/home", Icon: iconSig.Get()},
						{ID: "cur", Label: "Current"},
					}
				}, breadcrumb.Options{})
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceLight))

	withoutIcon := h.MustAccessByRole(ui.RoleLink, "Home")
	wNoIcon := withoutIcon.Bounds.W

	iconSig.Set(icons.House())
	h.Frame()
	withHouse := h.MustAccessByRole(ui.RoleLink, "Home")
	if withHouse.Bounds.W <= wNoIcon {
		t.Fatalf("adding icon did not expand native link width: before=%v after=%v", wNoIcon, withHouse.Bounds.W)
	}
	imgHouse := captureRectPixels(h, withHouse.Bounds)

	iconSig.Set(icons.BookOpen())
	h.Frame()
	imgBook := captureRectPixels(h, h.MustAccessByRole(ui.RoleLink, "Home").Bounds)
	if bytes.Equal(imgHouse, imgBook) {
		t.Fatal("replacing native link icon did not repaint pixels")
	}

	iconSig.Set(nil)
	h.Frame()
	afterRemove := h.MustAccessByRole(ui.RoleLink, "Home")
	if afterRemove.Bounds.W != wNoIcon {
		t.Fatalf("removing icon did not restore native link width: got=%v want=%v", afterRemove.Bounds.W, wNoIcon)
	}
	if err := h.Click("Home"); err != nil {
		t.Fatal(err)
	}
	if router.Location() != "/home" {
		t.Fatalf("native link after dynamic icon removal failed to navigate: %q", router.Location())
	}
}

func TestBreadcrumbClosedFoldUpdateAllocationsBounded(t *testing.T) {
	items := breadcrumbPath(4096)
	rev := ui.NewSignal(0)
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(func() []breadcrumb.Item {
			rev.Get()
			return items
		}, breadcrumb.Options{MaxItems: 3})
	}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
	h.Frame()

	for i := range 4 {
		items[len(items)-1].Label = fmt.Sprintf("Warm %d", i)
		rev.Set(rev.Peek() + 1)
		h.Frame()
	}

	const updates = 16
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for i := range updates {
		items[len(items)-1].Label = fmt.Sprintf("Current %d", i)
		rev.Set(rev.Peek() + 1)
		h.Frame()
	}
	runtime.ReadMemStats(&after)
	bytesPerUpdate := (after.TotalAlloc - before.TotalAlloc) / updates
	if bytesPerUpdate > 32*1024 {
		t.Fatalf("closed folded path update allocated %d bytes/update; want <= 32768", bytesPerUpdate)
	}
}

func TestBreadcrumbOpenFoldUnrelatedUpdateAllocationsBounded(t *testing.T) {
	items := breadcrumbPath(4096)
	rev := ui.NewSignal(0)
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(func() []breadcrumb.Item {
			rev.Get()
			return items
		}, breadcrumb.Options{MaxItems: 3})
	}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	tr := h.MustAccessByRole(ui.RoleMenuButton, "More ancestors")
	h.ClickAt(tr.Bounds.Center())
	h.Frame()
	h.MustAccessByRole(ui.RoleMenuItem, "Location 1")

	for i := range 2 {
		items[len(items)-1].Label = fmt.Sprintf("Warm %d", i)
		rev.Set(rev.Peek() + 1)
		h.Frame()
	}

	const updates = 8
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for i := range updates {
		items[len(items)-1].Label = fmt.Sprintf("Current %d", i)
		rev.Set(rev.Peek() + 1)
		h.Frame()
	}
	runtime.ReadMemStats(&after)
	bytesPerUpdate := (after.TotalAlloc - before.TotalAlloc) / updates
	if bytesPerUpdate > 64*1024 {
		t.Fatalf("open folded menu unrelated current-page update allocated %d bytes/update; want <= 65536", bytesPerUpdate)
	}
}

func makeUniqueSVG(t *testing.T) *ui.SVG {
	t.Helper()
	svg, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><circle cx="8" cy="8" r="6"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	return svg
}

func TestBreadcrumbMenuScrolledClippedRowReleaseRejectsURLChange(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone

	menuItems := make([]breadcrumb.Item, 20)
	for i := range menuItems {
		menuItems[i] = breadcrumb.Item{
			ID:    fmt.Sprintf("item-%d", i),
			Label: fmt.Sprintf("Item %d", i),
			URL:   fmt.Sprintf("/initial-%d", i),
		}
	}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			breadcrumb.Breadcrumb(func() []breadcrumb.Item {
				rev.Get()
				return []breadcrumb.Item{
					{ID: "docs", Label: "Docs", Children: menuItems},
					{ID: "cur", Label: "Current"},
				}
			}, breadcrumb.Options{Router: router})
		})
	}, testkit.WithSize(420, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	tr := h.MustAccessByRole(ui.RoleMenuButton, "Docs")
	h.ClickAt(tr.Bounds.Center())
	h.Frame()

	menu := h.MustAccessByRole(ui.RoleMenu, "Docs")
	fullH := h.MustAccessByRole(ui.RoleMenuItem, "Item 0").Bounds.H
	// Scroll by half a row height so a row straddles the panel's clip boundary.
	h.Scroll(menu.Bounds.Center(), 0, fullH/2)
	h.Frame()

	menu = h.MustAccessByRole(ui.RoleMenu, "Docs")
	var (
		straddleIdx = -1
		visiblePt   ui.Point
		clippedPt   ui.Point
	)
	for i := range menuItems {
		info, ok := h.AccessByRole(ui.RoleMenuItem, menuItems[i].Label)
		if !ok || info.Bounds.H <= 6 || info.Bounds.H >= fullH-6 {
			continue
		}
		r := info.Bounds
		if r.Y <= menu.Bounds.Y+1 {
			straddleIdx = i
			visiblePt = r.Center()
			clippedPt = ui.Point{X: r.X + r.W/2, Y: menu.Bounds.Y - 4}
			break
		}
		if r.Y+r.H >= menu.Bounds.Y+menu.Bounds.H-1 {
			straddleIdx = i
			visiblePt = r.Center()
			clippedPt = ui.Point{X: r.X + r.W/2, Y: menu.Bounds.Y + menu.Bounds.H + 4}
			break
		}
	}
	if straddleIdx < 0 {
		t.Fatalf("failed to find a partially clipped menu row after scroll; menu=%+v fullH=%v", menu.Bounds, fullH)
	}

	h.Press(visiblePt, 0)
	menuItems[straddleIdx].URL = "/changed-clipped"
	bump()
	h.Frame()
	h.Release(clippedPt)
	h.Frame()

	if _, open := h.AccessByRole(ui.RoleMenu, "Docs"); open {
		t.Fatal("release did not trigger native selection of the clipped row")
	}
	if router.Location() != "/start" {
		t.Fatalf("releasing on clipped portion of scrolled row navigated to %q", router.Location())
	}
}

func TestBreadcrumbMenuSpaceKeyUpAfterMouseReleaseActivatesLatestTarget(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone
	targetURL := ui.NewSignal("/initial")
	var ctx *ui.Context

	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			breadcrumb.Breadcrumb(func() []breadcrumb.Item {
				return []breadcrumb.Item{
					{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
						{ID: "alpha", Label: "Alpha", URL: targetURL.Get()},
						{ID: "beta", Label: "Beta", URL: "/beta"},
					}},
					{ID: "cur", Label: "Current"},
				}
			}, breadcrumb.Options{Router: router})
		})
	}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyHome)
	if !h.Focused("Alpha") {
		t.Fatal("Alpha did not take focus")
	}

	alpha := h.MustAccessByRole(ui.RoleMenuItem, "Alpha")
	menu := h.MustAccessByRole(ui.RoleMenu, "Docs")
	blankPt := ui.Point{X: menu.Bounds.X + 2, Y: menu.Bounds.Y + 2}

	// Hold Space on Alpha, press Alpha with pointer, change URL, then release pointer on
	// blank menu padding and release Space before Post cleanup runs.
	h.KeyPress(0, ui.KeySpace)
	h.Press(alpha.Bounds.Center(), 0)
	targetURL.Set("/changed")
	h.Frame()
	ctx.Post(func() {
		h.KeyRelease(0, ui.KeySpace)
	})
	h.Release(blankPt)
	h.Frame()

	if router.Location() != "/changed" {
		t.Fatalf("Space KeyUp after blank-area mouse release did not activate latest URL /changed: got %q", router.Location())
	}
}

func TestBreadcrumbMenuDragOutClearsPressSnapshot(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone
	alphaSVG := makeUniqueSVG(t)
	weakSVG := weak.Make(alphaSVG)

	items := []breadcrumb.Item{
		{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
			{ID: "alpha", Label: "Alpha", URL: "/initial", Icon: alphaSVG},
			{ID: "beta", Label: "Beta", URL: "/beta"},
		}},
		{ID: "cur", Label: "Current"},
	}
	alphaSVG = nil
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	var sawRelease bool
	h := testkit.New(t, func() {
		ui.Current().Root().ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerUp {
				sawRelease = true
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			breadcrumb.Breadcrumb(func() []breadcrumb.Item {
				rev.Get()
				return items
			}, breadcrumb.Options{Router: router})
		})
	}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	tr := h.MustAccessByRole(ui.RoleMenuButton, "Docs")
	h.ClickAt(tr.Bounds.Center())
	h.Frame()

	alpha := h.MustAccessByRole(ui.RoleMenuItem, "Alpha")
	cur := h.MustAccessByRole(ui.RoleGroup, "Current")
	h.Press(alpha.Bounds.Center(), 0)
	sawRelease = false
	h.Release(cur.Bounds.Center())
	h.Frame()
	if !sawRelease {
		t.Fatal("menu replaced the host's window input observer")
	}
	if router.Location() != "/start" {
		t.Fatal("dragging out of the menu activated an item")
	}

	// Drop the icon from live items while the menu stays open; if the drag-out
	// release cleared the press snapshot, nothing retains the unique SVG.
	items[0].Children[0].Icon = nil
	items[0].Children[0].URL = "/updated"
	bump()
	h.Frame()
	for range 4 {
		runtime.GC()
	}
	if weakSVG.Value() != nil {
		t.Fatal("press snapshot retained unique SVG after drag-out release without click")
	}

	// Subsequent normal click must navigate to the updated URL.
	alpha = h.MustAccessByRole(ui.RoleMenuItem, "Alpha")
	h.ClickAt(alpha.Bounds.Center())
	h.Frame()
	if router.Location() != "/updated" {
		t.Fatalf("normal click after drag-out got %q, want /updated", router.Location())
	}
}

func TestBreadcrumbMenuRootDragOutDoesNotRejectSubmenuClick(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			breadcrumb.Breadcrumb([]breadcrumb.Item{
				{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
					{ID: "branch", Label: "Branch", Children: []breadcrumb.Item{
						{ID: "leaf", Label: "Leaf", URL: "/leaf"},
					}},
					{ID: "sibling", Label: "Sibling", URL: "/sibling"},
				}},
				{ID: "cur", Label: "Current"},
			}, breadcrumb.Options{Router: router})
		})
	}, testkit.WithSize(560, 280), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	tr := h.MustAccessByRole(ui.RoleMenuButton, "Docs")
	h.ClickAt(tr.Bounds.Center())
	h.Frame()

	sib := h.MustAccessByRole(ui.RoleMenuItem, "Sibling")
	cur := h.MustAccessByRole(ui.RoleGroup, "Current")
	h.Press(sib.Bounds.Center(), 0)
	h.Release(cur.Bounds.Center())
	h.Frame()

	branch := h.MustAccessByRole(ui.RoleMenuItem, "Branch")
	h.MoveTo(branch.Bounds.Center())
	h.Advance(250 * time.Millisecond)
	leaf := h.MustAccessByRole(ui.RoleMenuItem, "Leaf")
	h.ClickAt(leaf.Bounds.Center())
	h.Frame()

	if router.Location() != "/leaf" {
		t.Fatalf("submenu leaf click after root drag-out failed: got %q, want /leaf", router.Location())
	}
}

func TestBreadcrumbClosedAfterOpenAndReopenFirstUnrelatedUpdateBounded(t *testing.T) {
	items := breadcrumbPath(4096)
	rev := ui.NewSignal(0)
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(func() []breadcrumb.Item {
			rev.Get()
			return items
		}, breadcrumb.Options{MaxItems: 3})
	}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	openAndVerify := func() {
		t.Helper()
		tr := h.MustAccessByRole(ui.RoleMenuButton, "More ancestors")
		h.ClickAt(tr.Bounds.Center())
		h.Frame()
		h.MustAccessByRole(ui.RoleMenuItem, "Location 1")
	}

	// Open once, close with Escape, then verify closed-state updates stay bounded.
	openAndVerify()
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleMenuItem, "Location 1"); ok {
		t.Fatal("folded menu stayed open after Escape")
	}

	for i := range 2 {
		items[len(items)-1].Label = fmt.Sprintf("ClosedWarm %d", i)
		rev.Set(rev.Peek() + 1)
		h.Frame()
	}
	const closedUpdates = 16
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for i := range closedUpdates {
		items[len(items)-1].Label = fmt.Sprintf("Closed %d", i)
		rev.Set(rev.Peek() + 1)
		h.Frame()
	}
	runtime.ReadMemStats(&after)
	closedBytes := (after.TotalAlloc - before.TotalAlloc) / closedUpdates
	if closedBytes > 32*1024 {
		t.Fatalf("closed updates after open+Escape allocated %d bytes/update; want <= 32768", closedBytes)
	}

	// Open, Escape, immediately reopen with NO update in between, then measure the VERY FIRST unrelated update.
	openAndVerify()
	h.Key(0, ui.KeyEscape)
	h.Frame()
	openAndVerify()

	runtime.ReadMemStats(&before)
	items[len(items)-1].Label = "FirstAfterReopen"
	rev.Set(rev.Peek() + 1)
	h.Frame()
	runtime.ReadMemStats(&after)
	firstReopenBytes := after.TotalAlloc - before.TotalAlloc
	if firstReopenBytes > 64*1024 {
		t.Fatalf("first unrelated update after reopen allocated %d bytes; want <= 65536", firstReopenBytes)
	}
}

func TestBreadcrumbNativeLinkSuppressDoesNotStealHostRedirectedFocus(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone
	redirectEnabled := false
	var otherBtn ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			otherBtn = ui.Button("Other")
			router.View(func(*ui.Route) {
				nav := breadcrumb.Breadcrumb([]breadcrumb.Item{
					{ID: "alpha", Label: "Alpha", URL: "/alpha"},
					{ID: "cur", Label: "Current"},
				}, breadcrumb.Options{})
				ui.Watch(nav.FocusWithin, func(within, prev bool) {
					if prev && !within && redirectEnabled && otherBtn.Valid() {
						otherBtn.Focus(ui.FocusOptions{PreventScroll: true})
					}
				})
			})
		})
	}, testkit.WithSize(420, 160), testkit.WithMode(theme.AppearanceLight))

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Alpha") {
		t.Fatal("Alpha did not receive focus")
	}
	ptAlpha := h.MustAccessByRole(ui.RoleLink, "Alpha").Bounds.Center()

	redirectEnabled = true
	h.Press(ptAlpha, 0)
	h.PressButton(ptAlpha, 1, 0)
	h.Release(ptAlpha)
	h.ReleaseButton(ptAlpha, 1)

	if router.Location() != "/start" {
		t.Fatalf("competing press navigated to %q", router.Location())
	}
	if !h.Focused("Other") {
		t.Fatal("suppressing competing press stole focus back from host-redirected Other button")
	}
}

func TestBreadcrumbNativeLinkRelativeHoverAddIconUsesPrimaryInk(t *testing.T) {
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone
	iconSig := ui.NewSignal[*ui.SVG](nil)

	h := testkit.New(t, func() {
		router.View(func(*ui.Route) {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
				breadcrumb.Breadcrumb(func() []breadcrumb.Item {
					return []breadcrumb.Item{
						{ID: "home", Label: "Home", URL: "/home", Icon: iconSig.Get()},
						{ID: "cur", Label: "Current"},
					}
				}, breadcrumb.Options{})
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceLight))

	link := h.MustAccessByRole(ui.RoleLink, "Home")
	h.MoveTo(link.Bounds.Center())
	h.Frame()

	// Add icon while pointer remains stationary over the hovered native link.
	iconSig.Set(icons.House())
	h.Frame()

	hoveredLink := h.MustAccessByRole(ui.RoleLink, "Home")
	imgHovered := h.Image()

	cur := h.MustAccessByRole(ui.RoleGroup, "Current")
	h.MoveTo(cur.Bounds.Center())
	h.Frame()
	imgRest := h.Image()

	x0, y0 := int(hoveredLink.Bounds.X+6), int(hoveredLink.Bounds.Y+4)
	x1, y1 := int(hoveredLink.Bounds.X+24), int(hoveredLink.Bounds.Y+hoveredLink.Bounds.H-4)
	darkHovered, darkRest := 255*3, 255*3
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			ch := imgHovered.RGBAAt(x, y)
			if sum := int(ch.R) + int(ch.G) + int(ch.B); sum < darkHovered {
				darkHovered = sum
			}
			cr := imgRest.RGBAAt(x, y)
			if sum := int(cr.R) + int(cr.G) + int(cr.B); sum < darkRest {
				darkRest = sum
			}
		}
	}
	if darkHovered >= darkRest-15 {
		t.Fatalf("icon added during stationary hover did not use primary ink: darkHovered=%d darkRest=%d", darkHovered, darkRest)
	}
}

func TestBreadcrumbDeepSubmenuBranchSwitchReleasesTruncatedCache(t *testing.T) {
	leafSVG := makeUniqueSVG(t)
	weakLeafSVG := weak.Make(leafSVG)

	items := []breadcrumb.Item{
		{ID: "root", Label: "Root", Children: []breadcrumb.Item{
			{ID: "a", Label: "BranchA", Children: []breadcrumb.Item{
				{ID: "a1", Label: "LevelA1", Children: []breadcrumb.Item{
					{ID: "a2", Label: "LeafA2", URL: "/a2", Icon: leafSVG},
				}},
			}},
			{ID: "b", Label: "BranchB", Children: []breadcrumb.Item{
				{ID: "b1", Label: "LeafB1", URL: "/b1"},
			}},
		}},
		{ID: "cur", Label: "Current"},
	}
	leafSVG = nil
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }

	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(func() []breadcrumb.Item {
			rev.Get()
			return items
		}, breadcrumb.Options{})
	}, testkit.WithSize(720, 320), testkit.WithReduceMotion(true))

	if err := h.Click("Root"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyRight)
	if !h.Focused("LeafA2") {
		t.Fatal("LeafA2 did not take focus")
	}

	// Switch to BranchB (depth 1), drop BranchA's deep subtree, and verify GC collects the
	// leaf-only SVG that was strongly held by the truncated submenu digest.
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	if !h.Focused("LeafB1") {
		t.Fatal("LeafB1 did not take focus")
	}
	items[0].Children[0].Children = nil
	bump()
	h.Frame()
	for range 4 {
		runtime.GC()
	}
	if weakLeafSVG.Value() != nil {
		t.Fatal("truncated deep submenu digest strongly retained leaf-only SVG after branch switch")
	}
}

func TestSubmenuReleaseAfterURLChange(t *testing.T) {
	for _, gesture := range []string{"pointer", "space", "folded"} {
		t.Run(gesture, func(t *testing.T) {
			router := ui.NewRouter("/start")
			router.Transition = ui.PageNone
			url := ui.NewSignal("/old")
			trigger := "Docs"
			if gesture == "folded" {
				trigger = "More ancestors"
			}
			h := testkit.New(t, func() {
				breadcrumb.Breadcrumb(func() []breadcrumb.Item {
					branch := breadcrumb.Item{ID: "branch", Label: "Branch", Children: []breadcrumb.Item{
						{ID: "leaf", Label: "Leaf", URL: url.Get()},
					}}
					current := breadcrumb.Item{ID: "cur", Label: "Current"}
					if gesture == "folded" {
						return []breadcrumb.Item{{ID: "root", Label: "Root"}, branch, {ID: "other", Label: "Other", URL: "/other"}, current}
					}
					return []breadcrumb.Item{{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{branch}}, current}
				}, breadcrumb.Options{Router: router, MaxItems: 3})
			}, testkit.WithSize(560, 280), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.ClickAt(h.MustAccessByRole(ui.RoleMenuButton, trigger).Bounds.Center())
			h.Frame()
			h.MoveTo(h.MustAccessByRole(ui.RoleMenuItem, "Branch").Bounds.Center())
			h.Advance(250 * time.Millisecond)
			p := h.MustAccessByRole(ui.RoleMenuItem, "Leaf").Bounds.Center()
			if gesture == "space" {
				h.MustFocus("Leaf")
				h.KeyPress(0, ui.KeySpace)
			} else {
				h.Press(p, 0)
			}
			url.Set("/new")
			h.Frame()
			if !h.Focused("Leaf") {
				t.Fatal("changing the URL moved focus")
			}
			if gesture == "space" {
				h.KeyRelease(0, ui.KeySpace)
			} else {
				h.Release(p)
			}
			h.Frame()
			if router.Location() != "/start" {
				t.Fatalf("stale press routed to %s", router.Location())
			}
			if !h.Focused("Leaf") {
				t.Fatal("canceling the press moved focus")
			}
			if gesture == "folded" {
				h.ClickAt(p)
			} else {
				h.Key(0, ui.KeyEnter)
			}
			h.Frame()
			if router.Location() != "/new" {
				t.Fatalf("fresh activation routed to %s", router.Location())
			}
		})
	}
}

func TestBreadcrumbFocusAcrossLinkKinds(t *testing.T) {
	const path, external = "/docs", "https://example.com/docs"
	for _, start := range []string{path, external} {
		t.Run(start, func(t *testing.T) {
			url := ui.NewSignal(start)
			h := testkit.New(t, func() {
				breadcrumb.Breadcrumb(func() []breadcrumb.Item {
					return []breadcrumb.Item{{ID: "docs", Label: "Docs", URL: url.Get()}, {ID: "current", Label: "Current"}}
				}, breadcrumb.Options{})
			})
			h.Key(0, ui.KeyTab)
			h.Frame()
			if !h.Focused("Docs") {
				t.Fatal("missing initial focus")
			}
			if start == path {
				url.Set(external)
			} else {
				url.Set(path)
			}
			h.SettleFrames(2)
			if !h.Focused("Docs") {
				t.Fatal("changing link kind dropped focus")
			}
		})
	}
}

func TestBreadcrumbFocusOnReenableAndRetarget(t *testing.T) {
	disabled := ui.NewSignal(true)
	url := ui.NewSignal("/docs")
	h := testkit.New(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			nav := breadcrumb.Breadcrumb(func() []breadcrumb.Item {
				return []breadcrumb.Item{{ID: "docs", Label: "Docs", URL: url.Get()}, {ID: "current", Label: "Current"}}
			}, breadcrumb.Options{})
			ui.Watch(nav.FocusWithin, func(focused, _ bool) {
				if focused {
					url.Set("https://example.com/docs")
				}
			})
		})
	})
	h.SettleFrames(2)
	disabled.Set(false)
	h.MustFocus("Docs")
	h.SettleFrames(2)
	if url.Peek() == "/docs" {
		t.Fatal("link did not take focus")
	}
	if !h.Focused("Docs") {
		t.Fatal("lost focus on retarget before first enabled paint")
	}
}
