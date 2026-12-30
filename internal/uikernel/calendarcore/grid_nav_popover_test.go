package calendarcore

import (
	"math"
	"testing"
	"time"
)

func testCalendarMetrics() CalendarMetrics {
	return CalendarMetrics{
		MonthWidth:           280,
		DayCellHeight:        34,
		UnitRowHeight:        48,
		ControlHeightSmall:   28,
		ControlHeightCompact: 24,
		ControlHeightMedium:  32,
		SpaceHairline:        2,
		SpaceMicro:           4,
		SpaceTight:           8,
		SpaceControl:         12,
		SpaceGroup:           16,
		SpaceSection:         24,
		PresetsMaxHeight:     120,
	}
}

func TestDayGridUnitGridAndCellRoles(t *testing.T) {
	if VisibleMonths(2, 700, ModeRange, false) != 2 ||
		VisibleMonths(2, 699, ModeRange, false) != 1 ||
		VisibleMonths(2, 900, ModeMonth, false) != 1 ||
		VisibleMonths(2, 900, ModeDay, true) != 1 {
		t.Fatal("VisibleMonths mismatch")
	}
	if !IsDayGrid(ModeDay, false) || IsDayGrid(ModeDay, true) || IsDayGrid(ModeMonth, false) {
		t.Fatal("IsDayGrid mismatch")
	}

	// Nil and non-positive guards.
	BuildDayGrid(utcDay(2026, time.March, 1), 1, ModeDay, Value{}, Constraints{}, time.Sunday, nil)
	var g DayGrid
	BuildDayGrid(utcDay(2026, time.March, 1), 0, ModeDay, Value{}, Constraints{}, time.Sunday, &g)
	if g.Months != 0 {
		t.Fatalf("expected 0 months, got %d", g.Months)
	}
	if _, moved := g.EnsureVisibleCursor(utcDay(2026, time.March, 1), utcDay(2026, time.March, 1), ModeDay, Value{}, Constraints{}, time.Sunday); moved {
		t.Fatal("0-month grid should not move cursor")
	}

	// 2-month grid (capped at 2 even if 5 passed): outside days hidden, inside days visible.
	BuildDayGrid(utcDay(2026, time.March, 1), 5, ModeRange, Value{DateRange: DateRange{Start: utcDay(2026, time.March, 15)}}, Constraints{
		DisabledDate: func(d time.Time) bool { return d.Month() == time.March && d.Day() == 10 },
	}, time.Monday, &g)
	if g.Months != 2 {
		t.Fatalf("Months = %d, want 2", g.Months)
	}
	if !g.Hidden[0] {
		// March 1, 2026 is Sunday -> with Monday start, slot 0 is Feb 23 (outside March -> hidden in 2-month view).
		t.Fatalf("expected slot 0 (%v) hidden in 2-month view", g.Days[0])
	}
	if g.SlotAllowed(utcDay(2026, time.March, 9), ModeRange, Value{DateRange: DateRange{Start: utcDay(2026, time.March, 15)}}, Constraints{
		DisabledDate: func(d time.Time) bool { return d.Month() == time.March && d.Day() == 10 },
	}, time.Monday) {
		t.Fatal("March 9 crossing disabled March 10 should be disallowed")
	}
	// SlotAllowed fallback for day outside visible grid.
	if !g.SlotAllowed(utcDay(2026, time.May, 5), ModeDay, Value{}, Constraints{}, time.Monday) {
		t.Fatal("SlotAllowed outside grid fallback should allow day")
	}

	// EnsureVisibleCursor moves offscreen or disallowed cursor to first allowed visible day.
	cons := Constraints{DisabledDate: func(d time.Time) bool { return d.Day() <= 3 }}
	BuildDayGrid(utcDay(2026, time.March, 1), 1, ModeDay, Value{}, cons, time.Sunday, &g)
	if next, moved := g.EnsureVisibleCursor(utcDay(2026, time.February, 15), utcDay(2026, time.March, 1), ModeDay, Value{}, cons, time.Sunday); !moved || DateNumber(next) != 20260304 {
		t.Fatalf("EnsureVisibleCursor offscreen = %v moved=%v, want 2026-03-04", next, moved)
	}
	if next, moved := g.EnsureVisibleCursor(utcDay(2026, time.March, 10), utcDay(2026, time.March, 1), ModeDay, Value{}, cons, time.Sunday); moved || DateNumber(next) != 20260310 {
		t.Fatalf("EnsureVisibleCursor already visible & allowed = %v moved=%v", next, moved)
	}
	// All visible days blocked leaves cursor unchanged.
	allOff := Constraints{DisabledDate: func(time.Time) bool { return true }}
	BuildDayGrid(utcDay(2026, time.March, 1), 1, ModeDay, Value{}, allOff, time.Sunday, &g)
	if _, moved := g.EnsureVisibleCursor(utcDay(2026, time.March, 1), utcDay(2026, time.March, 1), ModeDay, Value{}, allOff, time.Sunday); moved {
		t.Fatal("all-disabled month should not move cursor")
	}

	// KeyPreviewCandidate inside and outside grid.
	BuildDayGrid(utcDay(2026, time.March, 1), 1, ModeDay, Value{}, cons, time.Sunday, &g)
	if got := g.KeyPreviewCandidate(utcDay(2026, time.March, 10), ModeDay, Value{}, cons, time.Sunday); DateNumber(got) != 20260310 {
		t.Fatalf("KeyPreviewCandidate allowed = %v", got)
	}
	if got := g.KeyPreviewCandidate(utcDay(2026, time.March, 2), ModeDay, Value{}, cons, time.Sunday); !got.IsZero() {
		t.Fatalf("KeyPreviewCandidate disallowed = %v, want zero", got)
	}
	if got := g.KeyPreviewCandidate(utcDay(2026, time.July, 10), ModeDay, Value{}, cons, time.Sunday); DateNumber(got) != 20260710 {
		t.Fatalf("KeyPreviewCandidate outside allowed = %v", got)
	}
	if got := g.KeyPreviewCandidate(utcDay(2026, time.July, 1), ModeDay, Value{}, cons, time.Sunday); !got.IsZero() {
		t.Fatalf("KeyPreviewCandidate outside disallowed = %v", got)
	}

	// UnitGrid (month, quarter, year, zoom).
	BuildUnitGrid(utcDay(2026, time.May, 1), utcDay(2026, time.May, 12), ModeMonth, false, Value{}, Constraints{}, time.Sunday, nil)
	var ug UnitGrid
	BuildUnitGrid(utcDay(2026, time.May, 1), utcDay(2026, time.May, 12), ModeQuarter, false, Value{DateRange: DateRange{Start: utcDay(2026, time.April, 1)}}, Constraints{
		Min: utcDay(2026, time.April, 1),
	}, time.Sunday, &ug)
	if ug.Count != 4 || ug.Columns != 2 || ug.Enabled[0] || !ug.Enabled[1] || !ug.Selected[1] || !ug.Current[1] {
		t.Fatalf("UnitGrid Quarter mismatch: %+v", ug)
	}
	if next, shifted := ClampUnitCursor(0, ug.Count, &ug.Enabled); !shifted || next != 1 {
		t.Fatalf("ClampUnitCursor disabled 0 -> %d shifted=%v", next, shifted)
	}
	if next, shifted := ClampUnitCursor(1, ug.Count, &ug.Enabled); shifted || next != 1 {
		t.Fatalf("ClampUnitCursor enabled 1 -> %d shifted=%v", next, shifted)
	}
	if next, ok := StepUnitCursor(1, -1, ug.Count, &ug.Enabled); !ok || next != 3 {
		t.Fatalf("StepUnitCursor wrap over disabled 0 -> %d ok=%v", next, ok)
	}
	var noEnabled [MaxUnitCells]bool
	if next, shifted := ClampUnitCursor(-1, 4, &noEnabled); shifted || next != -1 {
		t.Fatalf("ClampUnitCursor all disabled = %d shifted=%v", next, shifted)
	}
	if _, ok := StepUnitCursor(0, 1, 4, &noEnabled); ok {
		t.Fatal("StepUnitCursor all disabled should return false")
	}
	if _, shifted := ClampUnitCursor(0, 0, &noEnabled); shifted {
		t.Fatal("ClampUnitCursor count=0 should return false")
	}
	if _, ok := StepUnitCursor(0, 1, 0, &noEnabled); ok {
		t.Fatal("StepUnitCursor count=0 should return false")
	}
	// Zoomed day grid builds 12 enabled months.
	BuildUnitGrid(utcDay(2026, time.May, 1), utcDay(2026, time.May, 12), ModeDay, true, Value{}, allOff, time.Sunday, &ug)
	if ug.Count != 12 || ug.Columns != 3 || !ug.Enabled[0] {
		t.Fatalf("Zoomed UnitGrid should enable all 12 months: %+v", ug)
	}
	// Oversized count clamps safely to MaxUnitCells (12).
	if next, shifted := ClampUnitCursor(15, 99, &ug.Enabled); !shifted || next != 11 {
		t.Fatalf("ClampUnitCursor oversized count = (%d, %v), want (11, true)", next, shifted)
	}
	if next, ok := StepUnitCursor(11, 1, 99, &ug.Enabled); !ok || next != 0 {
		t.Fatalf("StepUnitCursor oversized count = (%d, %v), want (0, true)", next, ok)
	}

	// CellRole, PreviewState, CellRadii.
	if !IsPickingRangeEnd(true, ModeRange, false, false, Value{DateRange: DateRange{Start: utcDay(2026, time.May, 10)}}) {
		t.Fatal("IsPickingRangeEnd should be true")
	}
	confirmedVal := Value{DateRange: DateRange{Start: utcDay(2026, time.May, 10), End: utcDay(2026, time.May, 15)}}
	prevConf := ResolvePreview(confirmedVal, time.Time{})
	if !prevConf.ConfirmedSpan || prevConf.PreviewSpan {
		t.Fatalf("confirmed preview = %+v", prevConf)
	}
	if r, _ := ResolveCellRole(confirmedVal, utcDay(2026, time.May, 10), true, prevConf); r != CellRangeStart || !r.AccessSelected() {
		t.Fatalf("start role = %v", r)
	}
	if r, _ := ResolveCellRole(confirmedVal, utcDay(2026, time.May, 12), false, prevConf); r != CellRangeMiddle || !r.AccessSelected() {
		t.Fatalf("middle role = %v", r)
	}
	if r, _ := ResolveCellRole(confirmedVal, utcDay(2026, time.May, 15), true, prevConf); r != CellRangeEnd || !r.AccessSelected() {
		t.Fatalf("end role = %v", r)
	}
	// Forward preview & reversed preview.
	startOnly := Value{DateRange: DateRange{Start: utcDay(2026, time.May, 10)}}
	fwdPrev := ResolvePreview(startOnly, utcDay(2026, time.May, 14))
	if r, ps := ResolveCellRole(startOnly, utcDay(2026, time.May, 10), true, fwdPrev); r != CellRangeStart || ps {
		t.Fatalf("fwd preview start = %v %v", r, ps)
	}
	if r, ps := ResolveCellRole(startOnly, utcDay(2026, time.May, 12), false, fwdPrev); r != CellPreviewMiddle || ps || r.AccessSelected() {
		t.Fatalf("fwd preview mid = %v %v", r, ps)
	}
	if r, ps := ResolveCellRole(startOnly, utcDay(2026, time.May, 14), false, fwdPrev); r != CellPreviewEnd || ps {
		t.Fatalf("fwd preview end = %v %v", r, ps)
	}
	revPrev := ResolvePreview(startOnly, utcDay(2026, time.May, 6))
	if r, _ := ResolveCellRole(startOnly, utcDay(2026, time.May, 10), true, revPrev); r != CellRangeEnd {
		t.Fatalf("rev preview anchor should be CellRangeEnd, got %v", r)
	}
	if r, ps := ResolveCellRole(startOnly, utcDay(2026, time.May, 6), false, revPrev); r != CellPreviewEnd || !ps {
		t.Fatalf("rev preview end should have previewStart=true, got %v %v", r, ps)
	}
	if r, _ := ResolveCellRole(Value{}, utcDay(2026, time.May, 6), true, PreviewState{}); r != CellSelectedSingle {
		t.Fatalf("single selected = %v", r)
	}
	if r, _ := ResolveCellRole(Value{}, utcDay(2026, time.May, 6), false, PreviewState{}); r != CellNormal {
		t.Fatalf("normal = %v", r)
	}

	// CellRadii across LTR/RTL and edge columns.
	if got := CellRadii(6, CellRangeStart, false, 6, false); got != [4]float32{6, 6, 6, 6} {
		t.Fatalf("RangeStart col 6 = %v", got)
	}
	if got := CellRadii(6, CellRangeStart, false, 2, false); got != [4]float32{6, 0, 0, 6} {
		t.Fatalf("RangeStart col 2 LTR = %v", got)
	}
	if got := CellRadii(6, CellRangeStart, false, 2, true); got != [4]float32{0, 6, 6, 0} {
		t.Fatalf("RangeStart col 2 RTL = %v", got)
	}
	if got := CellRadii(6, CellRangeEnd, false, 0, false); got != [4]float32{6, 6, 6, 6} {
		t.Fatalf("RangeEnd col 0 = %v", got)
	}
	if got := CellRadii(6, CellRangeEnd, false, 4, false); got != [4]float32{0, 6, 6, 0} {
		t.Fatalf("RangeEnd col 4 LTR = %v", got)
	}
	if got := CellRadii(6, CellPreviewEnd, true, 6, false); got != [4]float32{6, 6, 6, 6} {
		t.Fatalf("PreviewEnd start col 6 = %v", got)
	}
	if got := CellRadii(6, CellPreviewEnd, true, 1, false); got != [4]float32{6, 0, 0, 6} {
		t.Fatalf("PreviewEnd start col 1 = %v", got)
	}
	if got := CellRadii(6, CellPreviewEnd, false, 0, false); got != [4]float32{6, 6, 6, 6} {
		t.Fatalf("PreviewEnd end col 0 = %v", got)
	}
	if got := CellRadii(6, CellPreviewEnd, false, 3, false); got != [4]float32{0, 6, 6, 0} {
		t.Fatalf("PreviewEnd end col 3 = %v", got)
	}
	if got := CellRadii(6, CellRangeMiddle, false, 3, false); got != [4]float32{0, 0, 0, 0} {
		t.Fatalf("RangeMiddle = %v", got)
	}
	if got := CellRadii(6, CellNormal, false, 3, false); got != [4]float32{6, 6, 6, 6} {
		t.Fatalf("Normal = %v", got)
	}
}

