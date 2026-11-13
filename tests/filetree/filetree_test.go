package filetree_test

import (
	"github.com/mira-lake/mila-ui/ui/filetree"
	"testing"
)

func TestFileTreeRetainsAndSubscriptions(t *testing.T) {
	s := filetree.FileTreeState{Ref: fileTestRef()}
	n := &filetree.FileNode{ID: "dir", Path: "/项目", Directory: true, Expanded: true, Children: []*filetree.FileNode{{ID: "a", Name: "same"}}}
	s.Nodes = []*filetree.FileNode{n}
	tok := s.Begin(n)
	wrong := tok
	wrong.Ref.Session = "other"
	if s.Apply(wrong, nil, "") {
		t.Fatal("source")
	}
	s.Apply(tok, nil, "failure")
	if len(n.Children) != 1 || n.Loaded {
		t.Fatal("failed as empty")
	}
	q := s.Subscription(true, true, false, "/file")
	if !q.Active || len(q.Directories) != 1 {
		t.Fatal(q)
	}
	q = s.Subscription(false, true, false, "/file")
	if q.Active || q.CurrentPath != "" || len(q.Directories) != 0 {
		t.Fatal(q)
	}
	tok = s.Begin(n)
	if !s.Apply(tok, nil, "") || !n.Loaded || len(n.Children) != 0 {
		t.Fatal("true empty")
	}
}
func TestFileTreeExpansionRetained(t *testing.T) {
	s := filetree.FileTreeState{Ref: fileTestRef()}
	old := &filetree.FileNode{ID: "child", Path: "/same", Directory: true, Expanded: true, Loaded: true, Children: []*filetree.FileNode{{ID: "leaf", Path: "/same/leaf"}}}
	root := &filetree.FileNode{ID: "root", Directory: true, Children: []*filetree.FileNode{old}}
	s.Nodes = []*filetree.FileNode{root}
	next := &filetree.FileNode{ID: "child", Path: "/same", Directory: true}
	s.Apply(s.Begin(root), []*filetree.FileNode{next}, "")
	if !next.Expanded || len(next.Children) != 1 {
		t.Fatal("lost subtree")
	}
	tok := s.Begin(root)
	s.Subscription(false, true, false, "")
	if s.Apply(tok, nil, "") {
		t.Fatal("hidden read accepted")
	}
}

func fileTestRef() filetree.FileRef {
	return filetree.FileRef{Server: "A", Session: "甲", Root: "/项目", Source: "disk", Window: "w1", Path: "/项目/中文 空格 [a].md"}
}
