package treetable_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
	"github.com/mira-lake/mila-ui/ui/undobutton"
)

func TestTreeTableRetainedAction(t *testing.T) {
	const delay = 300 * time.Millisecond
	for _, change := range []string{"unrelated", "target", "source", "disabled", "row disabled", "removed", "unmounted", "reset"} {
		t.Run(change, func(t *testing.T) {
			group := treetable.Row{ID: "group", Children: []treetable.Row{{ID: "child"}}}
			st, err := treetable.NewState([]treetable.Row{group})
			if err != nil {
				t.Fatal(err)
			}
			active := ui.NewSignal(st)
			target := ui.NewSignal("original")
			disabled := ui.NewSignal(false)
			var undo undobutton.State
			t.Cleanup(undo.Reset)
			var called string
			var at time.Time
			h := testkit.New(t, func() {
				ui.DynamicOn(active.Get, func(cur *treetable.State) {
					if cur == nil {
						return
					}
					treetable.TreeTable(cur, []ui.TableColumn{{ID: "name"}, {ID: "action", Width: 200}}, func(id string, col int) {
						if col == 0 {
							ui.Text(func() string { return cur.Label(id) })
						} else if id == group.ID {
							ui.DynamicOn(target.Get, func(value string) {
								undobutton.Button(&undo, "Restore", undobutton.Options{
									Duration: delay, UndoLabel: prop.Str("Undo"),
									Style: button.Style{Size: button.Small},
									OnCommit: func(ticket uint64) {
										called = value
										at = ui.Current().Now()
										undo.Complete(ticket, nil)
									},
								})
							})
						}
					}, treetable.Options{
						RetainCells: true,
					}).Style(s.Size(s.Fill, s.Fill)).Disabled(disabled)
				})
			}, testkit.WithSize(500, 280), testkit.WithReduceMotion(true))

			deadline := h.Now().Add(delay)
			h.MustClick("Restore")
			h.Advance(80 * time.Millisecond)
			if undo.Phase() != undobutton.Pending {
				t.Fatal("restore did not enter the undo window")
			}

			rows := []treetable.Row{{ID: "other", HasChildren: true}, group}
			switch change {
			case "unrelated":
				if err := st.ReplaceRows(rows); err != nil {
					t.Fatal(err)
				}
				h.Frame()
				req, ok := st.RequestChildren("other")
				if !ok {
					t.Fatal("could not load the other branch")
				}
				if err := st.ReceiveChildren(req, []treetable.Row{{ID: "new"}}, nil); err != nil {
					t.Fatal(err)
				}
				h.Frame()
				if !h.Focused("Undo") || st.IsExpanded(group.ID) {
					t.Fatal("embedded action lost focus or toggled the branch")
				}
				// Advance includes one final frame. Stop two frames short
				// and then cross the original deadline.
				h.Advance(deadline.Sub(h.Now()) - 48*time.Millisecond)
				if called != "" || undo.Phase() != undobutton.Pending {
					t.Fatalf("early commit or cancellation at %v", h.Now().Sub(deadline))
				}
				before := h.Now()
				h.SettleFrames(3)
				frame := h.Now().Sub(before) / 3
				if called != "original" || at.Before(deadline) || at.After(deadline.Add(frame)) {
					t.Fatalf("committed %q at %v, want original within one frame of %v", called, at, deadline)
				}
				return
			case "target":
				target.Set("replacement")
				if err := st.ReplaceRows(rows); err != nil {
					t.Fatal(err)
				}
			case "source":
				next, err := treetable.NewState(rows)
				if err != nil {
					t.Fatal(err)
				}
				active.Set(next)
			case "disabled":
				disabled.Set(true)
			case "row disabled":
				rows[1].Disabled = true
				if err := st.ReplaceRows(rows); err != nil {
					t.Fatal(err)
				}
			case "removed":
				if err := st.ReplaceRows(rows[:1]); err != nil {
					t.Fatal(err)
				}
			case "unmounted":
				active.Set(nil)
			case "reset":
				undo.Reset()
				h.Frame()
				if undo.Phase() != undobutton.Idle || h.Timers() != 0 {
					t.Fatalf("reset action phase=%v timers=%d", undo.Phase(), h.Timers())
				}
				h.Advance(delay)
				if called != "" {
					t.Fatalf("reset action committed %q", called)
				}
				return
			}
			h.Frame()
			if undo.Phase() != undobutton.Pending {
				t.Fatalf("%s canceled countdown: phase=%v, want pending", change, undo.Phase())
			}
			h.Advance(delay)
			if called != "original" || undo.Phase() != undobutton.Succeeded {
				t.Fatalf("%s did not commit with click-time callback: called=%q phase=%v", change, called, undo.Phase())
			}
			h.Advance(700 * time.Millisecond)
			if !undo.Settled() || h.Timers() != 0 {
				t.Fatalf("%s did not settle cleanly: settled=%v timers=%d", change, undo.Settled(), h.Timers())
			}
			disabled.Set(false)
			h.Frame()
		})
	}
}