func TestCalendarNavAndKeyboard(t *testing.T) {
	var nav CalendarNav
	seed := utcDay(2026, time.May, 12)
	nav.Sync(Value{}, seed, ModeDay, 1, time.Time{})
	if DateNumber(nav.Cursor) != 20260512 || DateNumber(nav.Month) != 20260501 {
		t.Fatalf("initial Sync = %+v", nav)
	}
	// Browsing forward then changing only location preserves browsed month/cursor.
	nav.StepPage(ModeDay, Constraints{}, 1, 1)
	if DateNumber(nav.Month) != 20260601 {
		t.Fatalf("StepPage(+1) = %v", nav.Month)
	}
	east := time.FixedZone("UTC+09", 9*3600)
	nav.Sync(Value{}, time.Date(2026, time.May, 12, 0, 0, 0, 0, east), ModeDay, 1, time.Time{})
	if DateNumber(nav.Month) != 20260601 || nav.Month.Location() != east {
		t.Fatalf("location-only Sync = %v (%v)", nav.Month, nav.Month.Location())
	}
	// Mode change clears transient keyNav.
	nav.EnterKeyNav()
	nav.Sync(Value{}, seed, ModeRange, 1, time.Time{})
	if nav.KeyNav {
		t.Fatal("mode change must clear KeyNav")
	}

	// ResetForDraft / DismissDraft.
	nav.ResetForDraft(Value{DateRange: DateRange{Start: seed}}, seed, ModeDay)
	if !nav.Focus || nav.UnitFocus {
		t.Fatalf("ResetForDraft = %+v", nav)
	}
	nav.DismissDraft()
	if nav.Focus || nav.KeyNav {
		t.Fatalf("DismissDraft = %+v", nav)
	}

	// RecoverFocusCursor: Min/Max clamp, Range fast path, Range MaxDays without predicate, disabled start.
	nav.Cursor = utcDay(2026, time.May, 1)
	nav.Focus = true
	if !nav.RecoverFocusCursor(ModeDay, Value{}, Constraints{Min: utcDay(2026, time.May, 5)}, time.Sunday) || DateNumber(nav.Cursor) != 20260505 {
		t.Fatalf("RecoverFocusCursor Min = %v", nav.Cursor)
	}
	nav.Cursor = utcDay(2026, time.May, 20)
	nav.Focus = true
	if !nav.RecoverFocusCursor(ModeDay, Value{}, Constraints{Max: utcDay(2026, time.May, 10)}, time.Sunday) || DateNumber(nav.Cursor) != 20260510 {
		t.Fatalf("RecoverFocusCursor Max = %v", nav.Cursor)
	}
	// Range fast path (with DisabledDate).
	rangeVal := Value{DateRange: DateRange{Start: utcDay(2026, time.May, 10)}}
	nav.Cursor = utcDay(2026, time.May, 6)
	nav.Focus = true
	if !nav.RecoverFocusCursor(ModeRange, rangeVal, Constraints{DisabledDate: func(d time.Time) bool { return d.Day() == 7 }}, time.Sunday) || DateNumber(nav.Cursor) != 20260508 {
		t.Fatalf("RecoverFocusCursor range fast path = %v", nav.Cursor)
	}
	// Range with disabled start skips recovery.
	nav.Cursor = utcDay(2026, time.May, 12)
	nav.Focus = true
	if nav.RecoverFocusCursor(ModeRange, rangeVal, Constraints{DisabledDate: func(d time.Time) bool { return d.Day() == 10 }}, time.Sunday) {
		t.Fatal("disabled range start should not recover")
	}
	// Range with MaxDays only (no predicate), cursor past start+MaxDays stops cleanly.
	nav.Cursor = utcDay(2026, time.May, 20)
	nav.Focus = true
	if nav.RecoverFocusCursor(ModeRange, rangeVal, Constraints{MaxDays: 3}, time.Sunday) {
		t.Fatal("cursor past MaxDays upper bound should not recover")
	}
	// Range with MaxDays=math.MaxInt and Min before start recovers to Min.
	nav.Cursor = utcDay(2026, time.May, 1)
	nav.Focus = true
	if !nav.RecoverFocusCursor(ModeRange, rangeVal, Constraints{Min: utcDay(2026, time.May, 5), MaxDays: math.MaxInt}, time.Sunday) || DateNumber(nav.Cursor) != 20260505 {
		t.Fatalf("RecoverFocusCursor MaxDays=MaxInt = %v", nav.Cursor)
	}

	// TrackPointer anchor, micro jitter, movement exit, origin entry exit.
	nav.TrackPointer(10, 10, true, Rect{X: 0, Y: 0, W: 280, H: 280}) // ignored when !KeyNav
	nav.EnterKeyNav()
	nav.TrackPointer(0, 0, false, Rect{X: 0, Y: 0, W: 280, H: 280})
	if !nav.PointerAnchorOK || !nav.KeyNav {
		t.Fatal("TrackPointer should establish anchor")
	}
	nav.TrackPointer(0.1, 0.1, false, Rect{X: 0, Y: 0, W: 280, H: 280})
	if !nav.KeyNav {
		t.Fatal("sub-threshold pointer jitter should keep KeyNav")
	}
	nav.TrackPointer(0, 0, true, Rect{X: 0, Y: 0, W: 280, H: 280})
	if nav.KeyNav {
		t.Fatal("enteredAtOrigin should exit KeyNav")
	}
	nav.EnterKeyNav()
	nav.TrackPointer(10, 10, true, Rect{X: 0, Y: 0, W: 280, H: 280})
	nav.TrackPointer(15, 10, true, Rect{X: 0, Y: 0, W: 280, H: 280})
	if nav.KeyNav {
		t.Fatal("pointer movement > 0.25 should exit KeyNav")
	}

	// DayKeyTarget & StepDayKey across all keys and RTL.
	wed := utcDay(2026, time.May, 13)
	for _, tc := range []struct {
		key  DayNavKey
		rtl  bool
		want int
	}{
		{NavLeft, false, 20260512},
		{NavRight, false, 20260514},
		{NavLeft, true, 20260514},
		{NavRight, true, 20260512},
		{NavUp, false, 20260506},
		{NavDown, false, 20260520},
		{NavHome, false, 20260510},
		{NavEnd, false, 20260516},
		{NavPageUp, false, 20260413},
		{NavPageDown, false, 20260613},
		{NavYearUp, false, 20250513},
		{NavYearDown, false, 20270513},
		{DayNavKey(99), false, 20260513},
	} {
		if got := DateNumber(DayKeyTarget(wed, tc.key, time.Sunday, tc.rtl)); got != tc.want {
			t.Fatalf("DayKeyTarget(%v, rtl=%v) = %d, want %d", tc.key, tc.rtl, got, tc.want)
		}
	}
	// StepDayKey skips disabled day 14 -> 15.
	if !nav.StepDayKey(wed, NavRight, time.Sunday, false, ModeDay, Value{}, Constraints{DisabledDate: func(d time.Time) bool { return d.Day() == 14 }}, nil) || DateNumber(nav.Cursor) != 20260515 {
		t.Fatalf("StepDayKey skip disabled = %v", nav.Cursor)
	}
	// StepDayKey returns false when all days disabled.
	if nav.StepDayKey(wed, NavRight, time.Sunday, false, ModeDay, Value{}, Constraints{DisabledDate: func(time.Time) bool { return true }}, nil) {
		t.Fatal("StepDayKey all disabled should fail")
	}
	// StepDayKey in Range mode uses FindRangeStep.
	if !nav.StepDayKey(utcDay(2026, time.May, 10), NavRight, time.Sunday, false, ModeRange, rangeVal, Constraints{DisabledDate: func(d time.Time) bool { return d.Day() == 15 }}, nil) || DateNumber(nav.Cursor) != 20260511 {
		t.Fatalf("StepDayKey range = %v", nav.Cursor)
	}
	if nav.StepDayKey(utcDay(2026, time.May, 10), NavRight, time.Sunday, false, ModeRange, rangeVal, Constraints{DisabledDate: func(d time.Time) bool { return d.Day() == 11 }}, nil) {
		t.Fatal("StepDayKey range blocked forward should fail")
	}

	// CanStepPage / StepPage / StepUnitPage / ToggleZoom / SelectZoomMonth.
	bounds := Constraints{Min: utcDay(2026, time.May, 1), Max: utcDay(2026, time.June, 30)}
	if CanStepPage(utcDay(2026, time.May, 1), ModeDay, false, bounds, 1, -1) {
		t.Fatal("should not step before Min month")
	}
	if CanStepPage(utcDay(2026, time.May, 1), ModeDay, false, bounds, 2, 1) {
		t.Fatal("2-month view at May-Jun should not step past June Max")
	}
	if !CanStepPage(utcDay(2026, time.May, 1), ModeDay, false, bounds, 1, 1) {
		t.Fatal("1-month view at May should step to June")
	}
	if CanStepPage(utcDay(2026, time.May, 1), ModeMonth, false, bounds, 1, -1) ||
		CanStepPage(utcDay(2026, time.May, 1), ModeMonth, false, bounds, 1, 1) ||
		CanStepPage(utcDay(2026, time.May, 1), ModeYear, false, bounds, 1, -1) ||
		CanStepPage(utcDay(2026, time.May, 1), ModeYear, false, bounds, 1, 1) {
		t.Fatal("ModeMonth/ModeYear bounds check failed")
	}
	if PageMonthDelta(ModeYear, false, 1) != 144 || PageMonthDelta(ModeMonth, false, 1) != 12 || PageMonthDelta(ModeDay, true, -1) != -12 || PageMonthDelta(ModeDay, false, 1) != 1 {
		t.Fatal("PageMonthDelta mismatch")
	}
	nav.Month = utcDay(2026, time.May, 1)
	nav.Cursor = utcDay(2026, time.May, 10)
	if nav.StepPage(ModeDay, bounds, 1, -1) {
		t.Fatal("StepPage blocked should return false")
	}
	if !nav.StepUnitPage(ModeYear, Constraints{}, 1) || nav.Month.Year() != 2038 {
		t.Fatalf("StepUnitPage ModeYear = %v", nav.Month)
	}
	if nav.StepUnitPage(ModeMonth, bounds, 1) {
		t.Fatal("StepUnitPage blocked should return false")
	}
	nav.Zoom = false
	nav.Cursor = utcDay(2026, time.April, 5)
	nav.ToggleZoom(utcDay(2026, time.May, 1), 0, Constraints{})
	if !nav.Zoom || DateNumber(nav.Cursor) != 20260501 || nav.UnitCursor != 4 || !nav.UnitFocus {
		t.Fatalf("ToggleZoom on = %+v", nav)
	}
	nav.SelectZoomMonth(7, utcDay(2026, time.August, 1), Constraints{})
	if nav.Zoom || DateNumber(nav.Month) != 20260801 || !nav.Focus || nav.UnitCursor != 7 {
		t.Fatalf("SelectZoomMonth = %+v", nav)
	}

	// CurrentActionSpec & JumpToToday.
	for _, tc := range []struct {
		mode     Mode
		wantKey  string
		wantNav  bool
		wantDis  bool
		readOnly bool
	}{
		{ModeDay, "Today", false, false, false},
		{ModeDay, "Today", false, true, true},
		{ModeWeek, "ThisWeek", false, false, false},
		{ModeMonth, "ThisMonth", false, false, false},
		{ModeQuarter, "ThisQuarter", false, false, false},
		{ModeYear, "ThisYear", false, false, false},
		{ModeMultiple, "BackToToday", true, true, false},
		{ModeRange, "BackToToday", true, true, false},
	} {
		key, isNav, dis := CurrentActionSpec(tc.mode, false, utcDay(2026, time.May, 1), utcDay(2026, time.May, 12), 1, Constraints{}, time.Sunday, false, tc.readOnly)
		if key != tc.wantKey || isNav != tc.wantNav || dis != tc.wantDis {
			t.Fatalf("CurrentActionSpec(%v) = (%q, %v, %v), want (%q, %v, %v)", tc.mode, key, isNav, dis, tc.wantKey, tc.wantNav, tc.wantDis)
		}
	}
	nav.JumpToToday(utcDay(2026, time.May, 12), ModeDay, Value{}, Constraints{}, time.Sunday)
	if DateNumber(nav.Cursor) != 20260512 || DateNumber(nav.Month) != 20260501 || !nav.Focus {
		t.Fatalf("JumpToToday = %+v", nav)
	}

	// Cohesive focus/unit mutation methods on CalendarNav.
	nav.SetCursor(utcDay(2026, time.May, 15))
	if DateNumber(nav.Cursor) != 20260515 {
		t.Fatalf("SetCursor = %v", nav.Cursor)
	}
	if !nav.ConsumeDayFocus() || nav.ConsumeDayFocus() {
		t.Fatal("ConsumeDayFocus should consume pending focus once")
	}
	nav.ApplyVisibleCursor(utcDay(2026, time.May, 16), true, func() bool { return true })
	if DateNumber(nav.Cursor) != 20260516 || !nav.Focus {
		t.Fatalf("ApplyVisibleCursor(moved=true, focused=true) = %+v", nav)
	}
	nav.ApplyVisibleCursor(utcDay(2026, time.May, 17), false, func() bool { return false })
	if DateNumber(nav.Cursor) != 20260516 {
		t.Fatal("ApplyVisibleCursor(moved=false) must not modify Cursor")
	}
	nav.EnterUnitView()
	if nav.Focus || !nav.UnitFocus {
		t.Fatalf("EnterUnitView should move Focus -> UnitFocus: %+v", nav)
	}
	nav.UnitFocus = false
	var enabled [MaxUnitCells]bool
	enabled[2] = true
	nav.UnitCursor = 0
	nav.ApplyClampedUnitCursor(4, &enabled, func() bool { return true })
	if nav.UnitCursor != 2 || !nav.UnitFocus {
		t.Fatalf("ApplyClampedUnitCursor shifted = %+v", nav)
	}
	if nav.ConsumeUnitFocus(1) || !nav.ConsumeUnitFocus(2) || nav.ConsumeUnitFocus(2) {
		t.Fatal("ConsumeUnitFocus mismatch")
	}
	nav.FocusUnit(3)
	if nav.UnitCursor != 3 || !nav.UnitFocus || !nav.KeyNav {
		t.Fatalf("FocusUnit = %+v", nav)
	}
	nav.SelectUnit(1)
	if nav.UnitCursor != 1 {
		t.Fatalf("SelectUnit = %d, want 1", nav.UnitCursor)
	}
}

