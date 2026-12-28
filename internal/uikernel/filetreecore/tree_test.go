package filetreecore

import (
	"strconv"
	"strings"
	"testing"
)

type choice map[string]struct{}

func (s choice) Has(k string) bool {
	_, ok := s[k]
	return ok
}
func (s choice) Len() int { return len(s) }
func (s choice) ForEach(fn func(string) bool) {
	for k := range s {
		if !fn(k) {
			return
		}
	}
}
func (s choice) Add(k string)    { s[k] = struct{}{} }
func (s choice) Remove(k string) { delete(s, k) }
func (s choice) Clear()          { clear(s) }

type entry struct {
	Node
	key      string
	children []*entry
	open     bool
}

type entrySource struct{}

func (entrySource) Key(node any) string { return node.(*entry).key }
func (entrySource) StableKey(key string) string {
	id, _, _ := strings.Cut(key, ":")
	return id
}
func (entrySource) Describe(node any) Node  { return node.(*entry).Node }
func (entrySource) ChildCount(node any) int { return len(node.(*entry).children) }
func (entrySource) ChildAt(node any, i int) any {
	c := node.(*entry).children[i]
	if c == nil {
		return nil
	}
	return c
}

func entryAt(roots []*entry) func(int) any {
	return func(i int) any {
		if roots[i] == nil {
			return nil
		}
		return roots[i]
	}
}

