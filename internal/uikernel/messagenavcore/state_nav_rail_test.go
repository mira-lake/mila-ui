package messagenavcore

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestStateInspectSelectionAndFocus(t *testing.T) {
	entries := testEntries{
		{ID: "t1", Label: "First", Round: 1},
		{ID: "t2", Label: "Second", Round: 2},
		{ID: "t3", Label: "Third", Round: 3},
	}
	var s State
	s.BeginDirectoryMount(true)
	if !s.Mounted || !s.CenterActive {
		t.Fatal("BeginDirectoryMount(true) should set Mounted and CenterActive")
	}
	// Second call is idempotent.
	s.CenterActive = false
	s.BeginDirectoryMount(true)
	if s.CenterActive {
		t.Fatal("second BeginDirectoryMount should not re-enable CenterActive")
	}

	// SyncQuery normalizes and detects changes.
	if q, ch := s.SyncQuery(true, "  Hello  "); q != "hello" || !ch {
		t.Fatalf("SyncQuery = (%q, %v)", q, ch)
	}
	if q, ch := s.SyncQuery(true, "HELLO"); q != "hello" || ch {
		t.Fatalf("SyncQuery repeat = (%q, %v)", q, ch)
	}
	if q, ch := s.SyncQuery(false, "HELLO"); q != "" || !ch {
		t.Fatalf("SyncQuery disabled = (%q, %v)", q, ch)
	}

	// Inspect with CenterActive scrolls to center.
	s.CenterActive = true
	if idx, cmd := s.Inspect(&entries, "t2"); idx != 1 || cmd != ScrollCenter || s.Cursor != 1 {
		t.Fatalf("Inspect center = (%d, %v, cursor=%d)", idx, cmd, s.Cursor)
	}
	// Steady active yields scrollNone.
	if idx, cmd := s.Inspect(&entries, "t2"); idx != 1 || cmd != scrollNone {
		t.Fatalf("Inspect steady = (%d, %v)", idx, cmd)
	}
	// Changed active yields ScrollIntoView.
	if idx, cmd := s.Inspect(&entries, "t3"); idx != 2 || cmd != ScrollIntoView {
		t.Fatalf("Inspect changed = (%d, %v)", idx, cmd)
	}
	// Empty active yields -1.
	if idx, cmd := s.Inspect(&entries, ""); idx != -1 || cmd != scrollNone {
		t.Fatalf("Inspect empty = (%d, %v)", idx, cmd)
	}

	// SelectMatchingByID and ChooseCursor.
	if id, ok := s.SelectMatchingByID(&entries, "t2", "", false, false, false); !ok || id != "t2" || s.Cursor != 1 || s.Inspected != "t2" {
		t.Fatalf("SelectMatchingByID = (%q, %v, cursor=%d)", id, ok, s.Cursor)
	}
	if _, ok := s.SelectMatchingByID(&entries, "missing", "", false, false, false); ok {
		t.Fatal("SelectMatchingByID accepted missing ID")
	}
	if _, ok := s.SelectMatchingByID(nil, "t2", "", false, false, false); ok {
		t.Fatal("SelectMatchingByID accepted nil catalog")
	}
	// Reorder entries: Inspect relocates Cursor to match Inspected ("t2").
	entries[0], entries[1] = entries[1], entries[0]
	s.Inspect(&entries, "t3")
	if s.Cursor != 0 {
		t.Fatalf("Inspect did not relocate Inspected cursor: got %d, want 0", s.Cursor)
	}
	if id, ok := s.ChooseCursor(&entries, &entries, "", false, false, false); !ok || id != "t2" {
		t.Fatalf("ChooseCursor = (%q, %v)", id, ok)
	}
	s.Cursor = 99
	if _, ok := s.ChooseCursor(&entries, &entries, "", false, false, false); ok {
		t.Fatal("ChooseCursor accepted out-of-range cursor")
	}

	// SearchEnter.
	if _, _, ok := s.SearchEnter(nil, &entries, "a", false, false, false); ok {
		t.Fatal("SearchEnter accepted nil catalog")
	}
	s.Cursor = 2
	if id, cur, ok := s.SearchEnter(&entries, &entries, "", false, false, false); !ok || cur != 2 || id != "t3" {
		t.Fatalf("SearchEnter empty query = (%q, %d, %v)", id, cur, ok)
	}
	if id, cur, ok := s.SearchEnter(&entries, &entries, "second", false, false, false); !ok || cur != 0 || id != "t2" {
		t.Fatalf("SearchEnter non-empty query = (%q, %d, %v)", id, cur, ok)
	}
	s.Cursor = -1
	if id, cur, ok := s.SearchEnter(&entries, &entries, "", false, false, false); !ok || cur != 0 || id != "t2" {
		t.Fatalf("SearchEnter negative cursor = (%q, %d, %v)", id, cur, ok)
	}

	// Filtered live-source re-validation across swap, delete, unmatch, and reverted!
	filteredSrc := testEntries{
		{ID: "a", Label: "Alpha match", Kind: KindChapter, Round: 1},
		{ID: "b", Label: "Beta unrelated", Kind: KindTurn, Round: 2},
	}
	var fs State
	fs.Directory.Apply(&filteredSrc, "alpha", true, true)
	// Swap A and B in live full source after build snapshot captured A at row 0.
	filteredSrc[0], filteredSrc[1] = filteredSrc[1], filteredSrc[0]
	if id, cur, ok := fs.SearchEnter(&fs.Directory, &filteredSrc, "alpha", true, true, false); !ok || id != "a" || cur != 0 {
		t.Fatalf("SearchEnter after filtered swap = (%q, %d, %v), want (a, 0, true)", id, cur, ok)
	}
	if id, ok := fs.SelectMatchingByID(&filteredSrc, "a", "alpha", true, true, false); !ok || id != "a" {
		t.Fatalf("SelectMatchingByID after filtered swap = (%q, %v)", id, ok)
	}
	// Marking A reverted while excludeReverted=true rejects dispatch.
	filteredSrc[1].Reverted = true
	if _, _, ok := fs.SearchEnter(&fs.Directory, &filteredSrc, "alpha", true, true, true); ok {
		t.Fatal("SearchEnter accepted newly reverted entry with excludeReverted=true")
	}
	// Mutating A so it no longer matches query rejects dispatch.
	filteredSrc[1].Reverted = false
	filteredSrc[1].Label = "No longer matches"
	if _, _, ok := fs.SearchEnter(&fs.Directory, &filteredSrc, "alpha", true, true, false); ok {
		t.Fatal("SearchEnter accepted entry that stopped matching query")
	}
	// Numbered exact round re-validation.
	filteredSrc[1].Round = 9
	if _, ok := fs.SelectMatchingByID(&filteredSrc, "a", "#1", true, false, false); ok {
		t.Fatal("SelectMatchingByID accepted entry whose round changed")
	}

	// Unique empty-string ID: click/SelectMatchingByID and keyboard ChooseCursor
	// match "" while Inspect keeps active == "" as no active anchor (-1).
	emptyIDEntries := testEntries{{ID: "", Label: "Root"}, {ID: "n1", Label: "Next"}}
	var es State
	if idx, cmd := es.Inspect(&emptyIDEntries, ""); idx != -1 || cmd != scrollNone {
		t.Fatalf("Inspect empty active = (%d, %v), want (-1, scrollNone)", idx, cmd)
	}
	if id, ok := es.SelectMatchingByID(&emptyIDEntries, "", "", false, false, false); !ok || id != "" || es.Cursor != 0 {
		t.Fatalf("SelectMatchingByID empty ID = (%q, %v, cursor=%d)", id, ok, es.Cursor)
	}
	// Subsequent Inspect with empty active preserves cursor on inspected "" entry!
	if idx, _ := es.Inspect(&emptyIDEntries, ""); idx != -1 || es.Cursor != 0 {
		t.Fatalf("Inspect after selecting empty ID = (active=%d, cursor=%d), want (-1, 0)", idx, es.Cursor)
	}
	if id, ok := es.ChooseCursor(&emptyIDEntries, &emptyIDEntries, "", false, false, false); !ok || id != "" {
		t.Fatalf("ChooseCursor empty ID = (%q, %v)", id, ok)
	}

	// Rail focus arbitration.
	s.PointerFocus = true
	if !s.RestoreKeyboardFocus() || s.PointerFocus || !s.KeyboardFocus {
		t.Fatal("RestoreKeyboardFocus failed")
	}
	if s.RestoreKeyboardFocus() {
		t.Fatal("second RestoreKeyboardFocus should report false")
	}
	if !s.ShouldShowNativeFocusRing(true) || s.ShouldShowNativeFocusRing(false) {
		t.Fatal("ShouldShowNativeFocusRing mismatch")
	}
	if !s.ShouldApplyKeyboardFocusRing(true, false) || s.ShouldApplyKeyboardFocusRing(true, true) {
		t.Fatal("ShouldApplyKeyboardFocusRing mismatch")
	}
	s.SyncListFocus(false)
	if s.PointerFocus || s.KeyboardFocus {
		t.Fatal("SyncListFocus(false) did not clear markers")
	}

	// ResetDirectory clears state.
	s.ResetDirectory()
	if s.Mounted || s.CenterActive {
		t.Fatal("ResetDirectory did not clear mount state")
	}
}

