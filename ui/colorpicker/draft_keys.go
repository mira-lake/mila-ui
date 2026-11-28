package colorpicker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

type draftEscape struct {
	editor    uint64
	composing bool
}

type draftEscapes struct {
	pressed, waiting []draftEscape
}

func bindDraftKeys(panel, editor ui.Element, state *State, color *ui.Color, canAct func() bool) {
	marked := editor.Composing()
	editor.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose, ui.InputText:
			marked = ev.Kind == ui.InputCompose && ev.Text != ""
		}
	})
	editor.OnTextKey(func(k ui.TextKey) bool {
		return (k.Key == ui.KeyEscape || k.Key == ui.KeyEnter) && overlay.TextKeyComposing(k, marked)
	})

	// The panel survives a binding change. Consume its queued shortcut even
	// when the editor that received the key has since been replaced.
	id := editor.ID()
	keys := ui.Local(panel, "draft-escape", func() draftEscapes { return draftEscapes{} })
	pressed := keys.pressed
	keys.pressed = nil
	panel.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape && ev.Mods == 0 {
			keys.pressed = append(keys.pressed, draftEscape{editor: id, composing: marked})
		}
	})
	panel.OnShortcut(0, ui.KeyEscape, func() {
		// Shortcuts follow bound-value changes and arrive one per frame.
		keys.waiting = append(keys.waiting, pressed...)
		if len(keys.waiting) == 0 {
			return
		}
		key := keys.waiting[0]
		keys.waiting = keys.waiting[1:]
		if key.editor == id && !key.composing && canAct() {
			escapeDraft(state, color)
		}
	})
}

func escapeDraft(state *State, color *ui.Color) {
	if state.invalid || state.draft != FormatColor(*color, state.Format) {
		state.ResetDraft(*color)
	} else {
		state.Open = false
	}
}
