package tabscore

import (
	"math"
	"testing"
	"unicode"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

type testTabList []TabMeta

func (l testTabList) Len() int            { return len(l) }
func (l testTabList) TabAt(i int) TabMeta { return l[i] }

type testRecentList []SearchEntryMeta

func (l testRecentList) Len() int                      { return len(l) }
func (l testRecentList) EntryAt(i int) SearchEntryMeta { return l[i] }

var defaultTestMetrics = StripMetrics{
	SpaceHairline:   2,
	SpaceMicro:      4,
	SpaceInline:     6,
	SpaceTight:      8,
	SpaceControl:    12,
	BorderWidthBase: 1,
}

func TestIndexAndSelectionResolution(t *testing.T) {
	items := testTabList{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta", Disabled: true},
		{ID: "c", Label: "Gamma", Closable: true},
		{ID: "c", Label: "Gamma Dup"},
	}

	if got := IndexByID(items, ""); got != -1 {
		t.Fatalf("empty ID index = %d, want -1", got)
	}
	if got := IndexByID(items, "missing"); got != -1 {
		t.Fatalf("missing ID index = %d, want -1", got)
	}
	if got := IndexByID(items, "c"); got != 2 {
		t.Fatalf("duplicate ID index = %d, want first match 2", got)
	}

	// Exact enabled selection match.
	var st StripState
	idx, sel, prev := ResolveInitialSelection(&st, items, "c")
	if idx != 2 || sel != 2 || prev != 0 {
		t.Fatalf("exact match = (%d,%d,%d), want (2,2,0)", idx, sel, prev)
	}

	// Disabled selectedID falls back right from st.Index, then left.
	st.Index = 1
	idx, sel, prev = ResolveInitialSelection(&st, items, "b")
	if idx != 2 || sel != 2 || prev != 1 {
		t.Fatalf("disabled fallback right = (%d,%d,%d), want (2,2,1)", idx, sel, prev)
	}

	// Fallback left when right side is all disabled.
	leftOnly := testTabList{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "B", Disabled: true},
		{ID: "c", Label: "C", Disabled: true},
	}
	st.Index = 2
	idx, sel, _ = ResolveInitialSelection(&st, leftOnly, "missing")
	if idx != 0 || sel != 0 {
		t.Fatalf("fallback left = (%d,%d), want (0,0)", idx, sel)
	}

	// All disabled returns index=0, selected=-1.
	allDisabled := testTabList{
		{ID: "a", Disabled: true},
		{ID: "b", Disabled: true},
	}
	idx, sel, _ = ResolveInitialSelection(&st, allDisabled, "a")
	if idx != 0 || sel != -1 {
		t.Fatalf("all disabled = (%d,%d), want (0,-1)", idx, sel)
	}

	// Empty items and nil StripState.
	idx, sel, prev = ResolveInitialSelection(nil, testTabList(nil), "a")
	if idx != 0 || sel != -1 || prev != 0 {
		t.Fatalf("empty/nil = (%d,%d,%d), want (0,-1,0)", idx, sel, prev)
	}
}

func TestCloseAndKeyboardReorderValidation(t *testing.T) {
	items := testTabList{
		{ID: "a", Closable: true},
		{ID: "b", Closable: false},
		{ID: "c", Closable: true, Disabled: true},
	}

	if !CanCloseTab(items, "a", false, true) {
		t.Fatal("expected closable enabled tab a to pass")
	}
	if CanCloseTab(items, "b", false, true) {
		t.Fatal("non-closable tab passed")
	}
	if CanCloseTab(items, "c", false, true) {
		t.Fatal("disabled tab passed")
	}
	if CanCloseTab(items, "a", true, true) || CanCloseTab(items, "a", false, false) || CanCloseTab(items, "", false, true) || CanCloseTab(items, "missing", false, true) {
		t.Fatal("invalid close guards passed")
	}

	l, r := KeyboardReorderSteps(false)
	if l != -1 || r != 1 {
		t.Fatalf("LTR steps = (%d,%d), want (-1,1)", l, r)
	}
	l, r = KeyboardReorderSteps(true)
	if l != 1 || r != -1 {
		t.Fatalf("RTL steps = (%d,%d), want (1,-1)", l, r)
	}

	if to, ok := ResolveKeyboardReorder(items, "a", 1, false, true); !ok || to != 1 {
		t.Fatalf("a+1 = (%d,%v), want (1,true)", to, ok)
	}
	if _, ok := ResolveKeyboardReorder(items, "a", -1, false, true); ok {
		t.Fatal("out-of-bounds left move succeeded")
	}
	if _, ok := ResolveKeyboardReorder(items, "c", -1, false, true); ok {
		t.Fatal("disabled tab move succeeded")
	}
	if _, ok := ResolveKeyboardReorder(items, "a", 0, false, true); ok {
		t.Fatal("zero delta move succeeded")
	}
	if _, ok := ResolveKeyboardReorder(items, "a", 1, true, true); ok {
		t.Fatal("disabled strip move succeeded")
	}
	if _, ok := ResolveKeyboardReorder(items, "a", 1, false, false); ok {
		t.Fatal("no OnReorder callback succeeded")
	}
	if _, ok := ResolveKeyboardReorder(items, "missing", 1, false, true); ok {
		t.Fatal("missing tab move succeeded")
	}
}

