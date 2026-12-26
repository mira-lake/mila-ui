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
			english: "Load More Pagination",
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
	tt := newGalleryTester(t, s.View, 1280, 1000)
	tt.SetLocale("en")
	demo := &s.Paginations.Forms[0]

	entry0, _ := LookupCatalogCode("Pagination-01")
	initial := compiledExample("Pagination-01")
	if browserUsage()["pagination"] != initial {
		t.Fatal("browserUsage differs from Pagination-01 compiled example")
	}

	click := func(role ui.AccessRole, label string) {
		t.Helper()
		a, ok := tt.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %v %q", role, label)
		}
		tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		tt.Advance(time.Second)
	}

	// Initial demo has 6 pages starting at Page 2 ([1..5]); clicking Page 5 slides Page 6 into view.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Page 6"); ok {
		t.Fatal("Page 6 should not be in the initial [1..5] window")
	}
	click(ui.RoleButton, "Page 5")
	if demo.Page.Peek() != 5 {
		t.Fatalf("Page = %d after clicking Page 5, want 5", demo.Page.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Page 6"); !ok {
		t.Fatal("expected Page 6 to slide into the window after clicking Page 5")
	}

	click(ui.RoleRadio, "12 pages")
	if demo.PageCount.Peek() != 12 {
		t.Fatalf("preset 12 pages not reflected: count=%d", demo.PageCount.Peek())
	}

	click(ui.RoleCheckBox, "Busy")
	if !demo.Busy.Peek() {
		t.Fatal("Busy setting did not update PageNav")
	}
	if nav, ok := tt.AccessByRole(ui.RoleNavigation, "Pagination"); !ok || !nav.Busy {
		t.Fatalf("Busy setting did not reach navigation semantics: %+v", nav)
	}
	click(ui.RoleButton, "Page 6")
	if demo.Page.Peek() != 5 {
		t.Fatal("Busy PageNav accepted a navigation intent")
	}
	if detail := entry0.sections(s); detail.BuildCode != nil || detail.resolveCode() != initial {
		t.Fatalf("Pagination-01 code drifted under live toggles (dynamic=%v)", detail.BuildCode != nil)
	}

	for _, codeName := range []string{"Pagination-01", "Pagination-02"} {
		entry, _ := LookupCatalogCode(codeName)
		want := compiledExample(codeName)
		for _, lang := range []string{"zh-Hans", "en"} {
			s.locale = lang
			detail := entry.sections(s)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s snippet drifted (lang=%s dynamic=%v)", codeName, lang, detail.BuildCode != nil)
			}
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc example() {\n"+want+"\n}", 0); err != nil {
			t.Fatalf("%s invalid Go snippet: %v\n%s", codeName, err, want)
		}
	}

	var state State
	state.Paginations.Forms[0].ensureInit(0)
	state.Paginations.Modules[0].ensureInit(0)
	state.Paginations.Previews[0].ensureInit(0)
	state.Paginations.Forms[0].Page.Set(5)
	if state.Paginations.Modules[0].Page.Peek() != 2 || state.Paginations.Previews[0].Page.Peek() != 2 {
		t.Fatal("Forms, Modules and Previews must keep independent pagination state")
	}
}

func TestPaginationLoadMoreFormModesAndIdle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Pagination-02")
	tt := newGalleryTester(t, s.View, 1280, 1000)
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
	tt.ClickAt(ui.Point{X: load.Bounds.X + load.Bounds.W/2, Y: load.Bounds.Y + load.Bounds.H/2})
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
	if !tt.FrameRequested() {
		t.Fatal("PageNav in the registered detail did not animate")
	}
	s.RestoreBrowserLocation("#components/Pagination-02")
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("switching away from moving PageNav left pending frames")
	}
	assertStatus("Page 3 · 10 per page · 30 loaded · 30 total")
	s.RestoreBrowserLocation("#components/Pagination-01")
	tt.Frame()
	if !tt.Animating() && tt.Timers() == 0 && tt.FrameRequested() {
		// Mounted availability probes notify reactive subscribers once after first paint.
		tt.Frame()
	}
	p, ok := tt.AccessByRole(ui.RoleButton, "Page 5")
	if !ok || p.Current != ui.CurrentPage || tt.FrameRequested() {
		t.Fatalf("return to PageNav did not restore the settled page: %+v", p)
	}
}

