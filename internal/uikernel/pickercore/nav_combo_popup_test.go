package pickercore

import (
	"math"
	"testing"
)

func TestHighlightNavigation(t *testing.T) {
	opts := OptionSlice{
		{ID: "d0", Label: "Disabled 0", Group: "G1", Disabled: true},
		{ID: "a", Label: "Alpha", Group: "G1"},
		{ID: "d1", Label: "Disabled 1", Group: "G1", Disabled: true},
		{ID: "b", Label: "Beta", Group: "G2"},
		{ID: "c", Label: "Gamma", Group: "G2"},
		{ID: "d2", Label: "Disabled 2", Group: "G2", Disabled: true},
		{ID: "e", Label: "Epsilon", Group: "G3"},
	}
	indices := []int{0, 1, 2, 3, 4, 5, 6}

	if FirstEnabledIndex(nil, indices) != -1 {
		t.Fatal("nil catalog should return no enabled item")
	}
	if got := FirstEnabledIndex(opts, indices); got != 1 {
		t.Fatalf("FirstEnabledIndex = %d, want 1", got)
	}
	if got := InitialHighlightID(opts, indices, "", Query{}); got != "a" {
		t.Fatalf("InitialHighlightID without selection = %q, want a", got)
	}
	if got := IndexByEnabledID(opts, indices, "d0"); got != -1 {
		t.Fatalf("disabled option matched at %d", got)
	}
	if got := IndexByEnabledID(opts, indices, ""); got != -1 {
		t.Fatalf("empty ID matched at %d", got)
	}
	if got := IndexByEnabledID(opts, indices, "b"); got != 3 {
		t.Fatalf("IndexByEnabledID(b) = %d, want 3", got)
	}

	// InitialHighlightID prefers enabled matching selection, else first matching enabled.
	if got := InitialHighlightID(nil, indices, "b", Query{}); got != "" {
		t.Fatalf("nil catalog initial highlight = %q", got)
	}
	if got := InitialHighlightID(opts, indices, "b", Query{}); got != "b" {
		t.Fatalf("InitialHighlightID(b) = %q, want b", got)
	}
	if got := InitialHighlightID(opts, indices, "d0", Query{}); got != "a" {
		t.Fatalf("InitialHighlightID(disabled) = %q, want a", got)
	}
	if got := InitialHighlightID(opts, indices, "b", CompileQuery("gamma")); got != "c" {
		t.Fatalf("InitialHighlightID(filtered) = %q, want c", got)
	}

	if got := StepHighlight(opts, nil, -1, 1); got != -1 {
		t.Fatalf("empty step = %d", got)
	}
	if got := StepHighlight(opts, indices, 3, 0); got != 3 {
		t.Fatalf("zero delta step = %d", got)
	}
	if got := StepHighlight(opts, indices, -1, 1); got != 1 {
		t.Fatalf("step from -1 forward = %d, want 1", got)
	}
	if got := StepHighlight(opts, indices, -1, -1); got != 6 {
		t.Fatalf("step from -1 backward = %d, want 6", got)
	}
	if got := StepHighlight(opts, indices, 1, 1); got != 3 {
		t.Fatalf("step across disabled forward = %d, want 3", got)
	}
	if got := StepHighlight(opts, indices, 6, 1); got != 6 {
		t.Fatalf("step past end = %d, want 6", got)
	}

	// NavigateHighlight covers all 6 actions + bounds + page sizes.
	if got := NavigateHighlight(opts, nil, -1, NavNext, 5); got != -1 {
		t.Fatalf("empty navigate = %d", got)
	}
	if got := NavigateHighlight(opts, indices, -1, NavFirst, 0); got != 1 {
		t.Fatalf("NavFirst = %d, want 1", got)
	}
	if got := NavigateHighlight(opts, indices, -1, NavLast, 2); got != 6 {
		t.Fatalf("NavLast = %d, want 6", got)
	}
	if got := NavigateHighlight(opts, indices, -1, NavPageDown, 3); got != 1 {
		t.Fatalf("NavPageDown from -1 = %d, want 1", got)
	}
	if got := NavigateHighlight(opts, indices, -1, NavPageUp, 3); got != 6 {
		t.Fatalf("NavPageUp from -1 = %d, want 6", got)
	}
	if got := NavigateHighlight(opts, indices, 1, NavPageDown, 4); got != 4 {
		t.Fatalf("NavPageDown skipping d2 = %d, want 4", got)
	}
	if got := NavigateHighlight(opts, indices, 1, NavPageDown, 1); got != 3 {
		t.Fatalf("NavPageDown onto disabled = %d, want 3", got)
	}
	if got := NavigateHighlight(opts, indices, 6, NavPageUp, 1); got != 4 {
		t.Fatalf("NavPageUp onto disabled = %d, want 4", got)
	}
	if got := NavigateHighlight(opts, indices, 6, NavPageUp, 4); got != 3 {
		t.Fatalf("NavPageUp stride 4 = %d, want 3", got)
	}
	if got := NavigateHighlight(opts, indices, 3, NavAction(99), 2); got != 3 {
		t.Fatalf("unknown NavAction = %d, want 3", got)
	}

	allDisabled := OptionSlice{{ID: "x", Disabled: true}}
	if NavigateHighlight(allDisabled, []int{0}, -1, NavLast, 2) != -1 {
		t.Fatal("all-disabled NavLast should return -1")
	}
}

