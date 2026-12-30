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
	baseline := Catalog()
	changed := make([]*CatalogEntry, len(baseline))
	for i := range baseline {
		entry := baseline[len(baseline)-1-i]
		entry.Name = fmt.Sprint(i)
		entry.slot = -1
		entry.NavigationGroup = ""
		entry.NavigationModule = ""
		entry.NavigationOrder = 0
		changed[i] = &entry
	}
	reorganized := organizeCatalog(changed)
	if len(reorganized) != len(baseline) {
		t.Fatalf("reorganized len = %d, want %d", len(reorganized), len(baseline))
	}
	for i := range baseline {
		if reorganized[i].Code != baseline[i].Code || reorganized[i].slot != i || reorganized[i].NavigationOrder != baseline[i].NavigationOrder {
			t.Fatalf("display order depends on locator or registration at %d: got %s (slot=%d, order=%d), want %s (slot=%d, order=%d)",
				i, reorganized[i].Code, reorganized[i].slot, reorganized[i].NavigationOrder,
				baseline[i].Code, i, baseline[i].NavigationOrder)
		}
		if baseline[i].NavigationOrder <= 0 || navigationGroup(baseline[i]) == pendingGroup {
			t.Fatalf("unplaced form %s", baseline[i].Code)
		}
	}
	if got := catalogEntry("").Code; got != defaultCatalogCode {
		t.Fatalf("catalogEntry(\"\").Code = %q, want %q", got, defaultCatalogCode)
	}
}

func TestOrganizeCatalogRejectsOutOfOrderModuleGroups(t *testing.T) {
	reordered := slices.Clone(catalogModules)
	btnIdx := slices.IndexFunc(reordered, func(m catalogModule) bool { return m.slug == "button" })
	if btnIdx <= 1 {
		t.Fatalf("unexpected button module index %d", btnIdx)
	}
	// Move button (操作与导航) before page-transition (视觉与动效).
	btn := reordered[btnIdx]
	copy(reordered[2:btnIdx+1], reordered[1:btnIdx])
	reordered[1] = btn

	regs := make([]*CatalogEntry, len(catalogEntries))
	for i := range catalogEntries {
		entry := catalogEntries[i]
		regs[i] = &entry
	}
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(fmt.Sprint(r), "out of browserGroups order") {
			t.Fatalf("organizeCatalogWith panic = %v, want out of browserGroups order", r)
		}
	}()
	organizeCatalogWith(regs, reordered)
}

func TestMixedFamilyModulePositionsSurviveFiltering(t *testing.T) {
	for _, item := range []struct{ code, badge string }{
		{"Checkbox-04", "04"}, {"CheckboxGroup-01", "05"}, {"ActionMenu-01", "14"}, {"Working-01", "01"}, {"Working-02", "02"},
	} {
		e, ok := LookupCatalogCode(item.code)
		if !ok || sidebarBadge(e) != item.badge {
			t.Fatalf("%s position=%s, want %s", item.code, sidebarBadge(e), item.badge)
		}
		found := browserMatches(item.code, "")
		if len(found) == 0 || found[0].Code != e.Code || sidebarBadge(found[0]) != item.badge {
			t.Fatalf("filter renumbered %s", item.code)
		}
		scoped := browserMatches(item.code, navigationGroup(e))
		if len(scoped) != 1 || scoped[0].Code != e.Code || sidebarBadge(scoped[0]) != item.badge {
			t.Fatalf("group filter renumbered %s", item.code)
		}
	}
}

func catalogCodeSequenceProblems(entries []CatalogEntry) []string {
	var problems []string
	prefixSpelling := make(map[string]string)
	prefixNumbers := make(map[string][]int)
	prefixModuleLast := make(map[[2]string]int)
	for _, entry := range entries {
		module := browserModuleKey(navigationGroup(entry), entry.NavigationModule)
		prefix, suffix, ok := strings.Cut(entry.Code, "-")
		if !ok || prefix == "" {
			problems = append(problems, fmt.Sprintf("%q in %q is missing a family prefix", entry.Code, module))
			continue
		}
		key := strings.ToLower(prefix)
		if prev, exists := prefixSpelling[key]; exists && prev != prefix {
			problems = append(problems, fmt.Sprintf("code prefix spelling mismatch: %q vs %q", prev, prefix))
		} else {
			prefixSpelling[key] = prefix
		}
		number, err := strconv.Atoi(suffix)
		if err != nil || number < 1 {
			problems = append(problems, fmt.Sprintf("%s in %q has invalid numeric suffix %q", entry.Code, module, suffix))
			continue
		}
		prefixNumbers[key] = append(prefixNumbers[key], number)
		modKey := [2]string{key, module}
		if last := prefixModuleLast[modKey]; last > 0 && number <= last {
			problems = append(problems, fmt.Sprintf("%s in %q is out of order after %02d", entry.Code, module, last))
		}
		prefixModuleLast[modKey] = number
	}
	for key, nums := range prefixNumbers {
		slices.Sort(nums)
		for i, n := range nums {
			if want := i + 1; n != want {
				problems = append(problems, fmt.Sprintf("code prefix %q has suffix %02d at sorted position %d, want %02d", prefixSpelling[key], n, i+1, want))
				break
			}
		}
	}
	return problems
}

