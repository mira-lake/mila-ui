package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func inputControlSize(compact bool) theme.ControlSize {
	if compact {
		return button.Small
	}
	return button.Medium
}

func (h *binding) mountEditor(auto bool) {
	inline := h.value != nil
	tokens := h.gate.tokens
	placeholder := func() string {
		v := h.view.Get()
		if v.placeholder != "" {
			return v.placeholder
		}
		key := "pathPickerInputPlaceholder"
		if inline {
			key = "pathPickerPathInputPlaceholder"
		}
		if h.opts.Mode == ModeFile {
			key += "File"
		} else {
			key += "Dir"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(h.c), key, nil)
	}
	ed := input.Input(h.text, input.Options{
		Size:       inputControlSize(h.opts.Compact),
		Appearance: input.Borderless,
		Label: func() string {
			if l := h.view.Get().label; l != "" {
				return l
			}
			return placeholder()
		},
		Placeholder: placeholder,
		ReadOnly:    func() bool { return h.view.Get().readOnly },
		Invalid:     func() bool { v := h.view.Get(); return v.invalid || v.pathMissing() },
	})
	ed.Disabled(func() bool { return h.view.Get().disabled })
	h.editor = ed
	ui.OnCleanup(func() {
		if h.editor == ed {
			h.editor = nil
		}
	})
	// Keep signal-only changes in sync with the bound value.
	ui.Watch(h.text.Get, func(text, _ string) {
		if text != h.state.inputText && h.allowed() {
			if readers.PeekBool(h.opts.ReadOnly) {
				h.text.Set(h.state.inputText)
				return
			}
			h.state.inputText = text
			h.state.resolveLiteralEdit(inline)
			h.commit()
		}
	})
	ed.AutoComplete(ui.AutoCompleteList).Element.Role(ui.RoleComboBox).Style(
		s.Font(func() string { return tokens.Get().Typography.MonoFont }),
		paintutil.LabelSize(tokens),
		s.SelectionColor(func() s.Color { return tokens.Get().Selection.TextSurface }),
	)
	if inline {
		ed.Expanded(h.popup)
	}
	if auto {
		ed.AutoFocus()
	}
	ui.Watch(h.view.Get, func(*view, *view) { h.state.applyPendingSelection(ed) })
	h.keys(ed, func(k ui.TextKey) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyEscape, ui.KeyUp, ui.KeyDown, ui.KeyTab, ui.KeyBackspace:
		default:
			return false
		}
		v := h.syncView()
		if !h.editable() || !ed.Valid() {
			return !readers.PeekBool(h.opts.ReadOnly)
		}
		a, b := ed.TextSelection()
		handled := v.sess.handleTextKey(h, k, a, b, inline)
		if handled {
			h.commit()
		}
		return handled
	}, func() {
		v := h.syncView()
		if !h.editable() || !ed.Valid() || ed.Composing() {
			return
		}
		v.sess.submit(h, inline)
		h.commit()
	}, func(direct bool) {
		// ReplaceText also emits a change notice. The jump owns its
		// publication until its loader and binding have been checked.
		if h.text.Peek() == h.state.inputText {
			return
		}
		v := h.view.Peek()
		h.state.inputText = h.text.Peek()
		v.sess.resolveEditorEdit(ed, h, inline, direct && (!inline || h.popup.Peek()))
		h.commit()
	}, func() {
		h.text.Set(h.state.inputText)
	})
}

// Observe the target editor itself. Preedit can begin between capture and
// key delivery, even in a single dispatch.
func (h *binding) keys(ed *ui.TextInputElement, key func(ui.TextKey) bool, submit func(), edit func(bool), revert func()) {
	hub := overlay.NewInputHub()
	mount.ObserveInput(ed.Element, func(ev ui.InputEvent) { hub.Dispatch(ev) })
	var undo bool
	src := overlay.TrackEditSourceOn(ed, hub, func(ev ui.InputEvent, _, _ bool) {
		undo = ev.Kind == ui.InputCommand && ev.Text == "undo" ||
			ev.Kind == ui.InputKeyDown && ev.Mods == ui.Cmd && ev.Key == ui.KeyZ
	})
	visible := ed.InView(ui.InViewOptions{})
	available := func() bool {
		return h.allowed() && visible.Peek() && !readers.PeekBool(h.opts.ReadOnly)
	}
	// A collapsed editor must allow traversal and dialog dismissal.
	passThrough := func(k ui.Key) bool {
		return (k == ui.KeyTab || h.open != nil && k == ui.KeyEscape) && !ed.Composing() && !src.Preedit().Marked()
	}
	ed.OnKey(func(k ui.KeyEvent) bool {
		if !h.allowed() || (k.Key == ui.KeyEnter && k.Mods&^ui.Shift == 0 && k.Repeat) {
			return true
		}
		if !visible.Peek() {
			return !passThrough(k.Key)
		}
		if readers.PeekBool(h.opts.ReadOnly) {
			return false
		}
		if ed.Composing() || src.Preedit().Marked() {
			switch k.Key {
			case ui.KeyEnter, ui.KeyEscape, ui.KeyTab, ui.KeyBackspace, ui.KeyDown, ui.KeyUp, ui.KeyF1:
				return true
			}
		}
		if mount.RepeatEscape(k) && h.popup.Peek() {
			return true
		}
		if ed == h.editor && k.Key == ui.KeyF1 && k.Mods == 0 {
			if h.value != nil && !h.popup.Peek() {
				h.state.popupDismissed = false
				h.state.changed()
			}
			h.state.helpOpen = !h.help.Peek()
			h.help.Set(h.state.helpOpen)
			return true
		}
		return false
	})
	ed.OnTextKey(func(k ui.TextKey) bool {
		if !available() {
			return !readers.PeekBool(h.opts.ReadOnly) && !(h.allowed() && passThrough(k.Key))
		}
		if src.Preedit().Composing(k) {
			return true
		}
		return key(k)
	})
	ed.OnSubmit(func() {
		if available() && !ed.Composing() {
			submit()
		}
	})
	ed.OnChange(func() {
		undoing := undo
		undo = false
		direct := src.ConsumeDirectChar()
		if available() {
			// Native undo restores text only. Restore its relative anchor
			// before the session checks which directory owns the read.
			if undoing && ed == h.editor && h.state.inputText == h.undoJump && h.text.Peek() == h.undoText {
				h.state.relativeBaseDir = h.undoBase
			}
			edit(direct)
		} else if revert != nil {
			revert()
		}
	})
}
