package numberinput

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func (a *numberActions) bindDisplay(slot ui.Element, scrub bool) {
	b := a.binding
	apply := func(event inputcore.DisplayEvent) {
		editing, gen := b.core.Editing(), b.core.EditorGeneration()
		next, changed := b.core.ApplyDisplayEvent(b.sig.Peek(), event, scrub)
		if !b.apply(next, changed) && (editing != b.core.Editing() || gen != b.core.EditorGeneration()) {
			// Opening the editor or adopting a host override need not write a value.
			b.publish()
		}
	}

	slot.OnKey(func(ev ui.KeyEvent) bool {
		if a.takeCandidateKey() {
			return true
		}
		if !a.active() || !mount.FocusedEnabled(slot, a.disabled) {
			return false
		}
		event, ok := toCoreDisplayKeyEvent(ev)
		if !ok || !b.core.AcceptDisplayEvent(event) {
			return false
		}
		switch ev.Key {
		case ui.KeyUp, ui.KeyPageUp:
			a.feedback[1]()
		case ui.KeyDown, ui.KeyPageDown:
			a.feedback[0]()
		}
		apply(event)
		return true
	})

	var pressed, observedUp bool
	var pressSession uint64
	cancel := func() {
		if !pressed {
			return
		}
		pressed, observedUp = false, false
		if !b.alive || pressSession != a.availSession {
			return
		}
		apply(inputcore.DisplayEvent{Kind: inputcore.DisplayPointerUp, Canceled: true})
	}
	// Native capture can end without an enabled pointer-up reaching the slot.
	mount.ObserveInput(slot, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
			observedUp = true
		}
	})
	slot.OnPressOutside(cancel)
	slot.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 && ev.Kind != ui.PointerCancel {
			if ev.Kind == ui.PointerPress {
				cancel()
			}
			return
		}
		event := inputcore.DisplayEvent{Shift: ev.Mods&ui.Shift != 0}
		switch ev.Kind {
		case ui.PointerPress:
			if !a.active() || !mount.FocusedEnabled(slot, a.disabled) {
				return
			}
			pressed, observedUp = true, false
			pressSession = a.availSession
			event.Kind = inputcore.DisplayPointerDown
		case ui.PointerMove, ui.PointerRelease:
			if !pressed {
				return
			}
			if !a.active() || !mount.FocusedEnabled(slot, a.disabled) || pressSession != a.availSession {
				cancel()
				return
			}
			event.Kind = inputcore.DisplayPointerMove
			if ev.Kind == ui.PointerRelease {
				event.Kind = inputcore.DisplayPointerUp
				event.Canceled = !observedUp
				pressed, observedUp = false, false
			}
		case ui.PointerCancel:
			cancel()
			return
		default:
			return
		}
		event.X = projectLocalX(slot, ev)
		apply(event)
	})
}

func (a *numberActions) bindStepper(btn ui.Element, direction int64, primary *ui.Element) {
	b := a.binding
	btn.OnClick(func() {
		if !a.active() {
			return
		}
		a.feedback[stepIndex(direction)]()
		next, changed := b.core.StepButton(b.sig.Peek(), direction)
		if b.applyStep(btn, direction, next, changed) && a.active() {
			primary.Focus()
		}
	})
}
