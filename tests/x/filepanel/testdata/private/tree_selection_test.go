package filepanel

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
)

func TestTreeSelectionFollowsDocumentChanges(t *testing.T) {
	ui.TakeTurn(t)
	var st State
	data := Data{Tree: []*filetree.FileNode{
		{ID: "a", Path: "a.go", Name: "a.go"},
		{ID: "b", Path: "b.go", Name: "b.go"},
		{ID: "c", Path: "c.go", Name: "c.go"},
	}, Document: &Document{Path: "a.go", Content: "first"}}
	syncFilesTreeState(&st, nil, data, false)
	// Exercise the panel's synchronization with a multi-select view of its tree.
	tt := ui.NewTester(func() { filetree.FileTree(&st.Tree, filetree.Options{Multiple: true}) }, 440, 320)
	defer tt.Close()
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "a.go")
	if !ok {
		t.Fatal("missing first row")
	}
	tt.ClickAt(row.Bounds.Center())
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Frame()
	check := func(cursor string, ids ...string) {
		t.Helper()
		var got []string
		for _, item := range st.Tree.Selection() {
			got = append(got, item.ID)
		}
		if st.Tree.Selected != cursor || !slices.Equal(got, ids) {
			t.Fatalf("cursor %q selection %v, want %q %v", st.Tree.Selected, got, cursor, ids)
		}
	}
	check("b", "a", "b")
	syncTree := func(narrow bool) {
		syncFilesTreeState(&st, nil, data, narrow)
		tt.Frame()
	}
	data.Document = &Document{Path: "a.go", Content: "updated"}
	syncTree(false)
	check("b", "a", "b")
	data.Document = &Document{Path: "c.go"}
	syncTree(false)
	check("c", "c")
	all := data.Tree
	data.Tree = all[:2]
	syncTree(false)
	check("")
	data.Tree = all
	syncTree(false)
	check("c", "c")
	syncTree(true)
	check("")
	data.Document = &Document{Path: "a.go"}
	syncTree(false)
	check("a", "a")
	data.Document = nil
	syncTree(false)
	check("")
}
