package mila

import (
	"fmt"
	"testing"
)

func TestFileSaveObservedBeforeAcknowledgement(t *testing.T) {
	for _, external := range []bool{false, true} {
		t.Run(fmt.Sprint(external), func(t *testing.T) {
			d := fileTestDocument("old")
			d.Editor.Buffer.Set("saved")
			token, ok := d.BeginSave()
			if !ok {
				t.Fatal("save rejected")
			}
			d.Editor.Buffer.Set("newer")
			observed := d.Disk
			observed.Version = "v2"
			observed.Text = token.Text
			if external {
				observed.Version = "v3"
				observed.Text = "external"
			}
			d.ApplyRead(d.BeginRead(), observed)
			if d.Conflict == nil {
				t.Fatal("expected protected observation")
			}
			if !d.ApplySave(token, FileSaveReply{State: Confirmed, Version: "v2"}) {
				t.Fatal("receipt rejected")
			}
			if d.Editor.Buffer.String() != "newer" || !d.Dirty() || !d.Editor.Buffer.CanUndo() {
				t.Fatal("newer draft lost")
			}
			if external {
				if d.Conflict == nil {
					t.Fatal("external change erased")
				}
			} else {
				if d.Conflict != nil {
					t.Fatal("own confirmed write permanently blocks next save")
				}
				if _, ok := d.BeginSave(); !ok {
					t.Fatal("next draft save blocked")
				}
			}
		})
	}
}
func BenchmarkFileRetainWide(b *testing.B) {
	for _, n := range []int{2000, 8000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			old := make([]*FileNode, n)
			next := make([]*FileNode, n)
			for i := range old {
				id := fmt.Sprint(i)
				old[i] = &FileNode{ID: id, Path: id}
				next[i] = &FileNode{ID: id, Path: id}
			}
			b.ResetTimer()
			for b.Loop() {
				fileRetainNodes(old, next)
			}
		})
	}
}

func TestFileTreeMatchingAndRetentionIdentity(t *testing.T) {
	leaf := &FileNode{ID: "same", Name: "needle", Path: "/a"}
	other := &FileNode{ID: "same", Name: "other", Path: "/b"}
	parent := &FileNode{ID: "root", Directory: true, Children: []*FileNode{leaf, other}}
	state := FileTreeState{Nodes: []*FileNode{parent}}
	m := state.prepare(false).matches(state.Nodes, "needle")
	if !m[parent] || !m[leaf] || m[other] || parent.Expanded {
		t.Fatal("match/expansion/identity changed")
	}
	next := []*FileNode{{ID: "same", Path: "/b"}, {ID: "same", Path: "/a"}}
	leaf.Expanded = true
	fileRetainNodes([]*FileNode{leaf, other}, next)
	if next[0].Expanded || !next[1].Expanded {
		t.Fatal("literal path identity lost")
	}
}
