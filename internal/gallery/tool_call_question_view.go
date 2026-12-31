package gallery

import (
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (r *questionReplay) detail(q *recordedQuestion, prompts []questionPrompt, entry *mount.HandoffOnRemoval) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10)).Style(s.Padding(2, 0, 0, 0)).Children(func() {
		switch r.phase {
		case questionPending, questionParked:
			p := prompts[r.step]
			ui.Column().Key(p.id).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10)).Children(func() {
				renderQuestionPrompt(p)
				if r.phase == questionPending {
					renderQuestionChoices(p, r.draft(p), questionAnswer{}, entry)
				} else if answer := ui.Untrack(func() string { return r.answer(p).summary(p) }); answer != "" {
					ui.Text(answer).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(theme.TokensOf().Peek().Typography.Body), s.TextColor(s.Palette.TextMuted))
				}
			})
		default:
			for i, p := range prompts {
				a := r.submitted[p.id]
				if r.phase == questionHistory {
					a = q.historicalAnswer(p)
				}
				group := ui.Column().Key(p.id).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8))
				if i > 0 {
					group.Style(s.Padding(10, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border.Alpha(.44)))
				}
				group.Children(func() {
					prompt := renderQuestionPrompt(p)
					if r.phase == questionSkipped && i == 0 {
						bindQuestionEntry(entry, prompt.PassThrough(true))
					}
					renderQuestionChoices(p, nil, a, nil)
				})
			}
		}
	})
}

func bindQuestionEntry(entry *mount.HandoffOnRemoval, target ui.Element) {
	entry.Bind(target)
	// TabStop also enables pointer focus, so wait until the handoff.
	target.OnFocus(func(on bool) {
		if on {
			target.TabStop(false).FocusRing(false)
		}
	})
}

func renderQuestionPrompt(p questionPrompt) ui.Element {
	return ui.Text(p.text).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(14), s.FontWeight(550), s.LineHeight(1.45))
}

func (r *questionReplay) hasHint(q *recordedQuestion, now time.Time) bool {
	switch r.phase {
	case questionPending:
		return r.failed || r.turnEnded(now) || r.canQueue(q, now) || q.message()
	case questionParked, questionQueued, questionSkipped:
		return true
	case questionHistory:
		if q.Status == "declined" || (q.QuestionTurn > 0 && q.AnswerTurn > 0) {
			return true
		}
	}
	return !q.message()
}

func (r *questionReplay) hint(locale string, q *recordedQuestion, now time.Time) string {
	text := func(key string) string { return galleryText(locale, key) }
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
			return galleryText(locale, "callAskTurnReceipt", map[string]any{"asked": q.QuestionTurn, "answered": q.AnswerTurn})
		}
	}
	if !q.message() {
		return text("callAskNativeReceipt")
	}
	return ""
}

func (r *questionReplay) footer(q *recordedQuestion, prompts []questionPrompt, frame toolReplayFrame, changed func()) ui.Element {
	c := ui.Current()
	now := frame.now()
	showHint := !(len(prompts) > 1 && r.phase == questionPending && !r.failed) && r.hasHint(q, now)
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border.Alpha(.44))).AccessHidden(true)
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(6), s.Justify(s.End), s.Align(s.Center)).Children(func() {
			if showHint {
				ui.Text(func() string { return r.hint(c.Locale(), q, now) }).Style(s.MinWidth(0), s.Basis(170), s.Grow(1), s.FontSize(12), s.LineHeight(1.4), s.TextColor(s.Palette.TextMuted))
			}
			if r.phase != questionQueued {
				ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Wrap(true), s.Justify(s.End), s.Align(s.Center), s.Gap(6)).Children(func() { r.actions(q, prompts, frame, changed) })
			}
		})
	})
}

