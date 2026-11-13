package filetree_test

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
	"testing"
)

func TestFileTreeRetainsAndSubscriptions(t *testing.T) {
	s := filetreecore.FileTreeState{Ref: fileTestRef()}
	n := &filetreecore.FileNode{ID: "dir", Path: "/项目", Directory: true, Expanded: true, Children: []*filetreecore.FileNode{{ID: "a", Name: "same"}}}
	s.Nodes = []*filetreecore.FileNode{n}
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
	s := filetreecore.FileTreeState{Ref: fileTestRef()}
	old := &filetreecore.FileNode{ID: "child", Path: "/same", Directory: true, Expanded: true, Loaded: true, Children: []*filetreecore.FileNode{{ID: "leaf", Path: "/same/leaf"}}}
	root := &filetreecore.FileNode{ID: "root", Directory: true, Children: []*filetreecore.FileNode{old}}
	s.Nodes = []*filetreecore.FileNode{root}
	next := &filetreecore.FileNode{ID: "child", Path: "/same", Directory: true}
	s.Apply(s.Begin(root), []*filetreecore.FileNode{next}, "")
	if !next.Expanded || len(next.Children) != 1 {
		t.Fatal("lost subtree")
	}
	tok := s.Begin(root)
	s.Subscription(false, true, false, "")
	if s.Apply(tok, nil, "") {
		t.Fatal("hidden read accepted")
	}
}

func fileTestRef() filetreecore.FileRef {
	return filetreecore.FileRef{Server: "A", Session: "甲", Root: "/项目", Source: "disk", Window: "w1", Path: "/项目/中文 空格 [a].md"}
}
