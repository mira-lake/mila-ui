package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// numberFrameState binds inputcore.NumberState to one mounted NumberInput
// frame generation and caches raw-input callbacks once per mount while build-
// pass notice handlers re-validate live frame disabled state and mount guard.
type numberFrameState struct {
	core       inputcore.NumberState
	editorKeys *overlay.PreeditTracker
	activeKeys *overlay.PreeditTracker

	mount         *numberMount
	frameGen      uint64
	activeEditGen uint64
	value         *string
	onChange      func(string)
	clampOnBlur   bool
	scrub         bool
	showEditor    bool

	onTextKey      func(ui.TextKey) bool
	onDisplayInput func(ui.InputEvent) bool
}

func (s *numberFrameState) liveActive() bool {
	return s.mount != nil && s.value != nil && s.mount.guard.Active(s.frameGen, s.mount.lateDisabled)
}

func (s *numberFrameState) applyHost(next string, changed bool) {
	if !changed {
		return
	}
	*s.value = next
	if s.onChange != nil {
		s.onChange(next)
	}
}

func (s *numberFrameState) submitEdit() {
	if !s.liveActive() || s.core.EditorGeneration() != s.activeEditGen {
		return
	}
	next, changed := s.core.FinishEdit(*s.value, true, s.clampOnBlur)
	s.applyHost(next, changed)
}

func (s *numberFrameState) blurFinishEdit() {
	if !s.liveActive() || s.core.EditorGeneration() != s.activeEditGen {
		return
	}
	next, changed := s.core.FinishEdit(*s.value, false, s.clampOnBlur)
	s.applyHost(next, changed)
}

func (s *numberFrameState) cancelEdit() {
	if !s.liveActive() || s.core.EditorGeneration() != s.activeEditGen {
		return
	}
	next, changed := s.core.CancelEdit(*s.value)
	s.applyHost(next, changed)
}

func (s *numberFrameState) stepButton(direction int64) {
	if !s.liveActive() {
		return
	}
	next, changed := s.core.StepButton(*s.value, direction)
	s.applyHost(next, changed)
}

func (s *numberFrameState) stepFromEditor(frame ui.Element, mult int64) {
	if frame.IsDisabled() || !s.liveActive() {
		return
	}
	next, changed := s.core.CommitValidDraftForStep(*s.value, s.showEditor)
	s.applyHost(next, changed)
	if frame.IsDisabled() || !s.liveActive() {
		return
	}
	next, changed = s.core.StepAfterDraft(*s.value, mult, s.showEditor)
	s.applyHost(next, changed)
}

func (s *numberFrameState) drainDisplayEvents(frame ui.Element) {
	if frame.IsDisabled() || !s.liveActive() {
		s.core.ClearDisplayEvents()
		return
	}
	defer s.core.ReleaseDrainedDisplayEvents()
	for _, ev := range s.core.TakeDisplayEvents() {
		if frame.IsDisabled() || !s.liveActive() {
			return
		}
		next, changed := s.core.ApplyDisplayEvent(*s.value, ev, s.scrub)
		s.applyHost(next, changed)
	}
}

func (s *numberFrameState) initCallbacks() {
	if s.onTextKey != nil {
		return
	}
	s.onTextKey = func(k ui.TextKey) bool {
		return k.Key == ui.KeyEnter && s.activeKeys != nil && s.activeKeys.Composing(k)
	}
	// HandleInput runs before the host builds. Keep the ordered events on the
	// keyed frame until the host has supplied its current binding and options.
	s.onDisplayInput = func(ev ui.InputEvent) bool {
		dev, ok := toCoreDisplayEvent(ev)
		if !ok {
			return false
		}
		return s.core.AcceptDisplayEvent(dev)
	}
}

func toCoreDisplayEvent(ev ui.InputEvent) (inputcore.DisplayEvent, bool) {
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			return inputcore.DisplayEvent{}, false
		}
		return inputcore.DisplayEvent{Kind: inputcore.DisplayPointerDown, X: ev.X, Shift: ev.Mods&ui.Shift != 0}, true
	case ui.InputPointerMove:
		if ev.Button != 0 {
			return inputcore.DisplayEvent{}, false
		}
		return inputcore.DisplayEvent{Kind: inputcore.DisplayPointerMove, X: ev.X, Shift: ev.Mods&ui.Shift != 0}, true
	case ui.InputPointerUp:
		if ev.Button != 0 {
			return inputcore.DisplayEvent{}, false
		}
		return inputcore.DisplayEvent{Kind: inputcore.DisplayPointerUp, X: ev.X, Shift: ev.Mods&ui.Shift != 0, Canceled: ev.Canceled}, true
	case ui.InputKeyDown:
		if ev.Mods != 0 && !(ev.Mods == ui.Shift && (ev.Key == ui.KeyUp || ev.Key == ui.KeyDown)) {
			return inputcore.DisplayEvent{}, false
		}
		shift := ev.Mods == ui.Shift
		switch ev.Key {
		case ui.KeyUp:
			return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyUp, Shift: shift}, true
		case ui.KeyDown:
			return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyDown, Shift: shift}, true
		case ui.KeyPageUp:
			return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyPageUp, Shift: shift}, true
		case ui.KeyPageDown:
			return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyPageDown, Shift: shift}, true
		case ui.KeyHome:
			return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyHome, Shift: shift}, true
		case ui.KeyEnd:
			return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyEnd, Shift: shift}, true
		case ui.KeyEnter:
			return inputcore.DisplayEvent{Kind: inputcore.DisplayKeyEnter, Shift: shift}, true
		case ui.KeySpace:
			return inputcore.DisplayEvent{Kind: inputcore.DisplayKeySpace, Shift: shift}, true
		}
	}
	return inputcore.DisplayEvent{}, false
}
