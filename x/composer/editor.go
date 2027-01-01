package composer

import (
	"hash/fnv"
	"math"
	"slices"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/unicode/bidi"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

type pillProjCacheKey struct {
	text            string
	refsDigest      uint64
	leadingCmdKnown bool
	verbatimWrap    bool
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
	s.ed.inlinePills.clearHover()
	s.ed.inlinePills.rendered = nil
	s.ed.highlightRangesValid = false
	s.ed.highlightRanges = nil
	s.ed.lastDispCaret = -1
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

func leadingCommandHighlightKnown(text string, o resolvedOptions, selected *CompletionItem) bool {
	cmd, ok := composercore.DetectLeadingCommand(text)
	if !ok {
		return false
	}
	lookup := commandHighlightLookup(o.compItems, selected)
	return lookup != nil && lookup(cmd.Command)
}

// Attachment callbacks may synchronously mount another observer for the same draft.
func (s *State) notifyCurrentTextChange(prev string) {
	if live := s.mountedOptions; live != nil && !s.closed && live.OnTextChange != nil && prev != s.Text {
		live.OnTextChange(s.Text)
	}
}

type editorSelection struct {
	start, end    int
	known         bool
	history, redo bool
}

func syncCanonicalFromEditor(state *State, files *dropzone.State, o resolvedOptions) {
	syncCanonicalEdit(state, files, o, editorSelection{history: true}, -1, -1)
}

func syncCanonicalEdit(state *State, files *dropzone.State, o resolvedOptions, before editorSelection, start, end int) {
	if state == nil {
		return
	}
	// If the caller mutated state.Text directly, canonical text wins.
	if state.Text != state.ed.lastText {
		state.comp.escapedTrigger = triggerPosition{}
		if !reconcileTextAndPruneDroppedAnchors(state, files, o.Attachments.OnAttachmentsChange, -1, false) {
			state.invalidateDisplaySync()
			return
		}
		shrinkShortRefsIfNeeded(state, o.Options, state.ed.lastSelStart, state.ed.lastSelEnd)
		state.invalidateDisplaySync()
		return
	}
	// Otherwise check whether the native editor mutated state.editorText.
	if state.ed.editorText == state.ed.lastEditorText {
		return
	}
	state.att.editSequence++
	state.att.editStart, state.att.editEnd = -1, -1
	if before.known {
		state.att.editStart, state.att.editEnd = state.ed.pillProj.DisplaySelectionToCanon(before.start, before.end)
	}
	rawDisplay := state.ed.editorText
	state.ed.lastEditorText = rawDisplay
	prevText := state.Text
	beforeRefs := state.ed.refs
	prevProj := state.ed.pillProj
	prevDisplay := prevProj.Display
	if !before.history {
		state.clearRedoRefArchive()
	}
	var materials materialHistory
	var restored bool
	if before.history {
		state.comp.escapedTrigger = triggerPosition{}
		materials, restored = state.restoreArchivedDisplaySnapshot(rawDisplay, before.redo)
	}
	if restored {
		if prevText != state.Text || prevDisplay != rawDisplay {
			state.archiveRefsSnapshot(prevText, prevDisplay, beforeRefs, !before.redo, materials.labelOnlyIDs...)
			if card := materials.card; card != nil {
				a := card.value
				i := state.draftCardIndex(a.ID)
				switch {
				case !before.redo && i < 0:
					state.observeAttachmentID(a.ID)
					state.tray.draftBox.cardRevision++
					state.att.draftAttachments = slices.Insert(state.att.draftAttachments, min(card.index, len(state.att.draftAttachments)), a)
					if card.excluded {
						state.toggleDraftCard(a.ID)
					}
				case before.redo && i >= 0 && state.att.draftAttachments[i].Kind == a.Kind && state.att.draftAttachments[i].Name == a.Name:
					card = &cardUndo{state.att.draftAttachments[i], i, state.att.draftExcludedIDs[a.ID]}
					state.removeDraftAttachment(a.ID)
				default:
					card = nil
				}
				materials.card = card
				state.ed.refArchive[len(state.ed.refArchive)-1].materials.card = card
			}
		}
		dropped := collectDroppedAttachmentRefs(beforeRefs, state.ed.refs)
		if !state.restoreMaterials(materials, files, o, dropped...) {
			return
		}
		state.notifyCurrentTextChange(prevText)
		return
	}
	var decoded string
	var caretStart int
	if before.known {
		decoded, caretStart, _ = state.ed.pillProj.DecodeDisplayEditWithSelection(rawDisplay, before.start, before.end, start, end)
	} else {
		decoded, caretStart, _ = state.ed.pillProj.DecodeDisplayEdit(rawDisplay, start, end)
	}
	state.Text = decoded
	autoPaired := false
	// A selection covering only synthetic padding also replaces text, even
	// though its endpoints map to the same canonical position.
	if o.verbatimWrap && !before.history && before.start == before.end {
		at := -1
		if before.known {
			at = state.ed.pillProj.DisplayToCanon(before.start)
		}
		if pairedText, pairedCaret, paired := composercore.ApplyVerbatimAutoPair(prevText, state.Text, at); paired {
			state.Text = pairedText
			caretStart = pairedCaret
			state.setPendingCaret(pairedCaret)
			autoPaired = true
		}
	}
	state.comp.escapedTrigger.trackEdit(prevText, state.Text, state.att.editStart, state.att.editEnd)
	revision, text, changes := state.ed.draftRevision, state.Text, state.changes
	reconciled := reconcileTextAndPruneDroppedAnchors(state, files, o.Attachments.OnAttachmentsChange, caretStart, before.history && !before.redo)
	if !reconciled || changes != state.changes {
		if !state.closed && changes == state.changes {
			state.ed.interceptAction = true
			state.ed.keyTextPending = true
			state.invalidateDisplaySync()
		}
		if revision == state.ed.draftRevision && text == state.Text {
			state.notifyCurrentTextChange(prevText)
		}
		return
	}
	shrinkShortRefsIfNeeded(state, o.Options, caretStart, caretStart)
	if autoPaired {
		state.invalidateDisplaySync()
	}
	// Keep track of where the edit landed so that if re-projection adds or
	// removes synthetic pill padding (e.g. settling a manual /command after a
	// space, dissolving a broken pill back to plain text, or shrinking a
	// surviving short ref), the caret stays aligned with the edited canonical rune.
	if prevProj.HasPads || !state.ed.hasPendingSel && caretStart >= 0 {
		nextProj := displayProjection(state, o)
		// Reconciliation already captured any dropped references.
		if prevProj.HasPads && len(beforeRefs) <= len(state.ed.refs) {
			state.archiveChangedPills(prevProj, nextProj, beforeRefs, before.history && !before.redo)
		}
		if !state.ed.hasPendingSel && caretStart >= 0 && nextProj.Display != rawDisplay {
			state.setPendingCaret(caretStart)
		}
	}
	state.notifyCurrentTextChange(prevText)
}

func (s *State) archiveChangedPills(prev, next composercore.PillProjection, refs []composercore.TrackedRef, redo bool) {
	if prev.HasPads && paddedSpansChanged(prev, next) {
		s.archiveRefsSnapshot(prev.Canonical, prev.Display, refs, redo)
	}
}

// Prose edits can shift every pill without changing any display padding.
func paddedSpansChanged(prev, next composercore.PillProjection) bool {
	j := 0
	for _, a := range prev.Spans {
		if !a.Padded {
			continue
		}
		for j < len(next.Spans) && !next.Spans[j].Padded {
			j++
		}
		if j == len(next.Spans) {
			return true
		}
		b := next.Spans[j]
		if a.Kind != b.Kind || prev.Canonical[a.ByteStart:a.ByteEnd] != next.Canonical[b.ByteStart:b.ByteEnd] ||
			prev.IsPadAt(a.PillDisplayRuneStart-1) != next.IsPadAt(b.PillDisplayRuneStart-1) ||
			prev.IsPadAt(a.PillDisplayRuneEnd) != next.IsPadAt(b.PillDisplayRuneEnd) {
			return true
		}
		j++
	}
	for ; j < len(next.Spans); j++ {
		if next.Spans[j].Padded {
			return true
		}
	}
	return false
}

func syncDisplayProjection(state *State, o resolvedOptions) composercore.PillProjection {
	proj := displayProjection(state, o)
	state.ed.editorText = proj.Display
	state.ed.lastEditorText = proj.Display
	return proj
}

func (s *State) projectPills(text string, refs []composercore.TrackedRef, o resolvedOptions) composercore.PillProjection {
	known := commandHighlightLookup(o.compItems, s.ed.selectedCommand)
	var spans []composercore.HighlightSpan
	if o.verbatimWrap {
		spans = composercore.ComputeHighlightsWithOptions(text, refs, known, true)
	} else {
		spans = composercore.ComputeHighlights(text, refs, known)
	}
	return composercore.ProjectInlinePills(text, spans)
}

func displayProjection(state *State, o resolvedOptions) composercore.PillProjection {
	key := pillProjCacheKey{
		text:            state.Text,
		refsDigest:      trackedRefsDigest(state.ed.refs),
		leadingCmdKnown: leadingCommandHighlightKnown(state.Text, o, state.ed.selectedCommand),
		verbatimWrap:    o.verbatimWrap,
	}
	if state.ed.pillProjValid && state.ed.pillProjKey == key {
		return state.ed.pillProj
	}
	proj := state.projectPills(state.Text, state.ed.refs, o)
	state.ed.pillProj = proj
	state.ed.pillProjKey = key
	state.ed.pillProjValid = true
	state.ed.pillProjRevision++
	state.ed.inlinePills.clearHover()
	state.ed.inlinePills.rendered = nil
	state.ed.highlightRangesValid = false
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
	if state != nil && (state.ed.keyTextPending || state.Text != state.ed.lastText) {
		return state.Text
	}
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

func commitCanonicalKeyText(k ui.TextKey, state *State, o resolvedOptions) {
	if state == nil {
		return
	}
	syncDisplayProjection(state, o)
	if state.ed.editorText != k.Text() {
		state.clearRedoRefArchive()
	}
	state.ed.keyTextPending = true
	k.SetText(state.ed.editorText)
}

// TextSelection only bounds a visual selection, which can contain gaps in
// bidirectional text. Leave its ranges and direction intact in the native editor
// unless the clipboard would include synthetic padding.
func selectionHasPads(p composercore.PillProjection, lo, hi int) bool {
	return p.HasPads && (hi-lo != p.DisplayToCanon(hi)-p.DisplayToCanon(lo) || p.HasDisplaySpace(lo, hi))
}

// copyPillSelection writes canonical text so display padding never reaches
// the clipboard. A cut goes through the editor's undoable replacement path.
func (b *composerBinding) copyPillSelection(k ui.TextKey, write func(string), editor *ui.TextAreaElement, lo, hi int) bool {
	proj := b.state.ed.pillProj
	copyKey := k.Mods == ui.Cmd && k.Key == ui.KeyC || ui.Cmd == ui.Ctrl && k.Mods == ui.Ctrl && k.Key == ui.KeyInsert
	cutKey := k.Mods == ui.Cmd && k.Key == ui.KeyX || ui.Cmd == ui.Ctrl && k.Mods == ui.Shift && k.Key == ui.KeyDelete
	if !copyKey && !cutKey || lo >= hi || !selectionHasPads(proj, lo, hi) || k.Text() != proj.Display {
		return false
	}
	if cutKey && readers.PeekBool(b.o.ReadOnly) {
		return true
	}
	write(proj.SliceCanonical(lo, hi))
	if cutKey {
		b.state.dismissDraftPreview()
		b.cut(editor, lo, hi)
	}
	return true
}

// A system command continues to the native editor after observation. Leave
// no selected display padding for it to write over the canonical clipboard,
// and restore a copied selection before the next input or posted callback.
func (b *composerBinding) menuClipboard(editor *ui.TextAreaElement, command string, lo, hi int) func() {
	st := b.state
	if command == "cut" && readers.PeekBool(b.o.ReadOnly) {
		return nil
	}
	b.ctx.WriteClipboard(st.ed.pillProj.SliceCanonical(lo, hi))
	if command == "cut" {
		st.dismissDraftPreview()
		b.cut(editor, lo, hi)
		return nil
	}
	editor.SetTextSelection(lo, lo)
	text, rev := st.Text, st.ed.draftRevision
	return func() {
		if b.current() && b.editor == editor && st.Text == text && st.ed.draftRevision == rev {
			editor.SetTextSelection(lo, hi)
		}
	}
}

// readEditor reconciles host replacements, native edits and inline projections
// before publishing one coherent snapshot to the toolbar and completion list.
func (b *composerBinding) readEditor(f *composerFrame) bool {
	state, files, o := b.state, f.files, f.o
	editor := b.editor
	if editor != nil && editor.Valid() {
		state.ed.wasComposing = editor.Composing()
	}
	syncInlineAttachmentAnchors(state, files, o, b.holdAnchors || state.ed.wasComposing, state.ed.lastSelStart, state.ed.lastSelEnd)
	if !state.ed.shortRefsSeen {
		state.ed.shortRefsSeen = true
		state.ed.lastDisableShortRefs = o.disableShortRefs
		if state.ed.shortRefSyncNeeded {
			state.ed.shortRefSyncNeeded = false
			selStart, selEnd := effectiveEditorSelection(state, state.ed.lastSelStart, state.ed.lastSelEnd)
			applyShortRefMode(state, !o.disableShortRefs, selStart, selEnd)
		}
	} else if state.ed.lastDisableShortRefs != o.disableShortRefs || state.ed.shortRefSyncNeeded {
		state.ed.lastDisableShortRefs = o.disableShortRefs
		state.ed.shortRefSyncNeeded = false
		selStart, selEnd := effectiveEditorSelection(state, state.ed.lastSelStart, state.ed.lastSelEnd)
		applyShortRefMode(state, !o.disableShortRefs, selStart, selEnd)
	}

	if !state.ed.wasComposing || !state.ed.pillProjValid || state.ed.pillProj.Canonical != state.Text {
		syncDisplayProjection(state, o)
	}

	b.editorClearance(f)
	// Anchor reconciliation can retire native history during this frame.
	f.slot = state.editorSlotKey()
	if editor == nil || !editor.Valid() || b.display == nil || f.slot != b.frame.Peek().slot {
		// The incoming editor publishes its own selection. Do not query a
		// provider against the outgoing caret while the editor is changing.
		f.o.Completion.Query = nil
		return false
	}
	if state.ed.hasPendingSel && editor.Composing() {
		end, _ := editor.TextSelection()
		editor.ReplaceText(end, end, "")
	}
	if state.ed.pendingHistory {
		state.ed.pendingHistory = false
		if b.nativeText != state.ed.editorText {
			editor.ReplaceText(0, math.MaxInt, state.ed.editorText)
		}
	}
	if b.nativeText != state.ed.editorText {
		state.clearRedoRefArchive()
	}
	b.nativeText = state.ed.editorText
	b.display.Set(b.nativeText)
	b.focusPendingEditor(editor)
	start, end := editor.TextSelection()
	proj := state.ed.pillProj
	if state.ed.hasPendingSel {
		start, end = proj.CanonSelectionToDisplay(state.ed.pendingSelStart, state.ed.pendingSelEnd, state.ed.refs)
		lo, hi := start, end
		selectText := func() { editor.SetTextSelection(lo, hi) }
		selectText()
		if a, z := editor.TextSelection(); a != min(lo, hi) || z != max(lo, hi) {
			b.syncSelection = selectText
			ui.Current().Post(func() {
				if editor.Valid() && b.editor == editor && b.current() && b.syncSelection != nil {
					apply := b.syncSelection
					b.syncSelection = nil
					apply()
				}
			})
		}
		state.ed.hasPendingSel = false
	} else if !editor.Composing() && proj.HasPads {
		lo, hi := start, end
		if state.ed.selecting && lo != hi {
			// TextSelection sorts the endpoints. The one that did not move
			// is the anchor, including after the caret crosses it.
			oldLo, oldHi := state.ed.selectionStart, state.ed.selectionEnd
			prior := oldHi
			if hi == oldHi || hi == oldLo {
				start, end = hi, lo
			}
			if start == oldHi {
				prior = oldLo
			}
			end = proj.StepOverSyntheticStop(end, end-prior)
			a, z := proj.DisplayToCanon(start), proj.DisplayToCanon(end)
			for _, ref := range state.ed.refs {
				a = snapRefEdge(ref, a, a < z)
				z = snapRefEdge(ref, z, end < prior)
			}
			start, end = proj.CanonSelectionToDisplay(a, z, state.ed.refs)
		} else if lo == hi && proj.IsSyntheticStop(end) {
			dir := end - state.ed.lastDispCaret
			if dir > 1 || dir < -1 || state.ed.lastDispCaret < 0 {
				dir = 0
			}
			end = proj.StepOverSyntheticStop(end, dir)
			start = end
		}
		// Writing an unchanged selection resets the native vertical goal.
		if min(start, end) != lo || max(start, end) != hi {
			editor.SetTextSelection(start, end)
		}
	}
	state.ed.selecting = false
	state.ed.lastDispCaret = end
	start, end = proj.DisplaySelectionToCanon(min(start, end), max(start, end))
	state.ed.lastSelStart, state.ed.lastSelEnd = start, end
	active := ui.Current().WindowActive().Peek()
	f.focused = editor.Focused() && active
	chooser := state.comp.chooserKind != "" && active && (f.focused || state.comp.chooserFilterInput.Focused() || !state.comp.chooserAutoFocused)
	if f.focused && !editor.Composing() && !o.disabled && !o.readOnly {
		f.armed = selectedTrackedRefIndex(state.ed.refs, start, end)
		if f.armed < 0 && o.verbatimWrap {
			f.armedSpan = selectedVerbatimSpanIndex(proj.Spans, start, end)
		}
	}
	return f.focused || chooser
}

func (s *State) preserveSelection() {
	if !s.closed && s.ed.readSelection != nil {
		s.restoreSelection(s.draftSelection())
	}
}

func (s *State) draftSelection() composercore.DraftSelection {
	// A host edit may have reconciled the references already, while the
	// native selection still indexes the previous display.
	if s.Text != s.ed.lastText || !s.ed.hasPendingSel && s.ed.pillProj.Canonical != s.Text {
		return composercore.DraftSelection{}
	}
	return s.nativeSelection(s.TextSelection())
}

func (s *State) nativeSelection(start, end int) composercore.DraftSelection {
	// Native bounds cannot describe the holes in a visual selection.
	// Restoring them as a single range could delete unselected text.
	if start != end && selectedTrackedRefIndex(s.ed.refs, start, end) < 0 && selectedVerbatimSpanIndex(s.ed.pillProj.Spans, start, end) < 0 {
		for _, r := range s.Text {
			prop, _ := bidi.LookupRune(r)
			if prop.Class() == bidi.R || prop.Class() == bidi.AL {
				start = end
				break
			}
		}
	}
	return composercore.DraftSelection{Start: start, End: end, Known: true}
}

func (s *State) restoreSelection(sel composercore.DraftSelection) {
	if sel.Known {
		s.setPendingSelection(sel.Start, sel.End)
	}
}

func (state *State) applyPendingSelection(editor *ui.TextAreaElement) {
	if state.ed.hasPendingSel {
		s0, s1 := state.ed.pillProj.CanonSelectionToDisplay(state.ed.pendingSelStart, state.ed.pendingSelEnd, state.ed.refs)
		editor.SetTextSelection(s0, s1)
		if a, z := editor.TextSelection(); a == min(s0, s1) && z == max(s0, s1) {
			state.ed.hasPendingSel = false
		}
	}
}

func (b *composerBinding) mountEditor(wrap ui.Element, slot string, fill func() bool) {
	state := b.state
	view := func() *composerFrame { return b.frame.Get() }
	svc := ui.Current()
	initial := state.ed.editorText
	// A host may replace the draft and insert a label before the next
	// frame. Seed the incoming native undo stack with that draft's prose.
	if state.ed.pendingHistory && len(state.ed.refArchive) > 0 {
		entry := &state.ed.refArchive[len(state.ed.refArchive)-1]
		// A same-batch replacement has not yet projected its references.
		entry.display = state.projectPills(entry.text, entry.refs, b.frame.Peek().o).Display
		initial = entry.display
	}
	display := ui.NewSignal(initial).OwnedWrite()
	lo, hi := b.liveLineBounds()
	labelProp := b.o.Label
	placeholderProp := b.o.Placeholder
	editor := textarea.TextArea(display, textarea.Options{
		Label: func() string {
			if v := prop.ReadText(labelProp); v != "" {
				return v
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(svc), "composerLabel", nil)
		},
		Placeholder: func() string {
			if v := prop.ReadText(placeholderProp); v != "" {
				return v
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(svc), "composerPlaceholder", nil)
		},
		MinLines:   lo,
		MaxLines:   hi,
		ReadOnly:   func() bool { return view().o.readOnly || view().o.disabled },
		Borderless: true,
	})
	// DynamicOn builds the replacement before retiring the old editor.
	// Stop its caret while the handle is still valid, even when the new
	// editor starts read-only and never starts its own blink timer.
	if old := b.editor; old != nil && old.Valid() {
		// Transfer only focus the outgoing editor still owns after host callbacks.
		state.ed.pendingFocusEditor = state.ed.pendingFocusEditor || old.Focused()
		old.ReadOnly(true)
	}
	b.editor = editor
	b.display = display
	if state.ed.pendingHistory {
		state.ed.pendingHistory = false
		editor.ReplaceText(0, math.MaxInt, state.ed.editorText)
	}
	b.nativeText = display.Peek()
	applyLines := func(minL, maxL int) {
		if editor.Valid() && b.editor == editor {
			editor.Lines(minL, maxL)
			if b.hintWidth != nil {
				state.Refresh()
			}
		}
	}
	state.ed.applyLineBounds = applyLines
	ui.Watch(display.Get, func(value, _ string) {
		if editor.Valid() && b.editor == editor && value != b.nativeText && b.current() {
			state.Refresh()
		}
		if apply := b.syncSelection; apply != nil && editor.Valid() && b.editor == editor && value == b.nativeText {
			b.syncSelection = nil
			apply()
		}
	})
	state.ed.editorHandle = editor.Element
	state.ed.readSelection = func() (int, int) {
		// The native range is still readable during cleanup after the element
		// stops accepting input. Programmatic selection changes emit no signal.
		if b.editor != editor {
			return state.ed.lastSelStart, state.ed.lastSelEnd
		}
		a, z := editor.TextSelection()
		return state.ed.pillProj.DisplaySelectionToCanon(min(a, z), max(a, z))
	}
	editor.Key(slot).Style(s.Dynamic(func() s.Attr {
		f := view()
		grow := float32(0)
		if fill() {
			grow = 1
		}
		return s.Of(s.Grow(grow), s.PaddingEnd(f.clearance), s.TextColor(f.tok.Text.Primary), s.PlaceholderColor(f.tok.Text.Muted), s.SelectionColor(f.tok.Selection.TextSurface))
	}))
	if b.hintWidth != nil {
		// A centered caption can extend into the card padding.
		editor.Style(s.HitSlopEnd(b.hintOutset))
	}
	lines := editor.TrackLines()
	b.trackScrollbar(editor, lines)
	editor.TextRanges(func() []ui.TextRange { return state.cachedHighlightRanges(view().palette) })
	// Losing input can commit an in-flight composition. The final edit
	// still belongs to this draft even after the host stops new actions.
	ownsDraft := func() bool {
		return b.current() && b.editor == editor && editor.Valid() && slot == state.editorSlotKey()
	}
	live := func() bool { return ownsDraft() && !b.gate.Blocked() }
	ui.OnCleanup(func() {
		editor.OnTextKey(nil)
		if b.editor == editor {
			if state.ed.editorHandle == editor.Element {
				if slot == state.editorSlotKey() {
					state.preserveSelection()
				}
				state.ed.applyLineBounds = nil
				state.ed.readSelection = nil
			}
			b.editor = nil
			b.display = nil
			b.syncSelection = nil
		}
	})
	// MyGo runs OnChange synchronously after moving the caret. Capture the
	// selection first so a replacement cannot look like a shorter insertion.
	var before editorSelection
	var pending folderEdit
	var suppressPillHover func()
	var restoreCopySelection func()
	hub := overlay.NewInputHub()
	mount.ObserveInput(wrap, func(ev ui.InputEvent) { hub.Dispatch(ev) })
	// Native commands cancel our preedit even when compose and command
	// arrive before a frame can publish the intermediate marked range.
	source := overlay.TrackEditSourceOn(editor.Element, hub, func(ev ui.InputEvent, _ bool, direct bool) {
		// Flushing a pending draft below can move this key to a new editor.
		if ev.Kind == ui.InputKeyDown {
			b.keyRepeated = ev.Repeat
		}
		if restoreCopySelection != nil {
			restoreCopySelection()
			restoreCopySelection = nil
		}
		// Let a reentrant attachment callback intercept its pending action
		// before publishing the replacement to the native buffer.
		edit := ev.Kind == ui.InputText || ev.Kind == ui.InputCompose || ev.Kind == ui.InputCommand ||
			(ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputKeyUp) && !state.ed.interceptAction
			// A deletion still targets the old selection. Only incoming text
		// should carry over to a direct replacement by the host.
		incoming := ev.Kind == ui.InputText || ev.Kind == ui.InputCompose || ev.Kind == ui.InputCommand && (ev.Text == "paste" || ev.Text == "pasteAndMatchStyle") ||
			ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyV || ev.Key == ui.KeyInsert || ev.Key == ui.KeyEnter)
		publish := state.ed.keyTextPending || state.ed.hasPendingSel
		if state.Text != state.ed.lastText {
			publish = incoming
		}
		if edit && publish && editor.Focused() {
			if !b.inputEnabled() {
				return
			}
			if editor != b.editor {
				if b.current() && b.editor != nil {
					b.editor.Focus()
					state.applyPendingSelection(b.editor)
				}
				return
			}
		}
		before = editorSelection{}
		switch ev.Kind {
		case ui.InputText:
			before.start, before.end = editor.TextSelection()
			before.known = true
			pending = folderEdit{}
			if direct {
				pending = b.frame.Peek().session.folderEditForTyping(state, b.o.Completion.DisableFolderDrillDown)
			}
		case ui.InputCompose, ui.InputCommand:
			if ev.Kind == ui.InputCommand {
				before.redo = ev.Text == "redo"
				before.history = ev.Text == "undo" || before.redo
				at, end := editor.TextSelection()
				editor.ReplaceText(at, at, "")
				if live() && at < end && selectionHasPads(state.ed.pillProj, at, end) && (ev.Text == "copy" || ev.Text == "cut") {
					restoreCopySelection = b.menuClipboard(editor, ev.Text, at, end)
					if restoreCopySelection != nil {
						svc.Post(func() {
							if restoreCopySelection != nil {
								restoreCopySelection()
								restoreCopySelection = nil
							}
						})
					}
				}
			}
			pending = folderEdit{}
		case ui.InputKeyDown:
			before.redo = ev.Key == ui.KeyZ && ev.Mods == ui.Cmd|ui.Shift || ev.Key == ui.KeyY && ev.Mods == ui.Ctrl
			before.history = before.redo || ev.Key == ui.KeyZ && ev.Mods == ui.Cmd
			if suppressPillHover != nil {
				suppressPillHover()
			} else {
				state.ed.inlinePills.suppressHover()
			}
		case ui.InputPointerUp:
			state.Refresh()
		}
		if ev.Kind == ui.InputCompose || ev.Kind == ui.InputCommand {
			state.Refresh()
		}
	})
	editor.OnChange(func() {
		if !ownsDraft() || readers.PeekBool(b.o.ReadOnly) {
			if b.current() && b.editor == editor {
				display.Set(b.nativeText)
			}
			return
		}
		o := b.peekOptions()
		state.clearDraftPreviewImmediate()
		state.ed.editorText = display.Peek()
		b.nativeText = display.Peek()
		selection := before
		before = editorSelection{}
		edit := pending
		pending = folderEdit{}
		if source.ConsumeDirectChar() && edit.before != "" {
			edit.drillOnChange(editor, state, o)
		}
		start, end := editor.TextSelection()
		if selection.history {
			start, end = -1, -1
		}
		syncCanonicalEdit(state, resolveAttachmentFiles(state, o.Attachments, o.attEnabled), o, selection, start, end)
		if !b.current() || editor != b.editor || slot != state.editorSlotKey() {
			return
		}
		if (!state.ed.pillProjValid || state.ed.editorText != b.nativeText || state.ed.pillProj.Display != b.nativeText) && editor.Valid() {
			proj := syncDisplayProjection(state, o)
			if proj.Display != b.nativeText {
				state.clearRedoRefArchive()
				b.nativeText = proj.Display
				display.Set(b.nativeText)
				state.ed.keyTextPending = true
			}
			state.applyPendingSelection(editor)
		}
		if selection.history && !selection.redo && editor.Valid() {
			state.disarmRestoredAttachment(editor)
		}
		state.Refresh()
	})
	pasteFiles := func(o resolvedOptions, start, end int) bool {
		if !o.attEnabled || o.disabled || o.readOnly {
			return false
		}
		files := resolveAttachmentFiles(state, o.Attachments, o.attEnabled)
		return b.pasteAttachments(svc, files, start, end)
	}
	submitText := func(text string, mode *SendMode) bool { return b.submit(text, mode) }
	editor.OnTextKey(func(k ui.TextKey) bool {
		if !b.enabled() {
			return true
		}
		if source.Preedit().Composing(k) || editor.Composing() {
			return k.Key == ui.KeyTab && (k.Mods == 0 || k.Mods == ui.Shift)
		}
		if (k.Key == ui.KeyDown || k.Key == ui.KeyUp) && !state.ed.interceptAction && slot == state.editorSlotKey() && !readers.PeekBool(b.o.ReadOnly) && liveCanonicalKeyText(k, state) == state.Text {
			if session := b.frame.Peek().session; session.caretAtTrigger(state) && session.moveRow(k, state) {
				return true
			}
		}
		defer state.Refresh()
		o := b.peekOptions()
		if o.readOnly && k.Key == ui.KeyEnter {
			return true
		}
		if state.ed.interceptAction {
			state.ed.interceptAction = false
			commitCanonicalKeyText(k, state, o)
			return true
		}
		state.ed.selecting = false
		switch k.Key {
		case ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyDown, ui.KeyUp, ui.KeyPageDown, ui.KeyPageUp:
			if k.Mods&ui.Shift != 0 {
				state.ed.selecting = true
				state.ed.selectionStart, state.ed.selectionEnd = editor.TextSelection()
			}
		}
		now := svc.Now()
		if slot != state.editorSlotKey() {
			commitCanonicalKeyText(k, state, o)
			if !handleSubmitKey(k, b.keyRepeated, state, o, submitText) {
				handleDraftBoxKey(k, now, state, o)
			}
			return true
		}
		files := resolveAttachmentFiles(state, o.Attachments, o.attEnabled)
		lo, hi := editor.TextSelection()
		start, end := state.ed.pillProj.DisplaySelectionToCanon(lo, hi)
		if b.copyPillSelection(k, svc.WriteClipboard, editor, lo, hi) {
			return true
		}
		if isPasteKey(k) && pasteFiles(o, start, end) {
			return true
		}
		var tab folderEdit
		if handleCompletionKey(k, state, o, b.frame.Peek().session, &tab) {
			if tab.owner != nil {
				svc.Post(func() {
					if live() {
						tab.applyTab(editor, state, b.peekOptions())
						state.Refresh()
					}
				})
			}
			return true
		}
		if handleAtomicRefDeleteKey(k, editor, state, files, o, start, end) {
			return true
		}
		if handleAtomicVerbatimDeleteKey(k, editor, state, files, o, start, end) {
			return true
		}
		if handleSyntheticOuterPadDeleteKey(k, editor, state, files, o, lo, hi, start, end) {
			return true
		}
		handled := handleTextKey(k, b.keyRepeated, now, state, o, files, start, end, submitText)
		if !handled && k.Key == ui.KeyEnter && k.Mods&^ui.Shift == 0 {
			before = editorSelection{start: lo, end: hi, known: true}
		}
		return handled
	})
	editor.OnPaste(func(text string) bool {
		if !live() {
			return true
		}
		o := b.peekOptions()
		lo, hi := editor.TextSelection()
		start, end := state.ed.pillProj.DisplaySelectionToCanon(lo, hi)
		defer state.Refresh()
		if handleEditorPaste(text, state, o, start, end, pasteFiles) {
			return true
		}
		before = editorSelection{start: lo, end: hi, known: true}
		return false
	})
	editor.ContextMenu(func(m *ui.Menu) {
		if !live() {
			return
		}
		openSlot := state.editorSlotKey()
		openDraftRev := state.ed.draftRevision
		openText := state.Text
		openRO := readers.PeekBool(b.o.ReadOnly)
		dispSelStart, dispSelEnd := editor.TextSelection()
		hasSel := dispSelStart < dispSelEnd
		sameSession := func() bool {
			return live() && b.inputEnabled() && state.editorSlotKey() == openSlot &&
				state.ed.draftRevision == openDraftRev && state.Text == openText
		}
		if !openRO {
			m.Item(i18n.Text("composerMenuCut", nil)).Disabled(!hasSel).OnClick(func() {
				if !sameSession() || readers.PeekBool(b.o.ReadOnly) {
					return
				}
				lo, hi := editor.TextSelection()
				if lo >= hi {
					return
				}
				svc.WriteClipboard(state.ed.pillProj.SliceCanonical(lo, hi))
				b.cut(editor, lo, hi)
			})
		}
		m.Item(i18n.Text("composerMenuCopy", nil)).Disabled(!hasSel).OnClick(func() {
			if !sameSession() {
				return
			}
			lo, hi := editor.TextSelection()
			if lo >= hi {
				return
			}
			svc.WriteClipboard(state.ed.pillProj.SliceCanonical(lo, hi))
		})
		if !openRO {
			m.Item(i18n.Text("composerMenuPaste", nil)).OnClick(func() {
				if !sameSession() || readers.PeekBool(b.o.ReadOnly) {
					return
				}
				o := b.peekOptions()
				files := resolveAttachmentFiles(state, o.Attachments, o.attEnabled)
				lo, hi := editor.TextSelection()
				selStart, selEnd := state.ed.pillProj.DisplaySelectionToCanon(lo, hi)
				clip := svc.Clipboard().Text()
				if !o.attEnabled || !handleEditorPaste(clip, state, o, selStart, selEnd, pasteFiles) {
					if clip != "" {
						before = editorSelection{start: lo, end: hi, known: true}
						editor.ReplaceText(lo, hi, clip)
						before = editorSelection{}
						syncCanonicalFromEditor(state, files, o)
						state.Refresh()
					}
				}
			})
		}
		m.Separator()
		m.Item(i18n.Text("composerMenuSelectAll", nil)).Disabled(state.ed.editorText == "").OnClick(func() {
			if !sameSession() || state.ed.editorText == "" {
				return
			}
			editor.SetTextSelection(0, utf8.RuneCountInString(state.ed.editorText))
		})
	})

	suppressPillHover = b.pills(wrap, editor, lines)
	state.applyPendingSelection(editor)
	if fn := b.o.OnEditor; fn != nil {
		fn(editor)
	}
	b.focusPendingEditor(editor)
	editor.OnFocus(func(bool) {
		if b.current() && editor == b.editor {
			state.Refresh()
		}
	})
	svc.Post(func() {
		if editor.Valid() && b.current() {
			state.Refresh()
		}
	})
}

// Check ownership after host callbacks, including those installing the editor.
func (b *composerBinding) focusPendingEditor(editor *ui.TextAreaElement) {
	if !b.state.ed.pendingFocusEditor || !b.current() || b.editor != editor || !editor.Valid() {
		return
	}
	b.state.ed.pendingFocusEditor = false
	if !b.gate.Blocked() && (ui.Untrack(b.gate.Host.FocusWithin) || !b.ctx.FocusInOverlay() && !ui.Untrack(b.ctx.Root().FocusWithin)) {
		editor.Focus()
	}
}

func (b *composerBinding) cut(editor *ui.TextAreaElement, lo, hi int) {
	st := b.state
	editor.ReplaceText(lo, hi, "")
	st.ed.editorText = b.display.Peek()
	st.Refresh()
}
