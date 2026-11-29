package shortcut

import (
	"runtime"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

// MyGo delivers at most one named shortcut per element per frame. Preserve
// its preedit state at key-down, and the position of any intervening raw keys.
type recorderPress struct {
	chord       Chord
	composing   bool
	raw         bool
	waitedFrame bool
}

// heldModifierCodes tracks physical left/right modifier keys observed while
// recording so live modifier keycaps stay accurate even when a platform or
// browser delivers a modifier keydown before setting its own modifier bit.
type heldModifierCodes uint8

const (
	heldCtrlLeft heldModifierCodes = 1 << iota
	heldCtrlRight
	heldAltLeft
	heldAltRight
	heldShiftLeft
	heldShiftRight
	heldSuperLeft
	heldSuperRight
)

func modifierCodeBit(code ui.KeyCode) heldModifierCodes {
	switch code {
	case ui.CodeControlLeft:
		return heldCtrlLeft
	case ui.CodeControlRight:
		return heldCtrlRight
	case ui.CodeAltLeft:
		return heldAltLeft
	case ui.CodeAltRight:
		return heldAltRight
	case ui.CodeShiftLeft:
		return heldShiftLeft
	case ui.CodeShiftRight:
		return heldShiftRight
	case ui.CodeSuperLeft:
		return heldSuperLeft
	case ui.CodeSuperRight:
		return heldSuperRight
	default:
		return 0
	}
}

func (m heldModifierCodes) runtimeModifiers() ui.Modifiers {
	if m == 0 {
		return 0
	}
	var logical ui.Modifiers
	if m&(heldCtrlLeft|heldCtrlRight) != 0 {
		logical |= ui.Ctrl
	}
	if m&(heldAltLeft|heldAltRight) != 0 {
		logical |= ui.Alt
	}
	if m&(heldShiftLeft|heldShiftRight) != 0 {
		logical |= ui.Shift
	}
	if m&(heldSuperLeft|heldSuperRight) != 0 {
		logical |= ui.Super
	}
	return runtimeModifiers(logical)
}

func (m heldModifierCodes) clearGroups(logical ui.Modifiers) heldModifierCodes {
	if logical&ui.Ctrl != 0 {
		m &^= heldCtrlLeft | heldCtrlRight
	}
	if logical&ui.Alt != 0 {
		m &^= heldAltLeft | heldAltRight
	}
	if logical&ui.Shift != 0 {
		m &^= heldShiftLeft | heldShiftRight
	}
	if logical&ui.Super != 0 {
		m &^= heldSuperLeft | heldSuperRight
	}
	return m
}

func (m heldModifierCodes) reconcile(runtimeMods ui.Modifiers, keep heldModifierCodes) heldModifierCodes {
	missing := knownModifiers &^ logicalModifiers(runtimeMods)
	if keep&(heldCtrlLeft|heldCtrlRight) != 0 {
		missing &^= ui.Ctrl
	}
	if keep&(heldAltLeft|heldAltRight) != 0 {
		missing &^= ui.Alt
	}
	if keep&(heldShiftLeft|heldShiftRight) != 0 {
		missing &^= ui.Shift
	}
	if keep&(heldSuperLeft|heldSuperRight) != 0 {
		missing &^= ui.Super
	}
	return m.clearGroups(missing)
}

func (s *RecorderState) observeInput(ev ui.InputEvent) {
	if !s.recording || s.justStarted {
		return
	}
	switch ev.Kind {
	case ui.InputCompose:
		s.composing = ev.Text != ""
		s.heldModCodes = 0
	case ui.InputText:
		s.composing = false
		s.heldModCodes = 0
	case ui.InputCommand:
		// On macOS the Edit menu can deliver the command in place of a key-down.
		// Only the shortcut the SDK subsequently delivers may complete it.
		if runtime.GOOS == "darwin" {
			if ch, ok := editShortcuts[ev.Text]; ok {
				s.presses = append(s.presses, recorderPress{chord: ch, composing: s.composing})
			}
		}
	case ui.InputKeyDown:
		if bit := modifierCodeBit(ev.Code); bit != 0 {
			if ev.Mods&knownModifiers != 0 {
				s.heldModCodes = s.heldModCodes.reconcile(ev.Mods, bit)
			}
			s.heldModCodes |= bit
			return
		}
		if ResolveEventKey(ev) != ui.KeyUnknown {
			if ev.Mods&knownModifiers == 0 {
				s.heldModCodes = 0
			} else {
				s.heldModCodes = s.heldModCodes.reconcile(ev.Mods, 0)
			}
		}
		// Even an ignored repeat must claim its native delivery before a later raw key can end capture.
		if ch := NewChord(ev.Mods, ev.Key); ch.Key != ui.KeyUnknown && ch.Modifiers == ev.Mods {
			s.presses = append(s.presses, recorderPress{chord: ch, composing: s.composing})
		}
	case ui.InputKeyUp:
		if bit := modifierCodeBit(ev.Code); bit != 0 {
			s.heldModCodes &^= bit
			if ev.Mods&knownModifiers != 0 {
				s.heldModCodes = s.heldModCodes.reconcile(ev.Mods, 0)
			}
		}
	}
}

var editShortcuts = map[string]Chord{
	"copy":      {Modifiers: ui.Cmd, Key: ui.KeyC},
	"cut":       {Modifiers: ui.Cmd, Key: ui.KeyX},
	"paste":     {Modifiers: ui.Cmd, Key: ui.KeyV},
	"selectAll": {Modifiers: ui.Cmd, Key: ui.KeyA},
	"undo":      {Modifiers: ui.Cmd, Key: ui.KeyZ},
	"redo":      {Modifiers: ui.Cmd | ui.Shift, Key: ui.KeyZ},
}

func (s *RecorderState) handleRawKey(ev ui.InputEvent) bool {
	if !s.recording || s.justStarted || ev.Key != ui.KeyUnknown {
		return false
	}
	ch, ok := EventChord(ev)
	if !ok || !captureAllowed(ch, s.composing) {
		return false
	}
	s.presses = append(s.presses, recorderPress{chord: ch, raw: true})
	return true
}

func captureAllowed(ch Chord, composing bool) bool {
	return !composing || ch == (Chord{Key: ui.KeyEscape})
}

func (s *RecorderState) captureKeys(c *ui.Context, trigger ui.Element, value *Chord, o RecorderOptions, wasRecording bool) {
	accept := func(ch Chord) {
		switch {
		case ch == (Chord{Key: ui.KeyEscape}):
			s.cancelWithEscape(false)
		case ch.Modifiers == 0 && (ch.Key == ui.KeyBackspace || ch.Key == ui.KeyDelete) && o.Clearable:
			commitRecorderChange(c, value, s, o, Chord{}, ChangeCleared, nil, false)
		case !o.AllowSingleKey && !ch.HasModifier() && !IsFunctionKey(ch.Key):
			s.notice = NoticeModifierRequired
			c.Announce(i18n.Text(c, "shortcutModifierRequired", nil))
		default:
			s.recordCandidate(c, value, o, ch)
		}
	}
	s.deliverPresses(Chord{}, false, accept)
	checkEscape := len(s.presses) > 0 && s.presses[0].waitedFrame
	if checkEscape {
		s.presses[0].waitedFrame = false
	}
	// Claim named chords on the focused trigger even during composition.
	// Tab and Shift+Tab remain native focus navigation.
	for _, ch := range recordableChords {
		if !s.recording {
			return
		}
		if trigger.Shortcut(ch.Modifiers, ch.Key) {
			checkEscape = false
			if wasRecording {
				s.deliverPresses(ch, c.ShortcutRepeated(), accept)
			}
		}
	}
	if checkEscape && len(s.presses) > 0 && s.presses[0].chord == (Chord{Key: ui.KeyEscape}) {
		s.presses = s.presses[1:]
		s.deliverPresses(Chord{}, false, accept)
	}
	if !s.recording {
		return
	}
	if len(s.presses) > 0 && s.presses[0].chord == (Chord{Key: ui.KeyEscape}) {
		// A native drag can take Escape after observation. Give the shortcut
		// router its next frame before retiring an undelivered Escape.
		window := c.Services()
		trigger.Draw(func(*ui.Painter, ui.Rect) {
			if len(s.presses) > 0 && s.presses[0].chord == (Chord{Key: ui.KeyEscape}) && !s.presses[0].waitedFrame {
				s.presses[0].waitedFrame = true
				window.Invalidate()
			}
		})
	}
	trigger.InputMethod(false).ObserveInput(s.observeInput).HandleInput(s.handleRawKey)
}

// Raw keys have already been claimed by HandleInput. A granted named key
// also releases preceding raw keys, in arrival order. An earlier named
// press skipped by the shortcut router was taken elsewhere.
func (s *RecorderState) deliverPresses(named Chord, repeat bool, accept func(Chord)) {
	match := -1
	if named.Key != ui.KeyUnknown {
		for i, press := range s.presses {
			if !press.raw && press.chord == named {
				match = i
				break
			}
		}
	}
	for i := 0; len(s.presses) > 0; i++ {
		press := s.presses[0]
		if !press.raw && i > match {
			break
		}
		s.presses = s.presses[1:]
		if (press.raw || i == match && !repeat) && captureAllowed(press.chord, press.composing) {
			accept(press.chord)
		}
	}
	if len(s.presses) == 0 {
		s.presses = nil
	}
}
