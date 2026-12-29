package calendarcore

import (
	"math"
	"testing"
	"time"
)

func reelZone(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestReelReleaseKeepsTurnAndOrigin(t *testing.T) {
	for _, tc := range []struct {
		name              string
		start             time.Time
		layout            ReelLayout
		col, preview, end int
		want              time.Time
	}{
		{"minute", utcDay(2026, 1, 1), ReelTime, 1, 4, 4, utcDay(2026, 1, 1).Add(40 * time.Minute)},
		{"through February", utcDay(2026, 1, 31), ReelCalendar, 0, 1, 2, utcDay(2026, 3, 31)},
		{"back to January", utcDay(2026, 1, 31), ReelCalendar, 0, 1, 0, utcDay(2026, 1, 31)},
		{"leap year", utcDay(2024, 2, 29), ReelCalendar, 2, 101, 104, utcDay(2028, 2, 29)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewReelDomain(tc.start, tc.layout, Constraints{}, true, false, 10)
			cols, n := p.Columns()
			var s ReelState
			s.Update(tc.start, tc.start, p, false, false, false, nil)
			s.BeginDrag(tc.col, 0, p)
			c := &s.Cols[tc.col]
			c.DragMoved = true
			c.Shown = float32(tc.preview)
			s.ApplySlot(tc.col, cols[:n], tc.preview, false, p)
			s.ReleaseDrag(tc.col, cols[:n], tc.end, p)
			if !s.Draft.Equal(tc.want) || c.Target != float32(tc.end) {
				t.Fatalf("draft %v target %g, want %v at %d", s.Draft, c.Target, tc.want, tc.end)
			}
		})
	}
}

func TestReelZoneTransitions(t *testing.T) {
	ny := reelZone(t, "America/New_York")
	second := time.Date(2026, 11, 1, 6, 30, 0, 0, time.UTC).In(ny)
	for _, tc := range []struct {
		name       string
		start      time.Time
		col, delta int
		want       time.Time
	}{
		{"forward", time.Date(2026, 3, 8, 1, 30, 0, 0, ny), 0, 1, time.Date(2026, 3, 8, 3, 30, 0, 0, ny)},
		{"reverse", time.Date(2026, 3, 8, 3, 30, 0, 0, ny), 0, -1, time.Date(2026, 3, 8, 1, 30, 0, 0, ny)},
		{"fold", second, 1, 1, second.Add(5 * time.Minute)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewReelDomain(tc.start, ReelTime, Constraints{}, true, false, 5)
			cols, n := p.Columns()
			var s ReelState
			s.Update(tc.start, tc.start, p, false, false, false, nil)
			s.StepColumn(tc.col, cols[:n], tc.delta, p)
			if !s.Draft.Equal(tc.want) {
				t.Fatalf("step = %v, want %v", s.Draft, tc.want)
			}
		})
	}
	t.Run("midnight", func(t *testing.T) {
		start := time.Date(2018, 11, 4, 1, 30, 0, 0, reelZone(t, "America/Sao_Paulo"))
		p := NewReelDomain(start, ReelTime, Constraints{}, true, false, 5)
		cols, n := p.Columns()
		var s ReelState
		s.Update(start, start, p, false, false, false, nil)
		s.StepColumn(0, cols[:n], -1, p)
		if !SameDate(start, s.Draft) || s.Draft.Hour() != 23 {
			t.Errorf("backward hour = %v", s.Draft)
		}
		if got, _, _ := p.candidateForSlot(start, start, cols[0], 0); !SameDate(got, start) {
			t.Errorf("midnight slot = %v", got)
		}
	})
	t.Run("reload", func(t *testing.T) {
		var s ReelState
		p := NewReelDomain(second, ReelTime, Constraints{}, true, false, 5)
		s.Update(second, second, p, false, false, false, nil)
		s.BeginDrag(1, 0, p)
		loc := reelZone(t, ny.String())
		s.Update(second.In(loc), second, p, false, false, false, nil)
		if !s.Draft.Equal(second) || s.Draft.Location() != loc {
			t.Errorf("reloaded %v", s.Draft)
		}
		s.AbortDrag(p)
		if s.Draft.Location() != loc {
			t.Error("rollback restored stale zone")
		}
	})
	t.Run("changed rules", func(t *testing.T) {
		var s ReelState
		value := time.Date(2026, 3, 8, 1, 30, 0, 0, time.FixedZone(ny.String(), -5*3600))
		p := NewReelDomain(value, ReelTime, Constraints{}, true, false, 5)
		s.Update(value, value, p, false, false, false, nil)
		cols, n := p.Columns()
		s.StepColumn(0, cols[:n], 1, p)
		s.Update(value.In(ny), value, p, false, false, true, nil)
		if s.Draft.Location() != ny || s.Draft.Hour() != 3 || s.Cols[0].Target != 3 || s.Cols[1].Target != float32(s.Draft.Minute()/5) {
			t.Fatalf("draft %v, hour/minute slots %g/%g", s.Draft, s.Cols[0].Target, s.Cols[1].Target)
		}
	})
}

