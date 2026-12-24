package approval

import (
	"encoding/json"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const questionOtherID = "other"

func questionOptionID(index int) string {
	return "opt-" + strconv.Itoa(index)
}

func parseQuestionOptionID(id string, count int) (int, bool) {
	raw, ok := strings.CutPrefix(id, "opt-")
	if !ok {
		return 0, false
	}
	idx, err := strconv.Atoi(raw)
	if err != nil || idx < 0 || idx >= count {
		return 0, false
	}
	return idx, true
}

// The text signal is the single answer source, including native undo/redo.
// Keep a separate local draft when switching from Other to a preset.
type answer struct {
	text, selected *ui.Signal[string]
	checked        []*ui.Signal[bool]
	options        []Option
	other, custom  bool
	saved          string
}

func (a *answer) restoreChecks() {
	var labels []string
	if raw := a.text.Peek(); raw != "" && json.Unmarshal([]byte(raw), &labels) != nil {
		// Ignore partial results from malformed or older answers.
		labels = nil
	}
	counts := make(map[string]int, len(labels))
	for _, label := range labels {
		counts[label]++
	}
	for i, opt := range a.options {
		on := counts[opt.Label] > 0
		if on {
			counts[opt.Label]--
		}
		if a.checked[i] == nil {
			a.checked[i] = ui.NewSignal(on)
		} else {
			a.checked[i].Set(on)
		}
	}
}

func (a *answer) saveChecks() {
	var labels []string
	for i, checked := range a.checked {
		if checked.Peek() {
			labels = append(labels, a.options[i].Label)
		}
	}
	if len(labels) == 0 {
		a.text.Set("")
		return
	}
	raw, _ := json.Marshal(labels) // A slice of strings is always encodable.
	a.text.Set(string(raw))
}

func (a *answer) selection() string {
	text := a.text.Peek()
	id := ""
	if text != "" {
		if a.other {
			id = questionOtherID
		}
		for i, opt := range a.options {
			if opt.Label == text {
				id = questionOptionID(i)
				break
			}
		}
	}
	a.custom = id == questionOtherID
	return id
}

func (a *answer) choose(id string) {
	if a.custom {
		a.saved = a.text.Peek()
	}
	a.custom = id == questionOtherID && a.other
	if a.custom {
		a.text.Set(a.saved)
		return
	}
	if i, ok := parseQuestionOptionID(id, len(a.options)); ok {
		a.text.Set(a.options[i].Label)
	}
}

func mountQuestionsSection(
	c *ui.Context,
	st *State,
	questions []Question,
	tokens ui.Reader[*theme.Tokens],
	ime *imeTracker,
	readOnly func() bool,
) {
	total := len(questions)
	if total == 0 {
		return
	}
	ui.Column().Key("approval-questions").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	).Children(func() {
		for i, q := range questions {
			mountQuestionItem(c, st, q, i, total, tokens, ime, readOnly)
		}
	})
}

