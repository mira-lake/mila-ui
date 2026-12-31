package gallery

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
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
	choice, text *ui.Signal[string]
	checked      map[string]*ui.Signal[bool]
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
		if stringContains(a.options, p.optionID(i)) {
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
	open                   *ui.Signal[bool]
	noReplay               bool
	view                   *ui.Signal[*questionStage]
	sending                bool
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
		d = &questionDraft{choice: ui.NewSignal(""), text: ui.NewSignal("")}
		if p.multi {
			d.checked = make(map[string]*ui.Signal[bool], len(p.options))
			for i := range p.options {
				d.checked[p.optionID(i)] = ui.NewSignal(false)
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
		if (p.multi && checked != nil && checked.Get()) || (!p.multi && d.choice.Get() == optionChoice(id)) {
			a.options = append(a.options, id)
		}
	}
	if p.allowWriteIn && (p.multi || d.choice.Get() == writeInChoice || len(p.options) == 0) && strings.TrimSpace(d.text.Get()) != "" {
		a.writeIn = d.text.Get()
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
	if r.sending || r.phase != questionPending || (queue && !r.canQueue(q, now)) {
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
			answer.options = cloneStrings(answer.options)
			outbound[id] = answer
		}
		owner := r.open
		r.sending = true
		err := r.send(outbound, queue)
		if owner != r.open || !r.sending || r.phase != questionPending {
			return
		}
		r.sending = false
		if err != nil {
			r.failed = true
			toolOpen(&r.open).Set(true)
			return
		}
	}
	r.submitted, r.failed = answers, false
	toolOpen(&r.open).Set(false)
	if queue {
		r.phase = questionQueued
		if r.send == nil {
			// Gallery playback uses the recorded gap between turn end and delivery.
			r.deliveryAt = r.turnEndsAt.Add(q.AnswerReceivedAt.Sub(q.AskingTurnCompletedAt))
		}
		return
	}
	r.drafts = nil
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
	defer r.publish()
	r.deliveryAt = time.Time{}
	if err != nil {
		r.phase, r.failed, r.submitted = questionPending, true, nil
		toolOpen(&r.open).Set(true)
		return
	}
	r.drafts = nil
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

// Timing and delivery change independently from the editable draft.
// Only changing prompt or switching between editor and receipt replaces it.
type questionStage struct {
	phase          questionPhase
	step           int
	failed         bool
	ends, delivery time.Time
}

func (r *questionReplay) stage() questionStage {
	return questionStage{r.phase, r.step, r.failed, r.turnEndsAt, r.deliveryAt}
}
func (r *questionReplay) publish() {
	if r.view != nil {
		r.view.Set(new(r.stage()))
	}
}
func (r *questionReplay) reset(phase questionPhase) {
	*r = questionReplay{open: r.open, view: r.view, phase: phase, send: r.send, noReplay: r.noReplay}
	toolOpen(&r.open).Set(true)
}

func (r *questionReplay) render(width float32, m *inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame) ui.Element {
	return r.renderQuestion(width, m, prefs, frame, nil)
}

func (r *questionReplay) renderQuestion(width float32, m *inventoryMaterial, prefs *toolCallIconSettings, frame toolReplayFrame, resume func()) ui.Element {
	c := ui.Current()
	q := m.question
	prompts := q.steps()
	open := toolOpen(&r.open)
	if r.view == nil {
		r.view = ui.NewSignalFunc(new(r.stage()), func(a, b *questionStage) bool { return *a == *b })
	}
	view := r.view
	ended := ui.NewSignal(r.turnEnded(frame.now()))
	if resume == nil {
		tick := frame.drive(func(now time.Time, _ bool) time.Duration {
			if view != r.view {
				return 0
			}
			ended.Set(r.turnEnded(now))
			if (r.phase == questionPending || r.phase == questionParked) && r.canQueue(q, now) {
				return r.turnEndsAt.Sub(now)
			}
			if r.phase == questionQueued && !r.deliveryAt.IsZero() {
				if now.Before(r.deliveryAt) {
					return r.deliveryAt.Sub(now)
				}
				r.receiveQueued(nil)
			}
			return 0
		})
		readers.WatchChange(func() any {
			stage := *view.Get()
			if stage == (questionStage{}) {
				return nil
			}
			return stage
		}, tick)
	}
	o := toolReceipt(func() toolcall.Options {
		stage := *view.Get()
		_ = ended.Get()
		if stage.phase == questionPending {
			for _, p := range prompts {
				r.draft(p)
			}
		}
		now := frame.now()
		text := func(key string) string { return galleryText(c.Locale(), key) }
		answer, status := "", ""
		name, summary := text("callHeadAskName"), m.Summary
		o := toolcall.Options{NameWidth: width, Icon: icons.MessageCircle(), BusyIconAccent: prefs.readBusyAccent}
		switch r.phase {
		case questionHistory:
			answer, status = q.Answer, q.receipt()
			if q.Status == "resolved" && q.Answer != "" {
				o.Succeeded = prop.True
			} else if q.Status == "declined" {
				o.StatusIcon = icons.CircleSlash
			}
		case questionPending:
			deferrable := r.isDeferrable(q, now)
			o.Attention = prop.Flag(!r.failed && !deferrable)
			o.SoftAttention = prop.Flag(!r.failed && deferrable)
			o.Failed = prop.Flag(r.failed)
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
			status, o.StatusIcon = "callAskParked", icons.CirclePause
		case questionSkipped:
			status, o.StatusIcon = "callAskSkipped", icons.CircleSlash
		case questionQueued:
			// A queued cross-turn reply collapses to a single-line summary and keeps
			// the default arc spinner turning until the next turn delivers it.
			o.Busy = prop.True
			o.ActivityMarkerOnly = prop.True
			o.StatusColor = func() style.Color { return style.Palette.Focus }
			status = "callAskQueued"
		case questionDelivered:
			status = r.receipt
			o.Succeeded = prop.True
		}
		if len(prompts) > 1 {
			name = m.Summary
			count := len(r.submitted)
			if r.phase != questionQueued && r.phase != questionDelivered {
				count = r.answeredCount(prompts)
			}
			progress := galleryText(c.Locale(), "callAskProgress", map[string]any{"answered": count, "total": len(prompts)})
			summary = progress
			if r.phase == questionPending {
				step := galleryText(c.Locale(), "callAskStep", map[string]any{"step": r.step + 1, "total": len(prompts)})
				summary = step + " · " + progress
				o.HideStatusText = prop.Flag(!r.failed)
			}
			if r.phase == questionDelivered {
				status, o.Succeeded = "", prop.True
			}
		} else if r.phase == questionQueued || r.phase == questionDelivered {
			answer = r.submitted[prompts[0].id].summary(prompts[0])
		}
		if answer != "" {
			answer = strings.Join(strings.Fields(answer), " ")
			if r.phase == questionHistory {
				summary += " · " + answer
			} else {
				summary = answer + " · " + summary
			}
		}
		o.Name = prop.Str(name)
		o.Summary = prop.Str(summary)
		if status != "" {
			o.Status = prop.Str(text(status))
			o.CompactStatus = prop.Str(toolCallCompactStatus(c.Locale(), status))
		}
		return o
	})
	o.Detail = func() {
		var entry mount.HandoffOnRemoval
		type promptKey struct {
			phase questionPhase
			step  int
		}
		mount.KeyedAny(func() any { v := *view.Get(); return promptKey{v.phase, v.step} }, func(any) { r.detail(q, prompts, &entry) })
		type footerKey struct {
			stage questionStage
			ended bool
		}
		mount.KeyedAny(func() any { return footerKey{*view.Get(), ended.Get()} }, func(any) {
			footer := r.footer(q, prompts, frame, func() {
				r.publish()
				if resume != nil {
					resume()
				}
			})
			if r.phase == questionParked || r.phase == questionPending && q.canDecline {
				entry.WatchWithin(footer)
			}
		})
	}
	return prefs.mountToolCall("interaction", open, o)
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
	open       *ui.Signal[bool]
}

func (r *questionTurnReceipt) render(width float32, prefs *toolCallIconSettings) ui.Element {
	c := ui.Current()
	answer := strings.Join(strings.Fields(r.answer), " ")
	summary := answer
	if r.topic != "" {
		if summary != "" {
			summary += " · " + r.topic
		} else {
			summary = r.topic
		}
	}
	turnReceipt := liveGallery("callAskTurnReceipt", map[string]any{
		"asked":    r.askedTurn,
		"answered": r.answerTurn,
	})
	o := toolcall.Options{
		NameWidth: width,
		Name:      liveGallery("callAskReceiptName"),
		Summary:   prop.Str(summary),
		Icon:      icons.CornerDownRight(),
		Status:    turnReceipt,
		Succeeded: prop.True,
		Detail: func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
				if r.question != "" {
					ui.Text(r.question).Style(style.Width(style.Fill), style.MinWidth(0), style.FontSize(13), style.LineHeight(1.45), style.TextColor(style.Palette.TextMuted))
				}
				if answer != "" {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Align(style.Start)).Children(func() {
						ui.Icon(icons.Check()).Style(style.Width(14), style.Height(14), style.NoShrink(true), style.Margin(3, 0, 0, 0), style.TextColor(style.Palette.TextMuted)).AccessHidden(true)
						ui.Text(answer).Style(style.Width(style.Fill), style.MinWidth(0), style.FontSize(theme.TokensOf().Peek().Typography.Body), style.FontWeight(500), style.LineHeight(1.45))
					})
				}
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border.Alpha(.44))).AccessHidden(true)
				ui.Text(func() string { return turnReceipt() + " · " + galleryText(c.Locale(), "callAskReceiptDeliveredHint") }).Style(style.Width(style.Fill), style.MinWidth(0), style.FontSize(12), style.LineHeight(1.4), style.TextColor(style.Palette.TextMuted))
			})
		},
	}
	return prefs.mountToolCall("interaction", toolOpen(&r.open), o)
}