func TestReelReconfiguration(t *testing.T) {
	now := utcDay(2026, 5, 10)
	p := NewReelDomain(now, ReelCalendar, Constraints{}, true, false, 5)
	for _, reseed := range []bool{true, false} {
		var s ReelState
		old := p
		if reseed {
			old.Layout = ReelTime
		}
		s.Update(now, now, old, false, false, false, nil)
		next := p
		next.YMDOrder = true
		value := now
		want := 2
		if reseed {
			value = now.Add(time.Hour)
			want = 4
		} else {
			s.BeginDrag(0, 0, p)
		}
		calls := 0
		_, seed, changed := s.Update(value, now, next, false, !reseed, false, func() int { calls++; return 1 })
		if seed != reseed || !changed || calls != 1 || !s.RequestFocus || s.FocusCol != want {
			t.Errorf("reseed=%v changed=%v calls=%d focus=%v/%d, want %d", seed, changed, calls, s.RequestFocus, s.FocusCol, want)
		}
	}
	var s ReelState
	s.Update(now, now, p, false, false, false, nil)
	c := &s.Cols[1]
	c.AppendTypeahead("1", now, time.Second)
	c.AccumulateWheel(24, true, false, now, time.Second, 42)
	s.Update(now, now, p, false, false, false, nil)
	if len(c.TypeBuf) != 1 || c.WheelAcc != 24 {
		t.Error("ordinary redraw cleared input")
	}
	p.MinDay = now
	s.Update(now, now, p, false, false, false, nil)
	if len(c.TypeBuf) != 0 || c.WheelAcc != 0 {
		t.Error("bounds change retained pending input")
	}
}

func TestReelSpeechSessions(t *testing.T) {
	now := utcDay(2026, 5, 10)
	p := NewReelDomain(now, ReelTime, Constraints{}, true, false, 5)
	cols, n := p.Columns()
	var s ReelState
	s.Update(now, now, p, false, false, false, nil)
	for range 2 {
		s.StepColumn(0, cols[:n], 1, p)
		if _, ok := s.ConsumeAnnouncement("one", ""); !ok {
			t.Error("missed announcement")
		}
		s.Reset(now, now, p, false)
	}
	s.StepColumn(0, cols[:n], 1, p)
	s.Update(now.Add(2*time.Hour), now, p, false, false, false, nil)
	if s.PendingSpeak || s.Announced != "" {
		t.Error("external update retained speech")
	}
}

func TestReelWheelAndProjectionLimits(t *testing.T) {
	for _, v := range []float32{math.MaxFloat32, -math.MaxFloat32} {
		var c ReelColumnState
		c.AccumulateWheel(v, true, false, time.Time{}, time.Second, 42)
		if n, _ := c.AccumulateWheel(float32(math.Copysign(1, float64(v))), true, false, time.Time{}, time.Second, 42); n != 0 {
			t.Errorf("residual step %d", n)
		}
	}
	sp := ReelColSpec{Count: 12, Cyclic: true}
	for pos, want := range map[float32]int{-.4: -6, .4: 6, 0: 6, -12.4: -18} {
		if got := NearestReelSlot(pos, 6, sp); got != want {
			t.Errorf("nearest to %g = %d, want %d", pos, got, want)
		}
	}
	p := ReelDomain{Layout: ReelCalendar}
	cols, n := p.Columns()
	for _, width := range []float32{1, 6, 150, 180} {
		_, gap, colon := FitColumnWidths(cols[:n], true, width, 17, func(float32) ReelTextWidths {
			return ReelTextWidths{Month: 42, CalDay: 22, Year: 36, Num2: 20, Period: 20}
		})
		sum := gap + colon
		for _, sp := range cols[:n] {
			sum += sp.Width
		}
		if sum > width {
			t.Errorf("width %g exceeds %g", sum, width)
		}
	}
}

