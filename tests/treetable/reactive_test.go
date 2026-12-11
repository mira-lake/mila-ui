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
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableNoFrameAncestorDisableBlocksRelease(t *testing.T) {
	st := treeState(t)
	st.SetExpanded("platform", true)
	ancestorDisabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Disabled(ancestorDisabled).Children(func() {
			treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{
				ReduceMotion: true,
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(420, 240))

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
				Label:        "Tree",
				ReduceMotion: true,
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 280), testkit.WithMode(theme.AppearanceLight))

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

	// Switch scoped ui.Themed signal dynamically to OLED black and verify both
	// canvas surface and newly selected row OLED border follow the scoped theme.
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
	assertTreeSelectionPixel(t, "dynamic OLED top border", img.RGBAAt(int(b.X+b.W/2), int(b.Y)), tok.Selection.Border)
	// Unselected Platform row canvas must now be pure OLED black.
	platAfter, ok := h.AccessByRole(ui.RoleRow, "Platform")
	if !ok {
		t.Fatal("missing Platform row after dynamic theme switch")
	}
	assertTreeSelectionPixel(t, "dynamic OLED canvas", img.RGBAAt(int(platAfter.Bounds.X+4), int(platAfter.Bounds.Y+platAfter.Bounds.H/2)), tok.Surface.Canvas)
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

func TestTreeTableStateFuncSwap(t *testing.T) {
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
		treetable.TreeTable(nil, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{
			StateFunc:    active.Get,
			ReduceMotion: true,
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(400, 240))

	if !h.HasText("Alpha") || h.HasText("Bravo") {
		t.Fatalf("initial StateFunc rows wrong: %v", h.Texts())
	}
	active.Set(stB)
	h.Frame()
	if h.HasText("Alpha") || !h.HasText("Bravo") {
		t.Fatalf("swapped StateFunc rows wrong: %v", h.Texts())
	}
}

func TestCollectionViewQueryFuncSameBatchSwapAndSelectionIsolation(t *testing.T) {
	st, err := treetable.NewTreeTableState([]treetable.TreeTableRow{
		{ID: "a", Label: "Alpha"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	sigA := ui.NewSignal("hello world")
	sigB := ui.NewSignal("bravo")
	sigSameLen := ui.NewSignal("12345")
	querySrc := ui.NewSignal(sigA)

	swapBeforeText := false
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputText && swapBeforeText {
				swapBeforeText = false
				querySrc.Set(sigB)
			}
		}).Children(func() {
			treetable.CollectionView(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
				Title:       "Docs",
				QueryFunc:   querySrc.Get,
				SearchLabel: "Search docs",
				Tree:        treetable.Options{Label: "Docs", ReduceMotion: true},
			})
		})
	}, testkit.WithSize(720, 400))

	if err := h.Focus("Search docs"); err != nil {
		t.Fatalf("focus search: %v", err)
	}
	// Select the middle of A ("lo wo"): move from end (11) left 3, then Shift+Left 5.
	h.Key(0, ui.KeyEnd)
	for range 3 {
		h.Key(0, ui.KeyLeft)
	}
	for range 5 {
		h.Key(ui.Shift, ui.KeyLeft)
	}
	stSel := h.TextInputState()
	if stSel.Start == stSel.End {
		t.Fatalf("expected non-empty selection in A before swap, got %+v", stSel)
	}

	// Same-event-batch swap A -> B immediately before typing replacement text:
	// neither B nor A may be overwritten, and the fresh editor for B must not
	// retain A's middle selection.
	swapBeforeText = true
	h.Type("Z")
	h.Frame()

	if sigA.Peek() != "hello world" {
		t.Fatalf("same-batch swap corrupted A: got %q, want %q", sigA.Peek(), "hello world")
	}
	if sigB.Peek() != "bravo" {
		t.Fatalf("same-batch swap overwrote B: got %q, want %q", sigB.Peek(), "bravo")
	}
	fieldB := h.MustAccessByRole(ui.RoleTextField, "Search docs")
	if fieldB.Value != "bravo" {
		t.Fatalf("editor value after swap = %q, want %q", fieldB.Value, "bravo")
	}
	if err := h.Focus("Search docs"); err != nil {
		t.Fatalf("focus B editor: %v", err)
	}
	bState := h.TextInputState()
	if bState.Start != bState.End {
		t.Fatalf("fresh editor for B inherited stale selection range: %+v", bState)
	}

	// Equal-length swap ("bravo" -> "12345"): select middle of B, swap to equal-length C.
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeyLeft)
	h.Key(ui.Shift, ui.KeyLeft)
	h.Key(ui.Shift, ui.KeyLeft)
	querySrc.Set(sigSameLen)
	h.Frame()
	if got := h.MustAccessByRole(ui.RoleTextField, "Search docs").Value; got != "12345" {
		t.Fatalf("equal-length swap value = %q, want 12345", got)
	}
	if err := h.Focus("Search docs"); err != nil {
		t.Fatalf("focus equal-length editor: %v", err)
	}
	if eqState := h.TextInputState(); eqState.Start != eqState.End {
		t.Fatalf("equal-length swap leaked stale selection: %+v", eqState)
	}

	// A -> nil -> A isolation: nil unmounts the search box; returning to A mounts
	// a clean editor without old selection residue.
	querySrc.Set(sigA)
	h.Frame()
	if err := h.Focus("Search docs"); err != nil {
		t.Fatalf("focus A editor: %v", err)
	}
	h.Key(0, ui.KeyEnd)
	h.Key(ui.Shift, ui.KeyLeft)
	h.Key(ui.Shift, ui.KeyLeft)

	querySrc.Set(nil)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleTextField, "Search docs"); ok {
		t.Fatal("nil QueryFunc must unmount search field")
	}

	querySrc.Set(sigA)
	h.Frame()
	if got := h.MustAccessByRole(ui.RoleTextField, "Search docs").Value; got != "hello world" {
		t.Fatalf("A -> nil -> A restored value = %q, want %q", got, "hello world")
	}
	if err := h.Focus("Search docs"); err != nil {
		t.Fatalf("focus remounted A: %v", err)
	}
	if aState := h.TextInputState(); aState.Start != aState.End {
		t.Fatalf("A -> nil -> A retained stale selection: %+v", aState)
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
				Label:             "Tree",
				Selectable:        true,
				ReduceMotion:      true,
				OnSelectionChange: func() { changes++ },
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(420, 240))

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
				Label:        "Tree",
				ReduceMotion: true,
				OnLoad: func(req treetable.TreeTableRequest) {
					loads++
					lastReq = req
				},
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(480, 280))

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

