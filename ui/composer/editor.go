package composer

import (
	"fmt"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderComposerEditor(c *ui.Context, editorWrap ui.Element, state *State, o Options, files *dropzone.State, tok theme.Tokens, palette composerPalette, status Status, fillHeight, shrinking bool, submitText func(string, *SendMode) bool) (int, completionSession) {
	svc := c.Services()
	minLines := o.MinLines
	if minLines <= 0 {
		minLines = composerDefaultMinLines
	}
	maxLines := o.MaxLines
	if maxLines <= 0 {
		maxLines = composerDefaultMaxLines
	}
	maxLines = max(minLines, maxLines)

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "composerLabel", nil)
	}
	placeholder := o.Placeholder
	if placeholder == "" {
		placeholder = i18n.Text(c, "composerPlaceholder", nil)
	}
	syncInlineAttachmentAnchors(c, state, files, o, state.lastSelStart, state.lastSelEnd)
	c.Key(fmt.Sprintf("editor-slot-%d-%d", state.draftBox.active, state.draftBox.editorEpoch))
	editor := textarea.TextArea(c, &state.Text, textarea.Options{
		Label:       label,
		Placeholder: placeholder,
		MinLines:    minLines,
		MaxLines:    maxLines,
		Disabled:    o.Disabled,
		ReadOnly:    o.ReadOnly || o.Disabled,
		Borderless:  true,
		FillHeight:  fillHeight,
	}).Bind(&state.editorHandle).TrackLines(&state.editorLines).
		TextColor(tok.Text.Primary).PlaceholderColor(tok.Text.Muted).SelectionColor(tok.Selection.TextSurface)
	var trailClearance float32
	if !o.DisableExpand {
		trailClearance = composerExpandBadgeSize + draftIndicatorGap
	}
	if indW := draftSlotIndicatorReserveWidth(c, state, o); indW > 0 {
		trailClearance += indW + draftIndicatorGap
	}
	if trailClearance > 0 {
		editor.PaddingEnd(trailClearance)
	}

	if state.pendingFocusEditor {
		state.pendingFocusEditor = false
		if !o.Disabled {
			state.editorHandle.Focus(c)
		}
	}

	selStart, selEnd := editor.TextSelection()
	if state.Text != state.lastText {
		caret := -1
		if selStart == selEnd {
			caret = selEnd
		}
		reconcileTextAndPruneDroppedAnchors(state, files, o, caret)
		state.clearDraftPreviewImmediate()
	}
	if state.hasPendingSel {
		total := utf8.RuneCountInString(state.Text)
		start := min(max(0, state.pendingSelStart), total)
		end := min(max(0, state.pendingSelEnd), total)
		editor.SetTextSelection(start, end)
		selStart, selEnd = min(start, end), max(start, end)
		state.hasPendingSel = false
	} else if shrinking && editor.Focused() {
		// Ask MyGo to reveal the caret in the shrinking viewport.
		// Preserve the selection direction as well as its endpoints.
		editor.SetTextSelection(editor.TextAnchorCaret())
	}
	state.lastSelStart, state.lastSelEnd = selStart, selEnd

	if ranges := buildHighlightRanges(state.Text, state.refs, o.Completion.Items, state.selectedCommand, palette); len(ranges) > 0 {
		editor.TextRanges(ranges...)
	}

	// Observe on the wrapper so OnEditor keeps the field's input hook.
	now := c.Now()
	preedit := overlay.TrackPreeditOn(editor, editorWrap, func(ev ui.InputEvent, _ bool) {
		if ev.Kind == ui.InputKeyDown {
			// The field may have been idle since the last build.
			now = ev.Time
		}
	})
	marked := editor.Composing()
	editorFocused := editor.Focused() && c.WindowActive()
	chooserFocused := state.chooserKind != "" && c.WindowActive() && (editorFocused || state.chooserFilterInput.Focused(c) || !state.chooserAutoFocused)
	armedRefIdx := -1
	if editorFocused && !marked && !o.Disabled && !o.ReadOnly {
		armedRefIdx = selectedTrackedRefIndex(state.refs, selStart, selEnd)
	}
	session := resolveCompletionSession(state, o, selStart, selEnd, marked, editorFocused || chooserFocused)

	editor.OnChange(func() {
		reconcileTextAndPruneDroppedAnchors(state, files, o, -1)
		state.clearDraftPreviewImmediate()
	})
	onUnmarkedTextKey(editor, preedit, func(k ui.TextKey) bool {
		if handleAttachmentPasteKey(k, svc, state, files, o, selStart, selEnd) {
			return true
		}
		if handleCompletionKey(k, state, o, session) {
			return true
		}
		if handleAtomicRefDeleteKey(k, state, files, o, selStart, selEnd) {
			return true
		}
		return handleTextKey(k, now, state, o, status, selStart, selEnd, submitText)
	})
	if o.Attachments.Enabled {
		editor.OnPaste(func(pasted string) bool {
			return handleEditorPaste(pasted, svc, state, files, o, selStart, selEnd)
		})
	}
	if o.OnEditor != nil {
		o.OnEditor(editor)
	}
	return armedRefIdx, session
}
