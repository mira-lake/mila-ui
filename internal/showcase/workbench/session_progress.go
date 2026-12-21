package workbench

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/meter"
	"github.com/mira-lake/mila-ui/x/session"
)

// Text fragments stay in the reader. Only turn boundaries and pause changes
// publish a new navigation snapshot and reschedule the host deadline.
func (s *sessionViewState) publishProgress() {
	if s.progress != nil {
		s.progress()
	}
}

func (s *State) publishSessionProgress(id string, view *sessionViewState) {
	if s.closed {
		return
	}
	bucket := s.b1.sessions[id]
	if bucket == nil || bucket.anchor == nil || &bucket.anchor.sessionView != view {
		return
	}
	row := s.liveSession(id)
	if row == nil {
		return
	}
	if row.Status.Tone != session.Hibernated {
		row.Status.Tone = session.Idle
		if view.script != nil {
			row.Status.Tone = session.Running
		} else if view.mounted == nil {
			row.Status.Unread = true
		}
		row.Status.QueuePaused = view.queuePaused.Peek()
	}
	s.workspaceChanged()
}

// A hidden tab needs no fragment ticker. One deadline for the entire
// workbench finishes background replies and admits their next queued turn.
// Re-resolve the current buckets at delivery so closed views are never held.
func (s *State) watchReplyDeadlines(locale string) {
	c := ui.Current()
	hidden := c.WindowHidden()
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)
	watchSessionTime(func() time.Time {
		s.observeWorkspace()
		var next time.Time
		if hidden.Get() || s.closed {
			return next
		}
		for _, b := range s.b1.sessions {
			if b.anchor == nil {
				continue
			}
			view := &b.anchor.sessionView
			if due := view.sessionDeadline(); !due.IsZero() {
				if next.IsZero() || due.Before(next) {
					next = due
				}
			}
		}
		return next
	}, func(at time.Time) {
		stop()
		if at.IsZero() {
			return
		}
		cancel = c.After(max(0, at.Sub(c.Now())), func() {
			cancel = nil
			if s.closed || hidden.Peek() {
				return
			}
			now := c.Now()
			for _, b := range s.b1.sessions {
				if b.anchor == nil {
					continue
				}
				v := &b.anchor.sessionView
				if due := ui.Untrack(v.sessionDeadline); !due.IsZero() && !now.Before(due) {
					v.advanceSession(now, locale)
				}
			}
		})
	})
}

// The host only tracks transitions. A mounted view schedules the fragments
// between them independently.
func (s *sessionViewState) sessionDeadline() time.Time {
	var next time.Time
	include := func(at time.Time) {
		if !at.IsZero() && (next.IsZero() || at.Before(next)) {
			next = at
		}
	}
	if s.script != nil && s.working.turn != nil {
		include(s.working.turn.Peek().due)
	}
	if s.compaction != nil {
		if s.compaction.Get().Phase == meter.ContextCompactionRunning && s.compactReqID != "" {
			include(s.compactDue)
		}
	}
	return next
}
