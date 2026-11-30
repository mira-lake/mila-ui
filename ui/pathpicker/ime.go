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
	marked := ed.Composing()
	source := ui.Local(ed, "path-editor-edit-source", func() pathEditSource { return pathEditSource{} })
	// Some input methods end the mark just before delivering their commit.
	endedCompose := false
	preedit := overlay.TrackPreeditOn(ed, ed, func(ev ui.InputEvent, nextMarked bool) {
		switch ev.Kind {
		case ui.InputText:
			source.pasted = false
			source.typed = !marked && !endedCompose && len(ev.Text) == 1 && (popupOpen == nil || *popupOpen)
			endedCompose = false
		case ui.InputCommand:
			endedCompose = false
			source.pasted = ev.Text == "paste" || ev.Text == "pasteAndMatchStyle"
			source.typed = false
		case ui.InputKeyDown:
			endedCompose = false
			source.pasted = source.pasted || ev.Mods == ui.Cmd && ev.Key == ui.KeyV
		case ui.InputCompose:
			endedCompose = !nextMarked && (marked || endedCompose)
			source.typed = false
		}
		marked = nextMarked
	})
	if edit != nil {
		ed.OnChange(func() {
			allowDrill := source.typed && !source.pasted && !preedit.Marked()
			*source = pathEditSource{}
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

type pathEditSource struct {
	typed  bool
	pasted bool
}

// Native submit notices coalesce within an input batch. Any ordinary Enter
// in that batch keeps its submission, regardless of candidate key ordering.
type enterBatch uint8

const (
	noEnter enterBatch = iota
	candidateEnter
	ordinaryEnter
)
