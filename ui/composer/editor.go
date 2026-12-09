package composer

import (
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
	s.ed.editorText = s.Text
	s.ed.lastEditorText = s.Text
	s.ed.pillProj = composercore.PillProjection{}
	s.ed.pillProjKey = pillProjCacheKey{}
	s.ed.pillProjValid = false
	s.ed.pillProjRevision++
	s.ed.highlightRangesValid = false
	s.ed.highlightRanges = nil
	s.ed.cachedMetaValid = false
	s.ed.pendingCut = false
	s.ed.lastDispCaret = -1
}

func (s *State) archiveRefsSnapshot(text, display string, refs []composercore.TrackedRef) {
	if s == nil || text == "" || len(refs) == 0 {
		return
	}
	if display == "" {
		display = text
	}
	if n := len(s.ed.refArchive); n > 0 && s.ed.refArchive[n-1].text == text && s.ed.refArchive[n-1].display == display && len(s.ed.refArchive[n-1].refs) == len(refs) {
		return
	}
	entry := refArchiveEntry{
		text:    text,
		display: display,
		refs:    composercore.CloneTrackedRefs(refs),
	}
	if len(s.ed.refArchive) >= maxRefArchiveEntries {
		copy(s.ed.refArchive, s.ed.refArchive[1:])
		s.ed.refArchive[len(s.ed.refArchive)-1] = entry
		return
	}
	s.ed.refArchive = append(s.ed.refArchive, entry)
}

func (s *State) archivedAttachmentAnchorRestorable(ref composercore.TrackedRef) bool {
	if _, ok := s.att.attachmentAnchors[ref.ID]; ok {
		return true
	}
	cat := ref.Category
	if cat == "" {
		cat = ref.Meta["anchor_kind"]
	}
	return s.hasBackingAnchorTarget(s.draftFiles(), ref.ID, cat)
}

func (s *State) restoreArchivedDisplaySnapshot(rawDisplay string) bool {
	if s == nil || rawDisplay == "" || len(s.ed.refArchive) == 0 {
		return false
	}
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		entry := s.ed.refArchive[i]
		if entry.display != rawDisplay {
			continue
		}
		candidates := make([]composercore.TrackedRef, 0, len(entry.refs))
		for _, ref := range entry.refs {
			if ref.Trigger == composercore.TriggerAttachment && !s.archivedAttachmentAnchorRestorable(ref) {
				continue
			}
			candidates = append(candidates, ref)
		}
		s.Text = entry.text
		s.ed.lastText = entry.text
		s.ed.refs = composercore.ValidateRefs(s.Text, candidates)
		ensureAttachmentAnchorsFromRefs(s, s.ed.refs)
		s.ed.pillProjValid = false
		s.ed.cachedMetaValid = false
		return true
	}
	return false
}