func TestReelSearchBudget(t *testing.T) {
	now := utcDay(2026, 5, 10)
	calls := 0
	p := NewReelDomain(now, reelRelative, Constraints{Min: now.AddDate(-3, 0, 0), Max: now.AddDate(3, 0, 0), DisabledDate: func(time.Time) bool { calls++; return true }}, true, false, 5)
	var s ReelState
	for range 2 {
		calls = 0
		valid, _, _ := s.Update(now, now, p, false, false, false, nil)
		if valid || calls > 2*MaxReelDateSearchDays+1 {
			t.Errorf("blocked update valid=%v calls=%d", valid, calls)
		}
	}
	calls = 0
	cols, _ := p.Columns()
	p.StepSlot(now, cols[0], cols[0].Count-2, 1)
	if calls != 1 {
		t.Errorf("last day checked %d times", calls)
	}
}

func TestReelWideRelativeStep(t *testing.T) {
	minDay := utcDay(1, 1, 2)
	now := AddCivilDays(minDay, 1<<24)
	p := NewReelDomain(now, reelRelative, Constraints{Min: minDay}, true, false, 5)
	cols, n := p.Columns()
	var s ReelState
	s.Update(now, now, p, false, false, false, nil)
	for i := 1; i <= 3; i++ {
		s.StepColumn(0, cols[:n], 1, p)
		if !SameDate(s.Draft, AddCivilDays(now, i)) {
			t.Fatalf("step %d reached %v", i, s.Draft)
		}
	}
}

func TestReelWideProjectionAndTap(t *testing.T) {
	sp := ReelColSpec{Kind: ReelColRelativeDay, Count: 1 << 25}
	var slots [MaxProjectedReelSlots]ReelProjectedSlot
	row, _, _, radius := StageMetrics(false, false)
	for _, tc := range []struct {
		base  int
		shown float32
	}{
		{0, 1 << 24},
		{1 << 24, 0},
		{1 << 24, 1.25},
	} {
		sp.SlotBase = tc.base
		center := tc.base + int(math.Round(float64(tc.shown)))
		n := ProjectReelSlots(tc.shown, radius, sp, &slots)
		if n < 3 || slots[n/2].Slot != center {
			t.Fatalf("projection at %v missed center %d: %v", tc, center, slots[:n])
		}
		for i, slot := range slots[:n] {
			if i > 0 && slot.YOff <= slots[i-1].YOff {
				t.Fatalf("slots overlap at %v", slot)
			}
			if slot.Slot != center {
				if got, ok := TapReelSlot(tc.shown, radius, row, slot.YOff, sp); !ok || got != slot.Slot {
					t.Fatalf("slot %d tapped %d", slot.Slot, got)
				}
			}
		}
	}
}

func TestReelSlowDragAcrossWideBounds(t *testing.T) {
	minDay := utcDay(1, 1, 2)
	for _, now := range []time.Time{utcDay(2026, 5, 10), AddCivilDays(minDay, 1<<20), AddCivilDays(minDay, 1<<24)} {
		p := NewReelDomain(now, reelRelative, Constraints{Min: minDay}, true, false, 5)
		cols, n := p.Columns()
		for _, row := range []int{42, 36, 34} {
			for _, dy := range []int{-1, 1} {
				var s ReelState
				s.Update(now, now, p, false, false, false, nil)
				s.BeginDrag(0, 0, p)
				col := &s.Cols[0]
				for range row {
					if slot, apply := col.UpdateDrag(float32(dy), float32(row)); apply {
						s.ApplySlot(0, cols[:n], slot, false, p)
					}
				}
				want := AddCivilDays(now, -dy)
				if !SameDate(s.Draft, want) {
					t.Errorf("from %v, %d moves of %+d DIP reached %v, want %v", now, row, dy, s.Draft, want)
				}
			}
		}
	}
}

