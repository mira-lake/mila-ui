package treetable_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableProjectionGeneration(t *testing.T) {
	rows := []treetable.TreeTableRow{{ID: "z", HasChildren: true}, {ID: "a"}}
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	// Observe the native cache contract without adding a component API for it.
	generation := func() uint64 {
		return reflect.ValueOf(s).Elem().FieldByName("outline").Elem().FieldByName("Generation").Uint()
	}
	base := generation()
	if base == 0 {
		t.Fatal("native flatten cache starts disabled")
	}
	comparator := func(_, a, b string) int { return strings.Compare(a, b) }
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil,
			treetable.Options{Compare: comparator, ReduceMotion: true}).Fill()
	}, 400, 300)
	for _, open := range []bool{false, true, false, true} {
		s.SetExpanded("z", open)
		tt.Frame()
		if got := generation(); got != base {
			t.Fatalf("disclosure %v changed generation from %d to %d", open, base, got)
		}
	}
	s.Sort = ui.SortOrder{Column: "name"}
	tt.Frame()
	if got := generation(); got != base+1 {
		t.Fatalf("sibling reorder generation = %d, want %d", got, base+1)
	}
	req, ok := s.RequestChildren("z")
	if !ok {
		t.Fatal("unloaded branch did not start a request")
	}
	tt.Frame()
	if got := generation(); got != base+1 {
		t.Fatalf("updating the existing notice generation = %d, want %d", got, base+1)
	}
	rows[0].Children = []treetable.TreeTableRow{{ID: "child"}}
	if err := s.ReceiveChildren(req, rows[0].Children, nil); err != nil {
		t.Fatal(err)
	}
	if generation() == 0 {
		t.Fatal("retiring the old outline reset its generation")
	}
	tt.Frame()
	if got := generation(); got != base+2 || !tt.HasText("child") {
		t.Fatalf("resolved child generation = %d, want %d, texts=%v", got, base+2, tt.Texts())
	}
	if err := s.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := generation(); got != base+2 {
		t.Fatalf("equivalent snapshot generation = %d, want %d", got, base+2)
	}
	comparator = func(_, a, b string) int { return strings.Compare(b, a) }
	if err := s.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := generation(); got != base+3 {
		t.Fatalf("generation after applying new comparison = %d, want %d", got, base+3)
	}
}
