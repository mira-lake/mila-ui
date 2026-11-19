package gallery

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (r *questionReplay) detail(c *ui.Context, q *recordedQuestion, answer string) {
	ui.Column(c).FillWidth().MinWidth(0).Padding(3, 4, 2).Gap(12).Children(func() {
		ui.Text(c, q.Question).FillWidth().MinWidth(0).FontSize(15).FontWeight(550).LineHeight(1.5)
		if r.phase == questionParked {
			if draft := r.answer(q); draft != "" {
				ui.Text(c, draft).FillWidth().MinWidth(0).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted)
			}
		} else {
			r.choices(c, q, answer)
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

func (r *questionReplay) footer(c *ui.Context, q *recordedQuestion) {
	hint := r.hint(c, q)
	ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
		ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border.Alpha(.63)).AccessHidden(true)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(6).Justify(ui.End).AlignItems(ui.Center).Children(func() {
			if hint != "" {
				ui.Text(c, hint).MinWidth(0).Basis(170).Grow(1).FontSize(12).LineHeight(1.4).TextColor(c.Theme().TextMuted)
			}
			if r.phase != questionQueued {
				ui.Row(c).MinWidth(0).MaxWidthPercent(100).Wrap().Justify(ui.End).AlignItems(ui.Center).Gap(6).Children(func() { r.actions(c, q) })
			}
		})
	})
}

func (r *questionReplay) actions(c *ui.Context, q *recordedQuestion) {
	action := func(key string, primary, enabled bool, icon *ui.SVG, click func()) {
		b := button.Button(c.Key(key), galleryText(c.Locale(), key), button.ButtonOptions{Icon: icon, Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: !enabled}})
		b.FontSize(13).Radius(14)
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
		if q.canDecline {
			action("callAskSkip", false, true, nil, func() {
				*r = questionReplay{open: true, phase: questionSkipped}
			})
		}
		action("callAskSend", true, valid, icons.ArrowUp(), func() { r.submit(q, false, c.Now()) })
	case questionParked:
		action("callAskResume", true, true, icons.PencilLine(), func() { r.phase = questionPending })
	case questionHistory, questionDelivered, questionSkipped:
		if !r.noReplay {
			action("callAskReplay", false, true, icons.RotateCcw(), func() {
				*r = questionReplay{open: true, phase: questionPending}
				if duration := q.independentTurnDuration(); duration > 0 {
					r.turnEndsAt = c.Now().Add(duration)
				}
			})
		}
	}
}

func (r *questionReplay) choices(c *ui.Context, q *recordedQuestion, answer string) {
	locked := r.phase != questionPending
	binding := &r.choice
	if locked {
		snapshot := r.choice
		if r.phase == questionHistory {
			snapshot = q.recordedChoice()
		}
		binding = &snapshot
	}
	var options []radiocard.RadioCardOption
	descriptive := false
	for i, opt := range q.Options {
		desc := opt.description()
		options = append(options, radiocard.RadioCardOption{ID: strconv.Itoa(i + 1), Label: opt.Label, Description: desc})
		descriptive = descriptive || desc != ""
	}
	if q.allowsWriteIn() && len(options) > 0 {
		options = append(options, radiocard.RadioCardOption{ID: "free", Label: galleryText(c.Locale(), "callAskFree"), Icon: icons.PencilLine()})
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
					ui.Text(c, option.Label).MinWidth(0).FontSize(theme.FontBody).LineHeight(1.4).AccessHidden(true)
				})
			}
		}).Label(label).Disabled(locked).DimDisabled(false).Row().Wrap().FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6)
	}
	// An old receipt may contain text without enough evidence to identify a
	// particular suggestion. Show its exact value without marking an option.
	free := *binding == "free" || (len(q.Options) == 0 && q.allowsWriteIn())
	if free || (locked && answer != "" && *binding == "") {
		label := galleryText(c.Locale(), "callAskDraft")
		value := &r.draft
		if locked {
			label = galleryText(c.Locale(), "callAnswerLabel")
			value = &answer
		}
		textarea.TextArea(c.Key("draft"), value, textarea.TextAreaOptions{Label: label, Placeholder: label, MinLines: 2, MaxLines: 5, ReadOnly: locked}).
			FillWidth().MinWidth(0).FontSize(theme.FontBody)
	}
}
