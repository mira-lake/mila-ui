package calendarcore

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

var (
	dstLocOnce sync.Once
	dstLocs    [4]*time.Location
)

func rangeFuzzLocation(sel uint8) *time.Location {
	dstLocOnce.Do(func() {
		dstLocs[0] = time.UTC
		for i, name := range []string{"America/Sao_Paulo", "America/Santiago", "Pacific/Apia"} {
			loc, err := time.LoadLocation(name)
			if err != nil {
				loc = time.UTC
			}
			dstLocs[i+1] = loc
		}
	})
	return dstLocs[sel%4]
}

func fuzzLocation(sel uint8) *time.Location {
	switch sel % 4 {
	case 0:
		return time.UTC
	case 1:
		return time.FixedZone("UTC+09", 9*3600)
	case 2:
		return time.FixedZone("UTC-05", -5*3600)
	default:
		return time.FixedZone("UTC+0530", 5*3600+1800)
	}
}

func FuzzCivilAndShiftMonth(f *testing.F) {
	f.Add(2024, 2, 29, 1, 12, uint8(0), uint8(0))
	f.Add(2026, 1, 31, 1, -1, uint8(1), uint8(1))
	f.Add(2000, 2, 29, 48, 0, uint8(2), uint8(2))
	f.Add(1900, 3, 31, -1, -365, uint8(3), uint8(3))
	f.Add(0, 12, 31, 1, 2, uint8(0), uint8(4))
	f.Add(-13, 1, 1, -12, 7, uint8(0), uint8(5))
	f.Add(9999, 12, 31, -120, -400, uint8(1), uint8(6))

	f.Fuzz(func(t *testing.T, year, month, day, shiftM, addD int, locSel, weekday uint8) {
		// Clamp to realistic proleptic Gregorian bounds without int64 Unix overflow.
		year = -5000 + ModFloor(year, 15001)
		m := time.Month(1 + ModFloor(month, 12))
		maxDay := DaysInMonth(year, m)
		if maxDay < 28 || maxDay > 31 {
			t.Fatalf("invalid DaysInMonth(%d, %v) = %d", year, m, maxDay)
		}
		dVal := 1 + ModFloor(day, maxDay)
		shiftM = -2400 + ModFloor(shiftM, 4801)
		addD = -2000 + ModFloor(addD, 4001)
		loc := fuzzLocation(locSel)
		first := time.Weekday(weekday % 7)

		d := CivilDate(year, m, dVal, loc)
		if !Civil(d).Equal(d) {
			t.Fatalf("Civil not idempotent for %v", d)
		}

		shifted := ShiftMonth(d, shiftM)
		if !Civil(shifted).Equal(shifted) {
			t.Fatalf("ShiftMonth(%v, %d) = %v not civil", d, shiftM, shifted)
		}
		if shifted.Day() > DaysInMonth(shifted.Year(), shifted.Month()) {
			t.Fatalf("ShiftMonth day %d exceeds month length", shifted.Day())
		}
		wantMonthIdx := MonthIndex(d) + shiftM
		if gotMonthIdx := MonthIndex(shifted); gotMonthIdx != wantMonthIdx {
			t.Fatalf("ShiftMonth(%v, %d) month index = %d, want %d", d, shiftM, gotMonthIdx, wantMonthIdx)
		}

		added := AddCivilDays(d, addD)
		if got := DateDays(d, added) - 1; got != addD {
			t.Fatalf("DateDays(%v, %v)-1 = %d, want %d", d, added, got, addD)
		}
		if DateDays(d, added)+DateDays(added, d) != 2 {
			t.Fatalf("DateDays antisymmetry violated for %v and %v", d, added)
		}
		if DiffAbsDays(d, added) != DiffAbsDays(added, d) {
			t.Fatalf("DiffAbsDays symmetry violated")
		}

		yg := YearGridStart(year)
		if yg > year || year >= yg+12 {
			t.Fatalf("YearGridStart(%d) = %d out of 12-year bracket", year, yg)
		}

		wo := WeekOffset(d, first)
		if wo < 0 || wo > 6 {
			t.Fatalf("WeekOffset = %d out of [0,6]", wo)
		}
		for _, mode := range []Mode{ModeDay, ModeWeek, ModeMonth, ModeQuarter, ModeYear} {
			u := DateUnit(d, mode, first)
			if DateNumber(u.Start) > DateNumber(d) || DateNumber(d) > DateNumber(u.End) {
				t.Fatalf("DateUnit(%v, %v) = %v..%v does not contain day", d, mode, u.Start, u.End)
			}
		}
	})
}

