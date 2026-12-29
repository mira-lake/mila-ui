package changespanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func TestInlineNoteReusedIDAcrossRevisions(t *testing.T) {
	snapshot := func(rev, body string, line int) *changespanel.Data {
		return &changespanel.Data{
			Files: []changespanel.File{{Path: "a", Revision: rev, NewText: "one\ntwo"}},
			Notes: []changespanel.ReviewNote{{ID: "n", Path: "a", Line: line, Body: body}},
		}
	}
	src := ui.NewSignal(snapshot("r1", "obsolete", 1))
	var state changespanel.State
	state.ExpandAll(src.Peek().Files)
	var deleted []string
	tt := panelTester(t, func() {
		changespanel.Panel(&state, src, changespanel.Options{OnDeleteNote: func(id string) {
			deleted = append(deleted, src.Peek().Files[0].Revision+"/"+id)
		}})
	}, 800, 600)
	tt.SetLocale("en")
	for range 3 {
		tt.Frame()
	}
	if !tt.HasExactText("obsolete") {
		t.Fatal("missing original note")
	}
	src.Set(snapshot("r2", "replacement", 2))
	for range 4 {
		tt.Frame()
	}
	if tt.HasExactText("obsolete") {
		if err := tt.Click("Delete note"); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("obsolete card after revision change, host received deletes %v", deleted)
	}
	if !tt.HasExactText("replacement") {
		t.Fatal("missing replacement card")
	}
	// Even identical content may belong to a different snapshot.
	del, ok := tt.Find("Delete note")
	if !ok {
		t.Fatal("missing delete action")
	}
	tt.Press(del.Center(), 0)
	src.Set(snapshot("r3", "replacement", 2))
	for range 4 {
		tt.Frame()
	}
	tt.Release(del.Center())
	if len(deleted) != 0 {
		t.Fatalf("press crossed revisions, host received deletes %v", deleted)
	}
	if err := tt.Click("Delete note"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(deleted) != 1 || deleted[0] != "r3/n" {
		t.Fatalf("host received deletes %v, want [r3/n]", deleted)
	}
}
