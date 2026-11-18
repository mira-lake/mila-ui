package gallery

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

func (r *questionReplay) detail(c *ui.Context, q *recordedQuestion, answer string) {
	ui.Column(c).FillWidth().MinWidth(0).Padding(3, 4, 2).Gap(14).Children(func() {
		ui.Text(c, q.Question).FillWidth().MinWidth(0).FontSize(17).FontWeight(550).LineHeight(1.42)
		switch r.phase {
		case questionPending:
			r.editor(c, q)
		case questionParked:
			if draft := r.answer(q); draft != "" {
				ui.Text(c, draft).FillWidth().MinWidth(0).FontSize(14).TextColor(c.Theme().TextMuted)
			}
		default:
			speechbubble.Bubble(c.Key("answer"), speechbubble.Options{Text: answer, MaxWidth: 540, PreviewLines: -1}).Label(galleryText(c.Locale(), "callAnswerLabel"))
		}
		r.footer(c, q)
	})
}

func (r *questionReplay) hint(c *ui.Context, q *recordedQuestion) string {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	switch r.phase {
	case questionPending:
		switch {
		case r.turnEnded(c.Now()):
			return text("callAskIdleHint")
		case r.canQueue(q, c.Now()):
			return text("callAskAsyncHint")
		case q.message():
			return text("callAskReplyHere")
		default:
			return text("callAskNativeHint")
		}
	case questionParked:
		if r.turnEnded(c.Now()) {
			return text("callAskParkedHint") + " " + text("callAskIdleHint")
		}
		return text("callAskParkedHint")
	case questionQueued:
		return text("callAskQueuedHint")
	case questionHistory:
		if q.QuestionTurn > 0 && q.AnswerTurn > 0 {
			return galleryText(c.Locale(), "callAskTurnReceipt", map[string]any{"asked": q.QuestionTurn, "answered": q.AnswerTurn})
		}
	}
	if !q.message() {
		return text("callAskNativeReceipt")
	}
	return ""
}

func (r *questionReplay) footer(c *ui.Context, q *recordedQuestion) {
	settled := r.phase == questionHistory || r.phase == questionDelivered
	hint := r.hint(c, q)
	if settled && hint != "" {
		ui.Text(c, hint).FillWidth().MinWidth(0).TextAlign(ui.End).FontSize(11).TextColor(c.Theme().TextMuted)
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
		ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(.63)).AccessHidden(true)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(6).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			if settled && len(q.Options) > 0 {
				label := galleryText(c.Locale(), "callAskOriginalChoices", map[string]any{"count": len(q.Options)})
				ui.Row(c).Grow(1).MinWidth(0).Children(func() {
					trigger := ui.CollapsibleBase(c.Key("source-choices"), &r.showOptions).Trigger
					button.StyleButton(c, trigger, button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).
						Label(label).TextColor(c.Theme().TextMuted).FontSize(12)
					trigger.Children(func() {
						chevron := icons.ChevronRight()
						if r.showOptions {
							chevron = icons.ChevronDown()
						}
						ui.Icon(c, chevron).Size(13, 13).AccessHidden(true)
						ui.Text(c, label)
					})
				})
			} else if hint != "" {
				ui.Text(c, hint).MinWidth(0).Basis(170).Grow(1).FontSize(12).LineHeight(1.4).TextColor(c.Theme().TextMuted)
			}
			if r.phase != questionQueued {
				ui.Row(c).MinWidth(0).MaxWidthPercent(100).Wrap().Justify(ui.End).AlignItems(ui.Center).Gap(6).Children(func() { r.actions(c, q) })
			}
		})
		if settled && r.showOptions {
			r.originalOptions(c, q)
		}
	})
}

func (r *questionReplay) actions(c *ui.Context, q *recordedQuestion) {
	action := func(key string, primary, enabled bool, icon *ui.SVG, click func()) {
		b := button.Button(c.Key(key), galleryText(c.Locale(), key), button.ButtonOptions{Icon: icon, Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: !enabled}})
		b.FontSize(12).Radius(14)
		if primary {
			t := c.Theme()
			fill := t.Text
			if b.Hovered() || b.Pressed() {
				fill = fill.Mix(t.Background, .14)
			}
			b.Padding(0, 13).Background(fill).Border(1, fill).TextColor(t.Background)
		}
		b.OnClick(click)
	}
	switch r.phase {
	case questionPending:
		valid := r.answer(q) != ""
		if r.canQueue(q, c.Now()) {
			action("callAskLater", false, true, nil, func() { r.phase, r.open = questionParked, false })
			action("callAskQueue", false, valid, nil, func() { r.submit(q, true, c.Now()) })
		}
		action("callAskSend", true, valid, icons.ArrowUp(), func() { r.submit(q, false, c.Now()) })
	case questionParked:
		action("callAskResume", true, true, icons.PencilLine(), func() { r.phase = questionPending })
	case questionHistory, questionDelivered:
		action("callAskReplay", false, true, icons.RotateCcw(), func() {
			*r = questionReplay{open: true, phase: questionPending}
			if duration := q.independentTurnDuration(); duration > 0 {
				r.turnEndsAt = c.Now().Add(duration)
			}
		})
	}
}