func (r *questionReplay) actions(q *recordedQuestion, prompts []questionPrompt, frame toolReplayFrame, changed func()) {
	now := frame.now()
	owner := r.view
	stage := r.stage()
	action := func(key string, variant button.Variant, enabled func() bool, icon *ui.SVG, click func()) {
		button.Button(liveGallery(key), button.Options{
			Icon:  func() *ui.SVG { return icon },
			Style: button.Style{Variant: variant, Size: button.Small},
		}).OnKey(mount.RepeatActivation).Disabled(func() bool { return enabled != nil && !enabled() }).OnClick(func() {
			if owner != r.view || stage != r.stage() || r.sending {
				return
			}
			now = frame.now()
			click()
			if owner == r.view {
				changed()
			}
		})
	}
	switch r.phase {
	case questionPending:
		valid := func() bool { return r.answer(prompts[stage.step]).valid() }
		sendLabel := "callAskSend"
		submitVariant := button.Primary
		if r.isDeferrable(q, now) {
			submitVariant = button.Neutral
		}
		if len(prompts) > 1 {
			if r.step > 0 {
				action("callAskPrevious", button.Quiet, nil, nil, func() { r.step-- })
			}
			if r.step < len(prompts)-1 {
				action("callAskNextStep", submitVariant, valid, nil, func() { r.step++ })
				return
			}
			valid = func() bool { return r.answeredCount(prompts) == len(prompts) }
			sendLabel = "callAskSubmit"
		}
		if r.canQueue(q, now) {
			action("callAskLater", button.Quiet, nil, nil, func() {
				if r.canQueue(q, now) {
					r.phase = questionParked
					r.open.Set(false)
				}
			})
			action("callAskQueue", button.Quiet, valid, nil, func() { r.submit(q, true, now) })
		}
		if q.canDecline {
			action("callAskSkip", button.Quiet, nil, nil, func() {
				r.reset(questionSkipped)
			})
		}
		if r.failed {
			sendLabel = "callAskRetry"
		}
		action(sendLabel, submitVariant, valid, icons.ArrowUp(), func() { r.submit(q, false, now) })
	case questionParked:
		action("callAskResume", button.Neutral, nil, icons.PencilLine(), func() { r.phase = questionPending })
	case questionHistory, questionDelivered, questionSkipped:
		if !r.noReplay {
			action("callAskReplay", button.Quiet, nil, icons.RotateCcw(), func() {
				r.reset(questionPending)
				if duration := q.independentTurnDuration(); duration > 0 {
					r.turnEndsAt = now.Add(duration)
				}
			})
		}
	}
}

func renderQuestionChoices(p questionPrompt, draft *questionDraft, answer questionAnswer, entry *mount.HandoffOnRemoval) {
	c := ui.Current()
	if p.multi {
		renderQuestionCheckboxes(p, draft, answer)
		if answer.writeIn != "" || (p.allowWriteIn && draft != nil) {
			renderQuestionWriteIn(draft, answer.writeIn)
		}
		return
	}
	locked := draft == nil
	choice := ""
	var binding *ui.Signal[string]
	if !locked {
		binding = draft.choice
	} else if len(answer.options) > 0 {
		choice = optionChoice(answer.options[0])
	} else if p.allowWriteIn && answer.writeIn != "" && !answer.unclassified {
		choice = writeInChoice
	}
	if locked {
		binding = ui.NewSignal(choice)
	}
	var options []radiocard.Option
	descriptive := false
	for i, opt := range p.options {
		desc := opt.description()
		options = append(options, radiocard.Option{ID: optionChoice(p.optionID(i)), Label: opt.Label, Description: desc})
		descriptive = descriptive || desc != ""
	}
	var group ui.Element
	var editor *ui.TextAreaElement
	var navigating bool
	write := func(id string) {
		if id != writeInChoice || navigating || locked {
			return
		}
		ui.Flush()
		if editor != nil {
			end := utf8.RuneCountInString(draft.text.Peek())
			editor.SetTextSelection(end, end).Focus()
			editor.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	}
	label := liveGallery("callAskChoices")
	if descriptive {
		if p.allowWriteIn && len(options) > 0 {
			group = radiocard.RadioCards(binding, func() []radiocard.Option {
				return append(options[:len(options):len(options)], radiocard.Option{ID: writeInChoice, Label: galleryText(c.Locale(), "callAskFree"), Icon: icons.PencilLine()})
			}, radiocard.Options{Label: label, MinCardWidth: 184, DescriptionSize: 13, OnChange: write}).Disabled(locked)
		} else {
			group = radiocard.RadioCards(binding, options, radiocard.Options{Label: label, MinCardWidth: 184, DescriptionSize: 13}).Disabled(locked)
		}
		if entry != nil {
			bindQuestionEntry(entry, group)
		}
	} else if len(options) > 0 {
		if p.allowWriteIn {
			options = append(options, radiocard.Option{ID: writeInChoice, Icon: icons.PencilLine()})
		}
		group = ui.RadioGroup(func() {
			for i, option := range options {
				chip := ui.RadioBase(binding, option.ID).Key(option.ID).Disabled(locked).DimDisabled(false).
					Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.MinHeight(34), s.Gap(6), s.Padding(6, 12), s.Radius(17), s.Align(s.Center))
				if entry != nil && (binding.Peek() == option.ID || i == 0 && binding.Peek() == "") {
					entry.Bind(chip)
				}
				if option.ID == writeInChoice {
					chip.Label(liveGallery("callAskFree"))
					if !locked {
						choose := func() {
							if binding.Peek() != writeInChoice {
								binding.Set(writeInChoice)
								chip.SetChanged()
							}
							write(writeInChoice)
						}
						chip.OnShortcut(0, ui.KeyEnter, choose).OnKey(mount.RepeatActivation).OnClick(choose)
					}
				} else {
					chip.Label(option.Label)
				}
				if !locked {
					chip.Style(s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
				}
				chosen := func() bool { return binding.Get() == option.ID }
				chip.Style(s.Dynamic(func() s.Attr {
					fill, edge, ink := s.Palette.Surface, s.Palette.Border, s.Palette.Text
					if chosen() {
						t := c.Theme()
						fill, edge, ink = s.Palette.Focus.Alpha(.105), t.Focus.Mix(t.Border, .25), s.Palette.Focus
						if locked {
							fill, edge, ink = s.Palette.TextMuted.Alpha(.08), s.Palette.TextMuted, s.Palette.Text
						}
					}
					return s.Of(s.Background(fill), s.BorderWidth(1), s.BorderColor(edge), s.TextColor(ink))
				})).Children(func() {
					glyph := option.Icon
					if glyph == nil {
						glyph = icons.CornerDownRight()
					}
					ui.Icon(func() *ui.SVG {
						if chosen() {
							return icons.Check()
						}
						return glyph
					}).Style(s.Width(14), s.Height(14), s.NoShrink(true)).AccessHidden(true)
					if option.ID == writeInChoice {
						ui.Text(liveGallery("callAskFree")).Style(s.MinWidth(0), s.FontSize(theme.TokensOf().Peek().Typography.Body), s.LineHeight(1.4)).AccessHidden(true)
					} else {
						ui.Text(option.Label).Style(s.MinWidth(0), s.FontSize(theme.TokensOf().Peek().Typography.Body), s.LineHeight(1.4)).AccessHidden(true)
					}
				})
			}
		}).Key("options").
			Label(label).Disabled(locked).DimDisabled(false).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6))
	}
	if !locked && p.allowWriteIn && group.Valid() {
		// Both radio groups select on arrow navigation as well as activation.
		mount.ObserveInput(group, func(e ui.InputEvent) {
			navigating = e.Kind == ui.InputKeyDown && e.Key != ui.KeyEnter && e.Key != ui.KeySpace
		})
		group.OnKey(func(k ui.KeyEvent) bool {
			if editor != nil && k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
				write(writeInChoice)
				return true
			}
			return false
		}).OnKey(mount.RepeatActivation)
	}
	ui.Show(func() bool {
		return binding.Get() == writeInChoice || len(p.options) == 0 && p.allowWriteIn || locked && answer.writeIn != ""
	}, func() {
		editor = renderQuestionWriteIn(draft, answer.writeIn)
		if entry != nil {
			entry.Target = editor.Element
		}
		ui.OnCleanup(func() {
			if entry != nil && entry.Target == editor.Element {
				entry.Target = ui.Element{}
			}
			editor = nil
		})
		if !locked {
			mount.IgnoreInheritedRepeat(editor.Element)
		}
	})
}

