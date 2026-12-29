package calendarcore

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestReelDatesBoundsAndClamping(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{-5, 1}, {0, 5}, {1, 1}, {3, 5}, {5, 5}, {7, 10}, {12, 15}, {18, 20}, {25, 30}, {60, 30},
	} {
		if got := NormalizeMinuteStep(tc.in); got != tc.want {
			t.Fatalf("NormalizeMinuteStep(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}

	if ResolveTwentyFourHour(ReelClock12, 24, true) || !ResolveTwentyFourHour(ReelClock24, 12, false) ||
		ResolveTwentyFourHour(ReelClockAuto, 12, true) || !ResolveTwentyFourHour(ReelClockAuto, 24, false) ||
		!ResolveTwentyFourHour(ReelClockAuto, 0, true) || ResolveTwentyFourHour(ReelClockAuto, 0, false) {
		t.Fatal("ResolveTwentyFourHour mismatch")
	}

	east := time.FixedZone("UTC+09", 9*3600)
	nowUTC := time.Date(2026, time.May, 10, 10, 0, 0, 0, time.UTC)
	valEast := time.Date(2026, time.May, 12, 14, 30, 0, 0, east)
	if ref := ReelReferenceNow(valEast, time.Time{}, nowUTC); ref.Location() != east {
		t.Fatalf("ReelReferenceNow should adopt value location, got %v", ref.Location())
	}
	if ref := ReelReferenceNow(time.Time{}, nowUTC, time.Time{}); !ref.Equal(nowUTC) {
		t.Fatalf("ReelReferenceNow with today = %v", ref)
	}
	if !SameWallMoment(time.Time{}, time.Time{}) || SameWallMoment(time.Time{}, nowUTC) ||
		!SameWallMoment(nowUTC, nowUTC) || SameWallMoment(nowUTC, nowUTC.In(east)) {
		t.Fatal("SameWallMoment mismatch")
	}

	if NearestMinuteSlot(10, 0, 12) != 0 || NearestMinuteSlot(-5, 5, 12) != 0 || NearestMinuteSlot(59, 5, 12) != 11 {
		t.Fatal("NearestMinuteSlot edge cases failed")
	}
	snapped := SnapMomentToStep(time.Date(2026, time.May, 10, 14, 13, 45, 99, time.UTC), 5)
	if snapped.Hour() != 14 || snapped.Minute() != 15 || snapped.Second() != 0 || snapped.Nanosecond() != 0 {
		t.Fatalf("SnapMomentToStep = %v", snapped)
	}

	// ReelBounds across layouts and empty explicit interval.
	minD, maxD := ReelBounds(nowUTC, ReelCalendar, Constraints{})
	if minD.Year() != 1926 || maxD.Year() != 2036 {
		t.Fatalf("ReelCalendar default bounds = %v..%v", minD, maxD)
	}
	minR, maxR := ReelBounds(nowUTC, reelRelative, Constraints{
		Min: utcDay(2026, time.June, 10),
		Max: utcDay(2026, time.June, 1),
	})
	if !SameDate(minR, maxR) || DateNumber(minR) != 20260610 {
		t.Fatalf("empty explicit bounds with Min = %v..%v", minR, maxR)
	}
	minR2, maxR2 := ReelBounds(nowUTC, reelRelative, Constraints{
		Max: utcDay(2020, time.January, 1),
	})
	if !SameDate(minR2, maxR2) || DateNumber(minR2) != 20200101 {
		t.Fatalf("empty explicit bounds without Min = %v..%v", minR2, maxR2)
	}

	// clampMomentToValidDay: below min, above max, symmetric search forward & backward, all blocked.
	minB, maxB := utcDay(2026, time.May, 1), utcDay(2026, time.May, 20)
	clamped, ok := clampMomentToValidDay(time.Date(2026, time.April, 20, 9, 30, 0, 0, time.UTC), minB, maxB, Constraints{}, 1)
	if !ok || DateNumber(clamped) != 20260501 || clamped.Hour() != 9 || clamped.Minute() != 30 {
		t.Fatalf("clamp below min = %v %v", clamped, ok)
	}
	clamped, ok = clampMomentToValidDay(time.Date(2026, time.June, 1, 9, 30, 0, 0, time.UTC), minB, maxB, Constraints{}, 1)
	if !ok || DateNumber(clamped) != 20260520 {
		t.Fatalf("clamp above max = %v %v", clamped, ok)
	}
	// Blocked day 10 and 11 -> outward search offset=1 hits backward day 9!
	clamped, ok = clampMomentToValidDay(time.Date(2026, time.May, 10, 8, 0, 0, 0, time.UTC), minB, maxB, Constraints{
		DisabledDate: func(d time.Time) bool { return d.Day() == 10 || d.Day() == 11 },
	}, 1)
	if !ok || DateNumber(clamped) != 20260509 {
		t.Fatalf("clamp outward backward = %v %v", clamped, ok)
	}
	// Blocked day 10 only -> prefers forward day 11 on tie.
	clamped, ok = clampMomentToValidDay(time.Date(2026, time.May, 10, 8, 0, 0, 0, time.UTC), minB, maxB, Constraints{
		DisabledDate: func(d time.Time) bool { return d.Day() == 10 },
	}, 1)
	if !ok || DateNumber(clamped) != 20260511 {
		t.Fatalf("clamp outward forward = %v %v", clamped, ok)
	}
	if _, ok := clampMomentToValidDay(nowUTC, minB, maxB, Constraints{DisabledDate: func(time.Time) bool { return true }}, 1); ok {
		t.Fatal("all blocked should return ok=false")
	}

	// PresetTarget, relative day offset, capitalization, skeletons.
	preset := time.Date(2026, time.December, 1, 16, 17, 0, 0, time.UTC)
	if got := ReelPresetTarget(preset, valEast, valEast, ReelTime, 5); DateNumber(got) != 20260512 || got.Hour() != 16 || got.Minute() != 15 || got.Location() != east {
		t.Fatalf("ReelPresetTarget(Time) = %v", got)
	}
	if got := ReelPresetTarget(preset, nowUTC, nowUTC, reelRelative, 5); DateNumber(got) != 20261201 || got.Hour() != 16 || got.Minute() != 15 {
		t.Fatalf("ReelPresetTarget(Relative) = %v", got)
	}
	if ReelDateColumnCount(ReelCalendar) != 3 || ReelDateColumnCount(ReelTime) != 0 || ReelDateColumnCount(reelRelative) != 1 {
		t.Fatal("ReelDateColumnCount mismatch")
	}
	if diff, ok := RelativeDayOffset(utcDay(2026, time.May, 11), nowUTC); !ok || diff != 1 {
		t.Fatalf("RelativeDayOffset tomorrow = %d %v", diff, ok)
	}
	if _, ok := RelativeDayOffset(utcDay(2026, time.May, 15), nowUTC); ok {
		t.Fatal("RelativeDayOffset +5 should be false")
	}
	if CapitalizeASCIIFirst("") != "" || CapitalizeASCIIFirst("today") != "Today" || CapitalizeASCIIFirst("Today") != "Today" {
		t.Fatal("CapitalizeASCIIFirst mismatch")
	}
	if ReelRelativeDaySkeleton(utcDay(2027, time.April, 20), nowUTC) != "yMMMd" ||
		ReelRelativeDaySkeleton(utcDay(2026, time.June, 1), nowUTC) != "MMMEd" ||
		ReelHeadlineSkeleton(utcDay(2027, time.January, 1), nowUTC) != "yMMMEd" ||
		ReelHeadlineSkeleton(utcDay(2026, time.June, 1), nowUTC) != "MMMEd" {
		t.Fatal("Reel skeleton helpers mismatch")
	}
}

func TestReelSlotsDomainAndStateMachine(t *testing.T) {
	now := time.Date(2026, time.May, 10, 14, 15, 0, 0, time.UTC)
	calDom := NewReelDomain(now, ReelCalendar, Constraints{}, false, true, 5)
	cols, n := calDom.Columns()
	if n != 6 || cols[0].Kind != ReelColYear || cols[1].Kind != ReelColMonth || cols[2].Kind != ReelColCalendarDay ||
		cols[3].Kind != ReelColHour || cols[4].Kind != ReelColMinute || cols[5].Kind != ReelColPeriod {
		t.Fatalf("Calendar YMD 12h columns = %d %+v", n, cols[:n])
	}
	calMDY := NewReelDomain(now, ReelCalendar, Constraints{}, true, false, 15)
	colsMDY, nMDY := calMDY.Columns()
	if nMDY != 5 || colsMDY[0].Kind != ReelColMonth || colsMDY[2].Kind != ReelColYear || colsMDY[4].Cyclic {
		t.Fatalf("Calendar MDY 24h step15 columns = %d %+v", nMDY, colsMDY[:nMDY])
	}
	timeDom := NewReelDomain(now, ReelTime, Constraints{DisabledDate: func(time.Time) bool { return true }}, true, false, 5)
	if !timeDom.Allowed(now) {
		t.Fatal("ReelTime must ignore date constraints")
	}
	if got, ok := timeDom.Resolve(now); !ok || !got.Equal(now) {
		t.Fatalf("ReelTime.Resolve = %v %v", got, ok)
	}

	// ModFloor, NearestReelSlot, ColumnBoundsRange, HomeEndSlot.
	if ModFloor(-1, 12) != 11 || ModFloor(12, 12) != 0 || ModFloor(5, 0) != 0 {
		t.Fatal("ModFloor mismatch")
	}
	hourSpec := cols[3]
	if got := NearestReelSlot(11.0, 0, hourSpec); got != 12 {
		t.Fatalf("NearestReelSlot(11 -> 0 mod 12) = %d, want 12", got)
	}
	if got := NearestReelSlot(0.0, 11, hourSpec); got != -1 {
		t.Fatalf("NearestReelSlot(0 -> 11 mod 12) = %d, want -1", got)
	}
	if got := NearestReelSlot(float32(math.NaN()), 15, hourSpec); got != 3 {
		t.Fatalf("NearestReelSlot(NaN) = %d, want 3", got)
	}
	if lo, hi := ColumnBoundsRange(cols[2], utcDay(2024, time.February, 1)); lo != 0 || hi != 28 {
		t.Fatalf("leap Feb bounds = %d..%d, want 0..28", lo, hi)
	}
	if got := HomeEndSlot(hourSpec, now, 13.0, true); got != 23 {
		t.Fatalf("HomeEndSlot cyclic End on turn 1 = %d, want 23", got)
	}
	if got := HomeEndSlot(cols[2], utcDay(2026, time.February, 10), 9.0, true); got != 27 {
		t.Fatalf("HomeEndSlot non-cyclic Feb End = %d, want 27", got)
	}

	// Formatting & dimming helpers.
	if calDom.HourText(0) != "12" || calDom.HourText(5) != "5" || calMDY.HourText(0) != "00" || calDom.MinuteText(3) != "15" {
		t.Fatal("HourText/MinuteText mismatch")
	}
	if txt, dim := calDom.CalendarDayEntry(utcDay(2026, time.February, 10), 29); txt != "30" || !dim {
		t.Fatalf("Feb 30 entry = %q dim=%v", txt, dim)
	}
	if txt, dim := calDom.CalendarDayEntry(utcDay(2026, time.February, 10), 9); txt != "10" || dim {
		t.Fatalf("Feb 10 entry = %q dim=%v", txt, dim)
	}
	narrowDom := NewReelDomain(now, ReelCalendar, Constraints{Min: utcDay(2026, time.March, 1), Max: utcDay(2026, time.June, 30)}, false, false, 5)
	if !narrowDom.MonthDimmed(now, 0) || narrowDom.MonthDimmed(now, 4) || !narrowDom.MonthDimmed(now, 10) {
		t.Fatal("MonthDimmed mismatch")
	}
	if calDom.IndexFor(now, ReelColKind(99)) != 0 {
		t.Fatal("unknown kind IndexFor should be 0")
	}
	if next, ok := StepFocusColumn(1, 5, true, false); !ok || next != 2 {
		t.Fatalf("StepFocusColumn LTR right = %d %v", next, ok)
	}
	if next, ok := StepFocusColumn(1, 5, true, true); !ok || next != 0 {
		t.Fatalf("StepFocusColumn RTL right = %d %v", next, ok)
	}
	if _, ok := StepFocusColumn(0, 5, false, false); ok {
		t.Fatal("StepFocusColumn at 0 left should fail")
	}
	if ReelKeyDelta(7, true, true) != -7 || ReelKeyDelta(7, false, false) != 1 {
		t.Fatal("ReelKeyDelta mismatch")
	}

	// ReelState lifecycle: init -> layout switch focus remap -> drag/abort -> discrete takeover -> step over disabled -> preset/commit/reset.
	var st ReelState
	relDom := NewReelDomain(now, reelRelative, Constraints{DisabledDate: func(d time.Time) bool { return d.Day() == 11 }}, false, false, 5)
	focusQueries := 0
	valid, reseeded, changed := st.Update(time.Time{}, now, relDom, false, false, false, func() int {
		focusQueries++
		return 0
	})
	if !valid || !reseeded || changed || focusQueries != 0 || !st.Initialized || DateNumber(st.Draft) != 20260510 {
		t.Fatalf("initial Update = valid:%v reseeded:%v changed:%v queries:%d draft:%v", valid, reseeded, changed, focusQueries, st.Draft)
	}

	// Switch from Relative (day, hour, min, period) with focus on Hour (col 1) -> Calendar YMD (year, month, day, hour, min, period).
	valid, reseeded, changed = st.Update(time.Time{}, now, calDom, false, false, false, func() int {
		focusQueries++
		return 1
	})
	if !valid || reseeded || !changed || focusQueries != 1 || st.FocusCol != 3 || !st.RequestFocus {
		t.Fatalf("layout switch focus remap = valid:%v reseeded:%v changed:%v queries:%d focusCol:%d req:%v", valid, reseeded, changed, focusQueries, st.FocusCol, st.RequestFocus)
	}

	// Switch Calendar -> Time with focus on Month (col 1, a date column) -> falls back to col 0 (Hour).
	valid, reseeded, changed = st.Update(time.Time{}, now, timeDom, false, false, false, func() int { return 1 })
	if !valid || reseeded || !changed || st.FocusCol != 0 {
		t.Fatalf("Calendar->Time focus remap = valid:%v reseeded:%v changed:%v focusCol:%d, want 0", valid, reseeded, changed, st.FocusCol)
	}

	// StepColumn skipping disabled day 11 in Relative layout.
	st.Update(time.Time{}, now, relDom, false, false, true, nil)
	relCols, relN := relDom.Columns()
	st.StepColumn(0, relCols[:relN], 1, relDom)
	if DateNumber(st.Draft) != 20260512 {
		t.Fatalf("StepColumn(+1) across disabled May 11 = %v, want May 12", st.Draft)
	}
	st.StepColumn(0, relCols[:relN], -1, relDom)
	if DateNumber(st.Draft) != 20260510 {
		t.Fatalf("StepColumn(-1) across disabled May 11 = %v, want May 10", st.Draft)
	}
	// StepSlot with delta=0 is a no-op.
	if _, ok := relDom.StepSlot(st.Draft, relCols[0], 30, 0); ok {
		t.Fatal("StepSlot(delta=0) must return false")
	}

	// Drag + Restore/Abort + Discrete edit takeover during drag.
	origDraft := st.Draft
	st.BeginDrag(1, 100, relDom)
	if slot, apply := st.Cols[1].UpdateDrag(-42, 42); !apply || slot != int(math.Round(float64(st.Cols[1].DragRaw))) {
		t.Fatalf("UpdateDrag = slot:%d apply:%v", slot, apply)
	}
	st.ApplySlot(1, relCols[:relN], int(math.Round(float64(st.Cols[1].DragRaw))), false, relDom)
	if SameWallMoment(st.Draft, origDraft) {
		t.Fatal("drag preview should have changed Draft")
	}
	if !st.AbortDrag(relDom) || !SameWallMoment(st.Draft, origDraft) {
		t.Fatalf("AbortDrag did not restore %v, got %v", origDraft, st.Draft)
	}
	// Concurrent drag on col 1 interrupted by discrete edit on col 2 (minute).
	st.BeginDrag(1, 100, relDom)
	st.ApplySlot(2, relCols[:relN], int(st.Cols[2].Target)+1, true, relDom)
	if st.Cols[1].Dragging {
		t.Fatal("discrete edit that changed draft should end active drag")
	}

	// Preset, Announcement dedupe, Commit, Reset, Detach, FooterFlags.
	target := time.Date(2026, time.May, 15, 9, 30, 0, 0, time.UTC)
	st.ApplyPreset(target, relDom, true)
	if !SameWallMoment(st.Draft, target) || !st.PendingSpeak {
		t.Fatalf("ApplyPreset = %v speak=%v", st.Draft, st.PendingSpeak)
	}
	if spoken, ok := st.ConsumeAnnouncement("May 15", "Fri"); !ok || spoken != "May 15, Fri" {
		t.Fatalf("ConsumeAnnouncement = %q %v", spoken, ok)
	}
	st.PendingSpeak = true
	if _, ok := st.ConsumeAnnouncement("May 15", "Fri"); ok {
		t.Fatal("duplicate announcement should be suppressed")
	}
	st.Commit(target, relDom)
	if !SameWallMoment(st.Observed, target) || st.Announced != "" {
		t.Fatalf("Commit state = %+v", st)
	}
	st.Reset(now, now, relDom, true)
	if !SameWallMoment(st.Draft, now) {
		t.Fatalf("Reset draft = %v, want %v", st.Draft, now)
	}
	st.Detach()
	if st.RequestFocus || st.PendingSpeak {
		t.Fatal("Detach should clear RequestFocus and PendingSpeak")
	}

	// Unavailable halt + auto-reclamp when current draft becomes disallowed.
	blockedDraftDom := NewReelDomain(now, reelRelative, Constraints{DisabledDate: func(d time.Time) bool { return d.Day() == 10 }}, false, false, 5)
	valid, reseeded, _ = st.Update(now, now, blockedDraftDom, true, false, false, nil)
	if !valid || !reseeded || DateNumber(st.Draft) != 20260511 {
		t.Fatalf("auto-reclamp on disabled draft = %v valid=%v reseeded=%v", st.Draft, valid, reseeded)
	}

	dirty, showReset, stretch := ReelFooterFlags(target, now, true, false, false, false, false, true, reelRelative, 5)
	if !dirty || !showReset || !stretch {
		t.Fatalf("ReelFooterFlags = %v %v %v", dirty, showReset, stretch)
	}
}

func TestReelGesturesWheelTypeaheadAndGeometry(t *testing.T) {
	var col ReelColumnState
	t0 := time.Date(2026, time.May, 10, 12, 0, 0, 0, time.UTC)
	// Wheel discrete, readOnly, NaN/Inf/0, precise accumulation, timeout, reversal.
	if steps, consumed := col.AccumulateWheel(0, false, false, t0, 260*time.Millisecond, 42); steps != 0 || consumed {
		t.Fatal("zero dy should not consume")
	}
	if steps, consumed := col.AccumulateWheel(float32(math.NaN()), false, false, t0, 260*time.Millisecond, 42); steps != 0 || consumed {
		t.Fatal("NaN dy should not consume")
	}
	if steps, consumed := col.AccumulateWheel(10, false, true, t0, 260*time.Millisecond, 42); steps != 0 || !consumed {
		t.Fatal("readOnly should consume without stepping")
	}
	if steps, consumed := col.AccumulateWheel(10, false, false, t0, 260*time.Millisecond, 42); steps != 1 || !consumed {
		t.Fatalf("discrete +dy = %d %v", steps, consumed)
	}
	if steps, consumed := col.AccumulateWheel(-10, false, false, t0, 260*time.Millisecond, 42); steps != -1 || !consumed {
		t.Fatalf("discrete -dy = %d %v", steps, consumed)
	}
	// Precise threshold = 42 * 0.62 = 26.04.
	if steps, consumed := col.AccumulateWheel(15, true, false, t0, 260*time.Millisecond, 42); steps != 0 || !consumed {
		t.Fatalf("precise partial = %d %v", steps, consumed)
	}
	if steps, consumed := col.AccumulateWheel(15, true, false, t0.Add(50*time.Millisecond), 260*time.Millisecond, 42); steps != 1 || !consumed {
		t.Fatalf("precise crossed = %d %v", steps, consumed)
	}
	// Timeout resets accumulator.
	col.AccumulateWheel(20, true, false, t0.Add(100*time.Millisecond), 260*time.Millisecond, 42)
	if steps, _ := col.AccumulateWheel(10, true, false, t0.Add(500*time.Millisecond), 260*time.Millisecond, 42); steps != 0 {
		t.Fatalf("timeout should reset acc, got steps=%d", steps)
	}
	// Direction reversal resets accumulator.
	col.AccumulateWheel(20, true, false, t0.Add(600*time.Millisecond), 260*time.Millisecond, 42)
	if steps, _ := col.AccumulateWheel(-10, true, false, t0.Add(650*time.Millisecond), 260*time.Millisecond, 42); steps != 0 {
		t.Fatalf("direction reversal should reset acc, got steps=%d", steps)
	}
	// Huge dy clamps without overflow.
	if steps, _ := col.AccumulateWheel(float32(math.MaxFloat32/2), true, false, t0.Add(700*time.Millisecond), 260*time.Millisecond, 42); steps != reelMaxWheelSteps {
		t.Fatalf("huge dy clamp = %d", steps)
	}
	// Non-positive rowH guarded.
	if steps, consumed := col.AccumulateWheel(10, true, false, t0.Add(750*time.Millisecond), 260*time.Millisecond, 0); steps != 0 || !consumed {
		t.Fatalf("rowH=0 = %d %v", steps, consumed)
	}

	// Fling, tap release, canonical cyclic snap, moving check.
	col = ReelColumnState{DragRaw: 5, PressY: 100}
	if !col.ShouldTapRelease(102) || col.ShouldTapRelease(105) || col.ShouldTapRelease(float32(math.NaN())) {
		t.Fatal("ShouldTapRelease mismatch")
	}
	slot := col.ComputeFlingTarget(-420, 42, true, false, func(pos, vel float32) float32 { return pos + vel*0.5 })
	if slot != 10 || !col.UseFlingVel || col.FlingVel != 10 {
		t.Fatalf("ComputeFlingTarget = slot:%d vel:%v use:%v", slot, col.FlingVel, col.UseFlingVel)
	}
	if canon, snapped := CanonicalCyclicTarget(12.001, 12.0, 12, true, true); !snapped || canon != 0 {
		t.Fatalf("CanonicalCyclicTarget = %v %v", canon, snapped)
	}
	if _, snapped := CanonicalCyclicTarget(5.0, 5.0, 12, true, true); snapped {
		t.Fatal("already canonical target should not snap")
	}
	if !IsReelColumnMoving(false, false, 1.0, 2.0) || IsReelColumnMoving(false, true, 1.0, 1.0) {
		t.Fatal("IsReelColumnMoving mismatch")
	}

	// Typeahead folding & matching (ASCII, Arabic-Indic, Fullwidth, Devanagari).
	if FoldReelRune('A') != 'a' || FoldReelRune('٣') != '3' || FoldReelRune('７') != '7' || FoldReelRune('९') != '9' {
		t.Fatal("FoldReelRune mismatch")
	}
	if !col.AppendTypeahead("12!34567", t0, 750*time.Millisecond) || string(col.TypeBuf) != "234567" {
		t.Fatalf("AppendTypeahead ring = %q", string(col.TypeBuf))
	}
	if col.AppendTypeahead("!!!", t0.Add(time.Second), 750*time.Millisecond) || len(col.TypeBuf) != 0 {
		t.Fatalf("AppendTypeahead timeout+punct = %q", string(col.TypeBuf))
	}

	now := time.Date(2026, time.May, 10, 14, 15, 0, 0, time.UTC)
	dom12 := NewReelDomain(now, ReelCalendar, Constraints{}, false, false, 5)
	dom24 := NewReelDomain(now, ReelCalendar, Constraints{}, true, false, 5)
	relDom := NewReelDomain(now, reelRelative, Constraints{}, false, false, 5)
	labels := ReelTypeaheadLabels{
		AMText:      "AM",
		PMText:      "PM",
		MonthsShort: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		MonthsLong:  [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		RelativeDayWord: func(day, today time.Time) string {
			if SameDate(day, today) {
				return "Today"
			}
			if DateDays(today, day)-1 == 1 {
				return "Tomorrow"
			}
			return "Yesterday"
		},
		RelativeDayFormat: func(day time.Time) string { return day.Format("Mon, Jan 2") },
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColHour, Count: 24}, "19", now, dom24, labels); !ok || idx != 19 {
		t.Fatalf("24h hour match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColHour, Count: 12}, "12", now, dom12, labels); !ok || idx != 0 {
		t.Fatalf("12h '12' match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColHour, Count: 12}, "00", now, dom12, labels); !ok || idx != 0 {
		t.Fatalf("12h '00' match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColHour, Count: 12}, "95", now, dom12, labels); !ok || idx != 5 {
		t.Fatalf("12h fallback last digit = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColMinute, Count: 12}, "28", now, dom12, labels); !ok || idx != 6 {
		t.Fatalf("minute match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColCalendarDay, Count: 31}, "25", now, dom12, labels); !ok || idx != 24 {
		t.Fatalf("cal day match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColMonth, Count: 12}, "11", now, dom12, labels); !ok || idx != 10 {
		t.Fatalf("month numeric match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColMonth, Count: 12}, "nov", now, dom12, labels); !ok || idx != 10 {
		t.Fatalf("month text match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColPeriod, Count: 2}, "p", now, dom12, labels); !ok || idx != 1 {
		t.Fatalf("period pm match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColPeriod, Count: 2}, "a", now, dom12, labels); !ok || idx != 0 {
		t.Fatalf("period am match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(ReelColSpec{Kind: ReelColYear, Count: 111}, "202", now, dom12, labels); !ok || dom12.MinDay.Year()+idx != 2020 {
		t.Fatalf("year prefix '202' = %d (%d) %v", idx, dom12.MinDay.Year()+idx, ok)
	}
	relCols, _ := relDom.Columns()
	if idx, ok := MatchTypeahead(relCols[0], "15", now, relDom, labels); !ok || AddCivilDays(relDom.MinDay, idx).Day() != 15 {
		t.Fatalf("rel day numeric match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(relCols[0], "tom", now, relDom, labels); !ok || DateNumber(AddCivilDays(relDom.MinDay, idx)) != 20260511 {
		t.Fatalf("rel day 'tom' match = %d %v", idx, ok)
	}
	if idx, ok := MatchTypeahead(relCols[0], "fri", now, relDom, labels); !ok || AddCivilDays(relDom.MinDay, idx).Weekday() != time.Friday {
		t.Fatalf("rel day 'fri' match = %d %v", idx, ok)
	}

	// Verify O(1) matchYearPrefix against brute-force oracle for non-negative digit queries.
	for _, tc := range []struct {
		minY, count int
		queries     []string
	}{
		{1926, 111, []string{"2026", "202", "199", "20", "0202", "999", "1926", "2036"}},
		{0, 2500, []string{"0", "10", "100", "12", "202", "000", "2499", "2500"}},
	} {
		for _, q := range tc.queries {
			n, err := strconv.Atoi(q)
			if err != nil {
				continue
			}
			gotIdx, gotOK := matchYearPrefix(tc.minY, tc.count, q, n)
			wantIdx, wantOK := 0, false
			for i := range tc.count {
				yrStr := strconv.Itoa(tc.minY + i)
				if yrStr == q || (len(q) >= 3 && strings.HasPrefix(yrStr, q)) {
					wantIdx, wantOK = i, true
					break
				}
			}
			if gotOK != wantOK || gotIdx != wantIdx {
				t.Fatalf("matchYearPrefix(%d, %d, %q) = (%d, %v), brute-force = (%d, %v)", tc.minY, tc.count, q, gotIdx, gotOK, wantIdx, wantOK)
			}
		}
	}
	if _, ok := matchYearPrefix(1926, 111, "+2026", 2026); ok {
		t.Fatal("matchYearPrefix must reject leading '+'")
	}
	if _, ok := matchYearPrefix(-100, 200, "-12", -12); ok {
		t.Fatal("matchYearPrefix must reject negative query")
	}

	// Cylinder geometry, tap hit-test, stage/card/picker metrics, FitColumnWidths, FooterRemaining.
	rowH, fs, height, radius := StageMetrics(false, false)
	wantRadius := float32(42) / float32(math.Sin(reelPitchRad))
	if rowH != 42 || fs != 20 || height != 235 || radius != wantRadius {
		t.Fatalf("StageMetrics normal = (%v, %v, %v, %v), want (42, 20, 235, %v)", rowH, fs, height, radius, wantRadius)
	}
	rowHCompact, fsCompact, hCompact, _ := StageMetrics(true, true)
	if rowHCompact != 34 || fsCompact != 16 || hCompact != 156 {
		t.Fatalf("StageMetrics short = (%v, %v, %v), want (34, 16, 156)", rowHCompact, fsCompact, hCompact)
	}
	var proj [MaxProjectedReelSlots]ReelProjectedSlot
	cnt := ProjectReelSlots(5.0, radius, ReelColSpec{Kind: ReelColHour, Count: 12, Cyclic: true}, &proj)
	if cnt != 9 {
		t.Fatalf("ProjectReelSlots cyclic count = %d, want 9 (slots 1..9 within ±pi/2)", cnt)
	}
	center := proj[4]
	if center.Slot != 5 || center.EntryIdx != 5 || center.YOff != 0 || center.ScaleX != 1 || center.ScaleY != 1 || center.Alpha != 1 || !center.InLens {
		t.Fatalf("center projected slot = %+v, want exact identity at slot 5", center)
	}
	if math.Abs(float64(proj[3].YOff+proj[5].YOff)) > 1e-4 || math.Abs(float64(proj[3].Alpha-proj[5].Alpha)) > 1e-4 || !proj[3].InLens || !proj[5].InLens {
		t.Fatalf("adjacent projected slots asymmetric: %+v vs %+v", proj[3], proj[5])
	}
	if proj[0].InLens || proj[8].InLens {
		t.Fatalf("outer projected slots should not be inLens: %+v %+v", proj[0], proj[8])
	}
	// Non-cyclic boundary projects only in-range slots [0, 1].
	if nc := ProjectReelSlots(0.0, radius, ReelColSpec{Kind: ReelColPeriod, Count: 2, Cyclic: false}, &proj); nc != 2 || proj[0].EntryIdx != 0 || proj[1].EntryIdx != 1 {
		t.Fatalf("ProjectReelSlots non-cyclic count=%d slots=%+v", nc, proj[:nc])
	}
	if ProjectReelSlots(5.0, radius, ReelColSpec{Kind: ReelColHour, Count: 12, Cyclic: true}, nil) != 0 {
		t.Fatal("nil out should return 0")
	}
	if slot, ok := TapReelSlot(5.0, radius, rowH, rowH, ReelColSpec{Kind: ReelColHour, Count: 12, Cyclic: true}); !ok || slot != 6 {
		t.Fatalf("TapReelSlot(+rowH) = %d %v, want 6", slot, ok)
	}
	if _, ok := TapReelSlot(5.0, radius, rowH, 2.0, ReelColSpec{Kind: ReelColHour, Count: 12, Cyclic: true}); ok {
		t.Fatal("TapReelSlot inside center deadzone should return false")
	}
	if _, ok := TapReelSlot(0.0, radius, rowH, -rowH, ReelColSpec{Kind: ReelColPeriod, Count: 2, Cyclic: false}); ok {
		t.Fatal("TapReelSlot above non-cyclic 0 should return false")
	}

	maxW, estW, pad, compact, shortVP := CardLayoutMetrics(ReelTime, 400, 400, 0, 0)
	if maxW != 320 || estW != 320 || pad != 12 || !compact || !shortVP {
		t.Fatalf("CardLayoutMetrics(Time 400x400) = (%v, %v, %v, %v, %v), want (320, 320, 12, true, true)", maxW, estW, pad, compact, shortVP)
	}
	maxW2, estW2, pad2, compact2, shortVP2 := CardLayoutMetrics(ReelCalendar, 800, 800, 500, 480)
	if maxW2 != 480 || estW2 != 480 || pad2 != 20 || compact2 || shortVP2 {
		t.Fatalf("CardLayoutMetrics(Calendar fixed 480) = (%v, %v, %v, %v, %v), want (480, 480, 20, false, false)", maxW2, estW2, pad2, compact2, shortVP2)
	}
	pW, edge, room := PickerPopoverMetrics(ReelCalendar, 800, 600, Rect{X: 0, Y: 100, W: 200, H: 32})
	if pW != 520 || edge != 12 || room != 444 {
		t.Fatalf("PickerPopoverMetrics(Calendar 800x600) = (%v, %v, %v), want (520, 12, 444)", pW, edge, room)
	}
	pW2, edge2, room2 := PickerPopoverMetrics(ReelTime, 300, 220, Rect{X: 0, Y: 90, W: 200, H: 32})
	if pW2 != 276 || edge2 != 12 || room2 != 196 {
		t.Fatalf("PickerPopoverMetrics(Time 300x220) = (%v, %v, %v), want (276, 12, 196)", pW2, edge2, room2)
	}

	cols, n := dom12.Columns()
	specs := cols[:n]
	outFS, dateGap, colonW := FitColumnWidths(specs, true, 240, 20, func(fontSize float32) ReelTextWidths {
		return ReelTextWidths{RelDay: fontSize * 6, Month: fontSize * 3, CalDay: fontSize * 1.5, Year: fontSize * 2.5, Num2: fontSize * 1.4, Period: fontSize * 2}
	})
	if outFS > 14.5 || dateGap < 0 || colonW < 6 {
		t.Fatalf("FitColumnWidths narrow shrink/scale = fs:%v gap:%v colon:%v", outFS, dateGap, colonW)
	}
	if rem := ReelFooterRemainingWidth(400, 60, 50, true, 2); rem != 156 {
		t.Fatalf("ReelFooterRemainingWidth = %v, want 156", rem)
	}
}

func TestSteadyStateZeroAllocations(t *testing.T) {
	now := time.Date(2026, time.May, 10, 14, 15, 0, 0, time.UTC)
	month := MonthStart(now)
	val := Value{DateRange: DateRange{Start: utcDay(2026, time.May, 8), End: utcDay(2026, time.May, 15)}}
	rangeOpen := Value{DateRange: DateRange{Start: utcDay(2026, time.May, 10)}}
	cons := Constraints{
		Min:          utcDay(2026, time.January, 1),
		Max:          utcDay(2026, time.December, 31),
		DisabledDate: func(d time.Time) bool { return d.Day() == 13 },
	}

	var dayGrid DayGrid
	var unitGrid UnitGrid
	var proj [MaxProjectedReelSlots]ReelProjectedSlot

	dom := NewReelDomain(now, ReelCalendar, cons, false, false, 5)
	cols, n := dom.Columns()
	specs := cols[:n]
	var st ReelState
	st.Update(time.Time{}, now, dom, false, false, true, nil)

	assertZero := func(name string, fn func()) {
		t.Helper()
		allocs := testing.AllocsPerRun(50, fn)
		if allocs != 0 {
			t.Errorf("%s allocated %.1f times per run, want 0", name, allocs)
		}
	}

	assertZero("BuildDayGrid(2 months, range scan)", func() {
		BuildDayGrid(month, 2, ModeRange, rangeOpen, cons, time.Sunday, &dayGrid)
	})
	assertZero("BuildUnitGrid", func() {
		BuildUnitGrid(month, now, ModeMonth, false, val, cons, time.Sunday, &unitGrid)
	})
	assertZero("ResolveCellRole+CellRadii", func() {
		prev := ResolvePreview(val, time.Time{})
		role, ps := ResolveCellRole(val, now, false, prev)
		_ = CellRadii(6, role, ps, 3, false)
	})
	assertZero("MoveDay", func() {
		_, _ = MoveDay(now, AddCivilDays(now, 1), ModeRange, rangeOpen, cons, time.Sunday)
	})
	assertZero("ReelDomain.Columns", func() {
		_, _ = dom.Columns()
	})
	assertZero("ProjectReelSlots", func() {
		_ = ProjectReelSlots(5.25, 122.8, specs[3], &proj)
	})
	assertZero("TapReelSlot", func() {
		_, _ = TapReelSlot(5.0, 122.8, 42, 42, specs[3])
	})
	assertZero("ReelState.SyncColumns", func() {
		st.SyncColumns(dom, false)
	})
	assertZero("ReelState.StepColumn", func() {
		st.StepColumn(3, specs, 1, dom)
	})
	assertZero("AccumulateWheel", func() {
		_, _ = st.Cols[3].AccumulateWheel(12.5, true, false, now, 260*time.Millisecond, 42)
	})
}

func TestReelApplySlotDSTMissingHourCalibratesTarget(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("America/New_York tzdata unavailable: %v", err)
	}
	// 2026-03-08 02:00..02:59 does not exist in America/New_York; Go's time.Date
	// normalizes 02:30 back to 01:30 EST. The step must skip the missing
	// hour and keep the target aligned with the resulting draft.
	base := time.Date(2026, time.March, 8, 1, 30, 0, 0, ny)
	dom := NewReelDomain(base, ReelTime, Constraints{}, true, false, 5)
	cols, n := dom.Columns()
	var st ReelState
	st.Update(base, base, dom, false, false, true, nil)

	st.StepColumn(0, cols[:n], 1, dom)
	wantIdx := float32(dom.IndexFor(st.Draft, cols[0].Kind))
	if st.Cols[0].Target != wantIdx {
		t.Fatalf("DST missing hour left col.Target=%v while Draft=%v (index=%v)", st.Cols[0].Target, st.Draft, wantIdx)
	}
}

func TestReelMidnightDSTClampAndPresetStayOnAllowedDay(t *testing.T) {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Skipf("America/Sao_Paulo tzdata unavailable: %v", err)
	}
	// America/Sao_Paulo 2018-11-04 sprang forward at 00:00 -> 01:00.
	onlyDay := CivilDate(2018, time.November, 4, sp)
	cons := Constraints{Min: onlyDay, Max: onlyDay}
	prevInput := time.Date(2018, time.November, 3, 0, 30, 0, 0, sp)
	clamped, ok := clampMomentToValidDay(prevInput, onlyDay, onlyDay, cons, 1)
	if ok && !DayAllowed(clamped, onlyDay, onlyDay, cons) {
		t.Fatalf("clampMomentToValidDay returned disallowed day %v with ok=true", clamped)
	}
	if !ok || DateNumber(clamped) != 20181104 {
		t.Fatalf("clampMomentToValidDay = (%v, %v), want allowed instant on 2018-11-04", clamped, ok)
	}

	// ReelTime preset at 00:30 applied to 2018-11-04 draft must stay on 2018-11-04.
	draft := time.Date(2018, time.November, 4, 10, 0, 0, 0, sp)
	preset := time.Date(2018, time.November, 3, 0, 30, 0, 0, sp)
	got := ReelPresetTarget(preset, draft, draft, ReelTime, 5)
	if DateNumber(got) != 20181104 {
		t.Fatalf("ReelPresetTarget(ReelTime) crossed onto previous day %v, want 2018-11-04", got)
	}
}

func TestReelSnapAndClampPreserveFallBackSecondHour(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("America/New_York tzdata unavailable: %v", err)
	}
	// 2024-11-03 06:30 UTC is the SECOND 01:30 (-0500 EST) in America/New_York.
	second0130 := time.Date(2024, time.November, 3, 6, 30, 0, 0, time.UTC).In(ny)
	snapped := SnapMomentToStep(second0130, 5)
	if !snapped.Equal(second0130) {
		t.Fatalf("SnapMomentToStep shifted already-aligned fallback hour: got %v, want %v", snapped, second0130)
	}
	minD := CivilDate(2024, time.November, 1, ny)
	maxD := CivilDate(2024, time.November, 10, ny)
	clamped, ok := clampMomentToValidDay(second0130, minD, maxD, Constraints{}, 1)
	if !ok || !clamped.Equal(second0130) {
		t.Fatalf("clampMomentToValidDay shifted already-valid fallback hour: got (%v, %v), want %v", clamped, ok, second0130)
	}
}

func TestReelUpdateRefreshesSameNameDifferentRuleLocation(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("America/New_York tzdata unavailable: %v", err)
	}
	fixedNY := time.FixedZone("America/New_York", -5*3600)
	t1 := time.Date(2026, time.January, 2, 1, 0, 0, 0, ny)
	t2 := time.Date(2026, time.January, 2, 1, 0, 0, 0, fixedNY)

	var st ReelState
	dom1 := NewReelDomain(t1, ReelCalendar, Constraints{}, true, false, 5)
	st.Update(t1, t1, dom1, false, false, true, nil)

	// Switch to same-name FixedZone; Draft must adopt fixedNY location so moving to July stays -05:00.
	dom2 := NewReelDomain(t2, ReelCalendar, Constraints{}, true, false, 5)
	st.Update(t2, t2, dom2, false, false, true, nil)
	if st.Draft.Location() != fixedNY {
		t.Fatalf("ReelState.Update kept stale Location %p (%v), want fixedNY %p", st.Draft.Location(), st.Draft.Location(), fixedNY)
	}
	july := time.Date(2026, time.July, 2, 1, 0, 0, 0, st.Draft.Location())
	if _, off := july.Zone(); off != -5*3600 {
		t.Fatalf("July offset under replaced location = %d, want -18000", off)
	}
}

func TestNearestMinuteSlotMaxIntDoesNotOverflow(t *testing.T) {
	if got := NearestMinuteSlot(math.MaxInt, 5, 12); got != 11 {
		t.Fatalf("NearestMinuteSlot(MaxInt, 5, 12) = %d, want 11", got)
	}
}

func TestReelWideRangeActiveDragDynamicReclampPreservesCoordinateOrigin(t *testing.T) {
	baseDay := time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)
	minDay := baseDay
	maxDay := baseDay.AddDate(0, 0, 5000)
	day2046 := time.Date(2020, time.January, 1, 12, 0, 0, 0, time.UTC).AddDate(0, 0, 2046)
	day2048 := day2046.AddDate(0, 0, 2)
	day2049 := day2046.AddDate(0, 0, 3)
	day2050 := day2046.AddDate(0, 0, 4)

	for _, reduced := range []bool{true, false} {
		name := "motion"
		if reduced {
			name = "reduced"
		}
		t.Run(name, func(t *testing.T) {
			runScenario := func(escape bool) {
				var st ReelState
				consOpen := Constraints{Min: minDay, Max: maxDay}
				domOpen := NewReelDomain(day2046, reelRelative, consOpen, true, false, 5)
				st.Update(day2046, day2046, domOpen, false, false, reduced, nil)

				specBuf, specN := domOpen.Columns()
				specs := specBuf[:specN]
				st.BeginDrag(0, 200, domOpen)

				// Drag up 2 rows from slot 2046 to preview slot 2048.
				const rowH = float32(42)
				rawSlot, apply := st.Cols[0].UpdateDrag(-2*rowH, rowH)
				if !apply || rawSlot != 2048 {
					t.Fatalf("initial drag = (%d, %v), want (2048, true)", rawSlot, apply)
				}
				st.ApplySlot(0, specs, rawSlot, false, domOpen)
				if DateNumber(st.Draft) != DateNumber(day2048) {
					t.Fatalf("drag preview = %v, want %v", st.Draft, day2048)
				}

				// Dynamically block M+2048 while holding the drag; Resolve moves
				// Draft to M+2049 across the 2048 origin threshold.
				st.ConstraintGen++
				consBlocked := Constraints{
					Min: minDay,
					Max: maxDay,
					DisabledDate: func(d time.Time) bool {
						return DateNumber(d) == DateNumber(day2048)
					},
				}
				domBlocked := NewReelDomain(day2046, reelRelative, consBlocked, true, false, 5)
				st.Update(day2046, day2046, domBlocked, false, false, reduced, nil)
				// Mirror reel_card.go re-applying the active drag preview on constraint change.
				reapplySlot := st.Cols[0].SlotBase + int(math.Round(float64(st.Cols[0].DragRaw)))
				st.ApplySlot(0, specs, reapplySlot, false, domBlocked)
				if DateNumber(st.Draft) != DateNumber(day2049) {
					t.Fatalf("reclamped preview = %v (slotBase=%d dragRaw=%v), want %v",
						st.Draft, st.Cols[0].SlotBase, st.Cols[0].DragRaw, day2049)
				}
				if !st.Cols[0].Dragging || st.Cols[0].ForceJump {
					t.Fatalf("active drag disturbed during reclamp: dragging=%v forceJump=%v",
						st.Cols[0].Dragging, st.Cols[0].ForceJump)
				}

				if escape {
					if !st.AbortDrag(domBlocked) {
						t.Fatal("AbortDrag returned false")
					}
					if DateNumber(st.Draft) != DateNumber(day2046) {
						t.Fatalf("Escape rollback = %v, want %v", st.Draft, day2046)
					}
					return
				}

				// Continue dragging +2 more rows to M+2050, then release without fling.
				rawSlot, apply = st.Cols[0].UpdateDrag(-2*rowH, rowH)
				if !apply || rawSlot != 2050 {
					t.Fatalf("continued drag = (%d, %v), want (2050, true)", rawSlot, apply)
				}
				st.ApplySlot(0, specs, rawSlot, false, domBlocked)
				if DateNumber(st.Draft) != DateNumber(day2050) {
					t.Fatalf("continued drag draft = %v, want %v", st.Draft, day2050)
				}
				releaseSlot := st.Cols[0].ComputeFlingTarget(0, rowH, true, reduced, nil)
				if releaseSlot != 2050 {
					t.Fatalf("ComputeFlingTarget = %d, want 2050", releaseSlot)
				}
				st.ReleaseDrag(0, specs, releaseSlot, domBlocked)
				if DateNumber(st.Draft) != DateNumber(day2050) {
					t.Fatalf("released draft = %v, want %v", st.Draft, day2050)
				}
				if st.Cols[0].SlotBase != 2050 || st.Cols[0].Target != 0 {
					t.Fatalf("post-release rebase = (SlotBase=%d, Target=%v), want (2050, 0)",
						st.Cols[0].SlotBase, st.Cols[0].Target)
				}
			}
			runScenario(false)
			runScenario(true)
		})
	}
}

func TestMatchTypeaheadRelativeDayNumericShortCircuitsHostPredicate(t *testing.T) {
	minDay := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	maxDay := time.Date(2026, time.July, 31, 0, 0, 0, 0, time.UTC)
	draft := time.Date(2026, time.May, 1, 12, 0, 0, 0, time.UTC)
	calls := 0
	cons := Constraints{
		Min: minDay,
		Max: maxDay,
		DisabledDate: func(time.Time) bool {
			calls++
			return false
		},
	}
	dom := NewReelDomain(draft, reelRelative, cons, true, false, 5)
	buf, _ := dom.Columns()
	sp := buf[0]

	if _, ok := MatchTypeahead(sp, "0", draft, dom, ReelTypeaheadLabels{}); ok {
		t.Fatal("query \"0\" unexpectedly matched a day of month")
	}
	if calls != 0 {
		t.Fatalf("query \"0\" invoked DisabledDate %d times, want 0", calls)
	}

	calls = 0
	idx, ok := MatchTypeahead(sp, "30", draft, dom, ReelTypeaheadLabels{})
	if !ok || idx != 29 {
		t.Fatalf("query \"30\" = (%d, %v), want (29, true)", idx, ok)
	}
	if calls != 1 {
		t.Fatalf("query \"30\" invoked DisabledDate %d times, want 1", calls)
	}

	// Skipped civil day (Pacific/Apia 2011-12-30) must never invoke DisabledDate
	// on the missing slot or borrow Dec 31.
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skipf("Pacific/Apia tzdata unavailable: %v", err)
	}
	apiaMin := CivilDate(2011, time.December, 28, apia)
	apiaMax := CivilDate(2012, time.January, 10, apia)
	apiaDraft := time.Date(2011, time.December, 28, 12, 0, 0, 0, apia)
	apiaCalls := 0
	apiaDom := NewReelDomain(apiaDraft, reelRelative, Constraints{
		Min: apiaMin,
		Max: apiaMax,
		DisabledDate: func(time.Time) bool {
			apiaCalls++
			return false
		},
	}, true, false, 5)
	apiaBuf, _ := apiaDom.Columns()
	apiaSp := apiaBuf[0]
	if matched, ok := MatchTypeahead(apiaSp, "30", apiaDraft, apiaDom, ReelTypeaheadLabels{}); ok {
		t.Fatalf("skipped Apia Dec 30 unexpectedly matched slot %d", matched)
	}
	if apiaCalls != 0 {
		t.Fatalf("skipped Apia Dec 30 invoked DisabledDate %d times, want 0", apiaCalls)
	}
}