func TestReelReducedMotionDynamicConstraintPreservesActiveDragAndRollback(t *testing.T) {
	now := time.Date(2026, time.May, 10, 12, 0, 0, 0, time.UTC)
	dom1 := NewReelDomain(now, reelRelative, Constraints{}, true, false, 5)
	cols, n := dom1.Columns()
	var st ReelState
	st.Update(now, now, dom1, false, false, true, nil)

	st.BeginDrag(0, 100, dom1)
	slot, apply := st.Cols[0].UpdateDrag(-84, 42)
	if !apply {
		t.Fatal("UpdateDrag(-84, 42) did not enter drag")
	}
	st.ApplySlot(0, cols[:n], slot, false, dom1)
	if DateNumber(st.Draft) != 20260512 {
		t.Fatalf("preview draft = %v, want 2026-05-12", st.Draft)
	}

	// Dynamic DisabledDate blocks 2026-05-12 mid-drag under reduced motion.
	dom2 := NewReelDomain(now, reelRelative, Constraints{
		DisabledDate: func(d time.Time) bool { return d.Day() == 12 },
	}, true, false, 5)
	st.Update(now, now, dom2, false, false, true, nil)

	if !st.Cols[0].Dragging || !st.Cols[0].DragMoved {
		t.Fatalf("dynamic constraint reclamp killed active drag: Dragging=%v DragMoved=%v", st.Cols[0].Dragging, st.Cols[0].DragMoved)
	}
	if DateNumber(st.Draft) != 20260513 {
		t.Fatalf("reclamped draft = %v, want 2026-05-13", st.Draft)
	}

	// Dragging further must still advance preview.
	slot2, apply2 := st.Cols[0].UpdateDrag(-84, 42)
	if !apply2 {
		t.Fatal("continued UpdateDrag failed")
	}
	st.ApplySlot(0, cols[:n], slot2, false, dom2)
	if DateNumber(st.Draft) != 20260514 {
		t.Fatalf("continued drag draft = %v, want 2026-05-14", st.Draft)
	}

	// Cancelling the drag must roll back to the pre-drag origin 2026-05-10.
	if !st.AbortDrag(dom2) || DateNumber(st.Draft) != 20260510 {
		t.Fatalf("AbortDrag after dynamic constraint = %v, want 2026-05-10", st.Draft)
	}
}

func TestReelDragAcrossMissingHourAndSkippedDayKeepsLastValidDraft(t *testing.T) {
	t.Run("dst-missing-hour", func(t *testing.T) {
		ny := reelZone(t, "America/New_York")
		start := time.Date(2026, time.March, 8, 10, 30, 0, 0, ny)
		p := NewReelDomain(start, ReelTime, Constraints{}, true, false, 5)
		cols, n := p.Columns()
		var st ReelState
		st.Update(start, start, p, false, false, false, nil)

		st.BeginDrag(0, 0, p)
		st.Cols[0].DragMoved = true
		st.ApplySlot(0, cols[:n], 3, false, p)
		if st.Draft.Hour() != 3 || st.Draft.Minute() != 30 {
			t.Fatalf("preview at 03:30 = %v", st.Draft)
		}

		// Preview onto missing 02:30 must retain 03:30 instead of jumping back to 10:30.
		st.ApplySlot(0, cols[:n], 2, false, p)
		if st.Draft.Hour() != 3 || st.Draft.Minute() != 30 {
			t.Fatalf("preview onto missing 02:30 jumped to %v, want 03:30", st.Draft)
		}

		// Releasing on missing 02:30 must snap to 03:30 (target 3), not 10:30 (target 10).
		st.ReleaseDrag(0, cols[:n], 2, p)
		if st.Draft.Hour() != 3 || st.Cols[0].Target != 3 {
			t.Fatalf("release on missing 02:30 = draft %v target %g, want 03:30 / 3", st.Draft, st.Cols[0].Target)
		}

		// Dragging back onto the valid origin slot must still restore the origin draft.
		st.BeginDrag(0, 0, p)
		st.Cols[0].DragMoved = true
		st.ApplySlot(0, cols[:n], 5, false, p)
		st.ApplySlot(0, cols[:n], 3, false, p)
		if st.Draft.Hour() != 3 {
			t.Fatalf("returning to valid origin hour = %v, want 03:30", st.Draft)
		}
	})

	t.Run("skipped-civil-day", func(t *testing.T) {
		apia := reelZone(t, "Pacific/Apia")
		start := time.Date(2011, time.December, 15, 12, 0, 0, 0, apia)
		for _, tc := range []struct {
			name   string
			layout ReelLayout
			colIdx int
		}{
			{"relative", reelRelative, 0},
			{"calendar", ReelCalendar, 1},
		} {
			t.Run(tc.name, func(t *testing.T) {
				p := NewReelDomain(start, tc.layout, Constraints{}, true, false, 5)
				cols, n := p.Columns()
				var st ReelState
				st.Update(start, start, p, false, false, false, nil)

				dec29 := time.Date(2011, time.December, 29, 12, 0, 0, 0, apia)
				slot29 := p.IndexFor(dec29, cols[tc.colIdx].Kind)
				slot30 := slot29 + 1

				st.BeginDrag(tc.colIdx, 0, p)
				st.Cols[tc.colIdx].DragMoved = true
				st.ApplySlot(tc.colIdx, cols[:n], slot29, false, p)
				if DateNumber(st.Draft) != 20111229 {
					t.Fatalf("preview Dec 29 = %v", st.Draft)
				}
				st.ApplySlot(tc.colIdx, cols[:n], slot30, false, p)
				if DateNumber(st.Draft) != 20111229 {
					t.Fatalf("preview skipped Dec 30 jumped to %v, want 2011-12-29", st.Draft)
				}
				st.ReleaseDrag(tc.colIdx, cols[:n], slot30, p)
				if DateNumber(st.Draft) != 20111229 {
					t.Fatalf("release on skipped Dec 30 jumped to %v, want 2011-12-29", st.Draft)
				}
			})
		}
	})
}

