package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// numberActions coordinates events between the persistent display and
// successive native editors. Each editor installs its own key handlers.
type numberActions struct {
	binding    *numberBinding
	probe      *paintutil.HostProbe
	active     func() bool
	showEditor *ui.Memo[bool]

	pending             *numberBlur
	swallowCandidateKey bool
}

type numberBlur struct {
	target    numberTarget
	editorGen uint64
	draft     string
	posted    bool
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
	if !b.core.Editing() || b.core.EditorGeneration() != pending.editorGen || b.target() != pending.target {
		return
	}
	b.finish(pending.target.sig, pending.draft, false)
}

func (a *numberActions) watchBlur(c *ui.Context) {
	// A programmatic blur can also be the result of a disabled ancestor.
	// Wait for paint to distinguish them, then write outside the draw.
	a.probe.BeforePaint = func() {
		pending := a.pending
		if pending == nil {
			return
		}
		if a.probe.IsDisabledSync() {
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
}

func (a *numberActions) stepFromEditor(ed, frame ui.Element, mult int64) {
	if !a.active() || !mount.FocusedEnabled(ed, a.probe) {
		return
	}
	b := a.binding
	target := b.target()
	b.core.Draft = b.draft.Peek()
	next, changed := b.core.CommitValidDraftForStep(target.sig.Peek(), a.showEditor.Peek())
	b.apply(target.sig, next, changed)
	ui.Flush()

	// OnChange may redirect focus to the display by replacing the value.
	// The step can continue within the frame, but cannot cross a rebind.
	if !a.active() || !frame.Valid() || !ui.Untrack(frame.FocusWithin) || b.target() != target {
		return
	}
	fault := b.core.Fault()
	next, changed = b.core.StepAfterDraft(target.sig.Peek(), mult, a.showEditor.Peek())
	b.apply(target.sig, next, changed)
	// A step clamped to the accepted value can still replace a bad draft.
	if !changed && (b.draft.Peek() != b.core.Draft || fault != b.core.Fault()) {
		b.publish()
	}
}

func (a *numberActions) bindEditor(ed *ui.TextInputElement, hub *overlay.InputHub, gen uint64, frame ui.Element, restoreFocus func(bool)) *overlay.PreeditTracker {
	b := a.binding
	c := ui.Current()
	tabBlurArmed := false
	keys := overlay.TrackPreeditOn(ed, hub, func(ev ui.InputEvent, _ bool) {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
			tabBlurArmed = true
			c.Post(func() { tabBlurArmed = false })
		}
	})

	ed.Element.OnKey(func(ev ui.KeyEvent) bool {
		if a.takeCandidateKey() {
			return true
		}
		if !ed.Composing() && !keys.Composing(ui.TextKey{Key: ev.Key, Mods: ev.Mods}) {
			return false
		}
		switch ev.Key {
		case ui.KeyEnter, ui.KeyEscape, ui.KeyUp, ui.KeyDown:
			return true
		}
		return false
	})
	ed.OnTextKey(func(k ui.TextKey) bool {
		return k.Key == ui.KeyEnter && keys.Composing(k)
	})

	endEdit := func(submit bool) {
		if !a.active() || b.core.EditorGeneration() != gen || !mount.FocusedEnabled(ed.Element, a.probe) {
			return
		}
		a.pending = nil
		sig := b.value()
		if submit {
			b.finish(sig, b.draft.Peek(), true)
		} else {
			next, changed := b.core.CancelEdit(sig.Peek())
			b.apply(sig, next, changed)
			b.publish()
		}
		ui.Flush()
		restoreFocus(submit)
	}
	ed.OnSubmit(func() { endEdit(true) })
	watchNumericDraft(ed, b.draft, &b.core, func(draft string) {
		if !a.active() || b.core.EditorGeneration() != gen || b.value() != b.owner {
			return
		}
		b.core.Draft = draft
		if !b.core.Editing() {
			b.core.BeginEditFromInvalid(b.owner.Peek())
		}
		b.core.ValidateDraft()
		b.publish()
	})

	keys.OnShortcut(ed.Element, 0, ui.KeyEscape, func() { endEdit(false) })
	step := func(mult int64) func() {
		return func() { a.stepFromEditor(ed.Element, frame, mult) }
	}
	keys.OnShortcut(ed.Element, 0, ui.KeyUp, step(1))
	keys.OnShortcut(ed.Element, 0, ui.KeyDown, step(-1))
	keys.OnShortcut(ed.Element, ui.Shift, ui.KeyUp, step(10))
	keys.OnShortcut(ed.Element, ui.Shift, ui.KeyDown, step(-10))

	ui.Watch(ed.Element.Focused, func(now, wasFocused bool) {
		if !b.alive {
			return
		}
		if now {
			a.pending = nil
			if !b.core.Editing() && a.active() {
				b.core.BeginEditFromInvalid(b.value().Peek())
			}
		} else if wasFocused && b.core.Editing() && b.core.EditorGeneration() == gen && a.active() {
			a.pending = &numberBlur{target: b.target(), editorGen: gen, draft: b.draft.Peek()}
			if tabBlurArmed {
				tabBlurArmed = false
				a.commitBlur()
			} else {
				a.probe.Repaint()
			}
		}
		b.core.SetWasEditorFocused(now)
	})
	return keys
}