func TestPopupGeometry(t *testing.T) {
	room := PopupRoom(400, 0, 0, 0, 4, 1, 12, 4, 280, PlacementAuto)
	if room != 280 {
		t.Fatalf("zero-anchor room = %v, want 280", room)
	}
	if got := PopupRoom(400, 200, 100, 32, 4, 1, 12, 4, 280, PlacementAboveStart); got != 174 {
		t.Fatalf("above room = %v, want 174", got)
	}
	if got := PopupRoom(400, 40, 100, 32, 4, 1, 12, 4, 280, PlacementAboveEnd); got != 280 {
		t.Fatalf("above flip-to-down room = %v, want 280", got)
	}
	if got := PopupRoom(400, 100, 100, 32, 4, 1, 12, 4, 280, PlacementBelowStart); got != 242 {
		t.Fatalf("below room = %v, want 242", got)
	}
	if got := PopupRoom(400, 340, 100, 32, 4, 1, 12, 4, 280, PlacementBelowEnd); got != 280 {
		t.Fatalf("below flip-to-up room = %v, want 280", got)
	}
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	if got := PopupRoom(nan, inf, 100, 32, 4, 1, 12, 4, 280, PlacementAuto); got != 1 {
		t.Fatalf("non-finite PopupRoom = %v, want 1", got)
	}

	if got := PopupWidth(400, 120, 220, 160, 12); got != 220 {
		t.Fatalf("explicit PopupWidth = %v, want 220", got)
	}
	if got := PopupWidth(200, 120, 0, 280, 12); got != 176 {
		t.Fatalf("clamped PopupWidth = %v, want 176", got)
	}
	if got := TreePopupRoom(300, 40, 32, 4, 5, 4, 1, 280); got != 209 {
		t.Fatalf("TreePopupRoom = %v, want 209", got)
	}

	if TreeMultiTagHeight(0, 24, 4, 4) != 0 || TreeMultiTagHeight(1, 24, 4, 4) != 32 || TreeMultiTagHeight(2, 24, 4, 4) != 60 {
		t.Fatal("TreeMultiTagHeight mismatch")
	}
	if h, fits := TreeMultiPopupBudget(0, 200, 36, 24, 4, 4, 6, 1); h != 0 || fits {
		t.Fatalf("zero budget = %v %v", h, fits)
	}
	if h, fits := TreeMultiPopupBudget(1, 200, 36, 24, 4, 4, 6, 1); h != 32 || !fits {
		t.Fatalf("single budget = %v %v", h, fits)
	}
	if h, fits := TreeMultiPopupBudget(4, 200, 36, 24, 4, 4, 6, 1); h != 60 || !fits {
		t.Fatalf("two-row budget = %v %v", h, fits)
	}
	if h, fits := TreeMultiPopupBudget(4, 90, 36, 24, 4, 4, 6, 1); h != 32 || !fits {
		t.Fatalf("short budget fallback to 1 row = %v %v", h, fits)
	}
	if h, fits := TreeMultiPopupBudget(4, 50, 36, 24, 4, 4, 6, 1); h != 32 || fits {
		t.Fatalf("very short budget = %v %v", h, fits)
	}
}

