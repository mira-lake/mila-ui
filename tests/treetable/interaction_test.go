package treetable_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func deepChainRows(depth int) []treetable.TreeTableRow {
	leaf := treetable.TreeTableRow{
		ID:    fmt.Sprintf("n-%02d", depth),
		Label: fmt.Sprintf("Node %02d", depth),
	}
	cur := leaf
	for d := depth - 1; d >= 0; d-- {
		cur = treetable.TreeTableRow{
			ID:       fmt.Sprintf("n-%02d", d),
			Label:    fmt.Sprintf("Node %02d", d),
			Children: []treetable.TreeTableRow{cur},
		}
	}
	return []treetable.TreeTableRow{cur}
}

func TestTreeTableDeepIndentPreservesDisclosureAndCheckbox(t *testing.T) {
	st, err := treetable.NewTreeTableState(deepChainRows(12))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.ExpandLoaded()

	layoutSig := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", Width: 160, MinWidth: 120},
			{ID: "meta", Title: "Meta", Width: 120},
		}, nil, treetable.Options{
			Label:      prop.Str("DeepTree"),
			Selectable: prop.True,
			ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
			Layout:     layoutSig,
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(360, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	nameHdr := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
	colRight := nameHdr.Bounds.X + nameHdr.Bounds.W

	for _, d := range []int{1, 6, 8, 11} {
		label := fmt.Sprintf("Node %02d", d)
		disc := h.MustAccessByRole(ui.RoleDisclosure, "Collapse "+label)
		if disc.Bounds.W < 12 || disc.Bounds.H < 12 {
			t.Fatalf("depth %d disclosure squeezed: %+v", d, disc.Bounds)
		}
		if disc.Bounds.X+disc.Bounds.W > colRight+0.5 {
			t.Fatalf("depth %d disclosure escaped column 0: disc=%+v colRight=%.1f", d, disc.Bounds, colRight)
		}
		cb := h.MustAccessByRole(ui.RoleCheckBox, "Select "+label)
		if cb.Bounds.W < 16 || cb.Bounds.H < 16 {
			t.Fatalf("depth %d checkbox squeezed: %+v", d, cb.Bounds)
		}
		if cb.Bounds.X+cb.Bounds.W > colRight+0.5 {
			t.Fatalf("depth %d checkbox escaped column 0: cb=%+v colRight=%.1f", d, cb.Bounds, colRight)
		}
	}
	// Leaf at depth 12 also keeps a full-sized clickable checkbox.
	cb12 := h.MustAccessByRole(ui.RoleCheckBox, "Select Node 12")
	if cb12.Bounds.W < 16 || cb12.Bounds.H < 16 {
		t.Fatalf("depth 12 leaf checkbox squeezed: %+v", cb12.Bounds)
	}
	h.ClickAt(cb12.Bounds.Center())
	h.Frame()
	if st.CheckState("n-12") != ui.CheckOn {
		t.Fatal("clicking depth 12 checkbox did not check leaf")
	}

	// Clicking depth 8 disclosure chevron collapses the branch directly.
	disc8 := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 08")
	narrowDisc8X := disc8.Bounds.X
	h.ClickAt(disc8.Bounds.Center())
	h.Frame()
	if st.IsExpanded("n-08") {
		t.Fatal("clicking depth 8 disclosure chevron did not collapse branch")
	}
	st.SetExpanded("n-08", true)
	h.Frame()

	// Widening column 0 recomputes available indent and shifts deep nodes right.
	layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 320}})
	h.Frame()
	h.Frame()
	wideDisc8 := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 08")
	if wideDisc8.Bounds.X <= narrowDisc8X+20 {
		t.Fatalf("widening column 0 did not expand deep indent: narrowX=%.1f wideX=%.1f", narrowDisc8X, wideDisc8.Bounds.X)
	}

	// Deep notice rows also keep their Retry action inside column 0 when clamped.
	layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 160}})
	h.Frame()
	h.Frame()
	st.SetExpanded("n-11", true)
	if req, ok := st.RequestChildren("n-11"); ok {
		_ = st.ReceiveChildren(req, nil, errors.New("offline"))
	}
	h.Frame()
	nameHdr = h.MustAccessByRole(ui.RoleColumnHeader, "Name")
	colRight = nameHdr.Bounds.X + nameHdr.Bounds.W
	retryBtn := h.MustAccessByRole(ui.RoleButton, "Retry loading")
	if retryBtn.Bounds.W < 60 || retryBtn.Bounds.X+retryBtn.Bounds.W > colRight+0.5 {
		t.Fatalf("deep notice Retry button clipped or escaped column 0: btn=%+v colRight=%.1f", retryBtn.Bounds, colRight)
	}
}

