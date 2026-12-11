package treetable_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func BenchmarkTreeTableScroll10000(b *testing.B) {
	st, err := treetable.NewTreeTableState(benchmarkTreeRows(10000))
	if err != nil {
		b.Fatal(err)
	}
	st.SetExpanded("root", true)
	columns := []ui.TableColumn{{ID: "name", Title: "Name"}}
	tt := ui.NewTester(func() {
		treetable.TreeTable(st, columns, nil, treetable.Options{ReduceMotion: true}).Style(s.Size(s.Fill, s.Fill))
	}, 420, 210)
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

func BenchmarkTreeTableSmallReply10000(b *testing.B) {
	rows := append(benchmarkTreeRows(10000), treetable.TreeTableRow{ID: "branch", HasChildren: true})
	st, err := treetable.NewTreeTableState(rows)
	if err != nil {
		b.Fatal(err)
	}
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

func BenchmarkTreeTableRebuild(b *testing.B) {
	for _, n := range []int{300, 3000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			model, err := treetable.NewTreeTableState(benchmarkTreeRows(n))
			if err != nil {
				b.Fatal(err)
			}
			model.SetExpanded("root", true)
			th := themeui.Theme(false)
			columns := []ui.TableColumn{{ID: "name", Title: "Name"}, {ID: "value", Title: "Value", Width: 100}}
			tt := ui.NewTester(func() {
				ui.Current().SetTheme(th)
				treetable.TreeTable(model, columns, nil, treetable.Options{Label: "Resources", ReduceMotion: true}).Style(s.Size(s.Fill, s.Fill))
			}, 800, 480)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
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
			// Keep the parent collapsed so every size renders one native row.
			for _, child := range rows[0].Children {
				st.SetExpanded(child.ID, true)
			}
			columns := []ui.TableColumn{{ID: "name", Title: "Name"}}
			tt := ui.NewTester(func() {
				treetable.TreeTable(st, columns, nil, treetable.Options{ReduceMotion: true}).Style(s.Size(s.Fill, s.Fill))
			}, 320, 120)
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