func TestPopupSearchStateLifecycle(t *testing.T) {
	opts := OptionSlice{
		{ID: "a", Label: "Alpha"},
		{ID: "locked", Label: "Beta Locked", Disabled: true},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}
	unique := []int{0, 1, 2, 3}
	var st PopupSearchState
	if st.IsOpen() || st.Close() {
		t.Fatal("closed state reported open")
	}
	if st.Hover("a") {
		t.Fatal("Hover while closed should return false")
	}
	st.ResetAfterClearQuery(opts, unique)
	st.ConfirmMulti("a")
	if st.ActiveID() != "" {
		t.Fatalf("closed guards set activeID=%q", st.ActiveID())
	}

	if !st.Open(opts, unique, "b", "") || st.Open(opts, unique, "a", "") {
		t.Fatal("Open transition mismatch")
	}
	if !st.IsOpen() || st.ActiveID() != "b" {
		t.Fatalf("opened state = open:%v active:%q", st.IsOpen(), st.ActiveID())
	}

	if hl := st.SyncFilter(opts, unique, ""); hl != 2 {
		t.Fatalf("SyncFilter unchanged = %d, want 2", hl)
	}
	filtered := []int{1, 2}
	if hl := st.SyncFilter(opts, filtered, "Beta"); hl != 1 || st.ActiveID() != "b" {
		t.Fatalf("SyncFilter changed = %d active=%q", hl, st.ActiveID())
	}
	if hl := st.SyncFilter(opts, []int{1}, "Locked"); hl != -1 || st.ActiveID() != "" {
		t.Fatalf("SyncFilter disabled-only = %d active=%q", hl, st.ActiveID())
	}

	hl := st.SyncFilter(opts, unique, "")
	hl = st.Step(opts, unique, hl, NavNext, 1)
	if hl != 2 || st.ActiveID() != "b" {
		t.Fatalf("Step NavNext across disabled = %d %q", hl, st.ActiveID())
	}
	if st.Step(opts, nil, -1, NavNext, 1) != -1 {
		t.Fatal("Step on empty slice should return -1")
	}
	if !st.Hover("c") || st.Hover("c") || st.Hover("") || st.ActiveID() != "c" {
		t.Fatalf("Hover activeID = %q", st.ActiveID())
	}

	st.ConfirmMulti("b")
	if st.ActiveID() != "b" {
		t.Fatalf("ConfirmMulti active=%q", st.ActiveID())
	}
	st.ResetAfterClearQuery(opts, unique)
	if st.ActiveID() != "a" {
		t.Fatalf("ResetAfterClearQuery active=%q, want a", st.ActiveID())
	}

	if !st.Close() || st.IsOpen() || st.ActiveID() != "" {
		t.Fatal("Close did not reset state")
	}
	if !st.Open(opts, unique, "", "") || st.ActiveID() != "a" {
		t.Fatal("reopen failed")
	}
}

func TestTreePopupRoomSanitizesNonFiniteAndClampsToViewport(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))

	// Non-finite layout parameters must not leak NaN/Inf.
	if got := TreePopupRoom(600, 100, 32, nan, 4, 4, 1, 300); math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) {
		t.Fatalf("TreePopupRoom with NaN edge leaked %v", got)
	}
	if got := TreePopupRoom(600, 100, 32, 8, nan, 4, 1, 300); math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) {
		t.Fatalf("TreePopupRoom with NaN gap leaked %v", got)
	}
	if got := TreePopupRoom(600, 100, 32, 8, 4, 4, 1, nan); math.IsNaN(float64(got)) || got != 1 {
		t.Fatalf("TreePopupRoom with NaN maxHeight = %v, want 1", got)
	}
	if got := TreePopupRoom(600, 100, 32, 8, 4, 4, 1, inf); math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) {
		t.Fatalf("TreePopupRoom with Inf maxHeight leaked %v", got)
	}

	// Off-screen anchor above or below viewport must not exceed viewport height budget.
	// viewportH=400, edge=8 -> maxPanel=384, chrome=2*(4+1)=10 -> inner room <= 374.
	if got := TreePopupRoom(400, -200, 32, 8, 4, 4, 1, 1000); got > 374 {
		t.Fatalf("TreePopupRoom(anchorY=-200) = %v, exceeds viewport budget 374", got)
	}
	if got := TreePopupRoom(400, 900, 32, 8, 4, 4, 1, 1000); got > 374 {
		t.Fatalf("TreePopupRoom(anchorY=900) = %v, exceeds viewport budget 374", got)
	}
}