func TestTreeTableDefaultSnapshotRefreshesExternalCells(t *testing.T) {
	rows := []treetable.Row{{ID: "group", Children: []treetable.Row{{ID: "child"}}}}
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	value := "first"
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name"}}, func(string, int) {
			ui.Text(value)
		}, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	})
	if !h.HasText(value) {
		t.Fatal("missing initial value")
	}
	value = "second"
	if err := st.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.HasText(value) || h.HasText("first") {
		t.Fatalf("external value after replacement: %v", h.Texts())
	}
	req, ok := st.RequestChildren("group")
	if !ok {
		t.Fatal("could not refresh children")
	}
	value = "third"
	if err := st.ReceiveChildren(req, rows[0].Children, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.HasText(value) || h.HasText("second") {
		t.Fatalf("external value after reply: %v", h.Texts())
	}
}

func TestTreeTableRetainedHierarchy(t *testing.T) {
	row := treetable.Row{ID: "branch", Label: "Original"}
	parent := treetable.Row{ID: "parent", Children: []treetable.Row{{ID: "other"}}}
	st, err := treetable.NewState([]treetable.Row{row, parent})
	if err != nil {
		t.Fatal(err)
	}
	st.SetExpanded("parent", true)
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}, nil, treetable.Options{
			RetainCells: true, Selectable: prop.True,
			Compare: func(_, a, b string) int { return strings.Compare(a, b) },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(500, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	clickTreeRow(t, h.Tester, "Original")
	start := h.MustAccessByRole(ui.RoleText, "Original").Bounds
	row.Label = "Renamed"
	row.Children = []treetable.Row{{ID: "leaf"}}
	parent.Children = append(parent.Children, row)
	replace := func(rows ...treetable.Row) {
		t.Helper()
		if err := st.ReplaceRows(rows); err != nil {
			t.Fatal(err)
		}
		h.Frame()
	}
	replace(parent)
	disc := h.MustAccessByRole(ui.RoleDisclosure, "Expand Renamed")
	if disc.Level != 2 || disc.PosInSet != 2 || disc.SetSize != 2 || disc.Disabled {
		t.Fatalf("reparented disclosure: %+v", disc)
	}
	if !h.HasText("Renamed") || h.HasText("Original") || h.MustAccessByRole(ui.RoleText, "Renamed").Bounds.X <= start.X || st.CurrentID() != row.ID {
		t.Fatalf("reparented row lost its cursor, label or indent: %q %v", st.CurrentID(), h.Texts())
	}
	st.SetSort(ui.SortOrder{Column: "name"})
	h.Frame()
	disc = h.MustAccessByRole(ui.RoleDisclosure, "Expand Renamed")
	if disc.PosInSet != 1 || disc.SetSize != 2 {
		t.Fatalf("sorted disclosure: %+v", disc)
	}
	req, ok := st.RequestChildren(parent.ID)
	if !ok {
		t.Fatal("RequestChildren(parent) failed")
	}
	h.Frame()
	mustRowAccessPlace(t, h, "Renamed", 2, 1, 3)
	mustRowAccessPlace(t, h, "parent · Loading children…", 2, 3, 3)
	if err := st.ReceiveChildren(req, parent.Children, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	mustRowAccessPlace(t, h, "Renamed", 2, 1, 2)
	h.MustClick("Select Renamed")
	if st.CheckState("leaf") != ui.CheckOn || st.IsExpanded(row.ID) {
		t.Fatal("checkbox did not select the new child independently")
	}
	pt := h.MustAccessByRole(ui.RoleText, "Renamed").Bounds.Center()
	h.Press(pt, 0)
	replace(parent)
	h.Release(pt)
	if !st.IsExpanded(row.ID) || !h.HasText("leaf") {
		t.Fatal("unchanged branch did not expand across refresh")
	}
	parent.Disabled = true
	replace(parent)
	disc = h.MustAccessByRole(ui.RoleDisclosure, "Collapse Renamed")
	if !disc.Disabled || disc.PosInSet != 1 || disc.SetSize != 2 || st.CanSelect("leaf") {
		t.Fatalf("descendant ignored inherited disablement or lost sibling place: %+v", disc)
	}
	clickTreeRow(t, h.Tester, "Renamed")
	if !st.IsExpanded(row.ID) {
		t.Fatal("disabled branch collapsed")
	}
	row.Children = nil
	replace(row)
	if _, ok := h.AccessByRole(ui.RoleDisclosure, ""); ok || h.MustAccessByRole(ui.RoleText, "Renamed").Bounds.X != start.X || !st.CanSelect(row.ID) {
		t.Fatal("terminal row retained branch metadata")
	}
	// Same-batch delete+readd before Frame preserves disclosure place; pending snapshot stays readable after Close.
	other := treetable.Row{ID: "other"}
	row.Children = []treetable.Row{{ID: "leaf"}}
	replace(row, other)
	if err := st.ReplaceRows([]treetable.Row{other}); err != nil {
		t.Fatal(err)
	}
	row.Disabled = true
	replace(row, other)
	if disc := h.MustAccessByRole(ui.RoleDisclosure, "Expand Renamed"); !disc.Disabled || disc.PosInSet != 1 || disc.SetSize != 2 {
		t.Fatalf("same-batch remove+readd disclosure: %+v", disc)
	}
	if err := st.ReplaceRows([]treetable.Row{{ID: "only", Label: "Only"}}); err != nil {
		t.Fatal(err)
	}
	st.Close()
	h.Frame()
	mustRowAccessPlace(t, h, "Only", 1, 1, 1)
}

func TestTreeTableRetainedVirtualWindow(t *testing.T) {
	rows := benchmarkTreeRows(10000)[0].Children
	st, err := treetable.NewState(rows[:100])
	if err != nil {
		t.Fatal(err)
	}
	var mounted, retired int
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name"}}, func(id string, _ int) {
			mounted++
			ui.OnCleanup(func() { retired++ })
			ui.Text(func() string { return st.Label(id) })
		}, treetable.Options{RetainCells: true, Selectable: prop.True}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(450, 220), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, rows[0].Label)
	h.Key(0, ui.KeySpace)
	initial := mounted
	if err := st.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	h.SettleFrames(100)
	if initial == 0 || initial >= 100 || mounted != initial || retired != 0 || st.CurrentID() != rows[0].ID || st.CheckState(rows[0].ID) != ui.CheckOn {
		t.Fatalf("window changed on growth: initial=%d mounted=%d retired=%d cursor=%q", initial, mounted, retired, st.CurrentID())
	}
	mustRowAccessPlace(t, h, rows[0].Label, 1, 1, len(rows))
	h.Key(0, ui.KeyEnd)
	last := rows[len(rows)-1]
	if !h.HasText(last.Label) || st.CurrentID() != last.ID || retired == 0 || mounted >= 100 {
		t.Fatalf("window after End: mounted=%d retired=%d cursor=%q", mounted, retired, st.CurrentID())
	}
	mustRowAccessPlace(t, h, last.Label, 1, len(rows), len(rows))
	if err := st.ReplaceRows(nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if mounted != retired || st.CurrentID() != "" || h.Timers() != 0 {
		t.Fatalf("empty window: mounted=%d retired=%d cursor=%q timers=%d", mounted, retired, st.CurrentID(), h.Timers())
	}
}