func TestReelStepAndCalendarDayEntryAcrossSkippedCivilDay(t *testing.T) {
	apia := reelZone(t, "Pacific/Apia")
	dec29 := time.Date(2011, time.December, 29, 12, 0, 0, 0, apia)
	dec31 := time.Date(2011, time.December, 31, 12, 0, 0, 0, apia)

	for _, tc := range []struct {
		name   string
		layout ReelLayout
		colIdx int
	}{
		{"calendar", ReelCalendar, 1},
		{"relative", reelRelative, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := NewReelDomain(dec29, tc.layout, Constraints{}, true, false, 5)
			cols, n := p.Columns()
			var st ReelState
			st.Update(dec29, dec29, p, false, false, false, nil)

			st.StepColumn(tc.colIdx, cols[:n], 1, p)
			if DateNumber(st.Draft) != 20111231 {
				t.Fatalf("StepColumn(+1) from Dec 29 = %v, want 2011-12-31", st.Draft)
			}
			st.StepColumn(tc.colIdx, cols[:n], -1, p)
			if DateNumber(st.Draft) != 20111229 {
				t.Fatalf("StepColumn(-1) from Dec 31 = %v, want 2011-12-29", st.Draft)
			}
			_ = dec31
		})
	}

	calDom := NewReelDomain(dec29, ReelCalendar, Constraints{}, true, false, 5)
	if text, dimmed := calDom.CalendarDayEntry(dec29, 29); text != "30" || !dimmed {
		t.Fatalf("CalendarDayEntry(Dec 29 Apia, idx=29) = (%q, %v), want (\"30\", true)", text, dimmed)
	}
	relDom := NewReelDomain(dec29, reelRelative, Constraints{
		Min: CivilDate(2011, time.December, 28, apia),
		Max: CivilDate(2012, time.January, 2, apia),
	}, true, false, 5)
	if day, dimmed, ok := relDom.RelativeDaySlot(2); ok || !dimmed || !day.IsZero() {
		t.Fatalf("RelativeDaySlot(Dec 30 Apia) = (%v, dimmed=%v, ok=%v), want (zero, true, false)", day, dimmed, ok)
	}
	if day, dimmed, ok := relDom.RelativeDaySlot(3); !ok || dimmed || DateNumber(day) != 20111231 {
		t.Fatalf("RelativeDaySlot(Dec 31 Apia) = (%v, dimmed=%v, ok=%v), want (2011-12-31, false, true)", day, dimmed, ok)
	}
}

