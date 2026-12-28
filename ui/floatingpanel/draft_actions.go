package floatingpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type textPanelHooks struct {
	source        *ui.Memo[*Source]
	opts          TextPanelOptions
	activePreedit *overlay.PreeditTracker
}

// attachGuardedClick protects a floating-panel leaf button against sibling
// secondary-button capture, zero-frame ancestor/anchor disable,
// generation/epoch changes across press-to-release, and busy transitions while
// held, while keeping el's ObserveInput slot free for callers.
func attachGuardedClick(
	el ui.Element,
	isUnavailable func() bool,
	currentSession func() (gen, epoch uint64, busy bool),
	blockBusy bool,
	busyReader ui.Reader[bool],
	action func(),
) {
	if !el.Valid() || action == nil {
		return
	}
	var busyGen uint64
	if blockBusy && busyReader != nil {
		// The editor may regain focus while Save is held.
		el.KeepFocus()
		ui.Watch(busyReader.Get, func(busy, _ bool) {
			if busy {
				busyGen++
			}
		})
	}
	blocked := mount.GuardTargetRelease(el, func() func() bool {
		gen0, epoch0, busy0 := currentSession()
		busyGen0 := busyGen
		if isUnavailable() || (blockBusy && busy0) {
			return readers.False
		}
		return func() bool {
			if isUnavailable() {
				return false
			}
			gen, epoch, busy := currentSession()
			if blockBusy && (busy || busyGen != busyGen0) {
				return false
			}
			return gen == gen0 && epoch == epoch0
		}
	})
	el.OnClick(func() {
		if blocked() || isUnavailable() {
			return
		}
		if _, _, busy := currentSession(); blockBusy && busy {
			return
		}
		action()
	})
}

type backdropPressSnap struct {
	valid bool
	gen   uint64
	epoch uint64
}

// attachGuardedBackdropClick guards a container backdrop without mounting a
// foreground passive leaf over interactive dialog children. press is populated
// by the overlay's ObserveInput on primary InputPointerDown before focus shifts.
func attachGuardedBackdropClick(
	el ui.Element,
	isUnavailable func() bool,
	currentSession func() (gen, epoch uint64, busy bool),
	press *backdropPressSnap,
	action func(),
) {
	if !el.Valid() || action == nil || press == nil {
		return
	}
	mount.BindGuardedClick(el, func() bool {
		valid := press.valid
		gen0, epoch0 := press.gen, press.epoch
		press.valid = false
		if isUnavailable() {
			return false
		}
		gen, epoch, _ := currentSession()
		return !valid || (gen == gen0 && epoch == epoch0)
	}, action)
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				press.valid = false
			} else if !press.valid {
				press.gen, press.epoch, _ = currentSession()
				press.valid = true
			}
		case ui.PointerCancel:
			press.valid = false
		}
	})
}

func (t *textPanelHooks) confirm(st *State, generation, epoch uint64, text func() string) {
	current := t.source.Peek()
	if current == nil {
		return
	}
	source := *current
	st.syncSource(source)
	if !st.core.MatchesSession(generation, epoch) || readers.PeekBool(t.opts.Busy) {
		return
	}
	value := text()
	onConfirm := t.opts.OnConfirm
	wasOpen := st.core.IsOpen()
	change, invoke := st.core.PrepareConfirm(toCoreSource(source), value, onConfirm != nil, t.opts.ConfirmUnchanged)
	if !invoke {
		if wasOpen && !st.core.IsOpen() {
			st.closeSeq++
		}
		st.syncSignals()
		return
	}
	st.syncSignals()
	err := onConfirm(Change{ID: change.ID, Revision: change.Revision, Value: change.Value})
	wasOpenAfter := st.core.IsOpen()
	closed := st.core.FinishConfirm(generation, epoch, err)
	if closed && wasOpenAfter && !st.core.IsOpen() {
		st.closeSeq++
	}
	if err != nil && st.core.MatchesSession(generation, epoch) && st.core.HasFocusInput() {
		st.focusReqSeq++
	}
	st.syncSignals()
}

func evaluateEditorKey(
	k ui.TextKey,
	multiline bool,
	busy bool,
	sessionCurrent bool,
	composing bool,
) floatingpanelcore.TextKeyDecision {
	kind := floatingpanelcore.TextKeyOther
	switch k.Key {
	case ui.KeyEnter:
		kind = floatingpanelcore.TextKeyEnter
	case ui.KeyEscape:
		kind = floatingpanelcore.TextKeyEscape
	}
	if kind == floatingpanelcore.TextKeyOther {
		return floatingpanelcore.TextKeyDecision{}
	}
	return floatingpanelcore.EvaluateTextKey(floatingpanelcore.TextKeyInput{
		Kind:           kind,
		HasSubmitMod:   k.Mods == ui.Ctrl || k.Mods == ui.Super,
		HasAnyMod:      k.Mods != 0,
		Multiline:      multiline,
		Busy:           busy,
		SessionCurrent: sessionCurrent,
		Composing:      composing,
	})
}
