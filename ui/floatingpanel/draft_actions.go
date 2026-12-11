package floatingpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
)

type textPanelHooks struct {
	readSource           func() Source
	readLabel            func() string
	readPlaceholder      func() string
	readMultiline        func() bool
	readMinLines         func() int
	readMaxLines         func() int
	readSubmitLabel      func() string
	readCancelLabel      func() string
	readConfirmUnchanged func() bool
	readBusy             func() bool
	readBusyText         func() string
	actions              func()
	readOnConfirm        func() func(Change) error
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
		secondaryStolen bool
		pressed         bool
		pressGen        uint64
		pressEpoch      uint64
		sawBusy         bool
	)
	if blockBusy && busyReader != nil {
		ui.Watch(busyReader.Get, func(b, _ bool) {
			if pressed && b {
				sawBusy = true
			}
		})
	}
	el.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				secondaryStolen = false
				pressed = true
				gen, epoch, busy := currentSession()
				pressGen = gen
				pressEpoch = epoch
				sawBusy = blockBusy && busy
			} else {
				secondaryStolen = true
				pressed = false
			}
		case ui.InputPointerUp:
			if ev.Canceled {
				secondaryStolen = false
				pressed = false
				sawBusy = false
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
				secondaryStolen = false
				pressed = true
				gen, epoch, busy := currentSession()
				pressGen = gen
				pressEpoch = epoch
				sawBusy = blockBusy && busy
			}
		}
	})
	el.OnClick(func() {
		stolen := secondaryStolen
		wasPressed := pressed
		pGen, pEpoch := pressGen, pressEpoch
		busyHit := sawBusy
		secondaryStolen = false
		pressed = false
		sawBusy = false
		if stolen || busyHit {
			return
		}
		if isUnavailable != nil && isUnavailable() {
			return
		}
		gen, epoch, busy := currentSession()
		if blockBusy && busy {
			return
		}
		if wasPressed && (gen != pGen || epoch != pEpoch) {
			return
		}
		action()
	})
}

func confirmDraft(
	st *State,
	generation uint64,
	epoch uint64,
	source Source,
	value string,
	confirmUnchanged bool,
	onConfirm func(Change) error,
) {
	if st == nil || !st.core.MatchesSession(generation, epoch) {
		return
	}
	wasOpen := st.core.IsOpen()
	change, invoke := st.core.PrepareConfirm(toCoreSource(source), value, onConfirm != nil, confirmUnchanged)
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
