package approval

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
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

// text holds the public answer. Multi-select keeps its editable Other draft
// separate from the encoded labels, even while the checkbox is off.
type answer struct {
	editor         *ui.TextAreaElement
	reset          *ui.Signal[uint64]
	text, selected *ui.Signal[string]
	checked        []*ui.Signal[bool]
	otherChecked   *ui.Signal[bool]
	otherDraft     *ui.Signal[string]
	unmatched      *ui.Signal[bool]
	options        []Option
	other, custom  bool
	singleDraft    string
	syncedOther    string // Last multi-select draft synchronized with text.
}

func (a *answer) restoreChecks(raw string) {
	var labels []*string
	malformed := raw != "" && json.Unmarshal([]byte(raw), &labels) != nil
	// Empty arrays and null both mean no selection. Preserve all other
	// records verbatim until an edit replaces them.
	if !malformed && len(labels) == 0 {
		raw = ""
	}
	if a.text.Peek() != raw {
		if a.unmatched == nil {
			// On first mount only, publish an empty prefill before actions
			// read it, preserving subscriptions established before the card.
			a.text.OwnedWrite()
		}
		a.text.Set(raw)
	}
	counts := make(map[string]int, len(labels))
	if !malformed {
		for _, label := range labels {
			if label == nil {
				// JSON null must invalidate the entire record, including earlier matches.
				clear(counts)
				malformed = true
				break
			}
			counts[*label]++
		}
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
	// A label matching any preset always restores as a preset.
	for _, opt := range a.options {
		delete(counts, opt.Label)
	}
	var draft string
	unmatched := malformed
	for label := range counts {
		if strings.TrimSpace(label) == "" {
			continue
		}
		if !a.other {
			unmatched = true
			break
		}
		// One editor cannot represent multiple distinct custom labels.
		if draft != "" {
			draft = ""
			unmatched = true
			break
		}
		draft = label
	}
	if a.unmatched == nil {
		a.unmatched = ui.NewSignal(unmatched)
	} else {
		a.unmatched.Set(unmatched)
	}
	if a.other {
		a.syncedOther = draft
		if a.otherChecked == nil {
			a.otherDraft = ui.NewSignal(draft)
			a.otherChecked = ui.NewSignal(draft != "")
			return
		}
		if draft == "" {
			a.otherChecked.Set(false)
			a.otherDraft.Set("")
		} else {
			a.otherDraft.Set(draft)
			a.otherChecked.Set(true)
		}
	}
}

func (a *answer) saveChecks() {
	if a.unmatched != nil {
		a.unmatched.Set(false)
	}
	var labels []string
	for i, checked := range a.checked {
		if checked.Peek() {
			labels = append(labels, a.options[i].Label)
		}
	}
	if a.otherChecked != nil && a.otherChecked.Peek() {
		if draft := strings.TrimSpace(a.otherDraft.Peek()); draft != "" && !slices.Contains(labels, draft) {
			labels = append(labels, draft)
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
		a.singleDraft = a.text.Peek()
	}
	a.custom = id == questionOtherID && a.other
	if a.custom {
		a.text.Set(a.singleDraft)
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
		input := func(value *ui.Signal[string], key string, label func() string) {
			if a.reset == nil {
				a.reset = ui.NewSignal(uint64(0))
			}
			mount.KeyedUint64(a.reset.Get, func(revision uint64) {
				// Starting a composition deletes the selection in the native editor.
				// Keep that tentative edit local until the composition ends.
				draft := ui.NewSignal(value.Peek())
				editor := textarea.TextArea(draft, textarea.Options{Label: label, Placeholder: func() string { return copyOtherPlaceholder(c) }, Size: theme.ControlSmall, MinLines: 2, MaxLines: 6, ReadOnly: readOnly})
				a.editor = editor
				if q.Other && !q.MultiSelect && len(q.Options) > 0 {
					mount.IgnoreInheritedRepeat(editor.Element)
				}
				// A host may normalize an edit back to the previous answer in the same batch.
				readers.WatchFunc(value.Get, func(text, _ string) { draft.Set(text) }, nil)
				readers.WatchString(func() string {
					if editor.Composing() {
						return value.Peek()
					}
					return draft.Get()
				}, func(text, _ string) {
					if a.reset.Peek() != revision || ime.blocked(false) || readOnly() {
						draft.Set(value.Peek())
						return
					}
					value.Set(text)
				})
				ui.OnCleanup(func() {
					if a.editor == editor {
						a.editor = nil
					}
				})
				finish := func() {
					if ime.owner == editor {
						ime.owner = nil
					}
				}
				ui.OnCleanup(finish)
				// Window blur can leave the native preedit intact.
				editor.Element.Key(key)
				readers.WatchBool(editor.Composing, func(composing, _ bool) {
					if composing {
						ime.owner = editor
					} else {
						finish()
					}
				})
			})
		}
		if len(q.Options) == 0 {
			input(a.text, "approval-q-freeform", groupLabel)
			return
		}
		otherInputLabel := func() string { return copyOtherInputLabel(c) }
		if q.MultiSelect {
			group := ui.Column().Key("approval-q-checkboxes").Role(ui.RoleGroup).Label(groupLabel)
			var otherCheck ui.Element
			group.Style(s.Width(s.Fill), s.MinWidth(0)).Disabled(readOnly).Children(func() {
				saveChecks := func() { a.saveChecks() }
				for i, opt := range q.Options {
					o := checkbox.Options{Label: prop.Str(opt.Label)}
					if opt.Description != "" {
						o.Description = prop.Str(opt.Description)
					}
					checkbox.Checkbox(a.checked[i], o).Key(questionOptionID(i)).OnChange(saveChecks)
				}
				if q.Other {
					otherCheck = checkbox.Checkbox(a.otherChecked, checkbox.Options{
						Label:       func() string { return copyOtherLabel(c) },
						Description: func() string { return copyOtherDescription(c) },
					}).Key(questionOtherID).OnChange(saveChecks)
				}
			})
			if q.Other {
				handoff := mount.HandoffOnRemoval{PreventScroll: true}
				handoff.Bind(otherCheck)
				ui.Show(a.otherChecked.Get, func() {
					slot := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
					handoff.WatchWithin(slot)
					slot.Children(func() {
						input(a.otherDraft, "approval-q-other-input", otherInputLabel)
					})
					// Native undo and redo update the signal without OnChange.
					// Skip the initial draft and replacements from SetAnswer.
					readers.WatchString(a.otherDraft.Get, func(draft, _ string) {
						previous := a.syncedOther
						a.syncedOther = draft
						if strings.TrimSpace(draft) != strings.TrimSpace(previous) {
							a.saveChecks()
						}
					})
				})
			}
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
					Disabled:    opt.Label == "",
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

		var navigating, focusOther bool
		radios := radiocard.RadioCards(a.selected, readOptions, radiocard.Options{
			Label: groupLabel, Layout: radiocard.List, Compact: true,
			OnChange: func(id string) {
				a.choose(id)
				focusOther = id == questionOtherID && !navigating
			},
		}).Key("approval-q-radios").Disabled(readOnly)
		var handoff mount.HandoffOnRemoval
		if q.Other || q.Optional {
			handoff.PreventScroll = true
			handoff.Bind(radios)
			// TabStop(false) also makes empty space take pointer focus.
			// Only enable the group when it receives the handoff.
			radios.OnFocus(func(on bool) {
				if on {
					radios.TabStop(false).FocusRing(false)
				}
			})
		}
		if q.Other {
			mount.ObserveInput(radios, func(e ui.InputEvent) {
				navigating = e.Kind == ui.InputKeyDown && e.Key != ui.KeyEnter && e.Key != ui.KeySpace
			})
			radios.OnKey(func(k ui.KeyEvent) bool {
				if a.editor != nil && k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) && !readOnly() {
					a.editor.Focus()
					return true
				}
				return false
			}).OnKey(mount.RepeatActivation)
			ui.Show(func() bool { return a.selected.Get() == questionOtherID }, func() {
				slot := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
				handoff.WatchWithin(slot)
				slot.Children(func() {
					input(a.text, "approval-q-other-input", otherInputLabel)
				})
				if focusOther {
					focusOther = false
					if a.editor != nil && !ui.Untrack(readOnly) {
						a.editor.Focus()
					}
				}
			})
		} else {
			mountRecordedAnswer(c, a, tokens)
		}
		if q.Optional {
			ui.Show(func() bool {
				return (a.selected.Get() != "" || a.text.Get() != "") && !readOnly()
			}, func() {
				clear := button.Button(func() string { return copyClearSelection(c) }, button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Compact},
				}).Key("approval-q-clear").Style(s.AlignSelf(s.Start))
				handoff.Watch(clear)
				button.BindClick(clear, nil, func() {
					if !readOnly() {
						st.SetAnswer(index, "")
					}
				})
			})
		}
	})
}

// A recorded answer may not fit the available choices and custom editor.
func mountRecordedAnswer(c *ui.Context, a *answer, tokens ui.Reader[*theme.Tokens]) {
	ui.Show(func() bool {
		if a.selected != nil {
			return a.selected.Get() == "" && a.text.Get() != ""
		}
		if a.unmatched != nil && a.unmatched.Get() {
			return true
		}
		if a.otherChecked != nil && a.otherChecked.Get() {
			return false
		}
		for _, checked := range a.checked {
			if checked.Get() {
				return false
			}
		}
		return a.text.Get() != ""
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
