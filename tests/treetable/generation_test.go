package treetable_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableEqualCountNativeDisclosureSwap(t *testing.T) {
	rows := []treetable.TreeTableRow{
		{ID: "open", Children: []treetable.TreeTableRow{{ID: "old child"}}},
		{ID: "middle"},
		{ID: "closed", Children: []treetable.TreeTableRow{{ID: "new child"}}},
	}
	rows = append(rows, benchmarkTreeRows(20)[0].Children...)
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	s.SetExpanded("open", true)
	height := float32(300)
	var batch func()
	tt := ui.NewTester(func(c *ui.Context) {
		table := treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil,
			treetable.Options{ReduceMotion: true}).Height(height)
		table.DrawOver(func(*ui.Painter, ui.Rect) {
			if batch != nil {
				f := batch
				batch = nil
				f()
			}
		})
	}, 460, 360)
	oldRow, oldOK := tt.AccessByRole(ui.RoleTreeItem, "open")
	newRow, newOK := tt.AccessByRole(ui.RoleTreeItem, "closed")
	if !oldOK || !newOK {
		t.Fatal("missing branch rows")
	}
	// Leave the second arrow clickable but its row partially clipped. Its
	// child will still need scrolling after the first branch loses one row.
	height = newRow.Bounds.Y + newRow.Bounds.H/2 + 4
	tt.Frame()
	batch = func() {
		for _, r := range []ui.Rect{oldRow.Bounds, newRow.Bounds} {
			tt.ClickAt(r.X+18, r.Y+r.H/2)
		}
	}
	tt.Frame()
	tt.Frame()
	if batch != nil || s.IsExpanded("open") || !s.IsExpanded("closed") {
		t.Fatalf("native disclosure batch left open=%t closed=%t", s.IsExpanded("open"), s.IsExpanded("closed"))
	}
	child, ok := tt.Find("new child")
	if !ok || child.H < newRow.Bounds.H || child.Y+child.H > height {
		t.Fatalf("child of the newly opened branch is clipped: %v, viewport height %g", child, height)
	}
}

func TestTreeTableSteadyOpenSetAddsNoFrameAllocations(t *testing.T) {
	rows := make([]treetable.TreeTableRow, 20)
	for i := range rows {
		rows[i].ID = fmt.Sprintf("top-%d", i)
	}
	rows = append(rows, benchmarkTreeRows(1000)...)
	s, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	columns := []ui.TableColumn{{ID: "name", Title: "Name"}}
	tt := ui.NewTester(func(c *ui.Context) {
		treetable.TreeTable(c, s, columns, nil, treetable.Options{ReduceMotion: true}).Fill()
	}, 400, 200)
	collapsed := testing.AllocsPerRun(20, tt.Frame)
	s.SetExpanded("root", true)
	tt.Frame()
	// Only the open set changes. The same rows occupy the viewport.
	if expanded := testing.AllocsPerRun(20, tt.Frame); expanded > collapsed {
		t.Fatalf("steady open set added %g allocations per frame", expanded-collapsed)
	}
}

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
