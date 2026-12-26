package treetable_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableNoFrameAncestorDisableBlocksRelease(t *testing.T) {
	st := treeState(t)
	st.SetExpanded("platform", true)
	ancestorDisabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Disabled(ancestorDisabled).Children(func() {
			treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))

	row, ok := h.AccessByRole(ui.RoleRow, "Platform")
	if !ok {
		t.Fatal("missing Platform row")
	}
	pt := ui.Point{X: row.Bounds.X + 18, Y: row.Bounds.Y + row.Bounds.H/2}
	h.Press(pt, 0)
	// Disable ancestor synchronously with zero intermediate frames before release.
	ancestorDisabled.Set(true)
	h.Release(pt)
	if !st.IsExpanded("platform") {
		t.Fatal("zero-frame ancestor disable allowed disclosure release to collapse branch")
	}
}

func TestTreeTableDynamicThemedSignalAndRTL(t *testing.T) {
	st := treeState(t)
	st.SetExpanded("platform", true)
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	blackApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	scopedTheme := ui.NewSignal(darkApp.Theme)

	h := testkit.New(t, func() {
		ui.Themed(scopedTheme).Style(s.Size(s.Fill, s.Fill)).Direction(ui.RightToLeft).Children(func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil, treetable.Options{
				Label: prop.Str("Tree"),
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 280), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	// In RTL, Left expands and Right collapses. Click inside column 0 on the right half.
	nameHeader, ok := h.AccessByRole(ui.RoleColumnHeader, "Name")
	if !ok {
		t.Fatal("missing Name header in RTL")
	}
	platRow, ok := h.AccessByRole(ui.RoleRow, "Platform")
	if !ok {
		t.Fatal("missing Platform row in RTL")
	}
	h.ClickAt(ui.Point{X: nameHeader.Bounds.X + nameHeader.Bounds.W/2, Y: platRow.Bounds.Y + platRow.Bounds.H/2})
	if st.IsExpanded("platform") {
		t.Fatal("single click did not collapse Platform")
	}
	h.Key(0, ui.KeyLeft)
	if !st.IsExpanded("platform") {
		t.Fatal("RTL Left did not expand branch")
	}
	h.Key(0, ui.KeyRight)
	if st.IsExpanded("platform") {
		t.Fatal("RTL Right did not collapse branch")
	}

	// The new current row should use the scoped palette and mark its right edge.
	scopedTheme.Set(blackApp.Theme)
	h.Frame()
	h.Frame()
	h.Key(0, ui.KeyDown)
	h.Frame()
	row, ok := h.AccessByRole(ui.RoleRow, "Legacy")
	if !ok {
		t.Fatal("missing Legacy row after dynamic theme switch")
	}
	img := h.Image()
	tok := blackApp.Tokens()
	b := row.Bounds
	fill := theme.Composite(tok.Selection.Surface, tok.Surface.Canvas)
	midY := int(b.Y + b.H/2)
	assertTreeSelectionPixel(t, "dynamic OLED top edge", img.RGBAAt(int(b.X+b.W/2), int(b.Y)), fill)
	assertTreeSelectionPixel(t, "RTL leading mark", img.RGBAAt(int(b.X+b.W)-2, midY), tok.Selection.Mark)
	assertTreeSelectionPixel(t, "RTL trailing edge", img.RGBAAt(int(b.X)+1, midY), fill)

	// The pointer remains over Platform after keyboard navigation.
	platAfter, ok := h.AccessByRole(ui.RoleRow, "Platform")
	if !ok {
		t.Fatal("missing Platform row after dynamic theme switch")
	}
	x, y := int(platAfter.Bounds.X+4), int(platAfter.Bounds.Y+platAfter.Bounds.H/2)
	assertTreeSelectionPixel(t, "dynamic OLED hover", img.RGBAAt(x, y), tok.Surface.Hover)
	h.MoveTo(ui.Point{X: 390, Y: 265})
	h.Frame()
	assertTreeSelectionPixel(t, "dynamic OLED canvas", h.Image().RGBAAt(x, y), tok.Surface.Canvas)
}

func TestTreeTableReduceMotionAndZeroIdleFrames(t *testing.T) {
	st := treeState(t)
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))

	st.SetExpanded("platform", true)
	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("ReduceMotion left pending animation frames after expand")
	}
	h.Advance(500 * time.Millisecond)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("steady TreeTable has lingering idle frames")
	}
}

