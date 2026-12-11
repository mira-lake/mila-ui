package shortcut

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

func (s *RecorderState) observeInput(ev ui.InputEvent) {
	s.core.ObserveInput(toCoreInputEvent(ev), hostEnv())
}

func (s *RecorderState) handleRawKey(ev ui.InputEvent) bool {
	return s.core.HandleRawKey(toCoreInputEvent(ev))
}

func (s *RecorderState) captureKeys(c *ui.Context, trigger ui.Element, value *Chord, o RecorderOptions, wasRecording bool) {
	accept := func(ch shortcutcore.Chord) {
		switch s.core.ClassifyCapture(ch, o.Clearable, o.AllowSingleKey) {
		case shortcutcore.CaptureCanceledEscape:
			s.pendingUI = nil
		case shortcutcore.CaptureClear:
			commitRecorderChange(c, value, s, o, Chord{}, ChangeCleared, nil, false)
		case shortcutcore.CaptureModifierRequired:
			c.Announce(i18n.Text(c, "shortcutModifierRequired", nil))
		case shortcutcore.CaptureCandidate:
			s.recordCandidate(c, value, o, fromCoreChord(ch))
		}
	}
	s.core.DeliverPresses(shortcutcore.Chord{}, false, accept)
	checkEscape := s.core.BeginEscapeCheck()
	// Claim named chords on the focused trigger even during composition.
	// Tab and Shift+Tab remain native focus navigation.
	for _, ch := range recordableChords {
		if !s.core.Recording() {
			return
		}
		if trigger.Shortcut(ch.Modifiers, ch.Key) {
			checkEscape = false
			if wasRecording {
				s.core.DeliverPresses(toCoreChord(ch), c.ShortcutRepeated(), accept)
			}
		}
	}
	s.core.RetireUndeliveredEscape(checkEscape, accept)
	if !s.core.Recording() {
		return
	}
	if s.core.HasPendingEscape() {
		// A native drag can take Escape after observation. Give the shortcut
		// router its next frame before retiring an undelivered Escape.
		window := c.Services()
		trigger.Draw(func(*ui.Painter, ui.Rect) {
			if s.core.MarkPendingEscapeWaited() {
				window.Invalidate()
			}
		})
	}
	trigger.InputMethod(false).ObserveInput(s.observeInput).HandleInput(s.handleRawKey)
}