func TestTreeTableAndCollectionChainedDisabledSurvivesInternalToggle(t *testing.T) {
	t.Run("TreeTable", func(t *testing.T) {
		st := treeState(t)
		innerDis := ui.NewSignal(false)
		selChanges := 0
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.Options{
				Label:             "LockedTree",
				Selectable:        true,
				DisabledFunc:      innerDis.Get,
				ReduceMotion:      true,
				OnSelectionChange: func() { selChanges++ },
			}).Style(s.Size(s.Fill, s.Fill)).Disabled(true)
		}, testkit.WithSize(420, 260))

		// Toggle internal DisabledFunc true -> false repeatedly; chained Disabled(true) must hold.
		innerDis.Set(true)
		h.Frame()
		innerDis.Set(false)
		h.Frame()
		innerDis.Set(true)
		h.Frame()
		innerDis.Set(false)
		h.Frame()

		grid := h.MustAccessByRole(ui.RoleTreeGrid, "LockedTree")
		if !grid.Disabled {
			t.Fatal("chained Disabled(true) on TreeTable was cleared by internal DisabledFunc toggle")
		}
		row := h.MustAccessByRole(ui.RoleRow, "Platform")
		if !row.Disabled {
			t.Fatal("row lost Disabled state after internal DisabledFunc toggled false")
		}
		h.ClickAt(row.Bounds.Center())
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeySpace)
		h.Key(0, ui.KeyRight)
		if st.IsExpanded("platform") || selChanges != 0 || st.CheckedLeafCount() != 0 {
			t.Fatalf("chained Disabled(true) TreeTable accepted input: expanded=%v changes=%d checked=%d",
				st.IsExpanded("platform"), selChanges, st.CheckedLeafCount())
		}
	})

	t.Run("CollectionView", func(t *testing.T) {
		st := treeState(t)
		innerDis := ui.NewSignal(false)
		batchMode := ui.NewSignal(false)
		h := testkit.New(t, func() {
			treetable.CollectionView(st, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
				Title:     "LockedCollection",
				BatchMode: batchMode,
				Tree: treetable.Options{
					Label:        "LockedCollectionTree",
					DisabledFunc: innerDis.Get,
					ReduceMotion: true,
				},
			}).Disabled(true)
		}, testkit.WithSize(720, 400))

		innerDis.Set(true)
		h.Frame()
		innerDis.Set(false)
		h.Frame()

		batchBtn := h.MustAccessByRole(ui.RoleButton, "批量管理")
		if !batchBtn.Disabled {
			t.Fatal("chained Disabled(true) on CollectionView was cleared by internal DisabledFunc toggle")
		}
		h.ClickAt(batchBtn.Bounds.Center())
		h.Key(0, ui.KeyEnter)
		if batchMode.Peek() {
			t.Fatal("chained Disabled(true) CollectionView allowed batch toggle")
		}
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
					Label:        "Tree",
					Selectable:   true,
					ReduceMotion: true,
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
		}, testkit.WithSize(460, 300))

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
					Label:        "Tree",
					Selectable:   true,
					ReduceMotion: true,
					Compare: func(_, a, b string) int {
						if !closedOnce {
							closedOnce = true
							st.Close()
						}
						return strings.Compare(a, b)
					},
				}).Style(s.Size(s.Fill, s.Fill))
			})
		}, testkit.WithSize(460, 300))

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
			Label:        "Services",
			ReduceMotion: true,
			OnLoad: func(r treetable.TreeTableRequest) {
				loads++
				gotReq = r
			},
		}).Style(s.Size(s.Fill, s.Fill))
	}, testkit.WithSize(460, 300))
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
				Label:             "Tree",
				Selectable:        true,
				ExpandMode:        treetable.ExpandOnRowClick,
				ReduceMotion:      true,
				OnSelectionChange: func() { selChanges++ },
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(460, 300))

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
				Label:        "Tree",
				ExpandMode:   treetable.ExpandOnChevronOrDoubleClick,
				ReduceMotion: true,
			}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(460, 300))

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
					ui.ScrollView().TrackScroll(scroll).Style(s.Size(s.Fill, s.Fill)).Children(func() {
						treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{}).Style(s.Height(200))
						ui.Box().Style(s.Height(900))
					})
				} else {
					treetable.TreeTable(st, []ui.TableColumn{{Title: "Name"}}, nil, treetable.Options{
						DisabledFunc: disabled.Get,
					}).Style(s.Size(s.Fill, s.Fill))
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
				Label:        "Tree",
				ReduceMotion: true,
			}).Style(s.Size(s.Fill, s.Fill))
		})
	}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceLight))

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