func TestStripStateRevealAndFocusRecovery(t *testing.T) {
	items := testTabList{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "B"},
		{ID: "c", Label: "C", Disabled: true},
	}

	var st StripState
	// Nil safety.
	var nilState *StripState
	nilState.RecordCloseFocus("a", true)
	nilState.MarkRevealForID("a", true)
	if nilState.WillMeasureReveal(0, "a", 0, false) {
		t.Fatal("nil WillMeasureReveal returned true")
	}
	if _, ok := ResolveRevealTarget(nilState, items); ok {
		t.Fatal("nil ResolveRevealTarget returned true")
	}
	if r := ReconcileRevealAndFocus(nilState, items, ReconcileInput{}); r.ScheduleFrame || r.FocusTarget != focusNone {
		t.Fatalf("nil Reconcile = %+v", r)
	}

	// Explicit reveal ID resolves when present and clears when absent.
	st.MarkRevealForID("missing", false)
	if idx, ok := ResolveRevealTarget(&st, items); ok || idx != -1 || st.RevealID != "" {
		t.Fatalf("missing reveal target = (%d,%v,%q)", idx, ok, st.RevealID)
	}
	st.MarkRevealForID("b", false)
	if idx, ok := ResolveRevealTarget(&st, items); !ok || idx != 1 {
		t.Fatalf("present reveal target = (%d,%v)", idx, ok)
	}

	// First frame schedules reveal because hasRevealTarget && !st.Reveal.
	if st.WillMeasureReveal(0, "a", 0, true) {
		t.Fatal("should not measure reveal before reveal is armed")
	}
	res := ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:        0,
		SelectedID:      "a",
		PreviousIndex:   0,
		HasRevealTarget: true,
	})
	if !res.ScheduleFrame || !st.Reveal {
		t.Fatalf("first reveal arm = %+v, Reveal=%v", res, st.Reveal)
	}

	// Second frame measures reveal and scrolls right in LTR.
	if !st.WillMeasureReveal(0, "a", 0, true) {
		t.Fatal("expected WillMeasureReveal true on reveal frame")
	}
	res = ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:        0,
		SelectedID:      "a",
		PreviousIndex:   0,
		HasRevealTarget: true,
		Viewport:        Rect{X: 100, Y: 0, W: 200, H: 36},
		TargetBounds:    Rect{X: 280, Y: 0, W: 80, H: 36},
		RTL:             false,
	})
	if res.ScrollDelta != 60 || !res.ScheduleFrame || st.Reveal || st.RevealID != "" {
		t.Fatalf("LTR reveal right = %+v (Reveal=%v ID=%q)", res, st.Reveal, st.RevealID)
	}

	// RTL scrolls with negated delta when tab is left of viewport.
	st.Reveal = true
	res = ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:      0,
		SelectedID:    "a",
		PreviousIndex: 0,
		Viewport:      Rect{X: 100, Y: 0, W: 200, H: 36},
		TargetBounds:  Rect{X: 60, Y: 0, W: 50, H: 36},
		RTL:           true,
	})
	if res.ScrollDelta != 40 || !res.ScheduleFrame {
		t.Fatalf("RTL reveal left = %+v, want delta=+40", res)
	}

	// Non-finite bounds keep reveal pending without corrupting scroll.
	st.Reveal = true
	res = ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:      0,
		SelectedID:    "a",
		PreviousIndex: 0,
		Viewport:      Rect{X: float32(math.NaN()), W: 200, H: 36},
		TargetBounds:  Rect{X: 10, W: 50, H: 36},
	})
	if res.ScrollDelta != 0 || !st.Reveal {
		t.Fatalf("NaN reveal should stay pending safely: %+v", res)
	}

	// SuppressRevealOnce suppresses reveal when index shifts while ShownID stays same.
	st.Reveal = false
	st.ShownID = "a"
	st.SuppressRevealOnce = true
	res = ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:      1,
		SelectedID:    "a",
		PreviousIndex: 0,
	})
	if res.ScheduleFrame || st.Reveal {
		t.Fatalf("SuppressRevealOnce failed: %+v", res)
	}

	// Close-focus recovery moves focus to selected tab when closed ID is removed.
	st.ShownID = "old"
	st.RecordCloseFocus("old", false)
	res = ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:      0,
		SelectedID:    "a",
		PreviousIndex: 0,
	})
	if res.FocusTarget != FocusSelectedTab {
		t.Fatalf("close recovery focus = %v, want FocusSelectedTab", res.FocusTarget)
	}

	// Closing last tab recovers focus to Add button when HasAdd is true.
	st.RecordCloseFocus("a", true)
	res = ReconcileRevealAndFocus(&st, testTabList(nil), ReconcileInput{
		Selected:      -1,
		SelectedID:    "",
		PreviousIndex: 0,
		HasAdd:        true,
		HasSearch:     true,
	})
	if res.FocusTarget != FocusAddButton {
		t.Fatalf("last-tab close focus = %v, want FocusAddButton", res.FocusTarget)
	}

	// Lost panel focus on disabled previous tab recovers focus.
	st.ShownID = "c"
	res = ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:      0,
		SelectedID:    "a",
		PreviousIndex: 0,
		HadPanelFocus: true,
	})
	if res.FocusTarget != FocusSelectedTab {
		t.Fatalf("lost panel focus = %v, want FocusSelectedTab", res.FocusTarget)
	}

	// Lost list focus recovers focus, gated by WindowHidden/StripDisabled.
	res = ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:      1,
		SelectedID:    "b",
		PreviousIndex: 1,
		HadListFocus:  true,
		WindowHidden:  true,
	})
	if res.FocusTarget != focusNone {
		t.Fatalf("hidden window focused %v", res.FocusTarget)
	}
	res = ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:      1,
		SelectedID:    "b",
		PreviousIndex: 1,
		HadListFocus:  true,
		StripDisabled: true,
	})
	if res.FocusTarget != focusNone {
		t.Fatalf("disabled strip focused %v", res.FocusTarget)
	}
	res = ReconcileRevealAndFocus(&st, items, ReconcileInput{
		Selected:      1,
		SelectedID:    "b",
		PreviousIndex: 1,
		HadListFocus:  true,
	})
	if res.FocusTarget != FocusSelectedTab {
		t.Fatalf("lost list focus = %v, want FocusSelectedTab", res.FocusTarget)
	}
}

