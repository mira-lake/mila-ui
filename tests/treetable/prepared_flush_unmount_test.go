package treetable_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableCompareReentrantMutateUnmountFlushesStateSignals(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	})
	if err != nil {
		t.Fatal(err)
	}
	st.SetSort(ui.SortOrder{Column: "name"})

	showTable := ui.NewSignal(false)
	mutated := false
	var observedChecked int
	var observedLabel string
	var observedExpanded bool

	cols := []ui.TableColumn{{ID: "name", Title: "Name", Width: 180, Sortable: true}}
	h := testkit.New(t, func() {
		ctx := ui.Current()
		ui.Effect(func() {
			observedChecked = st.CheckedLeafCount()
			observedLabel = st.Label("x")
			observedExpanded = st.IsExpanded("g")
		})
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Show(showTable.Get, func() {
				treetable.TreeTable(st, cols, func(id string, _ int) {
					ui.Text(func() string { return st.Label(id) })
				}, treetable.Options{
					Selectable: prop.True,
					Compare: func(_, a, b string) int {
						if !mutated {
							mutated = true
							_ = st.ReplaceRows([]treetable.Row{
								{
									ID:    "g",
									Label: "Group",
									Children: []treetable.Row{
										{ID: "x", Label: "Xray"},
									},
								},
							})
							st.SetExpanded("g", true)
							st.SetChecked("x", true)
							st.Close()
							// Unmount the table before buildTreeTable's deferred flushPrepared runs.
							ctx.Post(func() { showTable.Set(false) })
						}
						la, lb := st.Label(a), st.Label(b)
						switch {
						case la < lb:
							return -1
						case la > lb:
							return 1
						default:
							return 0
						}
					},
				}).Style(s.Size(s.Fill))
			})
		})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

	if observedChecked != 0 || observedLabel != "" || observedExpanded {
		t.Fatalf("unexpected initial observer state: checked=%d label=%q expanded=%v",
			observedChecked, observedLabel, observedExpanded)
	}

	showTable.Set(true)
	h.SettleFrames(3)
	if !mutated {
		t.Fatal("Compare callback did not run")
	}
	if showTable.Peek() {
		t.Fatal("expected TreeTable view to unmount")
	}
	if observedChecked != 1 || observedLabel != "Xray" || !observedExpanded {
		t.Fatalf("external observers missed prepared State mutations after unmount: checked=%d (want 1) label=%q (want %q) expanded=%v (want true)",
			observedChecked, observedLabel, "Xray", observedExpanded)
	}
}

func TestTreeTableCompareReentrantCloseUnmountFlushesClosedSignal(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	})
	if err != nil {
		t.Fatal(err)
	}

	showSecond := ui.NewSignal(false)
	closedInCompare := false
	var observedLabel string

	cols := []ui.TableColumn{{ID: "name", Title: "Name", Width: 180, Sortable: true}}
	h := testkit.New(t, func() {
		ctx := ui.Current()
		ui.Effect(func() {
			observedLabel = st.Label("a")
		})
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			// Surviving sibling subscribes to st's closed signal via its disabled binding.
			treetable.TreeTable(st, cols, func(id string, _ int) {
				ui.Text(func() string { return st.Label(id) })
			}, treetable.Options{
				Label: prop.Str("SurvivingTree"),
			}).Style(s.Height(140))

			ui.Show(showSecond.Get, func() {
				treetable.TreeTable(st, cols, func(id string, _ int) {
					ui.Text(func() string { return st.Label(id) })
				}, treetable.Options{
					Label: prop.Str("TransientTree"),
					Compare: func(_, a, b string) int {
						if !closedInCompare {
							closedInCompare = true
							st.Close()
							// Unmount the transient view before buildTreeTable's deferred flushPrepared runs.
							ctx.Post(func() { showSecond.Set(false) })
						}
						if a < b {
							return -1
						}
						if a > b {
							return 1
						}
						return 0
					},
				}).Style(s.Height(140))
			})
		})
	}, testkit.WithSize(480, 320), testkit.WithReduceMotion(true))

	// Sanity check: surviving tree starts enabled.
	if node := h.MustAccessByRole(ui.RoleTreeGrid, "SurvivingTree"); node.Disabled {
		t.Fatal("surviving tree started disabled before Close")
	}

	st.SetSort(ui.SortOrder{Column: "name"})
	showSecond.Set(true)
	h.SettleFrames(3)

	if !closedInCompare {
		t.Fatal("Compare callback did not run on transient TreeTable mount")
	}
	if showSecond.Peek() {
		t.Fatal("expected transient TreeTable to unmount")
	}
	if observedLabel != "Alpha" {
		t.Fatalf("expected closed state to remain readable, got label=%q", observedLabel)
	}
	if node := h.MustAccessByRole(ui.RoleTreeGrid, "SurvivingTree"); !node.Disabled {
		t.Fatal("surviving tree stayed enabled after reentrant Close + transient unmount: closedSig was not flushed")
	}
}
