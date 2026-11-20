package gallery

import (
	"fmt"
	"slices"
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
		{"Checkbox-04", "04"}, {"CheckboxGroup-01", "05"}, {"ActionMenu-01", "13"}, {"WorkingState-01", "01"}, {"Working-01", "02"},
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

func TestCatalogRetainsEveryModuleAliasAndLocalizedSearch(t *testing.T) {
	for alias, target := range catalogModuleAliases {
		actual, ok := lookupBrowserModule(alias)
		if !ok || actual != target {
			t.Fatalf("old module %s resolves to %s, want %s", alias, actual, target)
		}
	}
	for _, query := range []string{"通用组合", "场景组合", "AI组件", "AI 组件", "Lists & Timelines", "列表与时间线", "SessionMenu-02"} {
		if len(browserMatches(query, "")) == 0 {
			t.Fatalf("unsearchable current or retained label %q", query)
		}
	}
	for _, module := range catalogModules {
		key := browserModuleKey(module.group, module.name)
		found, ok := lookupBrowserModule(module.slug)
		if !ok || found != key {
			t.Fatalf("module %s has no canonical URL", key)
		}
	}
}

func TestCatalogPositionsAndAliasesAreUnambiguous(t *testing.T) {
	prepareCatalogNavigation()
	for _, module := range catalogModules {
		entries := catalogSearch.byModule[browserModuleKey(module.group, module.name)]
		for position, entry := range entries {
			if entry.NavigationOrder != position+1 || sidebarBadge(entry) != fmtModulePosition(position+1) {
				t.Fatalf("nonconsecutive display positions in %s", module.name)
			}
		}
	}
	for alias, target := range catalogModuleAliases {
		if canonical, exists := catalogSearch.slugModules[alias]; exists && canonical != target {
			t.Fatalf("module alias shadows canonical route: %s", alias)
		}
	}
	for alias, target := range catalogCodeAliases {
		entry, ok := LookupCatalogCode(alias)
		if !ok || entry.Code != target {
			t.Fatalf("code alias %s lost its form", alias)
		}
		for _, e := range catalogEntries {
			if strings.EqualFold(e.Code, alias) && e.Code != target {
				t.Fatalf("code alias shadows current form: %s", alias)
			}
		}
	}
	for _, check := range []struct {
		code     string
		position int
	}{{"Descriptions-09", 4}, {"CodeEditor-13", 8}, {"CodeEditor-12", 13}} {
		entry, ok := LookupCatalogCode(check.code)
		if !ok || entry.NavigationOrder != check.position {
			t.Fatalf("%s not alongside related capabilities", check.code)
		}
	}
}