func TestTextAndDeckDividerHelpers(t *testing.T) {
	if got := FirstVisibleRune("   项目计划"); got != "项" {
		t.Fatalf("FirstVisibleRune CJK = %q", got)
	}
	if got := FirstVisibleRune(" \t\n "); got != "\u2022" {
		t.Fatalf("FirstVisibleRune blank = %q", got)
	}
	if got := TooltipText("Title", "", "", false); got != "" {
		t.Fatalf("TooltipText unforced plain = %q", got)
	}
	if got := TooltipText("Title", "sub", "warn", false); got != "Title\nsub\nwarn" {
		t.Fatalf("TooltipText full = %q", got)
	}
	if got := RowDescription("sub", "attn"); got != "sub · attn" {
		t.Fatalf("RowDescription both = %q", got)
	}
	if got := RowDescription("sub", ""); got != "sub" {
		t.Fatalf("RowDescription sub = %q", got)
	}
	if got := RowDescription("", "attn"); got != "attn" {
		t.Fatalf("RowDescription attn = %q", got)
	}

	// Deck dividers during drag from 0 to 2 in 4-tab strip: visual slots are [1, 2, GAP, 3].
	l, r, ok := DeckDividerPair(0, 4, 0, 2)
	if !ok || l != 1 || r != 2 {
		t.Fatalf("slot 0 during drag 0->2 = (%d,%d,%v), want (1,2,true)", l, r, ok)
	}
	if _, _, ok := DeckDividerPair(1, 4, 0, 2); ok {
		t.Fatal("slot 1 adjacent to drag gap should not emit divider")
	}
	if _, _, ok := DeckDividerPair(2, 4, 0, 2); ok {
		t.Fatal("slot 2 starts at drag gap and should not emit divider")
	}
	if _, _, ok := DeckDividerPair(-1, 4, -1, -1); ok {
		t.Fatal("negative slot should fail")
	}
	if !ShouldDrawDeckDivider(0, 1, 2, 2, false, false, false, false) {
		t.Fatal("expected inactive unhovered divider")
	}
	if ShouldDrawDeckDivider(0, 1, 0, 0, false, false, false, false) {
		t.Fatal("selected tab should suppress divider")
	}
	if ShouldDrawDeckDivider(0, 1, 2, 2, false, true, false, false) {
		t.Fatal("hovered enabled tab should suppress divider")
	}
	if !ShouldDrawDeckDivider(0, 1, 2, 2, true, true, false, false) {
		t.Fatal("disabled hovered tab should not suppress divider")
	}
}

