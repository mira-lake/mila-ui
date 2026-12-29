package breadcrumb_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
)

func TestHeldEnterAfterNavigation(t *testing.T) {
	r := ui.NewRouter("/docs?file=guide")
	r.Transition = ui.PageNone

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
			}, breadcrumb.Options{})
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
}
