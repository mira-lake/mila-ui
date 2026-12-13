package floatingpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type textPanelHooks struct {
	source               *ui.Memo[*Source]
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
	var revision, generation, epoch uint64
	if blockBusy && busyReader != nil {
		// The editor may regain focus while Save is held.
		el.KeepFocus()
		ui.Watch(busyReader.Get, func(busy, _ bool) {
			if busy {
				revision++
			}
		})
	}
	guard := mount.GuardPress(el, nil, func() uint64 {
		gen, next, _ := currentSession()
		if gen != generation || next != epoch {
			generation, epoch = gen, next
			revision++
		}
		return revision
	}, func() bool {
		if isUnavailable() {
			return true
		}
		_, _, busy := currentSession()
		return blockBusy && busy
	})
	el.OnClick(func() {
		if guard.AllowClick() {
			action()
		}
	})
}

func (t *textPanelHooks) confirm(st *State, generation, epoch uint64, text func() string) {
	source := *t.source.Peek()
	st.syncSource(source)
	if !st.core.MatchesSession(generation, epoch) || ui.Untrack(t.readBusy) {
		return
	}
	value := text()
	confirmUnchanged := ui.Untrack(t.readConfirmUnchanged)
	var onConfirm func(Change) error
	readers.Untrack(func() { onConfirm = t.readOnConfirm() })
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
