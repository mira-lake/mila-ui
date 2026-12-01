package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// bindEditorKeys lets the native single-line editor commit a candidate with
// Enter, without interpreting its submit notice as a picker action.
func bindEditorKeys(ed ui.Element, pending *enterBatch, popupOpen *bool, key func(ui.TextKey) bool, submit func(), edit func(bool)) {
	suppress := *pending == candidateEnter
	*pending = noEnter
	if clipped(ed) {
		// A clipped editor can retain keyboard focus.
		ed.ReadOnly(true)
		return
	}
	if ed.IsDisabled() {
		return
	}
	popupOpenAtText := ui.Local(ed, "path-editor-popup-open", func() bool { return false })
	editSource := overlay.TrackEditSourceOn(ed, ed, func(ev ui.InputEvent, _ bool, directChar bool) {
		switch ev.Kind {
		case ui.InputText:
			*popupOpenAtText = directChar && (popupOpen == nil || *popupOpen)
		case ui.InputCommand, ui.InputCompose:
			*popupOpenAtText = false
		}
	})
	preedit := editSource.Preedit()
	if edit != nil {
		ed.OnChange(func() {
			allowDrill := editSource.ConsumeDirectChar() && *popupOpenAtText
			*popupOpenAtText = false
			edit(allowDrill)
		})
	}
	ed.OnTextKey(func(k ui.TextKey) bool {
		composing := preedit.Composing(k)
		// Only Enter and Shift+Enter can produce a native submit. A later
		// candidate chord must leave an earlier queued submit intact.
		if k.Key == ui.KeyEnter && k.Mods&^ui.Shift == 0 {
			if !composing {
				*pending = ordinaryEnter
			} else if *pending == noEnter {
				*pending = candidateEnter
			}
		}
		if composing {
			// A key delivered during preedit must not move focus or close
			// an enclosing popup or dialog.
			return k.Key == ui.KeyTab || k.Key == ui.KeyEscape
		}
		return key(k)
	})
	ed.OnSubmit(func() {
		if !suppress {
			submit()
		}
	})
}

// Native submit notices coalesce within an input batch. Any ordinary Enter
// in that batch keeps its submission, regardless of candidate key ordering.
type enterBatch uint8

const (
	noEnter enterBatch = iota
	candidateEnter
	ordinaryEnter
)