func (r *questionReplay) editor(c *ui.Context, q *recordedQuestion) {
	var options []radiocard.RadioCardOption
	descriptive := false
	for i, opt := range q.Options {
		desc := opt.description()
		options = append(options, radiocard.RadioCardOption{ID: strconv.Itoa(i + 1), Label: opt.Label, Description: desc})
		descriptive = descriptive || desc != ""
	}
	if (q.AllowCustomAnswer != nil && *q.AllowCustomAnswer) || (q.AllowCustomAnswer == nil && q.message()) {
		options = append(options, radiocard.RadioCardOption{ID: "free", Label: galleryText(c.Locale(), "callAskFree"), Icon: icons.PencilLine()})
	}
	label := galleryText(c.Locale(), "callAskChoices")
	if descriptive {
		radiocard.RadioCards(c.Key("options"), &r.choice, options, radiocard.RadioCardsOptions{Label: label, MinCardWidth: 184})
	} else {
		ui.RadioGroup(c.Key("options"), func() {
			for _, option := range options {
				chip := ui.RadioBase(c.Key(option.ID), &r.choice, option.ID).Label(option.Label).
					MinWidth(0).MaxWidthPercent(100).MinHeight(34).Gap(6).Padding(6, 12).Radius(17).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				t := c.Theme()
				chosen := r.choice == option.ID
				fill, edge, ink := t.Surface, t.Border, t.Text
				if chosen {
					fill, edge, ink = t.Focus.Alpha(.105), t.Focus.Mix(t.Border, .25), t.Focus
				} else if chip.Hovered() {
					fill = t.SurfaceHover
				}
				chip.Background(fill).Border(1, edge).TextColor(ink).Children(func() {
					glyph := option.Icon
					if glyph == nil {
						glyph = icons.CornerDownRight()
					}
					if chosen {
						glyph = icons.Check()
					}
					ui.Icon(c, glyph).Size(14, 14).Shrink(0).AccessHidden(true)
					ui.Text(c, option.Label).MinWidth(0).FontSize(13).LineHeight(1.35).AccessHidden(true)
				})
			}
		}).Label(label).Row().Wrap().FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6)
	}
	if r.choice == "free" {
		label := galleryText(c.Locale(), "callAskDraft")
		textarea.TextArea(c.Key("draft"), &r.draft, textarea.TextAreaOptions{Label: label, Placeholder: label, MinLines: 2, MaxLines: 5}).FillWidth().MinWidth(0)
	}
}

// Mark the original choice only when the record identifies it unambiguously.
func (r *questionReplay) originalOptions(c *ui.Context, q *recordedQuestion) {
	chosen := r.choice
	if r.phase == questionHistory && q.AllowCustomAnswer != nil && !*q.AllowCustomAnswer {
		for i, opt := range q.Options {
			if opt.Label == q.Answer {
				if chosen != "" {
					chosen = ""
					break
				}
				chosen = strconv.Itoa(i + 1)
			}
		}
	}
	t := c.Theme()
	ui.Column(c).FillWidth().MinWidth(0).Padding(4, 8).Gap(8).Children(func() {
		for i, opt := range q.Options {
			ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
				selected := chosen == strconv.Itoa(i+1)
				mark := ui.Box(c).Size(14, 18).Center().Shrink(0)
				if selected {
					mark.Label(galleryText(c.Locale(), "callAnswerLabel")).Children(func() { ui.Icon(c, icons.Check()).Size(13, 13).TextColor(t.Text) })
				}
				ui.Column(c).MinWidth(0).Grow(1).Gap(2).Children(func() {
					label := ui.Text(c, opt.Label).FillWidth().MinWidth(0).FontSize(13).TextColor(t.TextMuted)
					if selected {
						label.FontWeight(600).TextColor(t.Text)
					}
					if desc := opt.description(); desc != "" {
						ui.Text(c, desc).FillWidth().MinWidth(0).FontSize(12).TextColor(t.TextMuted)
					}
				})
			})
		}
	})
}