func TestPopupSearchAsyncArrivalRestoresHighlightWithoutQueryChange(t *testing.T) {
	opts := OptionSlice{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}

	t.Run("open-empty-then-choices-arrive", func(t *testing.T) {
		var st PopupSearchState
		st.Open(nil, nil, "", "")
		if st.ActiveID() != "" {
			t.Fatalf("expected empty activeID on empty open, got %q", st.ActiveID())
		}
		if pos := st.SyncFilter(opts, []int{0, 1}, ""); pos != 0 || st.ActiveID() != "a" {
			t.Fatalf("SyncFilter after async arrival = (%d, %q), want (0, %q)", pos, st.ActiveID(), "a")
		}
	})

	t.Run("open-empty-preserves-initial-selected-preference", func(t *testing.T) {
		var st PopupSearchState
		st.Open(nil, nil, "b", "")
		if pos := st.SyncFilter(opts, []int{0, 1}, ""); pos != 1 || st.ActiveID() != "b" {
			t.Fatalf("SyncFilter after async arrival with selectedID=b = (%d, %q), want (1, %q)", pos, st.ActiveID(), "b")
		}
	})

	t.Run("remote-search-no-match-then-matching-choices-arrive", func(t *testing.T) {
		var st PopupSearchState
		st.Open(opts, []int{0, 1}, "", "")
		if pos := st.SyncFilter(opts, nil, "gam"); pos != -1 || st.ActiveID() != "" {
			t.Fatalf("unmatched search = (%d, %q), want (-1, \"\")", pos, st.ActiveID())
		}
		remote := OptionSlice{{ID: "g", Label: "Gamma"}}
		if pos := st.SyncFilter(remote, []int{0}, "gam"); pos != 0 || st.ActiveID() != "g" {
			t.Fatalf("SyncFilter after remote search arrival = (%d, %q), want (0, %q)", pos, st.ActiveID(), "g")
		}
	})

	t.Run("disabled-active-option-still-clears-without-jumping", func(t *testing.T) {
		live := OptionSlice{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}
		var st PopupSearchState
		st.Open(live, []int{0, 1}, "b", "")
		if st.ActiveID() != "b" {
			t.Fatalf("initial active = %q, want b", st.ActiveID())
		}
		live[1].Disabled = true
		if pos := st.SyncFilter(live, []int{0, 1}, ""); pos != -1 || st.ActiveID() != "" {
			t.Fatalf("disabling active item jumped unexpectedly: (%d, %q)", pos, st.ActiveID())
		}
		if pos := st.SyncFilter(live, []int{0, 1}, ""); pos != -1 || st.ActiveID() != "" {
			t.Fatalf("subsequent sync jumped after active disabled: (%d, %q)", pos, st.ActiveID())
		}
	})
}

func TestPopupSearchStepAndNavigateHighlightDisabledBounds(t *testing.T) {
	allDis := OptionSlice{
		{ID: "d0", Label: "D0", Disabled: true},
		{ID: "d1", Label: "D1", Disabled: true},
	}
	indices := []int{0, 1}

	var st PopupSearchState
	st.Open(allDis, indices, "", "")
	if pos := st.Step(allDis, indices, 0, NavNext, 1); pos != -1 || st.ActiveID() != "" {
		t.Fatalf("Step on disabled hlIdx polluted state: pos=%d activeID=%q", pos, st.ActiveID())
	}

	for _, action := range []NavAction{NavNext, NavPrev, NavFirst, NavLast, NavPageDown, NavPageUp} {
		if got := NavigateHighlight(allDis, indices, -2, action, 1); got != -1 {
			t.Fatalf("NavigateHighlight(from=-2, %v) on all-disabled = %d, want -1", action, got)
		}
	}

	// Verify NavPageDown/NavPageUp do not rescan a disabled page twice.
	pageOpts := OptionSlice{
		{ID: "0"},
		{ID: "1", Disabled: true},
		{ID: "2", Disabled: true},
		{ID: "3", Disabled: true},
		{ID: "4"},
	}
	pageIdx := []int{0, 1, 2, 3, 4}
	c := &countedOptions{OptionSlice: pageOpts}
	if got := NavigateHighlight(c, pageIdx, 0, NavPageDown, 3); got != 4 {
		t.Fatalf("NavPageDown past disabled page = %d, want 4", got)
	}
	if c.reads > 4 {
		t.Fatalf("NavPageDown rescanned disabled page: %d reads, want <= 4", c.reads)
	}
	c.reads = 0
	if got := NavigateHighlight(c, pageIdx, 4, NavPageUp, 3); got != 0 {
		t.Fatalf("NavPageUp past disabled page = %d, want 0", got)
	}
	if c.reads > 4 {
		t.Fatalf("NavPageUp rescanned disabled page: %d reads, want <= 4", c.reads)
	}
}
