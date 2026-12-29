package composer

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/recorder"
)

// Use a gentler midpoint so the compact floor and short-window cap leave
// more of the transition visible.
var composerExpansionEase = ui.CubicBezier(1.0/3, 0, 2.0/3, 1)

func handleTextKey(
	k ui.TextKey,
	repeated bool,
	now time.Time,
	state *State,
	o resolvedOptions,
	files *dropzone.State,
	selStart, selEnd int,
	submitText func(string, *SendMode) bool,
) bool {
	if k.Key == ui.KeyTab && k.Mods == ui.Shift {
		if o.disabled || o.readOnly || o.DisablePlanMode {
			return false
		}
		for _, action := range readToolbarActions(o.Toolbar) {
			if action.IsPlanMode && action.Disabled {
				return false
			}
		}
		state.PlanMode = !state.PlanMode
		if o.OnPlanModeChange != nil {
			o.OnPlanModeChange(state.PlanMode)
		}
		return true
	}

	if k.Key == ui.KeyEscape && k.Mods == 0 {
		state.dismissDraftPreview()
		voicePhase := readers.UntrackValue(func() recorder.Phase { return readVoicePhase(o.Voice) })
		if o.Voice.Enabled && (voicePhase == recorder.Recording || voicePhase == recorder.Processing) && o.Voice.OnCancel != nil && !o.disabled && !o.readOnly {
			o.Voice.OnCancel()
			return true
		}
		if state.HasActiveCheckout() && !o.disabled && !o.readOnly {
			state.tray.lastEscapeStopAt = time.Time{}
			if state.CancelCheckout() {
				commitCanonicalKeyText(k, state, o)
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
			}
			return true
		}
		if !o.disabled && !o.readOnly && liveCanonicalKeyText(k, state) == state.Text {
			effStart, effEnd := effectiveEditorSelection(state, selStart, selEnd)
			if armed := selectedTrackedRefIndex(state.ed.refs, effStart, effEnd); armed >= 0 {
				state.setPendingCaret(refEscapeCaret(state.Text, state.ed.refs[armed]))
				return true
			}
			if o.verbatimWrap {
				if armedSpan := selectedVerbatimSpanIndex(state.ed.pillProj.Spans, effStart, effEnd); armedSpan >= 0 {
					state.setPendingCaret(state.ed.pillProj.Spans[armedSpan].RuneEnd)
					return true
				}
			}
		}
		if state.Expanded && !o.DisableExpand && !o.disabled {
			state.Expanded = false
			if o.OnExpandedChange != nil {
				o.OnExpandedChange(false)
			}
			return true
		}
		if o.status == StatusStreaming && !o.disabled && !o.stopDisabled && o.OnStop != nil &&
			o.EscapeStop != EscapeStopOff && !state.attachmentsPreparing(o, files) &&
			state.draftEmpty(liveCanonicalKeyText(k, state), o.hasAttachments, files) {
			if repeated {
				return true
			}
			switch o.EscapeStop {
			case EscapeStopSingle:
				state.tray.lastEscapeStopAt = time.Time{}
				o.OnStop()
				return true
			case EscapeStopDouble:
				if state.EscapeStopArmed(now) {
					state.tray.lastEscapeStopAt = time.Time{}
					o.OnStop()
				} else {
					state.tray.lastEscapeStopAt = now
				}
				return true
			}
		}
		state.tray.lastEscapeStopAt = time.Time{}
		return false
	}

	return handleSubmitKey(k, repeated, state, o, submitText) || handleDraftBoxKey(k, now, state, o)
}

func handleSubmitKey(k ui.TextKey, repeated bool, state *State, o resolvedOptions, submitText func(string, *SendMode) bool) bool {
	override, opposite := oppositeSendModeShortcut(k, state, o.Options)
	var sendMode *SendMode
	if opposite && !state.HasActiveCheckout() {
		sendMode = &override
	}
	if sendMode != nil || isSubmitKey(k, o.SubmitShortcut) {
		if repeated {
			return true
		}
		current := liveCanonicalKeyText(k, state)
		state.clearDraftPreviewImmediate()
		if submitText(current, sendMode) {
			commitCanonicalKeyText(k, state, o)
		}
		return true
	}

	return false
}

