package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPaginationCatalogIdentitiesAndLocalization(t *testing.T) {
	for code, want := range map[string]struct {
		id      string
		page    int
		english string
		purpose string
	}{
		"Pagination-01": {
			id:      "pagination-pages",
			page:    630,
			english: "Page Number Pagination",
			purpose: "Five-page sliding window and spring-animated current-page disc for bounded 1-based page navigation.",
		},
		"Pagination-02": {
			id:      "pagination-load-more",
			page:    631,
			english: "Collection Status and Load More Pagination",
			purpose: "Truthful collection status and cursor/append pagination for unknown or bounded totals without inventing a final page.",
		},
	} {
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatalf("missing catalog entry %s", code)
		}
		if entry.ID != want.id || entry.Index != want.page || entry.EnglishName != want.english {
			t.Fatalf("%s = (%s, %d, %q), want (%s, %d, %q)", code, entry.ID, entry.Index, entry.EnglishName, want.id, want.page, want.english)
		}
		if got := catalogText("en", entry, "purpose"); got != want.purpose {
			t.Fatalf("%s English purpose = %q, want %q", code, got, want.purpose)
		}
		if got := catalogText("zh-Hans", entry, "purpose"); got == "" || got == want.purpose {
			t.Fatalf("%s missing distinct Chinese purpose: %q", code, got)
		}
	}

	s := New()
	defer s.Close()
	s.RestoreBrowserLocation("#components/module/pagination")
	if s.Mode != "module" || s.BrowserLocation() != "#components/module/pagination" {
		t.Fatalf("module route = (%q, %q), want (module, #components/module/pagination)", s.Mode, s.BrowserLocation())
	}
	if navigationText("en", "分页") != "Pagination" || navigationText("zh-Hans", "分页") != "分页" {
		t.Fatalf("unexpected module labels: en=%q zh=%q", navigationText("en", "分页"), navigationText("zh-Hans", "分页"))
	}
}

func TestPaginationInteractiveStageAndSourceCache(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Pagination-01")
	tt := ui.NewTester(s.View, 1280, 1000)
	tt.SetLocale("en")
	demo := &s.Paginations.Forms[0]

	initial := demo.source(0, "en")
	if browserUsage()["pagination"] != initial {
		t.Fatal("browserUsage differs from Pagination-01 initial source")
	}

	click := func(role ui.Role, label string) {
		t.Helper()
		a, ok := tt.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %v %q", role, label)
		}
		tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
		tt.Advance(time.Second)
	}

	// Initial demo has 6 pages starting at Page 2 ([1..5]); clicking Page 5 slides Page 6 into view.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Page 6"); ok {
		t.Fatal("Page 6 should not be in the initial [1..5] window")
	}
	click(ui.RoleButton, "Page 5")
	if demo.Page != 5 {
		t.Fatalf("Page = %d after clicking Page 5, want 5", demo.Page)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Page 6"); !ok {
		t.Fatal("expected Page 6 to slide into the window after clicking Page 5")
	}
	if code := demo.source(0, "en"); !strings.Contains(code, "page := 5") || code == initial {
		t.Fatalf("source did not track page change:\n%s", code)
	}

	click(ui.RoleButton, "12 pages")
	if demo.PageCount != 12 || !strings.Contains(demo.source(0, "en"), "PageCount:    12") {
		t.Fatalf("preset 12 pages not reflected: count=%d", demo.PageCount)
	}

	click(ui.RoleCheckBox, "Busy")
	if !demo.Busy || !strings.Contains(demo.source(0, "en"), "Busy:         true") {
		t.Fatal("Busy setting did not update PageNav and its snippet")
	}
	if nav, ok := tt.AccessByRole(ui.RoleNavigation, "Pagination"); !ok || !nav.Busy {
		t.Fatalf("Busy setting did not reach navigation semantics: %+v", nav)
	}
	click(ui.RoleButton, "Page 6")
	if demo.Page != 5 {
		t.Fatal("Busy PageNav accepted a navigation intent")
	}

	for index := range 2 {
		var d paginationDemo
		code := d.source(index, "en")
		if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc example() {\n"+code+"\n}", 0); err != nil {
			t.Fatalf("form %d invalid Go snippet: %v\n%s", index, err, code)
		}
		if allocs := testing.AllocsPerRun(100, func() { d.source(index, "en") }); allocs != 0 {
			t.Fatalf("form %d unchanged source allocated %.1f times", index, allocs)
		}
	}

	var state State
	state.Paginations.Forms[0].ensureInit(0)
	state.Paginations.Modules[0].ensureInit(0)
	state.Paginations.Previews[0].ensureInit(0)
	state.Paginations.Forms[0].Page = 5
	if state.Paginations.Modules[0].Page != 2 || state.Paginations.Previews[0].Page != 2 {
		t.Fatal("Forms, Modules and Previews must keep independent pagination state")
	}
}

