package picker_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func visibleTreeRowSpecs(h *testkit.Harness) []string {
	var out []string
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleTreeItem {
			mark := ""
			if a.Expanded {
				mark = "*"
			}
			out = append(out, fmt.Sprintf("%s@%d%s", a.Name, a.Level, mark))
		}
	}
	return out
}

func makeNumberedNodes(prefix string, n int) []picker.TreeSelectNode {
	nodes := make([]picker.TreeSelectNode, n)
	for i := range nodes {
		s := strconv.Itoa(i)
		nodes[i] = picker.TreeSelectNode{ID: prefix + s, Label: prefix + s, Selectable: true}
	}
	return nodes
}

func makeRecursiveSuffixNodes(n int) []picker.TreeSelectNode {
	nodes := make([]picker.TreeSelectNode, n)
	for i := range nodes {
		s := strconv.Itoa(i)
		nodes[i] = picker.TreeSelectNode{ID: "n" + s, Label: "N" + s, Selectable: true}
	}
	for i := 0; i+1 < n; i++ {
		nodes[i].Children = nodes[i+1:]
	}
	return nodes
}

func TestTreeSelectCloneOverlapAndOwnership(t *testing.T) {
	cases := []struct {
		name   string
		build  func() []picker.TreeSelectNode
		expand []string
		want   []string
	}{
		{
			name: "prefix_short_then_long",
			build: func() []picker.TreeSelectNode {
				b := makeNumberedNodes("L", 4)
				return []picker.TreeSelectNode{
					{ID: "p0", Label: "P0", Children: b[:2]},
					{ID: "p1", Label: "P1", Children: b[:2]},
					{ID: "p2", Label: "P2", Children: b[:4]},
					{ID: "p3", Label: "P3", Children: b[:3]},
				}
			},
			expand: []string{"p0", "p1", "p2", "p3"},
			want:   []string{"P0@1*", "L0@2", "L1@2", "P1@1", "P2@1*", "L2@2", "L3@2", "P3@1"},
		},
		{
			name: "interleaved_and_suffix_first",
			build: func() []picker.TreeSelectNode {
				b := makeNumberedNodes("L", 6)
				return []picker.TreeSelectNode{
					{ID: "p0", Label: "P0", Children: b[2:5]},
					{ID: "p1", Label: "P1", Children: b[0:4]},
					{ID: "p2", Label: "P2", Children: b[3:6]},
					{ID: "p3", Label: "P3", Children: b[0:6]},
				}
			},
			expand: []string{"p0", "p1", "p2", "p3"},
			want:   []string{"P0@1*", "L2@2", "L3@2", "L4@2", "P1@1*", "L0@2", "L1@2", "P2@1*", "L5@2", "P3@1"},
		},
		{
			name: "nested_dag_partial_overlap",
			build: func() []picker.TreeSelectNode {
				l := makeNumberedNodes("L", 4)
				mid := []picker.TreeSelectNode{
					{ID: "m0", Label: "M0", Children: l[:2]},
					{ID: "m1", Label: "M1", Children: l[:4]},
				}
				return []picker.TreeSelectNode{
					{ID: "r0", Label: "R0", Children: mid[:1]},
					{ID: "r1", Label: "R1", Children: mid},
					{ID: "r2", Label: "R2", Children: l[1:3]},
					{ID: "r3", Label: "R3", Children: mid},
				}
			},
			expand: []string{"r0", "r1", "r2", "r3", "m0", "m1"},
			want:   []string{"R0@1*", "M0@2*", "L0@3", "L1@3", "R1@1*", "M1@2*", "L2@3", "L3@3", "R2@1", "R3@1"},
		},
		{
			name:   "recursive_suffix_chain",
			build:  func() []picker.TreeSelectNode { return makeRecursiveSuffixNodes(6) },
			expand: []string{"n0", "n1", "n2", "n3", "n4"},
			want:   []string{"N0@1*", "N1@2*", "N2@3*", "N3@4*", "N4@5*", "N5@6"},
		},
		{
			name: "prefix_cycle_reenters_full_slice",
			build: func() []picker.TreeSelectNode {
				loop := make([]picker.TreeSelectNode, 4)
				loop[0] = picker.TreeSelectNode{ID: "a", Label: "A", Children: loop[:2]}
				loop[1] = picker.TreeSelectNode{ID: "b", Label: "B", Children: loop}
				loop[2] = picker.TreeSelectNode{ID: "c", Label: "C", Selectable: true}
				loop[3] = picker.TreeSelectNode{ID: "d", Label: "D", Selectable: true}
				return loop
			},
			expand: []string{"a", "b"},
			want:   []string{"A@1*", "B@2*", "C@3", "D@3"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			nodesSig := ui.NewSignalFunc(tc.build(), nil)
			var state picker.TreeSelectState
			for _, id := range tc.expand {
				state.SetExpanded(id, true)
			}
			h := testkit.New(t, func() {
				picker.TreeSelect(ui.NewSignal(""), &state, nodesSig, picker.TreeSelectOptions{Label: prop.Str("Tree")})
			}, testkit.WithSize(420, 520))
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
			for range 2 {
				h.Frame()
				if got := visibleTreeRowSpecs(h); !slices.Equal(got, tc.want) {
					t.Fatalf("rows = %v, want %v", got, tc.want)
				}
				nodesSig.Set(tc.build())
			}
		})
	}
}

