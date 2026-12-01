package gallery

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type recordedQuestion struct {
	QuestionID, Question, ResponseCapability, Answer, Status string
	QuestionTurn, AnswerTurn                                 int
	AllowCustomAnswer                                        *bool
	IsBlocking, MultiSelect                                  bool
	AskedAt, AskingTurnCompletedAt, AnswerReceivedAt         time.Time
	Options                                                  []questionOption
	canDecline                                               bool // A live elicitation accepts a decline without answers.
	prompts                                                  []questionPrompt
}

type questionOption struct{ ID, Label, Description string }

type questionPrompt struct {
	id, text            string
	options             []questionOption
	multi, allowWriteIn bool
}

func (p questionPrompt) optionID(i int) string {
	if id := p.options[i].ID; id != "" {
		return id
	}
	return strconv.Itoa(i + 1)
}

const writeInChoice = "free"

func optionChoice(id string) string { return "option/" + id }

func (q *recordedQuestion) steps() []questionPrompt {
	if len(q.prompts) > 0 {
		return q.prompts
	}
	id := q.QuestionID
	if id == "" {
		id = "question"
	}
	return []questionPrompt{{id: id, text: q.Question, options: q.Options, multi: q.MultiSelect, allowWriteIn: q.allowsWriteIn()}}
}

func (o questionOption) description() string {
	if o.Label == o.Description {
		return ""
	}
	return o.Description
}

func (q *recordedQuestion) message() bool { return q.ResponseCapability == "message" }