func isSubmitKey(k ui.TextKey, shortcut SubmitShortcut) bool {
	if k.Key != ui.KeyEnter {
		return false
	}
	switch shortcut {
	case SubmitEnter:
		return k.Mods == 0
	default:
		hasMod := k.Mods&(ui.Ctrl|ui.Super) != 0
		noOther := k.Mods&(ui.Shift|ui.Alt) == 0
		return hasMod && noOther
	}
}

// submitComposerText reports whether the live native editor needs the resulting draft.
func (b *composerBinding) submitComposerText(o resolvedOptions, files *dropzone.State, text string, explicitMode *SendMode, pointer bool) bool {
	state := b.state
	checkout := state.HasActiveCheckout()
	blocked := func(o resolvedOptions) bool {
		return o.disabled || o.readOnly || !checkout && (o.submitDisabled || o.status == StatusSubmitting || o.OnSubmit == nil || state.attachmentsPreparing(o, files))
	}
	if blocked(o) {
		return false
	}
	syncing := text != state.ed.lastText || files != nil && !state.currentFileSelection(files)
	if !state.syncActionDraft(text, files) {
		return true
	}
	syncing = syncing || state.Text != text
	if syncing {
		// Removing a stale anchor may synchronously change host validation.
		if !b.current() {
			return false
		}
		o = b.peekOptions()
		if blocked(o) || checkout != state.HasActiveCheckout() || files != resolveAttachmentFiles(state, o.Attachments, o.attEnabled) {
			return true
		}
		text = state.Text
	}
	backing := files
	if checkout {
		backing = state.draftFiles()
	}
	for _, ref := range state.ed.refs {
		if ref.Trigger == composercore.TriggerAttachment && !state.hasBackingAnchorTarget(backing, ref.ID, anchorFromRef(ref).Category) {
			return syncing
		}
	}
	if checkout {
		if state.CommitCheckout() {
			if o.Orchestration.OnChange != nil {
				o.Orchestration.OnChange()
			}
			return true
		}
		return false
	}
	if state.hasHiddenFileAnchor(o.attEnabled) {
		return false
	}
	if state.draftEmpty(text, o.hasAttachments, files) && !(o.allowEmptySubmit && o.status != StatusStreaming) {
		return false
	}
	revision := state.ed.draftRevision
	var fileSummaries []dropzone.ItemSummary
	var readData func(string) ([]byte, bool)
	if o.attEnabled && files != nil {
		if files.Len() > 0 {
			fileSummaries = files.Summaries()
		}
		activeFiles := files
		readData = func(id string) ([]byte, bool) {
			return activeFiles.ItemData(id)
		}
	}
	sendMode := normalizeSendMode(state.SendMode)
	if explicitMode != nil {
		sendMode = normalizeSendMode(*explicitMode)
	}
	b.stopGuard.clear()
	if pointer {
		b.stopGuard.slot = state.tray.draftBox.editorEpoch
		b.stopGuard.until = b.ctx.Now().Add(pointerStopWindow)
	}
	b.sendRevision.Set(b.sendRevision.Peek() + 1)
	state.retirePreparation()
	state.retireReferencedDraft()
	state.orch.orchUserEnqueue = true
	o.OnSubmit(SubmitEvent{
		Text:             text,
		Mode:             sendMode,
		PlanMode:         state.PlanMode && !o.DisablePlanMode,
		References:       toPublicReferences(state.ed.refs),
		Attachments:      fileSummaries,
		PastedSnippets:   state.PastedSnippets(),
		DraftAttachments: state.IncludedDraftAttachments(),
		attachmentData:   readData,
	})
	state.orch.orchUserEnqueue = false
	// A submit callback can deliberately move focus out of the editor.
	if b.current() && b.editor != nil && !b.editor.Focused() {
		state.ed.pendingFocusEditor = false
	}
	if !b.current() {
		return false
	}
	if o.CollapseOnSubmit && state.Expanded && !o.DisableExpand {
		state.Expanded = false
		if o.OnExpandedChange != nil {
			o.OnExpandedChange(false)
		}
	}
	return state.Text != text || state.ed.draftRevision != revision
}
