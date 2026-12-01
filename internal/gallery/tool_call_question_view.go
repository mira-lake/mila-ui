package gallery

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (r *questionReplay) detail(c *ui.Context, q *recordedQuestion, prompts []questionPrompt, now time.Time) {
	ui.Column(c).FillWidth().MinWidth(0).Padding(2, 0, 0).Gap(10).Children(func() {
		switch r.phase {
		case questionPending, questionParked:
			p := prompts[r.step]
			ui.Column(c.Key(p.id)).FillWidth().MinWidth(0).Gap(10).Children(func() {
				renderQuestionPrompt(c, p)
				if r.phase == questionPending {
					renderQuestionChoices(c, p, r.draft(p), questionAnswer{})
				} else if answer := r.answer(p).summary(p); answer != "" {
					ui.Text(c, answer).FillWidth().MinWidth(0).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted)
				}
			})
		default:
			for i, p := range prompts {
				a := r.submitted[p.id]
				if r.phase == questionHistory {
					a = q.historicalAnswer(p)
				}
				group := ui.Column(c.Key(p.id)).FillWidth().MinWidth(0).Gap(8)
				if i > 0 {
					group.Padding(10, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.44))
				}
				group.Children(func() {
					renderQuestionPrompt(c, p)
					renderQuestionChoices(c, p, nil, a)
				})
			}
		}
		r.footer(c, q, prompts, now)
	})
}

func renderQuestionPrompt(c *ui.Context, p questionPrompt) {
	ui.Text(c, p.text).FillWidth().MinWidth(0).FontSize(14).FontWeight(550).LineHeight(1.45)
}

func (r *questionReplay) hint(c *ui.Context, q *recordedQuestion, now time.Time) string {
	text := func(key string) string { return galleryText(c.Locale(), key) }
	switch r.phase {
	case questionPending:
		switch {
		case r.failed:
			return text("callAskSendFailedHint")
		case r.turnEnded(now):
			return text("callAskIdleHint")
		case r.canQueue(q, now):
			return text("callAskAsyncHint")
		case q.message():
			return text("callAskReplyHere")
		default:
			// Blocking native questions already surface "Awaiting reply" in the
			// header status pill; keep the footer free of duplicate waiting copy.
			return ""
		}
	case questionParked:
		if r.turnEnded(now) {
			return text("callAskParkedHint") + " " + text("callAskIdleHint")
		}
		return text("callAskParkedHint")
	case questionQueued:
		return text("callAskQueuedHint")
	case questionSkipped:
		return text("callAskSkippedHint")
	case questionHistory:
		if q.Status == "declined" {
			return text("callAskSkippedHint")
		}
		if q.QuestionTurn > 0 && q.AnswerTurn > 0 {
			return galleryText(c.Locale(), "callAskTurnReceipt", map[string]any{"asked": q.QuestionTurn, "answered": q.AnswerTurn})
		}
	}
	if !q.message() {
		return text("callAskNativeReceipt")
	}
	return ""
}

func (r *questionReplay) footer(c *ui.Context, q *recordedQuestion, prompts []questionPrompt, now time.Time) {
	hint := r.hint(c, q, now)
	if len(prompts) > 1 && r.phase == questionPending && !r.failed {
		hint = ""
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
		ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(.44)).AccessHidden(true)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(6).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			if hint != "" {
				ui.Text(c, hint).MinWidth(0).Basis(170).Grow(1).FontSize(12).LineHeight(1.4).TextColor(c.Theme().TextMuted)
			}
			if r.phase != questionQueued {
				ui.Row(c).MinWidth(0).MaxWidthPercent(100).Wrap().Justify(ui.End).AlignItems(ui.Center).Gap(6).Children(func() { r.actions(c, q, prompts, now) })
			}
		})
	})
}

func (r *questionReplay) actions(c *ui.Context, q *recordedQuestion, prompts []questionPrompt, now time.Time) {
	action := func(key string, variant button.Variant, enabled bool, icon *ui.SVG, click func()) {
		button.Button(c.Key(key), galleryText(c.Locale(), key), button.Options{
			Icon:  icon,
			Style: button.Style{Variant: variant, Size: button.Small, Disabled: !enabled},
		}).OnClick(click)
	}
	switch r.phase {
	case questionPending:
		valid := r.answer(prompts[r.step]).valid()
		sendLabel := "callAskSend"
		submitVariant := button.Primary
		if r.isDeferrable(q, now) {
			submitVariant = button.Neutral
		}
		if len(prompts) > 1 {
			if r.step > 0 {
				action("callAskPrevious", button.Quiet, true, nil, func() { r.step-- })
			}
			if r.step < len(prompts)-1 {
				action("callAskNextStep", submitVariant, valid, nil, func() { r.step++ })
				return
			}
			valid = r.answeredCount(prompts) == len(prompts)
			sendLabel = "callAskSubmit"
		}
		if r.canQueue(q, now) {
			action("callAskLater", button.Quiet, true, nil, func() { r.phase, r.open = questionParked, false })
			action("callAskQueue", button.Quiet, valid, nil, func() { r.submit(q, true, now) })
		}
		if q.canDecline {
			action("callAskSkip", button.Quiet, true, nil, func() {
				*r = questionReplay{open: true, phase: questionSkipped, send: r.send}
			})
		}
		if r.failed {
			sendLabel = "callAskRetry"
		}
		action(sendLabel, submitVariant, valid, icons.ArrowUp(), func() { r.submit(q, false, now) })
	case questionParked:
		action("callAskResume", button.Neutral, true, icons.PencilLine(), func() { r.phase = questionPending })
	case questionHistory, questionDelivered, questionSkipped:
		if !r.noReplay {
			action("callAskReplay", button.Quiet, true, icons.RotateCcw(), func() {
				*r = questionReplay{open: true, phase: questionPending, send: r.send}
				if duration := q.independentTurnDuration(); duration > 0 {
					r.turnEndsAt = now.Add(duration)
				}
			})
		}
	}
}

