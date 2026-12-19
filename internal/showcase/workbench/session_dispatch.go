package workbench

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/meter"
	"github.com/mira-lake/mila-ui/x/working"
)

func (s *sessionViewState) submitMessage(locale string, ev composer.SubmitEvent) bool {
	m := messageFromSubmission(ev)
	if m.text == "" && len(m.attachments) == 0 {
		return false
	}
	if ev.Mode == composer.SendModeInterrupt && s.script != nil {
		s.endReply(ui.Current().Now(), working.ExecutionStopped)
	}
	if ev.Mode == composer.SendModeQueue && (s.script != nil || s.queuePaused.Peek() || s.composer.OrchestrationTurnCount() > 0 || s.composer.HasActiveCheckout() || s.compaction.Peek().Phase == meter.ContextCompactionRunning) {
		s.composer.EnqueueSubmission(ev)
		s.dispatchNext(locale)
		return true
	}
	s.appendTurn(locale, []sessionExtraMessage{m})
	s.canvas.FollowLatest()
	return true
}

// An immediate follow-up belongs to the running turn. A merged queue block
// starts only one response even when it contains several user messages.
func (s *sessionViewState) appendTurn(locale string, messages []sessionExtraMessage) {
	if len(messages) == 0 {
		return
	}
	turn := s.working.turn.Peek()
	if s.script == nil {
		last := &messages[len(messages)-1]
		s.script = scriptedReply(locale, *last, turn.round+1)
		last.reply = s.script.reply
		now := ui.Current().Now()
		turn = &sessionTurn{round: turn.round + 1, execution: working.ExecutionWorking, startedAt: now, due: now.Add(replyInterval * time.Duration(len(s.script.ends)))}
		s.working.turn.Set(turn)
		s.publishProgress()
	}
	t := &s.transcript
	for _, m := range messages {
		m.id = len(t.extraMsgs) + 1
		m.round = turn.round
		t.extraMsgs = append(t.extraMsgs, m)
	}
	t.messageCount.Set(len(t.extraMsgs))
}

func (s *sessionViewState) requestCompaction(locale string) {
	s.composer.EnqueueBarrier("/compact")
	s.dispatchNext(locale)
}

func (s *sessionViewState) dispatchBlock(locale string, b composer.TurnBlock) {
	if b.Kind == composer.TurnBlockBarrier {
		if s.script != nil {
			s.composer.EnqueueBarrier("/compact")
			return
		}
		s.startCompaction(locale)
		return
	}
	messages := make([]sessionExtraMessage, 0, len(b.Messages))
	for _, q := range b.Messages {
		messages = append(messages, messageFromSubmission(composer.SubmitEvent{Text: q.Text, References: q.References, DraftAttachments: q.Attachments}))
	}
	s.appendTurn(locale, messages)
}

func (s *sessionViewState) dispatchNext(locale string) {
	for s.script == nil && !s.queuePaused.Peek() && s.compaction.Peek().Phase != meter.ContextCompactionRunning {
		block, ok := s.composer.PopNextBlock()
		if !ok {
			return
		}
		s.dispatchBlock(locale, block)
	}
}

func (s *sessionViewState) endReply(now time.Time, result working.ExecutionState) {
	if s.script == nil {
		return
	}
	r := s.script.reply
	s.script = nil
	r.stopped.Set(result == working.ExecutionStopped)
	r.streaming.Set(false)
	t := *s.working.turn.Peek()
	t.elapsed = max(0, min(now.Sub(t.startedAt), t.due.Sub(t.startedAt)))
	t.execution = result
	t.due = time.Time{}
	s.working.turn.Set(&t)
	s.publishProgress()
}

func (s *sessionViewState) advanceReply(now time.Time) {
	if s.script == nil {
		return
	}
	t := *s.working.turn.Peek()
	elapsed := max(0, now.Sub(t.startedAt))
	if s.script.advance(elapsed) {
		s.endReply(now, working.ExecutionCompleted)
	} else if seconds := elapsed.Truncate(time.Second); seconds != t.elapsed {
		t.elapsed = seconds
		s.working.turn.Set(&t)
	}
}