func TestTreeTableDynamicStateSwapViaDynamicOn(t *testing.T) {
	stA, err := treetable.NewTreeTableState([]treetable.TreeTableRow{{ID: "a", Label: "Alpha"}})
	if err != nil {
		t.Fatal(err)
	}
	stB, err := treetable.NewTreeTableState([]treetable.TreeTableRow{{ID: "b", Label: "Bravo"}})
	if err != nil {
		t.Fatal(err)
	}
	active := ui.NewSignal(stA)
	h := testkit.New(t, func() {
		ui.DynamicOn(active.Get, func(cur *treetable.State) {
			treetable.TreeTable(cur, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))

	if !h.HasText("Alpha") || h.HasText("Bravo") {
		t.Fatalf("initial rows wrong: %v", h.Texts())
	}
	active.Set(stB)
	h.Frame()
	if h.HasText("Alpha") || !h.HasText("Bravo") {
		t.Fatalf("swapped rows wrong: %v", h.Texts())
	}
}

func TestTreeTableSecondaryButtonHijackBlocksCheckboxAndRetry(t *testing.T) {
	t.Run("checkbox", func(t *testing.T) {
		st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Bravo"},
		})
		if err != nil {
			t.Fatal(err)
		}
		changes := 0
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
				Label:             prop.Str("Tree"),
				Selectable:        prop.True,
				OnSelectionChange: func() { changes++ },
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))

		cbA := h.MustAccessByRole(ui.RoleCheckBox, "选择 Alpha")
		cbB := h.MustAccessByRole(ui.RoleCheckBox, "选择 Bravo")
		// A primary press -> B secondary press (kept held) -> release primary on B -> release secondary on B.
		h.PressButton(cbA.Bounds.Center(), 0, 1)
		h.PressButton(cbB.Bounds.Center(), 1, 1)
		h.ReleaseButton(cbB.Bounds.Center(), 0)
		h.ReleaseButton(cbB.Bounds.Center(), 1)
		if changes != 0 || st.CheckState("b") != ui.CheckOff || st.CheckState("a") != ui.CheckOff {
			t.Fatalf("secondary hijack triggered checkbox: changes=%d a=%v b=%v", changes, st.CheckState("a"), st.CheckState("b"))
		}

		// Normal primary click and keyboard activation still work cleanly.
		h.ClickAt(cbB.Bounds.Center())
		if changes != 1 || st.CheckState("b") != ui.CheckOn {
			t.Fatalf("normal click after hijack failed: changes=%d b=%v", changes, st.CheckState("b"))
		}
		if err := h.Focus("选择 Bravo"); err != nil {
			t.Fatalf("focus checkbox B: %v", err)
		}
		h.Key(0, ui.KeySpace)
		if changes != 2 || st.CheckState("b") != ui.CheckOff {
			t.Fatalf("keyboard toggle after hijack failed: changes=%d b=%v", changes, st.CheckState("b"))
		}
	})

	t.Run("retry_button", func(t *testing.T) {
		st := treeState(t)
		loads := 0
		var lastReq treetable.TreeTableRequest
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
				Label: prop.Str("Tree"),
				OnLoad: func(req treetable.TreeTableRequest) {
					loads++
					lastReq = req
				},
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(480, 280), testkit.WithReduceMotion(true))

		// Expand lazy branch and fail its initial load so the Retry button appears.
		disc := h.MustAccessByRole(ui.RoleDisclosure, "展开 Legacy")
		h.ClickAt(disc.Bounds.Center())
		if loads != 1 {
			t.Fatalf("initial lazy expand loads=%d, want 1", loads)
		}
		if err := st.ReceiveChildren(lastReq, nil, errors.New("boom")); err != nil {
			t.Fatal(err)
		}
		h.Frame()

		rowA := h.MustAccessByRole(ui.RoleRow, "Platform")
		retryBtn := h.MustAccessByRole(ui.RoleButton, "重试读取")
		h.PressButton(rowA.Bounds.Center(), 0, 1)
		h.PressButton(retryBtn.Bounds.Center(), 1, 1)
		h.ReleaseButton(retryBtn.Bounds.Center(), 0)
		h.ReleaseButton(retryBtn.Bounds.Center(), 1)
		if loads != 1 {
			t.Fatalf("secondary hijack triggered Retry button: loads=%d, want 1", loads)
		}

		// Normal primary click and Enter still trigger retry.
		h.ClickAt(retryBtn.Bounds.Center())
		if loads != 2 {
			t.Fatalf("normal click on Retry failed: loads=%d, want 2", loads)
		}
		if err := st.ReceiveChildren(lastReq, nil, errors.New("boom2")); err != nil {
			t.Fatal(err)
		}
		h.Frame()
		if err := h.Focus("重试读取"); err != nil {
			t.Fatalf("focus retry button: %v", err)
		}
		h.Key(0, ui.KeyEnter)
		if loads != 3 {
			t.Fatalf("Enter on Retry failed: loads=%d, want 3", loads)
		}
	})
}