func TestPopoverGeometry(t *testing.T) {
	m := testCalendarMetrics()
	if CalendarContentHeight(ModeQuarter, false, m) <= 0 ||
		CalendarContentHeight(ModeMonth, false, m) <= 0 ||
		CalendarContentHeight(ModeDay, false, m) <= 0 {
		t.Fatal("CalendarContentHeight non-positive")
	}
	if DatePopoverFooterHeight(false, ModeDay, false, m) != 0 {
		t.Fatal("non-confirm footer should be 0")
	}
	if DatePopoverFooterHeight(true, ModeRange, false, m) <= DatePopoverFooterHeight(true, ModeRange, true, m) {
		t.Fatal("narrow range footer should be taller than wide footer")
	}
	if EstimateDatePresetsHeight(0, nil, 200, m) != 0 {
		t.Fatal("empty presets should have 0 height")
	}
	labels := []string{"Last 7 days", "Last 30 days", "This quarter", "Year to date"}
	h1 := EstimateDatePresetsHeight(len(labels), func(i int) string { return labels[i] }, 600, m)
	h2 := EstimateDatePresetsHeight(len(labels), func(i int) string { return labels[i] }, 120, m)
	if h2 <= h1 {
		t.Fatalf("narrow wrapped presets (%v) should exceed single row (%v)", h2, h1)
	}
	if hNaN := EstimateDatePresetsHeight(len(labels), func(i int) string { return labels[i] }, float32(math.NaN()), m); hNaN != float32(len(labels))*m.ControlHeightSmall+float32(len(labels)-1)*m.SpaceMicro {
		t.Fatalf("NaN innerW preset height = %v, want stacked 4-row height %v", hNaN, float32(len(labels))*m.ControlHeightSmall+float32(len(labels)-1)*m.SpaceMicro)
	}
	if DatePopoverNaturalHeight(true, ModeRange, 40, false, false, m) <= DatePopoverNaturalHeight(false, ModeDay, 0, false, false, m) {
		t.Fatal("natural height with presets and footer should be taller")
	}
	edge, panelW, padH, innerW, wide := DatePopoverPanelMetrics(900, 700, 2, ModeRange, false, true, m)
	if edge != 12 || panelW != 624 || padH != 16 || innerW != 590 || !wide {
		t.Fatalf("panel metrics wide = edge:%v panelW:%v padH:%v innerW:%v wide:%v, want 12 624 16 590 true", edge, panelW, padH, innerW, wide)
	}
	nanEdge, nanPanelW, nanPadH, nanInnerW, nanWide := DatePopoverPanelMetrics(float32(math.NaN()), -10, 1, ModeDay, false, false, m)
	if nanEdge != 0 || nanPanelW != 0 || nanPadH != 0 || nanInnerW != 1 || nanWide {
		t.Fatalf("panel metrics NaN/neg = %v %v %v %v %v, want 0 0 0 1 false", nanEdge, nanPanelW, nanPadH, nanInnerW, nanWide)
	}
	if DatePopoverVerticalPadding(float32(math.NaN()), m) != 0 || DatePopoverVerticalPadding(300, m) != m.SpaceControl {
		t.Fatal("DatePopoverVerticalPadding mismatch")
	}
	if DatePopoverPresetsCap(400, 12, true, ModeRange, true, m) <= 0 {
		t.Fatal("DatePopoverPresetsCap should be positive")
	}
	if above, room := ChooseDatePopoverPlacement(600, Rect{}, 100, 100, 12, 300); above || room != 576 {
		t.Fatalf("zero anchor placement = %v %v", above, room)
	}
	if above, room := ChooseDatePopoverPlacement(600, Rect{X: 0, Y: 100, W: 200, H: 32}, 80, 400, 12, 350); above || room != 400 {
		t.Fatalf("below fits placement = %v %v", above, room)
	}
	if above, room := ChooseDatePopoverPlacement(600, Rect{X: 0, Y: 480, W: 200, H: 32}, 420, 80, 12, 350); !above || room != 420 {
		t.Fatalf("open above placement = %v %v", above, room)
	}
}

