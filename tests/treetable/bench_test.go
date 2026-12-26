package treetable_test

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func benchmarkTreeRows(n int) []treetable.TreeTableRow {
	children := make([]treetable.TreeTableRow, n)
	for i := range children {
		children[i] = treetable.TreeTableRow{ID: fmt.Sprintf("row-%04d", i), Label: fmt.Sprintf("Resource %04d", i)}
	}
	return []treetable.TreeTableRow{{ID: "root", Label: "Resources", Children: children}}
}

func mountTreeTableBench(b *testing.B, n int, expanded, themed bool, opts treetable.Options) (*treetable.State, *ui.Tester) {
	b.Helper()
	st, err := treetable.NewTreeTableState(benchmarkTreeRows(n))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(st.Close)
	if expanded {
		st.SetExpanded("root", true)
	}
	columns := []ui.TableColumn{{ID: "name", Title: "Name"}}
	w, h := float32(420), float32(210)
	var th *ui.Theme
	if themed {
		columns = append(columns, ui.TableColumn{ID: "value", Title: "Value", Width: 100})
		opts.Label = prop.Str("Resources")
		w, h = 800, 480
		th = themeui.Theme(false)
	}
	view := func() {
		if th != nil {
			ui.Current().SetTheme(th)
		}
		treetable.TreeTable(st, columns, nil, opts).Style(s.Size(s.Fill, s.Fill))
	}
	harness := testkit.New(b, view, testkit.WithSize(w, h), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	return st, harness.Tester
}

func mustVisibleTreeRowRange(b *testing.B, tt *ui.Tester) (minRow, maxRow int) {
	b.Helper()
	ok := false
	for _, txt := range tt.Texts() {
		rest, found := strings.CutPrefix(txt, "Resource ")
		if !found {
			continue
		}
		idx, err := strconv.Atoi(rest)
		if err != nil {
			continue
		}
		if !ok || idx < minRow {
			minRow = idx
		}
		if !ok || idx > maxRow {
			maxRow = idx
		}
		ok = true
	}
	if !ok {
		b.Fatal("no visible Resource rows in viewport")
	}
	return minRow, maxRow
}

func BenchmarkTreeTableScroll10000(b *testing.B) {
	_, tt := mountTreeTableBench(b, 10000, true, false, treetable.Options{})
	delta := float32(600)
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		if i%128 == 64 {
			delta = -600
		} else if i%128 == 0 {
			delta = 600
		}
		tt.Scroll(ui.Point{X: 200, Y: 100}, 0, delta)
	}
}

// BenchmarkTreeTableWideScroll times reversible viewport scrolling across wide
// single-branch trees at head/middle/tail to exercise siblingPlace lookups.
func BenchmarkTreeTableWideScroll(b *testing.B) {
	const (
		rowHeight float32 = 40
		stepDelta float32 = 600 // 15 rows; clears the 210 DIP viewport plus overscan.
	)
	scrollPt := ui.Point{X: 200, Y: 100}
	for _, tc := range []struct {
		name    string
		n       int
		baseRow int
	}{
		{name: "1000/head", n: 1000, baseRow: 20},
		{name: "1000/tail", n: 1000, baseRow: 960},
		{name: "10000/head", n: 10000, baseRow: 20},
		{name: "10000/middle", n: 10000, baseRow: 5000},
		{name: "10000/tail", n: 10000, baseRow: 9960},
	} {
		b.Run(tc.name, func(b *testing.B) {
			_, tt := mountTreeTableBench(b, tc.n, true, false, treetable.Options{})

			tt.Scroll(scrollPt, 0, float32(tc.baseRow)*rowHeight)
			minA, maxA := mustVisibleTreeRowRange(b, tt)
			if minA < tc.baseRow-12 || minA > tc.baseRow+12 {
				b.Fatalf("initial range [%d..%d] not near row %d", minA, maxA, tc.baseRow)
			}
			tt.Scroll(scrollPt, 0, stepDelta)
			minB, maxB := mustVisibleTreeRowRange(b, tt)
			if minB <= maxA || maxB >= tc.n-1 {
				b.Fatalf("down range [%d..%d] must clear %d without hitting bottom %d", minB, maxB, maxA, tc.n-1)
			}
			tt.Scroll(scrollPt, 0, -stepDelta)
			if minC, maxC := mustVisibleTreeRowRange(b, tt); minC != minA || maxC != maxA {
				b.Fatalf("up range [%d..%d], want restored [%d..%d]", minC, maxC, minA, maxA)
			}

			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				if i&1 == 0 {
					tt.Scroll(scrollPt, 0, stepDelta)
				} else {
					tt.Scroll(scrollPt, 0, -stepDelta)
				}
			}

			wantMin, wantMax := minA, maxA
			if b.N&1 == 1 {
				wantMin, wantMax = minB, maxB
			}
			if gotMin, gotMax := mustVisibleTreeRowRange(b, tt); gotMin != wantMin || gotMax != wantMax {
				b.Fatalf("final range [%d..%d], want [%d..%d] after %d iterations", gotMin, gotMax, wantMin, wantMax, b.N)
			}
		})
	}
}

