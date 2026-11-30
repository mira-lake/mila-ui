package taginput

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type candidateState uint8

const (
	noCandidate candidateState = iota
	awaitingText
	confirmedByEnter
)

type editorInput struct {
	candidate        candidateState // Until the replacement text, a new editing gesture or blur.
	preeditComma     bool           // The next change notice contains candidate text.
	submittedQuery   *string        // Enter arrived before the popup filtered this query.
	armedText        string         // Single-line text typed/committed while a tag chip held focus.
	armedFromPreedit bool           // Armed text came from an IME composition commit.
	chipOwner        ui.Handle      // Focused tag chip handle owning chipMarked/chipCandidate.
	chipMarked       bool           // Active IME preedit while chipOwner holds focus.
	chipCandidate    candidateState // Pending IME candidate state on chipOwner.
}

func (in *editorInput) clearChipIME() {
	in.chipOwner = ui.Handle{}
	in.chipMarked = false
	in.chipCandidate = noCandidate
}

func (in *editorInput) bindKeys(editor ui.Element, marked bool, query string, completion bool, previous ui.Key, focusLast func() bool) bool {
	suppressComma := overlay.TakePreeditSubmit(&in.preeditComma) || marked || in.candidate != noCandidate
	// Only a confirmed candidate can still be awaiting text after a build
	// with no marked range. A change or blur ends that transaction.
	if in.candidate != confirmedByEnter || editor.Changed() || !editor.Focused() {
		in.candidate = noCandidate
		if marked {
			in.candidate = awaitingText
		}
	}
	editor.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose:
			marked = ev.Text != ""
			if marked {
				in.candidate = awaitingText
			}
		case ui.InputText:
			// An input method can clear its marked range before delivering
			// the replacement. A separately typed comma after a clear is a delimiter.
			in.preeditComma = marked || in.candidate == confirmedByEnter || (in.candidate == awaitingText && ev.Text != ",")
			marked = false
			in.candidate = noCandidate
		case ui.InputKeyDown, ui.InputCommand:
			if !marked {
				in.candidate = noCandidate
			}
		}
	})
	editor.OnTextKey(func(k ui.TextKey) bool {
		switch k.Key {
		case ui.KeyEnter:
			if overlay.Preedit(marked).Enter(k) {
				// Only this key belongs to the candidate. Other queued submits
				// and pointer choices retain their own native notices.
				in.candidate = confirmedByEnter
				return true
			}
			if completion && k.Mods == 0 {
				if text := k.Text(); text != query {
					in.submittedQuery = &text
					return true
				}
			}
		case previous, ui.KeyBackspace:
			if k.Mods == 0 && k.Text() == "" && !overlay.TextKeyComposing(k, marked) {
				return focusLast()
			}
		}
		return false
	})
	return suppressComma
}