func TestTreeTableAndCollectionDisabledContract(t *testing.T) {
	t.Run("TreeTable", func(t *testing.T) {
		var st *treetable.State
		var selChanges int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st = treeState(t)
				return treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
					Label:             prop.Str("LockedTree"),
					Selectable:        prop.True,
					OnSelectionChange: func() { selChanges++ },
				}).Style(s.Size(s.Fill, s.Fill))
			},
			ChurnInternal: func(h *testkit.Harness) {
				st.SetExpanded("platform", true)
				h.Frame()
				st.SetExpanded("platform", false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				cb := h.MustAccessByRole(ui.RoleCheckBox, "选择 Platform")
				h.ClickAt(cb.Bounds.Center())
			},
			Fires: func() int { return selChanges },
		})
	})

	t.Run("CollectionView", func(t *testing.T) {
		var batchMode *ui.Signal[bool]
		var toggled int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				st := treeState(t)
				batchMode = ui.NewSignal(false)
				toggled = 0
				ui.Watch(batchMode.Get, func(next, prev bool) {
					if next != prev {
						toggled++
					}
				})
				return treetable.CollectionView(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
					Title:     prop.Str("LockedCollection"),
					BatchMode: batchMode,
					Tree: treetable.Options{
						Label: prop.Str("LockedCollectionTree"),
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				btn := h.MustAccessByRole(ui.RoleButton, "批量管理")
				h.ClickAt(btn.Bounds.Center())
			},
			Fires: func() int { return toggled },
		})
	})
}

