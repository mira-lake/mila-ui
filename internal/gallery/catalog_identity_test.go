package gallery

import (
	"encoding/json"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func lookupCatalogKeyForTest(key string) (CatalogEntry, bool) {
	for _, entry := range Catalog() {
		if entry.key == key {
			return entry, true
		}
	}
	return CatalogEntry{}, false
}

func codeForKeyForTest(key string) string {
	entry, ok := lookupCatalogKeyForTest(key)
	if !ok {
		panic("unknown gallery test key: " + key)
	}
	return entry.Code
}

// Isolate the first access to process-wide caches without resetting live readers.
func inFreshGalleryProcess(t *testing.T) bool {
	t.Helper()
	const key = "MILA_GALLERY_COLD_TEST"
	if os.Getenv(key) == t.Name() {
		return true
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+strings.ReplaceAll(regexp.QuoteMeta(t.Name()), "/", "$/^")+"$")
	cmd.Env = append(os.Environ(), key+"="+t.Name())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("isolated %s: %v\n%s", t.Name(), err, out)
	}
	return false
}

func TestCatalogFirstLocale(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		t.Run(language, func(t *testing.T) {
			if !inFreshGalleryProcess(t) {
				return
			}
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components")
			// Mount the gallery after the host has set the first window locale.
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				ui.Show(func() bool { return c.Locale() == language }, s.View)
			}, 1280, 900)
			tt.SetLocale(language)
			if !tt.HasText(galleryText(language, "shellComponents")) {
				t.Fatalf("missing %s catalog", language)
			}
			for tag, slot := range catalogLocaleSlots() {
				if built := slot.names.bySlot != nil; built != (tag == language) {
					t.Fatalf("%s startup: %s labels built=%v", language, tag, built)
				}
			}
		})
	}
}

func TestCatalogConcurrentLocales(t *testing.T) {
	if !inFreshGalleryProcess(t) {
		return
	}
	start := make(chan struct{})
	var readers sync.WaitGroup
	for range 2 {
		for _, language := range []string{"zh-Hans", "en", "en-GB", "unknown"} {
			readers.Go(func() {
				<-start
				for _, entry := range catalogEntries {
					if got := componentNames(language, entry); got != buildCatalogNames(language, entry) {
						t.Errorf("%s: incorrect names for %s", language, entry.Code)
						return
					}
					mod := entry.NavigationModule
					if navigationText(language, mod) != navigationShortText(language, mod, navigationEnglishNames[mod]) {
						t.Errorf("%s: incorrect module name for %s", language, entry.Code)
						return
					}
				}
			})
		}
	}
	close(start)
	readers.Wait()
	if len(catalogLocaleSlots()) != len(galleryCatalog.Languages()) {
		t.Fatal("locale lookup retained an undeclared language")
	}
}

func TestCatalogSidebarBadgeUsesEntryOrder(t *testing.T) {
	entry, _ := LookupCatalogCode("MenuBar-01")
	for _, tc := range []struct {
		position int
		want     string
	}{{-1, ""}, {0, ""}, {1, "01"}, {9, "09"}, {10, "10"}, {100, "100"}} {
		entry.NavigationOrder = tc.position
		if got := sidebarBadge(entry); got != tc.want {
			t.Errorf("badge for position %d = %q, want %q", tc.position, got, tc.want)
		}
	}
}

func TestCatalogLookupCopiesAndCodeIndex(t *testing.T) {
	checkMiss := func(entry CatalogEntry, ok bool) {
		t.Helper()
		if ok || !reflect.ValueOf(entry).IsZero() {
			t.Fatalf("missing locator returned %q, ok=%v", entry.Code, ok)
		}
	}
	checkMiss(LookupCatalogCode("Unknown-01"))
	checkMiss(LookupCatalogCode("MENUBAR-BASIC"))
	checkMiss(LookupCatalogCode("menubar-basic"))
	checkMiss(LookupCatalogCode("86"))
	checkMiss(LookupCatalogCode("0"))
	if code, references := catalogReferences("Unknown-01"); code != "" || len(references) != 0 {
		t.Fatal("unregistered code produced catalog references")
	}
	entries := Catalog()
	for i := range catalogSearch.navigation {
		entry := &catalogSearch.navigation[i]
		if catalogSearch.byExactCode[entry.Code] != entry ||
			catalogSearch.byCode[strings.ToLower(entry.Code)] != entry {
			t.Fatalf("inconsistent lookup targets for %s", entry.Code)
		}
		byCode, _ := LookupCatalogCode(strings.ToUpper(entry.Code))
		if byCode.Code != entry.Code || byCode.key != entry.key {
			t.Fatalf("lookup lost identity for %s", entry.Code)
		}
		byCode.Name = ""
		if entry.Name != entries[i].Name || entry.Name == "" {
			t.Fatalf("lookup modified registered name for %s", entry.Code)
		}
	}
}