func (s *State) restoreArchivedRefsIfMatched() {
	if s == nil || s.Text == "" || len(s.ed.refArchive) == 0 {
		return
	}
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		entry := s.ed.refArchive[i]
		if entry.text != s.Text {
			continue
		}
		candidates := make([]composercore.TrackedRef, 0, len(entry.refs))
		for _, ref := range entry.refs {
			if ref.Trigger == composercore.TriggerAttachment && !s.archivedAttachmentAnchorRestorable(ref) {
				continue
			}
			candidates = append(candidates, ref)
		}
		validated := composercore.ValidateRefs(s.Text, candidates)
		if len(validated) > len(s.ed.refs) {
			s.ed.refs = validated
			ensureAttachmentAnchorsFromRefs(s, s.ed.refs)
			s.ed.cachedMetaValid = false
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
	if state.Text != state.ed.lastText {
		if !reconcileTextAndPruneDroppedAnchors(state, files, o.Attachments.OnAttachmentsChange, -1) {
			state.invalidateDisplaySync()
			return
		}
		shrinkShortRefsIfNeeded(state, o, state.ed.lastSelStart, state.ed.lastSelEnd)
		state.invalidateDisplaySync()
		return
	}
	// Otherwise check whether the native editor mutated state.editorText.
	if state.ed.editorText == state.ed.lastEditorText {
		return
	}
	rawDisplay := state.ed.editorText
	if state.restoreArchivedDisplaySnapshot(rawDisplay) {
		shrinkShortRefsIfNeeded(state, o, state.ed.lastSelStart, state.ed.lastSelEnd)
		return
	}
	decoded, caretStart, _ := state.ed.pillProj.DecodeDisplayEdit(rawDisplay, -1, -1)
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
	if !state.ed.hasPendingSel && caretStart >= 0 {
		nextSpans := composercore.ComputeHighlights(state.Text, state.ed.refs, commandHighlightLookup(o.Completion.Items, state.ed.selectedCommand))
		nextProj := composercore.ProjectInlinePills(state.Text, nextSpans)
		if nextProj.Display != rawDisplay {
			state.setPendingCaret(caretStart)
		}
	}
}

func syncDisplayProjection(state *State, o Options) composercore.PillProjection {
	key := pillProjCacheKey{
		text:            state.Text,
		refsDigest:      trackedRefsDigest(state.ed.refs),
		leadingCmdKnown: leadingCommandHighlightKnown(state.Text, o, state.ed.selectedCommand),
	}
	if state.ed.pillProjValid && state.ed.pillProjKey == key {
		state.ed.editorText = state.ed.pillProj.Display
		state.ed.lastEditorText = state.ed.pillProj.Display
		return state.ed.pillProj
	}
	spans := composercore.ComputeHighlights(state.Text, state.ed.refs, commandHighlightLookup(o.Completion.Items, state.ed.selectedCommand))
	proj := composercore.ProjectInlinePills(state.Text, spans)
	state.ed.pillProj = proj
	state.ed.pillProjKey = key
	state.ed.pillProjValid = true
	state.ed.pillProjRevision++
	state.ed.highlightRangesValid = false
	state.ed.editorText = proj.Display
	state.ed.lastEditorText = proj.Display
	return proj
}

func (s *State) cachedHighlightRanges(palette composerPalette) []ui.TextRange {
	if s.ed.highlightRangesValid && s.ed.highlightRangesRev == s.ed.pillProjRevision && s.ed.highlightRangesPal == palette {
		return s.ed.highlightRanges
	}
	s.ed.highlightRanges = buildHighlightRangesFromProjection(s.ed.pillProj, palette)
	s.ed.highlightRangesRev = s.ed.pillProjRevision
	s.ed.highlightRangesPal = palette
	s.ed.highlightRangesValid = true
	return s.ed.highlightRanges
}

func liveCanonicalKeyText(k ui.TextKey, state *State) string {
	raw := k.Text()
	if state == nil || !state.ed.pillProj.HasPads {
		return raw
	}
	if raw == state.ed.pillProj.Display {
		return state.Text
	}
	canon, _, _ := state.ed.pillProj.DecodeDisplayEdit(raw, -1, -1)
	return canon
}

func commitCanonicalKeyText(k ui.TextKey, state *State, o Options) {
	if state == nil {
		return
	}
	syncDisplayProjection(state, o)
	k.SetText(state.ed.editorText)
}

func handlePillClipboardKey(
	k ui.TextKey,
	svc ui.Services,
	state *State,
	o Options,
	dispSelStart, dispSelEnd int,
	batchSelectAll bool,
) bool {
	if state == nil || !state.ed.pillProj.HasPads || k.Mods != ui.Cmd {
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
	case dispSelStart < dispSelEnd && liveDisp == state.ed.pillProj.Display:
		lo, hi = dispSelStart, dispSelEnd
		clean = state.ed.pillProj.SliceCanonical(lo, hi)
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
	state.ed.pendingCut = true
	state.ed.pendingCutStart = lo
	state.ed.pendingCutEnd = hi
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
	state.archiveRefsSnapshot(state.Text, state.ed.pillProj.Display, state.ed.refs)
	editor.ReplaceText(lo, hi, "")
	rawAfterCut := state.ed.editorText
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
	syncInlineAttachmentAnchors(c, state, files, o, state.ed.lastSelStart, state.ed.lastSelEnd)
	if !state.ed.shortRefsSeen {
		state.ed.shortRefsSeen = true
		state.ed.lastDisableShortRefs = o.Completion.DisableShortRefs
		if state.ed.shortRefSyncNeeded {
			state.ed.shortRefSyncNeeded = false
			selStart, selEnd := effectiveEditorSelection(state, state.ed.lastSelStart, state.ed.lastSelEnd)
			applyShortRefMode(state, !o.Completion.DisableShortRefs, selStart, selEnd)
		}
	} else if state.ed.lastDisableShortRefs != o.Completion.DisableShortRefs || state.ed.shortRefSyncNeeded {
		state.ed.lastDisableShortRefs = o.Completion.DisableShortRefs
		state.ed.shortRefSyncNeeded = false
		selStart, selEnd := effectiveEditorSelection(state, state.ed.lastSelStart, state.ed.lastSelEnd)
		applyShortRefMode(state, !o.Completion.DisableShortRefs, selStart, selEnd)
	}

	if !state.ed.wasComposing || !state.ed.pillProjValid || state.ed.pillProj.Canonical != state.Text {
		syncDisplayProjection(state, o)
	}

	builtSlot, builtEpoch := state.tray.draftBox.active, state.tray.draftBox.editorEpoch
	c.Key(state.editorSlotKey())
	editor := textarea.TextArea(c, &state.ed.editorText, textarea.Options{
		Label:       label,
		Placeholder: placeholder,
		MinLines:    minLines,
		MaxLines:    maxLines,
		Disabled:    o.Disabled,
		ReadOnly:    o.ReadOnly || o.Disabled,
		Borderless:  true,
		FillHeight:  fillHeight,
	}).Bind(&state.ed.editorHandle).TrackLines(&state.ed.editorLines).TrackScroll(&state.ed.editorScroll).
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

	if state.ed.pendingFocusEditor {
		state.ed.pendingFocusEditor = false
		if !o.Disabled {
			state.ed.editorHandle.Focus(c)
		}
	}

	if state.ed.pendingCut {
		lo, hi := state.ed.pendingCutStart, state.ed.pendingCutEnd
		state.ed.pendingCut = false
		performUndoableCut(state, editor, files, o, svc, lo, hi)
	}

	marked := editor.Composing()
	state.ed.wasComposing = marked
	dispAnchor, dispCaret := editor.TextAnchorCaret()
	dispSelStart, dispSelEnd := editor.TextSelection()
	if state.ed.hasPendingSel {
		total := utf8.RuneCountInString(state.Text)
		start := min(max(0, state.ed.pendingSelStart), total)
		end := min(max(0, state.ed.pendingSelEnd), total)
		dStart, dEnd := state.ed.pillProj.CanonSelectionToDisplay(start, end, state.ed.refs)
		editor.SetTextSelection(dStart, dEnd)
		dispAnchor, dispCaret = dStart, dEnd
		dispSelStart, dispSelEnd = min(dStart, dEnd), max(dStart, dEnd)
		state.ed.hasPendingSel = false
	} else if !marked && !editor.Pressed() && state.ed.pillProj.HasPads && state.ed.pillProj.IsSyntheticStop(dispCaret) {
		dir := 0
		if state.ed.lastDispCaret >= 0 {
			switch dispCaret - state.ed.lastDispCaret {
			case -1:
				dir = -1
			case 1:
				dir = 1
			}
		}
		snapped := state.ed.pillProj.StepOverSyntheticStop(dispCaret, dir)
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
	state.ed.lastDispCaret = dispCaret

	selStart, selEnd := state.ed.pillProj.DisplaySelectionToCanon(dispSelStart, dispSelEnd)
	state.ed.lastSelStart, state.ed.lastSelEnd = selStart, selEnd

	if ranges := state.cachedHighlightRanges(palette); len(ranges) > 0 {
		editor.TextRanges(ranges...)
	}

	if state.ed.pillProj.HasPads && !o.Disabled {
		editor.ContextMenu(func(m *ui.Menu) {
			hasSel := dispSelStart < dispSelEnd
			if !o.ReadOnly {
				if m.Item(i18n.Text(c, "composerMenuCut", nil)).Disabled(!hasSel).Chosen() {
					svc.WriteClipboard(state.ed.pillProj.SliceCanonical(dispSelStart, dispSelEnd))
					performUndoableCut(state, editor, files, o, svc, dispSelStart, dispSelEnd)
				}
			}
			if m.Item(i18n.Text(c, "composerMenuCopy", nil)).Disabled(!hasSel).Chosen() {
				svc.WriteClipboard(state.ed.pillProj.SliceCanonical(dispSelStart, dispSelEnd))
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
			if m.Item(i18n.Text(c, "composerMenuSelectAll", nil)).Disabled(state.ed.editorText == "").Chosen() {
				editor.SetTextSelection(0, utf8.RuneCountInString(state.ed.editorText))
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
			if state.ed.inlinePills.suppressHover() {
				svc.Invalidate()
			}
		case ui.InputScroll:
			if state.ed.inlinePills.clearHover() {
				svc.Invalidate()
			}
		}
	})
	preedit := editSource.Preedit()
	editorFocused := editor.Focused() && c.WindowActive()
	chooserFocused := state.comp.chooserKind != "" && c.WindowActive() && (editorFocused || state.comp.chooserFilterInput.Focused(c) || !state.comp.chooserAutoFocused)
	armedRefIdx := -1
	if editorFocused && !marked && !o.Disabled && !o.ReadOnly {
		armedRefIdx = selectedTrackedRefIndex(state.ed.refs, selStart, selEnd)
	}
	session = resolveCompletionSession(state, o, selStart, selEnd, marked, editorFocused || chooserFocused)

	attachInlinePills(c, editor, editorWrap, state, state.ed.pillProj, trailClearance, marked, dispCaret, armedRefIdx, o, tok, palette, session.open)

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
		if builtSlot != state.tray.draftBox.active || builtEpoch != state.tray.draftBox.editorEpoch {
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
