package workbench

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/meter"
)

// The view wakes only for the next fragment or a pending transition.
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
			s.transcript.pendingAnchor = ""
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
			s.advanceSession(now, locale)
		})
	})
	return m
}

func (s *sessionViewState) advanceSession(now time.Time, locale string) {
	s.advanceReply(now)
	s.advanceCompaction(now, locale)
	s.dispatchNext(locale)
}

func watchSessionTime(next func() time.Time, apply func(time.Time)) {
	var target time.Time
	ui.Watch(func() int64 {
		target = next()
		if target.IsZero() {
			return math.MinInt64
		}
		return target.UnixNano()
	}, func(_, _ int64) {
		apply(target)
	})
}

func (s *sessionViewState) nextWake() time.Time {
	var next time.Time
	include := func(at time.Time) {
		if next.IsZero() || at.Before(next) {
			next = at
		}
	}
	if turn := *s.working.turn.Get(); turn.running() {
		if r := s.script; r != nil {
			r.reply.source.Get()
			include(turn.startedAt.Add(replyInterval * time.Duration(r.delivered+1)))
		}
		include(turn.due)
	}
	if s.compaction.Get().Phase == meter.ContextCompactionRunning && !s.compactDue.IsZero() && s.compactReqID != "" {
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
	if op := *s.compaction.Peek(); op.Phase == meter.ContextCompactionDone &&
		snap.Compaction.Phase == meter.ContextCompactionDone && snap.Compaction.ID == op.ID {
		op.Detail = sessionCompactDetail(locale)
		s.compaction.Set(new(op))
		snap.Compaction = op
	}
	s.context.Update(snap.Ref, snap)
	for i, c := range s.compactNext.Categories {
		s.compactNext.Categories[i].Name = sessionContextCategoryName(locale, c.ID)
	}
}

func sessionCompactDetail(locale string) string {
	return wbText(locale, "已保留近期关键上下文", "Recent context preserved")
}

func (s *sessionViewState) startCompaction(locale string) {
	if s.context == nil || s.compaction.Peek().Phase == meter.ContextCompactionRunning {
		return
	}
	start := s.context.Snapshot()
	next, released := compactSessionContext(start, locale)
	if released <= 0 {
		return
	}
	s.compactSeq++
	reqID := fmt.Sprintf("session-compact-%d", s.compactSeq)
	op := meter.ContextCompaction{
		ID:                reqID,
		Phase:             meter.ContextCompactionRunning,
		Targets:           []meter.ContextCompactionTarget{{CategoryID: "history", Amount: released}},
		SummaryCategoryID: "summary",
	}
	cur := start
	cur.Compaction = op
	if !s.context.Update(start.Ref, cur) {
		return
	}
	s.compactStartRef = start.Ref
	s.compactReqID = reqID
	s.compactNext = next
	s.compactReleased = released
	s.compactDue = ui.Current().Now().Add(3 * theme.DurationSlow)
	s.compaction.Set(&op)
}

func (s *sessionViewState) advanceCompaction(now time.Time, locale string) {
	op := *s.compaction.Peek()
	if op.Phase != meter.ContextCompactionRunning || s.compactDue.IsZero() || now.Before(s.compactDue) {
		return
	}
	startRef := s.compactStartRef
	reqID := s.compactReqID
	next := s.compactNext
	released := s.compactReleased
	s.compactDue = time.Time{}
	s.compactStartRef = meter.ContextRef{}
	s.compactReqID = ""
	s.compactNext = meter.ContextSnapshot{}
	s.compactReleased = 0

	if s.context == nil {
		op.Phase = meter.ContextCompactionCancelled
		s.compaction.Set(new(op))
		return
	}
	cur := s.context.Snapshot()
	if cur.Ref != startRef || cur.Compaction.ID != reqID || cur.Compaction.Phase != meter.ContextCompactionRunning {
		op.Phase = meter.ContextCompactionCancelled
		s.compaction.Set(new(op))
		return
	}

	doneOp := op
	doneOp.ID = reqID
	doneOp.Phase = meter.ContextCompactionDone
	doneOp.Released = meter.ContextAmount{Known: true, Amount: released, Text: formatSessionTokens(released)}
	doneOp.Detail = sessionCompactDetail(locale)

	merged := cur
	merged.Percent = next.Percent
	merged.Used = next.Used
	merged.Remaining = next.Remaining
	merged.Categories = next.Categories
	merged.Compaction = doneOp
	if s.context.Update(startRef, merged) {
		s.compaction.Set(&doneOp)
		return
	}
	op.Phase = meter.ContextCompactionCancelled
	s.compaction.Set(new(op))
}