func TestTreeTableCompareReentrancyFlushesIndependentSubscribers(t *testing.T) {
	t.Run("replace_rows_inside_compare", func(t *testing.T) {
		st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
			{ID: "a", Label: "Alpha", Children: []treetable.TreeTableRow{{ID: "a1", Label: "A1"}}},
			{ID: "b", Label: "Bravo"},
		})
		if err != nil {
			t.Fatal(err)
		}
		st.SetExpanded("a", true)
		st.SetChecked("a1", true)

		compareCalls := 0
		mutated := false
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("checked=%d expandedA=%v", st.CheckedLeafCount(), st.IsExpanded("a"))
				})
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}, nil, treetable.Options{
					Label:      prop.Str("Tree"),
					Selectable: prop.True,
					Compare: func(_, a, b string) int {
						compareCalls++
						if !mutated {
							mutated = true
							_ = st.ReplaceRows([]treetable.TreeTableRow{
								{ID: "b", Label: "Bravo"},
								{ID: "c", Label: "Charlie"},
							})
						}
						return strings.Compare(a, b)
					},
				}).Style(s.Size(s.Fill, s.Fill))
			})
		}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))

		if !h.HasText("checked=1 expandedA=true") {
			t.Fatalf("unexpected initial subscriber text: %v", h.Texts())
		}
		compareCalls = 0
		st.SetSort(ui.SortOrder{Column: "name"})
		h.Frame()

		if !h.HasText("checked=0 expandedA=false") {
			t.Fatalf("independent subscribers stayed stale after reentrant Compare ReplaceRows: %v", h.Texts())
		}
		if compareCalls > 8 {
			t.Fatalf("reentrant Compare caused sort storm: %d calls", compareCalls)
		}
	})

	t.Run("close_inside_compare", func(t *testing.T) {
		st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
			{ID: "z", Label: "Zulu"},
			{ID: "a", Label: "Alpha"},
		})
		if err != nil {
			t.Fatal(err)
		}
		st.SetChecked("z", true)
		closedOnce := false
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("selectable=%v", st.HasSelectableRows())
				})
				treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}}, nil, treetable.Options{
					Label:      prop.Str("Tree"),
					Selectable: prop.True,
					Compare: func(_, a, b string) int {
						if !closedOnce {
							closedOnce = true
							st.Close()
						}
						return strings.Compare(a, b)
					},
				}).Style(s.Size(s.Fill, s.Fill))
			})
		}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))

		if !h.HasText("selectable=true") {
			t.Fatalf("unexpected initial selectable text: %v", h.Texts())
		}
		st.SetSort(ui.SortOrder{Column: "name"})
		h.Frame()
		if !h.HasText("selectable=false") {
			t.Fatalf("Close inside Compare left independent subscriber stale: %v", h.Texts())
		}
		grid := h.MustAccessByRole(ui.RoleTreeGrid, "Tree")
		if !grid.Disabled {
			t.Fatal("Close inside Compare did not disable tree grid")
		}
	})
}