func TestRecoverFocusCursorClampedToMaxSearchesBackward(t *testing.T) {
	today := utcDay(2026, time.February, 20)
	weekends := func(d time.Time) bool {
		return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday
	}

	// ModeDay: Max falls on a disabled Saturday, today > Max -> recover to Friday 2026-01-16.
	var navDay CalendarNav
	consDay := Constraints{Max: utcDay(2026, time.January, 17), DisabledDate: weekends}
	navDay.ResetForDraft(Value{}, today, ModeDay)
	if !navDay.RecoverFocusCursor(ModeDay, Value{}, consDay, time.Sunday) || DateNumber(navDay.Cursor) != 20260116 || DateNumber(navDay.Month) != 20260101 {
		t.Fatalf("ModeDay Max on disabled weekend: cursor=%v month=%v, want 2026-01-16 / 2026-01-01", navDay.Cursor, navDay.Month)
	}

	// ModeWeek: Max falls mid-week (Thu 2026-01-15), today > Max -> recover to prior valid week (2026-01-10).
	var navWeek CalendarNav
	consWeek := Constraints{Max: utcDay(2026, time.January, 15)}
	navWeek.ResetForDraft(Value{}, today, ModeWeek)
	if !navWeek.RecoverFocusCursor(ModeWeek, Value{}, consWeek, time.Sunday) || DateNumber(navWeek.Cursor) != 20260110 || DateNumber(navWeek.Month) != 20260101 {
		t.Fatalf("ModeWeek Max mid-week: cursor=%v month=%v, want 2026-01-10 / 2026-01-01", navWeek.Cursor, navWeek.Month)
	}

	// ModeDay with no valid day inside [Min, Max] must stop at Min without escaping bounds.
	var navEmpty CalendarNav
	consEmpty := Constraints{Min: utcDay(2026, time.January, 17), Max: utcDay(2026, time.January, 18), DisabledDate: weekends}
	navEmpty.ResetForDraft(Value{}, today, ModeDay)
	if navEmpty.RecoverFocusCursor(ModeDay, Value{}, consEmpty, time.Sunday) {
		t.Fatalf("expected false when [Min, Max] has no allowed day, got cursor=%v", navEmpty.Cursor)
	}

	// ModeRange with open start and Max on a disabled Saturday -> recover backward to 2026-01-16.
	var navRange CalendarNav
	rangeVal := Value{DateRange: DateRange{Start: utcDay(2026, time.January, 12)}}
	navRange.Cursor = today
	navRange.Month = MonthStart(today)
	navRange.Focus = true
	if !navRange.RecoverFocusCursor(ModeRange, rangeVal, consDay, time.Sunday) || DateNumber(navRange.Cursor) != 20260116 || DateNumber(navRange.Month) != 20260101 {
		t.Fatalf("ModeRange Max on disabled weekend: cursor=%v month=%v, want 2026-01-16 / 2026-01-01", navRange.Cursor, navRange.Month)
	}
}