func TestOverflowCompressionAndGeometry(t *testing.T) {
	var ov OverflowState
	// Initial measurement updates state.
	changed, vpChanged := ov.UpdateMeasurements(OverflowState{
		Width: 600, ViewportWidth: 500, ListWidth: 800, LeadingWidth: 32, AddWidth: 36, TrailingWidth: 40,
	})
	if !changed || vpChanged {
		t.Fatalf("initial update = (%v,%v), want (true,false)", changed, vpChanged)
	}
	// Sub-0.5 DIP jitter does not trigger change.
	changed, vpChanged = ov.UpdateMeasurements(OverflowState{
		Width: 600.4, ViewportWidth: 500.2, ListWidth: 800.3, LeadingWidth: 32, AddWidth: 36, TrailingWidth: 40,
	})
	if changed || vpChanged {
		t.Fatalf("jitter update = (%v,%v), want (false,false)", changed, vpChanged)
	}
	// Viewport resize sets vpChanged.
	changed, vpChanged = ov.UpdateMeasurements(OverflowState{
		Width: 500, ViewportWidth: 400, ListWidth: 800, LeadingWidth: 32, AddWidth: 36, TrailingWidth: 40,
	})
	if !changed || !vpChanged {
		t.Fatalf("resize update = (%v,%v), want (true,true)", changed, vpChanged)
	}
	// Non-finite values normalize to 0 safely.
	var nanOv OverflowState
	nanOv.UpdateMeasurements(OverflowState{Width: float32(math.NaN()), ListWidth: float32(math.Inf(1))})
	if nanOv.Width != 0 || nanOv.ListWidth != 0 {
		t.Fatalf("non-finite measurements were not zeroed: %+v", nanOv)
	}

	opts := StripOptions{Variant: VariantLine, Overflow: OverflowScroll}
	if !ov.NeedsNavigation(opts, defaultTestMetrics, true, false) {
		t.Fatal("expected NeedsNavigation true for 800 list in 500 strip")
	}
	if capW := ov.CappedScrollMaxTabWidth(opts, defaultTestMetrics, 2, true, false); capW <= 40 || capW > 260 {
		t.Fatalf("CappedScrollMaxTabWidth = %v", capW)
	}
	// Deck/compress/unmeasured preserves MaxTabWidth.
	deckOpts := StripOptions{Variant: VariantDeck, MaxTabWidth: 180}
	if got := ov.CappedScrollMaxTabWidth(deckOpts, defaultTestMetrics, 4, false, false); got != 180 {
		t.Fatalf("deck cap = %v, want 180", got)
	}

	// Compression budget and progressive width calculation.
	compOpts := StripOptions{Variant: VariantDeck, Overflow: OverflowCompress, Compact: false}
	vpW, tabAvail, measured := ov.CompressBudget(compOpts, defaultTestMetrics, true, true, true)
	if !measured || vpW <= 0 || tabAvail != vpW-6 {
		t.Fatalf("CompressBudget = (%v,%v,%v)", vpW, tabAvail, measured)
	}
	if w := CompressTabWidth(tabAvail, 0, compOpts, defaultTestMetrics, true); w != 220 {
		t.Fatalf("0-tab compress width = %v, want 220", w)
	}
	if w := CompressTabWidth(100, 20, compOpts, defaultTestMetrics, true); w != 32 {
		t.Fatalf("floor compress width = %v, want 32", w)
	}

	// ResolveTabLayout progressive shedding across all bands.
	for _, tc := range []struct {
		tabW      float32
		on        bool
		wantClose bool
		wantLabel bool
		wantSize  ControlSize
	}{
		{150, false, true, true, ControlSmall},
		{80, false, false, true, ControlCompact},
		{80, true, true, true, ControlCompact},
		{60, true, true, true, ControlMini},
		{50, true, true, false, ControlMini},
		{50, false, false, false, ControlMini},
		{40, true, false, false, ControlMini},
	} {
		lay := ResolveTabLayout(StripOptions{Overflow: OverflowCompress}, defaultTestMetrics, true, tc.on, tc.tabW)
		if lay.ShowClose != tc.wantClose || lay.ShowLabel != tc.wantLabel || lay.CloseSize != tc.wantSize {
			t.Errorf("tabW=%v on=%v -> %+v, want close=%v label=%v size=%v", tc.tabW, tc.on, lay, tc.wantClose, tc.wantLabel, tc.wantSize)
		}
	}

	// RowHeight, StripMinHeight, margins, radii, scroll step, fade/seam, rects.
	for _, v := range []Variant{VariantLine, VariantCard, VariantDeck, VariantPlucked} {
		for _, compact := range []bool{false, true} {
			o := StripOptions{Variant: v, Compact: compact}
			if RowHeight(o) <= 0 || StripMinHeight(o) < RowHeight(o) {
				t.Fatalf("invalid heights for %+v: row=%v strip=%v", o, RowHeight(o), StripMinHeight(o))
			}
		}
	}
	if LeadingMarginH(true) != 0 || LeadingMarginH(false) != 4 {
		t.Fatal("LeadingMarginH mismatch")
	}
	if AddMarginH(VariantDeck) != 4 || AddMarginH(VariantLine) != 8 {
		t.Fatal("AddMarginH mismatch")
	}
	lr, rr := DeckOverflowRadii(6, false, true, false, false, false)
	if lr != 0 || rr != 6 {
		t.Fatalf("LTR leading radii = (%v,%v)", lr, rr)
	}
	lr, rr = DeckOverflowRadii(6, false, true, true, false, true)
	if lr != 0 || rr != 0 {
		t.Fatalf("RTL leading+add radii = (%v,%v)", lr, rr)
	}
	if !ScrollButtonAtEdge(0.2, 100, false) || ScrollButtonAtEdge(0.2, 100, true) {
		t.Fatal("ScrollButtonAtEdge start mismatch")
	}
	if !ScrollButtonAtEdge(99.6, 100, true) || ScrollButtonAtEdge(99.6, 100, false) {
		t.Fatal("ScrollButtonAtEdge end mismatch")
	}
	if next := StepScrollX(0, 300, 100, true); next != 70 {
		t.Fatalf("StepScrollX forward = %v, want 70", next)
	}
	if next := StepScrollX(30, 300, 20, false); next != 0 {
		t.Fatalf("StepScrollX clamp backward = %v, want 0", next)
	}

	sl, sr, fw, ins := OverflowFadeGeometry(Rect{X: 10, Y: 0, W: 100, H: 36}, Rect{X: -20, Y: 0, W: 200, H: 36}, true)
	if !sl || !sr || fw <= 0 || ins != 1 {
		t.Fatalf("OverflowFadeGeometry deck = (%v,%v,%v,%v)", sl, sr, fw, ins)
	}
	sl, sr, sy, sh := OverflowSeamGeometry(Rect{X: 10, Y: 5, W: 100, H: 42}, Rect{X: -5, Y: 5, W: 200, H: 42}, 36)
	if !sl || !sr || sy != 9 || sh != 28 {
		t.Fatalf("OverflowSeamGeometry plucked = (%v,%v,%v,%v)", sl, sr, sy, sh)
	}
	if _, ok := AttentionDotRect(Rect{X: 0, Y: 0, W: 10, H: 10}, false); ok {
		t.Fatal("tiny rect should not show attention dot")
	}
	if dot, ok := AttentionDotRect(Rect{X: 10, Y: 20, W: 40, H: 30}, true); !ok || dot.X != 13 || dot.Y != 24 {
		t.Fatalf("RTL attention dot = (%+v,%v)", dot, ok)
	}
	if line, ok := DeckAddDividerRect(Rect{X: 100, Y: 0, W: 28, H: 28}, 4, 16, false); !ok || line.H != 16 {
		t.Fatalf("DeckAddDividerRect = (%+v,%v)", line, ok)
	}
	if line, ok := DeckTabDividerRect(Rect{X: 100, Y: 0, W: 80, H: 34}, 4, true); !ok || line.W != 1 {
		t.Fatalf("DeckTabDividerRect = (%+v,%v)", line, ok)
	}
}