func collectVisible(t *Tree, open Set) []string {
	var out []string
	t.Visible(open, func(k string) bool {
		out = append(out, k)
		return true
	})
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func file(key string) *entry {
	e := &entry{key: key}
	e.Name, e.Path, e.Expanded = key, key, &e.open
	return e
}

func dir(key string, children ...*entry) *entry {
	e := file(key)
	e.Directory, e.children, e.SingleSourceChild = true, children, true
	return e
}

func indexed(roots ...*entry) Tree {
	tree := New(entrySource{})
	tree.Reindex(len(roots), entryAt(roots), nil, choice{}, "")
	return tree
}

func TestLiteralSource(t *testing.T) {
	owner := Ref{Server: "server", Session: "session", Root: "root", Source: "source", Window: "window", Path: "old"}
	for _, n := range []Ref{{}, {Server: "other", Path: "discarded"}} {
		got := n.At(owner, "../Mixed//a")
		want := n
		if want == (Ref{}) {
			want = owner
		}
		want.Path = "../Mixed//a"
		if got != want {
			t.Errorf("At(%+v) = %+v, want %+v", n, got, want)
		}
		want.Path = ""
		if got.Origin() != want {
			t.Errorf("Origin() = %+v, want %+v", got.Origin(), want)
		}
	}
}

func TestProjectionAndDisclosure(t *testing.T) {
	leaf := file("part10")
	inner := dir("inner", leaf, file("part2"), file("part02"))
	root := dir("root", inner)
	root.open = true
	roots := []*entry{file("a"), root}
	tree := indexed(roots...)
	chosen, open := choice{"root": {}}, choice{}
	tree.Project(len(roots), entryAt(roots), Options{Compact: true, SortByName: true}, nil, chosen, open)
	row := tree.Rows["inner"]
	if row.Label != "root / inner" || row.Depth != 0 || row.Parent != "" || !equalStrings(row.Chain, []string{"root", "inner"}) {
		t.Fatalf("compact root = %+v", row)
	}
	if tree.Aliases["root"] != "inner" || !chosen.Has("inner") || chosen.Has("root") {
		t.Fatal("lost compact alias or selection")
	}
	want := []string{"inner", "part2", "part02", "part10", "a"}
	if got := collectVisible(&tree, open); !equalStrings(got, want) {
		t.Fatalf("visible = %v, want %v", got, want)
	}
	if tree.Rows["part10"].Depth != 1 || tree.Rows["part10"].Parent != "inner" || tree.Parent("inner") != "root" {
		t.Fatal("source and projected parent/depth")
	}
	if !tree.ExpansionChanged(open) {
		t.Fatal("new projection skipped disclosure sync")
	}
	tree.RememberOpen(open)
	if tree.ExpansionChanged(open) {
		t.Fatal("unchanged disclosure set flagged")
	}
	open.Remove("inner")
	if !tree.ExpansionChanged(open) {
		t.Fatal("removed disclosure not observed")
	}
	open.Add("a")
	if !tree.ExpansionChanged(open) {
		t.Fatal("equal-size changed disclosure set not observed")
	}
	open.Clear()
	if tree.ApplyOpen("inner", false) || root.open || inner.open {
		t.Fatal("collapse failed to close entire chain")
	}
	if got := collectVisible(&tree, open); !equalStrings(got, []string{"inner", "a"}) {
		t.Fatalf("collapsed rows = %v", got)
	}
	if tree.ApplyOpen("inner", true) || !inner.open || !root.open {
		t.Fatal("loaded chain should open without a read")
	}
	if tree.ExpandAncestors("part10") {
		t.Fatal("already open ancestors reported a change")
	}
	if got := tree.CollapseAll("part10"); got != "root" || root.open || inner.open {
		t.Fatalf("collapse anchor = %q", got)
	}
	if !tree.ExpandAncestors("part10") || !root.open || !inner.open || leaf.open {
		t.Fatal("reveal did not open just the ancestors")
	}
	if tree.Directory("part10") != "inner" || tree.Directory("inner") != "inner" || tree.Directory("removed") != "" {
		t.Fatal("wrong directory target")
	}
}

func TestFilterKeepsMatchingPathsAndAncestors(t *testing.T) {
	visible := file("readme")
	visible.Path = "/guide/lookup"
	hidden := dir(".cache", file("lookup"))
	ignored := dir("ignored", file("lookup-copy"))
	ignored.Ignored = true
	root := dir("src", visible, hidden, ignored, file("other"))
	roots := []*entry{root}
	tree := indexed(root)
	chosen, open := choice{"other": {}}, choice{}
	tree.Project(len(roots), entryAt(roots), Options{Compact: true, HideIgnored: true, HideDotFiles: true},
		func(s string) bool { return strings.Contains(s, "lookup") }, chosen, open)
	if got := collectVisible(&tree, open); !equalStrings(got, []string{"src", "readme"}) {
		t.Fatalf("filtered rows = %v", got)
	}
	if root.open || !chosen.Has("other") || !open.Has("src") {
		t.Fatal("filter changed persisted disclosure or selection")
	}
	if tree.Revealable("lookup") || tree.Revealable("lookup-copy") || tree.Revealable("missing") || !tree.Revealable("other") {
		t.Fatal("reveal ignored an excluded ancestor")
	}
	if tree.Restore("other", chosen, open) != "" || !chosen.Has("other") {
		t.Fatal("filtered cursor retargeted its hidden choice")
	}
	tree.Project(len(roots), entryAt(roots), Options{}, nil, chosen, open)
	chosen.Add("readme")
	if got := tree.Restore("readme", chosen, open); got != "src" || !chosen.Has("src") || chosen.Has("readme") {
		t.Fatalf("collapsed cursor = %q, choices = %v", got, chosen)
	}
	if got := tree.VisibleAncestor("unseen", open); got != "" {
		t.Fatalf("missing row visible as %q", got)
	}
}

func TestCompactBoundariesAndLazyReads(t *testing.T) {
	for name, change := range map[string]func(*entry){
		"incomplete": func(n *entry) { n.Incomplete = true }, "loading": func(n *entry) { n.Loading = true },
		"error": func(n *entry) { n.Failed = true }, "marked": func(n *entry) { n.Marked = true },
		"read-only": func(n *entry) { n.ReadOnly = true }, "link": func(n *entry) { n.Linked = true },
		"ignored": func(n *entry) { n.Ignored = true }, "other source": func(n *entry) { n.SingleSourceChild = false },
		"file child":   func(n *entry) { n.children[0].Directory = false },
		"hidden child": func(n *entry) { n.children[0].Name = ".child" },
	} {
		t.Run(name, func(t *testing.T) {
			root := dir("root", dir("child"))
			change(root)
			tree := indexed(root)
			roots := []*entry{root}
			tree.Project(len(roots), entryAt(roots), Options{Compact: true, HideDotFiles: true}, nil, choice{}, choice{})
			if got := tree.Rows["root"].Chain; !equalStrings(got, []string{"root"}) {
				t.Fatalf("chain = %v", got)
			}
		})
	}
	loaded, lazy := dir("empty"), dir("lazy")
	lazy.Incomplete = true
	roots := []*entry{loaded, lazy}
	tree := indexed(roots...)
	tree.Project(len(roots), entryAt(roots), Options{}, nil, choice{}, choice{})
	if tree.Rows["empty"].Children != nil || tree.Rows["lazy"].Children == nil {
		t.Fatal("empty directory and pending branch disclosure")
	}
	if !tree.ApplyOpen("lazy", true) || tree.ApplyOpen("lazy", true) {
		t.Fatal("opening should request lazy contents just once")
	}
	tree.ApplyOpen("lazy", false)
	lazy.Loading = true
	if tree.ApplyOpen("lazy", true) || tree.ApplyOpen("removed", true) {
		t.Fatal("duplicate or detached read")
	}
}

func TestProjectionWithDeepAncestors(t *testing.T) {
	root := file("needle")
	const depth = 768
	for i := depth - 1; i >= 0; i-- {
		root = dir(strconv.Itoa(i), root)
	}
	tree := indexed(root)
	open := choice{}
	roots := []*entry{root}
	tree.Project(len(roots), entryAt(roots), Options{}, func(s string) bool { return s == "needle" }, choice{}, open)
	if got := collectVisible(&tree, open); len(got) != depth+1 || got[0] != "0" || got[depth] != "needle" {
		t.Fatalf("deep projection returned %d rows", len(got))
	}
	if tree.Rows["needle"].Depth != depth || tree.CollapseAll("needle") != "0" {
		t.Fatal("lost depth or root anchor")
	}
}

func TestEmptyAndChangedSnapshots(t *testing.T) {
	tree := indexed()
	chosen, open := choice{}, choice{}
	tree.Project(0, nil, Options{}, nil, chosen, open)
	tree.RememberOpen(open)
	if len(tree.Roots) != 0 || tree.Selection(chosen) != nil || tree.ExpansionChanged(open) || tree.CollapseAll("") != "" {
		t.Fatal("unexpected empty tree state")
	}
	root := dir("r", file("old"))
	roots := []*entry{root}
	tree.Reindex(len(roots), entryAt(roots), nil, chosen, "")
	root.children = []*entry{file("unpublished")}
	tree.Project(len(roots), entryAt(roots), Options{}, nil, chosen, open)
	if len(tree.Rows) != 1 || tree.Rows["r"].Children != nil {
		t.Fatal("included a row outside the indexed snapshot")
	}
	for name, bad := range map[string][]*entry{"nil": {nil}, "empty key": {file("")}, "duplicate": {file("k"), file("k")}} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("invalid snapshot accepted")
				}
			}()
			indexed(bad...)
		})
	}
}

