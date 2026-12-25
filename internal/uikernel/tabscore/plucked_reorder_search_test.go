package tabscore

import (
	"fmt"
	"math"
	"testing"
	"time"
)

var testPluckedTimings = PluckedTimings{
	OpenDuration:  138 * time.Millisecond,
	CloseDuration: 108 * time.Millisecond,
	TouchGuard:    60 * time.Millisecond,
	VelWindow:     90 * time.Millisecond,
}

func TestPluckedLifecyclePhysicsAndPruning(t *testing.T) {
	var p PluckedState
	t0 := time.Unix(1000, 0)
	stripBox := Rect{X: 0, Y: 0, W: 400, H: 42}
	tabBox := Rect{X: 120, Y: 0, W: 140, H: 36}

	// Pointer entry and velocity accumulation.
	if wake := p.OnPointerMove(float32(math.NaN()), 10, t0, testPluckedTimings.VelWindow); wake {
		t.Fatal("NaN pointer move woke armed hover")
	}
	p.OnPointerMove(140, 30, t0, testPluckedTimings.VelWindow)
	// Sub-epsilon move ignored.
	p.OnPointerMove(140.1, 30.1, t0.Add(5*time.Millisecond), testPluckedTimings.VelWindow)
	// Upward sweep sets negative velY.
	p.OnPointerMove(146, 20, t0.Add(20*time.Millisecond), testPluckedTimings.VelWindow)

	fc := p.BeginFrame(t0.Add(20*time.Millisecond), 0, false, false, testPluckedTimings)
	st := p.PrepareItem("b", false)
	if !p.NeedsInputSample(st, true, false, false, false, &fc) {
		t.Fatal("entering hover should require input sample")
	}
	if armed := p.UpdateItem(st, true, true, false, false, false, false, tabBox, stripBox, true, 12, &fc); armed {
		t.Fatal("moved hover should pluck immediately instead of staying armed")
	}
	if !st.VisibleAt(t0.Add(40*time.Millisecond), false, false) {
		t.Fatal("plucked hover string should be visible")
	}
	stroke := EvalPluckedStroke(tabBox, 12, true, false, st, t0.Add(45*time.Millisecond), false, false)
	if !stroke.Draw || stroke.Flat || !stroke.NeedFrame || stroke.CtrlY >= stroke.RestY {
		t.Fatalf("upward sweep should bend upward above RestY: %+v", stroke)
	}
	if !stroke.Trim || stroke.TrimFrom < 0 || stroke.TrimTo > 1 || stroke.TrimFrom > stroke.TrimTo {
		t.Fatalf("expected valid reveal trim during open animation: %+v", stroke)
	}

	// After full ring + reveal, stroke is flat and NeedFrame is false.
	settled := EvalPluckedStroke(tabBox, 12, true, false, st, t0.Add(2*time.Second), false, false)
	if !settled.Draw || !settled.Flat || settled.NeedFrame || settled.Trim {
		t.Fatalf("settled stroke = %+v, want flat idle untrimmed", settled)
	}

	// ReduceMotion immediately snaps flat with NeedFrame=false.
	reducedStroke := EvalPluckedStroke(tabBox, 12, true, false, st, t0.Add(45*time.Millisecond), false, true)
	if !reducedStroke.Draw || !reducedStroke.Flat || reducedStroke.NeedFrame {
		t.Fatalf("reduced stroke = %+v", reducedStroke)
	}

	// Touch press + release arms touch guard and suppresses emulated mouse pluck.
	tTouch := t0.Add(3 * time.Second)
	p.OnPointerDown(160, 15, PointerTouch)
	p.OnPointerUp(160, 15, tTouch)
	p.OnPointerMove(165, 15, tTouch.Add(10*time.Millisecond), testPluckedTimings.VelWindow)
	fc2 := p.BeginFrame(tTouch.Add(15*time.Millisecond), 0, false, false, testPluckedTimings)
	stC := p.PrepareItem("c", false)
	if armed := p.UpdateItem(stC, false, true, false, false, false, false, tabBox, stripBox, true, 12, &fc2); !armed {
		t.Fatal("hover inside touch guard window must stay armed without plucking")
	}
	p.EndFrame(2, true, true)
	// Next genuine move wakes armed hover once.
	if !p.OnPointerMove(172, 15, tTouch.Add(80*time.Millisecond), testPluckedTimings.VelWindow) {
		t.Fatal("genuine pointer move did not wake armed hover")
	}

	// Press + release selection dedup (pressPlucked avoids restarting ring on release).
	tPress := t0.Add(5 * time.Second)
	fcP := p.BeginFrame(tPress, 0, false, false, testPluckedTimings)
	stP := p.PrepareItem("p", false)
	p.UpdateItem(stP, false, false, true, false, false, false, tabBox, stripBox, true, 12, &fcP)
	if !stP.WasPressed() {
		t.Fatal("expected WasPressed true after press")
	}
	// Release after press ring finishes while selecting.
	fcRel := p.BeginFrame(tPress.Add(2*time.Second), 0, false, false, testPluckedTimings)
	p.UpdateItem(stP, false, false, false, false, false, true, tabBox, stripBox, true, 12, &fcRel)
	relStroke := EvalPluckedStroke(tabBox, 12, false, false, stP, tPress.Add(2*time.Second+30*time.Millisecond), true, false)
	if relStroke.NeedFrame {
		t.Fatal("same-gesture press release restarted a second selection pluck")
	}

	// Hidden, disabled, dragging, and focus-visible transitions.
	p.BeginHiddenFrame()
	p.SnapItemHidden("p", true)
	p.Prune(1)
	p.BeginDisabledFrame()
	stDis := p.SnapItemDisabled("p", true, true)
	if stDis == nil {
		t.Fatal("SnapItemDisabled returned nil")
	}
	fcRe := p.BeginFrame(tPress.Add(3*time.Second), 0, false, false, testPluckedTimings)
	if !fcRe.ReEnabled {
		t.Fatal("expected ReEnabled flag after disabled frame")
	}
	if !p.UpdateItem(stDis, false, true, false, false, false, true, tabBox, stripBox, true, 12, &fcRe) {
		t.Fatal("re-enabled hovered tab should arm hover without plucking")
	}
	if !p.StepDraggingItem(stDis, true, true, false) {
		t.Fatal("dragged item should return hide=true")
	}
	if p.StepDraggingItem(stP, false, true, false) {
		t.Fatal("non-dragged sibling should return hide=false")
	}
	p.SnapItemDisabledUnselected(stP)

	// Spike >256 entries then prune down to 2 compacts map cleanly.
	p.BeginHiddenFrame()
	for i := range 300 {
		p.SnapItemHidden(fmt.Sprintf("k-%d", i), i == 0)
	}
	p.Prune(300)
	p.BeginHiddenFrame()
	p.SnapItemHidden("k-0", true)
	p.SnapItemHidden("k-1", false)
	p.Prune(2)
	if len(p.strings) != 2 || p.peakStrings != 2 {
		t.Fatalf("prune compaction failed: len=%d peak=%d", len(p.strings), p.peakStrings)
	}
	if !p.HasState() {
		t.Fatal("expected HasState true before Reset")
	}
	p.Reset()
	if p.HasState() || p.strings != nil {
		t.Fatal("Reset did not clear PluckedState")
	}
}