func TestReelResolvePreservesMinuteStepAcrossFractionalDSTSpringForward(t *testing.T) {
	t.Run("chatham-step-30", func(t *testing.T) {
		chatham := reelZone(t, "Pacific/Chatham")
		val := time.Date(2026, time.September, 26, 3, 0, 0, 0, chatham)
		cons := Constraints{Min: time.Date(2026, time.September, 27, 0, 0, 0, 0, chatham)}
		dom := NewReelDomain(val, ReelCalendar, cons, true, false, 30)
		var st ReelState
		st.Update(val, val, dom, false, false, true, nil)
		if DateNumber(st.Draft) != 20260927 || st.Draft.Hour() != 4 || st.Draft.Minute() != 0 {
			t.Fatalf("Chatham clamped draft = %v, want 2026-09-27 04:00 +1345", st.Draft)
		}
	})

	t.Run("lord-howe-step-20", func(t *testing.T) {
		lordHowe := reelZone(t, "Australia/Lord_Howe")
		val := time.Date(2026, time.October, 3, 2, 20, 0, 0, lordHowe)
		cons := Constraints{Min: time.Date(2026, time.October, 4, 0, 0, 0, 0, lordHowe)}
		dom := NewReelDomain(val, ReelCalendar, cons, true, false, 20)
		var st ReelState
		st.Update(val, val, dom, false, false, true, nil)
		if DateNumber(st.Draft) != 20261004 || st.Draft.Hour() != 2 || st.Draft.Minute() != 40 {
			t.Fatalf("Lord Howe clamped draft = %v, want 2026-10-04 02:40 +1100", st.Draft)
		}
	})
}

func TestReelResetRespectsReducedMotionFlag(t *testing.T) {
	now := time.Date(2026, time.May, 10, 14, 0, 0, 0, time.UTC)
	dom := NewReelDomain(now, ReelTime, Constraints{}, true, false, 5)
	cols, n := dom.Columns()
	var st ReelState
	st.Update(now, now, dom, false, false, false, nil)
	for i := range n {
		st.Cols[i].ForceJump = false
	}
	st.StepColumn(0, cols[:n], 2, dom)
	if st.Draft.Hour() != 16 {
		t.Fatalf("stepped draft = %v, want 16:00", st.Draft)
	}

	st.Reset(now, now, dom, false)
	if st.Draft.Hour() != 14 {
		t.Fatalf("Reset draft = %v, want 14:00", st.Draft)
	}
	if st.Cols[0].ForceJump {
		t.Fatal("Reset(reduced=false) set ForceJump=true, suppressing spring animation")
	}

	st.StepColumn(0, cols[:n], 2, dom)
	st.Reset(now, now, dom, true)
	if !st.Cols[0].ForceJump || st.Cols[0].Shown != st.Cols[0].Target {
		t.Fatalf("Reset(reduced=true) did not snap column: ForceJump=%v Shown=%g Target=%g",
			st.Cols[0].ForceJump, st.Cols[0].Shown, st.Cols[0].Target)
	}
}

func TestMatchTypeaheadRelativeDaySkipsMissingCivilDay(t *testing.T) {
	apia := reelZone(t, "Pacific/Apia")
	minDay := CivilDate(2011, time.December, 1, apia)
	maxDay := CivilDate(2012, time.January, 31, apia)
	dec29 := time.Date(2011, time.December, 29, 12, 0, 0, 0, apia)
	dom := NewReelDomain(dec29, reelRelative, Constraints{Min: minDay, Max: maxDay}, true, false, 5)
	cols, _ := dom.Columns()

	labels := ReelTypeaheadLabels{
		RelativeDayWord: func(day, today time.Time) string {
			if SameDate(day, today) {
				return "Today"
			}
			if DateDays(today, day)-1 == 1 {
				return "Tomorrow"
			}
			return ""
		},
		RelativeDayFormat: func(day time.Time) string {
			return day.Format("Mon, Jan 2")
		},
	}

	// From Thursday 2011-12-29, typing "thu" must skip missing slot 29 (2011-12-30)
	// and land on slot 35 (Thursday 2012-01-05).
	idx, ok := MatchTypeahead(cols[0], "thu", dec29, dom, labels)
	if !ok {
		t.Fatal("MatchTypeahead(\"thu\") failed to match next Thursday")
	}
	got, exists := civilDateExact(dom.MinDay.Year(), dom.MinDay.Month(), dom.MinDay.Day()+idx, apia)
	if !exists || DateNumber(got) != 20120105 {
		t.Fatalf("MatchTypeahead(\"thu\") = slot %d (%v, exists=%v), want slot for 2012-01-05", idx, got, exists)
	}
}

