package numberinput

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func stepIndex(direction int64) int {
	if direction < 0 {
		return 0
	}
	return 1
}

// numberActions coordinates events between the persistent display layer and
// persistent native editor.
type numberActions struct {
	feedback   [2]func()
	binding    *numberBinding
	disabled   ui.Reader[bool]
	active     func() bool
	showEditor *ui.Memo[bool]
	blurProbe  inputframe.BlurProbe

	availSession        uint64
	pending             *numberBlur
	swallowCandidateKey bool
}

type numberBlur struct {
	availSession uint64
	editorGen    uint64
	draft        string
	posted       bool
}

func (a *numberActions) takeCandidateKey() bool {
	swallow := a.swallowCandidateKey
	a.swallowCandidateKey = false
	return swallow
}

func (a *numberActions) commitBlur() {
	pending := a.pending
	a.pending = nil
	b := a.binding
	if pending == nil || !a.active() {
		return
	}
	if !b.core.Editing() || b.core.EditorGeneration() != pending.editorGen || a.availSession != pending.availSession {
		return
	}
	b.finish(pending.draft, false)
}

func (a *numberActions) onBlurPaint(c *ui.Context, disabled bool) {
	pending := a.pending
	if pending == nil {
		return
	}
	if disabled {
		a.pending = nil
		return
	}
	if pending.posted {
		return
	}
	pending.posted = true
	c.Post(func() {
		// Refocusing or a later blur revokes this particular draft.
		if a.pending == pending {
			a.commitBlur()
		}
	})
}

func (a *numberActions) stepFromEditor(ed, frame ui.Element, buf *ui.TextBuffer, mult int64) {
	if !a.active() || !mount.FocusedEnabled(ed, a.disabled) {
		return
	}
	b := a.binding
	startSession := a.availSession
	b.core.Draft = buf.String()
	next, changed := b.core.CommitValidDraftForStep(b.sig.Peek(), a.showEditor.Peek())
	b.apply(next, changed)
	ui.Flush()

	// OnChange may redirect focus to the display by replacing the value.
	if !a.active() || !frame.Valid() || !ui.Untrack(frame.FocusWithin) || a.availSession != startSession {
		return
	}
	fault := b.core.Fault()
	a.feedback[stepIndex(mult)]()
	next, changed = b.core.StepAfterDraft(b.sig.Peek(), mult, a.showEditor.Peek())
	b.apply(next, changed)
	// A step clamped to the accepted value can still replace a bad draft.
	if !changed && (buf.String() != b.core.Draft || fault != b.core.Fault()) {
		b.publish()
	}
}