func TestReorderLifecycleValidationAndBoundedSlots(t *testing.T) {
	items := testTabList{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}
	var d DragState
	listBox := Rect{X: 10, Y: 0, W: 300, H: 36}
	shells := []Rect{
		{X: 10, Y: 0, W: 80, H: 36},
		{X: 94, Y: 0, W: 120, H: 36},
		{X: 218, Y: 0, W: 80, H: 36},
	}

	// Non-primary button ignored; primary down/up tracked.
	d.ObservePointerDown(1)
	d.ObservePointerUp(1, false, 50, 10)
	if _, _, inside := d.ReleasePoint(); inside {
		t.Fatal("secondary button should be ignored")
	}
	d.ObservePointerDown(0)
	d.ObservePointerUp(0, false, 260, 18)
	if rx, ry, inside := d.ReleasePoint(); !inside || rx != 260 || ry != 18 {
		t.Fatalf("ReleasePoint = (%v,%v,%v)", rx, ry, inside)
	}

	BeginDragPress(&d, items, 0, 40, 0, shells[0].X, shells[0].W, listBox.X)
	if d.PressID() != "a" {
		t.Fatalf("PressID = %q, want a", d.PressID())
	}
	// Below threshold does not lift.
	if BeginDragTrack(&d, items, 0, listBox, 3, true) {
		t.Fatal("sub-threshold travel should not trigger slot refresh")
	}
	// Cross threshold lifts cleanly.
	if !BeginDragTrack(&d, items, 0, listBox, 4, true) {
		t.Fatal("crossing threshold should request slot refresh")
	}
	for i, sb := range shells {
		if !d.UpdateSlotBounds(i, sb, listBox) {
			t.Fatalf("UpdateSlotBounds(%d) failed", i)
		}
	}
	d.MarkLifted()
	if !d.IsLifted() {
		t.Fatal("expected lifted after MarkLifted")
	}

	// Move across variable-width neighbor to slot 2.
	d.UpdatePosition(250, 0, false)
	activeIdx, targetIdx, offsetX, slots := d.ActiveDragPose(0)
	if activeIdx != 0 || targetIdx != 2 || offsetX <= 0 || len(slots) != 3 {
		t.Fatalf("ActiveDragPose = (%d,%d,%v,len=%d)", activeIdx, targetIdx, offsetX, len(slots))
	}
	well := DragWellGeometry(listBox, slots, activeIdx, targetIdx, false, true)
	if !well.Show || well.Well.W <= 0 || well.Bar.W < 8 {
		t.Fatalf("DragWellGeometry = %+v", well)
	}
	if shift := NeighborShiftX(1, 0, 2, 84, false); shift != -84 {
		t.Fatalf("LTR neighbor shift = %v, want -84", shift)
	}
	if shift := NeighborShiftX(1, 0, 2, 84, true); shift != 84 {
		t.Fatalf("RTL neighbor shift = %v, want +84", shift)
	}

	// Finish release stages awaited commit.
	commitID, shouldCommit := d.FinishRelease(0, true, true, false, 250, false, false)
	if !shouldCommit || commitID != "a" || d.awaitCommitID == "" {
		t.Fatalf("FinishRelease = (%q,%v,awaiting=%q)", commitID, shouldCommit, d.awaitCommitID)
	}
	// Drag selection suppression blocks accidental selection on commitID.
	nextIdx, sup := ApplyDragSelectionSuppression(&d, items, 0, 1)
	if nextIdx != 1 || sup != "a" {
		t.Fatalf("ApplyDragSelectionSuppression = (%d,%q), want (1,a)", nextIdx, sup)
	}

	// Mutated host slice fails commit validation.
	mutated := testTabList{
		{ID: "a", Label: "Alpha", Disabled: true},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}
	if _, ok := ValidateCommitDrag(&d, mutated, "a", false, true); ok || d.awaitCommitID != "" {
		t.Fatal("disabled source tab passed ValidateCommitDrag")
	}

	// Fresh drag accepted and post-commit settle seeded.
	BeginDragPress(&d, items, 0, 40, 0, shells[0].X, shells[0].W, listBox.X)
	BeginDragTrack(&d, items, 0, listBox, 10, true)
	for i, sb := range shells {
		d.UpdateSlotBounds(i, sb, listBox)
	}
	d.MarkLifted()
	d.UpdatePosition(230, 0, false)
	commitID, shouldCommit = d.FinishRelease(0, true, true, false, 230, false, false)
	if !shouldCommit {
		t.Fatal("second release did not stage commit")
	}
	to, ok := ValidateCommitDrag(&d, items, commitID, false, true)
	if !ok || to != 2 {
		t.Fatalf("ValidateCommitDrag = (%d,%v), want (2,true)", to, ok)
	}
	reordered := testTabList{items[1], items[2], items[0]}
	ResolvePostCommitDrag(&d, reordered, false, false)
	if d.BeginIdleSettle(true) {
		t.Fatal("reduced motion should skip idle settle")
	}
	// Re-seed settle to exercise Seed -> Finish -> NeighborReset.
	d.settle("a", 15, false)
	if !d.BeginIdleSettle(false) {
		t.Fatal("expected idle settle enabled")
	}
	if act, res := d.StepSettleItem("a"); act != SettleSeed || res != 15 {
		t.Fatalf("first settle step = (%v,%v), want (SettleSeed,15)", act, res)
	}
	if act, _ := d.StepSettleItem("a"); act != SettleFinish {
		t.Fatalf("second settle step = %v, want SettleFinish", act)
	}
	if act, _ := d.StepSettleItem("b"); act != SettleNeighborReset {
		t.Fatalf("neighbor settle step = %v, want SettleNeighborReset", act)
	}
	d.EndIdleSettle()

	// Escape cancel and auto-scroll zero-width safety.
	BeginDragPress(&d, items, 0, 40, 0, shells[0].X, shells[0].W, listBox.X)
	BeginDragTrack(&d, items, 0, listBox, 10, true)
	for i, sb := range shells {
		d.UpdateSlotBounds(i, sb, listBox)
	}
	d.MarkLifted()
	d.UpdatePosition(120, 0, false)
	d.CancelByEscape(0, false)
	if d.IsLifted() || d.PressID() != "a" {
		t.Fatal("CancelByEscape state mismatch")
	}
	tNow := time.Unix(2000, 0)
	if next, scrolled, sched := d.StepAutoScroll(5, true, 0, 10, 100, false, tNow, 12*time.Millisecond); scrolled || sched || next != 10 {
		t.Fatalf("zero-width auto-scroll = (%v,%v,%v)", next, scrolled, sched)
	}
	next, scrolled, sched := d.StepAutoScroll(295, true, 300, 10, 200, false, tNow, 12*time.Millisecond)
	if !scrolled || !sched || next <= 10 {
		t.Fatalf("right-edge auto-scroll = (%v,%v,%v)", next, scrolled, sched)
	}
	// Within stepInterval: schedules without advancing scrollX.
	next2, scrolled2, sched2 := d.StepAutoScroll(295, true, 300, next, 200, false, tNow.Add(5*time.Millisecond), 12*time.Millisecond)
	if scrolled2 || !sched2 || next2 != next {
		t.Fatalf("throttled auto-scroll = (%v,%v,%v)", next2, scrolled2, sched2)
	}

	// Oversized slot buffer (>256) is dropped on ResetActive.
	big := make(testTabList, 300)
	for i := range big {
		big[i] = TabMeta{ID: fmt.Sprintf("id-%d", i)}
	}
	BeginDragPress(&d, big, 0, 10, 0, 0, 40, 0)
	if cap(d.slots) < 300 {
		t.Fatalf("expected >=300 slots, got cap=%d", cap(d.slots))
	}
	d.ResetActive()
	if d.slots != nil {
		t.Fatalf("oversized slots cap=%d was not released on ResetActive", cap(d.slots))
	}
}