func TestPreviewStateMachine(t *testing.T) {
	var s State
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	e1 := Entry{ID: "t1", Label: "First"}
	e2 := Entry{ID: "t2", Label: "Second"}
	openDelay := 70 * time.Millisecond
	closeDelay := 80 * time.Millisecond
	warmWindow := 320 * time.Millisecond

	// Cold hover starts dwell and requests wakeup.
	d := s.StepPreview(PreviewInput{Now: t0, OpenDelay: openDelay, CloseDelay: closeDelay, WarmWindow: warmWindow, HasHover: true, HoverEntry: e1})
	if d.Mode != PreviewNone || d.Wait != openDelay || s.PreviewShowing {
		t.Fatalf("cold hover start = %+v, showing=%v", d, s.PreviewShowing)
	}
	// Halfway through dwell still waits.
	d = s.StepPreview(PreviewInput{Now: t0.Add(30 * time.Millisecond), OpenDelay: openDelay, CloseDelay: closeDelay, WarmWindow: warmWindow, HasHover: true, HoverEntry: e1})
	if d.Mode != PreviewNone || d.Wait != 40*time.Millisecond {
		t.Fatalf("cold hover mid = %+v", d)
	}
	// Dwell elapsed -> opens hover preview.
	tOpen := t0.Add(openDelay)
	d = s.StepPreview(PreviewInput{Now: tOpen, OpenDelay: openDelay, CloseDelay: closeDelay, WarmWindow: warmWindow, HasHover: true, HoverEntry: e1})
	if d.Mode != PreviewHover || d.Entry.ID != "t1" || !s.PreviewShowing {
		t.Fatalf("hover open = %+v, showing=%v", d, s.PreviewShowing)
	}
	// Pointer leaves -> leave grace holds for closeDelay.
	tLeave := tOpen.Add(10 * time.Millisecond)
	d = s.StepPreview(PreviewInput{Now: tLeave, OpenDelay: openDelay, CloseDelay: closeDelay, WarmWindow: warmWindow, HasGrace: true, GraceEntry: e1})
	if d.Mode != PreviewGrace || d.Entry.ID != "t1" || d.Wait != closeDelay || !s.PreviewShowing {
		t.Fatalf("leave grace start = %+v", d)
	}
	// Halfway through grace still holds.
	d = s.StepPreview(PreviewInput{Now: tLeave.Add(40 * time.Millisecond), OpenDelay: openDelay, CloseDelay: closeDelay, WarmWindow: warmWindow, HasGrace: true, GraceEntry: e1})
	if d.Mode != PreviewGrace || d.Wait != 40*time.Millisecond {
		t.Fatalf("leave grace mid = %+v", d)
	}
	// Past grace -> closes and records LastPreviewAt.
	tExpired := tLeave.Add(closeDelay)
	d = s.StepPreview(PreviewInput{Now: tExpired, OpenDelay: openDelay, CloseDelay: closeDelay, WarmWindow: warmWindow, HasGrace: true, GraceEntry: e1})
	if d.Mode != PreviewNone || s.PreviewShowing {
		t.Fatalf("leave grace expired = %+v, showing=%v", d, s.PreviewShowing)
	}
	// Re-hovering within WarmWindow opens immediately with zero wait.
	tWarm := tExpired.Add(100 * time.Millisecond)
	d = s.StepPreview(PreviewInput{Now: tWarm, OpenDelay: openDelay, CloseDelay: closeDelay, WarmWindow: warmWindow, HasHover: true, HoverEntry: e2})
	if d.Mode != PreviewHover || d.Entry.ID != "t2" || d.Wait != 0 {
		t.Fatalf("warm handoff = %+v", d)
	}
	// Keyboard preview overrides hover.
	d = s.StepPreview(PreviewInput{Now: tWarm.Add(10 * time.Millisecond), OpenDelay: openDelay, CloseDelay: closeDelay, WarmWindow: warmWindow, KeyboardActive: true, HasKB: true, KBEntry: e1, HasHover: true, HoverEntry: e2})
	if d.Mode != PreviewKeyboard || d.Entry.ID != "t1" {
		t.Fatalf("keyboard override = %+v", d)
	}
	// Suppress turns off showing preview.
	d = s.StepPreview(PreviewInput{Now: tWarm.Add(20 * time.Millisecond), Suppress: true})
	if d.Mode != PreviewNone || s.PreviewShowing {
		t.Fatalf("suppress = %+v, showing=%v", d, s.PreviewShowing)
	}
	// Zero CloseDelay expires grace immediately.
	s.PreviewShowing = true
	s.PreviewEntry = e1
	d = s.StepPreview(PreviewInput{Now: tWarm.Add(30 * time.Millisecond), CloseDelay: 0, HasGrace: true, GraceEntry: e1})
	if d.Mode != PreviewNone || s.PreviewShowing {
		t.Fatalf("zero closeDelay grace = %+v", d)
	}

	// Dismiss variants, Hover tracking, HandleRailClick, RetireRail.
	s.DismissRailPreview("t1", true)
	if s.DismissedHover != "t1" {
		t.Fatalf("DismissRailPreview(hoveredID) = %q", s.DismissedHover)
	}
	s.PreviewEntry = e2
	s.DismissRailPreview("", false)
	if s.DismissedHover != "t2" {
		t.Fatalf("DismissRailPreview(previewEntry) = %q", s.DismissedHover)
	}
	s.HoveredID = "t1"
	s.DismissRailPreview("", false)
	if s.DismissedHover != "t1" {
		t.Fatalf("DismissRailPreview(HoveredID) = %q", s.DismissedHover)
	}
	s.NoteHoveredID("t2")
	if s.DismissedHover != "" {
		t.Fatal("NoteHoveredID on new ID should clear DismissedHover")
	}
	s.DismissActivePreview("t2")
	if s.DismissedHover != "t2" {
		t.Fatal("DismissActivePreview did not set DismissedHover")
	}
	s.SyncHoverPresence(false)
	if s.DismissedHover != "" {
		t.Fatal("SyncHoverPresence(false) did not clear DismissedHover")
	}

	entries := testEntries{e1, e2}
	if navID, ok := s.HandleRailClick(&entries, "t2", false); !ok || navID != "t2" || !s.PointerFocus || s.KeyboardFocus || s.DismissedHover != "t2" {
		t.Fatalf("HandleRailClick = (%q, %v)", navID, ok)
	}
	s.RetireRail()
	if s.PointerFocus || s.Revealed != "" || s.RevealedIndex != -1 {
		t.Fatalf("RetireRail did not reset rail state: %+v", s)
	}
}

