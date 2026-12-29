package treetable_test

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableMountedSnapshotReleasesRowIDs(t *testing.T) {
	for _, update := range []string{"replace", "reply", "small branch reply"} {
		t.Run(update, func(t *testing.T) {
			children := make([]treetable.Row, 64)
			oldIDs := make([]weak.Pointer[byte], len(children))
			for i := range children {
				name := fmt.Sprintf("row-%02d", i)
				data := name + strings.Repeat(".", 4096)
				children[i].ID = data[:len(name)]
				oldIDs[i] = weak.Make(unsafe.StringData(data))
			}
			roots := []treetable.Row{{ID: "root", Children: children}}
			if update == "small branch reply" {
				roots = append(roots, treetable.Row{ID: "sibling", Disabled: true, Children: benchmarkTreeRows(128)[0].Children})
			}
			st, err := treetable.NewState(roots)
			if err != nil {
				t.Fatal(err)
			}
			st.SetExpanded("root", true)
			st.SetAllChecked(true)
			st.SetChecked("row-63", false)
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil,
					treetable.Options{Selectable: prop.True}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
			if !h.HasText("row-00") || h.HasText("row-63") {
				t.Fatal("expected only the first rows in the viewport")
			}
			next := []treetable.Row{{ID: "row-00"}, {ID: "new"}}
			if update == "replace" {
				err = st.ReplaceRows([]treetable.Row{{ID: "root", Children: next}})
			} else {
				req, ok := st.RequestChildren("root")
				if !ok {
					t.Fatal("could not refresh the root")
				}
				err = st.ReceiveChildren(req, next, nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			h.Frame()
			if !h.HasText("new") || !slices.Equal(st.CheckedLeafIDs(), []string{"row-00"}) {
				t.Fatal("replacement did not preserve the surviving choice")
			}
			runtime.GC()
			for i, key := range oldIDs {
				if key.Value() != nil {
					t.Errorf("mounted table retained the previous storage for row %d", i)
				}
			}
			runtime.KeepAlive(h)
		})
	}
}

func TestTreeTableChildRepliesReleaseOversizedIndex(t *testing.T) {
	roots := make([]treetable.Row, 8)
	for i := range roots {
		id := fmt.Sprintf("branch-%d", i)
		roots[i].ID = id
		for j := range 16 {
			roots[i].Children = append(roots[i].Children, treetable.Row{ID: fmt.Sprintf("%s-%d", id, j)})
		}
	}
	st, err := treetable.NewState(roots)
	if err != nil {
		t.Fatal(err)
	}
	index := reflect.ValueOf(st).Elem().FieldByName("tree").FieldByName("nodes")
	initial := index.Pointer()
	refresh := func(id string, children []treetable.Row) {
		t.Helper()
		req, ok := st.RequestChildren(id)
		if !ok {
			t.Fatalf("cannot refresh %q", id)
		}
		if err := st.ReceiveChildren(req, children, nil); err != nil {
			t.Fatal(err)
		}
	}
	refresh(roots[0].ID, nil)
	if index.Pointer() != initial {
		t.Fatal("small reply rebuilt the index of the surviving tree")
	}
	for _, branch := range roots[1:6] {
		refresh(branch.ID, nil)
	}
	if index.Pointer() == initial || index.Len() != 40 {
		t.Fatalf("successive removals kept the oversized index or lost rows: %d nodes", index.Len())
	}
	small := index.Pointer()
	refresh(roots[6].ID, benchmarkTreeRows(64))
	if index.Pointer() == small || st.Label("row-0063") == "" {
		t.Fatal("large nested reply did not rebuild a complete index")
	}
}

func TestTreeTableSnapshotKeepsScrolledCursorAndChecks(t *testing.T) {
	rows := benchmarkTreeRows(200)[0].Children
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil,
			treetable.Options{Selectable: prop.True}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(500, 250), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, rows[0].Label)
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeySpace)
	last := rows[len(rows)-1]
	before, ok := h.Find(last.Label)
	if !ok || st.CurrentID() != last.ID || st.CheckState(last.ID) != ui.CheckOn {
		t.Fatal("End and Space did not select the last row")
	}
	if err := st.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	h.Frame()
	after, ok := h.Find(last.Label)
	if !ok || after.Y != before.Y || st.CurrentID() != last.ID {
		t.Fatalf("current %q, last row moved from %v to %v", st.CurrentID(), before, after)
	}
	if err := st.ReplaceRows(rows[1:]); err != nil {
		t.Fatal(err)
	}
	st.Close()
	if st.CurrentID() != last.ID || st.CheckState(last.ID) != ui.CheckOn || st.CanSelect(last.ID) {
		t.Fatal("closing before redraw lost the last snapshot")
	}
	h.Frame()
	if pos, visible := h.Find(last.Label); !visible || pos.Y != before.Y || st.CurrentID() != last.ID {
		t.Fatalf("closed viewport has current %q and last row at %v (visible=%t)", st.CurrentID(), pos, visible)
	}
}

