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

func TestFileTreeReplacementReadAuthority(t *testing.T) {
	for _, kind := range []string{"complete", "complete-empty", "unloaded", "partial"} {
		t.Run(kind, func(t *testing.T) {
			old := &filetree.FileNode{ID: "dir", Path: "/work", Directory: true, Expanded: true}
			s := filetree.FileTreeState{Ref: fileTestRef(), Nodes: []*filetree.FileNode{old}}
			read := s.Begin(old)
			next := &filetree.FileNode{ID: old.ID, Path: old.Path, Directory: true, Loaded: kind != "unloaded", Partial: kind == "partial"}
			if kind != "complete-empty" {
				next.Children = []*filetree.FileNode{{ID: "new", Path: "/work/new"}}
			}
			s.Replace([]*filetree.FileNode{next})
			if !next.Expanded {
				t.Fatal("replacement lost expansion")
			}
			authoritative := kind == "complete" || kind == "complete-empty"
			accepted := s.Apply(read, []*filetree.FileNode{{ID: "old", Path: "/work/old"}}, "")
			if accepted == authoritative {
				t.Fatalf("old read accepted=%t for %s replacement", accepted, kind)
			}
			if authoritative {
				if next.Loading || next.Request != 0 || (kind == "complete" && next.Children[0].ID != "new") || (kind == "complete-empty" && len(next.Children) != 0) {
					t.Fatal("complete replacement inherited stale read state or children")
				}
				if !s.Apply(s.Begin(next), nil, "") {
					t.Fatal("new read after replacement was rejected")
				}
			} else if next.Children[0].ID != "old" {
				t.Fatal("incomplete replacement did not retain the pending read")
			}
			if old.Request != read.Request || !old.Loading {
				t.Fatal("retention mutated the previous snapshot")
			}
		})
	}
}

func TestFileTreeCompleteParentRetainsUnloadedChildRead(t *testing.T) {
	child := &filetree.FileNode{ID: "child", Path: "/work/child", Directory: true}
	root := &filetree.FileNode{ID: "root", Path: "/work", Directory: true, Loaded: true, Children: []*filetree.FileNode{child}}
	s := filetree.FileTreeState{Ref: fileTestRef(), Nodes: []*filetree.FileNode{root}}
	rootRead, childRead := s.Begin(root), s.Begin(child)
	nextChild := &filetree.FileNode{ID: child.ID, Path: child.Path, Directory: true}
	s.Replace([]*filetree.FileNode{{ID: root.ID, Path: root.Path, Directory: true, Loaded: true, Children: []*filetree.FileNode{nextChild}}})
	if s.Apply(rootRead, nil, "") || !s.Apply(childRead, nil, "") {
		t.Fatal("complete parent must invalidate its read without canceling an unread child")
	}
}