func TestTreeTableAccessHierarchyAndDisclosureLoad(t *testing.T) {
	st := treeState(t)
	loads := 0
	var gotReq treetable.TreeTableRequest
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
			Label: prop.Str("Services"),
			OnLoad: func(r treetable.TreeTableRequest) {
				loads++
				gotReq = r
			},
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Parent branch disclosure exposes level 1 and collapsed state.
	platDisc := h.MustAccessByRole(ui.RoleDisclosure, "Expand Platform")
	if platDisc.Level != 1 || platDisc.Expanded || platDisc.PosInSet != 1 || platDisc.SetSize != 2 {
		t.Fatalf("Platform disclosure metadata wrong: %+v", platDisc)
	}
	legacyDisc := h.MustAccessByRole(ui.RoleDisclosure, "Expand Legacy")
	if legacyDisc.Level != 1 || legacyDisc.Expanded || legacyDisc.PosInSet != 2 || legacyDisc.SetSize != 2 {
		t.Fatalf("Legacy disclosure metadata wrong: %+v", legacyDisc)
	}

	// Expand Platform via its accessible disclosure name; child branch API must
	// expose a level-2 disclosure, and expanding API reveals level-3 leaf
	// Production with NO disclosure control.
	if err := h.Click("Expand Platform"); err != nil {
		t.Fatalf("click Expand Platform: %v", err)
	}
	h.Frame()
	platOpen := h.MustAccessByRole(ui.RoleDisclosure, "Collapse Platform")
	if platOpen.Level != 1 || !platOpen.Expanded {
		t.Fatalf("expanded Platform disclosure wrong: %+v", platOpen)
	}
	apiDisc := h.MustAccessByRole(ui.RoleDisclosure, "Expand API")
	if apiDisc.Level != 2 || apiDisc.Expanded || apiDisc.PosInSet != 1 || apiDisc.SetSize != 2 {
		t.Fatalf("child branch API disclosure metadata wrong: %+v", apiDisc)
	}
	mustRowAccessPlace(t, h, "Locked", 2, 2, 2)
	if err := h.Click("Expand API"); err != nil {
		t.Fatalf("click Expand API: %v", err)
	}
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDisclosure, "Expand Production"); ok {
		t.Fatal("leaf row Production must not expose a disclosure control")
	}
	// Verify leaf row Production has a level-3 node under its RoleRow in Access().Nodes.
	tree := h.Access()
	prodRowIdx := -1
	for i, n := range tree.Nodes {
		if n.Role == ui.RoleRow && n.Label == "Production" {
			prodRowIdx = i
			break
		}
	}
	if prodRowIdx < 0 {
		t.Fatal("missing Production RoleRow in access tree")
	}
	foundLeafLevel := false
	for i, n := range tree.Nodes {
		if n.Level == 3 {
			for p := i; p >= 0; p = tree.Nodes[p].Parent {
				if p == prodRowIdx {
					foundLeafLevel = true
					break
				}
			}
		}
	}
	if !foundLeafLevel {
		t.Fatal("leaf row Production missing Level=3 node in access tree")
	}
	mustRowAccessPlace(t, h, "Production", 3, 1, 2)
	mustRowAccessPlace(t, h, "Staging", 3, 2, 2)

	// Activate async unloaded branch Legacy via its accessible disclosure name and
	// confirm OnLoad fires exactly once.
	if err := h.Click("Expand Legacy"); err != nil {
		t.Fatalf("click Expand Legacy: %v", err)
	}
	h.Frame()
	if loads != 1 || gotReq.ID != "legacy" {
		t.Fatalf("accessible disclosure expand loads=%d req=%+v, want 1 legacy", loads, gotReq)
	}
	if !h.MustAccessByRole(ui.RoleDisclosure, "Collapse Legacy").Expanded {
		t.Fatal("Legacy disclosure did not report Expanded=true after expand")
	}
	mustRowAccessPlace(t, h, "Legacy · Loading children…", 2, 1, 1)
}

func mustRowAccessPlace(t *testing.T, h *testkit.Harness, rowLabel string, wantLevel, wantPos, wantSize int) {
	t.Helper()
	nodes := h.Access().Nodes
	rowIdx := -1
	for i, n := range nodes {
		if n.Role == ui.RoleRow && n.Label == rowLabel {
			rowIdx = i
			break
		}
	}
	if rowIdx < 0 {
		t.Fatalf("missing RoleRow %q", rowLabel)
	}
	for i, n := range nodes {
		if i == rowIdx || n.Role == ui.RoleDisclosure || n.PosInSet == 0 {
			continue
		}
		for p := n.Parent; p >= 0; p = nodes[p].Parent {
			if p == rowIdx {
				if n.Level != wantLevel || n.PosInSet != wantPos || n.SetSize != wantSize {
					t.Fatalf("row %q place = L%d %d/%d, want L%d %d/%d", rowLabel, n.Level, n.PosInSet, n.SetSize, wantLevel, wantPos, wantSize)
				}
				return
			}
		}
	}
	t.Fatalf("row %q missing positioned container", rowLabel)
}