func TestNaturalCompare(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		sign int
	}{
		{"", "", 0}, {"a", "ab", -1}, {"a9", "a09", 0}, {"part2b", "part2a", 1},
		{"z1", "a1", 1}, {"1", "01a", -1}, {"a922337203685477580812", "a922337203685477580811", 1},
		{"a00000009", "a10", -1}, {"a000", "a0", 0},
	} {
		got := NaturalCompare(tc.a, tc.b)
		if got != tc.sign {
			t.Errorf("NaturalCompare(%q,%q) = %d, want %d", tc.a, tc.b, got, tc.sign)
		}
	}
}

func TestDisclosureSkipsUnpublishedCompactMember(t *testing.T) {
	last := dir("last")
	last.Incomplete = true
	root := dir("root", last)
	tree := indexed(root)
	middle := dir("middle", last)
	root.children = []*entry{middle}
	roots := []*entry{root}
	tree.Project(len(roots), entryAt(roots), Options{Compact: true}, nil, choice{}, choice{})
	if !tree.ApplyOpen("last", true) || !root.open || !last.open || middle.open {
		t.Fatal("disclosure must update only the indexed members of the chain")
	}
	tree.Reindex(0, nil, nil, choice{}, "")
	if tree.ApplyOpen("last", false) {
		t.Fatal("removed directory requested a read")
	}
}

func TestCompactChainTriggersLazyReadOnTerminal(t *testing.T) {
	leaf := dir("pkg")
	leaf.Incomplete = true
	root := dir("src", leaf)
	root.open = true
	roots := []*entry{root}

	tree := indexed(roots...)
	chosen, open := choice{}, choice{}
	tree.Project(len(roots), entryAt(roots), Options{Compact: true}, nil, chosen, open)

	if !open.Has("pkg") {
		t.Fatalf("expected compacted row pkg to be open via expanded chain head, open=%v", open)
	}
	if !tree.ApplyOpen("pkg", open.Has("pkg")) {
		t.Fatalf("expected ApplyOpen to trigger lazy read for unloaded terminal directory (leaf.open=%v)", leaf.open)
	}
	if !leaf.open {
		t.Fatal("expected terminal directory to be marked expanded")
	}
	if tree.ApplyOpen("pkg", true) {
		t.Fatal("second ApplyOpen on already-expanded terminal directory must not retrigger read")
	}
}

func TestCompactCollapsedHeadWithExpandedTerminalTriggersLazyRead(t *testing.T) {
	leaf := dir("leaf")
	leaf.Incomplete = true
	leaf.open = true
	root := dir("root", leaf)
	root.open = false
	roots := []*entry{root}

	tree := indexed(roots...)
	chosen, open := choice{}, choice{}
	tree.Project(len(roots), entryAt(roots), Options{Compact: true}, nil, chosen, open)

	if open.Has("leaf") {
		t.Fatalf("expected compacted row with collapsed head to start collapsed, open=%v", open)
	}
	if !tree.ApplyOpen("leaf", true) {
		t.Fatal("expected ApplyOpen on collapsed-head compact chain with expanded terminal to trigger lazy read")
	}
	if !root.open || !leaf.open {
		t.Fatalf("expected entire compact chain to be expanded: root=%v leaf=%v", root.open, leaf.open)
	}
	if tree.ApplyOpen("leaf", true) {
		t.Fatal("subsequent ApplyOpen when both head and terminal are expanded must not retrigger read")
	}
}

func TestCollapseAllClearsRemovedCursor(t *testing.T) {
	root := dir("root", file("a"))
	root.open = true
	tree := indexed(root)

	if got := tree.CollapseAll("deleted-key"); got != "" {
		t.Fatalf("CollapseAll(deleted-key) = %q, want empty", got)
	}
	if root.open {
		t.Fatal("CollapseAll with deleted cursor did not collapse indexed directories")
	}
}
