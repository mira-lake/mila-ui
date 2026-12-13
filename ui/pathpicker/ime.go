package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *view) size() theme.ControlSize {
	if v.Compact {
		return button.Small
	}
	return button.Medium
}

func (h *binding) mountEditor(auto bool) {
	inline := h.value != nil
	placeholder := func() string {
		v := h.view.Get()
		if v.Placeholder != "" {
			return v.Placeholder
		}
		key := "pathPickerInputPlaceholder"
		if inline {
			key = "pathPickerPathInputPlaceholder"
		}
		if v.Mode == ModeFile {
			key += "File"
		} else {
			key += "Dir"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(h.c), key, nil)
	}
	ui.DynamicOn(func() theme.ControlSize { return h.view.Get().size() }, func(sz theme.ControlSize) {
		ed := input.Input(h.text, input.Options{
			Size: sz, Appearance: input.Borderless,
			Label: func() string {
				if l := h.view.Get().Label; l != "" {
					return l
				}
				return placeholder()
			},
			Placeholder: placeholder, ReadOnly: func() bool { return h.view.Get().ReadOnly },
			Invalid: func() bool { v := h.view.Get(); return v.Invalid || v.sess.target.NotFound },
		})
		h.editor = ed
		ui.OnCleanup(func() {
			if h.editor == ed {
				h.editor = nil
			}
		})
		// Undo and redo restore the editor signal without an OnChange notice.
		ui.Watch(h.text.Get, func(text, _ string) {
			if text != h.state.inputText && h.allowed() {
				h.state.inputText = text
				h.state.resolveLiteralEdit(inline)
				h.commit()
			}
		})
		ed.AutoComplete(ui.AutoCompleteList).Element.Role(ui.RoleComboBox).Style(s.Dynamic(func() s.Attr {
			tok := h.view.Get().tok
			return s.Of(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Label), s.SelectionColor(tok.Selection.TextSurface))
		}))
		if inline {
			ed.Expanded(h.popup)
		}
		if auto {
			ed.AutoFocus()
		}
		readers.WatchSnapshot(h.view.Get, func(*view, *view) { h.state.applyPendingSelection(ed) })
		h.keys(ed, func(k ui.TextKey) bool {
			v := h.view.Peek()
			a, b := ed.TextSelection()
			handled := v.sess.handleTextKey(k, h.state, v.Options, a, b, inline)
			if handled {
				h.commit()
			}
			return handled
		}, func() {
			v := h.view.Peek()
			v.sess.submit(h.state, v.Options, inline)
			h.commit()
		}, func(direct bool) {
			v := h.view.Peek()
			h.state.inputText = h.text.Peek()
			v.sess.resolveEditorEdit(ed, h.state, v.Options, inline, direct && (!inline || h.popup.Peek()))
			h.commit()
		})
	})
}

// Observe the target editor itself. Preedit can begin between capture and
// key delivery, even in a single dispatch.
func (h *binding) keys(ed *ui.TextInputElement, key func(ui.TextKey) bool, submit func(), edit func(bool)) {
	hub := overlay.NewInputHub()
	ed.ObserveInput(hub.Dispatch)
	src := overlay.TrackEditSourceOn(ed, hub, nil)
	visible := ed.InView(ui.InViewOptions{})
	available := func() bool {
		return h.allowed() && visible.Peek() && !readers.Resolve(h.opts.ReadOnly, h.opts.ReadOnlyFunc)
	}
	ed.OnKey(func(k ui.KeyEvent) bool {
		if !h.allowed() || !visible.Peek() {
			return true
		}
		if readers.Resolve(h.opts.ReadOnly, h.opts.ReadOnlyFunc) {
			return false
		}
		if ed.Composing() || src.Preedit().Marked() {
			switch k.Key {
			case ui.KeyEnter, ui.KeyEscape, ui.KeyTab, ui.KeyBackspace, ui.KeyDown, ui.KeyUp, ui.KeyF1:
				return true
			}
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
			return !readers.Resolve(h.opts.ReadOnly, h.opts.ReadOnlyFunc)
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
		direct := src.ConsumeDirectChar()
		if available() {
			edit(direct)
		} else if ed == h.editor {
			h.text.Set(h.state.inputText)
		}
	})
}