func TestTreeTableAccessWideBranchHeadTail(t *testing.T) {
	const n = 200
	st, err := treetable.NewTreeTableState(benchmarkTreeRows(n))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	st.SetExpanded("root", true)
	h := testkit.New(t, func() {
		treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(460, 240), testkit.WithReduceMotion(true))

	mustRowAccessPlace(t, h, "Resources", 1, 1, 1)
	mustRowAccessPlace(t, h, "Resource 0000", 2, 1, n)
	clickTreeRow(t, h.Tester, "Resource 0000")
	h.Key(0, ui.KeyEnd)
	h.Frame()
	mustRowAccessPlace(t, h, fmt.Sprintf("Resource %04d", n-1), 2, n, n)
}

func TestTreeTableExpandOnRowClickCoversIndentPaddingAndWhitespace(t *testing.T) {
	makeNested := func(t *testing.T) *treetable.State {
		t.Helper()
		st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
			{
				ID:    "root",
				Label: "Root",
				Children: []treetable.TreeTableRow{
					{
						ID:    "nested",
						Label: "Nested",
						Children: []treetable.TreeTableRow{
							{ID: "leaf", Label: "Leaf"},
						},
					},
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		st.SetExpanded("root", true)
		return st
	}

	t.Run("ExpandOnRowClick", func(t *testing.T) {
		st := makeNested(t)
		embeddedClicks := 0
		selChanges := 0
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 260},
				{ID: "meta", Title: "Meta", Width: 120},
			}, func(id string, col int) {
				if col == 0 {
					ui.Text(func() string { return st.Label(id) })
					if id == "nested" {
						ui.Button("Act").OnClick(func() { embeddedClicks++ })
					}
				} else {
					ui.Text("info")
				}
			}, treetable.Options{
				Label:             prop.Str("Tree"),
				Selectable:        prop.True,
				ExpandMode:        treetable.ExpandOnRowClick,
				OnSelectionChange: func() { selChanges++ },
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))

		row := h.MustAccessByRole(ui.RoleRow, "Nested")
		points := []struct {
			name string
			pt   ui.Point
		}{
			{"outer-left-margin", ui.Point{X: row.Bounds.X + 3, Y: row.Bounds.Y + row.Bounds.H/2}},
			{"indent-box", ui.Point{X: row.Bounds.X + 16, Y: row.Bounds.Y + row.Bounds.H/2}},
			{"top-vertical-margin", ui.Point{X: row.Bounds.X + 200, Y: row.Bounds.Y + 2}},
			{"bottom-vertical-margin", ui.Point{X: row.Bounds.X + 200, Y: row.Bounds.Y + row.Bounds.H - 2}},
			{"trailing-whitespace", ui.Point{X: row.Bounds.X + 240, Y: row.Bounds.Y + row.Bounds.H/2}},
		}
		want := false
		for _, tc := range points {
			want = !want
			h.ClickAt(tc.pt)
			h.Frame()
			if st.IsExpanded("nested") != want {
				t.Fatalf("ExpandOnRowClick at %s (%v): expanded=%v, want %v", tc.name, tc.pt, st.IsExpanded("nested"), want)
			}
		}

		// Embedded button and checkbox keep their own behavior without toggling branch.
		beforeExp := st.IsExpanded("nested")
		if err := h.Click("Act"); err != nil {
			t.Fatalf("click embedded Act button: %v", err)
		}
		if embeddedClicks != 1 || st.IsExpanded("nested") != beforeExp {
			t.Fatalf("embedded button interfered with branch toggle: clicks=%d expanded=%v want=%v",
				embeddedClicks, st.IsExpanded("nested"), beforeExp)
		}
		if err := h.Click("选择 Nested"); err != nil {
			t.Fatalf("click Nested checkbox: %v", err)
		}
		if selChanges != 1 || st.IsExpanded("nested") != beforeExp {
			t.Fatalf("checkbox interfered with branch toggle: selChanges=%d expanded=%v want=%v",
				selChanges, st.IsExpanded("nested"), beforeExp)
		}
	})

	t.Run("ExpandOnChevronOrDoubleClick", func(t *testing.T) {
		st := makeNested(t)
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{
				{ID: "name", Title: "Name", Width: 260},
			}, nil, treetable.Options{
				Label:      prop.Str("Tree"),
				ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))

		row := h.MustAccessByRole(ui.RoleRow, "Nested")
		// Single clicks on indent, top/bottom margin, and text only select, never toggle.
		for _, pt := range []ui.Point{
			{X: row.Bounds.X + 16, Y: row.Bounds.Y + row.Bounds.H/2},
			{X: row.Bounds.X + 160, Y: row.Bounds.Y + 2},
			{X: row.Bounds.X + 160, Y: row.Bounds.Y + row.Bounds.H - 2},
		} {
			h.ClickAt(pt)
			h.Frame()
			if st.IsExpanded("nested") || st.CurrentID() != "nested" {
				t.Fatalf("ExpandOnChevronOrDoubleClick single click at %v: expanded=%v current=%q",
					pt, st.IsExpanded("nested"), st.CurrentID())
			}
		}
		// Double click toggles once.
		dblPt := ui.Point{X: row.Bounds.X + 160, Y: row.Bounds.Y + row.Bounds.H/2}
		h.ClickCount(dblPt, 1)
		h.ClickCount(dblPt, 2)
		h.Frame()
		if !st.IsExpanded("nested") {
			t.Fatal("double click did not expand branch in ExpandOnChevronOrDoubleClick mode")
		}
	})
}

