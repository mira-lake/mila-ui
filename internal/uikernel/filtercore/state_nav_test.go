package filtercore

import (
	"slices"
	"testing"
)

func TestStateSyncMenuStyleAndFocusRecovery(t *testing.T) {
	var s State
	c1 := conds(Condition{ID: "a", Field: "project", Operator: "eq", Values: []string{"p1"}})

	// Initial sync initializes snapshot and advances SourceEpoch without sourceChanged.
	edited, sourceChanged := s.Sync("scope-1", 1, c1)
	if edited || sourceChanged || s.SourceEpoch != 1 {
		t.Fatalf("initial sync: edited=%v sourceChanged=%v epoch=%d", edited, sourceChanged, s.SourceEpoch)
	}
	// Identical sync is a no-op.
	s.Open = true
	if edited, sourceChanged = s.Sync("scope-1", 1, c1); edited || sourceChanged || !s.Open || s.SourceEpoch != 1 {
		t.Fatalf("equal sync mutated state: edited=%v sourceChanged=%v open=%v epoch=%d", edited, sourceChanged, s.Open, s.SourceEpoch)
	}
	// Same host, edited conditions dismisses menu and reports conditionsEdited=true.
	c2 := conds(Condition{ID: "a", Field: "project", Operator: "eq", Values: []string{"p2"}})
	if edited, sourceChanged = s.Sync("scope-1", 1, c2); !edited || sourceChanged || s.Open || s.SourceEpoch != 2 {
		t.Fatalf("edited sync: edited=%v sourceChanged=%v open=%v epoch=%d", edited, sourceChanged, s.Open, s.SourceEpoch)
	}
	// Empty non-nil vs nil slice difference is detected.
	if edited, sourceChanged = s.Sync("scope-1", 1, conds()); !edited || sourceChanged {
		t.Fatalf("non-nil empty sync: edited=%v sourceChanged=%v", edited, sourceChanged)
	}
	if edited, sourceChanged = s.Sync("scope-1", 1, nilConds()); !edited || sourceChanged {
		t.Fatalf("nil vs empty sync: edited=%v sourceChanged=%v", edited, sourceChanged)
	}
	// Scope or revision change clears FocusRemove.
	s.FocusRemove = ConditionKey{ID: "a", Occurrence: 1}
	if edited, sourceChanged = s.Sync("scope-2", 1, nilConds()); edited || !sourceChanged || s.FocusRemove != (ConditionKey{}) {
		t.Fatalf("scope change: edited=%v sourceChanged=%v focusRemove=%+v", edited, sourceChanged, s.FocusRemove)
	}
	if edited, sourceChanged = s.Sync("scope-2", 2, nilConds()); edited || !sourceChanged {
		t.Fatalf("revision change: edited=%v sourceChanged=%v", edited, sourceChanged)
	}

	// SyncMenuStyle closes menu on style change.
	s.Open = true
	s.Field = "project"
	if style := s.SyncMenuStyle(CascadingMenu, 1000); style != CascadingMenu || s.Open || s.Field != "" {
		t.Fatalf("SyncMenuStyle change failed: style=%v open=%v field=%q", style, s.Open, s.Field)
	}

	// ResetOnUnmount increments SourceEpoch and clears state.
	prevEpoch := s.SourceEpoch
	s.Announcement = "pending"
	s.ResetOnUnmount()
	if s.SourceEpoch != prevEpoch+1 || s.Announcement != "" || s.Open || s.initialized {
		t.Fatalf("ResetOnUnmount failed: %+v", s)
	}
}

func TestStateEmitAndFocusRecovery(t *testing.T) {
	var s State
	s.Sync("s", 0, conds())
	epoch := s.SourceEpoch
	if !s.CanEmit(epoch, false, false) || s.CanEmit(epoch+1, false, false) || s.CanEmit(epoch, true, false) || s.CanEmit(epoch, false, true) {
		t.Fatal("CanEmit guard mismatch")
	}

	// CommitEmit with no focusRemove immediately requests Add focus.
	s.Open, s.Field = true, "project"
	if !s.CommitEmit("Project: Atlas", ConditionKey{}, true) {
		t.Fatal("expected immediate focusAddNow when focusRemove is zero")
	}
	if s.Open || s.Field != "" {
		t.Fatalf("CommitEmit state mismatch: %+v", s)
	}
	if msg := s.TakeAnnouncement(); msg != "Project: Atlas" || s.TakeAnnouncement() != "" {
		t.Fatalf("TakeAnnouncement mismatch: %q", msg)
	}

	// CommitEmit with neighbor focusRemove defers Add focus and records FocusRemove.
	wantRemove := ConditionKey{ID: "b", Occurrence: 1}
	if s.CommitEmit("Removed", wantRemove, true) || s.FocusRemove != wantRemove {
		t.Fatal("should not focus Add immediately when focusRemove is non-zero")
	}

	// DiscardMenu clears Open and Field.
	s.Open, s.Field = true, "project"
	s.DiscardMenu()
	if s.Open || s.Field != "" {
		t.Fatal("DiscardMenu did not clear Open and Field")
	}
}

