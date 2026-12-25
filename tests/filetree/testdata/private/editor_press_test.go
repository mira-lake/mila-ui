package filetree

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUnfocusedRenamePressClearsDirectoryCandidate(t *testing.T) {
	ui.TakeTurn(t)
	node := &FileNode{ID: "note", Name: "note.txt", Path: "/note.txt"}
	st := State{Nodes: []*FileNode{node}}
	var other ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			other = ui.Button("Other")
			FileTree(&st, Options{OnAction: func(FileTreeActionRequest) {}})
		})
	}, 500, 420)
	defer tt.Close()
	tt.SetLocale("en")
	if !st.Edit(st.Item(node), FileTreeRename) {
		t.Fatal("rename did not start")
	}
	tt.Frame()
	tt.Frame()
	box, ok := tt.Find("Name")
	if !ok || !tt.Focused("Name") {
		t.Fatal("name editor missing or not initially focused")
	}
	other.Focus()
	tt.Frame()
	if !other.Focused() {
		t.Fatal("could not move focus away from the editor")
	}
	st.view.dirPress = &dirClickCandidate{key: "pending"}
	tt.Press(box.Center(), 0)
	if !tt.Focused("Name") || st.view.dirPress != nil {
		t.Errorf("focused=%v pending=%v", tt.Focused("Name"), st.view.dirPress != nil)
	}
	tt.Release(box.Center())
}