func (q *recordedQuestion) allowsWriteIn() bool {
	if q.AllowCustomAnswer != nil {
		return *q.AllowCustomAnswer
	}
	return !q.MultiSelect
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

// questionDraft holds the native input bindings for one prompt. Checkbox
// values are retained independently as the view moves between prompts.
type questionDraft struct {
	choice, text string
	checked      map[string]*bool
}

type questionAnswer struct {
	options      []string // Original option IDs, in prompt order.
	unclassified bool     // A legacy text-only receipt has ambiguous provenance.
	writeIn      string   // Original user text, including whitespace.
}

func (a questionAnswer) valid() bool { return len(a.options) > 0 || strings.TrimSpace(a.writeIn) != "" }

func (a questionAnswer) summary(p questionPrompt) string {
	var parts []string
	for i, option := range p.options {
		if slices.Contains(a.options, p.optionID(i)) {
			parts = append(parts, option.Label)
		}
	}
	if a.writeIn != "" {
		parts = append(parts, a.writeIn)
	}
	return strings.Join(parts, " · ")
}

// Historical text identifies an option only when exactly one closed choice
// matches. The original text remains available when the match is ambiguous.
func (q *recordedQuestion) historicalAnswer(p questionPrompt) questionAnswer {
	if q.Answer == "" {
		return questionAnswer{}
	}
	match := ""
	for i, option := range p.options {
		if option.Label == q.Answer {
			if match != "" || p.allowWriteIn {
				return questionAnswer{writeIn: q.Answer, unclassified: true}
			}
			match = p.optionID(i)
		}
	}
	if match == "" {
		return questionAnswer{writeIn: q.Answer}
	}
	return questionAnswer{options: []string{match}}
}

// A replay belongs to a single request. Only an accepted submit freezes the
// answers and closes the form. Cross-turn delivery updates that same receipt.
type questionReplay struct {
	turnEndsAt, deliveryAt time.Time
	open, noReplay         bool
	phase                  questionPhase
	step                   int
	drafts                 map[string]*questionDraft
	submitted              map[string]questionAnswer
	receipt                string
	failed                 bool
	send                   func(answers map[string]questionAnswer, queue bool) error
}

func (r *questionReplay) draft(p questionPrompt) *questionDraft {
	if r.drafts == nil {
		r.drafts = make(map[string]*questionDraft)
	}
	d := r.drafts[p.id]
	if d == nil {
		d = &questionDraft{}
		if p.multi {
			d.checked = make(map[string]*bool, len(p.options))
			for i := range p.options {
				d.checked[p.optionID(i)] = new(bool)
			}
		}
		r.drafts[p.id] = d
	}
	return d
}

func (r *questionReplay) answer(p questionPrompt) questionAnswer {
	var a questionAnswer
	d := r.drafts[p.id]
	if d == nil {
		return a
	}
	for i := range p.options {
		id := p.optionID(i)
		checked := d.checked[id]
		if (p.multi && checked != nil && *checked) || (!p.multi && d.choice == optionChoice(id)) {
			a.options = append(a.options, id)
		}
	}
	if p.allowWriteIn && (p.multi || d.choice == writeInChoice || len(p.options) == 0) && strings.TrimSpace(d.text) != "" {
		a.writeIn = d.text
	}
	return a
}

func (r *questionReplay) answeredCount(prompts []questionPrompt) int {
	count := 0
	for _, p := range prompts {
		if r.answer(p).valid() {
			count++
		}
	}
	return count
}

func (r *questionReplay) canQueue(q *recordedQuestion, now time.Time) bool {
	return !r.turnEndsAt.IsZero() && q.message() && !q.IsBlocking && now.Before(r.turnEndsAt)
}

func (r *questionReplay) turnEnded(now time.Time) bool {
	return !r.turnEndsAt.IsZero() && !now.Before(r.turnEndsAt)
}

func (r *questionReplay) isDeferrable(q *recordedQuestion, now time.Time) bool {
	return q.message() && !q.IsBlocking && (r.canQueue(q, now) || r.turnEnded(now))
}

func (r *questionReplay) submit(q *recordedQuestion, queue bool, now time.Time) {
	if r.phase != questionPending || (queue && !r.canQueue(q, now)) {
		return
	}
	prompts := q.steps()
	if r.step != len(prompts)-1 {
		return
	}
	answers := make(map[string]questionAnswer, len(prompts))
	for _, p := range prompts {
		answer := r.answer(p)
		if !answer.valid() {
			return
		}
		answers[p.id] = answer
	}
	if r.send != nil {
		// The transport gets its own copy and cannot mutate the reader's receipt.
		outbound := make(map[string]questionAnswer, len(answers))
		for id, answer := range answers {
			answer.options = slices.Clone(answer.options)
			outbound[id] = answer
		}
		if err := r.send(outbound, queue); err != nil {
			r.failed, r.open = true, true
			return
		}
	}
	r.submitted, r.open, r.failed = answers, false, false
	if queue {
		r.phase = questionQueued
		if r.send == nil {
			// Gallery playback uses the recorded gap between turn end and delivery.
			r.deliveryAt = r.turnEndsAt.Add(q.AnswerReceivedAt.Sub(q.AskingTurnCompletedAt))
		}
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

func (r *questionReplay) receiveQueued(err error) {
	if r.phase != questionQueued {
		return
	}
	r.deliveryAt = time.Time{}
	if err != nil {
		r.phase, r.open, r.failed, r.submitted = questionPending, true, true, nil
		return
	}
	r.phase, r.receipt = questionDelivered, "callAskNext"
}

func (r *questionReplay) submittedSummary(q *recordedQuestion) string {
	prompts := q.steps()
	if len(prompts) == 0 {
		return ""
	}
	if len(prompts) == 1 {
		return strings.Join(strings.Fields(r.submitted[prompts[0].id].summary(prompts[0])), " ")
	}
	var parts []string
	for _, p := range prompts {
		if s := strings.Join(strings.Fields(r.submitted[p.id].summary(p)), " "); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " · ")
}

func (r *questionReplay) render(c *ui.Context, width float32, m *inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) ui.Element {
	q := m.question
	now := frame.now
	if (r.phase == questionPending || r.phase == questionParked) && r.canQueue(q, now) {
		frame.after(c, r.turnEndsAt.Sub(now))
	}
	if r.phase == questionQueued && !r.deliveryAt.IsZero() {
		if now.Before(r.deliveryAt) {
			frame.after(c, r.deliveryAt.Sub(now))
		} else {
			r.receiveQueued(nil)
		}
	}
	prompts := q.steps()
	text := func(key string) string { return galleryText(c.Locale(), key) }
	answer, status := "", ""
	o := card.ToolCallOptions{Style: prefs.selectedCardStyle(), NameWidth: width, Name: text("callHeadAskName"), Summary: m.Summary, Icon: icons.MessageCircle(), IconColor: prefs.colorForCategory(c, "interaction"), BusyIconAccent: prefs.busyIconAccentEnabled()}
	switch r.phase {
	case questionHistory:
		answer, status = q.Answer, q.receipt()
		if q.Status == "resolved" && q.Answer != "" {
			o.Succeeded = true
		} else if q.Status == "declined" {
			o.StatusIcon = icons.CircleSlash()
		}
	case questionPending:
		deferrable := r.isDeferrable(q, now)
		o.Attention = !r.failed && !deferrable
		o.SoftAttention = !r.failed && deferrable
		o.Failed = r.failed
		switch {
		case r.failed:
			status = "callAskSendFailed"
		case r.turnEnded(now):
			status = "callNeedsAnswer"
		case r.canQueue(q, now):
			status = "callAskAsync"
		default:
			status = "callAskWait"
		}
	case questionParked:
		status, o.StatusIcon = "callAskParked", icons.CirclePause()
	case questionSkipped:
		status, o.StatusIcon = "callAskSkipped", icons.CircleSlash()
	case questionQueued:
		// A queued cross-turn reply collapses to a single-line summary and keeps
		// the default arc spinner turning until the next turn delivers it.
		o.Busy = true
		o.ActivityMarkerOnly = true
		o.StatusColor = c.Theme().Focus
		status = "callAskQueued"
	case questionDelivered:
		status = r.receipt
		o.Succeeded = true
	}
	if len(prompts) > 1 {
		o.Name = m.Summary
		count := r.answeredCount(prompts)
		if r.phase == questionQueued || r.phase == questionDelivered {
			count = len(r.submitted)
		}
		progress := galleryText(c.Locale(), "callAskProgress", map[string]any{"answered": count, "total": len(prompts)})
		o.Summary = progress
		if r.phase == questionPending {
			step := galleryText(c.Locale(), "callAskStep", map[string]any{"step": r.step + 1, "total": len(prompts)})
			o.Summary = step + " · " + progress
			o.HideStatusText = !r.failed
		}
		if r.phase == questionDelivered {
			status, o.Succeeded = "", true
		}
	} else if r.phase == questionQueued || r.phase == questionDelivered {
		answer = r.submitted[prompts[0].id].summary(prompts[0])
	}
	if answer != "" {
		answer = strings.Join(strings.Fields(answer), " ")
		if r.phase == questionHistory {
			o.Summary += " · " + answer
		} else {
			o.Summary = answer + " · " + o.Summary
		}
	}
	if status != "" {
		o.Status = text(status)
		o.CompactStatus = toolCallCompactStatus(c.Locale(), status)
	}
	o.Detail = func() { r.detail(c, q, prompts, now) }
	return card.ToolCall(c.Key(m.Event), &r.open, o)
}

// questionTurnReceipt renders the compact single-line receipt card dropped at
// the opening of the next turn when a queued cross-turn answer is dispatched.
// It separates the two assistant turns without turning the answer into a user
// speech bubble, and expands on demand to inspect the original question and
// delivered response.
type questionTurnReceipt struct {
	key        string
	topic      string
	question   string
	answer     string
	askedTurn  int
	answerTurn int
	open       bool
}

func (r *questionTurnReceipt) render(c *ui.Context, width float32, prefs *toolCallIconSettings) ui.Element {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	answer := strings.Join(strings.Fields(r.answer), " ")
	summary := answer
	if r.topic != "" {
		if summary != "" {
			summary += " · " + r.topic
		} else {
			summary = r.topic
		}
	}
	turnReceipt := galleryText(c.Locale(), "callAskTurnReceipt", map[string]any{
		"asked":    r.askedTurn,
		"answered": r.answerTurn,
	})
	o := card.ToolCallOptions{
		Style:     prefs.selectedCardStyle(),
		NameWidth: width,
		Name:      text("callAskReceiptName"),
		Summary:   summary,
		Icon:      icons.CornerDownRight(),
		IconColor: prefs.colorForCategory(c, "interaction"),
		Status:    turnReceipt,
		Succeeded: true,
		Detail: func() {
			t := c.Theme()
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
				if r.question != "" {
					ui.Text(c, r.question).FillWidth().MinWidth(0).FontSize(13).LineHeight(1.45).TextColor(t.TextMuted)
				}
				if answer != "" {
					ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
						ui.Icon(c, icons.Check()).Size(14, 14).Shrink(0).Margin(3, 0, 0, 0).TextColor(t.TextMuted).AccessHidden(true)
						ui.Text(c, answer).FillWidth().MinWidth(0).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).LineHeight(1.45)
					})
				}
				ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(.44)).AccessHidden(true)
				ui.Text(c, turnReceipt+" · "+text("callAskReceiptDeliveredHint")).FillWidth().MinWidth(0).FontSize(12).LineHeight(1.4).TextColor(t.TextMuted)
			})
		},
	}
	return card.ToolCall(c.Key(r.key), &r.open, o)
}