func (a *numberActions) bindEditor(
	ed *ui.TextInputElement,
	wrap ui.Element,
	hub *overlay.InputHub,
	buf *ui.TextBuffer,
	lastBufVer *uint64,
	frame ui.Element,
	restoreFocus func(bool),
) *overlay.PreeditTracker {
	b := a.binding
	c := ui.Current()
	tabBlurArmed := false
	keys := overlay.TrackPreeditOn(ed, hub, func(ev ui.InputEvent, _ bool) {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
			tabBlurArmed = true
			c.Post(func() { tabBlurArmed = false })
		}
	})

	endEdit := func(submit bool) {
		if !a.active() || !b.core.Editing() || !mount.FocusedEnabled(ed.Element, a.disabled) {
			return
		}
		a.pending = nil
		if submit {
			b.finish(buf.String(), true)
			// The host can replace a valid commit during OnChange.
			if host := b.sig.Peek(); b.alive && b.core.Fault() == inputcore.FaultNone && host != b.core.Draft {
				b.core.Draft = host
				b.core.ValidateDraft()
			}
		} else {
			next, changed := b.core.CancelEdit(b.sig.Peek())
			if !b.apply(next, changed) {
				b.publish()
			}
		}
		// Native Enter dispatch checks focus after this handler. Let the
		// mode binding transfer focus once OnSubmit has seen the new value.
		if submit && b.core.Fault() == inputcore.FaultNone {
			return
		}
		ui.Flush()
		restoreFocus(submit)
	}

	enterCommitted := false
	// Suppress IME candidate keys on the editor and commit Enter (including Shift+Enter)
	// before native OnSubmit runs, blocking OnSubmit on invalid drafts while
	// letting valid commits run caller OnSubmit with the committed signal value.
	ed.Element.OnKey(func(ev ui.KeyEvent) bool {
		if a.takeCandidateKey() {
			return true
		}
		if ed.Composing() || keys.Composing(ui.TextKey{Key: ev.Key, Mods: ev.Mods}) {
			switch ev.Key {
			case ui.KeyEnter, ui.KeyEscape, ui.KeyUp, ui.KeyDown:
				return true
			}
			return false
		}
		if ev.Key == ui.KeyEnter && ev.Mods&^ui.Shift == 0 {
			// Restoring an invalid host ends editing but leaves the editor focused.
			if !a.active() || !b.core.Editing() || !mount.FocusedEnabled(ed.Element, a.disabled) {
				return b.core.Fault() != inputcore.FaultNone
			}
			endEdit(true)
			enterCommitted = true
			c.Post(func() { enterCommitted = false })
			// Keep editor open and block native OnSubmit when draft is invalid.
			return b.core.Fault() != inputcore.FaultNone
		}
		return false
	})

	// Consume the submit key on wrap if no caller OnSubmit claimed it.
	wrap.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEnter || ev.Mods&^ui.Shift != 0 {
			return false
		}
		if enterCommitted {
			enterCommitted = false
			return true
		}
		if !ed.Valid() || !ui.Untrack(ed.Element.Focused) {
			return false
		}
		if ui.Untrack(ed.Composing) || keys.Composing(ui.TextKey{Key: ev.Key, Mods: ev.Mods}) {
			return true
		}
		endEdit(true)
		return true
	})

	// Track user edits (including native undo/redo) via buf.Edits without
	// claiming caller OnChange on the returned editor.
	type editSnap struct {
		ver  uint64
		comp bool
	}
	var next, prev editSnap
	readers.Watch(func() bool {
		next = editSnap{ver: buf.Edits(), comp: ed.Composing()}
		return next == prev
	}, func() {
		prev = next
		if next.comp || !a.active() || !ed.Valid() || !ui.Untrack(ed.Element.Focused) {
			return
		}
		if next.ver == *lastBufVer {
			return
		}
		*lastBufVer = next.ver
		draft := buf.String()
		if draft == b.core.Draft {
			return
		}
		b.core.Draft = draft
		if !b.core.Editing() {
			b.core.BeginEditFromInvalid(b.sig.Peek())
		}
		b.core.ValidateDraft()
		b.publish()
	})

	keys.OnShortcut(wrap, 0, ui.KeyEscape, func() { endEdit(false) })
	step := func(mult int64) func() {
		return func() { a.stepFromEditor(ed.Element, frame, buf, mult) }
	}
	keys.OnShortcut(wrap, 0, ui.KeyUp, step(1))
	keys.OnShortcut(wrap, 0, ui.KeyDown, step(-1))
	keys.OnShortcut(wrap, ui.Shift, ui.KeyUp, step(10))
	keys.OnShortcut(wrap, ui.Shift, ui.KeyDown, step(-10))

	ui.Watch(ed.Element.Focused, func(now, wasFocused bool) {
		if !b.alive {
			return
		}
		if now {
			a.pending = nil
			if !b.core.Editing() && a.active() {
				b.core.BeginEditFromInvalid(b.sig.Peek())
			}
		} else if wasFocused && b.core.Editing() && a.active() {
			a.pending = &numberBlur{
				availSession: a.availSession,
				editorGen:    b.core.EditorGeneration(),
				draft:        buf.String(),
			}
			if tabBlurArmed {
				tabBlurArmed = false
				a.commitBlur()
			} else {
				a.blurProbe.Repaint()
			}
		}
	})
	return keys
}
