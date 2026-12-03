package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type reelDomain struct {
	today, minDay, maxDay time.Time
	layout                DateReelLayout
	constraints           DateConstraints
	twentyFour            bool
	ymdOrder              bool
	minuteStep            int
}

func newReelDomain(c *ui.Context, now time.Time, o DateReelOptions) reelDomain {
	cons := o.Constraints
	if o.Layout == DateReelTime {
		cons = DateConstraints{}
	}
	minDay, maxDay := reelBounds(now, o.Layout, cons)
	return reelDomain{today: civil(now), minDay: minDay, maxDay: maxDay, layout: o.Layout, constraints: cons,
		twentyFour: resolveTwentyFourHour(c, o.Clock), ymdOrder: isReelYMDLocale(reelLocale(c)), minuteStep: normalizeMinuteStep(o.MinuteStep)}
}

func (p reelDomain) resolve(candidate time.Time) (time.Time, bool) {
	if p.layout == DateReelTime {
		return candidate, true
	}
	return clampMomentToValidDay(candidate, p.minDay, p.maxDay, p.constraints)
}

func (p reelDomain) allowed(candidate time.Time) bool {
	return p.layout == DateReelTime || dayAllowed(candidate, p.minDay, p.maxDay, p.constraints)
}

func (s *DateReelState) seedFrom(value, now time.Time, p reelDomain) {
	if value.IsZero() {
		value = now
	}
	s.draft, _ = p.resolve(snapMomentToStep(value, p.minuteStep))
}

func (s *DateReelState) update(c *ui.Context, value, now time.Time, p reelDomain, unavailable, readOnly, reduced bool) bool {
	if unavailable || readOnly {
		s.abortDrag(p)
	}
	boundsChanged := s.lastMinDayNum != dateNumber(p.minDay) || s.lastMaxDayNum != dateNumber(p.maxDay) || s.lastTodayNum != dateNumber(p.today)
	if !s.initialized || !sameWallMoment(s.observed, value) {
		s.retireInput()
		s.seedFrom(value, now, p)
		s.observed = value
		s.syncColumns(p, !s.initialized || reduced)
		s.initialized = true
	} else if s.lastLayout != p.layout || s.lastTwentyFour != p.twentyFour || s.lastYMDOrder != p.ymdOrder || s.lastStep != p.minuteStep || boundsChanged {
		s.keyCommits = nil
		// Read committed focus before rebinding the columns of a changed layout.
		for i := 0; i < s.lastColCount; i++ {
			if s.handles[i].Focused(c) {
				s.focusCol = i
				s.requestFocus = true
				break
			}
		}
		if !s.abortDrag(p) {
			s.draft, _ = p.resolve(snapMomentToStep(s.draft, p.minuteStep))
			s.syncColumns(p, reduced || boundsChanged)
		}
	}
	if unavailable {
		s.halt()
	}
	if p.allowed(s.draft) {
		return true
	}
	next, ok := p.resolve(s.draft)
	if !sameWallMoment(s.draft, next) {
		s.draft = next
		s.syncColumns(p, reduced)
	}
	return ok
}

func (s *DateReelState) syncColumns(p reelDomain, direct bool) {
	kinds, n := p.columns()

	shapeChanged := s.lastColCount != n || s.lastLayout != p.layout || s.lastTwentyFour != p.twentyFour || s.lastYMDOrder != p.ymdOrder || s.lastStep != p.minuteStep
	if shapeChanged {
		remapped := false
		if s.lastColCount > 0 && s.focusCol >= 0 && s.focusCol < s.lastColCount {
			prevKind := s.lastColKinds[s.focusCol]
			for i := 0; i < n; i++ {
				if kinds[i].kind == prevKind {
					s.focusCol = i
					remapped = true
					break
				}
			}
		}
		if !remapped {
			oldDateCols := reelDateColumnCount(s.lastLayout)
			newDateCols := reelDateColumnCount(p.layout)
			if s.focusCol >= oldDateCols {
				s.focusCol = newDateCols + s.focusCol - oldDateCols
			} else if p.layout != s.lastLayout {
				s.focusCol = 0
			}
		}
		for i := range s.cols {
			s.cols[i].halt()
		}
	}

	s.lastColCount = n
	for i := 0; i < n; i++ {
		s.lastColKinds[i] = kinds[i].kind
	}
	s.lastLayout = p.layout
	s.lastTwentyFour = p.twentyFour
	s.lastYMDOrder = p.ymdOrder
	s.lastStep = p.minuteStep
	s.lastTodayNum = dateNumber(p.today)
	s.lastMinDayNum = dateNumber(p.minDay)
	s.lastMaxDayNum = dateNumber(p.maxDay)
	if shapeChanged {
		direct = true
		if s.focusCol >= n {
			s.focusCol = max(0, n-1)
		}
	}

	for i := 0; i < n; i++ {
		col := &s.cols[i]
		info := kinds[i]
		want := p.indexFor(s.draft, info.kind)
		want = max(0, min(info.count-1, want))
		if direct {
			col.target = float32(want)
			col.shown = float32(want)
			col.forceJump = true
			col.flingVel = 0
			col.useFlingVel = false
			col.dragging = false
			continue
		}
		col.target = float32(nearestReelSlot(col.target, want, info))
	}
}

func (s *DateReelState) retireInput() {
	s.keyCommits = nil
	for i := range s.cols {
		s.cols[i].retireInput()
	}
}

func (s *DateReelState) halt() {
	s.keyCommits = nil
	s.restoreDrag()
	for i := range s.cols {
		s.cols[i].halt()
		s.handles[i].CancelFocus()
	}
	s.pendingSpeak = false
}

func (s *DateReelState) detach() {
	s.halt()
	s.requestFocus = false
}