func TestZeroAllocHotPathsModelAndOverflow(t *testing.T) {
	items := make(testTabList, 64)
	for i := range items {
		items[i] = TabMeta{ID: "tab", Label: "Document", Closable: true}
	}
	items[0].ID = "first"
	items[32].ID = "mid"
	var st StripState
	st.ShownID = "mid"
	st.Index = 32
	var ov OverflowState
	ov.UpdateMeasurements(OverflowState{Width: 900, ViewportWidth: 840, ListWidth: 1200, LeadingWidth: 32, AddWidth: 36})
	opts := StripOptions{Variant: VariantDeck, Overflow: OverflowCompress, Compact: true}

	assertZeroAllocs(t, "ResolveInitialSelection", func() {
		_, _, _ = ResolveInitialSelection(&st, &items, "mid")
	})
	assertZeroAllocs(t, "ReconcileRevealAndFocus", func() {
		_ = ReconcileRevealAndFocus(&st, &items, ReconcileInput{Selected: 32, SelectedID: "mid", PreviousIndex: 32})
	})
	assertZeroAllocs(t, "CompressBudget+Width+Layout", func() {
		_, avail, ok := ov.CompressBudget(opts, defaultTestMetrics, true, true, false)
		w := CompressTabWidth(avail, len(items), opts, defaultTestMetrics, ok)
		_ = ResolveTabLayout(opts, defaultTestMetrics, true, true, w)
	})
	assertZeroAllocs(t, "UpdateMeasurements", func() {
		_, _ = ov.UpdateMeasurements(OverflowState{Width: 900, ViewportWidth: 840, ListWidth: 1200, LeadingWidth: 32, AddWidth: 36})
	})
}

func assertZeroAllocs(t *testing.T, name string, fn func()) {
	t.Helper()
	allocs := testing.AllocsPerRun(50, fn)
	if allocs != 0 {
		t.Errorf("%s allocated %.1f times/op, want 0", name, allocs)
	}
}

