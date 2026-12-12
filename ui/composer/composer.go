package composer

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/recorder"
)

// Use a gentler midpoint so the compact floor and short-window cap leave
// more of the transition visible.
var composerExpansionEase = ui.CubicBezier(1.0/3, 0, 2.0/3, 1)

func handleTextKey(
	k ui.TextKey,
	repeatedEscape bool,
	now time.Time,
	state *State,
	o Options,
	status Status,
	selStart, selEnd int,
	submitText func(string, *SendMode) bool,
) bool {
	if k.Key == ui.KeyTab && k.Mods == ui.Shift {
		if o.Disabled || o.ReadOnly {
			return false
		}
		state.PlanMode = !state.PlanMode
		if o.OnPlanModeChange != nil {
			o.OnPlanModeChange(state.PlanMode)
		}
		return true
	}

	if k.Key == ui.KeyEscape && k.Mods == 0 {
		state.dismissDraftPreview()
		if o.Voice.Enabled && (o.Voice.Phase == recorder.Recording || o.Voice.Phase == recorder.Processing) && o.Voice.OnCancel != nil && !o.Disabled && !o.ReadOnly {
			o.Voice.OnCancel()
			return true
		}
		if state.HasActiveCheckout() && !o.Disabled && !o.ReadOnly {
			if state.CancelCheckout() {
				commitCanonicalKeyText(k, state, o)
				if o.Orchestration.OnChange != nil {
					o.Orchestration.OnChange()
				}
				return true
			}
		}
		if !o.Disabled && !o.ReadOnly && liveCanonicalKeyText(k, state) == state.Text {
			effStart, effEnd := effectiveEditorSelection(state, selStart, selEnd)
			if armed := selectedTrackedRefIndex(state.ed.refs, effStart, effEnd); armed >= 0 {
				state.setPendingCaret(refEscapeCaret(state.Text, state.ed.refs[armed]))
				return true
			}
		}
		if state.Expanded && !o.DisableExpand && !o.Disabled {
			state.Expanded = false
			if o.OnExpandedChange != nil {
				o.OnExpandedChange(false)
			}
			return true
		}
		if status == StatusStreaming && !o.Disabled && o.OnStop != nil &&
			o.EscapeStop != EscapeStopOff && strings.TrimSpace(liveCanonicalKeyText(k, state)) == "" {
			if repeatedEscape {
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
		return false
	}

	return handleSubmitKey(k, state, o, submitText) || handleDraftBoxKey(k, now, state, o)
}

func handleSubmitKey(k ui.TextKey, state *State, o Options, submitText func(string, *SendMode) bool) bool {
	override, opposite := oppositeSendModeShortcut(k, state, o)
	var sendMode *SendMode
	if opposite && !state.HasActiveCheckout() {
		sendMode = &override
	}
	if sendMode != nil || isSubmitKey(k, o.SubmitShortcut) {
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
func submitComposerText(state *State, o Options, status Status, files *dropzone.State, text string, explicitMode *SendMode) bool {
	if o.Disabled || o.ReadOnly {
		return false
	}
	checkout := state.HasActiveCheckout()
	if !checkout && (status == StatusSubmitting || o.OnSubmit == nil || composerAttachmentsPreparing(o, files)) {
		return false
	}
	if !state.syncActionDraft(text, files) {
		return true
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
	if state.draftEmpty(text, o.HasAttachments, files) && !(o.AllowEmptySubmit && status != StatusStreaming) {
		return false
	}
	revision := state.ed.draftRevision
	var fileSummaries []dropzone.ItemSummary
	var readData func(string) ([]byte, bool)
	if o.Attachments.Enabled && files != nil {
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
	o.OnSubmit(SubmitEvent{
		Text:             text,
		Mode:             sendMode,
		PlanMode:         state.PlanMode,
		References:       toPublicReferences(state.ed.refs),
		Attachments:      fileSummaries,
		PastedSnippets:   state.PastedSnippets(),
		DraftAttachments: state.IncludedDraftAttachments(),
		attachmentData:   readData,
	})
	if o.CollapseOnSubmit && state.Expanded && !o.DisableExpand {
		state.Expanded = false
		if o.OnExpandedChange != nil {
			o.OnExpandedChange(false)
		}
	}
	return state.Text != text || state.ed.draftRevision != revision
}