func BenchmarkTreeTableSmallReply10000(b *testing.B) {
	rows := append(benchmarkTreeRows(10000), treetable.TreeTableRow{ID: "branch", HasChildren: true})
	st, err := treetable.NewTreeTableState(rows)
	if err != nil {
		b.Fatal(err)
	}
	defer st.Close()
	children := []treetable.TreeTableRow{{ID: "child"}}
	b.ReportAllocs()
	for b.Loop() {
		req, ok := st.RequestChildren("branch")
		if !ok {
			b.Fatal("could not refresh branch")
		}
		if err := st.ReceiveChildren(req, children, nil); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkTreeTableWarmFrame times steady-state frames on an expanded tree.
func BenchmarkTreeTableWarmFrame(b *testing.B) {
	for _, n := range []int{300, 3000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			_, tt := mountTreeTableBench(b, n, true, true, treetable.Options{})
			tt.Frame()
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

// BenchmarkTreeTableExpandCollapse times SetExpanded plus tt.Frame with reduced
// motion so disclosure transitions settle within one frame.
func BenchmarkTreeTableExpandCollapse(b *testing.B) {
	for _, n := range []int{300, 3000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			st, tt := mountTreeTableBench(b, n, false, true, treetable.Options{})
			check := func(want bool) {
				b.Helper()
				if st.IsExpanded("root") != want || tt.HasText("Resource 0000") != want {
					b.Fatalf("expanded=%t hasChild=%t, want %t", st.IsExpanded("root"), tt.HasText("Resource 0000"), want)
				}
			}

			check(false)
			st.SetExpanded("root", true)
			tt.Frame()
			check(true)
			st.SetExpanded("root", false)
			tt.Frame()
			check(false)

			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				st.SetExpanded("root", i&1 == 0)
				tt.Frame()
			}
			check(b.N&1 == 1)
		})
	}
}

// BenchmarkTreeTableSortPublish times alternating sibling sort publication.
func BenchmarkTreeTableSortPublish(b *testing.B) {
	cmp := treetable.Options{Compare: func(_, a, b string) int { return strings.Compare(a, b) }}
	for _, n := range []int{1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			st, tt := mountTreeTableBench(b, n, true, false, cmp)
			ends := [2]string{"Resource 0000", fmt.Sprintf("Resource %04d", n-1)}
			check := func(first int) {
				if !tt.HasText(ends[first]) || tt.HasText(ends[1-first]) {
					b.Fatalf("expected only %q at the top of the sorted branch", ends[first])
				}
			}
			for _, first := range []int{1, 0} {
				st.SetSort(ui.SortOrder{Column: "name", Descending: first == 1})
				tt.Frame()
				check(first)
			}
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				st.SetSort(ui.SortOrder{Column: "name", Descending: i&1 == 0})
				tt.Frame()
			}
			check(b.N & 1)
		})
	}
}

func BenchmarkTreeTableSetChecked(b *testing.B) {
	rows := benchmarkTreeRows(1000)
	children := rows[0].Children
	children[0].Disabled = true
	for _, tc := range []struct {
		name, id string
		on       bool
		toggle   bool
	}{
		{name: "Missing", id: "absent"},
		{name: "Disabled", id: children[0].ID},
		{name: "LeafOff", id: children[1].ID},
		{name: "LeafOn", id: children[1].ID, on: true},
		{name: "LeafToggle", id: children[2].ID, toggle: true},
		{name: "AllOff"},
		{name: "AllOn", on: true},
		{name: "AllToggle", toggle: true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			st, err := treetable.NewTreeTableState(rows)
			if err != nil {
				b.Fatal(err)
			}
			defer st.Close()
			set := st.SetAllChecked
			if tc.id != "" {
				set = func(on bool) { st.SetChecked(tc.id, on) }
			}
			on := tc.on
			set(on)
			b.ReportAllocs()
			for b.Loop() {
				if tc.toggle {
					on = !on
				}
				set(on)
			}
		})
	}
}