func TestPaginationLoadMoreFormModesAndIdle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Pagination-02")
	tt := ui.NewTester(s.View, 1280, 1000)
	tt.SetLocale("en")

	assertStatus := func(want string) {
		t.Helper()
		if !tt.HasText(want) {
			t.Fatalf("missing collection status %q", want)
		}
	}
	assertAction := func(label string, disabled bool) ui.AccessInfo {
		t.Helper()
		a, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || a.Disabled != disabled {
			t.Fatalf("%s disabled=%v, got %+v (found=%v)", label, disabled, a, ok)
		}
		return a
	}
	assertStatus("Page 1 · 10 per page · 10 loaded · Total unknown")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Previous page"); ok {
		t.Fatal("append mode exposed a previous-page action")
	}
	mustClick(t, tt, "Busy")
	load := assertAction("Load more", true)
	if !load.Busy || !tt.HasText("Loading…") {
		t.Fatalf("busy Load more lacked busy semantics or loading status: btn=%+v texts=%v", load, tt.Texts())
	}
	tt.ClickAt(load.Bounds.X+load.Bounds.W/2, load.Bounds.Y+load.Bounds.H/2)
	assertStatus("Page 1 · 10 per page · 10 loaded · Total unknown")
	mustClick(t, tt, "Busy")
	if tt.HasText("Loading…") {
		t.Fatal("clearing Busy left Loading… status visible")
	}
	mustClick(t, tt, "Load more")
	assertStatus("Page 2 · 10 per page · 20 loaded · Total unknown")
	mustClick(t, tt, "Load more")
	assertStatus("Page 3 · 10 per page · 30 loaded · Total unknown")
	exhausted := assertAction("Load more", true)
	if exhausted.Busy || tt.HasText("Loading…") {
		t.Fatalf("exhausted Load more looked busy: %+v", exhausted)
	}
	mustClick(t, tt, "Known total (30)")
	assertStatus("Page 3 · 10 per page · 30 loaded · 30 total")
	mustClick(t, tt, "Previous/next mode")
	assertAction("Next page", true)
	mustClick(t, tt, "Previous page")
	assertStatus("Page 2 · 10 per page · 30 loaded · 30 total")
	assertAction("Next page", false)
	mustClick(t, tt, "Next page")
	assertAction("Next page", true)

	s.RestoreBrowserLocation("#components/Pagination-01")
	tt.Frame()
	mustClick(t, tt, "Page 5")
	if !tt.FramePending() {
		t.Fatal("PageNav in the registered detail did not animate")
	}
	s.RestoreBrowserLocation("#components/Pagination-02")
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("switching away from moving PageNav left pending frames")
	}
	assertStatus("Page 3 · 10 per page · 30 loaded · 30 total")
	s.RestoreBrowserLocation("#components/Pagination-01")
	tt.Frame()
	p, ok := tt.AccessByRole(ui.RoleButton, "Page 5")
	if !ok || p.Current != ui.CurrentPage || tt.FramePending() {
		t.Fatalf("return to PageNav did not restore the settled page: %+v", p)
	}
}
