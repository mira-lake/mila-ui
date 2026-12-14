package treetable_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableEqualCountNativeDisclosureSwap(t *testing.T) {
	makeRows := func() []treetable.TreeTableRow {
		rows := []treetable.TreeTableRow{
			{ID: "open", Children: []treetable.TreeTableRow{{ID: "old child"}}},
			{ID: "middle"},
			{ID: "closed", Children: []treetable.TreeTableRow{{ID: "new child"}}},
		}
		return append(rows, benchmarkTreeRows(20)[0].Children...)
	}

	t.Run("sequential", func(t *testing.T) {
		st, err := treetable.NewTreeTableState(makeRows())
		if err != nil {
			t.Fatal(err)
		}
		st.SetExpanded("open", true)
		height := ui.NewSignal[float32](300)
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil,
				treetable.Options{}).Style(s.Dynamic(func() s.Attr {
				return s.Height(height.Get())
			}))
		}, testkit.WithSize(460, 360), testkit.WithReduceMotion(true))
		oldRow, oldOK := h.AccessByRole(ui.RoleRow, "open")
		newRow, newOK := h.AccessByRole(ui.RoleRow, "closed")
		if !oldOK || !newOK {
			t.Fatal("missing branch rows")
		}
		rowH := newRow.Bounds.H
		// Leave the second arrow clickable but its row partially clipped. Its
		// child will still need scrolling after the first branch loses one row.
		hVal := newRow.Bounds.Y + rowH/2 + 4
		height.Set(hVal)
		h.Frame()

		h.ClickAt(ui.Point{X: oldRow.Bounds.X + 18, Y: oldRow.Bounds.Y + oldRow.Bounds.H/2})
		newRowAfter, ok := h.AccessByRole(ui.RoleRow, "closed")
		if !ok {
			t.Fatal("missing closed row after collapse")
		}
		h.ClickAt(ui.Point{X: newRowAfter.Bounds.X + 18, Y: newRowAfter.Bounds.Y + newRowAfter.Bounds.H/2})
		h.Frame()
		if st.IsExpanded("open") || !st.IsExpanded("closed") {
			t.Fatalf("disclosure swap left open=%t closed=%t", st.IsExpanded("open"), st.IsExpanded("closed"))
		}
		child, ok := h.AccessByRole(ui.RoleRow, "new child")
		if !ok || child.Bounds.H < rowH || child.Bounds.Y < 0 || child.Bounds.Y+child.Bounds.H > hVal {
			t.Fatalf("child of the newly opened branch is clipped: %+v, rowH=%g, viewport height %g", child.Bounds, rowH, hVal)
		}
	})

	t.Run("same_batch_equal_count_swap", func(t *testing.T) {
		st, err := treetable.NewTreeTableState(makeRows())
		if err != nil {
			t.Fatal(err)
		}
		st.SetExpanded("open", true)
		height := ui.NewSignal[float32](300)
		var swapNow func()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil,
					treetable.Options{}).Style(s.Dynamic(func() s.Attr {
					return s.Height(height.Get())
				}))
				ui.Button("SwapBatch").OnClick(func() {
					if swapNow != nil {
						swapNow()
					}
				})
			})
		}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
		_, oldOK := h.AccessByRole(ui.RoleRow, "open")
		newRow, newOK := h.AccessByRole(ui.RoleRow, "closed")
		if !oldOK || !newOK {
			t.Fatal("missing branch rows")
		}
		rowH := newRow.Bounds.H
		hVal := newRow.Bounds.Y + rowH/2 + 4
		height.Set(hVal)
		h.Frame()

		// Collapse "open" and interactively expand "closed" inside a single event
		// handler turn (same reactive batch, equal total visible row count).
		closedDisc := h.MustAccessByRole(ui.RoleDisclosure, "展开 closed")
		swapNow = func() {
			st.SetExpanded("open", false)
			h.ClickAt(closedDisc.Bounds.Center())
		}
		if err := h.Click("SwapBatch"); err != nil {
			t.Fatalf("click SwapBatch: %v", err)
		}
		h.Frame()
		if st.IsExpanded("open") || !st.IsExpanded("closed") {
			t.Fatalf("same-batch swap left open=%t closed=%t", st.IsExpanded("open"), st.IsExpanded("closed"))
		}
		child, ok := h.AccessByRole(ui.RoleRow, "new child")
		if !ok || child.Bounds.H < rowH || child.Bounds.Y < 0 || child.Bounds.Y+child.Bounds.H > hVal {
			t.Fatalf("same-batch child clipped: %+v, rowH=%g, viewport height %g", child.Bounds, rowH, hVal)
		}
	})
}

func TestTreeTableSteadyOpenSetAddsNoFrameAllocations(t *testing.T) {
	rows := make([]treetable.TreeTableRow, 20)
	for i := range rows {
		rows[i].ID = fmt.Sprintf("top-%d", i)
	}
	rows = append(rows, benchmarkTreeRows(1000)...)
	st, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	columns := []ui.TableColumn{{ID: "name", Title: "Name"}}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, columns, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))
	collapsed := testing.AllocsPerRun(20, h.Frame)
	st.SetExpanded("root", true)
	h.Frame()
	// Only the open set changes. The same rows occupy the viewport.
	if expanded := testing.AllocsPerRun(20, h.Frame); expanded > collapsed {
		t.Fatalf("steady open set added %g allocations per frame", expanded-collapsed)
	}
}

func TestTreeTableSortAndReplyOrdering(t *testing.T) {
	rows := []treetable.TreeTableRow{{ID: "z", HasChildren: true}, {ID: "a"}}
	st, err := treetable.NewTreeTableState(rows)
	if err != nil {
		t.Fatal(err)
	}
	descending := false
	comparator := func(_, a, b string) int {
		n := strings.Compare(a, b)
		if descending {
			return -n
		}
		return n
	}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil,
			treetable.Options{Compare: comparator}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))

	st.SetExpanded("z", true)
	h.Frame()
	zBefore, okZ := h.Find("z")
	aBefore, okA := h.Find("a")
	if !okZ || !okA || zBefore.Y >= aBefore.Y {
		t.Fatalf("unsorted order wrong: z=%+v a=%+v", zBefore, aBefore)
	}

	st.SetSort(ui.SortOrder{Column: "name"})
	h.Frame()
	aSorted, _ := h.Find("a")
	zSorted, _ := h.Find("z")
	if aSorted.Y >= zSorted.Y {
		t.Fatalf("ascending sort order wrong: a=%+v z=%+v", aSorted, zSorted)
	}

	req, ok := st.RequestChildren("z")
	if !ok {
		t.Fatal("unloaded branch did not start a request")
	}
	h.Frame()
	rows[0].Children = []treetable.TreeTableRow{{ID: "child"}}
	if err := st.ReceiveChildren(req, rows[0].Children, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.HasText("child") {
		t.Fatalf("resolved child missing: texts=%v", h.Texts())
	}

	descending = true
	if err := st.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	zAfter, _ := h.Find("z")
	aAfter, _ := h.Find("a")
	if zAfter.Y >= aAfter.Y {
		t.Fatalf("updated comparator did not re-sort on ReplaceRows: z=%+v a=%+v", zAfter, aAfter)
	}
}
