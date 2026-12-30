package taginput

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// tagKeyboard belongs to one mounted field. Each keyed row registers its
// focus target only for the lifetime of that row.
type tagKeyboard struct {
	escape      mount.EscapePress
	input       *ui.TextInputElement
	cb          *suggestionBox
	chips       map[tagKey]ui.Element
	focusedChip string
	chipDelete  ui.Key
	rtl         ui.Reader[bool]
	ime         *imeTracker
}

// FocusTakesText sees disabled ancestors even before their next paint.
func acceptsText(c *ui.Context, el ui.Element) bool {
	return !ui.Untrack(el.Focused) || c.FocusTakesText()
}

func (kb *tagKeyboard) focusEditor() {
	if kb.input != nil {
		kb.input.Focus()
	}
}

func (kb *tagKeyboard) focusChip(values []string, index int) bool {
	if index < 0 {
		return false
	}
	el := kb.chips[tagAt(values, index)]
	if !el.Valid() {
		return false
	}
	el.Focus(ui.FocusOptions{FocusVisible: true})
	return true
}

func (kb *tagKeyboard) focusNeighbor(edits *tagEdits, key tagKey, offset int) {
	cur, idx := edits.locate(key)
	next := idx + offset
	if idx < 0 || next >= len(cur) {
		kb.focusEditor()
		return
	}
	kb.focusChip(cur, next)
}

func (kb *tagKeyboard) previousKey() ui.Key {
	if kb.rtl != nil && kb.rtl.Peek() {
		return ui.KeyRight
	}
	return ui.KeyLeft
}

func (kb *tagKeyboard) composing() bool {
	return kb.ime.editorMarked || ui.Untrack(kb.input.Composing)
}

// Handle keys before the suggestion popup and single-line submit handlers.
func (kb *tagKeyboard) editorKey(k ui.KeyEvent, edits *tagEdits, cb *suggestionBox) bool {
	// A chip removal moves focus here while its delete key is still held.
	if !k.Repeat {
		kb.chipDelete = 0
	} else if k.Key == kb.chipDelete && kb.chipDelete != 0 {
		return true
	}
	if kb.composing() {
		switch k.Key {
		case ui.KeyEnter:
			if k.Mods == 0 || k.Mods == ui.Ctrl || k.Mods == ui.Cmd {
				kb.ime.editorCandidate = confirmedByEnter
				return true
			}
		case ui.KeyDown, ui.KeyUp:
			return k.Mods == 0
		case ui.KeyEscape:
			if k.Mods == 0 {
				kb.ime.editorCandidate = noCandidate
			}
		}
		return false
	}
	if k.Mods != 0 {
		return false
	}
	if k.Key == ui.KeyEnter && k.Repeat {
		return true
	}
	if !edits.canEdit() {
		switch k.Key {
		case ui.KeyDown, ui.KeyUp, ui.KeyEnter:
			if cb != nil {
				cb.close()
			}
			return true
		}
		return false
	}
	if (k.Key == kb.previousKey() || k.Key == ui.KeyBackspace) && edits.draft.Peek() == "" {
		if k.Key == ui.KeyBackspace && k.Repeat {
			return true
		}
		cur := edits.values.Peek()
		return kb.focusChip(cur, len(cur)-1)
	}
	// A reactive directory may switch to nil without replacing the input.
	if cb != nil && !edits.completion.Peek() {
		switch k.Key {
		case ui.KeyDown, ui.KeyUp:
			cb.close()
			return true
		case ui.KeyEnter:
			edits.commit(edits.draft.Peek(), true)
			return true
		}
	}
	return false
}

func (kb *tagKeyboard) bindEditor(hub *overlay.InputHub, edits *tagEdits, cb *suggestionBox) {
	input := kb.input
	kb.cb = cb
	if cb != nil {
		ui.Watch(edits.completion.Get, func(on, _ bool) {
			if on {
				input.AutoComplete(ui.AutoCompleteList)
				input.Role(ui.RoleComboBox)
			} else {
				input.AutoComplete(ui.AutoCompleteNone)
				input.Role(ui.RoleTextField)
				cb.close()
			}
		})
	}

	kb.observeEditor(hub, cb)
	if edits.comma {
		// Menu and primary-selection pastes bypass key and text events.
		input.OnPaste(func(text string) bool {
			kb.ime.insertedComma = strings.HasSuffix(text, ",")
			return false
		})
	}
	input.OnKey(func(k ui.KeyEvent) bool {
		return kb.escape.Handle(k) || kb.editorKey(k, edits, cb)
	})
	input.OnChange(func() {
		comma := overlay.TakePreeditSubmit(&kb.ime.insertedComma)
		edits.duplicate.Set("")
		if cb != nil {
			// A clear cannot confirm a comma. Leave it to the buffer watch
			// so choosing a row can still validate the previous query.
			text := cb.text.Peek()
			if text == "" {
				return
			}
			// A reactive directory may depend on the text just entered.
			edits.draft.Set(text)
		}
		if !comma || kb.composing() || kb.ime.editorCandidate != noCandidate {
			return
		}
		draft := edits.draft.Peek()
		_, end := input.TextSelection()
		if end == utf8.RuneCountInString(draft) && edits.commitComma("", draft, false) && cb != nil {
			cb.text.Set(edits.draft.Peek())
		}
	})
	input.OnSubmit(func() {
		if !kb.composing() {
			edits.commit(edits.draft.Peek(), !edits.completion.Peek())
		}
	})
}

func (kb *tagKeyboard) chipKey(k ui.KeyEvent, edits *tagEdits, key tagKey, id uint64, client *chipTextClient, remove func()) bool {
	if !edits.canEdit() {
		return false
	}
	ime := kb.ime
	ime.selectChip(id)
	composing := ime.chipComposing(id)
	if !composing {
		ime.chipCandidate = noCandidate
	}
	if k.Mods != 0 {
		return !composing && k.Mods == ui.Cmd && k.Key == ui.KeyV && client.Command("paste", true)
	}
	switch k.Key {
	case ui.KeyBackspace, ui.KeyDelete:
		if !composing && !k.Repeat {
			kb.chipDelete = k.Key
			remove()
		}
	case ui.KeyEnter:
		if composing {
			ime.chipCandidate = confirmedByEnter
		}
		// Never let Enter activate the remove button.
	case ui.KeySpace:
		// TextClient forwards the space without activating the button.
	case ui.KeyEscape:
		if composing {
			ime.chipCandidate = noCandidate
		} else {
			kb.escape.Take()
			kb.focusEditor()
		}
	case ui.KeyLeft, ui.KeyRight:
		if !composing {
			offset := 1
			if k.Key == kb.previousKey() {
				offset = -1
			}
			kb.focusNeighbor(edits, key, offset)
		}
	default:
		return false
	}
	return true
}

func (kb *tagKeyboard) insertFromChip(edits *tagEdits, typed string, fromPreedit bool) {
	edits.duplicate.Set("")
	draft := edits.draft.Peek()
	kb.focusEditor()
	if kb.cb == nil && edits.commitComma(draft, typed, fromPreedit) {
		return
	}
	if kb.input == nil || !kb.input.Valid() {
		edits.draft.Set(draft + typed)
		return
	}
	kb.ime.insertedComma = !fromPreedit && strings.HasSuffix(typed, ",")
	cur := draft
	if kb.cb != nil {
		cur = kb.cb.text.Peek()
	}
	end := utf8.RuneCountInString(cur)
	kb.input.ReplaceText(end, end, typed)
}