func TestTreeSelectCloneEmptyIDNilAndIsolation(t *testing.T) {
	shared := []picker.TreeSelectNode{
		{ID: "", Label: "Wrap", Children: []picker.TreeSelectNode{{ID: "hid", Label: "Hidden", Selectable: true}}},
		{ID: "vis", Label: "Visible", Selectable: true},
	}
	roots := []picker.TreeSelectNode{
		{ID: "p0", Label: "P0", Selectable: true, Children: shared[:1]},
		{ID: "p1", Label: "P1", Selectable: true, Children: shared},
		{ID: "empty", Label: "Empty", Children: []picker.TreeSelectNode{}},
	}
	selected := ui.NewSignal("hid")
	nodesSig := ui.NewSignalFunc(roots, nil)
	var state picker.TreeSelectState
	for _, id := range []string{"p0", "p1", "empty"} {
		state.SetExpanded(id, true)
	}
	h := testkit.New(t, func() {
		picker.TreeSelect(selected, &state, nodesSig, picker.TreeSelectOptions{Label: prop.Str("Tree")})
	}, testkit.WithSize(360, 400))

	// Mutate caller slices in place after initial snapshot; cloned tree must stay isolated.
	roots[0].Label = "Mutated P0"
	shared[0].Children[0].Label = "Mutated Hidden"
	shared[1].Label = "Mutated Visible"
	if got := h.MustAccessByRole(ui.RolePopUpButton, "Tree").Value; got != "Hidden" {
		t.Fatalf("closed empty-ID / isolation = %q, want Hidden", got)
	}
	selected.Set("vis")
	h.Frame()
	if got := h.MustAccessByRole(ui.RolePopUpButton, "Tree").Value; got != "Visible" {
		t.Fatalf("closed partial-overlap isolation = %q, want Visible", got)
	}
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
	h.Frame()
	if got, want := visibleTreeRowSpecs(h), []string{"P0@1", "P1@1*", "Visible@2", "Empty@1"}; !slices.Equal(got, want) {
		t.Fatalf("open rows = %v, want %v", got, want)
	}
	for _, empty := range [][]picker.TreeSelectNode{{}, nil} {
		nodesSig.Set(empty)
		h.Frame()
		if got := visibleTreeRowSpecs(h); len(got) != 0 {
			t.Fatalf("empty root rows = %v, want empty", got)
		}
	}
	h.Key(0, ui.KeyEscape)
	nodesSig.Set(makeRecursiveSuffixNodes(128))
	selected.Set("n127")
	h.Frame()
	if got := h.MustAccessByRole(ui.RolePopUpButton, "Tree").Value; got != "N127" {
		t.Fatalf("recursive suffix tail = %q, want N127", got)
	}
}

func benchmarkTreeSelectPair(b *testing.B, nodesA, nodesB []picker.TreeSelectNode) {
	b.Helper()
	selected := ui.NewSignal(nodesA[0].ID)
	nodesSig := ui.NewSignalFunc(nodesA, nil)
	var state picker.TreeSelectState
	h := testkit.New(b, func() {
		picker.TreeSelect(selected, &state, nodesSig, picker.TreeSelectOptions{Label: prop.Str("Tree")})
	}, testkit.WithSize(420, 240))

	runAlternatingBench(b, func(alt bool) {
		if alt {
			nodesSig.Set(nodesB)
		} else {
			nodesSig.Set(nodesA)
		}
		h.Frame()
	}, func(alt bool) {
		want := "Branch 0 A"
		if alt {
			want = "Branch 0 B"
		}
		if got := h.MustAccessByRole(ui.RolePopUpButton, "Tree").Value; got != want {
			b.Fatalf("trigger value=%q, want %q", got, want)
		}
	})
}

func BenchmarkTreeSelectCloneShapes(b *testing.B) {
	runPair := func(b *testing.B, build func() []picker.TreeSelectNode) {
		b.Helper()
		nodesA, nodesB := build(), build()
		nodesA[0].Label, nodesB[0].Label = "Branch 0 A", "Branch 0 B"
		benchmarkTreeSelectPair(b, nodesA, nodesB)
	}
	b.Run("unshared-wide/128x8", func(b *testing.B) {
		runPair(b, func() []picker.TreeSelectNode {
			roots := makeNumberedNodes("P", 128)
			for i := range roots {
				roots[i].Children = makeNumberedNodes("C"+strconv.Itoa(i)+"-", 8)
			}
			return roots
		})
	})
	b.Run("sparse-overlap/128x256", func(b *testing.B) {
		runPair(b, func() []picker.TreeSelectNode {
			leaves, roots := makeNumberedNodes("L", 128+256), makeNumberedNodes("P", 128)
			for i := range roots {
				roots[i].Children = leaves[128-i:]
			}
			return roots
		})
	})
	for _, n := range []int{128, 256, 512, 1024} {
		b.Run("recursive-suffix/"+strconv.Itoa(n), func(b *testing.B) {
			runPair(b, func() []picker.TreeSelectNode { return makeRecursiveSuffixNodes(n) })
		})
	}
}
