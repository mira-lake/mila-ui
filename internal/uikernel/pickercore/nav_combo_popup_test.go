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

	if FirstEnabledIndex(nil, indices) != -1 || FirstEnabledID(nil, indices) != "" {
		t.Fatal("nil catalog should return no enabled item")
	}
	if got := FirstEnabledIndex(opts, indices); got != 1 {
		t.Fatalf("FirstEnabledIndex = %d, want 1", got)
	}
	if got := FirstEnabledID(opts, indices); got != "a" {
		t.Fatalf("FirstEnabledID = %q, want a", got)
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

	// StepHighlight & StepHighlightRepeat.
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
	if got := StepHighlightRepeat(opts, indices, 1, 0); got != 1 {
		t.Fatalf("repeat 0 = %d", got)
	}
	if got := StepHighlightRepeat(opts, indices, 1, 2); got != 4 {
		t.Fatalf("repeat +2 = %d, want 4", got)
	}
	if got := StepHighlightRepeat(opts, indices, 6, -3); got != 1 {
		t.Fatalf("repeat -3 = %d, want 1", got)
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

func TestPopupGeometryAndPointerMoved(t *testing.T) {
	if !PointerMoved(1, 0, 0, 0, 0) || PointerMoved(1, 2, 1, 2, 0) {
		t.Fatal("zero tolerance PointerMoved mismatch")
	}
	if PointerMoved(1.0001, 2, 1, 2, 1e-3) || !PointerMoved(1.01, 2, 1, 2, 1e-3) {
		t.Fatal("tolerance PointerMoved mismatch")
	}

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

func TestComboStateMachine(t *testing.T) {
	opts := OptionSlice{
		{ID: "alpha", Label: "Alpha"},
		{ID: "locked", Label: "Beta Locked", Disabled: true},
		{ID: "locked", Label: "Beta Duplicate", Disabled: false},
		{ID: "beta", Label: "Beta"},
		{ID: "plus", Label: "Beta Plus"},
	}
	unique := []int{0, 1, 3, 4}

	var st ComboState
	// Composing Enter sets SubmitKeepEditing without consuming.
	if consume, inv := st.HandleEnterKey(true, "Be", "Be", false, true); consume || inv {
		t.Fatal("composing Enter should not consume or invalidate")
	}
	dec := st.BeginFrame("Be", true, true, true, false)
	if dec.Mode != SubmitKeepEditing || !dec.Reopen || !dec.FilterActive {
		t.Fatalf("composing BeginFrame = %+v", dec)
	}
	if res := ResolveComboSubmit(dec.Mode, "beta", "beta", "alpha", true, true, false); res.Chosen {
		t.Fatalf("SubmitKeepEditing should not choose: %+v", res)
	}

	// Same-batch edit ahead of rendered query -> SubmitConfirmFiltered.
	if consume, inv := st.HandleEnterKey(false, "Be", "", false, true); !consume || !inv {
		t.Fatal("ahead-of-query Enter should consume and invalidate")
	}
	dec = st.BeginFrame("Be", false, false, false, false)
	if dec.Mode != SubmitConfirmFiltered || !dec.Reopen || !dec.FilterActive {
		t.Fatalf("same-batch filtered BeginFrame = %+v", dec)
	}
	if res := ResolveComboSubmit(dec.Mode, "", "beta", "", false, false, false); !res.Chosen || res.ID != "beta" || !res.ShouldClose {
		t.Fatalf("SubmitConfirmFiltered = %+v", res)
	}
	if res := ResolveComboSubmit(SubmitConfirmFiltered, "", "", "", false, false, false); res.Chosen {
		t.Fatalf("empty SubmitConfirmFiltered should not choose: %+v", res)
	}

	// Multi-select keepOpen Enter -> SubmitConfirmKeepOpen.
	st.ClearFilterOnReopen()
	if consume, inv := st.HandleEnterKey(false, "Be", "Be", true, true); !consume || !inv {
		t.Fatal("keepOpen Enter should consume and invalidate")
	}
	dec = st.BeginFrame("Be", true, true, false, false)
	if dec.Mode != SubmitConfirmKeepOpen {
		t.Fatalf("keepOpen mode = %d, want SubmitConfirmKeepOpen", dec.Mode)
	}
	if res := ResolveComboSubmit(dec.Mode, "", "beta", "", false, true, true); !res.Chosen || res.ID != "beta" || res.ShouldClose {
		t.Fatalf("SubmitConfirmKeepOpen with filtering = %+v", res)
	}
	if res := ResolveComboSubmit(SubmitConfirmKeepOpen, "", "beta", "", false, false, true); res.Chosen {
		t.Fatalf("SubmitConfirmKeepOpen without highlight or filtering should not choose: %+v", res)
	}

	// Query changed externally between builds with native choice -> SubmitConfirmFiltered.
	dec = st.BeginFrame("Pl", true, false, true, false)
	if dec.Mode != SubmitConfirmFiltered || !dec.Reopen {
		t.Fatalf("external query change = %+v", dec)
	}
	dec = st.BeginFrame("Pl", true, false, false, true)
	if dec.Mode != SubmitConfirmFiltered {
		t.Fatalf("filterOnReopen native submitted = %+v", dec)
	}

	// Default native Enter path.
	if consume, inv := st.HandleEnterKey(false, "Pl", "Pl", false, true); consume || inv {
		t.Fatal("default native Enter should not consume")
	}
	dec = st.BeginFrame("Pl", false, false, false, false)
	if dec.Mode != SubmitNative || dec.FilterActive {
		t.Fatalf("closed native BeginFrame = %+v", dec)
	}
	if res := ResolveComboSubmit(SubmitNative, "", "", "plus", true, false, false); !res.Chosen || res.ID != "plus" {
		t.Fatalf("SubmitNative = %+v", res)
	}
	if res := ResolveComboSubmit(SubmitNative, "", "", "", false, false, false); res.Chosen {
		t.Fatalf("SubmitNative unchosen = %+v", res)
	}

	// Pinned multi-select navigation, hover transfer, pointer movement, and clear on non-empty query.
	if st.RecordPinnedArrow(true, true, false, 1) {
		t.Fatal("unpinned arrow should not invalidate")
	}
	st.PinAfterToggle("alpha", true, 10, 10)
	if st.PinnedID() != "alpha" || !st.PinnedScroll() {
		t.Fatalf("PinAfterToggle state = %q %v", st.PinnedID(), st.PinnedScroll())
	}
	st.ClearPinnedScroll()
	if !st.RecordPinnedArrow(true, true, false, 1) || !st.RecordPinnedArrow(true, true, false, 1) || !st.RecordPinnedArrow(true, true, false, -1) {
		t.Fatal("pinned arrows should invalidate")
	}
	steps := st.TakePinnedStep()
	if steps != 1 {
		t.Fatalf("TakePinnedStep = %d, want 1", steps)
	}
	if moved := st.SyncPin(opts, unique, false, true, true, 10, 10, steps); moved {
		t.Fatal("stationary pointer reported moved")
	}
	if st.PinnedID() != "beta" || !st.PinnedScroll() {
		t.Fatalf("SyncPin stepped across disabled = %q scroll=%v, want beta true", st.PinnedID(), st.PinnedScroll())
	}
	if moved := st.SyncPin(opts, unique, false, true, true, 25, 10, 0); !moved {
		t.Fatal("moved pointer did not report moved")
	}
	if !st.HoverPinned("plus") || st.HoverPinned("plus") || st.PinnedID() != "plus" {
		t.Fatalf("HoverPinned = %q", st.PinnedID())
	}
	st.SyncPin(opts, unique, true, true, true, 25, 10, 0)
	if st.PinnedID() != "" {
		t.Fatalf("non-empty query kept pin %q", st.PinnedID())
	}
	st.PinAfterToggle("locked", false, 0, 0)
	st.SyncPin(opts, unique, false, false, false, 0, 0, 0)
	if st.PinnedID() != "" {
		t.Fatalf("disabled pinned ID was not cleared: %q", st.PinnedID())
	}

	// Deferred confirmation handoff and Reset.
	st.SetConfirmed("beta")
	if id, ok := st.TakeConfirmed(); !ok || id != "beta" {
		t.Fatalf("TakeConfirmed = %q %v", id, ok)
	}
	if id, ok := st.TakeConfirmed(); ok || id != "" {
		t.Fatalf("second TakeConfirmed = %q %v", id, ok)
	}
	st.SetConfirmed("alpha")
	st.Reset()
	if _, ok := st.TakeConfirmed(); ok {
		t.Fatal("Reset did not clear confirmed ID")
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

	if !st.Open(opts, unique, "b", "", true, 10, 20) || st.Open(opts, unique, "a", "", false, 0, 0) {
		t.Fatal("Open transition mismatch")
	}
	if !st.IsOpen() || st.ActiveID() != "b" || !st.ScrollToHighlight() {
		t.Fatalf("opened state = open:%v active:%q scroll:%v", st.IsOpen(), st.ActiveID(), st.ScrollToHighlight())
	}
	st.ClearScrollToHighlight()
	if st.ScrollToHighlight() {
		t.Fatal("ClearScrollToHighlight did not clear flag")
	}

	if st.TrackPointer(true, true, 10, 20) {
		t.Fatal("stationary pointer moved")
	}
	if !st.TrackPointer(true, true, 15, 20) {
		t.Fatal("moved pointer did not register")
	}

	if hl := st.SyncFilter(opts, unique, ""); hl != 2 {
		t.Fatalf("SyncFilter unchanged = %d, want 2", hl)
	}
	filtered := []int{1, 2}
	if hl := st.SyncFilter(opts, filtered, "Beta"); hl != 1 || st.ActiveID() != "b" || !st.ScrollToHighlight() {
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
	if st.ActiveID() != "b" || !st.ScrollToHighlight() {
		t.Fatalf("ConfirmMulti active=%q scroll=%v", st.ActiveID(), st.ScrollToHighlight())
	}
	st.ResetAfterClearQuery(opts, unique)
	if st.ActiveID() != "a" {
		t.Fatalf("ResetAfterClearQuery active=%q, want a", st.ActiveID())
	}

	st.SetHadPopupFocus(true)
	if st.ShouldDismissOnBlur(true, false) || st.ShouldDismissOnBlur(false, true) || !st.ShouldDismissOnBlur(false, false) {
		t.Fatal("ShouldDismissOnBlur mismatch")
	}

	if !st.Close() || st.IsOpen() || st.ActiveID() != "" {
		t.Fatal("Close did not reset state")
	}
	if !st.Open(opts, unique, "", "", false, 0, 0) || st.ActiveID() != "a" {
		t.Fatal("reopen without pointer failed")
	}
}
