package gallery

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCatalogIdentitiesAreUniqueAndResolvable(t *testing.T) {
	codes := map[string]bool{}
	pattern := regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*-[0-9]{2,}$`)
	for _, entry := range Catalog() {
		if !pattern.MatchString(entry.Code) || entry.EnglishName == "" || codes[strings.ToLower(entry.Code)] {
			t.Fatalf("invalid/duplicate identity: %+v", entry)
		}
		codes[strings.ToLower(entry.Code)] = true
		found, ok := LookupCatalogCode(" " + strings.ToLower(entry.Code) + " ")
		if !ok || found.ID != entry.ID {
			t.Fatal("code does not resolve original component")
		}
		for _, locator := range []string{entry.Code, entry.ID, strconv.Itoa(entry.Index)} {
			var state State
			state.RestoreBrowserLocation("#components/" + locator)
			if state.Page != entry.Index || state.Mode != "" {
				t.Fatal("locator changes component identity")
			}
		}
	}
	for code, id := range map[string]string{"Button-01": "button", "MenuBar-01": "menubar-basic", "MenuBar-02": "menubar-submenu", "Switch-01": "switch", "DesignFoundation-01": "foundation", "Legacy-001": "foundation"} {
		entry, ok := LookupCatalogCode(code)
		if !ok || entry.ID != id {
			t.Fatalf("stable assignment changed: %s", code)
		}
	}
	for _, code := range []string{"MenuBar", "MenuBar-99", "159.1", "", "MenuBar-01 x"} {
		if _, ok := LookupCatalogCode(code); ok {
			t.Fatalf("partial/unknown code accepted %q", code)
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
		code, oldCode, slug, page, name string
	}{
		{"ActionMenu-01", "SessionMenu-02", "menu-session-context", "155", "行操作菜单"},
		{"ActionMenu-02", "SessionMenu-03", "menu-session-hold", "202", "长按确认操作菜单"},
	} {
		t.Run(form.code, func(t *testing.T) {
			entry, ok := LookupCatalogCode(form.code)
			if !ok || navigationGroup(entry) != "基础控件" || entry.NavigationModule != "菜单" || sidebarLabel("zh-Hans", entry) != form.name {
				t.Fatal("reusable action menu lost its name or generic menu home")
			}
			s := New()
			defer s.Close()
			for _, locator := range []string{form.code, strings.ToLower(form.oldCode), form.slug, form.page} {
				s.RestoreBrowserLocation("#components/" + locator)
				if s.Mode != "" || s.Page != entry.Index || s.BrowserLocation() != "#components/"+form.code {
					t.Fatalf("locator %s no longer opens the original form", locator)
				}
			}
			for _, registered := range Catalog() {
				if registered.Code == form.oldCode {
					t.Fatalf("old code %s is still discoverable instead of being an alias", form.oldCode)
				}
			}
		})
	}
}

func TestDesignFoundationsCurrentNameAndOldRoutes(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/DesignFoundation-01")
	tt := ui.NewTester(s.View, 1280, 900)
	for _, locator := range []string{"DesignFoundation-01", "Legacy-001", "foundation", "0"} {
		s.RestoreBrowserLocation("#components/" + locator)
		tt.Frame()
		if s.Page != 0 || s.BrowserLocation() != "#components/DesignFoundation-01" || !tt.HasText("DesignFoundation-01") || tt.HasText("Legacy-001") || tt.HasText("FOUNDATION / 01") {
			t.Fatalf("old locator %q leaked an obsolete display identity or changed its destination", locator)
		}
	}
	for _, slug := range []string{"design-foundations", "theme-and-scales"} {
		s.RestoreBrowserLocation("#components/module/" + slug)
		tt.Frame()
		if s.BrowserLocation() != "#components/module/design-foundations" || !tt.HasText(foundationCopy("zh-Hans", "TitleSample")) || tt.HasText("复制代码") || tt.HasText("Legacy-001") {
			t.Fatal("module alias lost its current name or rendered the full usage body")
		}
	}
}

func TestCatalogExactSearchSubmitAndLanguagePreserveOriginal(t *testing.T) {
	for _, width := range []int{390, 1440} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/input-text")
		tt := ui.NewTester(s.View, width, 844)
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
		if s.Page != 157 || s.Mode != "" || s.Browser.NavigationOpen {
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
		if inputExampleState(&s.InputFamily.Examples, "plain").Value != "原输入保留" {
			t.Fatal("search navigation replaced hidden editor state")
		}
		s.RestoreBrowserLocation("#components/156")
		tt.Frame()
		if s.Page != 156 {
			t.Fatal("numeric alias stopped working")
		}
		tt.SetLocale("zh-Hans")
		s.RestoreBrowserLocation("#components/Input-01")
		tt.Frame()
		if inputExampleState(&s.InputFamily.Examples, "plain").Value != "原输入保留" {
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
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { s.browserSearch(c) }) }, 600, 120)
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

func TestCatalogDocumentationMatchesRegisteredCodes(t *testing.T) {
	data, err := os.ReadFile("../../docs/architecture/catalog-identities.md")
	if err != nil {
		t.Fatal(err)
	}
	currentCount, legacyCount := 0, 0
	for _, entry := range Catalog() {
		if entry.Legacy {
			legacyCount++
		} else {
			currentCount++
		}
	}
	summaryLine := "All " + strconv.Itoa(currentCount) + " active component forms use named families."
	if !strings.Contains(string(data), summaryLine) {
		t.Fatalf("identity documentation summary count is stale, wanted %q", summaryLine)
	}
	for _, entry := range Catalog() {
		row := "| `" + entry.Code + "` | " + entry.EnglishName + " | `" + entry.ID + "` | " + strconv.Itoa(entry.Index) + " |"
		if !strings.Contains(string(data), row) {
			t.Fatalf("identity documentation is stale for %s", entry.ID)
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
			t.Fatalf("non-legacy entry %s (%s) is missing valid NavigationGroup/NavigationModule", entry.Code, entry.ID)
		}
		if entry.sections == nil {
			t.Fatalf("non-legacy entry %s (%s) must declare structured sections for Level-2 showcase and Level-3 usage", entry.Code, entry.ID)
		}
	}
}

func TestRetiredWorkingStaticFormAliasesAndCount(t *testing.T) {
	for _, locator := range []string{"working-orb-static", "223"} {
		entry, ok := catalogLocator(locator)
		if !ok || entry.Code != "Working-08" || entry.Index != 222 {
			t.Fatalf("retired locator %s lost its materials", locator)
		}
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + locator)
		if s.Page != 222 {
			t.Fatal("retired route did not canonicalize")
		}
		s.Close()
	}
	for _, entry := range Catalog() {
		if entry.Index == 223 {
			t.Fatal("retired static bar remains discoverable")
		}
	}
	if PageCount() != len(Catalog()) || len(pageNames) <= 227 || catalogEntry(227).Code != "ActivityIndicator-02" {
		t.Fatal("example count was confused with sparse numeric slots")
	}
	if len(browserMatches("", "场景组合")) == 0 {
		t.Fatal("retirement lost its navigation group")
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
		tt := ui.NewTester(s.View, 1280, 900)
		tt.SetLocale(language)
		tt.Frame()
		if _, ok := tt.Find(summary); !ok {
			t.Errorf("%s directory does not show its summary", language)
		}
		s.browserNavigate(entry.Index, "~")
		tt.Frame()
		if _, ok := tt.Find(purpose); !ok {
			t.Errorf("%s detail lost its full purpose", language)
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