func TestSkippedCivilDayGridHidesMissingSlotAndNavigatesAcross(t *testing.T) {
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skipf("Pacific/Apia tzdata unavailable: %v", err)
	}
	dec2011 := CivilDate(2011, time.December, 1, apia)
	var g DayGrid
	BuildDayGrid(dec2011, 1, ModeDay, Value{}, Constraints{}, time.Sunday, &g)

	// Count how many non-hidden slots hold 2011-12-29; must be exactly 1 (Thursday col 4),
	// Friday col 5 (slot 33) must be hidden because 2011-12-30 did not exist in Pacific/Apia.
	dec29Count := 0
	for slot := range SlotsPerMonth {
		if g.Hidden[slot] {
			continue
		}
		if DateNumber(g.Days[slot]) == 20111229 {
			dec29Count++
			if slot%7 != 4 {
				t.Fatalf("2011-12-29 landed on weekday col %d, want Thursday (4)", slot%7)
			}
		}
		if DateNumber(g.Days[slot]) == 20111230 {
			t.Fatalf("nonexistent 2011-12-30 appeared in visible slot %d", slot)
		}
	}
	if dec29Count != 1 {
		t.Fatalf("2011-12-29 appeared in %d visible slots, want 1", dec29Count)
	}

	// Bidirectional keyboard navigation across the skipped day: Dec 29 -> Right -> Dec 31 -> Left -> Dec 29.
	dec29 := CivilDate(2011, time.December, 29, apia)
	dec31 := CivilDate(2011, time.December, 31, apia)
	var nav CalendarNav
	nav.Sync(Value{}, dec29, ModeDay, 1, time.Time{})
	if !nav.StepDayKey(dec29, NavRight, time.Sunday, false, ModeDay, Value{}, Constraints{}, &g) || DateNumber(nav.Cursor) != 20111231 {
		t.Fatalf("Right from 2011-12-29 = %v, want 2011-12-31", nav.Cursor)
	}
	if !nav.StepDayKey(dec31, NavLeft, time.Sunday, false, ModeDay, Value{}, Constraints{}, &g) || DateNumber(nav.Cursor) != 20111229 {
		t.Fatalf("Left from 2011-12-31 = %v, want 2011-12-29", nav.Cursor)
	}
}