func renderQuestionCheckboxes(p questionPrompt, draft *questionDraft, answer questionAnswer) {
	c := ui.Current()
	if draft == nil {
		for i, option := range p.options {
			id := p.optionID(i)
			if !stringContains(answer.options, id) {
				continue
			}
			ui.Row().Key(id).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Start)).Children(func() {
				ui.Icon(icons.Check()).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.Margin(3, 0, 0, 0), s.TextColor(s.Palette.TextMuted)).AccessHidden(true)
				ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(2)).Children(func() {
					ui.Text(option.Label).Style(s.FontSize(theme.TokensOf().Peek().Typography.Body), s.LineHeight(1.4))
					if desc := option.description(); desc != "" {
						ui.Text(desc).Style(s.FontSize(12), s.LineHeight(1.4), s.TextColor(s.Palette.TextMuted))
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
	checkboxcard.CheckboxCards(options, checkboxcard.Options{
		Label: func() string { return galleryText(c.Locale(), "callAskChoices") }, MinCardWidth: 184,
	})
}

func renderQuestionWriteIn(draft *questionDraft, answer string) *ui.TextAreaElement {
	locked := draft == nil
	label := liveGallery("callAnswerLabel")
	value := ui.NewSignal(answer)
	if !locked {
		label = liveGallery("callAskDraft")
		value = draft.text
	}
	editor := textarea.TextArea(value, textarea.Options{Label: label, Placeholder: label, MinLines: 2, MaxLines: 5, ReadOnly: prop.Flag(locked)})
	if !locked {
		editor.OnFocus(func(on bool) {
			// A direct press still needs the original layout to place the caret.
			if on && editor.FocusVisible() {
				editor.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
	}
	editor.Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(theme.TokensOf().Peek().Typography.Body))
	return editor
}
