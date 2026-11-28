package gallery

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestCatalogOrderIndependentOfLocatorsAndPhysicalOrder(t *testing.T) {
	baseline := slices.Clone(catalogEntries)
	sortNavigationEntries(baseline)
	changed := slices.Clone(catalogEntries)
	slices.Reverse(changed)
	for i := range changed {
		changed[i].Index = 10000 - i
		changed[i].Name = fmt.Sprint(i)
	}
	sortNavigationEntries(changed)
	for i := range baseline {
		if changed[i].Code != baseline[i].Code {
			t.Fatalf("display order depends on locator or registration at %d", i)
		}
		if baseline[i].NavigationOrder <= 0 || navigationGroup(baseline[i]) == pendingGroup {
			t.Fatalf("unplaced form %s", baseline[i].Code)
		}
	}
}

func TestMixedFamilyModulePositionsSurviveFiltering(t *testing.T) {
	for _, item := range []struct{ code, badge string }{
		{"Checkbox-04", "04"}, {"CheckboxGroup-01", "05"}, {"ActionMenu-01", "13"}, {"Working-01", "01"}, {"Working-02", "02"},
	} {
		e, ok := LookupCatalogCode(item.code)
		if !ok || sidebarBadge(e) != item.badge {
			t.Fatalf("%s position=%s, want %s", item.code, sidebarBadge(e), item.badge)
		}
		found := browserMatches(item.code, "")
		if len(found) != 1 || found[0].Code != e.Code || sidebarBadge(found[0]) != item.badge {
			t.Fatalf("filter renumbered %s", item.code)
		}
	}
}

func TestCatalogFormCountAndCodeSequence(t *testing.T) {
	entries := Catalog()
	if got := len(entries); got != 513 {
		t.Fatalf("active forms = %d, want 513", got)
	}
	sortNavigationEntries(entries)
	prefixModules := make(map[string]string)
	prefixCounts := make(map[string]int)
	for _, entry := range entries {
		module := browserModuleKey(navigationGroup(entry), entry.NavigationModule)
		prefix, suffix, _ := strings.Cut(entry.Code, "-")
		prefix = strings.ToLower(prefix)
		if owner, ok := prefixModules[prefix]; ok && owner != module {
			t.Errorf("code prefix %q spans modules %q and %q", prefix, owner, module)
		} else {
			prefixModules[prefix] = module
		}
		prefixCounts[prefix]++
		number, err := strconv.Atoi(suffix)
		if want := prefixCounts[prefix]; err != nil || number != want {
			t.Errorf("%s in %q has suffix %q, want %02d in display order", entry.Code, module, suffix, want)
		}
	}
}

func TestCatalogDirectModuleLookupAndLocalizedSearch(t *testing.T) {
	for _, module := range catalogModules {
		key := browserModuleKey(module.group, module.name)
		for _, locator := range []string{key, module.name, module.slug, navigationEnglishNames[module.name]} {
			found, ok := lookupBrowserModule(locator)
			if !ok || found != key {
				t.Errorf("module locator %q resolved to %q, want %q", locator, found, key)
			}
		}
	}
	for _, query := range []string{"工作台与场景", "Workbench & Scenarios", "AI 组件", "Lists & Timelines", "列表与时间线", "ActionMenu-01"} {
		if len(browserMatches(query, "")) == 0 {
			t.Errorf("current label %q is not searchable", query)
		}
	}
	for _, locator := range []string{"overlay", "workbench-shell", "a2-area", "c1-area", "form-settings", "通用组合/外观设置"} {
		if module, ok := lookupBrowserModule(locator); ok {
			t.Errorf("retired module locator %q still resolves to %q", locator, module)
		}
	}
	for _, locator := range []string{"Legacy-001", "SessionMenu-02", "WorkingState-01", "ContextPercent-01", "Button-20", "Button-21", "working-orb-static", "223"} {
		if entry, ok := catalogLocator(locator); ok {
			t.Errorf("retired form locator %q still resolves to %q", locator, entry.Code)
		}
	}
}

func TestCatalogModulePositions(t *testing.T) {
	for _, module := range catalogModules {
		entries := browserModuleEntries(browserModuleKey(module.group, module.name))
		for position, entry := range entries {
			if entry.NavigationOrder != position+1 || sidebarBadge(entry) != fmtModulePosition(position+1) {
				t.Fatalf("nonconsecutive display positions in %s", module.name)
			}
		}
	}
}

func TestArchitectureCatalogDocsMatchActiveForms(t *testing.T) {
	root := filepath.Join("..", "..", "docs", "architecture")
	identRaw, err := os.ReadFile(filepath.Join(root, "catalog-identities.md"))
	if err != nil {
		t.Fatalf("read catalog-identities.md: %v", err)
	}
	orderRaw, err := os.ReadFile(filepath.Join(root, "catalog-order.md"))
	if err != nil {
		t.Fatalf("read catalog-order.md: %v", err)
	}
	identText := string(identRaw)
	orderText := string(orderRaw)
	for _, entry := range Catalog() {
		token := "`" + entry.Code + "`"
		if !strings.Contains(identText, token) {
			t.Errorf("docs/architecture/catalog-identities.md is missing %s", token)
		}
		if !strings.Contains(orderText, token) {
			t.Errorf("docs/architecture/catalog-order.md is missing %s", token)
		}
	}
}
