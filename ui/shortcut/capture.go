package shortcut

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func resolveKeyEventKey(ev ui.KeyEvent) ui.Key {
	return ResolveEventKey(ui.InputEvent{
		Kind:     ui.InputKeyDown,
		Key:      ev.Key,
		Physical: ev.Physical,
		Code:     ev.Code,
		Mods:     ev.Mods,
		Repeat:   ev.Repeat,
	})
}

func (st *recorderController) observeInput(ev ui.InputEvent) {
	if !st.alive || st.duplicateMount {
		return
	}
	// A release outside the active window may never reach the recorder.
	if st.handledKey != ui.KeyUnknown && (ev.Kind == ui.InputKeyUp || ev.Kind == ui.InputKeyDown && !ev.Repeat) && ResolveEventKey(ev) == st.handledKey {
		st.handledKey = ui.KeyUnknown
	}
	if !st.identityMatchesLive() {
		return
	}
	state := st.mountedState
	if state == nil || !state.recordingPeek() {
		return
	}
	if st.isUnavailable() || !st.winActive.Peek() {
		return
	}
	// Named keys reach OnKey synchronously unless a native drag consumes
	// Escape. By the next press its grant can no longer arrive. Retire it
	// before queueing another press, even within one batch of input.
	if (ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputCommand) && state.core.HasPendingEscape() {
		state.core.RetireUndeliveredEscape(func(ch shortcutcore.Chord) { st.acceptCapturedChord(ch) })
		if !state.recordingPeek() {
			return
		}
	}
	state.core.ObserveInput(toCoreInputEvent(ev), hostEnv())
	switch ev.Kind {
	case ui.InputKeyDown, ui.InputKeyUp, ui.InputCompose, ui.InputText:
		state.bumpMods()
	}
}

func (st *recorderController) acceptCapturedChord(ch shortcutcore.Chord) {
	state := st.mountedState
	if state == nil || !st.alive || st.duplicateMount {
		return
	}
	switch state.core.ClassifyCapture(ch, st.o.Clearable, st.o.AllowSingleKey) {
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
	// If the caller already changed BindingID or Scope before a frame flush
	// reconciled this trigger, retire the stale session cleanly and swallow
	// the key without mutating the binding.
	if !st.identityMatchesLive() {
		if state.recordingPeek() {
			state.Cancel()
			return true
		}
		return false
	}
	if st.isUnavailable() || !st.winActive.Peek() {
		return false
	}

	if !state.recordingPeek() && ev.Repeat && st.handledKey != ui.KeyUnknown && resolveKeyEventKey(ev) == st.handledKey {
		return true
	}
	if state.recordingPeek() {
		if ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 {
			// Ignore Tab with other keys before startup focus settles and
			// during lookup. Canceling then could send Enter to Clear.
			if !state.core.CanCompleteCapture() {
				return true
			}
			// Focus can wrap to this trigger when it is the only tab stop.
			state.Cancel()
			return false
		}
		accept := func(ch shortcutcore.Chord) { st.acceptCapturedChord(ch) }
		if ev.Key == ui.KeyUnknown {
			inEv := ui.InputEvent{
				Kind:     ui.InputKeyDown,
				Key:      ev.Key,
				Physical: ev.Physical,
				Code:     ev.Code,
				Mods:     ev.Mods,
				Repeat:   ev.Repeat,
			}
			rawKey := ResolveEventKey(inEv)
			if ev.Repeat && rawKey != ui.KeyUnknown && rawKey == st.handledKey {
				return true
			}
			if state.core.HandleRawKey(toCoreInputEvent(inEv)) {
				state.core.DeliverPresses(shortcutcore.Chord{}, false, func(ch shortcutcore.Chord) {
					if rawKey != ui.KeyUnknown && fromCoreKey(ch.Key) == rawKey {
						st.handledKey = rawKey
					}
					accept(ch)
				})
				return true
			}
			return false
		}
		named := toCoreChord(NewChord(ev.Mods, ev.Key))
		if named.Key != shortcutcore.KeyUnknown {
			state.core.DeliverPresses(named, ev.Repeat, func(ch shortcutcore.Chord) {
				if ch == named {
					st.handledKey = ev.Key
				}
				accept(ch)
			})
		}
		return true
	}

	// Never interfere with text inputs or swallow printable characters when idle.
	if st.c.FocusTakesText() {
		return false
	}
	if ev.Mods == 0 && !ev.Repeat && (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) {
		if st.o.Clearable && !boundChord(st.mountedValue).IsZero() && st.trigger.Valid() && ui.Untrack(st.trigger.Focused) {
			st.handledKey = ev.Key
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
