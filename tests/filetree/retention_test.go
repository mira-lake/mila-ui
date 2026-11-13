package filetree_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"testing"
)

func BenchmarkFileRetainWide(b *testing.B) {
	for _, n := range []int{2000, 8000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			old := make([]*filetree.FileNode, n)
			next := make([]*filetree.FileNode, n)
			for i := range old {
				id := fmt.Sprint(i)
				old[i] = &filetree.FileNode{ID: id, Path: id}
				next[i] = &filetree.FileNode{ID: id, Path: id}
			}
			b.ResetTimer()
			for b.Loop() {
				filetree.RetainFileNodes(old, next)
			}
		})
	}
}

func TestFileTreeMatchingAndRetentionIdentity(t *testing.T) {
	leaf := &filetree.FileNode{ID: "same", Name: "needle", Path: "/a"}
	other := &filetree.FileNode{ID: "same", Name: "other", Path: "/b"}
	parent := &filetree.FileNode{ID: "root", Directory: true, Children: []*filetree.FileNode{leaf, other}}
	state := filetree.FileTreeState{Query: "needle", Nodes: []*filetree.FileNode{parent}}
	tt := ui.NewTester(func(c *ui.Context) { filetree.FileTree(c, &state, filetree.FileTreeOptions{}) }, 500, 400)
	if !tt.HasText("needle") || tt.HasText("other") || parent.Expanded {
		t.Fatal("match/expansion/identity changed")
	}
	next := []*filetree.FileNode{{ID: "same", Path: "/b"}, {ID: "same", Path: "/a"}}
	leaf.Expanded = true
	filetree.RetainFileNodes([]*filetree.FileNode{leaf, other}, next)
	if next[0].Expanded || !next[1].Expanded {
		t.Fatal("literal path identity lost")
	}
}