func TestCatalogIdentitiesAreUniqueAndResolvable(t *testing.T) {
	codes := map[string]bool{}
	pattern := regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*-[0-9]{2}$`)
	for _, entry := range Catalog() {
		if !pattern.MatchString(entry.Code) || entry.EnglishName == "" || codes[strings.ToLower(entry.Code)] {
			t.Fatalf("invalid/duplicate identity: %+v", entry)
		}
		codes[strings.ToLower(entry.Code)] = true
		found, ok := LookupCatalogCode(" " + strings.ToLower(entry.Code) + " ")
		if !ok || found.key != entry.key {
			t.Fatal("code does not resolve original component")
		}
		for _, locator := range []string{entry.Code, strings.ToLower(entry.Code)} {
			var state State
			state.RestoreBrowserLocation("#components/" + locator)
			if state.Code != entry.Code || state.Mode != "" {
				t.Fatal("locator changes component identity")
			}
		}
		var rejected State
		rejected.Mode = "catalog"
		rejected.RestoreBrowserLocation("#components/" + entry.key)
		if rejected.Mode != "catalog" {
			t.Fatalf("retired entry slug %q unexpectedly opened %s", entry.key, rejected.BrowserLocation())
		}
	}
	for code, id := range map[string]string{"Button-01": "button", "MenuBar-01": "menubar-basic", "MenuBar-02": "menubar-submenu", "Switch-01": "switch", "DesignFoundation-01": "foundation"} {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.key != id {
			t.Fatalf("stable assignment changed: %s", code)
		}
	}
	for _, code := range []string{"MenuBar", "MenuBar-99", "159.1", "86", "0", "button", "foundation", "", "MenuBar-01 x"} {
		if _, ok := LookupCatalogCode(code); ok {
			t.Fatalf("partial/unknown/retired code accepted %q", code)
		}
	}
	// Explicitly requested export is a small delivery artifact, never build scratch.
	if path := os.Getenv("MILA_CATALOG_IDENTITIES"); path != "" {
		data, err := json.MarshalIndent(Catalog(), "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCatalogCanonicalNamesDoNotTranslate(t *testing.T) {
	for code, shape := range map[string]string{"ParticleOrb-01": "Orb", "ParticleRing-01": "Ring"} {
		indicator, ok := LookupCatalogCode(code)
		if !ok || sidebarLabel("en", indicator) != shape+" indicator" || displayName("en", indicator) != "Standalone Particle "+shape {
			t.Fatalf("%s lost its short sidebar label or full title", code)
		}
	}
	entry, _ := LookupCatalogCode("MenuBar-01")
	for _, language := range []string{"zh-Hans", "en"} {
		if !strings.HasPrefix(displayName(language, entry), "Basic Menu Bar") {
			t.Fatal("canonical identity depends on translation")
		}
		wantModule := "菜单栏"
		if language == "en" {
			wantModule = "Menu Bar"
		}
		if navigationText(language, "菜单栏") != wantModule {
			t.Fatal("module canonical name translates")
		}
	}
	if !strings.Contains(displayName("zh-Hans", entry), "基础菜单栏") {
		t.Fatal("localized description missing")
	}
	if displayName("en", entry) != "Basic Menu Bar" {
		t.Fatal("English identity duplicates a translated label")
	}
	if sidebarLabel("zh-Hans", entry) != "基础菜单栏" || sidebarBadge(entry) != "01" || sidebarName("zh-Hans", entry) != "基础菜单栏 · 01" {
		t.Fatalf("Chinese sidebar leaf label/badge unexpected: label=%q badge=%q full=%q", sidebarLabel("zh-Hans", entry), sidebarBadge(entry), sidebarName("zh-Hans", entry))
	}
	if sidebarLabel("en", entry) != "Basic Menu Bar" || sidebarName("en", entry) != "Basic Menu Bar · 01" {
		t.Fatalf("English sidebar label leaked non-English or full-width copy: %q", sidebarName("en", entry))
	}
	foundation, _ := LookupCatalogCode("DesignFoundation-01")
	if sidebarName("en", foundation) != "Design Foundations · 01" || sidebarLabel("zh-Hans", foundation) != "设计基础" {
		t.Fatalf("foundation still has an obsolete name or legacy marker: %q", sidebarName("en", foundation))
	}

	// These are immutable, bounded labels; unchanged calls do no formatting work.
	if allocs := testing.AllocsPerRun(100, func() {
		displayName("zh-Hans", entry)
		sidebarLabel("zh-Hans", entry)
		sidebarBadge(entry)
		sidebarName("en", entry)
		navigationText("zh-Hans", "菜单栏")
	}); allocs != 0 {
		t.Fatalf("invariant labels allocate each build: %g", allocs)
	}
}

func TestActionMenuReclassificationKeepsOriginalLocators(t *testing.T) {
	for _, form := range []struct {
		code, slug, page, name string
	}{
		{"ActionMenu-01", "menu-session-context", "155", "行操作菜单"},
		{"ActionMenu-02", "menu-session-hold", "202", "长按确认操作菜单"},
	} {
		t.Run(form.code, func(t *testing.T) {
			entry, ok := LookupCatalogCode(form.code)
			if !ok || navigationGroup(entry) != "操作与导航" || entry.NavigationModule != "菜单" || sidebarLabel("zh-Hans", entry) != form.name {
				t.Fatal("reusable action menu lost its name or generic menu home")
			}
			s := New()
			defer s.Close()
			for _, locator := range []string{form.code, strings.ToLower(form.code)} {
				s.RestoreBrowserLocation("#components/" + locator)
				if s.Mode != "" || s.Code != entry.Code || s.BrowserLocation() != "#components/"+form.code {
					t.Fatalf("locator %s no longer opens the original form", locator)
				}
			}
			for _, retired := range []string{form.slug, form.page} {
				r := New()
				r.Mode = "catalog"
				r.RestoreBrowserLocation("#components/" + retired)
				if r.Mode != "catalog" {
					t.Fatalf("retired locator %q unexpectedly opened %s", retired, r.BrowserLocation())
				}
				r.Close()
			}
		})
	}
}

func TestDesignFoundationsCurrentNameAndRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DesignFoundation-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	for _, locator := range []string{"DesignFoundation-01", "designfoundation-01"} {
		s.RestoreBrowserLocation("#components/" + locator)
		tt.Frame()
		if s.Code != "DesignFoundation-01" || s.BrowserLocation() != "#components/DesignFoundation-01" || !tt.HasText("DesignFoundation-01") || tt.HasText("Legacy-001") || tt.HasText("FOUNDATION / 01") {
			t.Fatalf("locator %q changed the design foundations identity", locator)
		}
	}
	for _, retired := range []string{"foundation", "0"} {
		r := New()
		r.Mode = "catalog"
		r.RestoreBrowserLocation("#components/" + retired)
		if r.Mode != "catalog" {
			t.Fatalf("retired locator %q unexpectedly opened %s", retired, r.BrowserLocation())
		}
		r.Close()
	}
	for _, slug := range []string{"design-foundations", "设计基础", "视觉与动效/设计基础"} {
		s.RestoreBrowserLocation("#components/module/" + slug)
		tt.Frame()
		if s.BrowserLocation() != "#components/module/design-foundations" || !tt.HasText(foundationCopy("zh-Hans", "TitleSample")) || tt.HasText("Agent 阅读") || tt.HasText("Legacy-001") {
			t.Fatal("module locator lost its current name or rendered the full usage body")
		}
	}
}

func TestCatalogExactSearchSubmitAndLanguagePreserveOriginal(t *testing.T) {
	for _, width := range []int{390, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Input-01")
		tt := newGalleryTester(t, s.View, float32(width), 844)
		mustClick(t, tt, "项目名称")
		tt.Type("原输入保留")
		if width < 900 {
			mustClick(t, tt, "组件目录")
		}
		mustClick(t, tt, galleryText("zh-Hans", "shellSearchLabel"))
		tt.Type("menubar-02")
		if s.Mode != "catalog" {
			t.Fatal("typing a code navigated without explicit submit")
		}
		tt.Key(0, ui.KeyEnter)
		if s.Code != "MenuBar-02" || s.Mode != "" || s.Browser.NavigationOpen {
			t.Fatal("exact code did not open original component")
		}
		if !strings.HasPrefix(s.BrowserLocation(), "#components/MenuBar-02") {
			t.Fatal("current URL does not expose stable code")
		}
		before := s.BrowserLocation()
		tt.SetLocale("en")
		if s.BrowserLocation() != before || !tt.HasText("MenuBar-02") || !tt.HasText("Nested Menu Bar") {
			t.Fatal("locale replaced identity or route")
		}
		if inputExampleState(&s.InputFamily.Examples, "plain").Value.Peek() != "原输入保留" {
			t.Fatal("search navigation replaced hidden editor state")
		}
		s.RestoreBrowserLocation("#components/156")
		tt.Frame()
		if s.Code != "MenuBar-02" {
			t.Fatal("retired numeric page route unexpectedly navigated")
		}
		tt.SetLocale("zh-Hans")
		s.RestoreBrowserLocation("#components/Input-01")
		tt.Frame()
		if inputExampleState(&s.InputFamily.Examples, "plain").Value.Peek() != "原输入保留" {
			t.Fatal("returning by code lost the original draft")
		}
		s.Close()
	}
}

func TestCatalogPartialAndUnknownLocatorsRemainFilters(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.Mode = "catalog"
	tt := newGalleryTester(t, func() {
		s.bindWindow()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { s.browserSearch() })
	}, 600, 120)
	mustClick(t, tt, galleryText("zh-Hans", "shellSearchLabel"))
	for _, query := range []string{"MenuBar", "MenuBar-99", "MenuBar-01 extra"} {
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type(query)
		tt.Key(0, ui.KeyEnter)
		if s.Mode != "catalog" || s.Query != query {
			t.Fatalf("partial/unknown locator navigated: %q", query)
		}
	}
}

func TestCatalogNavigationHasFixedNamesIconsAndSlugsForEveryDeclaredModule(t *testing.T) {
	seenSlugs := make(map[string]string)
	for _, group := range browserGroups {
		if navigationEnglishNames[group] == "" {
			t.Fatalf("group has no canonical name: %s", group)
		}
		for _, module := range navigationModules[group] {
			if navigationEnglishNames[module] == "" {
				t.Fatalf("module has no canonical name: %s", module)
			}
			if browserModuleIcon(module) == nil {
				t.Fatalf("module has no sidebar icon in browserModuleIcon: %s", module)
			}
			modKey := browserModuleKey(group, module)
			slug := browserModuleSlug(modKey)
			if slug == "" || strings.Contains(slug, "/") {
				t.Fatalf("module %s produced invalid route slug %q", modKey, slug)
			}
			if prev, dup := seenSlugs[slug]; dup {
				t.Fatalf("duplicate module route slug %q between %s and %s", slug, prev, modKey)
			}
			seenSlugs[slug] = modKey
		}
	}
	for _, entry := range Catalog() {
		if entry.Legacy {
			continue
		}
		if navigationGroup(entry) == pendingGroup {
			t.Fatalf("non-legacy entry %s (%s) is missing valid NavigationGroup/NavigationModule", entry.Code, entry.key)
		}
		if entry.sections == nil && entry.readingSections == nil {
			t.Fatalf("non-legacy entry %s (%s) must declare structured sections for Level-2 showcase and Level-3 usage", entry.Code, entry.key)
		}
	}
}

func TestCatalogSummaryPreservesDetailPurpose(t *testing.T) {
	for _, language := range []string{"zh-Hans", "en"} {
		entry, _ := LookupCatalogCode("Button-03")
		summary := catalogSummary(language, entry)
		purpose := catalogText(language, entry, "purpose")
		if summary == "" || summary == purpose {
			t.Fatalf("%s directory summary did not specialize the full purpose", language)
		}
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components?q=Button-03")
		tt := newGalleryTester(t, s.View, 1280, 900)
		tt.SetLocale(language)
		tt.Frame()
		if _, ok := tt.Find(summary); !ok {
			t.Errorf("%s directory does not show its summary", language)
		}
		s.browserNavigate(entry.Code, "~")
		tt.Frame()
		if _, ok := tt.Find(purpose); ok {
			t.Errorf("%s detail unexpectedly rendered hidden purpose subtitle", language)
		}
		s.Close()
		fallback, _ := LookupCatalogCode("Input-01")
		if got := catalogSummary(language, fallback); got != catalogText(language, fallback, "purpose") {
			t.Errorf("%s missing summary did not fall back to full purpose: %q", language, got)
		}
	}
	entry, _ := LookupCatalogCode("Button-03")
	if catalogSummary("en", entry) == catalogSummary("zh-Hans", entry) {
		t.Fatal("English summary fell back to Chinese")
	}
}