func FuzzRangeOracleAndGrid(f *testing.F) {
	f.Add(2026, 3, 15, 0, 2, -10, 40, 0, uint8(0), uint8(0), uint64(0x10101))
	f.Add(2024, 2, 27, 0, 1, -20, 20, 5, uint8(1), uint8(0), uint64(0x8))
	f.Add(2026, 5, 1, 1, 2, -60, 60, 3, uint8(6), uint8(0), uint64(0x5555))
	f.Add(2020, 1, 1, 120, 1, 0, 0, 0, uint8(0), uint8(0), uint64(0))
	f.Add(1, 1, 2, -2, 1, 0, 0, 0, uint8(0), uint8(0), uint64(0))
	// Non-UTC midnight DST transitions (Sao Paulo 2018-11-04, Santiago 2024-09-08, Apia 2011-12-28).
	f.Add(2018, 11, 4, 0, 2, -20, 20, 14, uint8(0), uint8(1), uint64(0x202))
	f.Add(2024, 9, 8, 0, 1, -15, 15, 10, uint8(1), uint8(2), uint64(0x404))
	f.Add(2011, 12, 28, 0, 1, -10, 10, 14, uint8(0), uint8(3), uint64(0x101))

	f.Fuzz(func(t *testing.T, year, month, day, monthShift, monthsReq, minOff, maxOff, maxDays int, firstW, locSel uint8, mask uint64) {
		year = 1 + ModFloor(year, 3000)
		m := time.Month(1 + ModFloor(month, 12))
		dVal := 1 + ModFloor(day, DaysInMonth(year, m))
		monthShift = -18 + ModFloor(monthShift, 37)
		months := 1 + ModFloor(monthsReq, 2)
		first := time.Weekday(firstW % 7)
		loc := rangeFuzzLocation(locSel)

		start := CivilDate(year, m, dVal, loc)
		viewMonth := MonthStart(ShiftMonth(start, monthShift))

		var minTime, maxTime time.Time
		if minOff != 0 {
			minTime = AddCivilDays(start, -180+ModFloor(minOff, 361))
		}
		if maxOff != 0 {
			maxTime = AddCivilDays(start, -180+ModFloor(maxOff, 361))
		}
		if maxDays < 0 {
			maxDays = 0
		} else if maxDays > 4000 {
			maxDays = 4000
		}

		cons := Constraints{
			Min:     minTime,
			Max:     maxTime,
			MaxDays: maxDays,
		}
		if mask != 0 {
			cons.DisabledDate = func(d time.Time) bool {
				bit := ModFloor(int(CivilSerial(d)), 64)
				return (mask>>uint(bit))&1 != 0
			}
		}

		val := Value{DateRange: DateRange{Start: start}}
		var grid DayGrid
		BuildDayGrid(viewMonth, months, ModeRange, val, cons, first, &grid)

		total := grid.Months * SlotsPerMonth
		for slot := range total {
			if grid.Hidden[slot] {
				continue
			}
			day := grid.Days[slot]
			oracle := AllowsDay(ModeRange, val, cons, first, day)
			if grid.Allowed[slot] != oracle {
				t.Fatalf("grid slot %d (%v): Allowed=%v, oracle=%v (start=%v view=%v months=%d)",
					slot, day, grid.Allowed[slot], oracle, start, viewMonth, months)
			}

			// Verify OrderedRange symmetry and CellRole/CellRadii safety.
			r1 := OrderedRange(start, day)
			r2 := OrderedRange(day, start)
			if !SameDate(r1.Start, r2.Start) || !SameDate(r1.End, r2.End) || DateNumber(r1.Start) > DateNumber(r1.End) {
				t.Fatalf("OrderedRange invariant broken for %v and %v", start, day)
			}
			prev := ResolvePreview(val, day)
			role, ps := ResolveCellRole(val, day, ChosenDate(val, day, ModeRange), prev)
			radii := CellRadii(6, role, ps, slot%7, (mask&1) != 0)
			for _, rv := range radii {
				if rv < 0 || rv > 6 {
					t.Fatalf("invalid radius %v", radii)
				}
			}
		}

		// Verify FindRangeStep matches brute-force directional scan whenever handled.
		for _, dir := range []int{-1, 1} {
			origin := viewMonth
			target, found, handled := FindRangeStep(ModeRange, val, cons, origin, dir, 45)
			if !handled {
				continue
			}
			var want time.Time
			wantFound := false
			cur := origin
			for range 45 {
				if AllowsDay(ModeRange, val, cons, first, cur) {
					want = cur
					wantFound = true
					break
				}
				cur = AddCivilDays(cur, dir)
			}
			if found != wantFound || (found && !SameDate(target, want)) {
				t.Fatalf("FindRangeStep(dir=%d, origin=%v) = (%v, %v), brute-force = (%v, %v)",
					dir, origin, target, found, want, wantFound)
			}
		}
	})
}