func TestNavigatorStateSummarySourcesAndGeometry(t *testing.T) {
	// Summary precedence: Error > Refreshing > Partial > Indexed > Full.
	if sp := ResolveSummary(3, 5, 6, false, false, ""); sp.Kind != SummaryFull || sp.Indexed != 3 || sp.TotalTurns != 5 || sp.SavedTurns != 6 {
		t.Fatalf("SummaryFull = %+v", sp)
	}
	if sp := ResolveSummary(3, -1, 6, false, false, ""); sp.Kind != SummaryIndexed {
		t.Fatalf("SummaryIndexed = %+v", sp)
	}
	if sp := ResolveSummary(3, 5, 6, true, false, ""); sp.Kind != SummaryPartial {
		t.Fatalf("SummaryPartial = %+v", sp)
	}
	if sp := ResolveSummary(3, 5, 6, true, true, ""); sp.Kind != SummaryRefreshing {
		t.Fatalf("SummaryRefreshing = %+v", sp)
	}
	if sp := ResolveSummary(3, 5, 6, true, true, "boom"); sp.Kind != SummaryError || sp.ErrorText != "boom" {
		t.Fatalf("SummaryError = %+v", sp)
	}

	// NavigatorState lifecycle.
	var nav NavigatorState
	open := true
	if !nav.BeginOpen() || nav.BeginOpen() {
		t.Fatal("BeginOpen transition mismatch")
	}
	nav.Dismiss(&open)
	if open || !nav.ReturnFocus {
		t.Fatal("Dismiss did not close and mark ReturnFocus")
	}
	if !nav.SyncClosed(false, false) || nav.ReturnFocus || nav.WasOpen {
		t.Fatal("SyncClosed did not restore focus for ReturnFocus")
	}
	nav.WasOpen = true
	if !nav.SyncClosed(false, true) {
		t.Fatal("SyncClosed should restore focus when layerFocusWithin")
	}
	nav.WasOpen = true
	if nav.SyncClosed(true, true) {
		t.Fatal("SyncClosed should not restore focus when windowHidden")
	}
	open = true
	nav.Retire(&open)
	if open || nav.WasOpen || nav.ReturnFocus {
		t.Fatal("Retire failed")
	}

	// FilterSources.
	entries := testEntries{
		{ID: "t1", Kind: KindTurn},
		{ID: "r1", Kind: KindTurn, Reverted: true},
		{ID: "c1", Kind: KindChapter},
		{ID: "t2", Kind: KindTurn},
	}
	if idx, filt, n := nav.FilterSources(nil, false); idx != nil || filt || n != 0 {
		t.Fatalf("nil FilterSources = (%v, %v, %d)", idx, filt, n)
	}
	if idx, filt, n := nav.FilterSources(&entries, true); idx != nil || filt || n != 2 {
		t.Fatalf("includeReverted FilterSources = (%v, %v, %d)", idx, filt, n)
	}
	if idx, filt, n := nav.FilterSources(&entries, false); !filt || !slices.Equal(idx, []int{0, 2, 3}) || n != 2 {
		t.Fatalf("excludeReverted FilterSources = (%v, %v, %d)", idx, filt, n)
	}

	// Panel and directory geometry.
	if w, h := PanelSize(0, 0, 800, 700); w != 380 || h != 500 {
		t.Fatalf("PanelSize default = (%v, %v)", w, h)
	}
	if w, h := PanelSize(400, 600, 300, 400); w != 276 || h != 376 {
		t.Fatalf("PanelSize clamped = (%v, %v)", w, h)
	}
	if !PanelAlignStart(100, 36, 300, 360) || PanelAlignStart(10, 36, 300, 800) {
		t.Fatal("PanelAlignStart mismatch")
	}
	if _, _, _, active := ScrollEdgeStops(0, 0, 200); active {
		t.Fatal("ScrollEdgeStops should be inactive when maxY<=0")
	}
	if top, bot, stop, active := ScrollEdgeStops(10, 100, 200); !active || !top || !bot || stop != 0.2 {
		t.Fatalf("ScrollEdgeStops = (%v, %v, %v, %v)", top, bot, stop, active)
	}
	if DirectoryMinRowHeight(false) != 38 || DirectoryMinRowHeight(true) != 44 {
		t.Fatal("DirectoryMinRowHeight mismatch")
	}
	x, y, w, h := ActiveMarkerRect(10, 20, 200, 40, false)
	if x != 13 || y != 32 || w != 2.5 || h != 16 {
		t.Fatalf("ActiveMarkerRect LTR = (%v,%v,%v,%v)", x, y, w, h)
	}
	xr, _, _, _ := ActiveMarkerRect(10, 20, 200, 40, true)
	if xr != 204.5 {
		t.Fatalf("ActiveMarkerRect RTL x = %v, want 204.5", xr)
	}
}

