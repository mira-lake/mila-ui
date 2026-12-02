package composer

import (
	"fmt"
	"hash/fnv"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const maxRefArchiveEntries = 32

type refArchiveEntry struct {
	text    string
	display string
	refs    []composercore.TrackedRef
}

type pillProjCacheKey struct {
	text            string
	refsDigest      uint64
	leadingCmdKnown bool
}

func (s *State) invalidateDisplaySync() {
	if s == nil {
		return
	}
	s.editorText = s.Text
	s.lastEditorText = s.Text
	s.pillProj = composercore.PillProjection{}
	s.pillProjKey = pillProjCacheKey{}
	s.pillProjValid = false
	s.pendingCut = false
	s.lastDispCaret = -1
}

func (s *State) archiveRefsSnapshot(text, display string, refs []composercore.TrackedRef) {
	if s == nil || text == "" || len(refs) == 0 {
		return
	}
	if display == "" {
		display = text
	}
	if n := len(s.refArchive); n > 0 && s.refArchive[n-1].text == text && s.refArchive[n-1].display == display && len(s.refArchive[n-1].refs) == len(refs) {
		return
	}
	entry := refArchiveEntry{
		text:    text,
		display: display,
		refs:    composercore.CloneTrackedRefs(refs),
	}
	if len(s.refArchive) >= maxRefArchiveEntries {
		copy(s.refArchive, s.refArchive[1:])
		s.refArchive[len(s.refArchive)-1] = entry
		return
	}
	s.refArchive = append(s.refArchive, entry)
}

func (s *State) restoreArchivedDisplaySnapshot(rawDisplay string) bool {
	if s == nil || rawDisplay == "" || len(s.refArchive) == 0 {
		return false
	}
	for i := len(s.refArchive) - 1; i >= 0; i-- {
		entry := s.refArchive[i]
		if entry.display != rawDisplay {
			continue
		}
		candidates := make([]composercore.TrackedRef, 0, len(entry.refs))
		for _, ref := range entry.refs {
			if ref.Trigger == composercore.TriggerAttachment {
				if _, ok := s.attachmentAnchors[ref.ID]; !ok {
					continue
				}
			}
			candidates = append(candidates, ref)
		}
		s.Text = entry.text
		s.lastText = entry.text
		s.refs = composercore.ValidateRefs(s.Text, candidates)
		s.pillProjValid = false
		return true
	}
	return false
}

func (s *State) restoreArchivedRefsIfMatched() {
	if s == nil || s.Text == "" || len(s.refArchive) == 0 {
		return
	}
	for i := len(s.refArchive) - 1; i >= 0; i-- {
		entry := s.refArchive[i]
		if entry.text != s.Text {
			continue
		}
		candidates := make([]composercore.TrackedRef, 0, len(entry.refs))
		for _, ref := range entry.refs {
			if ref.Trigger == composercore.TriggerAttachment {
				if _, ok := s.attachmentAnchors[ref.ID]; !ok {
					continue
				}
			}
			candidates = append(candidates, ref)
		}
		validated := composercore.ValidateRefs(s.Text, candidates)
		if len(validated) > len(s.refs) {
			s.refs = validated
		}
		return
	}
}

func trackedRefsDigest(refs []composercore.TrackedRef) uint64 {
	if len(refs) == 0 {
		return 0
	}
	h := fnv.New64a()
	var buf [8]byte
	put := func(v int) {
		u := uint64(v)
		buf[0] = byte(u)
		buf[1] = byte(u >> 8)
		buf[2] = byte(u >> 16)
		buf[3] = byte(u >> 24)
		buf[4] = byte(u >> 32)
		buf[5] = byte(u >> 40)
		buf[6] = byte(u >> 48)
		buf[7] = byte(u >> 56)
		_, _ = h.Write(buf[:])
	}
	for _, r := range refs {
		put(r.ByteStart)
		put(r.ByteEnd)
		_, _ = h.Write([]byte(r.Trigger))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(r.Category))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(r.Token))
		_, _ = h.Write([]byte{0})
	}
	return h.Sum64()
}

func leadingCommandHighlightKnown(text string, o Options, selected *CompletionItem) bool {
	cmd, ok := composercore.DetectLeadingCommand(text)
	if !ok {
		return false
	}
	lookup := commandHighlightLookup(o.Completion.Items, selected)
	return lookup != nil && lookup(cmd.Command)
}