func TestTreeTableQueryMethodsSubscribeReactively(t *testing.T) {
	st := &treetable.State{}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			ui.Text(func() string {
				return fmt.Sprintf("label=%q branch=%v state=%d err=%q",
					st.Label("b"), st.HasChildren("b"), st.LoadState("b"), st.LoadError("b"))
			})
		})
	}, testkit.WithSize(460, 120))

	if !h.HasText(`label="" branch=false state=0 err=""`) {
		t.Fatalf("initial empty query binding wrong: %v", h.Texts())
	}
	if err := st.ReplaceRows([]treetable.TreeTableRow{{ID: "b", Label: "Branch B", HasChildren: true}}); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.HasText(`label="Branch B" branch=true state=1 err=""`) {
		t.Fatalf("after ReplaceRows query binding stale: %v", h.Texts())
	}
	req, ok := st.RequestChildren("b")
	if !ok {
		t.Fatal("RequestChildren returned false")
	}
	h.Frame()
	if !h.HasText(`label="Branch B" branch=true state=2 err=""`) {
		t.Fatalf("after RequestChildren query binding stale: %v", h.Texts())
	}
	if err := st.ReceiveChildren(req, nil, errors.New("offline")); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.HasText(`label="Branch B" branch=true state=3 err="offline"`) {
		t.Fatalf("after failed ReceiveChildren query binding stale: %v", h.Texts())
	}
	req2, ok := st.RequestChildren("b")
	if !ok {
		t.Fatal("retry RequestChildren returned false")
	}
	h.Frame()
	if !h.HasText(`label="Branch B" branch=true state=2 err=""`) {
		t.Fatalf("after retry RequestChildren query binding stale: %v", h.Texts())
	}
	if err := st.ReceiveChildren(req2, []treetable.TreeTableRow{{ID: "c", Label: "Child"}}, nil); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if !h.HasText(`label="Branch B" branch=true state=0 err=""`) {
		t.Fatalf("after ready ReceiveChildren query binding stale: %v", h.Texts())
	}
}