func TestRelativeDayTypeaheadStopsAtUpperBound(t *testing.T) {
	end := utcDay(2026, 12, 31)
	p := NewReelDomain(end, reelRelative, Constraints{Min: utcDay(2025, 1, 1), Max: end}, true, false, 5)
	cols, _ := p.Columns()
	if i, ok := MatchTypeahead(cols[0], "1", end, p, ReelTypeaheadLabels{}); ok {
		t.Fatalf("wrapped to slot %d", i)
	}
}

func TestReelEmptyBindingTracksReferenceLocation(t *testing.T) {
	var s ReelState
	for _, loc := range []*time.Location{time.UTC, reelZone(t, "Pacific/Apia")} {
		now := time.Date(2011, 12, 29, 11, 30, 0, 0, loc)
		p := NewReelDomain(now, reelRelative, Constraints{}, true, false, 5)
		s.Update(time.Time{}, now, p, false, false, true, nil)
		if s.Draft.Location() != loc || !s.Draft.Equal(now) {
			t.Errorf("draft = %v, want %v", s.Draft, now)
		}
	}
}

func TestReelClampRetainsRepeatedHour(t *testing.T) {
	ny := reelZone(t, "America/New_York")
	second := time.Date(2026, 11, 1, 6, 30, 0, 0, time.UTC).In(ny)
	p := NewReelDomain(second, reelRelative, Constraints{Max: second}, true, false, 5)
	if got, ok := p.Resolve(second.AddDate(0, 0, 1)); !ok || !got.Equal(second) {
		t.Errorf("clamp = %v, %t, want %v", got, ok, second)
	}
	p.Constraints.DisabledDate = func(time.Time) bool { return true }
	if got, ok := p.Resolve(second); ok || !got.Equal(second) {
		t.Errorf("blocked draft = %v, %t, want %v", got, ok, second)
	}
}

func TestReelGestureLocationReload(t *testing.T) {
	ny := reelZone(t, "America/New_York")
	second := time.Date(2026, 11, 1, 6, 30, 0, 0, time.UTC)
	for _, tc := range []struct {
		name     string
		from, to *time.Location
		keep     bool
	}{
		{"repeated hour", ny, reelZone(t, ny.String()), true},
		{"fixed", time.FixedZone("East", 3600), time.FixedZone("East", 3600), true},
		{"different name", time.FixedZone("East", 3600), time.FixedZone("West", 3600), false},
		{"different rules", ny, time.FixedZone(ny.String(), -5*3600), false},
		{"UTC", time.UTC, time.UTC, true},
		{"fixed UTC", time.UTC, time.FixedZone("UTC", 0), true},
		{"local", time.Local, time.Local, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s ReelState
			at := second.In(tc.from)
			p := NewReelDomain(at, ReelTime, Constraints{}, true, false, 5)
			s.Update(time.Time{}, at, p, false, false, false, nil)
			s.BeginDrag(1, 0, p)
			c := &s.Cols[1]
			c.Shown, c.ForceJump = 1.25, false
			c.TypeBuf = []rune("2")
			c.typeOrigin = at
			s.Update(time.Time{}, second.In(tc.to), p, false, false, false, nil)
			if s.Draft.Location() != tc.to || !s.Draft.Equal(second) || c.Dragging != tc.keep || (len(c.TypeBuf) > 0) != tc.keep {
				t.Fatalf("draft=%v dragging=%t typed=%q", s.Draft, c.Dragging, string(c.TypeBuf))
			}
			if tc.keep && (c.Shown != 1.25 || c.ForceJump || c.typeOrigin.Location() != tc.to || s.DragOriginDraft.Location() != tc.to) {
				t.Fatal("reload reset motion or kept stale input origins")
			}
		})
	}
}