func TestOverflowAndModelEdgeBranches(t *testing.T) {
	// Zero metrics normalize to standard 4-DIP scale.
	var zeroM StripMetrics
	var ov OverflowState
	ov.UpdateMeasurements(OverflowState{Width: 300, ListWidth: 500})
	if !ov.NeedsNavigation(StripOptions{StripInset: 10}, zeroM, false, false) {
		t.Fatal("expected NeedsNavigation true with zero metrics and StripInset")
	}
	if (*OverflowState)(nil).NeedsNavigation(StripOptions{}, zeroM, false, false) {
		t.Fatal("nil OverflowState should not need navigation")
	}
	if ch, vp := (*OverflowState)(nil).UpdateMeasurements(ov); ch || vp {
		t.Fatal("nil UpdateMeasurements should return false")
	}
	if _, _, ok := (*OverflowState)(nil).CompressBudget(StripOptions{}, zeroM, false, false, false); ok {
		t.Fatal("nil CompressBudget should return ok=false")
	}
	// Non-finite availTabW normalizes safely to floor, while wide finite availTabW caps at MaxTabWidth.
	if w := CompressTabWidth(float32(math.Inf(1)), 4, StripOptions{MaxTabWidth: 150}, zeroM, true); w != 32 {
		t.Fatalf("Inf availTabW got %v, want floor 32", w)
	}
	if w := CompressTabWidth(1000, 4, StripOptions{MaxTabWidth: 150}, zeroM, true); w != 150 {
		t.Fatalf("wide availTabW with MaxTabWidth=150 got %v, want 150", w)
	}
	if w := CompressTabWidth(float32(math.NaN()), 4, StripOptions{Compact: true}, zeroM, false); w != 200 {
		t.Fatalf("unmeasured compact got %v, want 200", w)
	}
	// StepScrollX with non-finite and overflow-prone values.
	if got := StepScrollX(float32(math.Inf(1)), 100, 50, true); got != 40 {
		t.Fatalf("StepScrollX +Inf forward = %v, want 40", got)
	}
	if got := StepScrollX(math.MaxFloat32, math.MaxFloat32, math.MaxFloat32, true); got != math.MaxFloat32 {
		t.Fatalf("StepScrollX MaxFloat32 forward = %v", got)
	}
	if got := StepScrollX(float32(math.NaN()), 100, float32(math.Inf(1)), false); got != 0 {
		t.Fatalf("StepScrollX NaN/-Inf backward = %v", got)
	}

	// OverflowFadeGeometry non-deck, tiny deck, and non-overflowing list.
	if sl, sr, fw, ins := OverflowFadeGeometry(Rect{X: 0, Y: 0, W: 100, H: 36}, Rect{X: -10, Y: 0, W: 160, H: 36}, false); !sl || !sr || fw <= 0 || ins != 0 {
		t.Fatalf("non-deck fade = (%v,%v,%v,%v)", sl, sr, fw, ins)
	}
	if sl, sr, _, _ := OverflowFadeGeometry(Rect{X: 0, Y: 0, W: 20, H: 36}, Rect{X: 0, Y: 0, W: 100, H: 36}, true); sl || sr {
		t.Fatal("tiny deck should not draw fade")
	}
	if sl, sr, _, _ := OverflowFadeGeometry(Rect{X: 0, Y: 0, W: 100, H: 36}, Rect{X: 0, Y: 0, W: 80, H: 36}, false); sl || sr {
		t.Fatal("fitting list should not draw fade")
	}
	if sl, sr, _, _ := OverflowSeamGeometry(Rect{X: 0, Y: 0, W: 100, H: 6}, Rect{X: 0, Y: 0, W: 200, H: 6}, 0); sl || sr {
		t.Fatal("too-short seam viewport should not draw")
	}

	// Deck divider edge cases (invalid rects, negative spaceMicro, RTL/LTR).
	if _, ok := DeckAddDividerRect(Rect{W: 0, H: 20}, 4, 14, false); ok {
		t.Fatal("zero-width DeckAddDividerRect should fail")
	}
	if r, ok := DeckAddDividerRect(Rect{X: 10, Y: 0, W: 24, H: 24}, -1, 14, true); !ok || r.X != 35.5 {
		t.Fatalf("RTL DeckAddDividerRect negative spaceMicro = (%+v,%v)", r, ok)
	}
	if _, ok := DeckTabDividerRect(Rect{W: 10, H: 0}, 4, false); ok {
		t.Fatal("zero-height DeckTabDividerRect should fail")
	}
	if r, ok := DeckTabDividerRect(Rect{X: 10, Y: 0, W: 80, H: 34}, -1, false); !ok || r.X != 91.5 {
		t.Fatalf("LTR DeckTabDividerRect negative spaceMicro = (%+v,%v)", r, ok)
	}

	// MarkRevealForID immediate=true and drag right-to-left tabAtSlot.
	var st StripState
	st.MarkRevealForID("a", true)
	if !st.Reveal || st.RevealID != "a" {
		t.Fatalf("MarkRevealForID immediate = %+v", st)
	}
	// Dragging tab 2 left to slot 0: visual slots are [GAP, 0, 1, 3].
	if l, r, ok := DeckDividerPair(1, 4, 2, 0); !ok || l != 0 || r != 1 {
		t.Fatalf("drag 2->0 slot 1 = (%d,%d,%v), want (0,1,true)", l, r, ok)
	}
	if l, r, ok := DeckDividerPair(2, 4, 2, 0); !ok || l != 1 || r != 3 {
		t.Fatalf("drag 2->0 slot 2 = (%d,%d,%v), want (1,3,true)", l, r, ok)
	}
	// Clamp and range guards.
	if kernelbase.Clamp32(float32(math.NaN()), 0.15, 0.85) != 0.15 || kernelbase.Clamp32(5, 0.15, 0.85) != 0.85 {
		t.Fatal("Clamp32 bounds failed")
	}
	if kernelbase.Clamp01(float32(math.NaN())) != 0 || kernelbase.Clamp01(2) != 1 {
		t.Fatal("Clamp01 bounds failed")
	}
}