func TestRailDimensionsMetricsDrawRectAndPreviewGeometry(t *testing.T) {
	if w, p, in := RailDimensions(false); w != 36 || p != 12 || in != 8 {
		t.Fatalf("RailDimensions fine = (%v,%v,%v)", w, p, in)
	}
	if w, p, in := RailDimensions(true); w != 44 || p != 44 || in != 14 {
		t.Fatalf("RailDimensions coarse = (%v,%v,%v)", w, p, in)
	}
	if h := RailHeight(0, 5, 12); h != 60 {
		t.Fatalf("RailHeight(5) = %v, want 60", h)
	}
	if h := RailHeight(200, 50, 12); h != 200 {
		t.Fatalf("RailHeight(50, 200) = %v, want 200", h)
	}
	if h := RailHeight(200, -1, 12); h != 12 {
		t.Fatalf("RailHeight(-1) = %v, want 12", h)
	}
	for _, step := range []struct{ available, pitch, want float32 }{
		{301, 12, 300}, {500, 12, 360}, {500, 44, 352}, {43, 44, 0},
		{-1, 12, 0}, {float32(math.NaN()), 12, 0},
	} {
		if h := FitRailHeight(360, step.available, step.pitch); h != step.want {
			t.Errorf("fit %v in %v: got %v, want %v", step.pitch, step.available, h, step.want)
		}
	}

	// Exercise all rest distances for Turn, Chapter, and Pending + hover/keyboard/reduced.
	for _, tc := range []struct {
		name     string
		row      int
		active   int
		kind     Kind
		current  bool
		pending  bool
		wantRest TickRestTone
		wantPeak TickPeakTone
	}{
		{"turn-active", 5, 5, KindTurn, true, false, TickTonePrimary, TickPeakPrimary},
		{"turn-near", 4, 5, KindTurn, false, false, TickToneNeighbor, TickPeakPrimary},
		{"turn-far2", 7, 5, KindTurn, false, false, TickToneFarNeighbor, TickPeakPrimary},
		{"turn-quiet", 0, 5, KindTurn, false, false, TickToneQuiet, TickPeakPrimary},
		{"chapter-active", 5, 5, KindChapter, true, false, TickToneChapter, TickPeakChapter},
		{"chapter-near", 6, 5, KindChapter, false, false, TickToneChapterNear, TickPeakChapter},
		{"chapter-mid", 3, 5, KindChapter, false, false, TickToneChapterMid, TickPeakChapter},
		{"chapter-far", 0, 5, KindChapter, false, false, TickToneChapterFar, TickPeakChapter},
		{"pending", 0, 5, KindTurn, false, true, TickTonePending, TickPeakChapter},
	} {
		m := ComputeTickMetrics(tc.row, tc.active, 0, tc.kind, tc.current, tc.pending, false, false, false, 0, 12)
		if m.RestTone != tc.wantRest || m.PeakTone != tc.wantPeak {
			t.Errorf("%s: tones = (%v, %v), want (%v, %v)", tc.name, m.RestTone, m.PeakTone, tc.wantRest, tc.wantPeak)
		}
	}

	// Hover wave peak vs neighbor & reduced motion glow.
	peak := ComputeTickMetrics(2, 0, 0, KindTurn, false, false, true, false, false, 6, 12)
	if !peak.ActiveWave || peak.TargetW <= peak.BaseW || peak.Glow < 0.99 {
		t.Fatalf("hover peak metrics = %+v", peak)
	}
	kbReduced := ComputeTickMetrics(2, 0, 2, KindTurn, false, false, false, true, true, 0, 12)
	if !kbReduced.ActiveWave || kbReduced.Glow != 1 || kbReduced.TargetW != kbReduced.BaseW {
		t.Fatalf("reduced keyboard metrics = %+v", kbReduced)
	}
	zeroPitch := ComputeTickMetrics(0, 0, 0, KindTurn, false, false, true, false, false, 0, 0)
	if zeroPitch.ActiveWave {
		t.Fatal("zero pitch should disable pointer wave")
	}

	// TickDrawRect hairline snapping + RTL.
	x, y, w, h := TickDrawRect(10, 20.4, 36, 12, 4, 4, 1, 8, false)
	if x != 18 || y != 26 || w != 4 || h != 1 {
		t.Fatalf("TickDrawRect hairline LTR = (%v,%v,%v,%v)", x, y, w, h)
	}
	xr, yr, wr, hr := TickDrawRect(10, 20, 36, 12, 16, 22, 2.4, 8, true)
	if xr != 16 || math.Abs(float64(yr-24.8)) > 1e-4 || wr != 22 || hr != 2.4 {
		t.Fatalf("TickDrawRect thick RTL = (%v,%v,%v,%v)", xr, yr, wr, hr)
	}

	// PreviewGeometry beside vs narrow fallback.
	if pw, ph, beside := PreviewGeometry(600, 400, 10, 36, 12, 8); !beside || pw != 288 || ph != 376 {
		t.Fatalf("PreviewGeometry wide = (%v, %v, %v)", pw, ph, beside)
	}
	if pw, ph, beside := PreviewGeometry(120, 300, 40, 36, 12, 8); beside || pw != 80 || ph != 276 {
		t.Fatalf("PreviewGeometry narrow = (%v, %v, %v)", pw, ph, beside)
	}
}

