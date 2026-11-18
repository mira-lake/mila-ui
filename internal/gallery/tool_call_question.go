package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/radio"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

type recordedQuestion struct {
	Question, ResponseCapability, Answer, Status     string
	QuestionTurn, AnswerTurn                         int
	AllowCustomAnswer                                *bool
	IsBlocking                                       bool
	AskedAt, AskingTurnCompletedAt, AnswerReceivedAt time.Time
	Options                                          []questionOption
}

type questionOption struct{ Label, Description string }

func (o questionOption) description() string {
	if o.Label == o.Description {
		return ""
	}
	return o.Description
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
			status = "callAskWait"
			o.StatusColor = c.Theme().Warning.Mix(c.Theme().TextMuted, .22)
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

	ui.Text(c, q.Question).FillWidth().MinWidth(0).FontSize(14).FontWeight(600).LineHeight(1.45)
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
		r.answerRecord(c, q, answer)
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
		action("callAskSend", button.Neutral, valid, func() { r.submit(q, false, c.Now()) })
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
			radio.Radio(c.Key(i+1), &r.choice, i+1, radio.Options{Label: option.Label, Description: option.description()})
		}
		if (q.AllowCustomAnswer != nil && *q.AllowCustomAnswer) || (q.AllowCustomAnswer == nil && q.message()) {
			label := galleryText(c.Locale(), "callAskFree")
			radio.Radio(c.Key("free"), &r.choice, -1, radio.Options{Label: label})
		}
	}).Label(galleryText(c.Locale(), "callAskChoices")).FillWidth().MinWidth(0).MaxWidth(480).Gap(2)
	if r.choice == -1 {
		label := galleryText(c.Locale(), "callAskDraft")
		textarea.TextArea(c.Key("draft"), &r.draft, textarea.TextAreaOptions{Label: label, Placeholder: label, MinLines: 1, MaxLines: 4}).FillWidth().MinWidth(0).MaxWidth(480)
	}
}

// A typed answer can match a label verbatim. Only mark a selected option
// when the source or the replay identifies which choice the user made.
func (r *questionReplay) answerRecord(c *ui.Context, q *recordedQuestion, answer string) {
	chosen := r.choice
	if r.phase == questionHistory && q.AllowCustomAnswer != nil && !*q.AllowCustomAnswer {
		for i, option := range q.Options {
			if option.Label == answer {
				if chosen != 0 {
					chosen = 0
					break
				}
				chosen = i + 1
			}
		}
	}
	answerLabel := galleryText(c.Locale(), "callAnswerLabel")
	if chosen <= 0 || r.phase == questionQueued {
		ui.Column(c.Key("answer")).FillWidth().MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, answerLabel).FontSize(11).TextColor(c.Theme().TextMuted)
			ui.Text(c, answer).FillWidth().MinWidth(0).FontSize(14).LineHeight(1.45)
		})
	}
	if r.phase == questionQueued || len(q.Options) == 0 {
		return
	}
	t := c.Theme()
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(480).Gap(2).Children(func() {
		for i, option := range q.Options {
			selected := chosen == i+1
			row := ui.Row(c).FillWidth().MinWidth(0).Padding(4, 8).Gap(9).AlignItems(ui.Start).Radius(5)
			if selected {
				row.Background(t.Text.Alpha(.045))
			}
			row.Children(func() {
				mark := ui.Box(c).Size(14, 18).Center().Shrink(0).AccessHidden(true)
				mark.Children(func() {
					if selected {
						ui.Icon(c, icons.Check()).Size(13, 13).TextColor(t.Text)
					} else {
						ui.Box(c).Size(3, 3).Radius(1.5).Background(t.TextMuted)
					}
				})
				ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
					title := ui.Text(c, option.Label).FillWidth().MinWidth(0).FontSize(13).LineHeight(1.45).TextColor(t.TextMuted)
					if selected {
						title.FontWeight(600).TextColor(t.Text)
					}
					if desc := option.description(); desc != "" {
						ui.Text(c, desc).FillWidth().MinWidth(0).FontSize(12).LineHeight(1.4).TextColor(t.TextMuted)
					}
				})
				if selected {
					ui.Text(c, answerLabel).FontSize(11).TextColor(t.TextMuted).Shrink(0)
				}
			})
		}
	})
}