func TestRecoverFocusCursorPreservesNavigationLocation(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("America/New_York tzdata unavailable: %v", err)
	}
	seed := utcDay(2026, time.January, 1)
	consMin := Constraints{Min: CivilDate(2026, time.January, 2, ny)}
	var nav CalendarNav
	nav.ResetForDraft(Value{}, seed, ModeDay)
	if !nav.RecoverFocusCursor(ModeDay, Value{}, consMin, time.Sunday) {
		t.Fatal("expected RecoverFocusCursor to recover onto Jan 2")
	}
	if nav.Cursor.Location() != time.UTC || nav.Month.Location() != time.UTC {
		t.Fatalf("RecoverFocusCursor Min leaked constraint location: cursor=%v month=%v", nav.Cursor.Location(), nav.Month.Location())
	}

	consMax := Constraints{Max: CivilDate(2025, time.December, 30, ny)}
	nav.ResetForDraft(Value{}, seed, ModeDay)
	if !nav.RecoverFocusCursor(ModeDay, Value{}, consMax, time.Sunday) {
		t.Fatal("expected RecoverFocusCursor to recover onto Dec 30")
	}
	if nav.Cursor.Location() != time.UTC || nav.Month.Location() != time.UTC {
		t.Fatalf("RecoverFocusCursor Max leaked constraint location: cursor=%v month=%v", nav.Cursor.Location(), nav.Month.Location())
	}
}

