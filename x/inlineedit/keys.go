package inlineedit

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func (v *documentView) canCapture() bool {
	return v.interactive(false) && (v.state.phase == Idle || v.state.phase == Prompt)
}

func (v *documentView) capture() {
	if !v.scope.Valid() {
		return
	}
	parts := v.scope.SelectedTexts()
	if len(parts) == 1 && parts[0].Text == v.text() {
		_ = v.state.Select(parts[0].Text, Selection{parts[0].Start, parts[0].End})
	}
}

func (v *documentView) selectionKeys() {
	v.scope.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyK || (k.Mods != ui.Ctrl && k.Mods != ui.Super) || !v.canCapture() {
			return false
		}
		if !k.Repeat {
			v.capture()
		}
		return true
	})
	mount.ObserveInput(v.scope, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			v.drag, v.dragSource = interaction{}, ""
			if ev.Button == 0 && v.canCapture() {
				v.drag = v.state.interaction()
				v.dragSource = v.text()
			}
		case ui.InputPointerUp:
			target, source := v.drag, v.dragSource
			v.drag, v.dragSource = interaction{}, ""
			if ev.Button == 0 && !ev.Canceled && target == v.state.interaction() && source == v.text() && v.canCapture() {
				v.capture()
			}
		}
	})
}

func (a *controls) key(k ui.KeyEvent) bool {
	switch {
	case k.Key == ui.KeyEscape && k.Mods == 0:
		if !k.Repeat && !a.composing() {
			a.escape()
		}
	case k.Key == ui.KeyEnter && (k.Mods == ui.Ctrl || k.Mods == ui.Super):
		if !k.Repeat && !a.composing() {
			a.adopt()
		}
	default:
		return false
	}
	return true
}

func (a *controls) composing() bool {
	return a.field != nil && a.field.Focused() && a.field.Composing()
}

func (a *controls) instructionKey(k ui.KeyEvent) bool {
	if k.Key == ui.KeyEnter && k.Mods == 0 {
		if !k.Repeat && !a.composing() {
			a.submit(a.state.instruction().Peek(), 0)
		}
		return true
	}
	return a.key(k)
}