func TestPaginationMountedControlsAndReadout(t *testing.T) {
	var pages, load paginationDemo
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() {
			renderPaginationStage(&pages, 0)
			renderPaginationSettings(&pages, 0)

		})
	}, 1100, 640)
	tt.SetLocale("en")
	mustClick(t, tt, "Page 5")
	if !tt.HasText("Showing items 41–50 of 60") {
		t.Fatal("page change did not update the readout")
	}
	mustClick(t, tt, "3 pages")
	if pages.Page.Peek() != 3 || !tt.HasText("Showing items 21–30 of 30") {
		t.Fatal("smaller preset failed to clamp the visible page")
	}
	tt = newGalleryTester(t, func() {
		ui.Column().Children(func() { renderPaginationStage(&load, 1); renderPaginationSettings(&load, 1) })
	}, 1100, 480)
	tt.SetLocale("en")
	mustClick(t, tt, "Load more")
	if !tt.HasText("Page 2 · 10 per page · 20 loaded · Total unknown") {
		t.Fatal("append status did not advance")
	}
	mustClick(t, tt, "Previous/next mode")
	mustClick(t, tt, "Previous page")
	if load.StatusPage.Peek() != 1 || load.Loaded.Peek() != 20 {
		t.Fatal("previous page discarded loaded records")
	}
	load.Busy.Set(true)
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleButton, "Next page"); !ok || !a.Disabled {
		t.Fatal("busy did not disable the cursor action")
	}
}

func TestPaginationCopyAtSecondPage(t *testing.T) {
	code := compiledExample("Pagination-02")
	for _, part := range []string{"table.Pagination(table.PageOptions{", "Page:     model.Page.Get", "Loaded:   model.Loaded.Get", "HasMore: func() bool", "model.Page.Set(", "model.Loaded.Set("} {
		if !strings.Contains(code, part) {
			t.Fatalf("Pagination-02 compiled snippet lacks %q:\n%s", part, code)
		}
	}
	for _, tc := range []struct {
		more                  bool
		first, second, status string
		page, loaded          int
	}{
		{false, "Next page", "Previous page", "Page 1 · 10 per page · 20 loaded · Total unknown", 1, 20},
		{true, "Load more", "Load more", "Page 3 · 10 per page · 30 loaded · Total unknown", 3, 30},
	} {
		t.Run(tc.second, func(t *testing.T) {
			var d paginationDemo
			d.ensureInit(1)
			d.More.Set(tc.more)
			tt := newGalleryTester(t, func() { renderPaginationStage(&d, 1) }, 950, 200)
			tt.SetLocale("en")
			mustClick(t, tt, tc.first)
			if d.StatusPage.Peek() != 2 || d.Loaded.Peek() != 20 {
				t.Fatalf("first click state = (%d, %d), want (2, 20)", d.StatusPage.Peek(), d.Loaded.Peek())
			}
			mustClick(t, tt, tc.second)
			if !tt.HasText(tc.status) {
				t.Fatalf("live collection did not reach %q", tc.status)
			}
			if a, ok := tt.AccessByRole(ui.RoleButton, tc.second); !ok || !a.Disabled {
				t.Fatalf("boundary action is still available: %+v", a)
			}
			if d.StatusPage.Peek() != tc.page || d.Loaded.Peek() != tc.loaded {
				t.Fatalf("state after %q = (%d, %d), want (%d, %d)", tc.second, d.StatusPage.Peek(), d.Loaded.Peek(), tc.page, tc.loaded)
			}
		})
	}
}
