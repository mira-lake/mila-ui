package taginput

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

func (kb *tagKeyboard) observeEditor(hub *overlay.InputHub, cb *suggestionBox) {
	c := ui.Current()
	ime := kb.ime
	hub.Observe(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose:
			ime.editorMarked = ev.Text != ""
			if ime.editorMarked {
				ime.editorCandidate = awaitingText
				ime.editorClearGen++
				if cb != nil && cb.open.Peek() {
					cb.close()
				}
			} else if ime.editorCandidate == awaitingText {
				ime.editorClearGen++
				gen := ime.editorClearGen
				c.Post(func() {
					if ime.editorClearGen == gen && !ime.editorMarked && ime.editorCandidate == awaitingText {
						ime.editorCandidate = noCandidate
					}
				})
			}
		case ui.InputText:
			// Native replacement announces an empty preedit before the
			// committed text, while the editor still has the mark.
			ime.preeditComma = !strings.HasSuffix(ev.Text, ",") || kb.composing() ||
				ime.editorCandidate == confirmedByEnter ||
				(ime.editorCandidate == awaitingText && ev.Text != ",")
			ime.editorMarked = false
			ime.editorCandidate = noCandidate
			ime.editorClearGen++
		case ui.InputKeyUp:
			if ev.Key == kb.chipDelete {
				kb.chipDelete = 0
			}
		case ui.InputKeyDown, ui.InputCommand:
			// History and deletion can expose a trailing comma without inserting one.
			ime.preeditComma = !(ev.Text == "paste" || ev.Text == "pasteAndMatchStyle" ||
				ev.Mods == ui.Cmd && ev.Key == ui.KeyV || ev.Mods == ui.Shift && ev.Key == ui.KeyInsert)
			if !kb.composing() {
				ime.editorCandidate = noCandidate
			}
		}
	})

	// An external assignment can end the native composition without an
	// InputCompose event. An ordinary end already cleared editorMarked.
	ui.Watch(kb.input.Composing, func(marked, _ bool) {
		if !marked && ime.editorMarked {
			ime.clearEditorIME()
		}
	})

	// Watch leaves the suggestion popup's blur handler intact. Both blur and
	// unmount invalidate any pending end-of-composition callback.
	ui.Watch(kb.input.Focused, func(focused, _ bool) {
		if !focused {
			ime.clearEditorIME()
		}
	})
	ui.OnCleanup(func() { ime.clearEditorIME() })
}

func (ime *imeTracker) selectChip(id uint64) {
	if ime.chipOwner != 0 && ime.chipOwner != id {
		ime.clearChipIME()
	}
}

func (ime *imeTracker) endChip(id uint64) {
	if ime.chipOwner == id {
		ime.clearChipIME()
	}
}

func (ime *imeTracker) composeChip(c *ui.Context, id uint64, text string) {
	ime.selectChip(id)
	ime.chipMarked = text != ""
	if ime.chipMarked {
		ime.chipOwner = id
		ime.chipCandidate = awaitingText
		ime.chipClearGen++
		ime.chipComposeGen++
	} else if ime.chipOwner == id && ime.chipCandidate == awaitingText {
		// Replacement text can follow an empty preedit in the same event
		// turn. An Enter-confirmed candidate can arrive in a later frame.
		ime.chipClearGen++
		gen := ime.chipClearGen
		c.Post(func() {
			if ime.chipClearGen == gen && !ime.chipMarked && ime.chipCandidate == awaitingText {
				ime.chipCandidate = noCandidate
			}
		})
	}
}

func (kb *tagKeyboard) textClient(chip ui.Element, edits *tagEdits) *chipTextClient {
	c := ui.Current()
	id := chip.ID()
	ime := kb.ime
	return &chipTextClient{
		caret: func() ui.Rect {
			if chip.Valid() {
				b := chip.Bounds()
				return ui.Rect{X: b.X + b.W, Y: b.Y, W: 1, H: max(float32(16), b.H)}
			}
			return ui.Rect{W: 1, H: 24}
		},
		onCompose: func(text string) {
			if edits.canEdit() {
				ime.composeChip(c, id, text)
			}
		},
		onEnd: func() { ime.endChip(id) },
		onInsert: func(text string) {
			if !edits.canEdit() {
				return
			}
			fromPreedit := ime.chipOwner == id && (ime.chipMarked || ime.chipCandidate != noCandidate)
			ime.clearChipIME()
			if typed := singleLineText(text); typed != "" {
				kb.insertFromChip(edits, typed, fromPreedit)
			}
		},
		onCommand: func(name string, run bool) bool {
			if name != "paste" && name != "pasteAndMatchStyle" {
				return false
			}
			if ime.chipComposing(id) || !edits.canEdit() || !acceptsText(c, chip) {
				return false
			}
			raw := c.Clipboard().Text()
			if !run {
				for _, r := range raw {
					if !unicode.IsControl(r) {
						return true
					}
				}
				return false
			}
			typed := singleLineText(raw)
			if typed == "" {
				return false
			}
			ime.clearChipIME()
			kb.insertFromChip(edits, typed, false)
			return true
		},
	}
}
