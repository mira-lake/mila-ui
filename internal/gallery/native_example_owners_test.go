package gallery

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// newGalleryRouteTester keeps one text system warm. Each case mounts a
// fresh gallery under its own key.
func newGalleryRouteTester(t testing.TB, width, height float32) (*ui.Tester, func(string, func()) func()) {
	t.Helper()
	type route struct {
		key  string
		view func()
	}
	current := ui.NewSignal[*route](nil)
	tt := newGalleryTester(t, func() {
		ui.DynamicOn(current.Get, func(r *route) {
			if r != nil {
				ui.Box().Key(r.key).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(r.view)
			}
		})
	}, width, height)
	return tt, func(key string, view func()) func() {
		current.Set(&route{key, view})
		tt.Frame()
		return func() {
			current.Set(nil)
			tt.Frame()
			tt.MoveTo(ui.Point{X: -1, Y: -1})
		}
	}
}

func TestNativeExampleDetailModuleRoundTrips(t *testing.T) {
	ids := append(append(append([]string{}, codeEditorIDs...), codeBlockIDs...), fileTreeIDs...)
	ids = append(ids, diffViewerIDs...)
	ids = append(ids, markdownReaderIDs...)
	ids = append(ids, textDiffIDs...)
	ids = append(ids, inlineEditIDs...)
	ids = append(ids, annotationIDs...)
	tt, mount := newGalleryRouteTester(t, 1440, 1000)
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			s := New()
			entry, _ := lookupCatalogKeyForTest(id)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.Code)
			defer mount(id, s.View)()
			defer s.Close()
			for range 2 {
				moduleLabel := navigationText("zh-Hans", entry.NavigationModule)
				if err := tt.Click(moduleLabel); err != nil {
					// Deep variants inside a large module may have been revealed below the
					// module header; scroll back to the top of the sidebar before clicking it.
					s.NavScroll.ScrollTo(0, 0)
					tt.Frame()
					if err := tt.Click(moduleLabel); err != nil {
						t.Fatal(err)
					}
				}
				if s.Mode != "module" {
					t.Fatal("module row did not navigate")
				}
				s.activeContentsState().jump(entry.Code)
				tt.Frame()
				if !tt.HasText(displayName("zh-Hans", entry)) {
					t.Fatal("module lost its form")
				}
				if i := markdownReaderIndex(id); i >= 0 && s.MarkdownReaders.Forms[i] == s.MarkdownReaders.Modules[i] {
					t.Fatal("markdown owners are shared")
				}
				if i := diffViewerIndex(id); i >= 0 && s.DiffViewers.Forms[i] == s.DiffViewers.Modules[i] {
					t.Fatal("diff owners are shared")
				}
				if i := inlineEditIndex(id); i >= 0 && s.InlineEdits.Forms[i] == s.InlineEdits.Modules[i] {
					t.Fatal("inline edit owners are shared")
				}
				if i := annotationIndex(id); i >= 0 && s.Annotations.Forms[i] == s.Annotations.Modules[i] {
					t.Fatal("annotation owners are shared")
				}
				if i := textDiffIndex(id); i >= 0 && s.TextDiffs.Forms[i] == s.TextDiffs.Modules[i] {
					t.Fatal("text diff owners are shared")
				}
				if i := codeEditorIndex(id); i >= 0 && s.CodeEditors.Forms[i] == s.CodeEditors.Modules[i] {
					t.Fatal("editor owners are shared")
				}
				if i := codeBlockIndex(id); i >= 0 && s.CodeBlocks.Forms[i].reader(i) == s.CodeBlocks.Modules[i].reader(i) {
					t.Fatal("native reader owners are shared")
				}
				if i := fileTreeIndex(id); i >= 0 && s.FileTrees.Forms[i] == s.FileTrees.Modules[i] {
					t.Fatal("native tree owners are shared")
				}
				s.RestoreBrowserLocation("#components/" + codeForKeyForTest(id))
				tt.Frame()
				if s.Mode != "" || !tt.HasText(entry.Code) {
					t.Fatal("could not return to detail")
				}
			}
		})
	}
}

func TestNativeModuleOwnersAreLazyAndSeparate(t *testing.T) {
	for _, family := range []string{"code-editor", "code-display", "file-tree", "diff-viewer", "markdown-reader"} {
		t.Run(family, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/module/" + family)
			newGalleryTester(t, s.View, 1440, 1000)
			for i, d := range s.MarkdownReaders.Modules {
				if s.MarkdownReaders.Forms[i] != nil || s.MarkdownReaders.Previews[i] != nil {
					t.Fatal("module constructed unrelated markdown owners")
				}
				if d != nil && d != s.MarkdownReaders.module(i) {
					t.Fatal("module replaced markdown state")
				}
			}
			for i, d := range s.DiffViewers.Modules {
				if s.DiffViewers.Forms[i] != nil || s.DiffViewers.Previews[i] != nil {
					t.Fatal("module constructed unrelated diff owners")
				}
				if d != nil && d != s.DiffViewers.module(i) {
					t.Fatal("diff module replaced state")
				}
			}
			for i, d := range s.CodeEditors.Modules {
				if s.CodeEditors.Forms[i] != nil || s.CodeEditors.Previews[i] != nil {
					t.Fatal("module constructed unrelated editor owners")
				}
				if d != nil && d != s.CodeEditors.module(i) {
					t.Fatal("module replaced its retained editor")
				}
			}
			for i, d := range s.CodeBlocks.Modules {
				if s.CodeBlocks.Forms[i] != nil || s.CodeBlocks.Previews[i] != nil {
					t.Fatal("module constructed unrelated reader owners")
				}
				if d != nil && d != s.CodeBlocks.module(i) {
					t.Fatal("module replaced its retained reader")
				}
			}
			for i, d := range s.FileTrees.Modules {
				if s.FileTrees.Forms[i] != nil || s.FileTrees.Previews[i] != nil {
					t.Fatal("module constructed unrelated tree owners")
				}
				if d != nil && d != s.FileTrees.module(i) {
					t.Fatal("module replaced its retained tree")
				}
			}
		})
	}
}

