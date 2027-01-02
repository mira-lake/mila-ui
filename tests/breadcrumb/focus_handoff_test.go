package breadcrumb_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
)

func TestBreadcrumbMenuToCurrentRetainsFocus(t *testing.T) {
	items := ui.NewSignalFunc([]breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "https://example.com/home"},
		{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
			{ID: "api", Label: "API", URL: "https://example.com/api"},
		}},
		{ID: "leaf", Label: "Leaf"},
	}, nil)
	var c *ui.Context

	h := testkit.New(t, func() {
		c = ui.Current()
		ui.Column().Style(s.Width(480), s.Gap(8)).Children(func() {
			ui.Button("Before")
			breadcrumb.Breadcrumb(items, breadcrumb.Options{})
			ui.Button("After")
		})
	}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	h.MustFocus("Docs")

	// Navigate up so Docs transitions directly from menu trigger to current page.
	items.Set([]breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "https://example.com/home"},
		{ID: "docs", Label: "Docs", Children: []breadcrumb.Item{
			{ID: "api", Label: "API", URL: "https://example.com/api"},
		}},
	})
	h.Frame()

	if !ui.Untrack(c.Root().FocusWithin) || !h.Focused("Docs") {
		t.Fatalf("menu->current transition dropped focus: rootFocusWithin=%v focusedDocs=%v",
			ui.Untrack(c.Root().FocusWithin), h.Focused("Docs"))
	}

	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab from anchored current page Docs did not advance to After")
	}
}