func renderQuestionChoices(c *ui.Context, p questionPrompt, draft *questionDraft, answer questionAnswer) {
	if p.multi {
		renderQuestionCheckboxes(c, p, draft, answer)
		if answer.writeIn != "" || (p.allowWriteIn && draft != nil) {
			renderQuestionWriteIn(c, draft, answer.writeIn)
		}
		return
	}
	locked := draft == nil
	choice := ""
	binding := &choice
	if !locked {
		binding = &draft.choice
	} else if len(answer.options) > 0 {
		choice = optionChoice(answer.options[0])
	} else if p.allowWriteIn && answer.writeIn != "" && !answer.unclassified {
		choice = writeInChoice
	}
	var options []radiocard.RadioCardOption
	descriptive := false
	for i, opt := range p.options {
		desc := opt.description()
		options = append(options, radiocard.RadioCardOption{ID: optionChoice(p.optionID(i)), Label: opt.Label, Description: desc})
		descriptive = descriptive || desc != ""
	}
	if p.allowWriteIn && len(options) > 0 {
		options = append(options, radiocard.RadioCardOption{ID: writeInChoice, Label: galleryText(c.Locale(), "callAskFree"), Icon: icons.PencilLine()})
	}
	label := galleryText(c.Locale(), "callAskChoices")
	if descriptive {
		radiocard.RadioCards(c.Key("options"), binding, options, radiocard.RadioCardsOptions{Label: label, MinCardWidth: 184, DescriptionSize: 13, Disabled: locked})
	} else if len(options) > 0 {
		ui.RadioGroup(c.Key("options"), func() {
			for _, option := range options {
				chip := ui.RadioBase(c.Key(option.ID), binding, option.ID).Label(option.Label).Disabled(locked).DimDisabled(false).
					MinWidth(0).MaxWidthPercent(100).MinHeight(34).Gap(6).Padding(6, 12).Radius(17).AlignItems(ui.Center)
				if !locked {
					chip.Cursor(ui.CursorPointer)
				}
				t := c.Theme()
				chosen := *binding == option.ID
				fill, edge, ink := t.Surface, t.Border, t.Text
				if chosen {
					fill, edge, ink = t.Focus.Alpha(.105), t.Focus.Mix(t.Border, .25), t.Focus
					if locked {
						fill, edge, ink = t.TextMuted.Alpha(.08), t.TextMuted, t.Text
					}
				} else if !locked && chip.Hovered() {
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
					ui.Text(c, option.Label).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.4).AccessHidden(true)
				})
			}
		}).Label(label).Disabled(locked).DimDisabled(false).Row().Wrap().FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6)
	}
	if *binding == writeInChoice || len(p.options) == 0 && p.allowWriteIn || locked && answer.writeIn != "" {
		renderQuestionWriteIn(c, draft, answer.writeIn)
	}
}

func renderQuestionCheckboxes(c *ui.Context, p questionPrompt, draft *questionDraft, answer questionAnswer) {
	if draft == nil {
		for i, option := range p.options {
			id := p.optionID(i)
			if !slices.Contains(answer.options, id) {
				continue
			}
			ui.Row(c.Key(id)).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
				ui.Icon(c, icons.Check()).Size(14, 14).Shrink(0).Margin(3, 0, 0, 0).TextColor(c.Theme().TextMuted).AccessHidden(true)
				ui.Column(c).MinWidth(0).Grow(1).Gap(2).Children(func() {
					ui.Text(c, option.Label).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.4)
					if desc := option.description(); desc != "" {
						ui.Text(c, desc).FontSize(12).LineHeight(1.4).TextColor(c.Theme().TextMuted)
					}
				})
			})
		}
		return
	}
	options := make([]checkboxcard.Option, 0, len(p.options))
	for i, option := range p.options {
		id := p.optionID(i)
		options = append(options, checkboxcard.Option{ID: id, Label: option.Label, Description: option.description(), Checked: draft.checked[id]})
	}
	checkboxcard.CheckboxCards(c.Key("options"), options, checkboxcard.Options{
		Label: galleryText(c.Locale(), "callAskChoices"), MinCardWidth: 184,
	})
}

func renderQuestionWriteIn(c *ui.Context, draft *questionDraft, answer string) {
	locked := draft == nil
	label := galleryText(c.Locale(), "callAnswerLabel")
	value := &answer
	if !locked {
		label = galleryText(c.Locale(), "callAskDraft")
		value = &draft.text
	}
	textarea.TextArea(c.Key("draft"), value, textarea.Options{Label: label, Placeholder: label, MinLines: 2, MaxLines: 5, ReadOnly: locked}).
		FillWidth().MinWidth(0).FontSize(theme.TokensOf(c).Typography.Body)
}