func syncCanonicalFromEditor(state *State, files *dropzone.State, o Options) {
	if state == nil {
		return
	}
	// If the caller mutated state.Text directly, canonical text wins.
	if state.Text != state.lastText {
		if !reconcileTextAndPruneDroppedAnchors(state, files, o.Attachments.OnAttachmentsChange, -1) {
			state.invalidateDisplaySync()
			return
		}
		shrinkShortRefsIfNeeded(state, o, state.lastSelStart, state.lastSelEnd)
		state.invalidateDisplaySync()
		return
	}
	// Otherwise check whether the native editor mutated state.editorText.
	if state.editorText == state.lastEditorText {
		return
	}
	rawDisplay := state.editorText
	if state.restoreArchivedDisplaySnapshot(rawDisplay) {
		shrinkShortRefsIfNeeded(state, o, state.lastSelStart, state.lastSelEnd)
		return
	}
	decoded, caretStart, _ := state.pillProj.DecodeDisplayEdit(rawDisplay, -1, -1)
	state.Text = decoded
	if !reconcileTextAndPruneDroppedAnchors(state, files, o.Attachments.OnAttachmentsChange, caretStart) {
		state.invalidateDisplaySync()
		return
	}
	shrinkShortRefsIfNeeded(state, o, caretStart, caretStart)
	// Keep track of where the edit landed so that if re-projection adds or
	// removes synthetic pill padding (e.g. settling a manual /command after a
	// space, dissolving a broken pill back to plain text, or shrinking a
	// surviving short ref), the caret stays aligned with the edited canonical rune.
	if !state.hasPendingSel && caretStart >= 0 {
		nextSpans := composercore.ComputeHighlights(state.Text, state.refs, commandHighlightLookup(o.Completion.Items, state.selectedCommand))
		nextProj := composercore.ProjectInlinePills(state.Text, nextSpans)
		if nextProj.Display != rawDisplay {
			state.setPendingCaret(caretStart)
		}
	}
}

func syncDisplayProjection(state *State, o Options) composercore.PillProjection {
	key := pillProjCacheKey{
		text:            state.Text,
		refsDigest:      trackedRefsDigest(state.refs),
		leadingCmdKnown: leadingCommandHighlightKnown(state.Text, o, state.selectedCommand),
	}
	if state.pillProjValid && state.pillProjKey == key {
		state.editorText = state.pillProj.Display
		state.lastEditorText = state.pillProj.Display
		return state.pillProj
	}
	spans := composercore.ComputeHighlights(state.Text, state.refs, commandHighlightLookup(o.Completion.Items, state.selectedCommand))
	proj := composercore.ProjectInlinePills(state.Text, spans)
	state.pillProj = proj
	state.pillProjKey = key
	state.pillProjValid = true
	state.editorText = proj.Display
	state.lastEditorText = proj.Display
	return proj
}

func liveCanonicalKeyText(k ui.TextKey, state *State) string {
	raw := k.Text()
	if state == nil || !state.pillProj.HasPads {
		return raw
	}
	if raw == state.pillProj.Display {
		return state.Text
	}
	canon, _, _ := state.pillProj.DecodeDisplayEdit(raw, -1, -1)
	return canon
}

func commitCanonicalKeyText(k ui.TextKey, state *State, o Options) {
	if state == nil {
		return
	}
	syncDisplayProjection(state, o)
	k.SetText(state.editorText)
}

func handlePillClipboardKey(
	k ui.TextKey,
	svc ui.Services,
	state *State,
	o Options,
	dispSelStart, dispSelEnd int,
	batchSelectAll bool,
) bool {
	if state == nil || !state.pillProj.HasPads || k.Mods != ui.Cmd {
		return false
	}
	if k.Key != ui.KeyC && k.Key != ui.KeyX {
		return false
	}
	liveDisp := k.Text()
	var lo, hi int
	var clean string
	switch {
	case batchSelectAll:
		lo = 0
		hi = utf8.RuneCountInString(liveDisp)
		if hi == 0 {
			return false
		}
		clean = liveCanonicalKeyText(k, state)
	case dispSelStart < dispSelEnd && liveDisp == state.pillProj.Display:
		lo, hi = dispSelStart, dispSelEnd
		clean = state.pillProj.SliceCanonical(lo, hi)
	default:
		return false
	}
	svc.WriteClipboard(clean)
	if k.Key == ui.KeyC {
		return true
	}
	if o.Disabled || o.ReadOnly || lo >= hi {
		return true
	}
	state.pendingCut = true
	state.pendingCutStart = lo
	state.pendingCutEnd = hi
	state.dismissDraftPreview()
	svc.Invalidate()
	return true
}