func TestSearchUnicodeMatchingLiveValidationAndBoundedScratch(t *testing.T) {
	items := testTabList{
		{ID: "a", Label: "Overview", Subtitle: "workspace/home", Closable: true, HasIcon: true},
		{ID: "b", Label: "API Spec", Subtitle: "docs/openapi.yaml", Closable: true},
		{ID: "c", Label: "Σύνοψη", Subtitle: "İstanbul/report", Disabled: true, Closable: true},
		{ID: "d", Label: "Foo", Subtitle: "Bar", Closable: false},
	}
	recent := testRecentList{
		{ID: "r1", Label: "Archived OpenAPI", Subtitle: "old/spec", HasIcon: true},
		{ID: "r1", Label: "Duplicate ID Entry", Subtitle: "old/dup"},
		{ID: "", Label: "Scratchpad", Subtitle: "ephemeral"},
	}

	s := NewSearchState()
	if !s.RecentExpanded() {
		t.Fatal("NewSearchState should default RecentExpanded=true")
	}
	s.OpenPopover()
	if !s.Open || !s.ConsumeJustOpened() || s.ConsumeJustOpened() {
		t.Fatal("OpenPopover/ConsumeJustOpened mismatch")
	}

	// Case-insensitive Unicode subtitle & label matching matching strings.ToLower exactly.
	s.Query = "  σύν  "
	openIdx, hasIcon := FilterOpenTabs(&s, items)
	if len(openIdx) != 1 || openIdx[0] != 2 || hasIcon {
		t.Fatalf("Greek Unicode filter = (%v,%v), want ([2],false)", openIdx, hasIcon)
	}
	// Exact strings.ToLower parity: long-s 'ſpec' and final sigma 'ς' must NOT fold onto 's'/'σ',
	// while 'İ' -> 'i' and Kelvin 'K' -> 'k' match.
	parityItems := testTabList{
		{ID: "longs", Label: "ſpec"},
		{ID: "ascii", Label: "Spec"},
		{ID: "finalsigma", Label: "ςύνοψη"},
		{ID: "sigma", Label: "Σύνοψη"},
		{ID: "kelvin", Label: "Kelvin", Subtitle: "İstanbul"},
	}
	s.Query = "spec"
	openIdx, _ = FilterOpenTabs(&s, parityItems)
	if len(openIdx) != 1 || openIdx[0] != 1 {
		t.Fatalf("long-s vs Spec filter = %v, want [1]", openIdx)
	}
	if kind, id := ResolveSearchSubmit(&s, parityItems, nilRecentList, false, false); kind != SearchSubmitOpen || id != "ascii" {
		t.Fatalf("Enter on 'spec' = (%v,%q), want (Open,ascii)", kind, id)
	}
	s.Query = "σύν"
	openIdx, _ = FilterOpenTabs(&s, parityItems)
	if len(openIdx) != 1 || openIdx[0] != 3 {
		t.Fatalf("final-sigma vs Sigma filter = %v, want [3]", openIdx)
	}
	s.Query = "kelvin"
	openIdx, _ = FilterOpenTabs(&s, parityItems)
	if len(openIdx) != 1 || openIdx[0] != 4 {
		t.Fatalf("Kelvin sign filter = %v, want [4]", openIdx)
	}
	s.Query = "istanbul"
	openIdx, _ = FilterOpenTabs(&s, items)
	if len(openIdx) != 1 || openIdx[0] != 2 {
		t.Fatalf("Turkish dotted-I filter = %v, want [2]", openIdx)
	}
	// Label "Foo" + Subtitle "Bar" must NOT match "foo bar".
	s.Query = "foo bar"
	openIdx, _ = FilterOpenTabs(&s, items)
	if len(openIdx) != 0 {
		t.Fatalf("cross-field query falsely matched %v", openIdx)
	}

	// OpenAPI matches open tab b and recent r1; Enter picks open tab b.
	s.Query = "OPENAPI"
	openIdx, _ = FilterOpenTabs(&s, items)
	recIdx, recHasIcon := FilterRecentEntries(&s, recent)
	if len(openIdx) != 1 || openIdx[0] != 1 || len(recIdx) != 1 || recIdx[0] != 0 || !recHasIcon {
		t.Fatalf("OPENAPI matches = open=%v recent=%v hasIcon=%v", openIdx, recIdx, recHasIcon)
	}
	if !CanSelectSearchOpen(&s, items, "b", false) {
		t.Fatal("expected b selectable under OPENAPI")
	}
	if CanSelectSearchOpen(&s, items, "a", false) {
		t.Fatal("non-matching tab a should fail query re-validation")
	}
	if !CanCloseSearchOpen(&s, items, "b", false, true) || CanCloseSearchOpen(&s, items, "d", false, true) {
		t.Fatal("CanCloseSearchOpen mismatch")
	}
	if !CanRestoreSearchRecent(&s, recent, "r1", false, true) {
		t.Fatal("expected r1 restorable under OPENAPI")
	}
	kind, id := ResolveSearchSubmit(&s, items, recent, false, true)
	if kind != SearchSubmitOpen || id != "b" {
		t.Fatalf("ResolveSearchSubmit open = (%v,%q), want (Open,b)", kind, id)
	}

	// Empty-ID recently closed entry is restorable via click validation and Enter submit.
	s.Query = "scratchpad"
	if !CanRestoreSearchRecent(&s, recent, "", false, true) {
		t.Fatal("expected empty-ID recently closed entry to pass CanRestoreSearchRecent")
	}
	if kind, id = ResolveSearchSubmit(&s, items, recent, false, true); kind != SearchSubmitRecent || id != "" {
		t.Fatalf("ResolveSearchSubmit empty-ID recent = (%v,%q), want (Recent,\"\")", kind, id)
	}

	// Query matching only disabled open tab + recent falls back to recent when expanded.
	s.Query = "old/dup"
	kind, id = ResolveSearchSubmit(&s, items, recent, false, true)
	if kind != SearchSubmitRecent || id != "r1" {
		t.Fatalf("ResolveSearchSubmit recent = (%v,%q), want (Recent,r1)", kind, id)
	}
	s.ToggleRecentExpanded()
	if CanRestoreSearchRecent(&s, recent, "r1", false, true) {
		t.Fatal("collapsed recent section must reject CanRestoreSearchRecent")
	}
	kind, _ = ResolveSearchSubmit(&s, items, recent, false, true)
	if kind != SearchSubmitNone {
		t.Fatalf("collapsed recent submitted %v", kind)
	}
	s.ToggleRecentExpanded()

	// Disjoint key prefixes prevent collisions on both <=8 linear path and >8 map path,
	// while keeping first-occurrence keys stable across filters.
	collisionSmall := testRecentList{
		{ID: "x", Label: "First X"},
		{ID: "x", Label: "Second X"},
		{ID: "tab-recent-1-x", Label: "Legacy Prefixed"},
		{ID: "dup:1:x", Label: "Dup Prefixed"},
		{ID: "raw:x", Label: "Raw Prefixed"},
		{ID: "", Label: "Empty One"},
		{ID: "", Label: "Empty Two"},
	}
	s.Query = ""
	recIdx, _ = FilterRecentEntries(&s, collisionSmall)
	s.PrepareRecentKeys(len(recIdx))
	smallKeys := make(map[string]bool, len(recIdx))
	var firstXKey string
	for pos := range recIdx {
		k := RecentRowKey(&s, collisionSmall, recIdx, pos)
		if k == "" || smallKeys[k] {
			t.Fatalf("small recent key collision or empty key %q at pos %d", k, pos)
		}
		smallKeys[k] = true
		if pos == 0 {
			firstXKey = k
		}
	}
	s.FinishRecentKeys()
	// First occurrence of "x" keeps identical key when filtered to another position.
	s.Query = "First X"
	recIdx, _ = FilterRecentEntries(&s, collisionSmall)
	if got := RecentRowKey(&s, collisionSmall, recIdx, 0); got != firstXKey {
		t.Fatalf("first occurrence key shifted across filter: %q -> %q", firstXKey, got)
	}

	// Large (>8) map path collision test with adversarial IDs.
	s.Query = ""
	collisionLarge := append(testRecentList(nil), collisionSmall...)
	for i := range 6 {
		collisionLarge = append(collisionLarge, SearchEntryMeta{ID: fmt.Sprintf("extra-%d", i), Label: "Extra"})
	}
	recIdx, _ = FilterRecentEntries(&s, collisionLarge)
	s.PrepareRecentKeys(len(recIdx))
	largeKeys := make(map[string]bool, len(recIdx))
	for pos := range recIdx {
		k := RecentRowKey(&s, collisionLarge, recIdx, pos)
		if k == "" || largeKeys[k] {
			t.Fatalf("large recent key collision or empty key %q at pos %d", k, pos)
		}
		largeKeys[k] = true
	}
	s.FinishRecentKeys()

	// Steady-state >256 recent entries reuse dedup map with 0 map churn; collapse releases it.
	distinctLarge := make(testRecentList, 300)
	for i := range distinctLarge {
		distinctLarge[i] = SearchEntryMeta{ID: fmt.Sprintf("uniq-%d", i), Label: "Entry"}
	}
	recIdx, _ = FilterRecentEntries(&s, distinctLarge)
	s.PrepareRecentKeys(len(recIdx))
	for pos := range recIdx {
		_ = RecentRowKey(&s, distinctLarge, recIdx, pos)
	}
	s.FinishRecentKeys()
	if s.recentSeen == nil || len(s.recentSeen) != 0 || s.recentSeenCap < 300 {
		t.Fatalf("expected cleared reusable map after FinishRecentKeys: nil=%v len=%d cap=%d", s.recentSeen == nil, len(s.recentSeen), s.recentSeenCap)
	}
	// Steady-state PrepareRecentKeys + FinishRecentKeys on 300 entries performs 0 allocs.
	assertZeroAllocs(t, "LargeRecentMapSteadyReuse", func() {
		s.PrepareRecentKeys(len(recIdx))
		s.FinishRecentKeys()
	})

	// Sharp shrink on duplicate-heavy map (1000 rows, 1 unique ID) releases huge map via tracked cap.
	dupHeavy := make(testRecentList, 1000)
	for i := range dupHeavy {
		dupHeavy[i] = SearchEntryMeta{ID: "same", Label: "Entry"}
	}
	dupState := NewSearchState()
	dupState.OpenPopover()
	dupIdx, _ := FilterRecentEntries(&dupState, dupHeavy)
	dupState.PrepareRecentKeys(len(dupIdx))
	for pos := range dupIdx {
		_ = RecentRowKey(&dupState, dupHeavy, dupIdx, pos)
	}
	dupState.FinishRecentKeys()
	if dupState.recentSeenCap < 1000 {
		t.Fatalf("expected tracked recentSeenCap >= 1000, got %d", dupState.recentSeenCap)
	}
	// Shrink to 20 entries: PrepareRecentKeys drops the 1000-slot map and allocates a 20-slot map.
	dupState.PrepareRecentKeys(20)
	if dupState.recentSeenCap != 20 {
		t.Fatalf("sharp shrink did not reallocate huge dedup map: cap=%d, want 20", dupState.recentSeenCap)
	}
	// Collapse immediately releases dedup map.
	dupState.ToggleRecentExpanded()
	if dupState.recentSeen != nil || dupState.recentSeenCap != 0 {
		t.Fatal("collapsing recent section did not release dedup map")
	}
	s.ToggleRecentExpanded()
	if s.recentSeen != nil || s.recentSeenCap != 0 {
		t.Fatal("collapsing steady-state recent section did not release dedup map")
	}
	s.ToggleRecentExpanded()

	// Peak open/recent slices and query rune/LPS slices shrink while popover remains open.
	hugeTabs := make(testTabList, 1000)
	for i := range hugeTabs {
		hugeTabs[i] = TabMeta{ID: fmt.Sprintf("h-%d", i), Label: "Tab"}
	}
	_, _ = FilterOpenTabs(&s, hugeTabs)
	if cap(s.openIndices) < 1000 {
		t.Fatalf("expected cap(openIndices) >= 1000, got %d", cap(s.openIndices))
	}
	_, _ = FilterOpenTabs(&s, items)
	if cap(s.openIndices) > maxReusableSearchScratch {
		t.Fatalf("openIndices did not shrink after drop to %d items: cap=%d", len(items), cap(s.openIndices))
	}
	_, _ = FilterOpenTabs(&s, hugeTabs)
	_, _ = FilterOpenTabs(&s, testTabList(nil))
	if s.openIndices != nil {
		t.Fatalf("0-item FilterOpenTabs did not release oversized openIndices: cap=%d", cap(s.openIndices))
	}
	_, _ = FilterRecentEntries(&s, dupHeavy)
	_, _ = FilterRecentEntries(&s, testRecentList(nil))
	if s.recentIndices != nil || s.recentSeen != nil {
		t.Fatal("0-item FilterRecentEntries did not release oversized scratch")
	}

	// Oversized query is replaced cleanly when shortened to 1 rune or whitespace while open.
	longQ := make([]byte, 1000)
	for i := range longQ {
		longQ[i] = 'a'
	}
	s.Query = string(longQ)
	_, _ = FilterOpenTabs(&s, items)
	if s.queryCompiled.Empty() {
		t.Fatal("expected non-empty compiled query for 1000-byte input")
	}
	s.Query = "a"
	_, _ = FilterOpenTabs(&s, items)
	if s.queryCompiled.Empty() {
		t.Fatal("expected non-empty compiled query for 1-rune input")
	}
	s.Query = string(longQ)
	_, _ = FilterOpenTabs(&s, items)
	s.Query = "   "
	_, _ = FilterOpenTabs(&s, items)
	if !s.queryCompiled.Empty() {
		t.Fatal("whitespace query did not clear compiled query")
	}

	// Layered Escape: clears query first, closes second.
	s.Query = "abc"
	if !s.HandleEscape() || s.Query != "" || !s.Open {
		t.Fatal("first Escape should clear query and stay open")
	}
	if s.HandleEscape() || s.Open {
		t.Fatal("second Escape should close popover")
	}
	if s.openIndices != nil && cap(s.openIndices) > maxReusableSearchScratch {
		t.Fatal("oversized openIndices not released on ClosePopover")
	}
	if s.recentIndices != nil && cap(s.recentIndices) > maxReusableSearchScratch {
		t.Fatal("oversized recentIndices not released on ClosePopover")
	}

	// Close-focus reconciliation inside search popover.
	s.OpenPopover()
	s.RecordCloseAttempt("gone", true)
	if !ReconcileSearchCloseFocus(&s, items) {
		t.Fatal("expected refocus input when closed tab disappeared")
	}
	s.RecordFocusSelected("b")
	if got := s.TakeFocusSelectedID(); got != "b" || s.TakeFocusSelectedID() != "" {
		t.Fatalf("TakeFocusSelectedID = %q", got)
	}
	s.Query = "stale"
	s.ClosePopover()
	if s.Open || s.Query != "" {
		t.Fatal("ClosePopover did not close or clear query")
	}
}