func TestTreeTableDisabledExpandedBranchLeftNavigatesToParent(t *testing.T) {
	for _, tc := range []struct {
		name        string
		dir         ui.Direction
		collapseKey ui.Key
	}{
		{name: "ltr", dir: ui.LeftToRight, collapseKey: ui.KeyLeft},
		{name: "rtl", dir: ui.RightToLeft, collapseKey: ui.KeyRight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
				{
					ID:    "parent",
					Label: "Parent",
					Children: []treetable.TreeTableRow{
						{
							ID:       "locked",
							Label:    "Locked Branch",
							Disabled: true,
							Children: []treetable.TreeTableRow{{ID: "leaf", Label: "Leaf"}},
						},
					},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)
			st.ExpandLoaded()

			h := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill)).Direction(tc.dir).Children(func() {
					treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil, treetable.Options{
						Label:      prop.Str("Tree"),
						ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
					}).Style(s.Size(s.Fill, s.Fill))
				})
			}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))

			clickTreeRow(t, h.Tester, "Parent")
			h.Key(0, ui.KeyDown)
			if st.CurrentID() != "locked" {
				t.Fatalf("expected cursor on locked, got %q", st.CurrentID())
			}
			h.Key(0, tc.collapseKey)
			if !st.IsExpanded("locked") {
				t.Fatal("collapse key collapsed a disabled branch")
			}
			if st.CurrentID() != "parent" {
				t.Fatalf("collapse key on disabled expanded branch left cursor on %q, want parent", st.CurrentID())
			}
		})
	}
}

func TestTreeTableDefaultRowClickCoversPaddingAndTrailingSpace(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  ui.Direction
	}{
		{name: "ltr", dir: ui.LeftToRight},
		{name: "rtl", dir: ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
				{
					ID:       "branch",
					Label:    "Branch",
					Children: []treetable.TreeTableRow{{ID: "child", Label: "Child"}},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)

			var btnClicks int
			h := testkit.New(t, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill)).Direction(tc.dir).Children(func() {
					treetable.TreeTable(st, []ui.TableColumn{
						{ID: "name", Title: "Name", Width: 240},
						{ID: "meta", Title: "Meta", Width: 150},
					}, func(id string, col int) {
						if col == 0 {
							ui.Text(id)
						} else {
							ui.Button("Act-" + id).OnClick(func() { btnClicks++ })
						}
					}, treetable.Options{
						Label:      prop.Str("Tree"),
						ExpandMode: treetable.ExpandOnRowClick,
					}).Style(s.Size(s.Fill, s.Fill))
				})
			}, testkit.WithSize(600, 260), testkit.WithReduceMotion(true))
			h.Frame()

			col0 := h.MustAccessByRole(ui.RoleColumnHeader, "Name").Bounds
			col1 := h.MustAccessByRole(ui.RoleColumnHeader, "Meta").Bounds
			row := h.MustAccessByRole(ui.RoleRow, "Branch").Bounds
			midY := row.Y + row.H/2

			var trailingX float32
			if tc.dir == ui.RightToLeft {
				trailingX = col1.X - 40
			} else {
				trailingX = col1.X + col1.W + 40
			}

			zones := []struct {
				name string
				x    float32
			}{
				{"col0-start-pad", col0.X + 3},
				{"col0-end-pad", col0.X + col0.W - 3},
				{"col1-start-pad", col1.X + 3},
				{"col1-end-pad", col1.X + col1.W - 3},
				{"trailing-row-space", trailingX},
			}
			want := false
			for _, z := range zones {
				want = !want
				h.ClickAt(ui.Point{X: z.x, Y: midY})
				h.Frame()
				if st.IsExpanded("branch") != want {
					t.Fatalf("%s click at x=%.1f: expanded=%v, want %v (col0=%+v col1=%+v row=%+v)",
						z.name, z.x, st.IsExpanded("branch"), want, col0, col1, row)
				}
			}

			// Embedded button click still runs without toggling the branch.
			beforeExp := st.IsExpanded("branch")
			h.MustClick("Act-branch")
			if btnClicks != 1 || st.IsExpanded("branch") != beforeExp {
				t.Fatalf("embedded button interfered with branch: clicks=%d expanded=%v want=%v",
					btnClicks, st.IsExpanded("branch"), beforeExp)
			}

			// Dragging a header divider into the row and releasing must resize, never toggle branch.
			if tc.dir == ui.LeftToRight {
				gripX := col0.X + col0.W - 2
				gripY := col0.Y + col0.H/2
				h.Press(ui.Point{X: gripX, Y: gripY}, 0)
				h.MoveTo(ui.Point{X: gripX + 40, Y: midY})
				h.Release(ui.Point{X: gripX + 40, Y: midY})
				h.Frame()
				if st.IsExpanded("branch") != beforeExp {
					t.Fatal("dragging header divider into row toggled branch")
				}
			}
		})
	}

	t.Run("chevron_or_double_click_trailing_only_selects", func(t *testing.T) {
		st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
			{ID: "branch", Label: "Branch", Children: []treetable.TreeTableRow{{ID: "child", Label: "Child"}}},
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(st.Close)
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 240},
				{ID: "meta", Title: "Meta", Width: 150},
			}, nil, treetable.Options{
				Label:      prop.Str("Tree"),
				ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(600, 260), testkit.WithReduceMotion(true))
		h.Frame()

		col1 := h.MustAccessByRole(ui.RoleColumnHeader, "Meta").Bounds
		row := h.MustAccessByRole(ui.RoleRow, "Branch").Bounds
		pt := ui.Point{X: col1.X + col1.W + 40, Y: row.Y + row.H/2}
		h.ClickAt(pt)
		h.Frame()
		if st.IsExpanded("branch") || st.CurrentID() != "branch" {
			t.Fatalf("ExpandOnChevronOrDoubleClick trailing single click: expanded=%v current=%q",
				st.IsExpanded("branch"), st.CurrentID())
		}
	})
}