func TestBrowserDateExampleSlots(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	var calendars calendarFamily
	var reels dateReelFamily
	checkSlots := func() {
		t.Helper()
		if s.Calendars != calendars || s.DateReels != reels {
			t.Fatal("unexpected date example allocated, replaced, or released")
		}
	}
	checkSlots()
	date, _ := LookupCatalogCode("DatePicker-01")
	reel, _ := LookupCatalogCode("DateReel-03")
	for _, e := range []CatalogEntry{date, reel} {
		s.withModuleStage(e.Code, func() { e.sections(s) })
	}
	calendars.Modules[3], reels.Modules[2] = s.Calendars.Modules[3], s.DateReels.Modules[2]
	if calendars.Modules[3] == nil || reels.Modules[2] == nil {
		t.Fatal("module did not create its date examples")
	}
	checkSlots()

	s.RestoreBrowserLocation("#components?q=" + date.Code)
	tt := newGalleryTester(t, s.View, 1280, 900)
	calendars.Previews[3] = s.Calendars.Previews[3]
	if calendars.Previews[3] == nil || calendars.Previews[3] == calendars.Modules[3] {
		t.Fatal("calendar preview needs its own state")
	}
	checkSlots()
	visit := func(route string) {
		s.RestoreBrowserLocation(route)
		tt.Frame()
	}
	visit("#components?q=" + reel.Code)
	reels.Previews[2] = s.DateReels.Previews[2]
	if reels.Previews[2] == nil || reels.Previews[2] == reels.Modules[2] {
		t.Fatal("date reel preview needs its own state")
	}
	checkSlots()

	form := s.Calendars.Forms.at(3)
	form.Field.SetOpen(true)
	calendars.Forms[3] = form
	visit("#components/" + date.Code)
	if !form.Field.Open() || form == calendars.Modules[3] || form == calendars.Previews[3] {
		t.Fatal("calendar form lost its preset or shared state")
	}
	checkSlots()
	other := s.DateReels.Forms.at(2)
	other.MinuteStep.Set(20)
	reels.Forms[2] = other
	visit("#components/" + reel.Code)
	visit("#components/" + date.Code)
	visit("#components/" + reel.Code)
	if other.MinuteStep.Peek() != 20 || other == reels.Modules[2] || other == reels.Previews[2] {
		t.Fatal("date reel form lost its preset or shared state")
	}
	checkSlots()
	s.Close()
	s.Close()
	calendars, reels = calendarFamily{}, dateReelFamily{}
	checkSlots()
}

func TestAllModulesDetailRoundTrips(t *testing.T) {
	tt, mount := newGalleryRouteTester(t, 1440, 1000)
	for _, entry := range Catalog() {
		if entry.Legacy || entry.NavigationGroup == "" || entry.NavigationModule == "" {
			continue
		}
		modKey := browserModuleKey(entry.NavigationGroup, entry.NavigationModule)
		slug := browserModuleSlug(modKey)
		func() {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + entry.Code)
			if entry.Code == "DatePicker-01" {
				s.Calendars.Forms.at(3).Field.SetOpen(true)
			}
			defer s.Close()
			defer mount(entry.Code, s.View)()
			checkDetail := func() {
				t.Helper()
				if s.Mode != "" || s.Code != entry.Code || !s.Browser.DetailBuilt || !s.Browser.detailBody.Valid() || !tt.HasText(entry.Code) {
					t.Fatalf("expected mounted detail %s, got mode=%q code=%q", entry.Code, s.Mode, s.Code)
				}
			}
			checkDetail()
			s.RestoreBrowserLocation("#components/module/" + slug)
			tt.Frame()
			if s.Mode != "module" || s.Browser.lastRenderedModule != modKey || len(s.moduleDocumentState(modKey).moduleSections) == 0 {
				t.Fatalf("%s did not mount module %q", entry.Code, modKey)
			}
			s.RestoreBrowserLocation("#components/" + entry.Code)
			tt.Frame()
			checkDetail()
		}()
	}
}

func TestStandaloneDirectoryTracksNavigation(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	first, _ := LookupCatalogCode("Working-01")
	next, _ := LookupCatalogCode("Working-02")
	s.Code, s.Mode = first.Code, ""
	tt := newGalleryTester(t, s.View, 600, 1024)
	tt.SetLocale("en")
	directory := galleryText("en", "shellDirectory")
	check := func(label, want string) {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RolePopUpButton, label)
		if !ok || item.Offscreen || item.Value != want {
			t.Fatalf("%s selection = %q, want %q", label, item.Value, want)
		}
	}
	check(directory, first.Name)
	scroll := s.Scroll[first.Code]
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Frame()
	mustClick(t, tt, stateCopy("en", "OpenExample"))
	check(directory, next.Name)
	mustClick(t, tt, directory)
	if first.slot < next.slot {
		for range next.slot - first.slot {
			tt.Key(0, ui.KeyUp)
		}
	} else {
		for range first.slot - next.slot {
			tt.Key(0, ui.KeyDown)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if s.Code != first.Code {
		t.Fatal("directory did not navigate back to the first example")
	}
	tt.Resize(1280, 900)
	for _, category := range []string{first.Category, ""} {
		s.Category = category
		s.routeChanged()
		tt.Frame()
		if category == "" {
			category = "全部分类"
		}
		check(galleryText("en", "shellCategoryFilter"), catalogCategoryLabel("en", category))
	}
}