func TestTreeTableChevronStopsWhenDisabledOrOutOfView(t *testing.T) {
	for _, cause := range []string{"disabled", "out_of_view"} {
		t.Run(cause, func(t *testing.T) {
			// Single-branch tree isolates chevron rotation from lower-row slide
			// animations so we observe chevron frames directly on Frame 1.
			st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
				{ID: "branch", Label: "Branch", Children: []treetable.TreeTableRow{
					{ID: "child", Label: "Child"},
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			disabled := ui.NewSignal(false)
			scroll := ui.NewScrollState()
			h := testkit.New(t, func() {
				if cause == "out_of_view" {
					ui.ScrollView().Scrollbars(false).TrackScroll(scroll).Style(s.Size(s.Fill, s.Fill)).Children(func() {
						treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Style(s.Height(200))
						ui.Box().Style(s.Height(900))
					})
				} else {
					treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).
						Style(s.Size(s.Fill, s.Fill)).
						Disabled(disabled)
				}
			}, testkit.WithSize(400, 220))

			// Expand branch to start chevron rotation, then enter unavailable state mid-turn.
			st.SetExpanded("branch", true)
			h.Frame()
			h.Advance(32 * time.Millisecond)
			if !h.Animating() && !h.FrameRequested() {
				t.Fatalf("%s: expected chevron rotation in flight before becoming unavailable", cause)
			}

			if cause == "disabled" {
				disabled.Set(true)
			} else {
				scroll.ScrollTo(0, 800)
			}
			h.Frame()
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatalf("%s: chevron rotation did not stop immediately when unavailable", cause)
			}
			// Toggling expanded while unavailable must jump immediately with zero animation frames.
			st.SetExpanded("branch", false)
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatalf("%s: toggling expanded while unavailable started animation", cause)
			}
			before := h.Stats().Frames
			h.Advance(2 * time.Second)
			if h.Animating() || h.FrameRequested() || h.Stats().Frames > before+1 {
				t.Fatalf("%s: unavailable tree kept scheduling frames over 2s (delta=%d)", cause, h.Stats().Frames-before)
			}
		})
	}
}

func TestTreeTableThemeProbeCoalescesBounceBeforePostDrain(t *testing.T) {
	st := treeState(t)
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	scopedTheme := ui.NewSignal(lightApp.Theme)

	h := testkit.New(t, func() {
		ui.Themed(scopedTheme).Style(s.Size(s.Fill, s.Fill)).Children(func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
				Label: prop.Str("Tree"),
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

	// Bounce A -> B -> A across back-to-back updates and verify final painted
	// canvas matches A (Light) rather than a stale B (Dark) pending post.
	scopedTheme.Set(darkApp.Theme)
	scopedTheme.Set(lightApp.Theme)
	h.Frame()
	h.Frame()

	row := h.MustAccessByRole(ui.RoleRow, "Platform")
	img := h.Image()
	got := img.RGBAAt(int(row.Bounds.X+4), int(row.Bounds.Y+row.Bounds.H/2))
	assertTreeSelectionPixel(t, "coalesced light canvas", got, lightApp.Tokens().Surface.Canvas)
}

func TestTreeTableColumnRefreshZeroAllocs(t *testing.T) {
	st := treeState(t)
	cols := ui.NewSignalFunc([]ui.TableColumn{{ID: "name", Title: "Name", Width: 200}}, nil)
	reads, builds := 0, 0
	h := testkit.New(t, func() {
		treetable.TreeTable(st, func() []ui.TableColumn {
			reads++
			return cols.Get()
		}, func(id string, _ int) {
			builds++
			ui.Text(func() string { return st.Label(id) })
		}, treetable.Options{}).Style(s.Size(s.Fill))
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
	testkit.Settle(t, h, 120)
	if reads != 1 || builds == 0 || !h.HasText("Name") {
		t.Fatalf("initial column reads = %d, cell builds = %d", reads, builds)
	}
	initial := builds
	const runs = 32
	if n := testing.AllocsPerRun(runs, func() {
		cols.Notify()
		h.Frame()
	}); n != 0 {
		t.Fatalf("unchanged columns allocated %v times per frame", n)
	}
	if reads != runs+2 || builds != initial {
		t.Fatalf("expected one read per notification without remount, reads = %d, builds = %d (initial %d)", reads, builds, initial)
	}
	cols.Set([]ui.TableColumn{{ID: "name", Title: "Project", Width: 200}})
	h.Frame()
	if builds == initial || !h.HasText("Project") || h.HasText("Name") {
		t.Fatal("changed column title did not replace the table")
	}
}
