package filetree

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func TestOpenSetEqualLengthBatchSwapTriggersSync(t *testing.T) {
	aa := Item{ID: "aa", Ref: FileRef{Path: "/aa"}}
	bb := Item{ID: "bb", Ref: FileRef{Path: "/bb"}}
	openSet := ui.NewSet(aa)
	var m itemSet
	m.Add(aa)

	fired := 0
	tt := ui.NewTester(func() {
		ready := false
		ui.WatchFunc(func() int {
			return openSet.Len()
		}, func(_, _ int) {
			if !ready {
				ready = true
				return
			}
			if m.EqualSet(openSet) {
				return
			}
			m.CopyFromReactive(openSet)
			fired++
		}, nil)
	}, 200, 100)
	tt.Frame()

	// Simultaneously close /aa and open /bb in a single reactive batch (equal
	// ID length, equal path length, equal set length).
	batch := ui.NewStore(struct{}{})
	batch.Update(func(*struct{}) {
		openSet.Delete(aa)
		openSet.Add(bb)
	})
	tt.Frame()

	if fired != 1 {
		t.Fatalf("equal-length batch openSet swap fired=%d, want 1", fired)
	}
	if m.Has(aa) || !m.Has(bb) {
		t.Fatalf("model open set diverged after equal-length batch swap: aa=%t bb=%t", m.Has(aa), m.Has(bb))
	}
}

func TestHostProbeCoalescesReversalsAndCancelsOnUnmount(t *testing.T) {
	ui.TakeTurn(t)
	disabled, visible := ui.NewSignal(false), ui.NewSignal(true)
	light, dark := ui.LightTheme(), ui.DarkTheme()
	native := ui.NewSignal(light)
	var host *paintutil.HostProbe
	var changes int
	tt := ui.NewTester(func() {
		ui.Themed(native).Disabled(disabled).Children(func() {
			ui.Show(visible, func() {
				root := ui.Column().Style(s.Size(40))
				host = paintutil.NewHostProbe(true, nil, nil)
				host.Attach(root)
				ui.Watch(host.Get, func(bool, bool) { changes++ })
			})
		})
	}, 80, 80)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	changes = 0
	initial := host.Tokens().Peek()

	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	disabled.Set(false)
	native.Set(light)
	tt.Frame()
	tt.Frame()
	if host.DisabledEdges() != 1 || changes != 0 || ui.Untrack(host.Get) || host.Tokens().Peek() != initial {
		t.Fatalf("reversal published stale host state: edges=%d changes=%d", host.DisabledEdges(), changes)
	}
	disabled.Set(true)
	native.Set(dark)
	tt.Frame()
	visible.Set(false)
	ui.Flush()
	tt.Frame()
	if host.DisabledEdges() != 2 || changes != 0 || ui.Untrack(host.Get) || host.Tokens().Peek() != initial {
		t.Fatal("host state changed after unmount")
	}
}

func TestCycleGuardAndRetainAreIterativeAndCycleSafe(t *testing.T) {
	a := &FileNode{ID: "a", Name: "a", Path: "/a", Directory: true, Loaded: true, Expanded: true}
	b := &FileNode{ID: "b", Name: "b", Path: "/a/b", Directory: true, Loaded: true, Expanded: true}
	a.Children = []*FileNode{b, nil, b}
	b.Children = []*FileNode{a}

	safeRoots, pruned := buildCycleGuard([]*FileNode{nil, a, a})
	if len(safeRoots) != 1 || safeRoots[0] != a {
		t.Fatalf("safeRoots = %v, want [a]", safeRoots)
	}
	if len(pruned[a]) != 1 || pruned[a][0] != b {
		t.Fatalf("pruned[a] = %v, want [b]", pruned[a])
	}
	if len(pruned[b]) != 0 {
		t.Fatalf("pruned[b] = %v, want empty (back-edge pruned)", pruned[b])
	}

	// State methods handle cyclic snapshots without stack overflow or panic.
	s := &State{Nodes: []*FileNode{a}}
	if !s.IsDirectory(s.Item(a)) || !s.IsDirectory(s.Item(b)) {
		t.Fatal("cyclic snapshot nodes not indexed")
	}
	sub := s.Subscription(true, true, false, "/a")
	if len(sub.Directories) != 2 {
		t.Fatalf("Subscription directories = %v, want 2", sub.Directories)
	}

	// RetainFileNodes handles cyclic old and cyclic next trees without overflow.
	nextA := &FileNode{ID: "a", Name: "a", Path: "/a", Directory: true, Loaded: true}
	nextB := &FileNode{ID: "b", Name: "b", Path: "/a/b", Directory: true, Loaded: true}
	nextA.Children = []*FileNode{nextB}
	nextB.Children = []*FileNode{nextA}
	RetainFileNodes([]*FileNode{a}, []*FileNode{nextA})
	if !nextA.Expanded || !nextB.Expanded {
		t.Fatalf("RetainFileNodes did not retain expansion across cycle: a=%t b=%t", nextA.Expanded, nextB.Expanded)
	}
}

func TestBuildCycleGuardAndWalkEnforceMaxDepth256(t *testing.T) {
	const total = 2048
	nodes := make([]*FileNode, total)
	for i := range nodes {
		nodes[i] = &FileNode{
			ID:        "n" + string(rune('0'+i%10)) + "_" + itoa(i+1),
			Name:      "dir_" + itoa(i+1),
			Path:      "/p/" + itoa(i+1),
			Directory: true,
			Loaded:    true,
			Expanded:  true,
		}
		if i > 0 {
			nodes[i-1].Children = []*FileNode{nodes[i]}
		}
	}

	// buildCycleGuard prunes at depth 256 without mutating caller Children.
	safeRoots, pruned := buildCycleGuard([]*FileNode{nodes[0]})
	if len(safeRoots) != 1 || safeRoots[0] != nodes[0] {
		t.Fatalf("unexpected safeRoots: %v", safeRoots)
	}
	if _, ok := pruned[nodes[maxFileTreeDepth-1]]; !ok {
		t.Fatalf("expected depth-%d node to be pruned as leaf boundary", maxFileTreeDepth)
	}
	if len(nodes[maxFileTreeDepth-1].Children) != 1 {
		t.Fatal("buildCycleGuard mutated caller-owned Children slice")
	}

	// walkFileNodes visits exactly maxFileTreeDepth nodes.
	visited := 0
	walkFileNodes([]*FileNode{nodes[0]}, fileChildren, func(_ *FileNode) bool {
		visited++
		return true
	})
	if visited != maxFileTreeDepth {
		t.Fatalf("walkFileNodes visited %d nodes, want %d", visited, maxFileTreeDepth)
	}

	// State indexing reaches depth 256 and prunes depth 257 safely.
	st := &State{Nodes: []*FileNode{nodes[0]}}
	if !st.IsDirectory(st.Item(nodes[maxFileTreeDepth-1])) {
		t.Fatalf("depth-%d node missing from State index", maxFileTreeDepth)
	}
	if st.IsDirectory(st.Item(nodes[maxFileTreeDepth])) {
		t.Fatalf("depth-%d node should be pruned beyond max depth %d", maxFileTreeDepth+1, maxFileTreeDepth)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
