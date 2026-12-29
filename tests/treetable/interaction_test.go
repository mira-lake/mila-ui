package treetable_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func deepChainRows(depth int) []treetable.Row {
	leaf := treetable.Row{
		ID:    fmt.Sprintf("n-%02d", depth),
		Label: fmt.Sprintf("Node %02d", depth),
	}
	cur := leaf
	for d := depth - 1; d >= 0; d-- {
		cur = treetable.Row{
			ID:       fmt.Sprintf("n-%02d", d),
			Label:    fmt.Sprintf("Node %02d", d),
			Children: []treetable.Row{cur},
		}
	}
	return []treetable.Row{cur}
}

func TestTreeTableDeepIndentPreservesDisclosureAndCheckbox(t *testing.T) {
	st, err := treetable.NewState(deepChainRows(12))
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
			st, err := treetable.NewState([]treetable.Row{
				{
					ID:    "parent",
					Label: "Parent",
					Children: []treetable.Row{
						{
							ID:       "locked",
							Label:    "Locked Branch",
							Disabled: true,
							Children: []treetable.Row{{ID: "leaf", Label: "Leaf"}},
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
			st, err := treetable.NewState([]treetable.Row{
				{
					ID:       "branch",
					Label:    "Branch",
					Children: []treetable.Row{{ID: "child", Label: "Child"}},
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
		st, err := treetable.NewState([]treetable.Row{
			{ID: "branch", Label: "Branch", Children: []treetable.Row{{ID: "child", Label: "Child"}}},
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
	st, err := treetable.NewState([]treetable.Row{
		{
			ID:    "parent",
			Label: "Parent",
			Children: []treetable.Row{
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

	if err := st.ReceiveChildren(req, []treetable.Row{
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
	st, err := treetable.NewState([]treetable.Row{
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
			st, err := treetable.NewState([]treetable.Row{
				{ID: "branch", Label: "Branch", Children: []treetable.Row{{ID: "c1", Label: "C1"}}},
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
			st, err := treetable.NewState([]treetable.Row{
				{ID: "group", Label: "Group", HasChildren: true},
				{ID: "untouched", Label: "Untouched"},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			st.SetChecked("group", true)

			incoming := []treetable.Row{
				{ID: "x", Label: "X"},
				{ID: "sub", Label: "Sub", Children: []treetable.Row{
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
				if err := st.ReplaceRows([]treetable.Row{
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
		st, err := treetable.NewState([]treetable.Row{
			{ID: "group", Label: "Group", HasChildren: true},
			{ID: "moved", Label: "Moved"},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		st.SetChecked("group", true)
		if err := st.ReplaceRows([]treetable.Row{
			{ID: "group", Label: "Group", Children: []treetable.Row{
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
			st, err := treetable.NewState(deepChainRows(8))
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

func TestTreeTableMixedToggleAndSubtreeMigrationDoesNotPanic(t *testing.T) {
	rows := []treetable.Row{
		{ID: "r1", Label: "R1"},
		{ID: "r2", Label: "R2"},
		{ID: "r3", Label: "R3"},
		{ID: "r4", Label: "R4"},
		{ID: "r5", Label: "R5"},
		{ID: "r6", Label: "R6"},
		{
			ID: "P", Label: "Parent",
			Children: []treetable.Row{
				{ID: "Y", Label: "Branch Y", Children: []treetable.Row{
					{ID: "a", Label: "A"},
					{ID: "b", Label: "B"},
					{ID: "c", Label: "C"},
				}},
				{ID: "X", Label: "Branch X", Children: []treetable.Row{
					{ID: "u", Label: "U"},
				}},
			},
		},
	}
	st, err := treetable.NewState(rows)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.SetExpanded("P", true)
	st.SetExpanded("Y", true)

	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(mounted.Get, func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil, treetable.Options{
				Label: prop.Str("MigrationTree"),
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 600), testkit.WithReduceMotion(true))
	h.Frame()

	req, ok := st.RequestChildren("P")
	if !ok {
		t.Fatal("RequestChildren(P) failed")
	}
	h.Frame()

	mounted.Set(false)
	h.Frame()

	st.SetExpanded("X", true)
	st.SetExpanded("Y", false)
	if err := st.ReceiveChildren(req, []treetable.Row{
		{ID: "Z", Label: "Branch Z"},
		{ID: "X", Label: "Branch X", Children: []treetable.Row{
			{ID: "Y", Label: "Branch Y", Children: []treetable.Row{
				{ID: "a", Label: "A"},
				{ID: "b", Label: "B"},
				{ID: "c", Label: "C"},
			}},
		}},
	}, nil); err != nil {
		t.Fatal(err)
	}

	mounted.Set(true)
	h.Frame()

	for _, label := range []string{"Parent", "Branch Z", "Branch X", "Branch Y"} {
		if !h.HasText(label) {
			t.Fatalf("expected migrated row %q visible; texts=%v", label, h.Texts())
		}
	}
	if h.HasText("A") || h.HasText("U") {
		t.Fatalf("unexpected collapsed/removed descendant visible; texts=%v", h.Texts())
	}
}

func TestTreeTableReentrantCompareSameIDDisableBlocksOldButton(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	var clicks int
	replaced := false
	labels := map[string]string{"a": "Alpha", "b": "Beta"}
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", Width: 180, Sortable: true},
			{ID: "act", Title: "Action", Width: 120},
		}, func(id string, col int) {
			if col == 0 {
				ui.Text(labels[id])
				return
			}
			if id == "a" {
				label := "Run " + labels[id]
				ui.Button(label).OnClick(func() { clicks++ })
			}
		}, treetable.Options{
			Label: prop.Str("ReentrantSameID"),
			Compare: func(_, a, b string) int {
				if !replaced {
					replaced = true
					labels["a"] = "Alpha Locked"
					_ = st.ReplaceRows([]treetable.Row{
						{ID: "a", Label: "Alpha Locked", Disabled: true},
						{ID: "b", Label: "Beta"},
					})
				}
				return strings.Compare(a, b)
			},
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
	h.Frame()

	st.SetSort(ui.SortOrder{Column: "name"})
	h.Frame()

	if !h.HasText("Alpha Locked") {
		t.Fatalf("reentrant same-ID snapshot did not remount updated label; texts=%v", h.Texts())
	}
	btn := h.MustAccessByRole(ui.RoleButton, "Run Alpha Locked")
	if !btn.Disabled {
		t.Fatalf("button inside reentrantly disabled row is still enabled: %+v", btn)
	}
	h.ClickAt(btn.Bounds.Center())
	h.Frame()
	if clicks != 0 {
		t.Fatalf("disabled row button callback fired %d times", clicks)
	}
}

func TestTreeTableSnapshotAndIndentVersionPrefixesNeverCollide(t *testing.T) {
	buildRows := func(disableRoot bool, leafLabel string) []treetable.Row {
		rows := deepChainRows(8)
		rows[0].Disabled = disableRoot
		cur := &rows[0]
		for len(cur.Children) > 0 {
			cur = &cur.Children[0]
		}
		cur.Label = leafLabel
		return rows
	}

	st, err := treetable.NewState(buildRows(false, "Leaf v0"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.ExpandLoaded()

	// NewState already runs snapshot 1, so 647 more replacements bring
	// snapshotSeq to 648 ("i0" in base 36); the next snapshot is 649 ("i1"),
	// which would collide with an unseparated "vi" + "1" indent stamp.
	for range 647 {
		if err := st.ReplaceRows(buildRows(false, "Leaf v648")); err != nil {
			t.Fatal(err)
		}
	}

	var leafBuilds, leafClicks int
	leafText := "Leaf v648"
	layoutSig := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", Width: 360, MinWidth: 120},
			{ID: "act", Title: "Action", Width: 120},
		}, func(id string, col int) {
			if col == 0 {
				ui.Text(id).Style(s.SingleLine(true), s.Ellipsis("…"))
				return
			}
			if id == "n-08" {
				leafBuilds++
				ui.Button(leafText).OnClick(func() { leafClicks++ })
			}
		}, treetable.Options{
			Label:      prop.Str("PrefixNamespace"),
			Selectable: prop.True,
			ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
			Layout:     layoutSig,
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
	h.Frame()

	// Narrow column 0 to trigger the first indent restamp (seq 1).
	layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 160}})
	h.Frame()
	h.Frame()
	buildsAfterNarrow := leafBuilds

	// Snapshot 649 disables the ancestor and updates the leaf label.
	leafText = "Leaf Locked"
	if err := st.ReplaceRows(buildRows(true, leafText)); err != nil {
		t.Fatal(err)
	}
	h.Frame()

	if leafBuilds <= buildsAfterNarrow {
		t.Fatalf("snapshot 649 collided with indent stamp and skipped remount: builds=%d afterNarrow=%d", leafBuilds, buildsAfterNarrow)
	}
	btn := h.MustAccessByRole(ui.RoleButton, "Leaf Locked")
	if !btn.Disabled {
		t.Fatalf("leaf button should be disabled after snapshot 649: %+v", btn)
	}
	h.ClickAt(btn.Bounds.Center())
	h.Frame()
	if leafClicks != 0 {
		t.Fatalf("disabled leaf button fired %d times", leafClicks)
	}
}

func TestTreeTableReceiveChildrenResortsParentBranchUnderCustomCompare(t *testing.T) {
	newBranchesFirst := func(st *treetable.State) func(string, string, string) int {
		return func(_, a, b string) int {
			ab, bb := st.HasChildren(a), st.HasChildren(b)
			if ab != bb {
				if ab {
					return -1
				}
				return 1
			}
			return strings.Compare(a, b)
		}
	}

	st, err := treetable.NewState([]treetable.Row{
		{ID: "alpha", Label: "Alpha", HasChildren: true},
		{ID: "beta", Label: "Beta", HasChildren: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.SetSort(ui.SortOrder{Column: "kind"})

	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "kind", Title: "Kind", Sortable: true}}, nil, treetable.Options{
			Label:   prop.Str("BranchFirst"),
			Compare: newBranchesFirst(st),
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))
	h.Frame()

	if h.MustFind("Alpha").Y >= h.MustFind("Beta").Y {
		t.Fatalf("expected Alpha before Beta initially")
	}

	// Empty reply converts Alpha from branch to leaf; Beta (still a branch) must move above Alpha.
	req, ok := st.RequestChildren("alpha")
	if !ok {
		t.Fatal("RequestChildren(alpha) failed")
	}
	if err := st.ReceiveChildren(req, nil, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()

	alphaY := h.MustFind("Alpha").Y
	betaY := h.MustFind("Beta").Y
	if betaY >= alphaY {
		t.Fatalf("ReceiveChildren did not re-sort parent siblings: beta.Y=%.1f alpha.Y=%.1f", betaY, alphaY)
	}

	// LoadState-dependent comparator also re-sorts on failed child reply.
	stFail, err := treetable.NewState([]treetable.Row{
		{ID: "alpha", Label: "Alpha", HasChildren: true},
		{ID: "beta", Label: "Beta", HasChildren: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stFail.Close)
	stFail.SetSort(ui.SortOrder{Column: "status"})
	hFail := testkit.New(t, func() {
		treetable.TreeTable(stFail, []ui.TableColumn{{ID: "status", Title: "Status", Sortable: true}}, nil, treetable.Options{
			Label: prop.Str("LoadStatusSort"),
			Compare: func(_, a, b string) int {
				af := stFail.LoadState(a) == treetable.LoadFailed
				bf := stFail.LoadState(b) == treetable.LoadFailed
				if af != bf {
					if af {
						return 1
					}
					return -1
				}
				return strings.Compare(a, b)
			},
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))
	hFail.Frame()

	req2, ok := stFail.RequestChildren("alpha")
	if !ok {
		t.Fatal("RequestChildren(alpha) failed")
	}
	if err := stFail.ReceiveChildren(req2, nil, errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	hFail.Frame()
	if hFail.MustFind("Beta").Y >= hFail.MustFind("Alpha").Y {
		t.Fatalf("failed ReceiveChildren did not re-sort under LoadState comparator: beta.Y=%.1f alpha.Y=%.1f",
			hFail.MustFind("Beta").Y, hFail.MustFind("Alpha").Y)
	}
}

func TestTreeTableRetainCellsIndentClampDoesNotRemountBusinessCell(t *testing.T) {
	st, err := treetable.NewState(deepChainRows(8))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.ExpandLoaded()

	var depth7Builds int
	layoutSig := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", Width: 360, MinWidth: 120},
			{ID: "meta", Title: "Meta", Width: 100},
		}, func(id string, col int) {
			if col == 0 {
				if id == "n-07" {
					depth7Builds++
				}
				ui.Text(func() string { return st.Label(id) }).Style(s.SingleLine(true), s.Ellipsis("…"))
				return
			}
			ui.Text("Meta")
		}, treetable.Options{
			Label:       prop.Str("RetainIndent"),
			Selectable:  prop.True,
			RetainCells: true,
			ExpandMode:  treetable.ExpandOnChevronOrDoubleClick,
			Layout:      layoutSig,
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(500, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if depth7Builds != 1 {
		t.Fatalf("initial depth 7 cell build count = %d, want 1", depth7Builds)
	}
	wideDisc := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 07")

	layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 160}})
	h.Frame()
	h.Frame()

	narrowDisc := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 07")
	if narrowDisc.Bounds.X >= wideDisc.Bounds.X-40 {
		t.Fatalf("RetainCells narrowing did not clamp depth 7: wideX=%.1f narrowX=%.1f", wideDisc.Bounds.X, narrowDisc.Bounds.X)
	}
	if depth7Builds != 1 {
		t.Fatalf("RetainCells narrowing remounted depth 7 business cell: builds=%d, want 1", depth7Builds)
	}
}

func TestTreeTableRemountNarrowingWideColumnClampsDeepCheckbox(t *testing.T) {
	st, err := treetable.NewState(deepChainRows(8))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.ExpandLoaded()

	mounted := ui.NewSignal(true)
	layoutSig := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	h := testkit.New(t, func() {
		ui.Show(mounted.Get, func() {
			treetable.TreeTable(st, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 360, MinWidth: 120},
				{ID: "meta", Title: "Meta", Width: 100},
			}, nil, treetable.Options{
				Label:      prop.Str("RemountIndent"),
				Selectable: prop.True,
				ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
				Layout:     layoutSig,
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(500, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	wideDisc1 := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 07")

	// First mount: narrow 360 -> 160.
	layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 160}})
	h.Frame()
	h.Frame()
	narrowDisc1 := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 07")
	narrowCB1 := h.MustAccessByRole(ui.RoleCheckBox, "Select Node 07")
	if narrowDisc1.Bounds.X >= wideDisc1.Bounds.X-40 || narrowCB1.Bounds.W < 16 {
		t.Fatalf("first narrow failed: wideX=%.1f narrowX=%.1f cb=%+v", wideDisc1.Bounds.X, narrowDisc1.Bounds.X, narrowCB1.Bounds)
	}

	// Unmount, restore width to 360, remount reusing the same State.
	mounted.Set(false)
	h.Frame()
	layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 360}})
	mounted.Set(true)
	h.Frame()
	h.Frame()
	wideDisc2 := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 07")

	// Second mount: narrow 360 -> 160 again; must clamp and keep checkbox full-width.
	layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 160}})
	h.Frame()
	h.Frame()
	nameHdr := h.MustAccessByRole(ui.RoleColumnHeader, "Name")
	colRight := nameHdr.Bounds.X + nameHdr.Bounds.W
	narrowDisc2 := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Node 07")
	narrowCB2 := h.MustAccessByRole(ui.RoleCheckBox, "Select Node 07")
	if narrowDisc2.Bounds.X >= wideDisc2.Bounds.X-40 {
		t.Fatalf("remounted narrow did not clamp depth 7: wideX=%.1f narrowX=%.1f", wideDisc2.Bounds.X, narrowDisc2.Bounds.X)
	}
	if narrowCB2.Bounds.W < 16 || narrowCB2.Bounds.X+narrowCB2.Bounds.W > colRight+0.5 {
		t.Fatalf("remounted depth 7 checkbox squeezed or escaped column 0: cb=%+v colRight=%.1f", narrowCB2.Bounds, colRight)
	}
}

func TestTreeTableCustomSortRequestDoesNotRebuildUnrelatedCells(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{
		{ID: "alpha", Label: "Alpha", Children: []treetable.Row{{ID: "a1", Label: "A1"}}},
		{ID: "beta", Label: "Beta", Children: []treetable.Row{{ID: "b1", Label: "B1"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.SetSort(ui.SortOrder{Column: "name"})
	st.SetExpanded("alpha", true)
	st.SetExpanded("beta", true)

	// Force a version prefix onto mounted rows via a snapshot before testing.
	var betaBuilds int
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{
			{ID: "name", Title: "Name", Width: 220, Sortable: true},
		}, func(id string, col int) {
			if id == "beta" || id == "b1" {
				betaBuilds++
			}
			ui.Text(id)
		}, treetable.Options{
			Label:   prop.Str("CustomSortReuse"),
			Compare: func(_, a, b string) int { return strings.Compare(a, b) },
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(360, 300), testkit.WithReduceMotion(true))
	h.Frame()

	// Stamp mounted rows with a snapshot prefix first so dropping prefixes would
	// visibly remount beta/b1.
	if err := st.ReplaceRows([]treetable.Row{
		{ID: "alpha", Label: "Alpha", Children: []treetable.Row{{ID: "a1", Label: "A1"}}},
		{ID: "beta", Label: "Beta", Children: []treetable.Row{{ID: "b1", Label: "B1"}}},
	}); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	buildsBefore := betaBuilds

	// RequestChildren and failed ReceiveChildren on alpha do not change sibling
	// sort order under fixed Compare, so unrelated beta/b1 must keep their
	// version prefixes and not rebuild.
	req, ok := st.RequestChildren("alpha")
	if !ok {
		t.Fatal("RequestChildren(alpha) failed")
	}
	h.Frame()
	if err := st.ReceiveChildren(req, nil, errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	h.Frame()

	if betaBuilds != buildsBefore {
		t.Fatalf("unrelated cells rebuilt during custom-sorted request/fail: before=%d after=%d", buildsBefore, betaBuilds)
	}
}

func TestTreeTableStateDifferentialRandomized(t *testing.T) {
	rng := rand.New(rand.NewPCG(9001, 42))
	idPool := []string{"a", "b", "c", "d", "e", "f", "g", "h"}

	// Fixed anchor branch keeps total node count high enough that ReceiveChildren
	// on small branches exercises the incremental update path rather than always
	// crossing the >50% full-rebuild threshold.
	makeAnchor := func() treetable.Row {
		kids := make([]treetable.Row, 12)
		for i := range kids {
			id := fmt.Sprintf("z-%02d", i)
			kids[i] = treetable.Row{ID: id, Label: "Anchor-" + id}
		}
		return treetable.Row{ID: "z-anchor", Label: "Anchor", Children: kids}
	}

	buildRows := func(ids []string, withAnchor bool) []treetable.Row {
		perm := append([]string(nil), ids...)
		rng.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })
		n := 2 + rng.IntN(max(1, len(perm)-1))
		if n > len(perm) {
			n = len(perm)
		}
		rem := perm[:n]
		var makeLevel func(depth int) []treetable.Row
		makeLevel = func(depth int) []treetable.Row {
			var out []treetable.Row
			for len(rem) > 0 {
				id := rem[0]
				rem = rem[1:]
				r := treetable.Row{
					ID:       id,
					Label:    "Row-" + id,
					Disabled: rng.IntN(7) == 0,
				}
				if depth < 3 && len(rem) > 0 && rng.IntN(2) == 0 {
					take := 1 + rng.IntN(min(3, len(rem)))
					sub := rem[:take]
					rem = rem[take:]
					saved := rem
					rem = sub
					r.Children = makeLevel(depth + 1)
					rem = saved
				} else if rng.IntN(3) == 0 {
					r.HasChildren = true
				}
				out = append(out, r)
			}
			return out
		}
		out := makeLevel(0)
		if withAnchor {
			out = append(out, makeAnchor())
		}
		return out
	}

	curRows := buildRows(idPool, true)
	st, err := treetable.NewState(curRows)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	var triggerReentrant bool
	var reentrantHits int
	branchFirst := func(_, a, b string) int {
		if triggerReentrant {
			triggerReentrant = false
			reentrantHits++
			// Same-ID ReplaceRows inside Compare flipping Disabled on first root.
			cp := append([]treetable.Row(nil), curRows...)
			cp[0].Disabled = !cp[0].Disabled
			if err := st.ReplaceRows(cp); err == nil {
				curRows = cp
			}
		}
		ab, bb := st.HasChildren(a), st.HasChildren(b)
		if ab != bb {
			if ab {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	}

	mounted := ui.NewSignal(true)
	layoutSig := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	h := testkit.New(t, func() {
		ui.Show(mounted.Get, func() {
			treetable.TreeTable(st, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 260, MinWidth: 120, Sortable: true},
			}, nil, treetable.Options{
				Label:      prop.Str("DiffTree"),
				Selectable: prop.True,
				Compare:    branchFirst,
				Layout:     layoutSig,
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(360, 1200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	var mutableIDs func([]treetable.Row, *[]string)
	mutableIDs = func(rows []treetable.Row, dst *[]string) {
		for _, r := range rows {
			if strings.HasPrefix(r.ID, "z-") {
				continue
			}
			*dst = append(*dst, r.ID)
			mutableIDs(r.Children, dst)
		}
	}

	var findSubtree func([]treetable.Row, string) ([]treetable.Row, bool)
	findSubtree = func(rows []treetable.Row, target string) ([]treetable.Row, bool) {
		for _, r := range rows {
			if r.ID == target {
				return r.Children, true
			}
			if kids, ok := findSubtree(r.Children, target); ok {
				return kids, true
			}
		}
		return nil, false
	}

	var replaceSubtree func([]treetable.Row, string, []treetable.Row) []treetable.Row
	replaceSubtree = func(rows []treetable.Row, target string, kids []treetable.Row) []treetable.Row {
		out := make([]treetable.Row, len(rows))
		for i, r := range rows {
			if r.ID == target {
				r.Children = kids
				r.HasChildren = false
			} else if len(r.Children) > 0 {
				r.Children = replaceSubtree(r.Children, target, kids)
			}
			out[i] = r
		}
		return out
	}

	type expectedRow struct {
		name         string
		noticePrefix string
		noticeText   string
	}
	// Build exact expected rendered rows (including load notices) by walking
	// curRows independently from scratch.
	expectedRows := func(rows []treetable.Row, sortOrder ui.SortOrder) ([]expectedRow, int) {
		var sortCopy func([]treetable.Row) []treetable.Row
		sortCopy = func(in []treetable.Row) []treetable.Row {
			cp := append([]treetable.Row(nil), in...)
			if sortOrder.Column != "" && len(cp) > 1 {
				slices.SortStableFunc(cp, func(a, b treetable.Row) int {
					n := branchFirst(sortOrder.Column, a.ID, b.ID)
					if sortOrder.Descending {
						return -n
					}
					return n
				})
			}
			return cp
		}
		var out []expectedRow
		noticeCount := 0
		var walk func([]treetable.Row)
		walk = func(list []treetable.Row) {
			for _, r := range sortCopy(list) {
				out = append(out, expectedRow{name: r.Label})
				if st.IsExpanded(r.ID) {
					walk(r.Children)
					switch st.LoadState(r.ID) {
					case treetable.LoadLoading:
						out = append(out, expectedRow{noticePrefix: r.Label + " · ", noticeText: "Loading children…"})
						noticeCount++
					case treetable.LoadFailed:
						out = append(out, expectedRow{noticePrefix: r.Label + " · ", noticeText: st.LoadError(r.ID)})
						noticeCount++
					case treetable.LoadUnloaded:
						out = append(out, expectedRow{noticePrefix: r.Label + " · ", noticeText: "Load children"})
						noticeCount++
					}
				}
			}
		}
		walk(rows)
		return out, noticeCount
	}

	var inFlight []treetable.Request
	netErr := errors.New("transient")
	var (
		receiveOKHits   int
		mixedBatchHits  int
		noticesVerified int
		remountIndent   int
	)

	doReceiveOne := func(ids []string, allowFail bool) bool {
		if len(inFlight) == 0 {
			return false
		}
		idx := rng.IntN(len(inFlight))
		req := inFlight[idx]
		inFlight = append(inFlight[:idx], inFlight[idx+1:]...)
		if allowFail && rng.IntN(3) == 0 {
			_ = st.ReceiveChildren(req, nil, netErr)
			return false
		}
		oldKids, ok := findSubtree(curRows, req.ID)
		if !ok {
			_ = st.ReceiveChildren(req, nil, nil)
			return false
		}
		var subIDs []string
		mutableIDs(oldKids, &subIDs)
		used := map[string]bool{}
		for _, id := range ids {
			used[id] = true
		}
		for _, id := range subIDs {
			delete(used, id)
		}
		var free []string
		for _, id := range idPool {
			if !used[id] {
				free = append(free, id)
			}
		}
		var nextKids []treetable.Row
		if len(free) > 0 && rng.IntN(4) != 0 {
			nextKids = buildRows(free, false)
		}
		if err := st.ReceiveChildren(req, nextKids, nil); err == nil {
			curRows = replaceSubtree(curRows, req.ID, nextKids)
			receiveOKHits++
			return true
		}
		return false
	}

	for step := range 180 {
		var ids []string
		mutableIDs(curRows, &ids)
		if len(ids) == 0 {
			curRows = buildRows(idPool, true)
			if err := st.ReplaceRows(curRows); err != nil {
				t.Fatal(err)
			}
			inFlight = nil
			mutableIDs(curRows, &ids)
		}

		// Periodically exercise cross-mount width narrowing/widening + unmounted batches.
		unmountBatch := step%25 == 7
		if unmountBatch {
			mounted.Set(false)
			h.Frame()
			if remountIndent%2 == 0 {
				layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 160}})
			} else {
				layoutSig.Set(ui.TableLayout{Widths: map[string]float32{"name": 280}})
			}
			remountIndent++
		}

		switch rng.IntN(10) {
		case 0: // Toggle open/close
			id := ids[rng.IntN(len(ids))]
			if st.HasChildren(id) {
				st.SetExpanded(id, !st.IsExpanded(id))
			}
		case 1: // Check toggle
			id := ids[rng.IntN(len(ids))]
			st.SetChecked(id, st.CheckState(id) != ui.CheckOn)
		case 2: // SetAllChecked
			st.SetAllChecked(st.AllCheckState() != ui.CheckOn)
		case 3: // Sort change (periodically triggering same-ID reentrant ReplaceRows)
			sorts := []ui.SortOrder{{}, {Column: "name"}, {Column: "name", Descending: true}}
			nextSort := sorts[rng.IntN(len(sorts))]
			if nextSort.Column != "" && nextSort != st.Sort() && rng.IntN(2) == 0 {
				triggerReentrant = true
			}
			st.SetSort(nextSort)
		case 4, 5: // RequestChildren on an eligible non-loading branch
			var branchIDs []string
			for _, id := range ids {
				if st.HasChildren(id) && st.LoadState(id) != treetable.LoadLoading {
					branchIDs = append(branchIDs, id)
				}
			}
			if len(branchIDs) > 0 {
				id := branchIDs[rng.IntN(len(branchIDs))]
				st.SetExpanded(id, true)
				if req, ok := st.RequestChildren(id); ok {
					inFlight = append(inFlight, req)
				}
			}
		case 6: // ReceiveChildren
			doReceiveOne(ids, true)
		case 7, 8: // Explicit mixed batch: toggle + ReceiveChildren in both orders!
			if len(inFlight) == 0 {
				var branchIDs []string
				for _, id := range ids {
					if st.HasChildren(id) && st.LoadState(id) != treetable.LoadLoading {
						branchIDs = append(branchIDs, id)
					}
				}
				if len(branchIDs) > 0 {
					id := branchIDs[rng.IntN(len(branchIDs))]
					st.SetExpanded(id, true)
					if req, ok := st.RequestChildren(id); ok {
						inFlight = append(inFlight, req)
					}
				}
			}
			var toggleCandidates []string
			for _, id := range ids {
				if st.HasChildren(id) {
					toggleCandidates = append(toggleCandidates, id)
				}
			}
			toggleID := ""
			if len(toggleCandidates) > 0 {
				toggleID = toggleCandidates[rng.IntN(len(toggleCandidates))]
			}
			if rng.IntN(2) == 0 {
				if toggleID != "" {
					st.SetExpanded(toggleID, !st.IsExpanded(toggleID))
				}
				if doReceiveOne(ids, false) {
					mixedBatchHits++
				}
			} else {
				if doReceiveOne(ids, false) {
					mixedBatchHits++
				}
				if toggleID != "" && st.HasChildren(toggleID) {
					st.SetExpanded(toggleID, !st.IsExpanded(toggleID))
				}
			}
		case 9: // ReplaceRows
			curRows = buildRows(idPool, true)
			if err := st.ReplaceRows(curRows); err != nil {
				t.Fatal(err)
			}
			inFlight = nil
		}

		if unmountBatch {
			mounted.Set(true)
		}
		h.Frame()
		triggerReentrant = false

		want, noticeCnt := expectedRows(curRows, st.Sort())
		noticesVerified += noticeCnt
		// Collect every rendered data & notice row (excluding header row which has Selectable=false).
		allRows := h.AccessAll()
		type renderedRow struct {
			name string
			y    float32
		}
		var gotRows []renderedRow
		for _, info := range allRows {
			if info.Role != ui.RoleRow || !info.Selectable {
				continue
			}
			gotRows = append(gotRows, renderedRow{name: info.Name, y: info.Bounds.Y})
		}
		slices.SortFunc(gotRows, func(a, b renderedRow) int {
			if a.y < b.y {
				return -1
			}
			if a.y > b.y {
				return 1
			}
			return 0
		})
		if len(gotRows) != len(want) {
			t.Fatalf("step %d: rendered row count=%d want=%d\ngot:  %v\nwant: %v", step, len(gotRows), len(want), gotRows, want)
		}
		for i, w := range want {
			got := gotRows[i].name
			if w.noticePrefix != "" {
				if !strings.HasPrefix(got, w.noticePrefix) {
					t.Fatalf("step %d row %d: got %q, want notice prefix %q", step, i, got, w.noticePrefix)
				}
				if w.noticeText != "" && !h.HasText(w.noticeText) {
					t.Fatalf("step %d row %d: missing live notice text %q; texts=%v", step, i, w.noticeText, h.Texts())
				}
			} else if got != w.name {
				t.Fatalf("step %d row %d: got %q, want %q", step, i, got, w.name)
			}
		}
		if len(st.CheckedLeafIDs()) != st.CheckedLeafCount() || len(st.PendingBranchIDs()) != st.PendingBranchCount() {
			t.Fatalf("step %d: check count mismatch leaves=%d/%d pending=%d/%d",
				step, len(st.CheckedLeafIDs()), st.CheckedLeafCount(), len(st.PendingBranchIDs()), st.PendingBranchCount())
		}
	}

	if receiveOKHits < 15 || mixedBatchHits < 10 || noticesVerified < 10 || reentrantHits < 3 || remountIndent < 4 {
		t.Fatalf("differential coverage too shallow: receiveOK=%d mixedBatch=%d notices=%d reentrant=%d remountIndent=%d",
			receiveOKHits, mixedBatchHits, noticesVerified, reentrantHits, remountIndent)
	}
}

func TestTreeTableNavigationFromRowControl(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnd, ui.KeyZ} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			rows := make([]treetable.Row, 120)
			for i := range rows {
				rows[i] = treetable.Row{ID: fmt.Sprint(i), Label: fmt.Sprintf("Node %d", i)}
			}
			rows[len(rows)-1].Label = "Zulu"
			st, err := treetable.NewState(rows)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 250}}, nil, treetable.Options{Selectable: prop.True}).Style(s.Size(s.Fill))
			}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			if err := h.Focus("Select Node 0"); err != nil {
				t.Fatal(err)
			}

			h.Key(0, key)
			h.SettleFrames(3)
			if st.CurrentID() != "119" {
				t.Fatalf("current row = %q, want 119", st.CurrentID())
			}
			h.Key(0, ui.KeySpace)
			if !slices.Equal(st.CheckedLeafIDs(), []string{"119"}) {
				t.Errorf("checked %v", st.CheckedLeafIDs())
			}
		})
	}
}

func TestTreeTableRowTextKeepsNavigation(t *testing.T) {
	for _, kind := range []string{"read-only", "selectable", "editable"} {
		t.Run(kind, func(t *testing.T) {
			st, err := treetable.NewState([]treetable.Row{{ID: "Alpha"}, {ID: "Zulu"}})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)
			var field ui.Element
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 240}}, func(id string, col int) {
					if id != "Alpha" {
						ui.Text(id)
						return
					}
					if kind == "selectable" {
						field = ui.Text(id).Selectable()
					} else {
						input := ui.TextInput(ui.NewSignal(id))
						input.ReadOnly(kind == "read-only")
						field = input.Element
					}
				}, treetable.Options{}).Style(s.Size(s.Fill))
			}, testkit.WithSize(360, 220))
			h.Frame()
			field.Focus()
			if !field.Focused() {
				t.Fatal("text did not take focus")
			}
			before := st.CurrentID()
			for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyEnd, ui.KeyHome, ui.KeyZ} {
				h.Key(0, key)
				if !field.Focused() || st.CurrentID() != before {
					t.Fatalf("key %v: focus=%t, current=%q, want %q", key, field.Focused(), st.CurrentID(), before)
				}
			}
		})
	}
}

func TestRowShortcutPreservesFocus(t *testing.T) {
	for _, kind := range []string{"checkbox", "text"} {
		t.Run(kind, func(t *testing.T) {
			st, err := treetable.NewState([]treetable.Row{{ID: "Alpha"}, {ID: "Beta"}})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)
			calls := 0
			var field ui.Element
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyB, func() { calls++ })
				ui.Shortcut(ui.Shift, ui.Key1, func() { calls++ })
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Width: 260}},
					func(id string, _ int) {
						if id == "Beta" && kind == "text" {
							field = ui.Text(id).Selectable()
						} else {
							ui.Text(id)
						}
					},
					treetable.Options{Selectable: prop.True},
				).Style(s.Size(s.Fill))
			}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			h.MustClick("Alpha")
			if kind == "checkbox" {
				for i := 0; i < 6 && !h.Focused("Select Beta"); i++ {
					h.Key(0, ui.KeyTab)
				}
				if !h.Focused("Select Beta") {
					t.Fatal("Tab missed Beta checkbox")
				}
			} else {
				field.Focus()
				if !field.Focused() {
					t.Fatal("text missed focus")
				}
			}
			if st.CurrentID() != "Alpha" {
				t.Fatalf("initial row %q", st.CurrentID())
			}
			h.Key(0, ui.KeyB)
			h.Key(ui.Shift, ui.Key1)
			if calls != 2 || st.CurrentID() != "Alpha" || kind == "text" && !field.Focused() {
				t.Errorf("calls=%d current=%q", calls, st.CurrentID())
			}
			if kind == "checkbox" {
				focused := h.Focused("Select Beta")
				h.Key(0, ui.KeySpace)
				if !focused || st.CheckState("Beta") != ui.CheckOn || st.CheckState("Alpha") != ui.CheckOff {
					t.Errorf("Beta focus=%t checked=%v", focused, st.CheckedLeafIDs())
				}
			}
		})
	}
}

func TestRowNavigationIgnoresHeldActivation(t *testing.T) {
	for name, key := range map[string]ui.Key{
		"Enter": ui.KeyEnter,
		"Space": ui.KeySpace,
	} {
		t.Run(name, func(t *testing.T) {
			st, err := treetable.NewState([]treetable.Row{{ID: "Alpha"}, {ID: "Beta"}})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(st.Close)
			var activated []string
			changes := 0
			h := testkit.New(t, func() {
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Width: 260}},
					func(id string, _ int) {
						ui.Text(id)
						ui.Button("Action " + id).OnClick(func() {})
					},
					treetable.Options{
						Selectable: prop.True,
						ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
						OnActivate: func(id string) {
							activated = append(activated, id)
						},
						OnSelectionChange: func() { changes++ },
					},
				).Style(s.Size(s.Fill))
			}, testkit.WithSize(400, 260), testkit.WithReduceMotion(true))
			h.MustClick("Alpha")
			h.MustFocus("Action Alpha")
			h.KeyPress(0, key)
			h.Key(0, ui.KeyDown)
			if st.CurrentID() != "Beta" || len(activated) != 0 || changes != 0 {
				t.Fatal("expected navigation only")
			}
			h.KeyRepeat(0, key)
			h.KeyRelease(0, key)
			if len(activated) != 0 || changes != 0 || st.CheckedLeafCount() != 0 {
				t.Fatalf("activated=%v changes=%d checked=%v", activated, changes, st.CheckedLeafIDs())
			}
			h.Key(0, key)
			if key == ui.KeyEnter && !slices.Equal(activated, []string{"Beta"}) || key == ui.KeySpace && (changes != 1 || st.CheckState("Beta") != ui.CheckOn) {
				t.Fatal("fresh activation lost")
			}
		})
	}
}

func TestRowTextIgnoresTypeAheadSpace(t *testing.T) {
	st, err := treetable.NewState([]treetable.Row{{ID: "Alpha"}, {ID: "B Item"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	var field ui.Element
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Width: 240}}, func(id string, _ int) {
			if id == "Alpha" {
				field = ui.Text(id).Selectable()
			} else {
				ui.Text(id)
			}
		}, treetable.Options{}).Style(s.Size(s.Fill))
	}, testkit.WithSize(360, 220))
	h.Frame()
	field.Focus()
	before := st.CurrentID()
	for _, k := range []ui.Key{ui.KeyB, ui.KeySpace} {
		h.Key(0, k)
		if !field.Focused() || st.CurrentID() != before {
			t.Fatalf("after %v: focused=%t current=%q, want %q", k, field.Focused(), st.CurrentID(), before)
		}
	}
}
