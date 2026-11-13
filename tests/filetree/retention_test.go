package filetree_test

import (
	"fmt"
	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
	"testing"
)

func BenchmarkFileRetainWide(b *testing.B) {
	for _, n := range []int{2000, 8000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			old := make([]*filetreecore.FileNode, n)
			next := make([]*filetreecore.FileNode, n)
			for i := range old {
				id := fmt.Sprint(i)
				old[i] = &filetreecore.FileNode{ID: id, Path: id}
				next[i] = &filetreecore.FileNode{ID: id, Path: id}
			}
			b.ResetTimer()
			for b.Loop() {
				filetreecore.FileRetainNodes(old, next)
			}
		})
	}
}

func TestFileTreeMatchingAndRetentionIdentity(t *testing.T) {
	leaf := &filetreecore.FileNode{ID: "same", Name: "needle", Path: "/a"}
	other := &filetreecore.FileNode{ID: "same", Name: "other", Path: "/b"}
	parent := &filetreecore.FileNode{ID: "root", Directory: true, Children: []*filetreecore.FileNode{leaf, other}}
	state := filetreecore.FileTreeState{Nodes: []*filetreecore.FileNode{parent}}
	m := state.Prepare(false).Matches(state.Nodes, "needle")
	if !m[parent] || !m[leaf] || m[other] || parent.Expanded {
		t.Fatal("match/expansion/identity changed")
	}
	next := []*filetreecore.FileNode{{ID: "same", Path: "/b"}, {ID: "same", Path: "/a"}}
	leaf.Expanded = true
	filetreecore.FileRetainNodes([]*filetreecore.FileNode{leaf, other}, next)
	if next[0].Expanded || !next[1].Expanded {
		t.Fatal("literal path identity lost")
	}
}
