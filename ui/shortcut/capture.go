package shortcut

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func (st *recorderController) observeInput(ev ui.InputEvent) {
	if !st.alive || st.duplicateMount {
		return
	}
	if !st.bindingMatchesLive() {
		return
	}
	state := st.mountedState
	if state == nil || !state.recordingPeek() {
		return
	}
	if st.isUnavailable() || !st.winActive.Peek() {
		return
	}
	state.core.ObserveInput(toCoreInputEvent(ev), hostEnv())
	switch ev.Kind {
	case ui.InputKeyDown, ui.InputKeyUp, ui.InputCompose, ui.InputText:
		state.bumpMods()
	}
	if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape && ev.Mods == 0 {
		// If a native drag consumes Escape before OnKey runs, retire the
		// undelivered Escape immediately after this event finishes without
		// requesting an extra frame.
		st.c.Post(func() {
			if !st.alive || state != st.mountedState {
				return
			}
			if state.core.HasPendingEscape() {
				state.core.MarkPendingEscapeWaited()
				state.core.RetireUndeliveredEscape(state.core.BeginEscapeCheck(), nil)
			}
		})
	}
}

func (st *recorderController) acceptCapturedChord(ch shortcutcore.Chord) {
	state := st.mountedState
	if state == nil || !st.alive || st.duplicateMount {
		return
	}
	clearable := ui.Untrack(st.readClearable)
	allowSingle := ui.Untrack(st.readAllowSingle)
	switch state.core.ClassifyCapture(ch, clearable, allowSingle) {
	case shortcutcore.CaptureCanceledEscape:
		state.pendingUI = nil
		state.bump()
	case shortcutcore.CaptureClear:
		st.commit(Chord{}, ChangeCleared, nil, false)
	case shortcutcore.CaptureModifierRequired:
		state.bump()
		st.c.Announce(i18n.TextFor(i18n.ResolveLocaleIn(st.c), "shortcutModifierRequired", nil))
	case shortcutcore.CaptureCandidate:
		st.recordCandidate(fromCoreChord(ch))
	}
}

func (st *recorderController) handleTriggerKey(ev ui.KeyEvent) bool {
	if !st.alive || st.duplicateMount {
		return false
	}
	state := st.mountedState
	if state == nil {
		return false
	}
	// If the caller already switched the bound signal/state/id/scope before a
	// frame flush remounted this trigger, retire the stale session cleanly and
	// swallow the key without mutating either the old or new binding.
	if !st.bindingMatchesLive() {
		if state.recordingPeek() {
			state.Cancel()
			return true
		}
		return false
	}
	if st.isUnavailable() || !st.winActive.Peek() {
		return false
	}

	if state.recordingPeek() {
		if ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
			return false
		}
		if ev.Key == ui.KeyUnknown {
			inEv := ui.InputEvent{
				Kind:     ui.InputKeyDown,
				Key:      ev.Key,
				Physical: ev.Physical,
				Code:     ev.Code,
				Mods:     ev.Mods,
				Repeat:   ev.Repeat,
			}
			if state.core.HandleRawKey(toCoreInputEvent(inEv)) {
				state.core.DeliverPresses(shortcutcore.Chord{}, false, st.acceptCapturedChord)
				return true
			}
			return false
		}
		named := toCoreChord(NewChord(ev.Mods, ev.Key))
		if named.Key != shortcutcore.KeyUnknown {
			state.core.DeliverPresses(named, ev.Repeat, st.acceptCapturedChord)
		}
		return true
	}

	// Never interfere with text inputs or swallow printable characters when idle.
	if st.c.FocusTakesText() {
		return false
	}
	if ev.Mods == 0 && !ev.Repeat && (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) {
		if ui.Untrack(st.readClearable) && !boundChord(st.mountedValue).IsZero() && st.trigger.Valid() && ui.Untrack(st.trigger.Focused) {
			st.commit(Chord{}, ChangeCleared, nil, false)
			return true
		}
	}
	return false
}

func (st *recorderController) handleOuterKey(ev ui.KeyEvent) bool {
	if !st.alive || st.duplicateMount {
		return false
	}
	state := st.mountedState
	if state == nil || ev.Key != ui.KeyEscape || ev.Mods != 0 {
		return false
	}
	if state.hasConflictPeek() {
		if !ev.Repeat {
			state.cancelWithEscape(true)
			st.applyPendingFocus()
		}
		return true
	}
	if state.core.EscapeHeld() && state.core.UpdateEscapeHeld(ev.Repeat || ui.Untrack(func() bool { return st.c.KeyDown(ui.KeyEscape) })) {
		return true
	}
	return false
}
