package pathpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// bindEditorKeys lets the native single-line editor commit a candidate with
// Enter, without interpreting its submit notice as a picker action.
func bindEditorKeys(ed ui.Element, pending *enterBatch, key func(ui.TextKey) bool, submit func()) {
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
	marked := ed.Composing()
	ed.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose, ui.InputText:
			marked = ev.Kind == ui.InputCompose && ev.Text != ""
		}
	})
	ed.OnTextKey(func(k ui.TextKey) bool {
		composing := overlay.TextKeyComposing(k, marked)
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
