package workbench

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The view only wakes for a displayed second or a pending transition.
// The session retains its deadlines across unmounts, never a window timer.
type sessionMount struct {
	cancel      func()
	cancelVoice func()
}

func (m *sessionMount) stopClock() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
}

func (s *sessionViewState) mountSession(locale string) *sessionMount {
	m := &sessionMount{}
	s.mounted = m
	ui.OnCleanup(func() {
		m.stopClock()
		if s.mounted == m {
			s.mounted = nil
		}
	})
	c := ui.Current()
	hidden := c.WindowHidden()
	watchSessionTime(func() time.Time {
		if hidden.Get() {
			return time.Time{}
		}
		return s.nextWake()
	}, func(at time.Time) {
		m.stopClock()
		if at.IsZero() || s.mounted != m {
			return
		}
		m.cancel = c.After(max(0, at.Sub(c.Now())), func() {
			m.cancel = nil
			if s.mounted != m || hidden.Peek() {
				return
			}
			now := c.Now()
			s.working.advance(now)
			s.advanceCompaction(now, locale)
		})
	})
	return m
}

func watchSessionTime(next func() time.Time, apply func(time.Time)) {
	ui.WatchFunc(func() *time.Time { return new(next()) }, func(at, _ *time.Time) { apply(*at) }, func(a, b *time.Time) bool { return *a == *b })
}

func (s *sessionViewState) nextWake() time.Time {
	var next time.Time
	include := func(at time.Time) {
		if next.IsZero() || at.Before(next) {
			next = at
		}
	}
	if turn := *s.working.turn.Get(); turn.running() {
		include(turn.startedAt.Add(turn.elapsed + time.Second))
		include(turn.due)
	}
	if s.compaction.Get().Phase == meter.ContextCompactionRunning {
		include(s.compactDue)
	}
	return next
}

func (s *sessionViewState) localizeContext(locale string) {
	s.contextLocale = locale
	snap := s.context.Snapshot()
	for i, c := range snap.Categories {
		snap.Categories[i].Name = sessionContextCategoryName(locale, c.ID)
	}
	s.context.Update(snap.Ref, snap)
	for i, c := range s.compactNext.Categories {
		s.compactNext.Categories[i].Name = sessionContextCategoryName(locale, c.ID)
	}
	if op := *s.compaction.Peek(); op.Phase == meter.ContextCompactionDone {
		op.Detail = sessionCompactDetail(locale)
		s.compaction.Set(new(op))
	}
}

func sessionCompactDetail(locale string) string {
	return wbText(locale, "已保留近期关键上下文", "Recent context preserved")
}

func (s *sessionViewState) startCompaction(locale string) {
	if s.context == nil || s.compaction.Peek().Phase == meter.ContextCompactionRunning {
		return
	}
	next, released := compactSessionContext(s.context, locale)
	if released <= 0 {
		return
	}
	s.compactSeq++
	s.compactNext = next
	s.compactReleased = released
	s.compactDue = ui.Current().Now().Add(3 * theme.DurationSlow)
	s.compaction.Set(&meter.ContextCompaction{
		ID:                fmt.Sprintf("session-compact-%d", s.compactSeq),
		Phase:             meter.ContextCompactionRunning,
		Targets:           []meter.ContextCompactionTarget{{CategoryID: "history", Amount: released}},
		SummaryCategoryID: "summary",
	})
}

func (s *sessionViewState) advanceCompaction(now time.Time, locale string) {
	op := *s.compaction.Peek()
	if op.Phase != meter.ContextCompactionRunning || now.Before(s.compactDue) {
		return
	}
	s.compactDue = time.Time{}
	next := s.compactNext
	s.compactNext = meter.ContextSnapshot{}
	if s.context.Update(next.Ref, next) {
		op.Phase = meter.ContextCompactionDone
		op.Released = meter.ContextAmount{Known: true, Amount: s.compactReleased, Text: formatSessionTokens(s.compactReleased)}
		op.Detail = sessionCompactDetail(locale)
	} else {
		op.Phase = meter.ContextCompactionCancelled
	}
	s.compaction.Set(new(op))
}