var nilRecentList testRecentList

func TestZeroAllocHotPathsPluckedReorderSearch(t *testing.T) {
	// Plucked steady-state warm frame.
	var p PluckedState
	t0 := time.Unix(3000, 0)
	tabBox := Rect{X: 20, Y: 0, W: 120, H: 36}
	stripBox := Rect{X: 0, Y: 0, W: 400, H: 42}
	fc := p.BeginFrame(t0, 0, false, false, testPluckedTimings)
	st := p.PrepareItem("alpha", true)
	p.UpdateItem(st, true, false, false, false, false, true, tabBox, stripBox, true, 12, &fc)
	p.EndFrame(1, false, false)

	assertZeroAllocs(t, "PluckedSteadyFrame+Stroke", func() {
		f := p.BeginFrame(t0, 0, false, false, testPluckedTimings)
		s := p.PrepareItem("alpha", true)
		_ = p.UpdateItem(s, true, false, false, false, false, true, tabBox, stripBox, true, 12, &f)
		_ = EvalPluckedStroke(tabBox, 12, true, false, s, t0, true, false)
		p.EndFrame(1, false, false)
	})

	// Reorder hot geometry.
	slots := []Slot{
		{ID: "a", X: 0, Y: 0, W: 80, H: 36},
		{ID: "b", X: 84, Y: 0, W: 120, H: 36},
		{ID: "c", X: 208, Y: 0, W: 90, H: 36},
	}
	var d DragState
	d.slots = slots
	d.lifted = true
	d.pressID = "a"
	d.grabOffsetX = 20
	listBox := Rect{X: 0, Y: 0, W: 300, H: 36}

	assertZeroAllocs(t, "ReorderUpdate+Well+Shift+AutoScroll", func() {
		d.UpdatePosition(150, 0, false)
		_ = NeighborShiftX(1, 0, d.toIndex, 84, false)
		_ = DragWellGeometry(listBox, d.slots, 0, d.toIndex, false, true)
		_, _, _ = d.StepAutoScroll(150, true, 300, 0, 200, false, t0, 12*time.Millisecond)
	})

	// Search hot filtering and validation over 128 tabs with cached query.
	items := make(testTabList, 128)
	for i := range items {
		items[i] = TabMeta{ID: fmt.Sprintf("t%d", i), Label: fmt.Sprintf("Document %d", i), Subtitle: "workspace/docs", Closable: true}
	}
	recent := make(testRecentList, 6)
	for i := range recent {
		recent[i] = SearchEntryMeta{ID: fmt.Sprintf("r%d", i), Label: fmt.Sprintf("Closed %d", i), Subtitle: "archive"}
	}
	s := NewSearchState()
	s.OpenPopover()
	s.Query = "Document 4"
	_, _ = FilterOpenTabs(&s, items)
	_, _ = FilterRecentEntries(&s, recent)

	assertZeroAllocs(t, "SearchFilter128+Submit+Validate", func() {
		_, _ = FilterOpenTabs(&s, &items)
		_, _ = FilterRecentEntries(&s, &recent)
		_, _ = ResolveSearchSubmit(&s, &items, &recent, false, true)
		_ = CanSelectSearchOpen(&s, &items, "t42", false)
	})
}