func TestStepPreviewClampsBackwardClockJump(t *testing.T) {
	t0 := time.Unix(2000, 0)
	e := Entry{ID: "t1", Label: "Turn 1", Round: 1}

	var s State
	s.HoveredID = e.ID
	s.HoverSince = t0
	dec := s.StepPreview(PreviewInput{
		Now:        t0.Add(-5 * time.Second),
		HasHover:   true,
		HoverEntry: e,
		OpenDelay:  200 * time.Millisecond,
		CloseDelay: 150 * time.Millisecond,
		WarmWindow: 400 * time.Millisecond,
	})
	if dec.Wait > 200*time.Millisecond {
		t.Fatalf("backward clock jump inflated hover OpenDelay wait to %v (want <= 200ms)", dec.Wait)
	}

	s.PreviewShowing = true
	s.PreviewEntry = e
	s.LeaveGraceSince = t0
	dec = s.StepPreview(PreviewInput{
		Now:        t0.Add(-5 * time.Second),
		HasGrace:   true,
		GraceEntry: e,
		OpenDelay:  200 * time.Millisecond,
		CloseDelay: 150 * time.Millisecond,
		WarmWindow: 400 * time.Millisecond,
	})
	if dec.Wait > 150*time.Millisecond {
		t.Fatalf("backward clock jump inflated grace CloseDelay wait to %v (want <= 150ms)", dec.Wait)
	}
}