func TestTreeTableRefreshUpdatesSiblingPositionWithoutRetainCells(t *testing.T) {
	st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{
			ID:    "parent",
			Label: "Parent",
			Children: []treetable.TreeTableRow{
				{ID: "c1", Label: "Child 1"},
				{ID: "c2", Label: "Child 2"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.SetExpanded("parent", true)

	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
			Label:       prop.Str("Tree"),
			RetainCells: false,
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(460, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	mustRowAccessPlace(t, h, "Child 1", 2, 1, 2)
	mustRowAccessPlace(t, h, "Child 2", 2, 2, 2)

	req, ok := st.RequestChildren("parent")
	if !ok {
		t.Fatal("RequestChildren(parent) failed")
	}
	h.Frame()
	mustRowAccessPlace(t, h, "Child 1", 2, 1, 3)
	mustRowAccessPlace(t, h, "Child 2", 2, 2, 3)
	mustRowAccessPlace(t, h, "Parent · Loading children…", 2, 3, 3)

	if err := st.ReceiveChildren(req, []treetable.TreeTableRow{
		{ID: "c1", Label: "Child 1"},
		{ID: "c2", Label: "Child 2"},
	}, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	mustRowAccessPlace(t, h, "Child 1", 2, 1, 2)
	mustRowAccessPlace(t, h, "Child 2", 2, 2, 2)
}

func TestTreeTableRemountAppliesUpdatedCompare(t *testing.T) {
	st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{ID: "a", Label: "Alpha"},
		{ID: "z", Label: "Zulu"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.SetSort(ui.SortOrder{Column: "name"})

	reverse := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.DynamicOn(reverse.Get, func(rev bool) {
			cmpFn := func(_, a, b string) int {
				n := strings.Compare(a, b)
				if rev {
					return -n
				}
				return n
			}
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}, nil, treetable.Options{
				Label:   prop.Str("Tree"),
				Compare: cmpFn,
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))

	aBefore := h.MustFind("Alpha")
	zBefore := h.MustFind("Zulu")
	if aBefore.Y >= zBefore.Y {
		t.Fatalf("initial ascending order wrong: alpha=%+v zulu=%+v", aBefore, zBefore)
	}

	reverse.Set(true)
	h.Frame()
	aAfter := h.MustFind("Alpha")
	zAfter := h.MustFind("Zulu")
	if zAfter.Y >= aAfter.Y {
		t.Fatalf("remounted Compare was ignored: alpha=%+v zulu=%+v", aAfter, zAfter)
	}
}

func TestTreeTableDoubleClickSequenceAcrossExpandModes(t *testing.T) {
	for _, tc := range []struct {
		name               string
		mode               treetable.RowExpandMode
		wantSingleBranch   bool
		wantSingleLeafCall int
	}{
		// ExpandOnRowClick activates on click 1 and ignores follow-up clicks (clicks >= 2)
		// within the same double/triple click gesture.
		{name: "row_click", mode: treetable.ExpandOnRowClick, wantSingleBranch: true, wantSingleLeafCall: 1},
		// ExpandOnChevronOrDoubleClick only selects on click 1 and activates once on click 2.
		{name: "chevron_or_double_click", mode: treetable.ExpandOnChevronOrDoubleClick, wantSingleBranch: false, wantSingleLeafCall: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
				{ID: "branch", Label: "Branch", Children: []treetable.TreeTableRow{{ID: "c1", Label: "C1"}}},
				{ID: "leaf", Label: "Leaf"},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)

			var calls int
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 220}}, nil, treetable.Options{
					ExpandMode: tc.mode,
					OnActivate: func(id string) {
						if id == "leaf" {
							calls++
						}
					},
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))

			// Cell body: click 1 then click 2 (and click 3) must expand branch once without toggling back.
			branchPt := h.MustFind("Branch").Center()
			h.ClickCount(branchPt, 1)
			h.Frame()
			if st.IsExpanded("branch") != tc.wantSingleBranch {
				t.Fatalf("branch expanded after click 1 = %v, want %v", st.IsExpanded("branch"), tc.wantSingleBranch)
			}
			h.ClickCount(branchPt, 2)
			h.Frame()
			if !st.IsExpanded("branch") {
				t.Fatal("branch collapsed or stayed closed after double-click 1->2 sequence")
			}

			// Trailing bare-row space: double-click 1->2 collapses branch once without toggling back.
			branchTrail := ui.Point{X: 340, Y: branchPt.Y}
			h.ClickCount(branchTrail, 1)
			h.ClickCount(branchTrail, 2)
			h.Frame()
			if st.IsExpanded("branch") {
				t.Fatal("trailing bare-row double-click 1->2 did not settle collapsed")
			}

			// Leaf cell body: click 1 -> click 2 fires OnActivate exactly once in both modes.
			leafPt := h.MustFind("Leaf").Center()
			h.ClickCount(leafPt, 1)
			h.Frame()
			if calls != tc.wantSingleLeafCall {
				t.Fatalf("leaf OnActivate after click 1 = %d, want %d", calls, tc.wantSingleLeafCall)
			}
			h.ClickCount(leafPt, 2)
			h.Frame()
			if calls != 1 {
				t.Fatalf("leaf OnActivate count after 1->2 sequence = %d, want 1", calls)
			}

			// Leaf trailing bare-row space: click 1 -> click 2 fires OnActivate exactly once more.
			calls = 0
			leafTrail := ui.Point{X: 340, Y: leafPt.Y}
			h.ClickCount(leafTrail, 1)
			h.ClickCount(leafTrail, 2)
			h.Frame()
			if calls != 1 {
				t.Fatalf("trailing bare-row leaf OnActivate after 1->2 sequence = %d, want 1", calls)
			}

			// Separate single clicks in ExpandOnRowClick still toggle open then closed.
			if tc.mode == treetable.ExpandOnRowClick {
				h.ClickCount(branchPt, 1)
				h.Frame()
				if !st.IsExpanded("branch") {
					t.Fatal("separate single click did not expand branch")
				}
				h.ClickCount(branchPt, 1)
				h.Frame()
				if st.IsExpanded("branch") {
					t.Fatal("second separate single click did not collapse branch")
				}
			}
		})
	}
}

func TestTreeTableCheckedUnloadedBranchResolutionPaths(t *testing.T) {
	for _, path := range []string{"receive_children", "replace_rows"} {
		t.Run(path, func(t *testing.T) {
			st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
				{ID: "group", Label: "Group", HasChildren: true},
				{ID: "untouched", Label: "Untouched"},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			st.SetChecked("group", true)

			incoming := []treetable.TreeTableRow{
				{ID: "x", Label: "X"},
				{ID: "sub", Label: "Sub", Children: []treetable.TreeTableRow{
					{ID: "deep", Label: "Deep"},
					{ID: "pending-sub", Label: "PendingSub", HasChildren: true},
				}},
				{ID: "blocked", Label: "Blocked", Disabled: true},
			}
			if path == "receive_children" {
				req, ok := st.RequestChildren("group")
				if !ok {
					t.Fatal("RequestChildren(group) failed")
				}
				if err := st.ReceiveChildren(req, incoming, nil); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := st.ReplaceRows([]treetable.TreeTableRow{
					{ID: "group", Label: "Group", Children: incoming},
					{ID: "untouched", Label: "Untouched"},
				}); err != nil {
					t.Fatal(err)
				}
			}

			if st.CheckState("x") != ui.CheckOn ||
				st.CheckState("deep") != ui.CheckOn ||
				st.CheckState("pending-sub") != ui.CheckOn ||
				st.CheckState("sub") != ui.CheckOn ||
				st.CheckState("group") != ui.CheckOn {
				t.Fatalf("%s check inheritance mismatch: x=%v deep=%v pending=%v sub=%v group=%v",
					path, st.CheckState("x"), st.CheckState("deep"), st.CheckState("pending-sub"), st.CheckState("sub"), st.CheckState("group"))
			}
			if st.CheckState("blocked") != ui.CheckOff {
				t.Fatalf("%s disabled child should remain unchecked, got %v", path, st.CheckState("blocked"))
			}
			if st.CheckState("untouched") != ui.CheckOff {
				t.Fatalf("%s sibling outside checked group should stay unchecked, got %v", path, st.CheckState("untouched"))
			}
		})
	}

	t.Run("replace_rows_preserves_existing_unchecked_row_moved_under_checked_branch", func(t *testing.T) {
		st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
			{ID: "group", Label: "Group", HasChildren: true},
			{ID: "moved", Label: "Moved"},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		st.SetChecked("group", true)
		if err := st.ReplaceRows([]treetable.TreeTableRow{
			{ID: "group", Label: "Group", Children: []treetable.TreeTableRow{
				{ID: "new-child", Label: "New"},
				{ID: "moved", Label: "Moved"},
			}},
		}); err != nil {
			t.Fatal(err)
		}
		if st.CheckState("new-child") != ui.CheckOn {
			t.Fatalf("new child did not inherit check: %v", st.CheckState("new-child"))
		}
		if st.CheckState("moved") != ui.CheckOff {
			t.Fatalf("surviving unchecked row was flipped to %v", st.CheckState("moved"))
		}
		if st.CheckState("group") != ui.CheckMixed {
			t.Fatalf("group state = %v, want CheckMixed", st.CheckState("group"))
		}
	})
}

func TestTreeTableNarrowingWideColumnClampsPreviouslyUnclampedRows(t *testing.T) {
	for _, retain := range []bool{false, true} {
		name := "default"
		if retain {
			name = "retain"
		}
		t.Run(name, func(t *testing.T) {
			st, err := treetable.NewTreeTableState(deepChainRows(8))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)
			st.ExpandLoaded()

			layoutSig := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{
					{ID: "name", Title: "Name", Width: 360, MinWidth: 120},
					{ID: "meta", Title: "Meta", Width: 100},
				}, nil, treetable.Options{
					Label:       prop.Str("DeepTree"),
					Selectable:  prop.True,
					RetainCells: retain,
					ExpandMode:  treetable.ExpandOnChevronOrDoubleClick,
					Layout:      layoutSig,
				}).Style(s.Size(s.Fill, s.Fill))
			}, testkit.WithSize(500, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			wideDisc := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 07")

			// Narrow column 0 from 360 DIP (unclamped) to 160 DIP (clamped).
			layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 160}})
			h.Frame()
			h.Frame()

			nameHdr := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
			colRight := nameHdr.Bounds.X + nameHdr.Bounds.W
			narrowDisc := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 07")
			narrowCB := h.MustAccessByRole(ui.RoleCheckBox, "Select Node 07")
			if narrowDisc.Bounds.X >= wideDisc.Bounds.X-40 {
				t.Fatalf("narrowing wide column did not clamp depth 7: wideX=%.1f narrowX=%.1f", wideDisc.Bounds.X, narrowDisc.Bounds.X)
			}
			if narrowCB.Bounds.W < 16 || narrowCB.Bounds.X+narrowCB.Bounds.W > colRight+0.5 {
				t.Fatalf("narrowed depth 7 checkbox escaped column 0: cb=%+v colRight=%.1f", narrowCB.Bounds, colRight)
			}
		})
	}
}