func TestTreeTableInputAcrossSnapshotBeforeRedraw(t *testing.T) {
	st := treeState(t)
	st.SetExpanded("platform", true)
	st.SetExpanded("api", true)
	var activated string
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
			Selectable: prop.True, OnActivate: func(id string) { activated = id },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(600, 500), testkit.WithReduceMotion(true))
	replace := func() {
		t.Helper()
		if err := st.ReplaceRows(sampleTreeRows()); err != nil {
			t.Fatal(err)
		}
	}
	clickTreeRow(t, h.Tester, "Production")
	replace()
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeySpace)
	if st.CurrentID() != "legacy" || st.CheckState("legacy") != ui.CheckOn || st.CheckState("prod") != ui.CheckOff {
		t.Fatalf("End and Space after replacement selected %q, checks %v", st.CurrentID(), st.PendingBranchIDs())
	}
	stage, ok := h.Find("Staging")
	if !ok {
		t.Fatal("Staging is outside the viewport")
	}
	replace()
	h.ClickAt(ui.Point{X: stage.X + 120, Y: stage.Y + stage.H/2})
	activated = ""
	h.Key(0, ui.KeyEnter)
	if st.CurrentID() != "stage" || activated != "stage" {
		t.Fatalf("row click and Enter after replacement: current %q, activated %q", st.CurrentID(), activated)
	}
	platformRow, ok := h.AccessByRole(ui.RoleRow, "Platform")
	if !ok {
		t.Fatal("Platform row missing")
	}
	replace()
	h.ClickAt(ui.Point{X: platformRow.Bounds.X + 18, Y: platformRow.Bounds.Y + platformRow.Bounds.H/2})
	h.Frame()
	if st.IsExpanded("platform") || h.HasText("Production") {
		t.Fatal("disclosure after replacement did not collapse the branch")
	}
}

