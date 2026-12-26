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
		if got, _ := p.CandidateForSlot(start, cols[0], 0); !SameDate(got, start) {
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