func TestSelectTargetValueAndRemoveCondition(t *testing.T) {
	fs := sampleFields()
	var s State

	// Unknown field, disabled option, unknown option, non-choice, unary,
	// non-primary existing operator, and duplicate field must all be rejected.
	if _, _, _, ok := s.SelectTargetValue(ConditionKey{}, conds(), &fs, "missing", "p1"); ok {
		t.Fatal("accepted unknown field")
	}
	if _, _, _, ok := s.SelectTargetValue(ConditionKey{}, conds(), &fs, "noop", "x"); ok {
		t.Fatal("accepted field with no operator")
	}
	if _, _, _, ok := s.SelectTargetValue(ConditionKey{}, conds(), &fs, "project", "p3"); ok {
		t.Fatal("accepted disabled option")
	}
	if _, _, _, ok := s.SelectTargetValue(ConditionKey{}, conds(), &fs, "project", "absent"); ok {
		t.Fatal("accepted absent option")
	}
	if _, _, _, ok := s.SelectTargetValue(ConditionKey{}, conds(), &fs, "tags", "t1"); ok {
		t.Fatal("accepted Multiple field in toolbar leaf dispatch")
	}
	if _, _, _, ok := s.SelectTargetValue(ConditionKey{}, conds(), &fs, "unary", "x"); ok {
		t.Fatal("accepted unary field in toolbar leaf dispatch")
	}
	nonPrimary := conds(Condition{ID: "p", Field: "project", Operator: "neq", Values: []string{"p1"}})
	if _, _, _, ok := s.SelectTargetValue(ConditionKey{}, nonPrimary, &fs, "project", "p2"); ok {
		t.Fatal("overwrote existing condition with non-primary operator")
	}
	dupField := conds(
		Condition{ID: "a", Field: "project", Operator: "eq", Values: []string{"p1"}},
		Condition{ID: "b", Field: "project", Operator: "eq", Values: []string{"p2"}},
	)
	if _, _, _, ok := s.SelectTargetValue(ConditionKey{}, dupField, &fs, "project", "p1"); ok {
		t.Fatal("accepted duplicate field in toolbar leaf dispatch")
	}

	// First addition uses field ID when unused.
	next, fl, ol, ok := s.SelectTargetValue(ConditionKey{}, nilConds(), &fs, "project", "p1")
	if !ok || fl != "Project" || ol != "Atlas" || len(next) != 1 || next[0].ID != "project" || next[0].Operator != "eq" || !slices.Equal(next[0].Values, []string{"p1"}) {
		t.Fatalf("first select: next=%+v fl=%q ol=%q ok=%v", next, fl, ol, ok)
	}

	// Replacement preserves existing condition ID and other invalid predicates.
	existing := conds(
		Condition{ID: "legacy-id", Field: "missing", Operator: "eq"},
		Condition{ID: "kept-id", Field: "project", Operator: "eq", Values: []string{"p1"}},
	)
	next, _, _, ok = s.SelectTargetValue(ConditionKey{}, existing, &fs, "project", "p2")
	if !ok || len(next) != 2 || next[0].ID != "legacy-id" || next[1].ID != "kept-id" || !slices.Equal(next[1].Values, []string{"p2"}) {
		t.Fatalf("replace select: %+v", next)
	}

	// ID collision with another field's condition ID allocates unique serial ID skipping existing condition-1.
	colliding := conds(
		Condition{ID: "project", Field: "title", Operator: "contains", Text: "x"},
		Condition{ID: "condition-1", Field: "due", Operator: "on", Text: "2026-01-01"},
	)
	next, _, _, ok = s.SelectTargetValue(ConditionKey{}, colliding, &fs, "project", "p1")
	if !ok || len(next) != 3 || next[2].ID != "condition-2" {
		t.Fatalf("collision serial ID: %+v", next)
	}

	// RemoveCondition resolves duplicate occurrence after in-place reorder and computes neighbor.
	dups := conds(
		Condition{ID: "dup", Field: "project", Operator: "eq", Values: []string{"p1"}},
		Condition{ID: "dup", Field: "title", Operator: "contains", Text: "second"},
		Condition{ID: "tail", Field: "due", Operator: "on", Text: "2026-01-01"},
	)
	out, neighbor, ok := RemoveCondition(dups, ConditionKey{ID: "dup", Occurrence: 2})
	if !ok || len(out) != 2 || out[0].Field != "project" || out[1].ID != "tail" || neighbor != (ConditionKey{ID: "tail", Occurrence: 1}) {
		t.Fatalf("remove middle dup: out=%+v neighbor=%+v ok=%v", out, neighbor, ok)
	}
	// Removing final item leaves empty neighbor.
	out, neighbor, ok = RemoveCondition(conds(Condition{ID: "only", Field: "project"}), ConditionKey{ID: "only", Occurrence: 1})
	if !ok || len(out) != 0 || neighbor != (ConditionKey{}) {
		t.Fatalf("remove last: out=%+v neighbor=%+v ok=%v", out, neighbor, ok)
	}
	// Missing/invalid key returns false.
	if _, _, ok = RemoveCondition(dups, ConditionKey{ID: "dup", Occurrence: 3}); ok {
		t.Fatal("removed missing occurrence")
	}
	if _, _, ok = RemoveCondition(nil, ConditionKey{ID: "dup", Occurrence: 1}); ok {
		t.Fatal("removed from nil catalog")
	}
	if keyAt(nil, 0) != (ConditionKey{}) || keyAt([]Condition{{ID: "a"}}, -1) != (ConditionKey{}) {
		t.Fatal("keyAt out-of-bounds should return zero key")
	}
}