func TestTreeTableDisabledDisclosureDuringSnapshot(t *testing.T) {
	for _, update := range []string{"replace", "reply"} {
		t.Run(update, func(t *testing.T) {
			rows := []treetable.Row{
				{ID: "locked", Label: "Locked branch", Disabled: true, Children: []treetable.Row{{ID: "child", Label: "Visible child"}}},
				{ID: "other", HasChildren: true},
			}
			st, err := treetable.NewState(rows)
			if err != nil {
				t.Fatal(err)
			}
			st.SetExpanded("locked", true)
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, func(id string, _ int) {
					ui.Text(func() string { return st.Label(id) })
				}, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(500, 300), testkit.WithReduceMotion(true))
			clickTreeRow(t, h.Tester, "other")
			h.Key(0, ui.KeyHome)
			if st.CurrentID() != "locked" || !h.HasText("Visible child") {
				t.Fatal("expected the expanded disabled branch to have the cursor")
			}
			req, ok := st.RequestChildren("other")
			if !ok {
				t.Fatal("could not load sibling")
			}
			if update == "replace" {
				err = st.ReplaceRows(rows)
			} else {
				err = st.ReceiveChildren(req, nil, nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			h.Key(0, ui.KeyLeft)
			if !st.IsExpanded("locked") || !h.HasText("Visible child") {
				t.Fatal("late native input collapsed a disabled branch")
			}
		})
	}
}

func TestDisabledExpansionFollowsHostUpdates(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{
		{ID: "locked", Disabled: true, Children: []treetable.Row{{ID: "child"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, func(id string, _ int) {
			ui.Text(id)
		}, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(320, 180), testkit.WithReduceMotion(true))
	for _, open := range []bool{true, false} {
		st.SetExpanded("locked", open)
		h.Frame()
		if st.IsExpanded("locked") != open || h.HasText("child") != open {
			t.Fatalf("host expansion %v was not reflected", open)
		}
	}
}

func TestDisabledTreeKeepsOpenBranchDuringRelease(t *testing.T) {
	st := treeState(t)
	st.SetExpanded("platform", true)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).
			Style(s.Size(s.Fill, s.Fill)).
			Disabled(disabled)
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	row, ok := h.AccessByRole(ui.RoleRow, "Platform")
	if !ok {
		t.Fatal("missing open branch")
	}
	pt := ui.Point{X: row.Bounds.X + 18, Y: row.Bounds.Y + row.Bounds.H/2}
	h.Press(pt, 0)
	if !st.IsExpanded("platform") {
		t.Fatal("press collapsed the branch before release")
	}
	disabled.Set(true)
	h.Release(pt)
	if !st.IsExpanded("platform") {
		t.Fatal("release on the disabled table collapsed a host-opened branch")
	}
}

func TestEmptyReplyRetiresDisabledDisclosure(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{{ID: "branch", Disabled: true, HasChildren: true}})
	if err != nil {
		t.Fatal(err)
	}
	st.SetExpanded("branch", true)
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(420, 240))
	req, ok := st.RequestChildren("branch")
	if !ok {
		t.Fatal("host request rejected")
	}
	if err := st.ReceiveChildren(req, nil, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if st.IsExpanded("branch") || st.HasChildren("branch") {
		t.Fatal("empty reply restored a retired disclosure")
	}
}

func TestLoadingNoticeRestsInInactiveWindow(t *testing.T) {
	st := treeState(t)
	st.SetExpanded("legacy", true)
	if _, ok := st.RequestChildren("legacy"); !ok {
		t.Fatal("expected a loading branch")
	}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(400, 260))

	for _, active := range []bool{true, false, true} {
		h.SetWindowActive(active)
		h.Frame()
		before := h.Stats().Painted
		h.Advance(250 * time.Millisecond)
		after := h.Stats().Painted
		if active && after <= before {
			t.Fatalf("active=true: loading notice spinner did not paint (before=%d after=%d)", before, after)
		}
		if !active && after > before+1 {
			t.Fatalf("active=false: loading notice caused %d extra paints", after-before)
		}
	}
}

func TestTreeTableTerminalSnapshotClearsDisclosure(t *testing.T) {
	for _, update := range []string{"replace", "reply"} {
		t.Run(update, func(t *testing.T) {
			st := treeState(t)
			st.SetExpanded("legacy", true)
			if update == "replace" {
				rows := sampleTreeRows()
				rows[1].Children = []treetable.Row{}
				if err := st.ReplaceRows(rows); err != nil {
					t.Fatal(err)
				}
			} else {
				req, ok := st.RequestChildren("legacy")
				if !ok {
					t.Fatal("could not load branch")
				}
				if err := st.ReceiveChildren(req, nil, nil); err != nil {
					t.Fatal(err)
				}
			}
			if st.IsExpanded("legacy") || st.HasChildren("legacy") {
				t.Errorf("complete empty result still has disclosure: expanded=%v branch=%v", st.IsExpanded("legacy"), st.HasChildren("legacy"))
			}
			if err := st.ReplaceRows(sampleTreeRows()); err != nil {
				t.Fatal(err)
			}
			if st.IsExpanded("legacy") {
				t.Error("new branch reopened from its obsolete disclosure state")
			}
		})
	}
}

func TestTreeTableResolvedNoticeReturnsCurrentToBranch(t *testing.T) {
	st := treeState(t)
	request, ok := st.RequestChildren("legacy")
	if !ok {
		t.Fatal("could not start a read")
	}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Legacy")
	h.Key(0, ui.KeyDown)
	if got := st.CurrentID(); got != "" {
		t.Fatalf("Down did not reach the load notice: %q", got)
	}
	if err := st.ReceiveChildren(request, []treetable.Row{{ID: "child", Label: "Child"}}, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if got := st.CurrentID(); got != "legacy" {
		t.Fatalf("resolved notice left current row at %q, want legacy", got)
	}
	h.Key(0, ui.KeyDown)
	if got := st.CurrentID(); got != "child" {
		t.Fatalf("Down after the reply moved to %q, want child", got)
	}
}

func TestTreeTableEmbeddedEnterDoesNotSubmitCurrentRow(t *testing.T) {
	st := treeState(t)
	st.SetExpanded("platform", true)
	st.SetExpanded("api", true)
	var activated []string
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, func(id string, _ int) {
			ui.Text(func() string { return st.Label(id) })
			if id == "stage" {
				ui.Button("Object action").OnClick(func() {})
			}
		}, treetable.Options{
			OnActivate: func(id string) { activated = append(activated, id) },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Production")
	activated = nil
	if err := h.Click("Object action"); err != nil {
		t.Fatal(err)
	}
	if !h.Focused("Object action") {
		t.Fatal("object action did not take focus")
	}
	h.Key(0, ui.KeyEnter)
	if len(activated) != 0 {
		t.Fatalf("Enter on embedded action activated the table row: %v", activated)
	}
}

func TestTreeTableRetryRequiresLoadHandler(t *testing.T) {
	st := treeState(t)
	req, ok := st.RequestChildren("legacy")
	if !ok {
		t.Fatal("could not start load")
	}
	if err := st.ReceiveChildren(req, nil, errors.New("Offline")); err != nil {
		t.Fatal(err)
	}
	st.SetExpanded("legacy", true)
	hasLoader := ui.NewSignal(false)
	var got treetable.Request
	var tableEl ui.Element
	h := testkit.New(t, func() {
		ui.DynamicOn(hasLoader.Get, func(on bool) {
			var onLoad func(treetable.Request)
			if on {
				onLoad = func(r treetable.Request) { got = r }
			}
			tableEl = treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
				OnLoad: onLoad,
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))

	_ = h.Click("重试读取")
	if tableEl.FocusWithin() && !tableEl.Focused() {
		t.Error("retry took focus without a load handler")
	}
	hasLoader.Set(true)
	h.Frame()
	if err := h.Click("重试读取"); err != nil || got.ID != "legacy" || got.Token == req.Token {
		t.Fatalf("enabled retry did not dispatch the original branch: request=%+v error=%v", got, err)
	}
}

func TestTreeTableResolvedNoticeSurvivesSameFrameReorder(t *testing.T) {
	st := treeState(t)
	req, _ := st.RequestChildren("legacy")
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
	clickTreeRow(t, h.Tester, "Legacy")
	h.Key(0, ui.KeyDown)
	rows := append([]treetable.Row{{ID: "new", Label: "New"}}, sampleTreeRows()...)
	rows[2].Children = []treetable.Row{}
	if err := st.ReplaceRows(rows); err != nil {
		t.Fatal(err)
	}
	if err := st.ReceiveChildren(req, nil, nil); !errors.Is(err, treetable.ErrStaleRequest) {
		t.Fatalf("replacement accepted the old notice request: %v", err)
	}
	h.Frame()
	if got := st.CurrentID(); got != "legacy" {
		t.Fatalf("notice resolved to %q when the original row took its old index", got)
	}
}

func TestTreeTableFocusedLoadButtonsAcceptEnter(t *testing.T) {
	for _, retry := range []bool{false, true} {
		name := "load"
		if retry {
			name = "retry"
		}
		t.Run(name, func(t *testing.T) {
			st := treeState(t)
			if retry {
				req, ok := st.RequestChildren("legacy")
				if !ok {
					t.Fatal("could not start load")
				}
				if err := st.ReceiveChildren(req, nil, errors.New("Offline")); err != nil {
					t.Fatal(err)
				}
			}
			st.SetExpanded("legacy", true)
			var loads []treetable.Request
			var tableEl ui.Element
			h := testkit.New(t, func() {
				tableEl = treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
					OnLoad: func(req treetable.Request) { loads = append(loads, req) },
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			if !tableEl.FocusWithin() || tableEl.Focused() {
				t.Fatal("Tab did not reach the load notice's button")
			}
			h.Key(0, ui.KeyEnter)
			if len(loads) != 1 || loads[0].ID != "legacy" {
				t.Fatalf("Enter did not dispatch the focused load action: %v", loads)
			}
		})
	}
}

func TestTreeTablePressReleaseInvalidatedByExpandOrDisableReenable(t *testing.T) {
	t.Run("expand_between_press_and_release", func(t *testing.T) {
		st := treeState(t)
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))

		disc := h.MustAccessByRole(ui.RoleDisclosure, "展开 Platform")
		pt := disc.Bounds.Center()
		h.Press(pt, 0)
		st.SetExpanded("platform", true)
		h.Release(pt)
		h.Frame()
		if !st.IsExpanded("platform") {
			t.Fatal("release flipped host expansion state set between press and release")
		}
	})

	t.Run("disable_and_reenable_between_press_and_release", func(t *testing.T) {
		st := treeState(t)
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{}).
				Disabled(disabled).
				Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))

		row := h.MustAccessByRole(ui.RoleRow, "Platform")
		pt := ui.Point{X: row.Bounds.X + 80, Y: row.Bounds.Y + row.Bounds.H/2}
		h.Press(pt, 0)
		disabled.Set(true)
		h.Frame()
		disabled.Set(false)
		h.Frame()
		h.Release(pt)
		h.Frame()
		if st.IsExpanded("platform") {
			t.Fatal("release activated row after table was disabled and re-enabled mid-press")
		}
	})
}

func TestTreeTableHiddenCursorReconciledAfterSnapshot(t *testing.T) {
	for _, retain := range []bool{false, true} {
		mode := "default"
		if retain {
			mode = "retain"
		}
		t.Run(mode+"/move_under_collapsed_replace", func(t *testing.T) {
			st, err := treetable.NewState([]treetable.Row{
				{ID: "a", Label: "Branch A", Children: []treetable.Row{{ID: "x", Label: "Target X"}}},
				{ID: "b", Label: "Branch B", Children: []treetable.Row{{ID: "b1", Label: "B1"}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)
			st.SetExpanded("a", true)

			var activated []string
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
					Selectable:  prop.True,
					RetainCells: retain,
					ExpandMode:  treetable.ExpandOnChevronOrDoubleClick,
					OnActivate:  func(id string) { activated = append(activated, id) },
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))

			clickTreeRow(t, h.Tester, "Target X")
			if st.CurrentID() != "x" {
				t.Fatalf("expected cursor on x, got %q", st.CurrentID())
			}

			// Move X under collapsed Branch B.
			if err := st.ReplaceRows([]treetable.Row{
				{ID: "a", Label: "Branch A"},
				{ID: "b", Label: "Branch B", Children: []treetable.Row{{ID: "b1", Label: "B1"}, {ID: "x", Label: "Target X"}}},
			}); err != nil {
				t.Fatal(err)
			}
			h.Frame()

			if got := st.CurrentID(); got != "b" {
				t.Fatalf("CurrentID after moving x under collapsed b = %q, want %q", got, "b")
			}
			if h.HasText("Target X") {
				t.Fatal("moved child should not be visible under collapsed branch")
			}
			// Pressing Space must not target hidden X directly; pressing Enter toggles visible ancestor B, never activating X.
			h.Key(0, ui.KeyEnter)
			if len(activated) != 0 {
				t.Fatalf("Enter activated hidden row: %v", activated)
			}
			if !st.IsExpanded("b") {
				t.Fatal("Enter on reconciled visible ancestor b did not expand b")
			}
			// Collapse b again, ensure cursor moves back to b and Space does not check hidden x alone.
			st.SetExpanded("b", false)
			h.Frame()
			if st.CurrentID() != "b" {
				t.Fatalf("after collapsing b, CurrentID = %q, want b", st.CurrentID())
			}
			// Delete and rename ID clear cursor cleanly.
			if err := st.ReplaceRows([]treetable.Row{{ID: "b-renamed", Label: "Branch B"}}); err != nil {
				t.Fatal(err)
			}
			h.Frame()
			if st.CurrentID() != "" {
				t.Fatalf("renamed current ID left cursor %q", st.CurrentID())
			}
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeySpace)
			if len(activated) != 0 || st.CheckedLeafCount() != 0 {
				t.Fatalf("cleared cursor still acted: activated=%v checked=%d", activated, st.CheckedLeafCount())
			}
		})

		t.Run(mode+"/move_under_collapsed_receive_children", func(t *testing.T) {
			st, err := treetable.NewState([]treetable.Row{
				{
					ID:    "root",
					Label: "Root",
					Children: []treetable.Row{
						{ID: "open-sub", Label: "Open Sub", Children: []treetable.Row{{ID: "x", Label: "Target X"}}},
						{ID: "closed-sub", Label: "Closed Sub", Children: []treetable.Row{{ID: "c1", Label: "C1"}}},
					},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)
			st.SetExpanded("root", true)
			st.SetExpanded("open-sub", true)

			var activated []string
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
					Selectable:  prop.True,
					RetainCells: retain,
					ExpandMode:  treetable.ExpandOnChevronOrDoubleClick,
					OnActivate:  func(id string) { activated = append(activated, id) },
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))

			clickTreeRow(t, h.Tester, "Target X")
			if st.CurrentID() != "x" {
				t.Fatalf("expected cursor on x, got %q", st.CurrentID())
			}
			req, ok := st.RequestChildren("root")
			if !ok {
				t.Fatal("RequestChildren(root) failed")
			}
			if err := st.ReceiveChildren(req, []treetable.Row{
				{ID: "open-sub", Label: "Open Sub"},
				{ID: "closed-sub", Label: "Closed Sub", Children: []treetable.Row{{ID: "c1", Label: "C1"}, {ID: "x", Label: "Target X"}}},
			}, nil); err != nil {
				t.Fatal(err)
			}
			h.Frame()
			if got := st.CurrentID(); got != "closed-sub" {
				t.Fatalf("CurrentID after ReceiveChildren move = %q, want closed-sub", got)
			}
			h.Key(0, ui.KeyEnter)
			if len(activated) != 0 {
				t.Fatalf("Enter activated hidden row after ReceiveChildren: %v", activated)
			}
		})

		t.Run(mode+"/notice_moved_under_collapsed", func(t *testing.T) {
			st, err := treetable.NewState([]treetable.Row{
				{ID: "lazy", Label: "Lazy", HasChildren: true},
				{ID: "box", Label: "Box", Children: []treetable.Row{{ID: "b1", Label: "B1"}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)
			st.SetExpanded("lazy", true)

			var loads []string
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
					RetainCells: retain,
					ExpandMode:  treetable.ExpandOnChevronOrDoubleClick,
					OnLoad:      func(req treetable.Request) { loads = append(loads, req.ID) },
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))

			clickTreeRow(t, h.Tester, "Lazy")
			h.Key(0, ui.KeyDown)
			if st.CurrentID() != "" {
				t.Fatalf("expected cursor on notice row, got CurrentID=%q", st.CurrentID())
			}

			// Move lazy (still expanded in open set, still unloaded) under collapsed box.
			if err := st.ReplaceRows([]treetable.Row{
				{ID: "box", Label: "Box", Children: []treetable.Row{{ID: "lazy", Label: "Lazy", HasChildren: true}}},
			}); err != nil {
				t.Fatal(err)
			}
			h.Frame()

			if got := st.CurrentID(); got != "box" {
				t.Fatalf("hidden notice cursor = %q, want visible ancestor box", got)
			}
			h.Key(0, ui.KeyEnter)
			if len(loads) != 0 {
				t.Fatalf("Enter on reconciled hidden notice dispatched load for hidden branch: %v", loads)
			}
		})
	}
}

func TestCloseSkipsCellRebuild(t *testing.T) {
	st := treeState(t)
	builds := 0
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, func(id string, _ int) { builds++; ui.Text(id) }, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
	if err := st.ReplaceRows(sampleTreeRows()); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	before := builds
	st.Close()
	h.Frame()
	if builds != before || before == 0 {
		t.Fatalf("cell builds %d -> %d", before, builds)
	}
}
