package treetablecore_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
)

func TestSortOrderGenerationAndReentrantCompare(t *testing.T) {
	tr, err := treetablecore.New([]treetablecore.Row{
		{
			ID: "b", Label: "Beta",
			Children: []treetablecore.Row{
				{ID: "b2", Label: "Zeta"},
				{ID: "b1", Label: "Alpha"},
			},
		},
		{ID: "a", Label: "Alpha", HasChildren: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !tr.OrderDirty(treetablecore.SortOrder{}) {
		t.Fatal("fresh tree should require initial order")
	}
	if changed := tr.PrepareOrder(treetablecore.SortOrder{}, nil, nil); changed {
		t.Fatal("initial order should not report change from prior order")
	}
	if tr.Generation() != 1 {
		t.Fatalf("initial generation = %d, want 1", tr.Generation())
	}
	if tr.OrderDirty(treetablecore.SortOrder{}) {
		t.Fatal("steady order should not be dirty")
	}

	cmp := func(_, a, b string) int {
		return strings.Compare(tr.Label(a), tr.Label(b))
	}
	asc := treetablecore.SortOrder{Column: "name"}
	if !tr.OrderDirty(asc) {
		t.Fatal("sort change should mark order dirty")
	}
	if !tr.PrepareOrder(asc, nil, cmp) || tr.Generation() != 2 {
		t.Fatalf("ascending sort should bump generation to 2, got %d", tr.Generation())
	}
	roots := tr.RootOrder()
	if len(roots) != 2 || roots[0].Row.ID != "a" || roots[1].Row.ID != "b" {
		t.Fatalf("ascending root order = %+v", roots)
	}
	bKids := tr.ChildrenOrder(roots[1])
	if len(bKids) != 2 || bKids[0].Row.ID != "b1" || bKids[1].Row.ID != "b2" {
		t.Fatalf("ascending child order = %+v", bKids)
	}
	// Unloaded branch gets trailing notice key; notice itself has no children.
	aKids := tr.ChildrenOrder(roots[0])
	if len(aKids) != 1 || !aKids[0].Notice || aKids[0].Row.ID != "a" || tr.ChildrenOrder(aKids[0]) != nil {
		t.Fatalf("unloaded branch children = %+v", aKids)
	}

	// Descending sort reverses order.
	desc := treetablecore.SortOrder{Column: "name", Descending: true}
	if !tr.PrepareOrder(desc, nil, cmp) || tr.Generation() != 3 {
		t.Fatalf("descending sort generation = %d, want 3", tr.Generation())
	}
	if tr.RootOrder()[0].Row.ID != "b" || tr.ChildrenOrder(tr.RootOrder()[0])[0].Row.ID != "b2" {
		t.Fatal("descending sort did not reverse siblings")
	}

	// Reentrant ReplaceRows once during compare settles cleanly on retry.
	replaced := false
	currentSort := asc
	tr.PrepareOrder(asc, func() treetablecore.SortOrder { return currentSort }, func(_, a, b string) int {
		if !replaced {
			replaced = true
			_ = tr.ReplaceRows([]treetablecore.Row{
				{ID: "y", Label: "Yankee"},
				{ID: "x", Label: "Xray"},
			})
		}
		return strings.Compare(tr.Label(a), tr.Label(b))
	})
	if len(tr.RootOrder()) != 2 || tr.RootOrder()[0].Row.ID != "x" || tr.RootOrder()[1].Row.ID != "y" {
		t.Fatalf("reentrant single replacement order = %+v", tr.RootOrder())
	}

	// Always-mutating comparator falls back after bounded retries.
	calls := 0
	tr.PrepareOrder(desc, func() treetablecore.SortOrder { return desc }, func(_, _, _ string) int {
		calls++
		_ = tr.ReplaceRows([]treetablecore.Row{
			{ID: "last-b", Label: "B"},
			{ID: "last-a", Label: "A"},
		})
		return 0
	})
	if calls == 0 || calls > 16 {
		t.Fatalf("expected bounded compare calls, got %d", calls)
	}
	if len(tr.RootOrder()) != 2 || tr.RootOrder()[0].Row.ID != "last-b" {
		t.Fatalf("fallback order did not preserve latest unsorted snapshot: %+v", tr.RootOrder())
	}
}

func TestExpansionSetVisibilityAndPruning(t *testing.T) {
	tr, err := treetablecore.New(sampleRows())
	if err != nil {
		t.Fatal(err)
	}
	tr.PrepareOrder(treetablecore.SortOrder{}, nil, nil)

	var open treetablecore.KeySet
	platformKey := treetablecore.Key{Row: tr.Node("platform")}
	apiKey := treetablecore.Key{Row: tr.Node("api")}
	prodKey := treetablecore.Key{Row: tr.Node("prod")}
	legacyKey := treetablecore.Key{Row: tr.Node("legacy")}
	lockedKey := treetablecore.Key{Row: tr.Node("locked")}

	// Initially collapsed: only roots visible.
	if got := tr.VisibleKeys(&open); len(got) != 2 || got[0] != platformKey || got[1] != legacyKey {
		t.Fatalf("collapsed visible keys = %+v", got)
	}
	if tr.VisibleIndex(prodKey, &open) != -1 || tr.VisibleIndex(legacyKey, &open) != 1 {
		t.Fatal("collapsed VisibleIndex mismatch")
	}

	// Expand platform & api.
	open.Add(platformKey)
	open.Add(apiKey)
	if open.Len() != 2 || !open.Has(platformKey) {
		t.Fatal("KeySet state mismatch")
	}
	if got := tr.VisibleIndex(prodKey, &open); got != 2 {
		t.Fatalf("VisibleIndex(prod) = %d, want 2", got)
	}

	// FirstNewlyExpanded returns shallowest newly opened enabled branch.
	known := treetablecore.SyncKnownOpen(nil, nil)
	if found := tr.FirstNewlyExpanded(&open, known); found != platformKey {
		t.Fatalf("FirstNewlyExpanded = %+v, want platform", found)
	}
	known = treetablecore.SyncKnownOpen(&open, known)
	if found := tr.FirstNewlyExpanded(&open, known); found != (treetablecore.Key{}) {
		t.Fatalf("expected no newly expanded branch after sync, got %+v", found)
	}
	open.Add(legacyKey)
	if found := tr.FirstNewlyExpanded(&open, known); found != legacyKey {
		t.Fatalf("FirstNewlyExpanded after opening legacy = %+v", found)
	}
	known = treetablecore.SyncKnownOpen(&open, known)
	open.Remove(legacyKey)
	known = treetablecore.SyncKnownOpen(&open, known)
	if _, still := known[legacyKey]; still {
		t.Fatal("SyncKnownOpen did not prune removed key")
	}

	// ForEachLoadedBranch visits only branches with known children.
	var loaded []string
	tr.ForEachLoadedBranch(func(id string) { loaded = append(loaded, id) })
	slices.Sort(loaded)
	if !slices.Equal(loaded, []string{"api", "platform"}) {
		t.Fatalf("ForEachLoadedBranch = %v", loaded)
	}

	// PruneOpen drops non-branches and records locked disabled branches.
	open.Add(lockedKey)
	var nextOpen, lockedOpen treetablecore.KeySet
	tr.PruneOpen(&open, &nextOpen, &lockedOpen, false)
	if !nextOpen.Has(platformKey) || !nextOpen.Has(apiKey) || nextOpen.Has(lockedKey) {
		t.Fatalf("PruneOpen kept non-branch or dropped branch: len=%d", nextOpen.Len())
	}
	if lockedOpen.Len() != 0 {
		t.Fatalf("unexpected lockedOpen without lockAll: %d", lockedOpen.Len())
	}
	var allNext, allLocked treetablecore.KeySet
	tr.PruneOpen(&open, &allNext, &allLocked, true)
	if allLocked.Len() != 2 {
		t.Fatalf("lockAll should lock all surviving branches, got %d", allLocked.Len())
	}

	// Nil KeySet safety and Clear.
	var nilSet *treetablecore.KeySet
	nilSet.Add(platformKey)
	nilSet.Remove(platformKey)
	nilSet.Clear()
	if nilSet.Has(platformKey) || nilSet.Len() != 0 {
		t.Fatal("nil KeySet returned non-zero")
	}
	for range nilSet.All() {
		t.Fatal("nil KeySet yielded an entry")
	}
	open.Clear()
	if open.Len() != 0 {
		t.Fatal("Clear did not empty KeySet")
	}
	known = treetablecore.SyncKnownOpen(&open, known)
	if len(known) != 0 {
		t.Fatal("SyncKnownOpen on empty set did not clear known")
	}
}

func TestFilterProjection(t *testing.T) {
	tr, err := treetablecore.New(sampleRows())
	if err != nil {
		t.Fatal(err)
	}

	// Blank query returns full tree snapshot.
	all := tr.Filter("   ")
	if len(all) != 2 || len(all[0].Children) != 2 || !all[1].HasChildren || all[1].Children != nil {
		t.Fatalf("blank filter did not return full snapshot: %+v", all)
	}

	// Deep leaf match retains ancestor chain and prunes unrelated siblings.
	prodOnly := tr.Filter("production")
	if len(prodOnly) != 1 || prodOnly[0].ID != "platform" ||
		len(prodOnly[0].Children) != 1 || prodOnly[0].Children[0].ID != "api" ||
		len(prodOnly[0].Children[0].Children) != 1 || prodOnly[0].Children[0].Children[0].ID != "prod" {
		t.Fatalf("deep leaf filter = %+v", prodOnly)
	}

	// Branch match with no matching children preserves known-children slice.
	apiOnly := tr.Filter("API")
	if len(apiOnly) != 1 || len(apiOnly[0].Children) != 1 ||
		apiOnly[0].Children[0].ID != "api" || apiOnly[0].Children[0].Children == nil || len(apiOnly[0].Children[0].Children) != 0 {
		t.Fatalf("branch-only filter = %+v", apiOnly)
	}

	// Unloaded branch match preserves HasChildren with nil Children.
	legacyOnly := tr.Filter("leg")
	if len(legacyOnly) != 1 || legacyOnly[0].ID != "legacy" || !legacyOnly[0].HasChildren || legacyOnly[0].Children != nil {
		t.Fatalf("unloaded branch filter = %+v", legacyOnly)
	}

	// No match returns nil.
	if none := tr.Filter("nonexistent"); len(none) != 0 {
		t.Fatalf("no-match filter = %+v", none)
	}
}

func TestFilterPreservesKnownEmptyChildren(t *testing.T) {
	tr, err := treetablecore.New([]treetablecore.Row{
		{ID: "explicit-empty", Label: "Explicit Empty", HasChildren: true, Children: []treetablecore.Row{}},
		{ID: "lazy-empty", Label: "Lazy Empty", HasChildren: true},
	})
	if err != nil {
		t.Fatal(err)
	}

	all := tr.Filter("")
	if len(all) != 2 {
		t.Fatalf("Filter empty count = %d, want 2", len(all))
	}
	if !all[0].HasChildren || all[0].Children == nil || len(all[0].Children) != 0 {
		t.Fatalf("explicit empty branch lost snapshot: %+v", all[0])
	}
	if !all[1].HasChildren || all[1].Children != nil {
		t.Fatalf("unloaded branch lost unloaded status: %+v", all[1])
	}

	req, ok := tr.RequestChildren("lazy-empty")
	if !ok {
		t.Fatal("RequestChildren(lazy-empty) failed")
	}
	if err := tr.ReceiveChildren(req, []treetablecore.Row{}, nil); err != nil {
		t.Fatal(err)
	}
	afterLoad := tr.Filter("")
	if len(afterLoad) != 2 || afterLoad[1].HasChildren || afterLoad[1].Children == nil || len(afterLoad[1].Children) != 0 {
		t.Fatalf("loaded empty branch lost known-empty Children slice: %+v", afterLoad[1])
	}
}
