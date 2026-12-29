package filetree

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

type countedAvailability struct {
	ui.Reader[bool]
	reads int
}

func (r *countedAvailability) Get() bool {
	r.reads++
	return r.Reader.Get()
}

func TestOrdinaryKeyDoesNotReevaluateRowActions(t *testing.T) {
	ui.TakeTurn(t)
	st := State{Selected: "a"}
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		st.Nodes = append(st.Nodes, &FileNode{ID: id, Name: id, Path: "/" + id})
	}
	tt := ui.NewTester(func() {
		FileTree(&st, Options{
			HideHeader: true, Label: func() string { return "Files" },
			Trailing:      func(Item) { ui.Text("meta") },
			HoverTrailing: func(i Item) bool { ui.Button("More " + i.ID); return true },
		})
	}, 420, 320)
	defer tt.Close()
	tt.Frame()
	if err := tt.Focus("Files"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	rt := st.view.views[0]
	if len(rt.mountedRows) != 5 || !tt.HasText("More a") {
		t.Fatal("missing rows or cursor action")
	}
	// Each session checks availability before deciding whether to mount.
	counter := &countedAvailability{Reader: rt.effDisabled}
	rt.effDisabled = counter
	tt.Key(0, ui.KeyQ)
	if counter.reads != 0 {
		t.Fatalf("ordinary key triggered %d availability reads", counter.reads)
	}
}