func TestMoveDayParityBetweenPredicateAndNonPredicateSearchWindow(t *testing.T) {
	start := utcDay(2026, time.January, 1)
	val := Value{DateRange: DateRange{Start: start}}
	target := AddCivilDays(start, -MaxNavSearchDays) // 366 days before start -> index 366, outside 366-candidate window [0..365]
	origin := AddCivilDays(target, -1)

	consNoPred := Constraints{MaxDays: 1}
	consPred := Constraints{MaxDays: 1, DisabledDate: func(time.Time) bool { return false }}

	_, okNoPred := MoveDay(origin, target, ModeRange, val, consNoPred, time.Sunday)
	_, okPred := MoveDay(origin, target, ModeRange, val, consPred, time.Sunday)
	if okNoPred != okPred {
		t.Fatalf("MoveDay search budget diverged between no-predicate (%v) and predicate (%v) at offset %d", okNoPred, okPred, MaxNavSearchDays)
	}
}

func TestClampUnitCursorNearest(t *testing.T) {
	var g UnitGrid
	BuildUnitGrid(utcDay(2027, time.May, 1), time.Time{}, ModeMonth, false, Value{}, Constraints{
		Min: utcDay(2027, time.February, 1), Max: utcDay(2027, time.April, 30),
	}, time.Sunday, &g)
	for _, tc := range []struct{ cursor, want int }{{4, 3}, {11, 3}, {0, 1}, {-1, 1}, {2, 2}} {
		if got, shifted := ClampUnitCursor(tc.cursor, g.Count, &g.Enabled); got != tc.want || shifted != (tc.cursor != tc.want) {
			t.Errorf("cursor %d: got (%d, %t), want %d", tc.cursor, got, shifted, tc.want)
		}
	}
	g.Enabled[2] = false
	if got, _ := ClampUnitCursor(2, g.Count, &g.Enabled); got != 3 {
		t.Errorf("equidistant neighbors: got %d, want 3", got)
	}
	g.Enabled[1], g.Enabled[3] = false, false
	if got, _ := ClampUnitCursor(2, g.Count, &g.Enabled); got != -1 {
		t.Errorf("empty page: got %d, want -1", got)
	}
}

