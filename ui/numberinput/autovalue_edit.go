package numberinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func (a *autoCtrl) mountEditor(state inputframe.FieldState) {
	o := a.o
	var hasLeading func() bool
	if o.Icon != nil {
		hasLeading = func() bool { return o.Icon() != nil }
	}

	ui.DynamicOn(a.editGen.Get, func(gen uint64) {
		hub := overlay.NewInputHub()
		var ed *ui.TextInputElement
		wrap := hub.Wrap(func() {
			ed = ui.TextInputBase(a.draft)
			inputframe.StopCaretOnCleanup(ed)
			inputframe.BindTextLabel(ed.Element, o.Label)
			if o.Placeholder != nil || o.AutoValue != nil {
				ed.Placeholder(func() string {
					if ph := prop.ReadText(o.Placeholder); ph != "" {
						return ph
					}
					return prop.ReadText(o.AutoValue)
				})
			}
			if o.ReadOnly != nil {
				ed.ReadOnly(a.readOnly.Get)
			}
			if o.Invalid != nil {
				ed.Element.Invalid(a.invalid.Get)
			}
			ed.Element.FocusRing(false).DimDisabled(false)
			if o.MaxLength > 0 {
				ed.MaxLength(o.MaxLength)
			}
			state.BindEditorStyle(ed.Element, hasLeading, nil, o.Monospace)

			keys := overlay.TrackPreeditOn(ed, hub, func(ev ui.InputEvent, _ bool) {
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
					a.tabBlurArmed = true
					a.c.Post(func() { a.tabBlurArmed = false })
				}
			})
			ed.Element.OnKey(func(ev ui.KeyEvent) bool {
				if (ev.Key == ui.KeyEnter || ev.Key == ui.KeyEscape) &&
					(ed.Composing() || keys.Composing(ui.TextKey{Key: ev.Key, Mods: ev.Mods})) {
					return true
				}
				return false
			})
			ed.OnTextKey(func(k ui.TextKey) bool {
				return (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && keys.Composing(k)
			})

			escaped := false
			keys.OnShortcut(ed.Element, 0, ui.KeyEscape, func() {
				if !a.liveActive() || !mount.FocusedEnabled(ed.Element, a.disabled) {
					return
				}
				escaped = true
				a.pendingBlur = nil
				origin, changed, ok := a.core.CancelEdit(a.value.Peek(), gen)
				if ok {
					a.applyEffective(origin, changed)
					// The display takes focus when it remounts, unless the
					// host redirected focus while restoring the original value.
					if !ui.Untrack(ed.Element.Focused) {
						a.core.TakePendingFocusDisplay()
					}
				}
			})

			// Replacing a selection removes it before the native editor marks
			// the preedit. Only publish after both operations have settled.
			watchNumericDraft(ed, a.draft.Get, &a.core.Draft, func(draft string) {
				if escaped || !a.liveActive() || !mount.FocusedEnabled(ed.Element, a.disabled) {
					return
				}
				a.core.Draft = draft
				next, changed, ok := a.core.ApplyDraftChange(a.value.Peek(), gen)
				if ok {
					a.applyEffective(next, changed)
				}
			})

			ed.OnSubmit(func() {
				if !a.liveActive() || !mount.FocusedEnabled(ed.Element, a.disabled) {
					return
				}
				a.pendingBlur = nil
				a.clearPendingSubmit()
				startAvail := a.availSession
				a.core.Draft = a.draft.Peek()
				final, changed, ok := a.core.FinishEdit(a.value.Peek(), gen, true)
				if !ok {
					return
				}
				finishedGen := a.core.EditorGen()
				a.applyEffective(final, changed)
				if !canFocusAfterCallback(a.c, ed.Element) {
					a.core.TakePendingFocusDisplay()
				}
				ui.Flush()
				if a.core.TakePendingFocusDisplay() && a.triggerEl.Valid() && !a.disabledNow() && canFocusAfterCallback(a.c, ed.Element) {
					a.triggerEl.Focus()
				}
				if !a.submitValid(startAvail, finishedGen, final) {
					return
				}
				if ui.Untrack(a.frame.FocusWithin) {
					o.OnSubmit(final)
					return
				}
				if !ui.Untrack(a.c.FocusInOverlay) && !ui.Untrack(a.c.Root().FocusWithin) {
					return
				}
				// Focus moved outside the frame during OnChange; confirm the
				// field still paints on this frame before delivering OnSubmit.
				a.pendingSubmit = &autoPendingSubmit{
					availSession: startAvail,
					editorGen:    finishedGen,
					final:        final,
				}
				a.submitCheck.Set(true)
				a.blurProbe.Repaint()
			})

			wasFocused := false
			ui.Watch(ed.Element.Focused, func(now, _ bool) {
				if !a.alive {
					return
				}
				if now {
					a.pendingBlur = nil
				}
				if wasFocused && !now && !escaped && a.core.Editing() && a.core.EditorGen() == gen && a.liveActive() {
					pb := &autoPendingBlur{
						edGen:        gen,
						availSession: a.availSession,
						draft:        a.draft.Peek(),
					}
					if a.tabBlurArmed {
						a.tabBlurArmed = false
						a.commitPendingBlur(pb)
					} else {
						a.pendingBlur = pb
						a.blurProbe.Repaint()
					}
				}
				wasFocused = now
			})

			if caret, ok := a.core.TakePendingFocusEditor(); ok && !a.disabled.Peek() && !a.readOnly.Peek() {
				ed.Element.Focus()
				ed.SetTextSelection(caret, caret)
			}
		})
		wrap.Style(s.Grow(1), s.MinWidth(0)).OnPressOutside(func() {
			if a.pendingBlur != nil {
				pb := a.pendingBlur
				a.pendingBlur = nil
				a.commitPendingBlur(pb)
			}
		})
	})
}