func mountQuestionItem(
	c *ui.Context,
	st *State,
	q Question,
	index int,
	total int,
	tokens ui.Reader[*theme.Tokens],
	ime *imeTracker,
	readOnly func() bool,
) {
	qKey := "approval-q-" + strconv.Itoa(index)

	ui.Column().Key(qKey).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		if q.Header != "" || total > 1 {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Wrap(true),
				s.Align(s.Center),
				s.Gap(theme.SpaceInline),
			).Children(func() {
				if q.Header != "" {
					ui.Text(q.Header).Style(
						paintutil.PrimaryLabel(tokens),
						s.FontWeight(s.Medium),
						s.Grow(1),
						s.MinWidth(0),
					)
				} else {
					ui.Box().Style(s.Grow(1), s.MinWidth(0))
				}
				if total > 1 {
					ui.Text(strconv.Itoa(index+1)+" / "+strconv.Itoa(total)).Style(
						paintutil.MutedCaption(tokens),
						s.Font(func() string { return tokens.Get().Typography.MonoFont }),
						s.NoShrink(true),
						s.SingleLine(true),
					)
				}
			})
		}

		if q.Text != "" {
			ui.Text(q.Text).Selectable().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.LineHeight(1.5),
				paintutil.PrimaryBody(tokens),
			)
		}

		if q.Text == "" && q.Header == "" && len(q.Options) == 0 {
			mountAlertBanner(func() string { return copyQuestionMissing(c) }, nil)
			return
		}
		groupLabel := func() string {
			if q.Header != "" {
				return q.Header
			}
			if q.Text != "" {
				return q.Text
			}
			return copyQuestionAnswerLabel(c)
		}

		a := st.answer(index)
		input := func(key string, label func() string) {
			ui.OnCleanup(func() { ime.composing = false })
			editor := textarea.TextArea(a.text, textarea.Options{Label: label, Placeholder: func() string { return copyOtherPlaceholder(c) }, Size: theme.ControlSmall, MinLines: 2, MaxLines: 6, ReadOnly: readOnly})
			editor.Element.Key(key).OnFocusLeave(func() { ime.composing = false })
		}
		if len(q.Options) == 0 {
			input("approval-q-freeform", groupLabel)
			return
		}
		if q.MultiSelect {
			if a.checked == nil {
				a.options = q.Options
				a.checked = make([]*ui.Signal[bool], len(q.Options))
				a.restoreChecks()
			}
			group := ui.Column().Key("approval-q-checkboxes").Role(ui.RoleGroup).Label(groupLabel)
			group.Style(s.Width(s.Fill), s.MinWidth(0)).Disabled(readOnly).Children(func() {
				save := func() { a.saveChecks() }
				for i, opt := range q.Options {
					o := checkbox.Options{Label: prop.Str(opt.Label)}
					if opt.Description != "" {
						o.Description = prop.Str(opt.Description)
					}
					checkbox.Checkbox(a.checked[i], o).Key(questionOptionID(i)).OnChange(save)
				}
			})
			mountRecordedAnswer(c, a, tokens)
			return
		}
		if a.selected == nil {
			a.options = q.Options
			a.other = q.Other
			a.selected = ui.NewSignal(a.selection())
		}
		readOptions := func() []radiocard.Option {
			n := len(q.Options)
			if q.Other {
				n++
			}
			out := make([]radiocard.Option, 0, n)
			for k, opt := range q.Options {
				out = append(out, radiocard.Option{
					ID:          questionOptionID(k),
					Label:       opt.Label,
					Description: opt.Description,
				})
			}
			if q.Other {
				out = append(out, radiocard.Option{
					ID:          questionOtherID,
					Label:       copyOtherLabel(c),
					Description: copyOtherDescription(c),
				})
			}
			return out
		}

		radiocard.RadioCards(a.selected, readOptions, radiocard.Options{
			Label:    groupLabel,
			Layout:   radiocard.List,
			Compact:  true,
			OnChange: func(id string) { a.choose(id) },
		}).Key("approval-q-radios").Disabled(readOnly)
		if q.Other {
			ui.Show(func() bool { return a.selected.Get() == questionOtherID }, func() {
				input("approval-q-other-input", func() string { return copyOtherInputLabel(c) })
			})
			return
		}
		mountRecordedAnswer(c, a, tokens)
	})
}

// A previously recorded answer may no longer match any preset.
func mountRecordedAnswer(c *ui.Context, a *answer, tokens ui.Reader[*theme.Tokens]) {
	ui.Show(func() bool {
		if a.selected != nil {
			return a.selected.Get() == "" && a.text.Get() != ""
		}
		if raw := a.text.Get(); raw == "" || raw == "[]" {
			return false
		}
		for _, checked := range a.checked {
			if checked.Get() {
				return false
			}
		}
		return true
	}, func() {
		ui.Row().Key("approval-q-recorded").Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Wrap(true),
			s.Padding(theme.SpaceMicro, theme.SpaceTight),
			s.Gap(theme.SpaceInline),
			paintutil.SubtleCardSurface(tokens),
		).Children(func() {
			ui.Text(func() string { return copyQuestionAnswerLabel(c) + ":" }).Style(
				paintutil.MutedCaption(tokens),
				s.FontWeight(s.Medium),
				s.NoShrink(true),
			)
			ui.Text(a.text.Get).Selectable().Style(
				paintutil.PrimaryLabel(tokens),
				s.Grow(1),
				s.MinWidth(0),
			)
		})
	})
}