func performUndoableCut(
	state *State,
	editor ui.Element,
	files *dropzone.State,
	o Options,
	svc ui.Services,
	lo, hi int,
) {
	if state == nil || o.Disabled || o.ReadOnly || lo >= hi {
		return
	}
	state.archiveRefsSnapshot(state.Text, state.pillProj.Display, state.refs)
	editor.ReplaceText(lo, hi, "")
	rawAfterCut := state.editorText
	syncCanonicalFromEditor(state, files, o)
	proj := syncDisplayProjection(state, o)
	if proj.Display != rawAfterCut {
		// Next build coalesces the synthetic-pad cleanup into the ReplaceText undo step.
		svc.Invalidate()
	}
}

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
	if !state.shortRefsSeen {
		state.shortRefsSeen = true
		state.lastDisableShortRefs = o.Completion.DisableShortRefs
		if state.shortRefSyncNeeded {
			state.shortRefSyncNeeded = false
			selStart, selEnd := effectiveEditorSelection(state, state.lastSelStart, state.lastSelEnd)
			applyShortRefMode(state, !o.Completion.DisableShortRefs, selStart, selEnd)
		}
	} else if state.lastDisableShortRefs != o.Completion.DisableShortRefs || state.shortRefSyncNeeded {
		state.lastDisableShortRefs = o.Completion.DisableShortRefs
		state.shortRefSyncNeeded = false
		selStart, selEnd := effectiveEditorSelection(state, state.lastSelStart, state.lastSelEnd)
		applyShortRefMode(state, !o.Completion.DisableShortRefs, selStart, selEnd)
	}

	if !state.wasComposing || !state.pillProjValid || state.pillProj.Canonical != state.Text {
		syncDisplayProjection(state, o)
	}

	builtSlot, builtEpoch := state.draftBox.active, state.draftBox.editorEpoch
	c.Key(fmt.Sprintf("editor-slot-%d-%d", builtSlot, builtEpoch))
	editor := textarea.TextArea(c, &state.editorText, textarea.Options{
		Label:       label,
		Placeholder: placeholder,
		MinLines:    minLines,
		MaxLines:    maxLines,
		Disabled:    o.Disabled,
		ReadOnly:    o.ReadOnly || o.Disabled,
		Borderless:  true,
		FillHeight:  fillHeight,
	}).Bind(&state.editorHandle).TrackLines(&state.editorLines).TrackScroll(&state.editorScroll).
		TextColor(tok.Text.Primary).PlaceholderColor(tok.Text.Muted).SelectionColor(tok.Selection.TextSurface)
	pendingFolder := ui.Local(editor, "pending-folder-edit", func() folderEdit { return folderEdit{} })
	if pendingFolder.before != "" {
		edit := *pendingFolder
		*pendingFolder = folderEdit{}
		edit.applyTab(editor, state, o)
	}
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

	if state.pendingCut {
		lo, hi := state.pendingCutStart, state.pendingCutEnd
		state.pendingCut = false
		performUndoableCut(state, editor, files, o, svc, lo, hi)
	}

	marked := editor.Composing()
	state.wasComposing = marked
	dispAnchor, dispCaret := editor.TextAnchorCaret()
	dispSelStart, dispSelEnd := editor.TextSelection()
	if state.hasPendingSel {
		total := utf8.RuneCountInString(state.Text)
		start := min(max(0, state.pendingSelStart), total)
		end := min(max(0, state.pendingSelEnd), total)
		dStart, dEnd := state.pillProj.CanonSelectionToDisplay(start, end, state.refs)
		editor.SetTextSelection(dStart, dEnd)
		dispAnchor, dispCaret = dStart, dEnd
		dispSelStart, dispSelEnd = min(dStart, dEnd), max(dStart, dEnd)
		state.hasPendingSel = false
	} else if !marked && !editor.Pressed() && state.pillProj.HasPads && state.pillProj.IsSyntheticStop(dispCaret) {
		dir := 0
		if state.lastDispCaret >= 0 {
			switch dispCaret - state.lastDispCaret {
			case -1:
				dir = -1
			case 1:
				dir = 1
			}
		}
		snapped := state.pillProj.StepOverSyntheticStop(dispCaret, dir)
		if dispAnchor == dispCaret {
			editor.SetTextSelection(snapped, snapped)
			dispAnchor, dispCaret = snapped, snapped
		} else {
			editor.SetTextSelection(dispAnchor, snapped)
			dispCaret = snapped
		}
		dispSelStart, dispSelEnd = min(dispAnchor, dispCaret), max(dispAnchor, dispCaret)
	} else if shrinking && editor.Focused() {
		// Ask MyGo to reveal the caret in the shrinking viewport.
		// Preserve the selection direction as well as its endpoints.
		editor.SetTextSelection(editor.TextAnchorCaret())
	}
	state.lastDispCaret = dispCaret

	selStart, selEnd := state.pillProj.DisplaySelectionToCanon(dispSelStart, dispSelEnd)
	state.lastSelStart, state.lastSelEnd = selStart, selEnd

	if ranges := buildHighlightRangesFromProjection(state.pillProj, palette); len(ranges) > 0 {
		editor.TextRanges(ranges...)
	}

	if state.pillProj.HasPads && !o.Disabled {
		editor.ContextMenu(func(m *ui.Menu) {
			hasSel := dispSelStart < dispSelEnd
			if !o.ReadOnly {
				if m.Item(i18n.Text(c, "composerMenuCut", nil)).Disabled(!hasSel).Chosen() {
					svc.WriteClipboard(state.pillProj.SliceCanonical(dispSelStart, dispSelEnd))
					performUndoableCut(state, editor, files, o, svc, dispSelStart, dispSelEnd)
				}
			}
			if m.Item(i18n.Text(c, "composerMenuCopy", nil)).Disabled(!hasSel).Chosen() {
				svc.WriteClipboard(state.pillProj.SliceCanonical(dispSelStart, dispSelEnd))
			}
			if !o.ReadOnly {
				if m.Item(i18n.Text(c, "composerMenuPaste", nil)).Chosen() {
					clip := svc.ReadClipboard()
					if !o.Attachments.Enabled || !handleEditorPaste(clip, svc, state, files, o, selStart, selEnd) {
						if clip != "" {
							editor.ReplaceText(dispSelStart, dispSelEnd, clip)
							syncCanonicalFromEditor(state, files, o)
							svc.Invalidate()
						}
					}
				}
			}
			m.Separator()
			if m.Item(i18n.Text(c, "composerMenuSelectAll", nil)).Disabled(state.editorText == "").Chosen() {
				editor.SetTextSelection(0, utf8.RuneCountInString(state.editorText))
			}
		})
	}

	// Observe on the wrapper so OnEditor keeps the field's input hook.
	now := c.Now()
	var repeatedEscape bool
	pendingEdit := ui.Local(editor, "path-editor-folder-edit", func() folderEdit { return folderEdit{} })
	var session completionSession
	editSource := overlay.TrackEditSourceOn(editor, editorWrap, func(ev ui.InputEvent, _ bool, directChar bool) {
		switch ev.Kind {
		case ui.InputText:
			if directChar {
				*pendingEdit = session.folderEditForTyping(state, o)
			} else {
				*pendingEdit = folderEdit{}
			}
		case ui.InputCommand, ui.InputCompose:
			*pendingEdit = folderEdit{}
		case ui.InputKeyDown:
			// The field may have been idle since the last build.
			now = ev.Time
			repeatedEscape = ev.Key == ui.KeyEscape && ev.Repeat
			if state.inlinePills.suppressHover() {
				svc.Invalidate()
			}
		case ui.InputScroll:
			if state.inlinePills.clearHover() {
				svc.Invalidate()
			}
		}
	})
	preedit := editSource.Preedit()
	editorFocused := editor.Focused() && c.WindowActive()
	chooserFocused := state.chooserKind != "" && c.WindowActive() && (editorFocused || state.chooserFilterInput.Focused(c) || !state.chooserAutoFocused)
	armedRefIdx := -1
	if editorFocused && !marked && !o.Disabled && !o.ReadOnly {
		armedRefIdx = selectedTrackedRefIndex(state.refs, selStart, selEnd)
	}
	session = resolveCompletionSession(state, o, selStart, selEnd, marked, editorFocused || chooserFocused)

	attachInlinePills(c, editor, editorWrap, state, state.pillProj, trailClearance, marked, dispCaret, armedRefIdx, o, tok, palette, session.open)

	editor.OnChange(func() {
		state.clearDraftPreviewImmediate()
		edit := *pendingEdit
		*pendingEdit = folderEdit{}
		allowDrill := editSource.ConsumeDirectChar() && edit.before != ""
		if allowDrill && !editor.IsDisabled() {
			edit.drillOnChange(editor, state, o)
		}
	})
	batchSelectAll := false
	onUnmarkedTextKey(editor, preedit, func(k ui.TextKey) bool {
		if builtSlot != state.draftBox.active || builtEpoch != state.draftBox.editorEpoch {
			// Only the incoming draft can be submitted or cycled between builds.
			// The retiring field still holds its own native undo history.
			commitCanonicalKeyText(k, state, o)
			if !handleSubmitKey(k, state, o, submitText) {
				handleDraftBoxKey(k, now, state, o)
			}
			return true
		}
		if k.Mods == ui.Cmd && k.Key == ui.KeyA {
			batchSelectAll = true
			return false
		}
		if handlePillClipboardKey(k, svc, state, o, dispSelStart, dispSelEnd, batchSelectAll) {
			if k.Key == ui.KeyX {
				batchSelectAll = false
			}
			return true
		}
		batchSelectAll = false
		if handleAttachmentPasteKey(k, svc, state, files, o, selStart, selEnd) {
			return true
		}
		if handleCompletionKey(k, state, o, session, pendingFolder) {
			return true
		}
		if handleAtomicRefDeleteKey(k, state, files, o, selStart, selEnd) {
			return true
		}
		return handleTextKey(k, repeatedEscape, now, state, o, status, selStart, selEnd, submitText)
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