func BenchmarkTreeTableExpandedDisabledBranches(b *testing.B) {
	for _, n := range []int{100, 1000, 2000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rows := benchmarkTreeRows(n)
			for i := range rows[0].Children {
				child := &rows[0].Children[i]
				child.Disabled, child.HasChildren = true, true
			}
			st, err := treetable.NewTreeTableState(rows)
			if err != nil {
				b.Fatal(err)
			}
			defer st.Close()
			// Keep the parent collapsed so every size renders one native row.
			for _, child := range rows[0].Children {
				st.SetExpanded(child.ID, true)
			}
			columns := []ui.TableColumn{{ID: "name", Title: "Name"}}
			tt := ui.NewTester(func() {
				treetable.TreeTable(st, columns, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
			}, 320, 120)
			defer tt.Close()
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func benchmarkLargeAndSmallBranchRows(bigChildren int) []treetable.TreeTableRow {
	big := make([]treetable.TreeTableRow, bigChildren)
	for i := range big {
		id := fmt.Sprintf("big-%06d", i)
		big[i] = treetable.TreeTableRow{ID: id, Label: id}
	}
	return []treetable.TreeTableRow{
		{ID: "small", Label: "Small", Children: []treetable.TreeTableRow{{ID: "small-0", Label: "Small 0"}}},
		{ID: "big", Label: "Big", Children: big},
	}
}

// BenchmarkTreeTableSmallBranchRefresh measures refreshing a single-child branch
// beside a small or large sibling branch (both expanded and collapsed).
func BenchmarkTreeTableSmallBranchRefresh(b *testing.B) {
	columns := []ui.TableColumn{{ID: "name", Title: "Name"}}
	reply := []treetable.TreeTableRow{{ID: "small-0", Label: "Small 0"}}
	for _, tc := range []struct {
		name      string
		bigN      int
		bigOpen   bool
		smallOpen bool
		retain    bool
	}{
		{name: "small-10/open", bigN: 10, bigOpen: true, smallOpen: true},
		{name: "large-100000/big-open", bigN: 100000, bigOpen: true, smallOpen: true},
		{name: "large-100000/big-closed", bigN: 100000, bigOpen: false, smallOpen: true},
		{name: "large-100000/big-open-retain", bigN: 100000, bigOpen: true, smallOpen: true, retain: true},
	} {
		b.Run(tc.name+"/request", func(b *testing.B) {
			st, err := treetable.NewTreeTableState(benchmarkLargeAndSmallBranchRows(tc.bigN))
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(st.Close)
			st.SetExpanded("big", tc.bigOpen)
			st.SetExpanded("small", tc.smallOpen)
			h := testkit.New(b, func() {
				treetable.TreeTable(st, columns, nil, treetable.Options{RetainCells: tc.retain}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(420, 210), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			h.Frame()
			b.ReportAllocs()
			for b.Loop() {
				req, ok := st.RequestChildren("small")
				if !ok {
					b.Fatal("RequestChildren(small) failed")
				}
				h.Frame()
				b.StopTimer()
				if err := st.ReceiveChildren(req, reply, nil); err != nil {
					b.Fatal(err)
				}
				h.Frame()
				b.StartTimer()
			}
		})
		b.Run(tc.name+"/receive", func(b *testing.B) {
			st, err := treetable.NewTreeTableState(benchmarkLargeAndSmallBranchRows(tc.bigN))
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(st.Close)
			st.SetExpanded("big", tc.bigOpen)
			st.SetExpanded("small", tc.smallOpen)
			h := testkit.New(b, func() {
				treetable.TreeTable(st, columns, nil, treetable.Options{RetainCells: tc.retain}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(420, 210), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			h.Frame()
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				req, ok := st.RequestChildren("small")
				if !ok {
					b.Fatal("RequestChildren(small) failed")
				}
				h.Frame()
				b.StartTimer()
				if err := st.ReceiveChildren(req, reply, nil); err != nil {
					b.Fatal(err)
				}
				h.Frame()
			}
		})
	}
}

// BenchmarkTreeTableSmallBranchRefreshCustomSort measures refreshing and
// retrying a single-child branch beside a 100,000-row sibling branch while a
// fixed custom comparator is active.
func BenchmarkTreeTableSmallBranchRefreshCustomSort(b *testing.B) {
	columns := []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}
	reply := []treetable.TreeTableRow{{ID: "small-0", Label: "Small 0"}}
	failErr := errors.New("offline")
	for _, tc := range []struct {
		name    string
		bigOpen bool
	}{
		{name: "big-closed", bigOpen: false},
		{name: "big-open", bigOpen: true},
	} {
		b.Run(tc.name+"/retry-fail", func(b *testing.B) {
			var compares int64
			st, err := treetable.NewTreeTableState(benchmarkLargeAndSmallBranchRows(100000))
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(st.Close)
			st.SetSort(ui.SortOrder{Column: "name"})
			st.SetExpanded("big", tc.bigOpen)
			st.SetExpanded("small", true)
			h := testkit.New(b, func() {
				treetable.TreeTable(st, columns, nil, treetable.Options{
					Compare: func(_, a, b string) int {
						compares++
						return strings.Compare(a, b)
					},
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(420, 210), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			h.Frame()
			compares = 0
			b.ReportAllocs()
			for b.Loop() {
				req, ok := st.RequestChildren("small")
				if !ok {
					b.Fatal("RequestChildren(small) failed")
				}
				h.Frame()
				if err := st.ReceiveChildren(req, nil, failErr); err != nil {
					b.Fatal(err)
				}
				h.Frame()
			}
			b.ReportMetric(float64(compares)/float64(b.N), "compares/op")
		})
		b.Run(tc.name+"/receive", func(b *testing.B) {
			var compares int64
			st, err := treetable.NewTreeTableState(benchmarkLargeAndSmallBranchRows(100000))
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(st.Close)
			st.SetSort(ui.SortOrder{Column: "name"})
			st.SetExpanded("big", tc.bigOpen)
			st.SetExpanded("small", true)
			h := testkit.New(b, func() {
				treetable.TreeTable(st, columns, nil, treetable.Options{
					Compare: func(_, a, b string) int {
						compares++
						return strings.Compare(a, b)
					},
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(420, 210), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			h.Frame()
			compares = 0
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				req, ok := st.RequestChildren("small")
				if !ok {
					b.Fatal("RequestChildren(small) failed")
				}
				h.Frame()
				before := compares
				b.StartTimer()
				if err := st.ReceiveChildren(req, reply, nil); err != nil {
					b.Fatal(err)
				}
				h.Frame()
				_ = before
			}
			b.ReportMetric(float64(compares)/float64(b.N), "compares/op")
		})
	}
}

// BenchmarkTreeTableSmallBranchToggleBesideExpanded measures toggling a
// single-child branch while other expanded rows occupy the tree.
func BenchmarkTreeTableSmallBranchToggleBesideExpanded(b *testing.B) {
	columns := []ui.TableColumn{{ID: "name", Title: "Name"}}
	for _, n := range []int{10, 1000, 10000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			st, err := treetable.NewTreeTableState(benchmarkLargeAndSmallBranchRows(n))
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(st.Close)
			st.SetExpanded("big", true)
			h := testkit.New(b, func() {
				treetable.TreeTable(st, columns, nil, treetable.Options{
					ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(420, 210), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			h.Frame()
			open := false
			b.ReportAllocs()
			for b.Loop() {
				open = !open
				st.SetExpanded("small", open)
				h.Frame()
			}
		})
	}
}

// BenchmarkTreeTableParentChildKeyJump measures Left/Right parent-child jumps
// near the head and tail of a large expanded branch.
func BenchmarkTreeTableParentChildKeyJump(b *testing.B) {
	const n = 100000
	columns := []ui.TableColumn{{ID: "name", Title: "Name"}}
	rows := benchmarkTreeRows(n)
	rows[0].Children[0].Children = []treetable.TreeTableRow{{ID: "head-leaf", Label: "Head leaf"}}
	rows[0].Children[n-1].Children = []treetable.TreeTableRow{{ID: "tail-leaf", Label: "Tail leaf"}}
	for _, tc := range []struct {
		name     string
		branchID string
		leafID   string
		toEnd    bool
	}{
		{name: "head", branchID: rows[0].Children[0].ID, leafID: "head-leaf", toEnd: false},
		{name: "tail", branchID: rows[0].Children[n-1].ID, leafID: "tail-leaf", toEnd: true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			st, err := treetable.NewTreeTableState(rows)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(st.Close)
			st.SetExpanded("root", true)
			st.SetExpanded(tc.branchID, true)
			h := testkit.New(b, func() {
				treetable.TreeTable(st, columns, nil, treetable.Options{
					ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(420, 210), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			r, ok := h.Find("Resources")
			if !ok {
				b.Fatal("missing Resources row")
			}
			h.ClickAt(ui.Point{X: r.X + min(r.W/2, 120), Y: r.Y + r.H/2})
			if tc.toEnd {
				h.Key(0, ui.KeyEnd)
			} else {
				h.Key(0, ui.KeyDown)
				h.Key(0, ui.KeyDown)
			}
			h.Frame()
			if st.CurrentID() != tc.leafID {
				b.Fatalf("expected cursor on %q, got %q", tc.leafID, st.CurrentID())
			}
			b.ReportAllocs()
			for b.Loop() {
				h.Key(0, ui.KeyLeft)
				h.Key(0, ui.KeyRight)
			}
		})
	}
}

// BenchmarkTreeTableSetCheckedScale measures single-leaf check toggling across
// small to very large trees.
func BenchmarkTreeTableSetCheckedScale(b *testing.B) {
	for _, n := range []int{10, 1000, 10000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rows := benchmarkTreeRows(n)
			st, err := treetable.NewTreeTableState(rows)
			if err != nil {
				b.Fatal(err)
			}
			defer st.Close()
			target := rows[0].Children[n/2].ID
			on := false
			b.ReportAllocs()
			for b.Loop() {
				on = !on
				st.SetChecked(target, on)
			}
		})
	}
}