func TestOversizedRevealConverges(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, tc := range []struct{ x, want float32 }{{0, 0}, {-20, 0}, {-60, 0}, {20, 20}, {-80, -20}} {
			v, tab := Rect{W: 100}, Rect{X: tc.x, W: 160}
			d, ok := revealScrollDelta(v, tab, rtl)
			if rtl {
				d = -d
			}
			if !ok || d != tc.want {
				t.Errorf("rtl=%t x=%v: got %v,%t want %v", rtl, tc.x, d, ok, tc.want)
			}
			tab.X -= d
			if d, ok := revealScrollDelta(v, tab, rtl); !ok || d != 0 {
				t.Errorf("rtl=%t repeated reveal of %v: %v,%t", rtl, tab, d, ok)
			}
		}
	}
}

func TestCompressedLabelSkipsInvisiblePrefix(t *testing.T) {
	for input, want := range map[string]string{
		"\u200b文档":      "文",
		"\ufeff\u2066A": "A",
		"\u0301B":       "B",
		"\x00\u200d":    "•",
		" ☀":            "☀",
		"\u3164文档":      "文",
		"\u3164":        "•",
	} {
		if got := FirstVisibleRune(input); got != want {
			t.Errorf("FirstVisibleRune(%q)=%q, want %q", input, got, want)
		}
	}
	// Verify every printable non-mark rune in Unicode Other_Default_Ignorable_Code_Point is skipped.
	for _, r16 := range unicode.Other_Default_Ignorable_Code_Point.R16 {
		for r := rune(r16.Lo); r <= rune(r16.Hi); r += rune(r16.Stride) {
			if got := FirstVisibleRune(string(r) + "Z"); got != "Z" {
				t.Errorf("FirstVisibleRune(U+%04X + \"Z\")=%q, want \"Z\"", r, got)
			}
			if got := FirstVisibleRune(string(r)); got != "•" {
				t.Errorf("FirstVisibleRune(U+%04X)=%q, want \"•\"", r, got)
			}
		}
	}
	for _, r32 := range unicode.Other_Default_Ignorable_Code_Point.R32 {
		for r := rune(r32.Lo); r <= rune(r32.Hi); r += rune(r32.Stride) {
			if got := FirstVisibleRune(string(r) + "Z"); got != "Z" {
				t.Errorf("FirstVisibleRune(U+%04X + \"Z\")=%q, want \"Z\"", r, got)
			}
		}
	}
}

func TestScrollLayoutShedsForNarrowMaxWidth(t *testing.T) {
	for _, tc := range []struct {
		name      string
		maxW      float32
		compact   bool
		on        bool
		wantClose bool
		wantLabel bool
		wantSize  ControlSize
	}{
		{"wide_unselected", 260, false, false, true, true, ControlSmall},
		{"threshold_normal_unselected", 84, false, false, true, true, ControlSmall},
		{"tight_active_compact_close", 76, false, true, true, true, ControlCompact},
		{"tight_inactive_sheds_close", 76, false, false, false, true, ControlCompact},
		{"mini_active_close", 60, false, true, true, true, ControlMini},
		{"mini_inactive_sheds_close", 60, false, false, false, true, ControlMini},
		{"icon_only_active_keeps_mini_close", 50, false, true, true, false, ControlMini},
		{"icon_only_inactive_sheds_close", 50, false, false, false, false, ControlMini},
		{"very_narrow_active_sheds_close", 40, false, true, false, false, ControlMini},
		{"very_narrow_inactive_sheds_close", 40, false, false, false, false, ControlMini},
		{"compact_very_narrow_sheds_close", 40, true, true, false, false, ControlMini},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := StripOptions{
				Variant:     VariantLine,
				Overflow:    OverflowScroll,
				Compact:     tc.compact,
				MaxTabWidth: tc.maxW,
			}
			lay := ResolveTabLayout(o, defaultTestMetrics, true, tc.on, 0)
			if lay.ShowClose != tc.wantClose || lay.ShowLabel != tc.wantLabel || lay.CloseSize != tc.wantSize {
				t.Fatalf("maxW=%v compact=%t on=%t -> %+v, want close=%t label=%t size=%v",
					tc.maxW, tc.compact, tc.on, lay, tc.wantClose, tc.wantLabel, tc.wantSize)
			}
		})
	}
}