func TestClickMenuNavigationPointerAndScroll(t *testing.T) {
	var s State
	rows := []Row{
		{ID: "a", Label: "A", Disabled: true},
		{ID: "b", Label: "B"},
		{ID: "c", Label: "C", Disabled: true},
		{ID: "d", Label: "D"},
	}

	// Begin(true) + ApplyPendingLastItem lands on last enabled ("d", index 3).
	s.Begin(true)
	s.ApplyPendingLastItem(rows)
	if *s.ActiveIndexPtr() != 3 || s.LastItem {
		t.Fatalf("ApplyPendingLastItem = %d, lastItem=%v", *s.ActiveIndexPtr(), s.LastItem)
	}

	// Pointer tracking.
	if s.TrackPointer(10, 20, false) {
		t.Fatal("outside pointer should not report moved")
	}
	if !s.TrackPointer(10, 20, true) {
		t.Fatal("first inside pointer should report moved")
	}
	if s.TrackPointer(10, 20, true) {
		t.Fatal("stationary pointer should not report moved")
	}
	if !s.TrackPointer(11, 20, true) {
		t.Fatal("moved pointer should report moved")
	}

	// Scroll target fires once per stage/index pair.
	if idx, ok := s.ConsumeScrollTarget(); !ok || idx != 3 {
		t.Fatalf("first ConsumeScrollTarget = (%d, %v)", idx, ok)
	}
	if _, ok := s.ConsumeScrollTarget(); ok {
		t.Fatal("repeated ConsumeScrollTarget should be false")
	}

	// HandleMenuNav wrap-around skipping disabled rows.
	if res := s.HandleMenuNav(rows, NavDown); res != NavContinue || s.FieldIndex != 1 {
		t.Fatalf("NavDown wrap = (%v, %d)", res, s.FieldIndex)
	}
	if res := s.HandleMenuNav(rows, NavUp); res != NavContinue || s.FieldIndex != 3 {
		t.Fatalf("NavUp wrap = (%v, %d)", res, s.FieldIndex)
	}
	if res := s.HandleMenuNav(rows, NavHome); res != NavContinue || s.FieldIndex != 1 {
		t.Fatalf("NavHome = (%v, %d)", res, s.FieldIndex)
	}
	if res := s.HandleMenuNav(rows, NavEnd); res != NavContinue || s.FieldIndex != 3 {
		t.Fatalf("NavEnd = (%v, %d)", res, s.FieldIndex)
	}
	if res := s.HandleMenuNav(rows, NavForward); res != NavChooseField {
		t.Fatalf("NavForward on field stage = %v", res)
	}
	if res := s.HandleMenuNav(rows, NavBackward); res != NavReturnEarly || s.Field != "" {
		t.Fatalf("NavBackward on field stage = %v", res)
	}

	// Enter field stage, test NavForward (no-op early return) and NavBackward (Back).
	s.Enter("project")
	if s.ActiveIndexPtr() != &s.ValueIndex || s.Field != "project" {
		t.Fatal("Enter did not switch to value stage")
	}
	if res := s.HandleMenuNav(rows, NavForward); res != NavReturnEarly {
		t.Fatalf("NavForward on value stage = %v", res)
	}
	if res := s.HandleMenuNav(rows, NavBackward); res != NavReturnEarly || s.Field != "" {
		t.Fatalf("NavBackward on value stage = (%v, %q)", res, s.Field)
	}

	// Out-of-range arrow seeding after rows shrink!
	s.FieldIndex = 10
	s.HandleMenuNav(rows, NavDown)
	if s.FieldIndex != 1 {
		t.Fatalf("NavDown after shrink = %d, want first enabled (1)", s.FieldIndex)
	}
	s.FieldIndex = 10
	s.HandleMenuNav(rows, NavUp)
	if s.FieldIndex != 3 {
		t.Fatalf("NavUp after shrink = %d, want last enabled (3)", s.FieldIndex)
	}

	// NavDismiss closes menu.
	if res := s.HandleMenuNav(rows, NavDismiss); res != NavReturnEarly || s.Open {
		t.Fatalf("NavDismiss = (%v, open=%v)", res, s.Open)
	}

	// IndexByEnabledID and all-disabled/empty edge cases.
	if IndexByEnabledID(rows, "b") != 1 || IndexByEnabledID(rows, "a") != -1 || IndexByEnabledID(rows, "missing") != -1 {
		t.Fatal("IndexByEnabledID mismatch")
	}
	disabledOnly := []Row{{ID: "x", Disabled: true}}
	idx := 0
	moveActive(disabledOnly, &idx, 1)
	if idx != -1 {
		t.Fatalf("all-disabled moveActive = %d, want -1", idx)
	}
	idx = 0
	moveActive(nil, &idx, 1)
	if idx != -1 {
		t.Fatalf("empty moveActive = %d, want -1", idx)
	}
	// Nil pointer guards.
	ReconcileActive(rows, nil)
	moveActive(rows, nil, 1)
}

