package breadcrumb_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
)

func TestHeldEnterAfterNavigation(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		t.Run(map[bool]string{false: "native", true: "explicit"}[explicit], func(t *testing.T) {
			r := ui.NewRouter("/docs?file=guide")
			r.Transition = ui.PageNone
			var opts breadcrumb.Options
			if explicit {
				opts.Router = r
			}

			h := testkit.New(t, func() {
				r.View(func(*ui.Route) {
					breadcrumb.Breadcrumb(func() []breadcrumb.Item {
						dest := "/docs"
						current := "Guide"

						if r.Location() == "/docs" {
							dest = "https://example.com/docs"
							current = "Index"
						}

						return []breadcrumb.Item{
							{ID: "docs", Label: "Docs", URL: dest},
							{ID: "cur", Label: current},
						}
					}, opts)
				})
			})

			h.Key(0, ui.KeyTab)
			if !h.Focused("Docs") {
				t.Fatal("no focus")
			}

			h.KeyPress(0, ui.KeyEnter)
			if r.Location() != "/docs" || len(h.OpenedURLs()) != 0 {
				t.Fatal("expected only local navigation")
			}

			if !h.Focused("Docs") {
				t.Fatal("replacement lost focus")
			}
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)

			if urls := h.OpenedURLs(); len(urls) != 0 {
				t.Errorf("held Enter opened %v", urls)
			}
			h.Key(0, ui.KeyEnter)
			if urls := h.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.com/docs" {
				t.Errorf("fresh Enter opened %v", urls)
			}
		})
	}
}

func TestHeldEnterAcrossExternalLinks(t *testing.T) {
	const first, second = "https://example.com/a", "https://example.com/b"
	url := ui.NewSignal(first)
	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb(func() []breadcrumb.Item {
			return []breadcrumb.Item{{ID: "docs", Label: "Docs", URL: url.Get()}, {ID: "current", Label: "Index"}}
		}, breadcrumb.Options{})
	})
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeyEnter)
	url.Set(second)
	h.Frame()
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if urls := h.OpenedURLs(); len(urls) != 1 || urls[0] != first {
		t.Fatalf("held Enter opened %v", urls)
	}
	h.Key(0, ui.KeyEnter)
	if urls := h.OpenedURLs(); len(urls) != 2 || urls[1] != second {
		t.Fatalf("fresh Enter opened %v", urls)
	}
}

func TestOverflowHeldEnter(t *testing.T) {
	r := ui.NewRouter("/")
	r.Transition = ui.PageNone

	h := testkit.New(t, func() {
		breadcrumb.Breadcrumb([]breadcrumb.Item{
			{ID: "r", Label: "Root"},
			{ID: "a", Label: "Alpha", URL: "/a"},
			{ID: "b", Label: "Beta", URL: "/b"},
			{ID: "n", Label: "Now"},
		}, breadcrumb.Options{
			MaxItems: 3,
			Router:   r,
		})
	})

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Alpha") {
		t.Fatal("item")
	}

	h.KeyPress(0, ui.KeyEnter)
	if h.HasText("Alpha") || r.Location() != "/a" {
		t.Fatal("first enter")
	}

	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if h.HasText("Alpha") {
		t.Fatal("menu reopened", r.Location())
	}
	h.Key(0, ui.KeyEnter)
	if !h.Focused("Alpha") {
		t.Fatal("fresh Enter did not reopen menu")
	}
}