func TestNeedsNavigationHidesArrowsWhenViewportTooNarrow(t *testing.T) {
	// Non-compact arrows consume 2*(28+4) = 64 DIP; need >= 32 DIP viewport -> total >= 96 DIP.
	opts := StripOptions{Variant: VariantLine, Overflow: OverflowScroll}
	for _, tc := range []struct {
		name  string
		width float32
		listW float32
		want  bool
	}{
		{"zero_viewport_64", 64, 84, false},
		{"below_threshold_95", 95, 160, false},
		{"at_threshold_96", 96, 160, true},
		{"above_threshold_97", 97, 160, true},
		{"fitting_at_96", 96, 90, false},
	} {
		t.Run("standard/"+tc.name, func(t *testing.T) {
			ov := OverflowState{Width: tc.width, ListWidth: tc.listW}
			if got := ov.NeedsNavigation(opts, defaultTestMetrics, false, false); got != tc.want {
				t.Fatalf("width=%v listW=%v -> %t, want %t", tc.width, tc.listW, got, tc.want)
			}
		})
	}

	// Compact arrows consume 2*(24+4) = 56 DIP plus 2*SpaceTight(16) strip inset;
	// available without arrows is width-16, need >= 56+32 = 88 -> strip width >= 104.
	compactOpts := StripOptions{Variant: VariantLine, Overflow: OverflowScroll, Compact: true}
	for _, tc := range []struct {
		name  string
		width float32
		listW float32
		want  bool
	}{
		{"zero_viewport", 72, 120, false},
		{"below_threshold_103", 103, 160, false},
		{"at_threshold_104", 104, 160, true},
		{"above_threshold_105", 105, 160, true},
	} {
		t.Run("compact/"+tc.name, func(t *testing.T) {
			ov := OverflowState{Width: tc.width, ListWidth: tc.listW}
			if got := ov.NeedsNavigation(compactOpts, defaultTestMetrics, false, false); got != tc.want {
				t.Fatalf("compact width=%v listW=%v -> %t, want %t", tc.width, tc.listW, got, tc.want)
			}
		})
	}
}

func TestScrollBudgetCountsMountedEmptyTrailingGap(t *testing.T) {
	opts := StripOptions{Variant: VariantLine, Overflow: OverflowScroll, MaxTabWidth: 100}
	ov := OverflowState{Width: 206, ListWidth: 204, TrailingWidth: 0}
	if ov.NeedsNavigation(opts, defaultTestMetrics, false, false) {
		t.Fatal("absent trailing should fit 204 inside 206")
	}
	if !ov.NeedsNavigation(opts, defaultTestMetrics, false, true) {
		t.Fatal("mounted empty trailing reserves 4 DIP gap so 204 overflows 202")
	}
	capWithout := ov.CappedScrollMaxTabWidth(StripOptions{Variant: VariantLine, Overflow: OverflowScroll}, defaultTestMetrics, 2, false, false)
	capWith := ov.CappedScrollMaxTabWidth(StripOptions{Variant: VariantLine, Overflow: OverflowScroll}, defaultTestMetrics, 2, false, true)
	if capWithout-capWith != defaultTestMetrics.SpaceMicro {
		t.Fatalf("mounted empty trailing cap diff = %v, want %v", capWithout-capWith, defaultTestMetrics.SpaceMicro)
	}
}

func TestCompressWidthBeforeMeasurement(t *testing.T) {
	for _, limit := range []float32{12, 32, 33, 0, float32(math.NaN()), float32(math.Inf(1))} {
		o := StripOptions{MaxTabWidth: limit}
		before := CompressTabWidth(0, 2, o, defaultTestMetrics, false)
		after := CompressTabWidth(600, 2, o, defaultTestMetrics, true)
		if before < 32 || before != after {
			t.Errorf("limit %v: before %v after %v", limit, before, after)
		}
	}
}

func TestDecorationRejectsOverflow(t *testing.T) {
	const m = math.MaxFloat32
	check := func(r Rect, ok bool) {
		t.Helper()
		if ok || r != (Rect{}) {
			t.Errorf("overflow returned %v,%t", r, ok)
		}
	}
	r := Rect{X: m, W: m, H: 36}
	check(AttentionDotRect(r, false))
	check(DeckAddDividerRect(r, 4, 12, true))
	check(DeckTabDividerRect(r, 4, false))
	r = Rect{X: -m, W: 80, H: 36}
	check(DeckAddDividerRect(r, m, 12, false))
	check(DeckTabDividerRect(r, m, true))
	r = Rect{Y: m, W: 80, H: m}
	check(DeckAddDividerRect(r, 4, 12, false))
	check(DeckTabDividerRect(r, 4, true))
}