func TestPluckedAllTransitionsAndEdgeCases(t *testing.T) {
	// Nil safety.
	var nilP *PluckedState
	if nilP.HasState() || nilP.OnPointerMove(1, 1, time.Now(), testPluckedTimings.VelWindow) {
		t.Fatal("nil PluckedState returned active")
	}
	nilP.Reset()
	nilP.OnPointerDown(1, 1, PointerPen)
	nilP.OnPointerUp(1, 1, time.Now())
	nilP.BeginHiddenFrame()
	nilP.SnapItemHidden("a", true)
	nilP.BeginDisabledFrame()
	if nilP.SnapItemDisabled("a", true, true) != nil || nilP.PrepareItem("a", true) != nil {
		t.Fatal("nil PluckedState returned non-nil string")
	}
	_ = nilP.BeginFrame(time.Now(), 0, false, false, testPluckedTimings)
	nilP.SnapItemDisabledUnselected(nil)
	nilP.StepDraggingItem(nil, true, true, false)
	nilP.EndFrame(0, false, false)
	nilP.Prune(0)
	var nilS *PluckedString
	if nilS.WasPressed() || nilS.VisibleAt(time.Now(), false, false) || !nilS.VisibleAt(time.Now(), true, false) {
		t.Fatal("nil PluckedString mismatch")
	}
	if stroke := EvalPluckedStroke(Rect{W: 100, H: 36}, 12, false, false, nil, time.Now(), true, false); stroke.Draw {
		t.Fatal("nil string drew stroke")
	}

	var p PluckedState
	t0 := time.Unix(6000, 0)
	stripBox := Rect{X: 0, Y: 0, W: 500, H: 42}
	tabBox := Rect{X: 20, Y: 0, W: 160, H: 36}

	// Bottom-edge entry (no recent upward vel) plucks upward.
	p.OnPointerMove(80, 32, t0, testPluckedTimings.VelWindow)
	fc := p.BeginFrame(t0, 0, false, false, testPluckedTimings)
	st := p.PrepareItem("a", false)
	p.UpdateItem(st, false, true, false, false, false, false, tabBox, stripBox, true, 12, &fc)
	// Evaluate during initial 5% attack phase (< 5% of ring duration).
	attack := EvalPluckedStroke(tabBox, 12, false, false, st, t0.Add(10*time.Millisecond), false, false)
	if !attack.Draw || attack.Flat || attack.CtrlY >= attack.RestY {
		t.Fatalf("bottom-edge entry attack = %+v, want upward bend", attack)
	}
	// Evaluate at t <= ringStart (before start).
	pre := EvalPluckedStroke(tabBox, 12, false, false, st, t0.Add(-5*time.Millisecond), false, false)
	if !pre.NeedFrame {
		t.Fatalf("pre-start stroke should need frame: %+v", pre)
	}

	// Hover leave retracts smoothly via CloseDuration.
	fcLeave := p.BeginFrame(t0.Add(60*time.Millisecond), 0, false, false, testPluckedTimings)
	p.UpdateItem(st, false, false, false, false, false, false, tabBox, stripBox, true, 12, &fcLeave)
	retract := EvalPluckedStroke(tabBox, 12, false, false, st, t0.Add(90*time.Millisecond), false, false)
	if !retract.NeedFrame || !retract.Trim {
		t.Fatalf("hover leave should trim retract: %+v", retract)
	}

	// Selected tab hover sweep plucks lightly (scale 0.68), and press on selected plucks at 0.65.
	p.OnPointerMove(90, 14, t0.Add(300*time.Millisecond), testPluckedTimings.VelWindow)
	fcSel := p.BeginFrame(t0.Add(300*time.Millisecond), 0, false, false, testPluckedTimings)
	stSel := p.PrepareItem("sel", true)
	p.UpdateItem(stSel, true, true, false, false, false, true, tabBox, stripBox, true, 12, &fcSel)
	// Same-direction velocity accumulation (velDecay branch).
	p.OnPointerMove(98, 14, t0.Add(320*time.Millisecond), testPluckedTimings.VelWindow)
	fcPress := p.BeginFrame(t0.Add(320*time.Millisecond), 0, false, false, testPluckedTimings)
	p.UpdateItem(stSel, true, true, true, false, false, true, tabBox, stripBox, true, 12, &fcPress)
	// Deactivate selected tab while unhovered -> clears immediately; while hovered -> stays flat revealed.
	fcDeact := p.BeginFrame(t0.Add(350*time.Millisecond), 0, false, false, testPluckedTimings)
	p.UpdateItem(stSel, true, true, false, false, false, false, tabBox, stripBox, true, 12, &fcDeact)
	// Re-select via keyboard (not pressed) -> plucks on selection.
	fcKeySel := p.BeginFrame(t0.Add(400*time.Millisecond), 0, false, false, testPluckedTimings)
	p.UpdateItem(stSel, true, false, false, true, false, true, tabBox, stripBox, true, 12, &fcKeySel)
	// Deactivate unhovered and unfocused.
	fcDeact2 := p.BeginFrame(t0.Add(450*time.Millisecond), 0, false, false, testPluckedTimings)
	p.UpdateItem(stSel, true, false, false, false, false, false, tabBox, stripBox, true, 12, &fcDeact2)

	// PressCanceled clears unselected unhovered tab immediately; keyboard focus enter/leave works.
	fcKey := p.BeginFrame(t0.Add(500*time.Millisecond), 0, false, false, testPluckedTimings)
	stK := p.PrepareItem("k", false)
	p.UpdateItem(stK, false, false, true, false, true, false, tabBox, stripBox, true, 12, &fcKey)
	fcFoc := p.BeginFrame(t0.Add(550*time.Millisecond), 0, false, false, testPluckedTimings)
	p.UpdateItem(stK, false, false, false, true, false, false, tabBox, stripBox, true, 12, &fcFoc)
	if !stK.VisibleAt(t0.Add(550*time.Millisecond), false, false) {
		t.Fatal("keyboard focus should show plucked string immediately")
	}
	fcBlur := p.BeginFrame(t0.Add(600*time.Millisecond), 0, false, false, testPluckedTimings)
	p.UpdateItem(stK, false, false, false, false, false, false, tabBox, stripBox, true, 12, &fcBlur)

	// Drag recovery and Reduced mode in UpdateItem.
	stK.wasDragged = true
	p.UpdateItem(stK, false, false, false, false, false, true, tabBox, stripBox, true, 12, &fcBlur)
	fcRed := p.BeginFrame(t0.Add(650*time.Millisecond), 0, true, true, testPluckedTimings)
	p.UpdateItem(stK, true, true, false, false, false, false, tabBox, stripBox, true, 12, &fcRed)

	// Span and physics extreme clamps (tiny, narrow, RTL closable, very wide).
	if x0, x1 := pluckedStringSpan(Rect{X: 10, W: 3, H: 36}, 12, false, false); x0 != 10 || x1 != 10 {
		t.Fatalf("tiny span = (%v,%v)", x0, x1)
	}
	if x0, x1 := pluckedStringSpan(Rect{X: 0, W: 20, H: 36}, -5, true, true); x1-x0 < pluckedMinSpanDIP-0.01 {
		t.Fatalf("narrow RTL closable span = (%v,%v)", x0, x1)
	}
	if pluckedRingDuration(10) != 400*time.Millisecond || pluckedRingDuration(500) != 1100*time.Millisecond {
		t.Fatal("pluckedRingDuration clamp mismatch")
	}
	if pluckedBendDepth(10) != 2.0 || pluckedBendDepth(500) != 4.0 {
		t.Fatal("pluckedBendDepth clamp mismatch")
	}
	if pluckedOscillation(math.NaN()) != 0 || pluckedOscillation(1.0) != 0 {
		t.Fatal("pluckedOscillation boundary mismatch")
	}
	// Prune to empty clears map completely.
	p.BeginHiddenFrame()
	p.Prune(0)
	if p.strings != nil {
		t.Fatal("Prune(0) did not release strings map")
	}
	// EndFrame when strip is not hovered sets leftStrip and clears velocity.
	p.EndFrame(0, false, false)
	if !p.leftStrip {
		t.Fatal("EndFrame unhovered should set leftStrip")
	}
}

