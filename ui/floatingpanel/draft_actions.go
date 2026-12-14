package floatingpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type textPanelHooks struct {
	source *ui.Memo[*Source]
	opts   TextPanelOptions
}

// attachGuardedClick protects a floating-panel button or backdrop against
// sibling secondary-button capture, zero-frame ancestor/anchor disable,
// generation/epoch changes across press-to-release, and busy transitions while
// held.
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
	var (
		primaryDown   bool
		stolenRelease bool
		pressArmed    bool
		busyRevoked   bool
		pressGen      uint64
		pressEpoch    uint64
	)
	if blockBusy && busyReader != nil {
		// The editor may regain focus while Save is held.
		el.KeepFocus()
		ui.Watch(busyReader.Get, func(busy, _ bool) {
			if busy && pressArmed {
				busyRevoked = true
			}
		})
	}
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				primaryDown = true
				stolenRelease = false
				pressArmed = true
				busyRevoked = false
				pressGen, pressEpoch, _ = currentSession()
			}
		case ui.PointerCancel:
			primaryDown = false
			stolenRelease = false
			pressArmed = false
			busyRevoked = false
		case ui.PointerRelease:
			if ev.Button == 0 {
				stolenRelease = !primaryDown
				primaryDown = false
			}
		}
	})
	el.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter) {
			stolenRelease = false
			pressArmed = true
			busyRevoked = false
			pressGen, pressEpoch, _ = currentSession()
		}
	})
	mount.BindGuardedClick(el, func() bool {
		stolen := stolenRelease
		armed := pressArmed
		revoked := busyRevoked
		gen0, epoch0 := pressGen, pressEpoch
		stolenRelease = false
		pressArmed = false
		busyRevoked = false
		if stolen || isUnavailable() {
			return false
		}
		gen, epoch, busy := currentSession()
		if blockBusy && (busy || revoked) {
			return false
		}
		if armed && (gen != gen0 || epoch != epoch0) {
			return false
		}
		return true
	}, action)
}

func (t *textPanelHooks) confirm(st *State, generation, epoch uint64, text func() string) {
	source := *t.source.Peek()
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
	if err != nil && st.core.HasFocusInput() {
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