func TestBreadcrumbRemovalAndUnfoldFocusHandoff(t *testing.T) {
	t.Run("remove-focused-link-hands-off-with-prevent-scroll-and-ignore-repeat", func(t *testing.T) {
		items := ui.NewSignalFunc([]breadcrumb.Item{
			{ID: "home", Label: "Home", URL: "https://example.com/home"},
			{ID: "sub", Label: "Sub", URL: "https://example.com/sub"},
			{ID: "curr", Label: "Current"},
		}, nil)
		scroll := ui.NewScrollState()

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(460), s.Height(160)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(220))
					breadcrumb.Breadcrumb(items, breadcrumb.Options{})
				})
			})
		}, testkit.WithSize(500, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Sub")
		scroll.ScrollTo(0, 0)
		h.Frame()

		h.KeyPress(0, ui.KeyEnter)
		items.Set([]breadcrumb.Item{
			{ID: "home", Label: "Home", URL: "https://example.com/home"},
			{ID: "curr", Label: "Current"},
		})
		h.Frame()
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)

		if !h.Focused("Home") {
			t.Fatal("removing focused Sub did not hand off focus to adjacent Home link")
		}
		if len(h.OpenedURLs()) != 1 || h.OpenedURLs()[0] != "https://example.com/sub" {
			t.Fatalf("inherited Enter repeat opened Home after handoff: urls=%v", h.OpenedURLs())
		}
		if y := scroll.Y(); y != 0 {
			t.Fatalf("removal handoff scrolled outer ScrollView to Y=%.1f, want 0", y)
		}
	})

	t.Run("remove-last-link-falls-back-to-current-page-anchor", func(t *testing.T) {
		items := ui.NewSignalFunc([]breadcrumb.Item{
			{ID: "home", Label: "Home", URL: "https://example.com/home"},
			{ID: "curr", Label: "Current"},
		}, nil)
		var c *ui.Context

		h := testkit.New(t, func() {
			c = ui.Current()
			ui.Column().Style(s.Width(480), s.Gap(8)).Children(func() {
				ui.Button("Before")
				breadcrumb.Breadcrumb(items, breadcrumb.Options{})
				ui.Button("After")
			})
		}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Home")
		items.Set([]breadcrumb.Item{
			{ID: "curr", Label: "Current"},
		})
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) || !h.Focused("Current") {
			t.Fatalf("removing last link did not fall back to Current anchor: rootFocus=%v curr=%v",
				ui.Untrack(c.Root().FocusWithin), h.Focused("Current"))
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatal("Tab from Current anchor did not reach After")
		}
	})

	t.Run("unfolding-more-ancestors-hands-off-focus", func(t *testing.T) {
		items := ui.NewSignalFunc([]breadcrumb.Item{
			{ID: "home", Label: "Home", URL: "https://example.com/home"},
			{ID: "a", Label: "Alpha", URL: "https://example.com/a"},
			{ID: "b", Label: "Beta", URL: "https://example.com/b"},
			{ID: "curr", Label: "Current"},
		}, nil)
		var c *ui.Context

		h := testkit.New(t, func() {
			c = ui.Current()
			ui.Column().Style(s.Width(480), s.Gap(8)).Children(func() {
				ui.Button("Before")
				breadcrumb.Breadcrumb(items, breadcrumb.Options{MaxItems: 3})
				ui.Button("After")
			})
		}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		_ = h.MustAccessByRole(ui.RoleMenuButton, "More ancestors")
		h.MustFocus("More ancestors")

		// Shorten path so folding disappears and Alpha mounts at slot 1.
		items.Set([]breadcrumb.Item{
			{ID: "home", Label: "Home", URL: "https://example.com/home"},
			{ID: "a", Label: "Alpha", URL: "https://example.com/a"},
			{ID: "curr", Label: "Current"},
		})
		h.Frame()

		if !ui.Untrack(c.Root().FocusWithin) || !h.Focused("Alpha") {
			t.Fatalf("unfolding More ancestors dropped or misrouted focus: rootFocus=%v alpha=%v home=%v",
				ui.Untrack(c.Root().FocusWithin), h.Focused("Alpha"), h.Focused("Home"))
		}
		h.Key(0, ui.KeyTab)
		if !h.Focused("After") {
			t.Fatal("Tab after unfolding handoff did not advance to After")
		}
	})

	t.Run("same-flush-remove-and-mutate-retained-item", func(t *testing.T) {
		t.Run("link-to-plain-text-falls-back-to-current", func(t *testing.T) {
			items := ui.NewSignalFunc([]breadcrumb.Item{
				{ID: "a", Label: "Alpha", URL: "https://example.com/a"},
				{ID: "b", Label: "Beta", URL: "https://example.com/b"},
				{ID: "z", Label: "Zeta"},
			}, nil)
			var c *ui.Context

			h := testkit.New(t, func() {
				c = ui.Current()
				breadcrumb.Breadcrumb(items, breadcrumb.Options{})
			}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustFocus("Alpha")
			items.Set([]breadcrumb.Item{
				{ID: "b", Label: "Beta"},
				{ID: "z", Label: "Zeta"},
			})
			h.Frame()
			h.Frame()

			if !ui.Untrack(c.Root().FocusWithin) || !h.Focused("Zeta") {
				t.Fatalf("link->plain-text fallback failed: rootFocus=%v zeta=%v", ui.Untrack(c.Root().FocusWithin), h.Focused("Zeta"))
			}
		})

		t.Run("plain-text-or-current-to-link-focuses-new-link", func(t *testing.T) {
			for _, startCurrent := range []bool{false, true} {
				name := "plain-to-link"
				if startCurrent {
					name = "current-to-link"
				}
				t.Run(name, func(t *testing.T) {
					initItems := []breadcrumb.Item{
						{ID: "a", Label: "Alpha", URL: "https://example.com/a"},
						{ID: "b", Label: "Beta"},
					}
					if !startCurrent {
						initItems = append(initItems, breadcrumb.Item{ID: "z", Label: "Zeta"})
					}
					items := ui.NewSignalFunc(initItems, nil)

					h := testkit.New(t, func() {
						breadcrumb.Breadcrumb(items, breadcrumb.Options{})
					}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
					h.SetLocale("en")
					h.Frame()

					h.MustFocus("Alpha")
					items.Set([]breadcrumb.Item{
						{ID: "b", Label: "Beta", URL: "https://example.com/b"},
						{ID: "z", Label: "Zeta"},
					})
					h.Frame()
					h.Frame()

					if !h.Focused("Beta") {
						t.Fatalf("%s: expected Beta link to take focus (zetaFocused=%v)", name, h.Focused("Zeta"))
					}
				})
			}
		})

		t.Run("link-to-menu-focuses-menu-without-owned-writes", func(t *testing.T) {
			items := ui.NewSignalFunc([]breadcrumb.Item{
				{ID: "a", Label: "Alpha", URL: "https://example.com/a"},
				{ID: "b", Label: "Beta", URL: "https://example.com/b"},
				{ID: "z", Label: "Zeta"},
			}, nil)

			h := testkit.New(t, func() {
				breadcrumb.Breadcrumb(items, breadcrumb.Options{})
			}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustFocus("Alpha")
			items.Set([]breadcrumb.Item{
				{ID: "b", Label: "Beta", Children: []breadcrumb.Item{
					{ID: "sub", Label: "Sub", URL: "https://example.com/sub"},
				}},
				{ID: "z", Label: "Zeta"},
			})
			h.Frame()
			h.Frame()

			if !h.Focused("Beta") {
				t.Fatalf("link->menu did not focus Beta trigger (zetaFocused=%v)", h.Focused("Zeta"))
			}
			if owned := h.OwnedWrites(); len(owned) != 0 {
				t.Fatalf("link->menu recorded owned signal writes: %v", owned)
			}
		})

		t.Run("same-kind-disabled-to-enabled", func(t *testing.T) {
			for _, kind := range []string{"external-link", "path-link", "menu"} {
				t.Run(kind, func(t *testing.T) {
					makeB := func(dis bool) breadcrumb.Item {
						switch kind {
						case "external-link":
							return breadcrumb.Item{ID: "b", Label: "Beta", URL: "https://example.com/b", Disabled: dis}
						case "path-link":
							return breadcrumb.Item{ID: "b", Label: "Beta", URL: "/beta", Disabled: dis}
						default:
							return breadcrumb.Item{
								ID: "b", Label: "Beta", Disabled: dis,
								Children: []breadcrumb.Item{{ID: "sub", Label: "Sub", URL: "https://example.com/sub"}},
							}
						}
					}
					items := ui.NewSignalFunc([]breadcrumb.Item{
						{ID: "a", Label: "Alpha", URL: "https://example.com/a"},
						makeB(true),
						{ID: "z", Label: "Zeta"},
					}, nil)

					h := testkit.New(t, func() {
						breadcrumb.Breadcrumb(items, breadcrumb.Options{})
					}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
					h.SetLocale("en")
					h.Frame()

					h.MustFocus("Alpha")
					items.Set([]breadcrumb.Item{
						makeB(false),
						{ID: "z", Label: "Zeta"},
					})
					ui.Flush()
					h.Frame()
					h.Frame()

					if !h.Focused("Beta") {
						t.Fatalf("%s: expected re-enabled Beta to take focus (zetaFocused=%v)", kind, h.Focused("Zeta"))
					}
				})
			}
		})
	})

	t.Run("mid-wait-host-blur-and-redirect", func(t *testing.T) {
		for _, action := range []string{"blur", "redirect", "handoff"} {
			t.Run(action, func(t *testing.T) {
				phase := ui.NewSignal(0)
				var c *ui.Context
				var outside ui.Element

				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Width(480), s.Gap(8)).Children(func() {
						outside = ui.Button("Outside")
						breadcrumb.Breadcrumb(func() []breadcrumb.Item {
							if phase.Get() == 0 {
								return []breadcrumb.Item{
									{ID: "a", Label: "Alpha", URL: "https://example.com/a"},
									{ID: "b", Label: "Beta"},
									{ID: "z", Label: "Zeta"},
								}
							}
							return []breadcrumb.Item{
								{ID: "b", Label: "Beta", URL: "https://example.com/b"},
								{ID: "z", Label: "Zeta"},
							}
						}, breadcrumb.Options{})
					})
					m := ui.NewMemo(phase.Get)
					n := ui.NewMemo(m.Get)
					ui.Watch(n.Get, func(v, _ int) {
						if v == 1 {
							switch action {
							case "blur":
								c.Blur()
							case "redirect":
								outside.Focus()
							}
						}
					})
				}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				h.MustFocus("Alpha")
				phase.Set(1)
				ui.Flush()
				h.Frame()
				h.Frame()

				switch action {
				case "blur":
					if ui.Untrack(c.Root().FocusWithin) || h.Focused("Beta") || h.Focused("Zeta") {
						t.Fatalf("mid-wait host c.Blur() overridden: rootFocus=%v beta=%v zeta=%v",
							ui.Untrack(c.Root().FocusWithin), h.Focused("Beta"), h.Focused("Zeta"))
					}
				case "redirect":
					if !outside.Focused() {
						t.Fatal("mid-wait host redirect to Outside overridden")
					}
				case "handoff":
					if !h.Focused("Beta") {
						t.Fatalf("expected normal handoff to Beta link (zetaFocused=%v)", h.Focused("Zeta"))
					}
				}
			})
		}
	})

	t.Run("link-to-plain-text-clears-stale-focus-across-publishes", func(t *testing.T) {
		items := ui.NewSignalFunc([]breadcrumb.Item{
			{ID: "a", Label: "Alpha", URL: "https://example.com/a"},
			{ID: "b", Label: "Beta", URL: "https://example.com/b"},
			{ID: "z", Label: "Zeta"},
		}, nil)
		var c *ui.Context

		h := testkit.New(t, func() {
			c = ui.Current()
			breadcrumb.Breadcrumb(items, breadcrumb.Options{})
		}, testkit.WithSize(520, 140), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Alpha")

		// Publish 1: convert Alpha from link to non-interactive plain text and blur.
		items.Set([]breadcrumb.Item{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta", URL: "https://example.com/b"},
			{ID: "z", Label: "Zeta"},
		})
		ui.Flush()
		c.Blur()
		h.Frame()
		h.Frame()
		if ui.Untrack(c.Root().FocusWithin) {
			t.Fatal("setup: expected root to have no focus after blur")
		}

		// Publish 2: delete plain-text Alpha; must NOT steal focus to Beta.
		items.Set([]breadcrumb.Item{
			{ID: "b", Label: "Beta", URL: "https://example.com/b"},
			{ID: "z", Label: "Zeta"},
		})
		h.Frame()
		h.Frame()
		if ui.Untrack(c.Root().FocusWithin) || h.Focused("Beta") {
			t.Fatalf("deleting blurred plain-text Alpha stole focus: rootFocus=%v beta=%v",
				ui.Untrack(c.Root().FocusWithin), h.Focused("Beta"))
		}
	})

	t.Run("respects-external-focus-host-blur-and-explicit-redirect", func(t *testing.T) {
		for _, mode := range []string{"external", "blur-before-flush", "blur-after-flush", "redirect", "inactive", "hidden"} {
			t.Run(mode, func(t *testing.T) {
				items := ui.NewSignalFunc([]breadcrumb.Item{
					{ID: "home", Label: "Home", URL: "https://example.com/home"},
					{ID: "sub", Label: "Sub", URL: "https://example.com/sub"},
					{ID: "curr", Label: "Current"},
				}, nil)
				var c *ui.Context
				var outside ui.Element

				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Width(480), s.Gap(8)).Children(func() {
						outside = ui.Button("Outside")
						breadcrumb.Breadcrumb(items, breadcrumb.Options{})
					})
				}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				next := []breadcrumb.Item{
					{ID: "home", Label: "Home", URL: "https://example.com/home"},
					{ID: "curr", Label: "Current"},
				}

				switch mode {
				case "external":
					outside.Focus()
					h.Frame()
					items.Set(next)
					h.Frame()
					if !outside.Focused() {
						t.Fatal("unfocused breadcrumb removal stole external focus")
					}
				case "blur-before-flush":
					h.MustFocus("Sub")
					items.Set(next)
					c.Blur()
					h.Frame()
					if ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("breadcrumb removal handoff overrode host c.Blur() before flush")
					}
				case "blur-after-flush":
					h.MustFocus("Sub")
					items.Set(next)
					ui.Flush()
					c.Blur()
					h.Frame()
					if ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("breadcrumb removal handoff overrode host c.Blur() after flush")
					}
				case "redirect":
					h.MustFocus("Sub")
					items.Set(next)
					outside.Focus()
					h.Frame()
					if !outside.Focused() {
						t.Fatal("breadcrumb removal handoff overrode explicit host focus redirect")
					}
				case "inactive":
					h.MustFocus("Sub")
					h.SetWindowActive(false)
					items.Set(next)
					h.Frame()
					if h.Focused("Home") {
						t.Fatal("breadcrumb removal handoff focused Home while window inactive")
					}
				case "hidden":
					h.MustFocus("Sub")
					h.SetWindowHidden(true)
					items.Set(next)
					h.Frame()
					if h.Focused("Home") {
						t.Fatal("breadcrumb removal handoff focused Home while window hidden")
					}
				}
			})
		}
	})
}