func TestSelectTargetValueGeneratesIDWhenFieldIDEmpty(t *testing.T) {
	fields := testFieldCatalog{{
		ID:        "",
		Label:     "Empty Field",
		Kind:      KindChoice,
		Operators: []Operator{{ID: "eq", Label: "is"}},
		Options:   []Option{{ID: "a", Label: "Alpha"}},
	}}
	var s State
	next, _, _, ok := s.SelectTargetValue(ConditionKey{}, nil, &fields, "", "a")
	if !ok || len(next) != 1 {
		t.Fatalf("SelectTargetValue = (%+v, %v)", next, ok)
	}
	if next[0].ID == "" {
		t.Fatalf("SelectTargetValue assigned empty condition ID for empty field ID: %+v", next[0])
	}
}

func TestNavigationSeedsFromPreviousPosition(t *testing.T) {
	rows := make([]Row, 10)
	rows[5].Disabled = true
	for _, tc := range []struct{ from, dir, page, want int }{
		{18, -1, 3, 9}, {18, 1, 3, 0}, {5, 1, 3, 8}, {5, -1, 3, 2}, {5, 1, 0, 6}, {5, -1, 0, 4},
	} {
		var st State
		a := st.ActiveIndexPtr()
		*a = tc.from
		if tc.page > 0 {
			st.HandleMenuPageNav(rows, tc.dir, tc.page)
		} else if tc.dir > 0 {
			st.HandleMenuNav(rows, NavDown)
		} else {
			st.HandleMenuNav(rows, NavUp)
		}
		if *a != tc.want {
			t.Errorf("from %d direction %d page %d got %d want %d", tc.from, tc.dir, tc.page, *a, tc.want)
		}
	}
}
