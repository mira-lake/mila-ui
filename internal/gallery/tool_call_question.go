package gallery

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type recordedQuestion struct {
	Question, ResponseCapability, Answer, Status     string
	QuestionTurn, AnswerTurn                         int
	AllowCustomAnswer                                *bool
	IsBlocking                                       bool
	AskedAt, AskingTurnCompletedAt, AnswerReceivedAt time.Time
	Options                                          []questionOption
	canDecline                                       bool // A live elicitation accepts a decline without answers.
}

type questionOption struct{ Label, Description string }

func (o questionOption) description() string {
	if o.Label == o.Description {
		return ""
	}
	return o.Description
}

func (q *recordedQuestion) message() bool { return q.ResponseCapability == "message" }

func (q *recordedQuestion) allowsWriteIn() bool {
	return q.AllowCustomAnswer == nil || *q.AllowCustomAnswer
}

// A text-only receipt establishes an option only for an unambiguous closed choice.
func (q *recordedQuestion) recordedChoice() string {
	if q.Answer == "" {
		return ""
	}
	match := ""
	for i, option := range q.Options {
		if option.Label == q.Answer {
			if match != "" || q.allowsWriteIn() {
				return ""
			}
			match = strconv.Itoa(i + 1)
		}
	}
	if match == "" && q.allowsWriteIn() {
		return "free"
	}
	return match
}

// Playback can advance without input only when this message's asking turn
// actually finished before the reply. A live host supplies its own turn events.
func (q *recordedQuestion) independentTurnDuration() time.Duration {
	if !q.message() || q.IsBlocking || q.AskedAt.IsZero() ||
		!q.AskingTurnCompletedAt.After(q.AskedAt) || !q.AnswerReceivedAt.After(q.AskingTurnCompletedAt) ||
		q.QuestionTurn <= 0 || q.AnswerTurn <= q.QuestionTurn {
		return 0
	}
	return q.AskingTurnCompletedAt.Sub(q.AskedAt)
}

func (q *recordedQuestion) receipt() string {
	switch {
	case q.Status == "declined":
		return "callAskSkipped"
	case q.Status != "resolved" || q.Answer == "":
		return "callInventoryRecorded"
	case q.ResponseCapability == "live":
		return "callAskOriginal"
	case q.QuestionTurn > 0 && q.AnswerTurn > q.QuestionTurn:
		return "callAskNext"
	case q.QuestionTurn > 0 && q.AnswerTurn == q.QuestionTurn:
		return "callAskCurrent"
	default:
		return "callHeadAskStatus"
	}
}

type questionPhase uint8

const (
	questionHistory questionPhase = iota
	questionPending
	questionParked
	questionQueued
	questionDelivered
	questionSkipped
)

// A replay belongs to one question event. The submitted text is frozen before
// queuing, independently of the editable selection and the historical receipt.
type questionReplay struct {
	turnEndsAt                time.Time
	open, noReplay            bool
	phase                     questionPhase
	choice                    string // An ordinal from the original question, or "free".
	draft, submitted, receipt string
}

func (r *questionReplay) answer(q *recordedQuestion) string {
	if n, err := strconv.Atoi(r.choice); err == nil && n > 0 && n <= len(q.Options) {
		return q.Options[n-1].Label
	}
	if q.allowsWriteIn() && (r.choice == "free" || len(q.Options) == 0) && strings.TrimSpace(r.draft) != "" {
		return r.draft
	}
	return ""
}

func (r *questionReplay) canQueue(q *recordedQuestion, now time.Time) bool {
	return q.message() && !q.IsBlocking && now.Before(r.turnEndsAt)
}

func (r *questionReplay) turnEnded(now time.Time) bool {
	return !r.turnEndsAt.IsZero() && !now.Before(r.turnEndsAt)
}

func (r *questionReplay) submit(q *recordedQuestion, queue bool, now time.Time) {
	if r.phase != questionPending || (queue && !r.canQueue(q, now)) {
		return
	}
	answer := r.answer(q)
	if answer == "" {
		return
	}
	r.submitted = answer
	if queue {
		r.phase = questionQueued
		return
	}
	r.phase, r.receipt = questionDelivered, "callAskOriginal"
	if q.message() {
		switch {
		case r.turnEnded(now):
			r.receipt = "callAskNext"
		case r.canQueue(q, now):
			r.receipt = "callAskCurrent"
		default:
			r.receipt = "callHeadAskStatus"
		}
	}
}

func (r *questionReplay) render(c *ui.Context, width float32, m *inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) {
	q := m.question
	now := frame.now
	switch r.phase {
	case questionPending, questionParked, questionQueued:
		if r.canQueue(q, now) {
			frame.after(c, r.turnEndsAt.Sub(now))
		} else if r.phase == questionQueued && r.turnEnded(now) {
			r.phase, r.receipt = questionDelivered, "callAskNext"
		}
	}
	text := func(key string) string { return galleryText(c.Locale(), key) }
	answer, status := "", ""
	o := card.ToolCallOptions{Style: prefs.selectedCardStyle(), NameWidth: width, Name: text("callHeadAskName"), Summary: m.Summary, Icon: icons.MessageCircle(), IconColor: prefs.colorForCategory(c.Theme(), "interaction")}
	switch r.phase {
	case questionHistory:
		answer, status = q.Answer, q.receipt()
	case questionPending:
		o.Attention = true
		switch {
		case r.turnEnded(now):
			status = "callNeedsAnswer"
		case r.canQueue(q, now):
			status = "callAskAsync"
		default:
			status = "callAskWait"
		}
	case questionParked:
		status = "callAskParked"
	case questionSkipped:
		status = "callAskSkipped"
	case questionQueued:
		answer, status, o.StatusIcon = r.submitted, "callAskQueued", icons.Circle()
	case questionDelivered:
		answer, status = r.submitted, r.receipt
	}
	if answer != "" {
		o.Summary += " · " + strings.Join(strings.Fields(answer), " ")
	}
	o.Status = text(status)
	o.Detail = func() { r.detail(c, q, answer, now) }

	card.ToolCall(c.Key(m.Event), &r.open, o)
}
