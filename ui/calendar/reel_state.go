package calendar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/calendarcore"
)

func newReelDomain(c *ui.Context, now time.Time, o DateReelOptions) calendarcore.ReelDomain {
	return calendarcore.NewReelDomain(
		now,
		calendarcore.ReelLayout(o.Layout),
		toCoreConstraints(o.Constraints),
		resolveTwentyFourHour(c, o.Clock),
		isReelYMDLocale(reelLocale(c)),
		o.MinuteStep,
	)
}

func (s *DateReelState) clearUIInput() {
	s.keyCommits = nil
	for i := range s.handles {
		s.handles[i].CancelFocus()
	}
}

func (s *DateReelState) update(c *ui.Context, value, now time.Time, p calendarcore.ReelDomain, unavailable, readOnly, reduced bool) bool {
	valid, reseeded, layoutChanged := s.core.Update(value, now, p, unavailable, readOnly, reduced, func() int {
		// Read committed focus before rebinding the columns of a changed layout.
		for i := 0; i < s.core.LastColCount; i++ {
			if s.handles[i].Focused(c) {
				return i
			}
		}
		return -1
	})
	if reseeded || layoutChanged || unavailable {
		s.keyCommits = nil
	}
	if unavailable {
		for i := range s.handles {
			s.handles[i].CancelFocus()
		}
	}
	return valid
}

func (s *DateReelState) reset(value, now time.Time, p calendarcore.ReelDomain, reduced bool) {
	s.clearUIInput()
	s.core.Reset(value, now, p, reduced)
}

func (s *DateReelState) detach() {
	s.clearUIInput()
	s.core.Detach()
}
