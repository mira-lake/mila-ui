package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

type recordedQuestion struct {
	Question, ResponseCapability, Answer, Status     string
	QuestionTurn, AnswerTurn                         int
	AllowCustomAnswer                                *bool
	IsBlocking                                       bool
	AskedAt, AskingTurnCompletedAt, AnswerReceivedAt time.Time
	Options                                          []struct{ Label, Description string }
}

func (q *recordedQuestion) message() bool { return q.ResponseCapability == "message" }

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
)

// A replay belongs to one question event. The submitted text is frozen before
// queuing, independently of the editable selection and the historical receipt.
type questionReplay struct {
	turnEndsAt                time.Time
	open                      bool
	phase                     questionPhase
	choice                    int // 0 is unselected, -1 is the free-text option.
	draft, submitted, receipt string
}

func (r *questionReplay) answer(q *recordedQuestion) string {
	if r.choice > 0 && r.choice <= len(q.Options) {
		return q.Options[r.choice-1].Label
	}
	if r.choice == -1 && strings.TrimSpace(r.draft) != "" {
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
	r.submitted, r.open = answer, false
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

func (r *questionReplay) render(c *ui.Context, width float32, m *inventoryMaterial) {
	q := m.question
	now := c.Now()
	switch r.phase {
	case questionPending, questionParked, questionQueued:
		if r.canQueue(q, now) {
			c.After(r.turnEndsAt.Sub(now))
		} else if r.phase == questionQueued && r.turnEnded(now) {
			r.phase, r.receipt = questionDelivered, "callAskNext"
		}
	}
	text := func(key string) string { return galleryText(c.Locale(), key) }
	answer, status := "", ""
	o := card.ToolCallOptions{NameWidth: width, Name: text("callHeadAskName"), Summary: m.Summary, Icon: icons.MessageCircle()}
	switch r.phase {
	case questionHistory:
		answer, status = q.Answer, q.receipt()
	case questionPending:
		switch {
		case r.turnEnded(now):
			status = "callNeedsAnswer"
		case r.canQueue(q, now):
			status = "callAskAsync"
		default:
			status, o.Attention = "callAskWait", true
		}
	case questionParked:
		status = "callAskParked"
	case questionQueued:
		answer, status, o.StatusIcon = r.submitted, "callAskQueued", icons.CircleSmall()
	case questionDelivered:
		answer, status = r.submitted, r.receipt
	}
	if answer != "" {
		o.Summary += " · " + strings.Join(strings.Fields(answer), " ")
	}
	o.Status = text(status)
	o.Detail = func() { r.detail(c, q, answer) }
	if r.open && r.phase != questionQueued {
		o.Actions = func() { toolCallFooter(c, func() { r.actions(c, q) }) }
	}

	card.ToolCall(c.Key(m.Event), &r.open, o)
}

func (r *questionReplay) detail(c *ui.Context, q *recordedQuestion, answer string) {
	text := func(key string) string { return galleryText(c.Locale(), key) }

	ui.Text(c, q.Question).FillWidth().MinWidth(0).FontSize(13).FontWeight(600).LineHeight(1.45)
	hint := ""
	switch r.phase {
	case questionPending:
		r.editor(c, q)
		switch {
		case r.turnEnded(c.Now()):
			hint = text("callAskIdleHint")
		case r.canQueue(q, c.Now()):
			hint = text("callAskAsyncHint")
		case q.message():
			hint = text("callAskReplyHere")
		default:
			hint = text("callAskNativeHint")
		}
	case questionParked:
		hint = text("callAskParkedHint")
		if r.turnEnded(c.Now()) {
			hint += " " + text("callAskIdleHint")
		}
	default:
		if r.phase == questionHistory || r.phase == questionDelivered {
			ui.Text(c, text("callAskChoices")).FontSize(11).TextColor(c.Theme().TextMuted)
			for _, option := range q.Options {
				line := option.Label
				if option.Description != "" && option.Description != option.Label {
					line += " · " + option.Description
				}
				ui.Text(c, line).FontSize(12).TextColor(c.Theme().TextMuted).FillWidth().MinWidth(0)
			}
		}
		ui.Text(c, text("callAnswerLabel")).FontSize(11).TextColor(c.Theme().TextMuted)
		ui.Text(c, answer).FontSize(13).FillWidth().MinWidth(0)
		switch {
		case r.phase == questionQueued:
			hint = text("callAskQueuedHint")
		case r.phase == questionHistory && q.QuestionTurn > 0 && q.AnswerTurn > 0:
			hint = galleryText(c.Locale(), "callAskTurnReceipt", map[string]any{"asked": q.QuestionTurn, "answered": q.AnswerTurn})
		case !q.message():
			hint = text("callAskNativeReceipt")
		}
	}
	if hint != "" {
		ui.Text(c, hint).FontSize(11).TextColor(c.Theme().TextMuted).FillWidth().MinWidth(0)
	}
}

func (r *questionReplay) actions(c *ui.Context, q *recordedQuestion) {
	action := func(key string, variant button.Variant, enabled bool, click func()) {
		button.Button(c.Key(key), galleryText(c.Locale(), key), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: variant, Disabled: !enabled}}).OnClick(click)
	}
	switch r.phase {
	case questionPending:
		valid := r.answer(q) != ""
		if r.canQueue(q, c.Now()) {
			action("callAskLater", button.Quiet, true, func() { r.phase, r.open = questionParked, false })
			action("callAskQueue", button.Quiet, valid, func() { r.submit(q, true, c.Now()) })
		}
		action("callAskSend", button.Primary, valid, func() { r.submit(q, false, c.Now()) })
	case questionParked:
		action("callAskResume", button.Primary, true, func() { r.phase = questionPending })
	case questionHistory, questionDelivered:
		action("callAskReplay", button.Quiet, true, func() {
			*r = questionReplay{open: true, phase: questionPending}
			if duration := q.independentTurnDuration(); duration > 0 {
				r.turnEndsAt = c.Now().Add(duration)
			}
		})
	}
}

func (r *questionReplay) editor(c *ui.Context, q *recordedQuestion) {
	ui.RadioGroup(c.Key("options"), func() {
		for i, option := range q.Options {
			radio := ui.Radio(c.Key(option.Label), &r.choice, i+1, option.Label).Label(option.Label).FillWidth().MinWidth(0)
			if option.Description != "" && option.Description != option.Label {
				radio.Description(option.Description)
				ui.Text(c, option.Description).FillWidth().MinWidth(0).Padding(0, 0, 0, 24).FontSize(11).TextColor(c.Theme().TextMuted)
			}
		}
		if (q.AllowCustomAnswer != nil && *q.AllowCustomAnswer) || (q.AllowCustomAnswer == nil && q.message()) {
			label := galleryText(c.Locale(), "callAskFree")
			ui.Radio(c.Key("free"), &r.choice, -1, label).Label(label).FillWidth().MinWidth(0)
		}
	}).Label(galleryText(c.Locale(), "callAskChoices")).FillWidth().MinWidth(0).Gap(4)
	if r.choice == -1 {
		label := galleryText(c.Locale(), "callAskDraft")
		textarea.TextArea(c.Key("draft"), &r.draft, textarea.TextAreaOptions{Label: label, Placeholder: label, MinLines: 1, MaxLines: 4}).FillWidth().MinWidth(0)
	}
}