const (
	expectedCatalogForms    = 557
	expectedCatalogFamilies = 140
)

func TestCatalogFormCountAndCodeSequence(t *testing.T) {
	entries := Catalog()
	if got := len(entries); got != expectedCatalogForms {
		t.Fatalf("active forms = %d, want %d", got, expectedCatalogForms)
	}
	families := make(map[string]bool)
	for _, e := range entries {
		prefix, _, _ := strings.Cut(e.Code, "-")
		families[prefix] = true
	}
	if got := len(families); got != expectedCatalogFamilies {
		t.Fatalf("active code families = %d, want %d", got, expectedCatalogFamilies)
	}
	for _, problem := range catalogCodeSequenceProblems(entries) {
		t.Error(problem)
	}

	t.Run("rejects-gaps-and-duplicates", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			entries []CatalogEntry
			want    string
		}{
			{
				name: "gap",
				entries: []CatalogEntry{
					{Code: "Button-01", NavigationGroup: "操作与导航", NavigationModule: "按钮"},
					{Code: "Button-03", NavigationGroup: "操作与导航", NavigationModule: "按钮"},
				},
				want: "want 02",
			},
			{
				name: "duplicate",
				entries: []CatalogEntry{
					{Code: "Button-01", NavigationGroup: "操作与导航", NavigationModule: "按钮"},
					{Code: "Button-01", NavigationGroup: "操作与导航", NavigationModule: "按钮"},
				},
				want: "out of order",
			},
			{
				name: "out-of-order-in-module",
				entries: []CatalogEntry{
					{Code: "Button-02", NavigationGroup: "操作与导航", NavigationModule: "按钮"},
					{Code: "Button-01", NavigationGroup: "操作与导航", NavigationModule: "按钮"},
				},
				want: "out of order",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				problems := catalogCodeSequenceProblems(tc.entries)
				if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), tc.want) {
					t.Fatalf("problems = %v, want substring %q", problems, tc.want)
				}
			})
		}
	})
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
	for _, query := range []string{"布局、浮层与设置", "Layout, Overlays & Settings", "AI 对话与执行", "AI 协同与编排", "AI 工作台", "Lists & Timelines", "列表与时间线", "ActionMenu-01"} {
		if len(browserMatches(query, "")) == 0 {
			t.Errorf("current label %q is not searchable", query)
		}
	}
	for _, locator := range []string{"overlay", "workbench-shell", "a2-area", "c1-area", "form-settings", "通用组合/外观设置"} {
		if module, ok := lookupBrowserModule(locator); ok {
			t.Errorf("retired module locator %q still resolves to %q", locator, module)
		}
	}
	for _, locator := range []string{"Legacy-001", "SessionMenu-02", "WorkingState-01", "ContextPercent-01", "Button-20", "Button-21", "working-orb-static", "223", "tabs-icons", "tabs-accent", "tabs-scrollable", "tabs-controlled", "working-readings", "213"} {
		if entry, ok := LookupCatalogCode(locator); ok {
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

func TestCatalogTaxonomyGuardrails(t *testing.T) {
	wantGroups := []string{
		"视觉与动效", "操作与导航", "输入与编辑", "选择与日期", "内容与集合", "反馈与状态", "布局、浮层与设置",
		"数据可视化", "阅读与开发",
		"AI 对话与执行", "AI 协同与编排", "AI 观测与装配",
	}
	if !slices.Equal(browserGroups[:len(browserGroups)-1], wantGroups) {
		t.Fatalf("browserGroups = %v, want %v", browserGroups, wantGroups)
	}
	wantPartitions := map[string][]string{
		"基础界面":   {"视觉与动效", "操作与导航", "输入与编辑", "选择与日期", "内容与集合", "反馈与状态", "布局、浮层与设置"},
		"专业与工程":  {"数据可视化", "阅读与开发"},
		"AI 工作台": {"AI 对话与执行", "AI 协同与编排", "AI 观测与装配"},
	}
	var flattenedPartitionGroups []string
	seenPartGroups := make(map[string]string, len(wantGroups))
	for _, p := range catalogPartitions {
		if !slices.Equal(p.groups, wantPartitions[p.name]) {
			t.Errorf("partition %q groups = %v, want %v", p.name, p.groups, wantPartitions[p.name])
		}
		for _, g := range p.groups {
			if prev, dup := seenPartGroups[g]; dup {
				t.Errorf("group %q duplicated across partitions %q and %q", g, prev, p.name)
			}
			seenPartGroups[g] = p.name
			flattenedPartitionGroups = append(flattenedPartitionGroups, g)
		}
	}
	if !slices.Equal(flattenedPartitionGroups, browserGroups[:len(browserGroups)-1]) {
		t.Fatalf("catalogPartitions order %v != browserGroups %v", flattenedPartitionGroups, browserGroups[:len(browserGroups)-1])
	}
	allowed := make(map[string]bool, len(wantGroups))
	for _, g := range wantGroups {
		allowed[g] = true
		if part, ok := catalogPartitionForGroup(g); !ok || part.name != seenPartGroups[g] {
			t.Errorf("group %q partition lookup = %q (ok=%v), want %q", g, part.name, ok, seenPartGroups[g])
		}
	}
	// Legacy category alias "AI组件" must span all three groups of the AI Workbench partition.
	aiAliasMatches := SearchCatalog("", "AI组件")
	aiCodes := make(map[string]bool, len(aiAliasMatches))
	for _, e := range aiAliasMatches {
		aiCodes[e.Code] = true
	}
	for _, wantCode := range []string{"Composer-01", "Session-01", "QuotaPool-01"} {
		if !aiCodes[wantCode] {
			t.Errorf("legacy filter alias AI组件 missed representative form %s", wantCode)
		}
	}
	for _, retired := range []string{"工作台与场景", "杂项", "Other", "Miscellaneous"} {
		if allowed[retired] {
			t.Errorf("retired or catch-all group %q must not appear", retired)
		}
	}
	seenSlugs := make(map[string]bool, len(catalogModules))
	counts := make(map[string]int, len(wantGroups))
	groupBySlug := make(map[string]string, len(catalogModules))
	lastGroupIdx := -1
	for _, m := range catalogModules {
		groupIdx := slices.Index(wantGroups, m.group)
		if groupIdx < 0 {
			t.Errorf("module %q uses unlisted group %q", m.slug, m.group)
		} else if groupIdx < lastGroupIdx {
			t.Errorf("module %q group %q appears after %q, breaking browserGroups order", m.slug, m.group, wantGroups[lastGroupIdx])
		} else {
			lastGroupIdx = groupIdx
		}
		if seenSlugs[m.slug] {
			t.Errorf("duplicate module slug %q", m.slug)
		}
		seenSlugs[m.slug] = true
		counts[m.group]++
		groupBySlug[m.slug] = m.group
	}
	for g, count := range counts {
		if count > 15 {
			t.Errorf("group %q has %d modules, exceeding the 15-module ceiling", g, count)
		}
	}
	for _, slug := range []string{"projects-sessions", "session-status", "session-action-menu", "session-info-panel"} {
		if groupBySlug[slug] != "AI 协同与编排" {
			t.Errorf("session collaboration module %q is in %q, want AI 协同与编排", slug, groupBySlug[slug])
		}
	}
	for _, slug := range []string{"workbench-layout", "settings-primitives", "appearance-settings", "setting-switch", "keybindings-settings"} {
		if groupBySlug[slug] != "布局、浮层与设置" {
			t.Errorf("shell/settings module %q is in %q, want 布局、浮层与设置", slug, groupBySlug[slug])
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
		_, rest, found := strings.Cut(identText, "| "+token+" | ")
		row, _, _ := strings.Cut(rest, "\n")
		if !found || !strings.HasPrefix(row, entry.EnglishName+" | [Usage](") {
			t.Errorf("identity table is missing %s with English name %q (got %q)", token, entry.EnglishName, row)
		}
		if !strings.Contains(orderText, token) {
			t.Errorf("docs/architecture/catalog-order.md is missing %s", token)
		}
	}
}
