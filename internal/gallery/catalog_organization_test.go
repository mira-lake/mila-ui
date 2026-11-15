package gallery

import (
	"fmt"
	"slices"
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
		{"Checkbox-04", "04"}, {"CheckboxGroup-01", "05"}, {"ActionMenu-01", "10"}, {"WorkingState-01", "11"}, {"Working-01", "01"},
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
