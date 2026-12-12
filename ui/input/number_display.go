package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func (a *numberActions) bindDisplay(slot ui.Element, readScrub func() bool) {
	b := a.binding
	apply := func(event inputcore.DisplayEvent) {
		sig := b.value()
		next, changed := b.core.ApplyDisplayEvent(sig.Peek(), event, ui.Untrack(readScrub))
		b.apply(sig, next, changed)
	}

	slot.OnKey(func(ev ui.KeyEvent) bool {
		if a.takeCandidateKey() {
			return true
		}
		if !a.active() || !mount.FocusedEnabled(slot, a.probe) {
			return false
		}
		event, ok := toCoreDisplayKeyEvent(ev)
		if !ok || !b.core.AcceptDisplayEvent(event) {
			return false
		}
		b.core.ClearDisplayEvents()
		b.core.SetDisplaySlotWidth(slot.LayoutBounds().W)
		apply(event)
		b.publish()
		return true
	})

	var pressed, observedUp bool
	var generation, edges uint64
	currentPress := func() bool {
		return generation == b.availGen.Peek() && edges == a.probe.DisabledEdges()
	}
	cancel := func() {
		if !pressed {
			return
		}
		pressed, observedUp = false, false
		if !b.alive || !currentPress() {
			return
		}
		apply(inputcore.DisplayEvent{Kind: inputcore.DisplayPointerUp, Canceled: true})
		b.publish()
	}
	// Native capture can end without an enabled pointer-up reaching the slot.
	slot.ObserveInput(func(ev ui.InputEvent) {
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
			if !a.active() || !mount.FocusedEnabled(slot, a.probe) {
				return
			}
			b.core.SetDisplaySlotWidth(slot.LayoutBounds().W)
			pressed, observedUp = true, false
			generation = b.availGen.Peek()
			edges = a.probe.DisabledEdges()
			event.Kind = inputcore.DisplayPointerDown
		case ui.PointerMove, ui.PointerRelease:
			if !pressed {
				return
			}
			if !a.active() || !mount.FocusedEnabled(slot, a.probe) || !currentPress() {
				// A hidden slot may still have capture after a rebind.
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
		if ev.Kind == ui.PointerRelease {
			// A click can open the editor without changing the value.
			b.publish()
		}
	})
}

func (a *numberActions) bindStepper(btn ui.Element, direction int64, atLimit, blocked *ui.Memo[bool]) *pressReleaseGuard {
	b := a.binding
	var stepGen uint64
	guard := attachPressReleaseGuard(btn, func() uint64 { return stepGen }, a.probe, func() bool {
		return blocked.Peek() || !a.active()
	})
	// A press cannot survive even a temporary interruption at a bound.
	type state struct {
		availability uint64
		atLimit      bool
	}
	readers.WatchSnapshot(func() state {
		return state{b.availGen.Get(), atLimit.Get()}
	}, func(_, _ state) {
		stepGen++
		guard.Invalidate()
	})
	btn.OnClick(func() {
		if !guard.AllowClick() || atLimit.Peek() {
			return
		}
		ui.Flush()
		if !a.active() {
			return
		}
		sig := b.value()
		next, changed := b.core.StepButton(sig.Peek(), direction)
		b.apply(sig, next, changed)
	})
	return guard
}