func FuzzReelScrollSnapAndSlots(f *testing.F) {
	f.Add(uint8(0), true, false, 5, float32(18.5), float32(-220), true, int(1), uint64(0xAA))
	f.Add(uint8(1), false, true, 15, float32(-45.0), float32(900), false, int(-3), uint64(0x11))
	f.Add(uint8(2), true, false, 1, float32(0), float32(0), true, int(7), uint64(0))
	f.Add(uint8(1), false, false, 30, float32(math.NaN()), float32(math.Inf(1)), true, int(100), uint64(0xFFFF))

	f.Fuzz(func(t *testing.T, layoutByte uint8, twentyFour, ymd bool, minuteStep int, wheelDY, flingVY float32, precise bool, stepDelta int, mask uint64) {
		layout := ReelLayout(layoutByte % 3)
		now := time.Date(2026, time.May, 10, 14, 15, 0, 0, time.UTC)
		cons := Constraints{}
		if mask != 0 {
			cons.DisabledDate = func(d time.Time) bool {
				bit := ModFloor(int(CivilSerial(d)), 64)
				return (mask>>uint(bit))&1 != 0
			}
		}
		dom := NewReelDomain(now, layout, cons, twentyFour, ymd, minuteStep)
		cols, n := dom.Columns()
		specs := cols[:n]

		var st ReelState
		st.Update(time.Time{}, now, dom, false, false, false, nil)

		// Exercise clampMomentToValidDay invariant.
		if clamped, ok := clampMomentToValidDay(now, dom.MinDay, dom.MaxDay, cons, dom.MinuteStep); ok {
			if !DayAllowed(clamped, dom.MinDay, dom.MaxDay, cons) {
				t.Fatalf("clampMomentToValidDay returned ok=true for disallowed day %v", clamped)
			}
		}

		// Exercise wheel, drag/fling, step, Home/End, cylinder projection & tap hit-test on every column.
		rowH, _, _, radius := StageMetrics(false, false)
		stepDelta = -40 + ModFloor(stepDelta, 81)
		for i, sp := range specs {
			// ModFloor & NearestReelSlot invariants.
			if sp.Count > 0 {
				mf := ModFloor(stepDelta, sp.Count)
				if mf < 0 || mf >= sp.Count {
					t.Fatalf("ModFloor(%d, %d) = %d out of range", stepDelta, sp.Count, mf)
				}
				if sp.Cyclic {
					want := ModFloor(stepDelta, sp.Count)
					ns := NearestReelSlot(st.Cols[i].Target, want, sp)
					if ModFloor(ns, sp.Count) != want {
						t.Fatalf("NearestReelSlot(%v, %d, count=%d) = %d has wrong residue", st.Cols[i].Target, want, sp.Count, ns)
					}
					if kernelbase.IsFinite32(st.Cols[i].Target) {
						diff := ns - int(math.Round(float64(st.Cols[i].Target)))
						if diff > sp.Count/2 || diff < -sp.Count/2 {
							t.Fatalf("NearestReelSlot jump %d exceeds half-turn %d", diff, sp.Count/2)
						}
					}
				}
			}

			steps, _ := st.Cols[i].AccumulateWheel(wheelDY, precise, false, now, 260*time.Millisecond, rowH)
			if !kernelbase.IsFinite32(st.Cols[i].WheelAcc) {
				t.Fatalf("non-finite WheelAcc after AccumulateWheel(%v)", wheelDY)
			}
			if steps != 0 {
				st.StepColumn(i, specs, max(-30, min(30, steps)), dom)
			}

			st.BeginDrag(i, 100, dom)
			if raw, ok := st.Cols[i].UpdateDrag(wheelDY, rowH); ok {
				st.ApplySlot(i, specs, raw, false, dom)
			}
			flingSlot := st.Cols[i].ComputeFlingTarget(flingVY, rowH, true, false, func(pos, vel float32) float32 {
				return pos + vel*0.3
			})
			st.ReleaseDrag(i, specs, flingSlot, dom)

			st.StepColumn(i, specs, stepDelta, dom)
			st.ApplySlot(i, specs, HomeEndSlot(sp, st.Draft, st.Cols[i].Target, true), true, dom)
			st.ApplySlot(i, specs, HomeEndSlot(sp, st.Draft, st.Cols[i].Target, false), true, dom)

			if canon, snapped := CanonicalCyclicTarget(st.Cols[i].Target, st.Cols[i].Target, sp.Count, sp.Cyclic, true); snapped {
				if canon < 0 || int(canon) >= sp.Count {
					t.Fatalf("CanonicalCyclicTarget = %v out of [0, %d)", canon, sp.Count)
				}
			}

			var proj [MaxProjectedReelSlots]ReelProjectedSlot
			cnt := ProjectReelSlots(st.Cols[i].Shown, radius, sp, &proj)
			if cnt < 0 || cnt > MaxProjectedReelSlots {
				t.Fatalf("ProjectReelSlots count = %d", cnt)
			}
			for j := range cnt {
				ps := proj[j]
				if ps.EntryIdx < 0 || ps.EntryIdx >= sp.Count {
					t.Fatalf("projected EntryIdx %d out of [0, %d)", ps.EntryIdx, sp.Count)
				}
				if !kernelbase.IsFinite32(ps.YOff) || !kernelbase.IsFinite32(ps.ScaleX) || !kernelbase.IsFinite32(ps.ScaleY) || !kernelbase.IsFinite32(ps.Alpha) {
					t.Fatalf("non-finite projection %+v", ps)
				}
			}
			if tapSlot, ok := TapReelSlot(st.Cols[i].Shown, radius, rowH, wheelDY, sp); ok && !sp.Cyclic {
				if tapSlot < 0 || tapSlot >= sp.Count {
					t.Fatalf("non-cyclic TapReelSlot %d out of [0, %d)", tapSlot, sp.Count)
				}
			}
		}
	})
}