func TestReorderAndSearchEdgeCases(t *testing.T) {
	// Nil DragState safety.
	var nilD *DragState
	if nilD.PressID() != "" || nilD.IsLifted() || nilD.BeginIdleSettle(false) {
		t.Fatal("nil DragState reported active")
	}
	if _, _, inside := nilD.ReleasePoint(); inside {
		t.Fatal("nil ReleasePoint inside=true")
	}
	nilD.ObservePointerDown(0)
	nilD.ObservePointerUp(0, false, 1, 1)
	nilD.ResetActive()
	nilD.clearAwaitCommit()
	nilD.ResetAll()
	nilD.CancelPress()
	nilD.CancelByEscape(0, false)
	nilD.AbortUnmeasuredTrack()
	nilD.MarkLifted()
	nilD.UpdatePosition(10, 0, false)
	nilD.FinishRelease(0, true, true, false, 10, false, false)
	nilD.StepSettleItem("a")
	nilD.EndIdleSettle()
	ResolvePostCommitDrag(nilD, testTabList(nil), false, false)
	BeginDragPress(nilD, testTabList(nil), 0, 0, 0, 0, 0, 0)
	BeginDragTrack(nilD, testTabList(nil), 0, Rect{}, 0, true)

	// Reorder edge branches: canceled pointer up, NaN grab fallback, unmeasured abort,
	// RTL left/right auto-scroll, nearestSlotIndex ±Inf/NaN, non-deck DragWell, skipNeighborPose.
	items := testTabList{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "B"},
		{ID: "c", Label: "C"},
	}
	var d DragState
	d.ObservePointerUp(0, true, 10, 10)
	if _, _, inside := d.ReleasePoint(); inside {
		t.Fatal("canceled PointerUp marked inside")
	}
	BeginDragPress(&d, items, 0, float32(math.NaN()), 0, 0, 60, 0)
	if d.grabOffsetX != 30 {
		t.Fatalf("NaN ptrX grabOffsetX = %v, want 30", d.grabOffsetX)
	}
	// Invalid listBounds cancels press.
	if BeginDragTrack(&d, items, 0, Rect{W: 0}, 10, true) {
		t.Fatal("zero-width listBounds should cancel press")
	}
	// ResetAll clears everything cleanly.
	d.ResetAll()
	if d.PressID() != "" || d.canceled {
		t.Fatal("ResetAll did not reset DragState")
	}

	// AbortUnmeasuredTrack cancels lifted drag.
	BeginDragPress(&d, items, 0, 10, 0, 0, 60, 0)
	BeginDragTrack(&d, items, 0, Rect{W: 300, H: 36}, 10, true)
	for i := range items {
		d.UpdateSlotBounds(i, Rect{X: float32(i * 64), W: 60, H: 36}, Rect{W: 300, H: 36})
	}
	d.MarkLifted()
	if d.UpdateSlotBounds(-1, Rect{W: 60, H: 36}, Rect{W: 300, H: 36}) || d.UpdateSlotBounds(0, Rect{W: 0, H: 36}, Rect{W: 300, H: 36}) {
		t.Fatal("invalid UpdateSlotBounds succeeded")
	}
	d.AbortUnmeasuredTrack()
	if d.IsLifted() || !d.canceled {
		t.Fatal("AbortUnmeasuredTrack did not cancel lifted drag")
	}
	d.ResetAll()

	// nearestSlotIndex with NaN, -Inf, +Inf and ActiveDragPose awaiting commit.
	slots := []Slot{{ID: "a", X: 0, W: 60, H: 36}, {ID: "b", X: 64, W: 80, H: 36}, {ID: "c", X: 148, W: 50, H: 36}}
	if idx := nearestSlotIndex(slots, 1, float32(math.NaN()), false); idx != 1 {
		t.Fatalf("NaN nearest = %d, want 1", idx)
	}
	if idx := nearestSlotIndex(slots, 1, float32(math.Inf(-1)), false); idx != 0 {
		t.Fatalf("-Inf nearest = %d, want 0", idx)
	}
	if idx := nearestSlotIndex(slots, 1, float32(math.Inf(1)), false); idx != 2 {
		t.Fatalf("+Inf nearest = %d, want 2", idx)
	}
	if idx := nearestSlotIndex(nil, 0, 10, false); idx != 0 {
		t.Fatalf("empty nearest = %d", idx)
	}
	if slotLandingX(slots, -1, 0, false) != 0 || NeighborShiftX(0, 0, 1, float32(math.NaN()), false) != 0 {
		t.Fatal("out-of-bounds/NaN geometry guard failed")
	}
	if w := DragWellGeometry(Rect{X: 0, Y: 0, W: 300, H: 36}, slots, 0, 2, false, false); !w.Show || w.Bar.Y != 34 {
		t.Fatalf("non-deck DragWellGeometry = %+v", w)
	}
	if w := DragWellGeometry(Rect{X: 0, Y: 0, W: 300, H: 36}, []Slot{{W: 6, H: 6}}, 0, 0, false, false); w.Show {
		t.Fatal("tiny slot should not show DragWell")
	}

	// StepAutoScroll left edge, RTL, center, already at edge.
	now := time.Unix(7000, 0)
	if next, scrolled, sched := d.StepAutoScroll(5, true, 300, 50, 200, false, now, 12*time.Millisecond); !scrolled || !sched || next >= 50 {
		t.Fatalf("left-edge auto-scroll = (%v,%v,%v)", next, scrolled, sched)
	}
	if next, scrolled, sched := d.StepAutoScroll(5, true, 300, 50, 200, true, now.Add(20*time.Millisecond), 12*time.Millisecond); !scrolled || !sched || next <= 50 {
		t.Fatalf("RTL left-edge auto-scroll = (%v,%v,%v)", next, scrolled, sched)
	}
	if _, scrolled, sched := d.StepAutoScroll(150, true, 300, 50, 200, false, now.Add(40*time.Millisecond), 12*time.Millisecond); scrolled || sched {
		t.Fatal("center pointer should not auto-scroll")
	}
	if _, scrolled, sched := d.StepAutoScroll(5, true, 300, 0, 200, false, now.Add(60*time.Millisecond), 12*time.Millisecond); scrolled || sched {
		t.Fatal("already at left edge should not auto-scroll")
	}

	// ActiveDragPose during awaitCommit + skipNeighborPose in StepSettleItem.
	d.awaitCommitID = "a"
	d.awaitCommitFrom = 0
	d.awaitCommitTo = 2
	d.awaitVisualX = 120
	d.awaitSlots = slots
	if ai, ti, off, _ := d.ActiveDragPose(-1); ai != 0 || ti != 2 || off != 120 {
		t.Fatalf("awaitCommit ActiveDragPose = (%d,%d,%v)", ai, ti, off)
	}
	d.skipNeighborPose = true
	if act, _ := d.StepSettleItem("b"); act != SettleNone {
		t.Fatalf("skipNeighborPose should return SettleNone, got %v", act)
	}
	// Release outside / return-to-origin settles without commit.
	d.ResetAll()
	BeginDragPress(&d, items, 0, 10, 0, 0, 60, 0)
	BeginDragTrack(&d, items, 0, Rect{W: 300, H: 36}, 10, true)
	for i := range items {
		d.UpdateSlotBounds(i, Rect{X: float32(i * 64), W: 60, H: 36}, Rect{W: 300, H: 36})
	}
	d.MarkLifted()
	d.UpdatePosition(120, 0, false)
	if _, commit := d.FinishRelease(0, true, false, false, 120, false, false); commit {
		t.Fatal("outside release should not commit")
	}

	// Search edge branches: Reset, OpenPopover, single-rune KMP, oversized query release, nil safety.
	var nilS *SearchState
	nilS.OpenPopover()
	nilS.ClosePopover()
	nilS.Reset()
	nilS.HandleEscape()
	nilS.ConsumeJustOpened()
	nilS.ToggleRecentExpanded()
	nilS.RecordCloseAttempt("a", true)
	nilS.RecordFocusSelected("a")
	_ = nilS.TakeFocusSelectedID()
	nilS.PrepareRecentKeys(10)
	nilS.FinishRecentKeys()
	if ReconcileSearchCloseFocus(nilS, items) {
		t.Fatal("nil ReconcileSearchCloseFocus returned true")
	}

	s := NewSearchState()
	s.OpenPopover()
	if !s.Open {
		t.Fatal("OpenPopover from closed should open")
	}
	// OpenPopover when already open keeps query and re-arms justOpened.
	s.Query = "a"
	s.OpenPopover()
	if !s.ConsumeJustOpened() || s.Query != "a" {
		t.Fatal("OpenPopover while open lost query or justOpened")
	}
	// Single-rune match and non-match.
	idx, _ := FilterOpenTabs(&s, testTabList{{ID: "1", Label: ""}, {ID: "2", Label: "alpha"}})
	if len(idx) != 1 || idx[0] != 1 {
		t.Fatalf("single-rune filter = %v, want [1]", idx)
	}
	// Multi-rune KMP backtrack ("aab" in "aaab") and non-match.
	s.Query = "aab"
	idx, _ = FilterOpenTabs(&s, testTabList{{ID: "1", Label: "aaab"}, {ID: "2", Label: "aaaa"}})
	if len(idx) != 1 || idx[0] != 0 {
		t.Fatalf("KMP backtrack filter = %v, want [0]", idx)
	}
	// Declined close returns refocus=false.
	s.RecordCloseAttempt("a", true)
	if ReconcileSearchCloseFocus(&s, items) {
		t.Fatal("declined close (item still present) should not refocus")
	}
	// Oversized query + openIndices (>256) released on Reset.
	bigQ := make([]byte, 300)
	for i := range bigQ {
		bigQ[i] = 'a'
	}
	s.Query = string(bigQ)
	bigTabs := make(testTabList, 300)
	for i := range bigTabs {
		bigTabs[i] = TabMeta{ID: fmt.Sprintf("t%d", i), Label: "a"}
	}
	_, _ = FilterOpenTabs(&s, bigTabs)
	s.Reset()
	if s.Open || s.Query != "" || !s.queryCompiled.Empty() || s.openIndices != nil {
		t.Fatal("Reset did not release oversized search scratch")
	}
}

func TestStepAutoScrollBackwardClockJumpRecovers(t *testing.T) {
	var d DragState
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	const stepInterval = 16 * time.Millisecond

	next1, scrolled1, keep1 := d.StepAutoScroll(295, true, 300, 100, 500, false, t0, stepInterval)
	if !scrolled1 || !keep1 || next1 <= 100 {
		t.Fatalf("initial StepAutoScroll = (%v, %v, %v)", next1, scrolled1, keep1)
	}

	// Backward clock jump must reset lastAutoScroll and advance without spinning idle.
	tBack := t0.Add(-5 * time.Second)
	next2, scrolled2, keep2 := d.StepAutoScroll(295, true, 300, next1, 500, false, tBack, stepInterval)
	if !scrolled2 || !keep2 || next2 <= next1 {
		t.Fatalf("backward clock jump StepAutoScroll = (%v, %v, %v), want scrolled advance", next2, scrolled2, keep2)
	}
}