func TestEnsureVisibleCursorAdvancesAcrossSkippedCivilDay(t *testing.T) {
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skipf("Pacific/Apia tzdata unavailable: %v", err)
	}
	month := CivilDate(2011, time.December, 1, apia)
	dec29 := CivilDate(2011, time.December, 29, apia)
	dec31 := CivilDate(2011, time.December, 31, apia)
	dec10 := CivilDate(2011, time.December, 10, apia)

	t.Run("forward-past-skipped-day-to-dec-31", func(t *testing.T) {
		cons := Constraints{Min: dec31}
		var g DayGrid
		BuildDayGrid(month, 1, ModeDay, Value{}, cons, time.Sunday, &g)
		next, moved := g.EnsureVisibleCursor(month, month, ModeDay, Value{}, cons, time.Sunday)
		if !moved || DateNumber(next) != 20111231 {
			t.Fatalf("EnsureVisibleCursor = (%v, %v), want (2011-12-31, true)", next, moved)
		}
	})

	t.Run("wrap-past-skipped-day-to-earlier-allowed-day", func(t *testing.T) {
		cons := Constraints{Min: dec10, Max: dec10}
		var g DayGrid
		BuildDayGrid(month, 1, ModeDay, Value{}, cons, time.Sunday, &g)
		next, moved := g.EnsureVisibleCursor(dec29, month, ModeDay, Value{}, cons, time.Sunday)
		if !moved || DateNumber(next) != 20111210 {
			t.Fatalf("EnsureVisibleCursor wrap = (%v, %v), want (2011-12-10, true)", next, moved)
		}
	})
}

func TestMoveDayEarlyExitAtBounds(t *testing.T) {
	// Cross-location ModeRange forces MoveDay's loop instead of FindRangeStep so
	// predicate call counts observe MaxDays early exit directly.
	east := time.FixedZone("UTC+09", 9*3600)
	start := utcDay(2026, time.May, 10)
	val := Value{DateRange: DateRange{Start: start}}
	calls := 0
	cons := Constraints{
		MaxDays: 3,
		DisabledDate: func(d time.Time) bool {
			if d.Location() == east {
				calls++
			}
			return false
		},
	}
	origin := time.Date(2026, time.May, 19, 0, 0, 0, 0, east)
	target := time.Date(2026, time.May, 20, 0, 0, 0, 0, east)
	if _, ok := MoveDay(origin, target, ModeRange, val, cons, time.Sunday); ok {
		t.Fatal("MoveDay past MaxDays should fail")
	}
	if calls != 0 {
		t.Fatalf("MoveDay scanned %d out-of-range days past MaxDays, want 0", calls)
	}

	// Verify Min/Max boundary rejection still preserves valid inward recovery.
	minMaxCons := Constraints{Min: utcDay(2026, time.May, 5), Max: utcDay(2026, time.May, 20)}
	if _, ok := MoveDay(utcDay(2026, time.May, 20), utcDay(2026, time.May, 21), ModeDay, Value{}, minMaxCons, time.Sunday); ok {
		t.Fatal("MoveDay past Max should fail")
	}
	if _, ok := MoveDay(utcDay(2026, time.May, 5), utcDay(2026, time.May, 4), ModeDay, Value{}, minMaxCons, time.Sunday); ok {
		t.Fatal("MoveDay before Min should fail")
	}
	if got, ok := MoveDay(utcDay(2026, time.May, 1), utcDay(2026, time.May, 2), ModeDay, Value{}, minMaxCons, time.Sunday); !ok || DateNumber(got) != 20260505 {
		t.Fatalf("MoveDay inward toward Min = (%v, %v), want (2026-05-05, true)", got, ok)
	}
}

func TestPopoverGeometryGuardsNaNAndClampsViewportRoom(t *testing.T) {
	m := testCalendarMetrics()
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	anchor := Rect{X: 0, Y: 100, W: 200, H: 32}

	for _, tc := range []struct {
		name                         string
		vh, above, below, edge, natH float32
		anchor                       Rect
	}{
		{"nan-vh", nan, 80, 400, 12, 350, anchor},
		{"nan-above", 600, nan, 400, 12, 350, anchor},
		{"nan-below", 600, 80, nan, 12, 350, anchor},
		{"nan-edge", 600, 80, 400, nan, 350, anchor},
		{"nan-natural", 600, 80, 400, 12, nan, anchor},
		{"inf-below", 600, 80, inf, 12, 350, anchor},
		{"nan-anchor", 600, 80, 400, 12, 350, Rect{X: nan, Y: 100, W: 200, H: 32}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, room := ChooseDatePopoverPlacement(tc.vh, tc.anchor, tc.above, tc.below, tc.edge, tc.natH)
			if math.IsNaN(float64(room)) || math.IsInf(float64(room), 0) || room < 0 {
				t.Fatalf("ChooseDatePopoverPlacement returned non-finite/negative room %v", room)
			}
		})
	}

	for _, pair := range [][2]float32{{nan, 12}, {400, nan}, {inf, 12}, {400, inf}} {
		capH := DatePopoverPresetsCap(pair[0], pair[1], true, ModeRange, true, m)
		if math.IsNaN(float64(capH)) || math.IsInf(float64(capH), 0) || capH < 0 {
			t.Fatalf("DatePopoverPresetsCap(%v, %v) = %v, want finite >= 0", pair[0], pair[1], capH)
		}
	}

	// Offscreen anchors must clamp PickerPopoverMetrics room to the viewport budget.
	for _, offAnchor := range []Rect{
		{X: 0, Y: 800, W: 200, H: 32},
		{X: 0, Y: -200, W: 200, H: 32},
		{X: 0, Y: nan, W: 200, H: 32},
	} {
		_, edge, room := PickerPopoverMetrics(ReelCalendar, 800, 600, offAnchor)
		maxRoom := max(float32(160), 600-2*edge)
		if math.IsNaN(float64(room)) || math.IsInf(float64(room), 0) || room > maxRoom {
			t.Fatalf("PickerPopoverMetrics(%+v) room = %v, want finite <= %v", offAnchor, room, maxRoom)
		}
	}
}

func TestWeekEdgesStayWithinDisabledWeek(t *testing.T) {
	day := utcDay(2026, time.May, 13)
	blocked := Constraints{DisabledDate: func(d time.Time) bool {
		return d.Day() >= 10 && d.Day() <= 16
	}}
	for _, key := range []DayNavKey{NavHome, NavEnd} {
		nav := CalendarNav{Cursor: day}
		if nav.StepDayKey(day, key, time.Sunday, false, ModeDay, Value{}, blocked, nil) || nav.Cursor != day {
			t.Errorf("key %v moved to %v", key, nav.Cursor)
		}
	}
}