func FuzzReelTypeahead(f *testing.F) {
	f.Add("2026", int(1926), int(111), uint8(3), true)
	f.Add("-12", int(-200), int(350), uint8(3), false)
	f.Add("00", int(1926), int(111), uint8(4), false)
	f.Add("nov", int(1926), int(111), uint8(1), false)
	f.Add("٣٥", int(1926), int(111), uint8(5), true)
	f.Add("+2026", int(1926), int(111), uint8(3), true)

	f.Fuzz(func(t *testing.T, raw string, minYear, count int, kindByte uint8, twentyFour bool) {
		minYear = -500 + ModFloor(minYear, 3000)
		count = 1 + ModFloor(count, 400)
		now := time.Date(2026, time.May, 10, 14, 15, 0, 0, time.UTC)
		dom := NewReelDomain(now, ReelCalendar, Constraints{
			Min: utcDay(minYear, time.January, 1),
			Max: utcDay(minYear+count-1, time.December, 31),
		}, twentyFour, false, 5)
		kind := ReelColKind(kindByte % 7)
		sp := ReelColSpec{Kind: kind, Count: count}
		switch kind {
		case ReelColMonth:
			sp.Count = 12
		case ReelColCalendarDay:
			sp.Count = 31
		case ReelColHour:
			if twentyFour {
				sp.Count = 24
			} else {
				sp.Count = 12
			}
		case ReelColMinute:
			sp.Count = 12
		case ReelColPeriod:
			sp.Count = 2
		case ReelColRelativeDay:
			dom = NewReelDomain(now, reelRelative, Constraints{}, twentyFour, false, 5)
			sp.Count = max(1, DateDays(dom.MinDay, dom.MaxDay))
		}

		// Fold runes as real input does, and also test raw string directly.
		var col ReelColumnState
		col.AppendTypeahead(raw, now, 750*time.Millisecond)
		labels := ReelTypeaheadLabels{
			AMText:      "AM",
			PMText:      "PM",
			MonthsShort: [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
			MonthsLong:  [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		}
		for _, q := range []string{raw, string(col.TypeBuf)} {
			if idx, ok := MatchTypeahead(sp, q, now, dom, labels); ok {
				if idx < 0 || idx >= sp.Count {
					t.Fatalf("MatchTypeahead(kind=%v, q=%q) = %d out of [0, %d)", kind, q, idx, sp.Count)
				}
			}
		}

		// Direct parity oracle for matchYearPrefix on non-negative digit strings.
		folded := string(col.TypeBuf)
		if n, err := strconv.Atoi(folded); err == nil && n >= 0 {
			gotIdx, gotOK := matchYearPrefix(minYear, count, folded, n)
			wantIdx, wantOK := 0, false
			for i := range count {
				yrStr := strconv.Itoa(minYear + i)
				if yrStr == folded || (len(folded) >= 3 && strings.HasPrefix(yrStr, folded)) {
					wantIdx, wantOK = i, true
					break
				}
			}
			if gotOK != wantOK || gotIdx != wantIdx {
				t.Fatalf("matchYearPrefix(%d, %d, %q) = (%d, %v), want (%d, %v)", minYear, count, folded, gotIdx, gotOK, wantIdx, wantOK)
			}
		}
	})
}

func FuzzCalendarNavAndSelection(f *testing.F) {
	f.Add(2026, 3, 15, uint8(2), uint8(0), uint8(1), false, uint64(0x10101), int(7))
	f.Add(2024, 2, 29, uint8(1), uint8(6), uint8(9), true, uint64(0x5555), int(14))
	f.Add(2026, 5, 1, uint8(3), uint8(1), uint8(4), false, uint64(0), int(3))
	f.Add(2026, 12, 31, uint8(6), uint8(0), uint8(8), true, uint64(0xFF), int(0))

	f.Fuzz(func(t *testing.T, year, month, day int, modeByte, firstW, keyByte uint8, rtl bool, mask uint64, maxDays int) {
		year = 1900 + ModFloor(year, 250)
		m := time.Month(1 + ModFloor(month, 12))
		dVal := 1 + ModFloor(day, DaysInMonth(year, m))
		mode := Mode(modeByte % 7)
		first := time.Weekday(firstW % 7)
		navKey := DayNavKey(keyByte % 10)
		if maxDays < 0 {
			maxDays = 0
		} else if maxDays > 60 {
			maxDays = 60
		}

		seed := CivilDate(year, m, dVal, time.UTC)
		cons := Constraints{
			Min:     AddCivilDays(seed, -90),
			Max:     AddCivilDays(seed, 90),
			MaxDays: maxDays,
		}
		if mask != 0 {
			cons.DisabledDate = func(d time.Time) bool {
				bit := ModFloor(int(CivilSerial(d)), 64)
				return (mask>>uint(bit))&1 != 0
			}
		}

		var nav CalendarNav
		var val Value
		nav.Sync(val, seed, mode, 1, time.Time{})

		// Exercise keyboard day step: when StepDayKey succeeds, cursor must be allowed and civil.
		if nav.StepDayKey(nav.Cursor, navKey, first, rtl, mode, val, cons, nil) {
			if !Civil(nav.Cursor).Equal(nav.Cursor) {
				t.Fatalf("StepDayKey cursor %v not civil", nav.Cursor)
			}
			if !AllowsDay(mode, val, cons, first, nav.Cursor) {
				t.Fatalf("StepDayKey landed on disallowed day %v", nav.Cursor)
			}
		}

		// Exercise selection transitions: TryPick only succeeds when Constraints allow the pick.
		if next, ok := TryPick(val, nav.Cursor, mode, cons, first); ok {
			if !cons.Allows(nav.Cursor) {
				t.Fatalf("TryPick accepted disallowed day %v", nav.Cursor)
			}
			if mode != ModeMultiple && !next.End.IsZero() && !cons.AllowsRange(next.DateRange) {
				t.Fatalf("TryPick accepted disallowed range %+v", next.DateRange)
			}
			if mode == ModeMultiple {
				for i := 1; i < len(next.Days); i++ {
					if DateNumber(next.Days[i-1]) >= DateNumber(next.Days[i]) {
						t.Fatalf("ModeMultiple Days not strictly sorted: %v", next.Days)
					}
				}
			}
			val = next
		}

		// Exercise second pick in Range mode (including reversed endpoint).
		if mode == ModeRange && !val.Start.IsZero() && val.End.IsZero() {
			other := AddCivilDays(seed, -5)
			if next, ok := TryPick(val, other, mode, cons, first); ok {
				if DateNumber(next.Start) > DateNumber(next.End) {
					t.Fatalf("Range pick produced reversed endpoints: %+v", next.DateRange)
				}
				if !cons.AllowsRange(next.DateRange) {
					t.Fatalf("Range pick accepted invalid range: %+v", next.DateRange)
				}
			}
		}

		// Exercise unit grid and cursor clamping.
		if mode < ModeMonth {
			nav.ToggleZoom(nav.Month, 0, cons)
			nav.StepUnitPage(mode, Constraints{}, 1)
		}
		var ug UnitGrid
		BuildUnitGrid(nav.PageMonth(), seed, mode, nav.Zoom, val, cons, first, &ug)
		if nav.Zoom && ug.Dates[0].Year() != nav.PageMonth().Year() {
			t.Fatal("unit grid did not follow the browsed year")
		}
		idx, _ := ClampUnitCursor(nav.UnitCursor, ug.Count, &ug.Enabled)
		if idx == -1 {
			if slices.Contains(ug.Enabled[:ug.Count], true) {
				t.Fatal("ClampUnitCursor missed an enabled unit")
			}
		} else if idx < 0 || idx >= ug.Count || !ug.Enabled[idx] {
			t.Fatalf("ClampUnitCursor returned invalid unit %d for %+v", idx, ug)
		}
		if stepped, ok := StepUnitCursor(idx, 1, ug.Count, &ug.Enabled); ok {
			if stepped < 0 || stepped >= ug.Count || !ug.Enabled[stepped] {
				t.Fatalf("StepUnitCursor returned invalid/disabled slot %d", stepped)
			}
		}
	})
}
