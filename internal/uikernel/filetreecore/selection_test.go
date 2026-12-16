package filetreecore

import "testing"

type outline []string

func (o outline) Rows() int         { return len(o) }
func (o outline) Item(i int) string { return o[i] }

func TestSelectionFollowsOnlyUniqueRenames(t *testing.T) {
	roots := []*entry{file("doc:old"), file("a"), file("b"), file("c"), file("d")}
	tree := indexed(roots...)
	chosen := choice{"doc:old": {}, "c": {}}
	roots[0] = file("doc:new")
	visits := 0
	got := tree.Reindex(len(roots), entryAt(roots), func(any) { visits++ }, chosen, "doc:old")
	if got != "doc:new" || visits != len(roots) {
		t.Fatalf("reindexed cursor = %q, visits = %d", got, visits)
	}
	check := func(want []string) {
		t.Helper()
		got := tree.Selection(chosen)
		if !equalStrings(got, want) {
			t.Fatalf("selection = %v, want %v", got, want)
		}
		clear(got)
	}
	check([]string{"doc:new", "c"})
	chosen.Add("a")
	check([]string{"doc:new", "a", "c"})
	roots[0] = file("doc:other")
	roots = append(roots, file("doc:third"))
	if tree.Reindex(len(roots), entryAt(roots), nil, chosen, "doc:new") != "" || chosen.Has("doc:new") {
		t.Fatal("followed an ambiguous destination")
	}
	chosen.Add("doc:other")
	roots[0] = file("doc:one")
	roots = roots[:len(roots)-1]
	if tree.Reindex(len(roots), entryAt(roots), nil, chosen, "doc:other") != "" {
		t.Fatal("followed an ambiguous original identity")
	}
	if tree.Reindex(len(roots), entryAt(roots), nil, chosen, "a") != "a" {
		t.Fatal("lost an unchanged item")
	}
	chosen = choice{"removed": {}}
	if tree.Selection(chosen) != nil {
		t.Fatal("missing sparse choice returned")
	}
}

func TestDragAndNavigationUseCommittedIndices(t *testing.T) {
	child := file("f")
	branch := dir("d", child)
	dest, locked, link := dir("dest"), dir("locked"), dir("link")
	locked.ReadOnly, link.Linked = true, true
	tree := indexed(dir("root", branch, dest, locked, link), file("elsewhere"))
	rows := outline{"docked-editor", "root", "d", "f", "dest"}
	if got := RowIndex(rows, 1, "docked-editor"); got != -1 {
		t.Fatalf("docked row selected at %d", got)
	}
	if got := RowIndex(rows, 0, "docked-editor"); got != 0 || ItemAt(rows, -1) != "" || ItemAt(rows, 5) != "" {
		t.Fatal("invalid flat cursor bounds")
	}
	if got := FindRow(rows, 1, func(s string) bool { return s == "d" || s == "dest" }); got != 2 {
		t.Fatalf("first matching index = %d", got)
	}
	if got := tree.DragItems(rows, []int{3, 4, 2}); !equalStrings(got, []string{"dest", "d"}) {
		t.Fatalf("drag items = %v", got)
	}
	for _, indices := range [][]int{nil, {0}, {2, -1}, {3, 5}} {
		if got := tree.DragItems(rows, indices); got != nil {
			t.Errorf("stale drag %v = %v", indices, got)
		}
	}
	sameSource := func(a, b string) bool { return a != "elsewhere" }
	for _, tc := range []struct {
		items   []string
		target  string
		allowed bool
	}{
		{[]string{"f"}, "dest", true}, {[]string{"d"}, "d", false}, {[]string{"root"}, "dest", false},
		{[]string{"f"}, "d", false}, {nil, "dest", false}, {[]string{"f"}, "link", false},
		{[]string{"f"}, "locked", false}, {[]string{"locked"}, "dest", false}, {[]string{"missing"}, "dest", false},
		{[]string{"elsewhere"}, "dest", false}, {[]string{"d"}, "f", false}, {[]string{"d"}, "missing", false},
	} {
		if got := tree.CanMove(tc.items, tc.target, sameSource); got != tc.allowed {
			t.Errorf("CanMove(%v,%q) = %v", tc.items, tc.target, got)
		}
	}
}

func TestRetainDirectoryReadReceipts(t *testing.T) {
	type node struct {
		name string
		snapshot
	}
	oldChild := &node{"child", snapshot{Directory: true, Loaded: true, Partial: true, Loading: true, Request: 8}}
	old := &node{"root", snapshot{Directory: true, Loaded: true, Expanded: true, Loading: true, Request: 7, Children: []any{oldChild}}}
	applyRetain := func(next ...any) {
		retain([]any{old, &node{name: "root"}}, next,
			func(n any) string { return n.(*node).name },
			func(n any) snapshot { return n.(*node).snapshot },
			func(n any, s snapshot) { n.(*node).snapshot = s },
		)
	}
	unloaded := &node{"root", snapshot{Directory: true}}
	applyRetain(unloaded)
	if !unloaded.Expanded || !unloaded.Loaded || !unloaded.Loading || unloaded.Request != 7 || unloaded.Children[0] != oldChild {
		t.Fatalf("unloaded replacement = %+v", unloaded)
	}
	nextChild := &node{"child", snapshot{Directory: true, Loaded: true, Partial: true}}
	fresh := &node{"root", snapshot{Directory: true, Loaded: true, Loading: true, Request: 9, Children: []any{nextChild}}}
	applyRetain(fresh)
	if fresh.Request != 0 || fresh.Loading || !fresh.Expanded || nextChild.Request != 8 || !nextChild.Loading || !old.Loading {
		t.Fatalf("complete root = %+v, partial child = %+v", fresh, nextChild)
	}
	replaced, other := &node{name: "root"}, &node{name: "other"}
	applyRetain(replaced, other)
	if replaced.Loaded || other.Expanded {
		t.Fatal("different kind or identity inherited stale state")
	}
}

func TestPreorderStopsBeforeVisitingMoreChildren(t *testing.T) {
	var visited []string
	Preorder([]string{"a", "b"}, func(key string) []string {
		if key == "a" {
			return []string{"child"}
		}
		t.Fatalf("continued into %q after stop", key)
		return nil
	}, func(key string) bool {
		visited = append(visited, key)
		return key != "child"
	})
	if !equalStrings(visited, []string{"a", "child"}) {
		t.Fatal(visited)
	}
}
