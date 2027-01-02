package composer

import (
	"slices"
	"sort"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

// Match the native editor history depth.
const maxRefArchiveEntries = 200

const (
	burstNone uint8 = iota
	burstTyping
	burstDeleting
)

type refArchiveEntry struct {
	materials   materialHistory
	redo        bool
	sameDisplay bool
	pendingSync bool
	text        string
	display     string
	refs        []composercore.TrackedRef
}

// editBurst mirrors the native editor's active coalescing run so edits that
// merge into one native undo step archive at most one entry—always pointing to
// the reachable start of that native undo step—never an unreachable intermediate.
type editBurst struct {
	active      bool
	archived    bool
	kind        uint8
	at          int
	when        time.Time
	text        string
	display     string
	lastDisplay string
	proj        composercore.PillProjection
	refs        []composercore.TrackedRef
}

func (b editBurst) continues(prevDisplay string, before editorSelection, now time.Time) bool {
	if !b.active || before.history || before.burstKind == burstNone || before.burstKind != b.kind {
		return false
	}
	if !before.burstSelKnown || before.burstStart != before.burstEnd || before.burstStart != b.at {
		return false
	}
	return b.lastDisplay == prevDisplay && now.Sub(b.when) < time.Second
}

func (b *editBurst) record(
	coalesced, archived bool,
	prevProj composercore.PillProjection,
	beforeRefs []composercore.TrackedRef,
	before editorSelection,
	rawDisplay string,
	start, end int,
	now time.Time,
) {
	if before.history || before.burstKind == burstNone || start != end {
		*b = editBurst{}
		return
	}
	if coalesced {
		b.archived = b.archived || archived
		b.at = end
		b.when = now
		b.lastDisplay = rawDisplay
		return
	}
	*b = editBurst{
		active:      true,
		archived:    archived,
		kind:        before.burstKind,
		at:          end,
		when:        now,
		text:        prevProj.Canonical,
		display:     prevProj.Display,
		lastDisplay: rawDisplay,
		proj:        prevProj,
		refs:        composercore.CloneTrackedRefs(beforeRefs),
	}
}

func isMoveBurstBreakKey(key ui.Key, mods ui.Modifiers, nativeText string) bool {
	mac := ui.Cmd == ui.Super
	base := mods &^ ui.Shift
	if mac && base == ui.Ctrl {
		switch key {
		case ui.KeyB, ui.KeyF, ui.KeyP, ui.KeyN, ui.KeyA, ui.KeyE:
			return true
		}
		return false
	}
	word := ui.Ctrl
	if mac {
		word = ui.Alt
	}
	switch key {
	case ui.KeyLeft, ui.KeyRight:
		return base == 0 || base == word || mac && base == ui.Super
	case ui.KeyHome, ui.KeyEnd:
		return base == 0 || base == ui.Ctrl
	case ui.KeyUp, ui.KeyDown:
		return base == 0 || base == word || mac && base == ui.Super
	case ui.KeyPageUp, ui.KeyPageDown:
		return base == 0 || mac && base == ui.Alt
	case ui.KeyA:
		return mods == ui.Cmd && nativeText != ""
	}
	return false
}

func primaryPointerHitsEditor(wrap ui.Element, editor *ui.TextAreaElement, ev ui.InputEvent) bool {
	if ev.Button != 0 || !wrap.Valid() || editor == nil || !editor.Valid() {
		return false
	}
	edBox := editor.LayoutBounds()
	if edBox.W <= 0 || edBox.H <= 0 {
		return true
	}
	wrapBox := wrap.LayoutBounds()
	wx, wy := wrapBox.X+ev.X, wrapBox.Y+ev.Y
	return wx >= edBox.X && wx < edBox.X+edBox.W && wy >= edBox.Y && wy < edBox.Y+edBox.H
}

func isDeleteBurstKey(ev ui.InputEvent, selStart, selEnd int) bool {
	mac := ui.Cmd == ui.Super
	shift := ev.Mods&ui.Shift != 0
	mods := ev.Mods &^ ui.Shift
	if mac && mods == ui.Ctrl {
		switch ev.Key {
		case ui.KeyH, ui.KeyD, ui.KeyK:
			return true
		}
		return false
	}
	word := ui.Ctrl
	if mac {
		word = ui.Alt
	}
	switch ev.Key {
	case ui.KeyBackspace:
		return mods == 0 || mods == word || mac && mods == ui.Super
	case ui.KeyDelete:
		if !mac && shift && ev.Mods == ui.Shift && selStart != selEnd {
			return false
		}
		return mods == 0 || mods == word
	}
	return false
}

func isUndoKey(ev ui.InputEvent) bool {
	return ev.Key == ui.KeyZ && ev.Mods == ui.Cmd
}

func isRedoKey(ev ui.InputEvent) bool {
	return ev.Key == ui.KeyZ && ev.Mods == ui.Cmd|ui.Shift ||
		ui.Cmd != ui.Super && ev.Key == ui.KeyY && ev.Mods == ui.Ctrl
}

type snippetUndo struct {
	index int
	value PastedSnippet
}

type cardUndo struct {
	value    QueuedAttachment
	index    int
	excluded bool
}

type materialHistory struct {
	card     *cardUndo
	source   weak.Pointer[dropzone.State]
	hadFiles bool
	epoch    uint64
	files    []dropzonecore.HistoryItem
	// Editing a label alone leaves its file in place in both directions.
	labelOnlyIDs []string
	snippets     []snippetUndo
}

// A host-driven display write joins the previous native edit. Mark user
// replacements for ReplaceText and capture only the rows they displaced.
func (s *State) recordMaterialEdit(text, display string, refs []composercore.TrackedRef, labelOnlyIDs ...string) {
	if text == s.Text || !s.ed.editorHandle.Valid() {
		return
	}
	s.clearRedoRefArchive()
	// Only one ReplaceText reaches the native editor per frame. Collect
	// further removals against the original references, in their old order.
	if s.ed.pendingHistory && len(s.ed.refArchive) > 0 {
		entry := &s.ed.refArchive[len(s.ed.refArchive)-1]
		entry.materials.labelOnlyIDs = append(entry.materials.labelOnlyIDs, labelOnlyIDs...)
		entry.materials.capture(s, entry.refs)
		s.trimHistoryData()
		return
	}
	s.archiveRefsSnapshot(text, display, refs, false, labelOnlyIDs...)
	s.ed.pendingHistory = true
}

func (h *materialHistory) capture(s *State, refs []composercore.TrackedRef) {
	files := s.anchorFiles()
	if h.source.Value() == nil && s.currentFileSelection(files) {
		h.source = weak.Make(files)
		h.epoch = files.Epoch()
		h.hadFiles = files.Len() > 0
	}
	seen := map[string]bool{}
	oldFiles, oldSnippets := h.files, h.snippets
	for _, f := range oldFiles {
		seen[f.Entry.ID] = true
	}
	for _, sn := range oldSnippets {
		seen[sn.value.ID] = true
	}
	for _, ref := range collectDroppedAttachmentRefs(refs, s.ed.refs) {
		if seen[ref.ID] {
			continue
		}
		seen[ref.ID] = true
		if anchorFromRef(ref).Category == "paste" {
			for i, sn := range s.att.pastedSnippets {
				if sn.ID == ref.ID {
					for _, old := range oldSnippets {
						if old.index <= i {
							i++
						}
					}
					h.snippets = append(h.snippets, snippetUndo{i, sn})
					break
				}
			}
		} else if h.sameSource(files) && !slices.Contains(h.labelOnlyIDs, ref.ID) {
			if item, ok := dropzonecore.CaptureHistoryItem(files, ref.ID); ok {
				for _, old := range oldFiles {
					if old.Index <= item.Index {
						item.Index++
					}
				}
				h.files = append(h.files, item)
			}
		}
	}
	if len(h.files) > 1 {
		sort.Slice(h.files, func(i, j int) bool { return h.files[i].Index < h.files[j].Index })
	}
	if len(h.snippets) > 1 {
		sort.Slice(h.snippets, func(i, j int) bool { return h.snippets[i].index < h.snippets[j].index })
	}
}

func (s *State) trimHistoryData() {
	const budget = 64 << 20
	left := budget
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		h := &s.ed.refArchive[i].materials
		kept := h.files[:0]
		for _, file := range h.files {
			n := len(file.Entry.Data)
			if n <= left {
				left -= n
				kept = append(kept, file)
			}
		}
		clear(h.files[len(kept):])
		h.files = kept
	}
}

func (h materialHistory) sameSource(files *dropzone.State) bool {
	return files != nil && files == h.source.Value() && files.Epoch() == h.epoch && !files.Closed()
}

// The editor has already restored the text. Restore missing rows on their
// original selection only, then strip any tokens that cannot be backed.
func (s *State) restoreMaterials(h materialHistory, files *dropzone.State, o resolvedOptions, dropped ...composercore.TrackedRef) bool {
	rev := s.ed.draftRevision
	enabled := files != nil
	if !enabled {
		files = s.anchorFiles()
	}
	current := s.currentFileSelection(files) && (!s.HasActiveCheckout() || s.checkoutFilesAvailable())
	same := current && h.sameSource(files)
	changed := h.card != nil
	var remove []string
	for _, ref := range dropped {
		delete(s.att.attachmentAnchors, ref.ID)
		if anchorFromRef(ref).Category == "paste" {
			changed = s.RemovePastedSnippet(ref.ID) || changed
		} else if same && !slices.Contains(h.labelOnlyIDs, ref.ID) {
			if s.att.viewerFiles == files && s.att.viewerRequest.Origin.Item == ref.ID {
				s.invalidateAttachmentViewer()
			}
			remove = append(remove, ref.ID)
		}
	}
	for _, sn := range h.snippets {
		if !s.hasBackingAnchorTarget(files, sn.value.ID, "paste") {
			s.att.pastedSnippets = slices.Insert(s.att.pastedSnippets, min(sn.index, len(s.att.pastedSnippets)), sn.value)
			changed = true
		}
	}
	var invalid map[string]bool
	for _, item := range h.files {
		if files.HasItem(item.Entry.ID) {
			if invalid == nil {
				invalid = make(map[string]bool)
			}
			invalid[item.Entry.ID] = true
		}
	}
	var publish func()
	if !enabled || !same {
		h.files = nil
	}
	if len(remove) > 0 || len(h.files) > 0 {
		publish = dropzonecore.ApplyHistoryItems(files, weak.Make(s), remove, h.files)
		s.att.knownFileIDs = fileIDs(files)
	}
	for _, ref := range s.ed.refs {
		if ref.Trigger != composercore.TriggerAttachment {
			continue
		}
		cat := anchorFromRef(ref).Category
		lostSource := cat != "paste" && h.hadFiles && !same && s.draftCardIndex(ref.ID) < 0
		if invalid[ref.ID] || lostSource || !s.hasBackingAnchorTarget(files, ref.ID, cat) {
			if invalid == nil {
				invalid = make(map[string]bool)
			}
			invalid[ref.ID] = true
			delete(s.att.attachmentAnchors, ref.ID)
		}
	}
	if invalid != nil {
		editAttachmentAnchors(s, func(id string) bool { return invalid[id] }, "")
	}
	// Observers can read the selection before the next frame. Refresh
	// its map without rewriting the native snapshot or losing redo.
	syncDisplayProjection(s, o)
	text := s.Text
	live := func() bool { return !s.closed && s.ed.draftRevision == rev && s.Text == text }
	if publish != nil {
		publish()
		changed = !enabled
	}
	if changed && o.Attachments.OnAttachmentsChange != nil && live() {
		o.Attachments.OnAttachmentsChange()
	}
	return live()
}

func (s *State) archiveRefsSnapshot(text, display string, refs []composercore.TrackedRef, redo bool, labelOnlyIDs ...string) {
	s.archiveSnapshot(text, display, refs, redo, false, labelOnlyIDs...)
}

func (s *State) archiveSameDisplaySnapshot(text, display string, refs []composercore.TrackedRef, redo bool, labelOnlyIDs ...string) {
	s.archiveSnapshot(text, display, refs, redo, true, labelOnlyIDs...)
}

func (s *State) archiveSnapshot(text, display string, refs []composercore.TrackedRef, redo, sameDisplay bool, labelOnlyIDs ...string) {
	if s == nil {
		return
	}
	if display == "" {
		display = text
	}
	entry := refArchiveEntry{
		redo:        redo,
		sameDisplay: sameDisplay,
		text:        text,
		display:     display,
		refs:        composercore.CloneTrackedRefs(refs),
	}
	entry.materials.labelOnlyIDs = labelOnlyIDs
	entry.materials.capture(s, refs)
	if len(s.ed.refArchive) >= maxRefArchiveEntries {
		copy(s.ed.refArchive, s.ed.refArchive[1:])
		s.ed.refArchive[len(s.ed.refArchive)-1] = entry
	} else {
		s.ed.refArchive = append(s.ed.refArchive, entry)
	}
	s.trimHistoryData()
}

func (s *State) archiveChangedPills(prev, next composercore.PillProjection, refs []composercore.TrackedRef, redo bool) bool {
	if !prev.HasPads {
		return false
	}
	if prev.Display == next.Display && prev.Canonical != next.Canonical {
		s.archiveSameDisplaySnapshot(prev.Canonical, prev.Display, refs, redo)
		return true
	}
	if paddedSpansChanged(prev, next) || (prev.Display != next.Display && s.hasSameDisplayHistory(prev.Display, redo)) {
		s.archiveRefsSnapshot(prev.Canonical, prev.Display, refs, redo)
		return true
	}
	return false
}

func (s *State) archiveCoalescedPills(
	prevProj, nextProj composercore.PillProjection,
	beforeRefs []composercore.TrackedRef,
	redo, coalesced bool,
	burst *editBurst,
) bool {
	if !coalesced || burst == nil {
		return s.archiveChangedPills(prevProj, nextProj, beforeRefs, redo)
	}
	if burst.archived {
		s.syncBurstSameDisplay(burst, nextProj)
		return true
	}
	burst.archived = s.archiveChangedPills(burst.proj, nextProj, burst.refs, false)
	return burst.archived
}

func (s *State) syncBurstSameDisplay(burst *editBurst, nextProj composercore.PillProjection) {
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		entry := &s.ed.refArchive[i]
		if entry.redo {
			continue
		}
		if entry.display == burst.display && entry.text == burst.text {
			entry.sameDisplay = burst.display == nextProj.Display && burst.text != nextProj.Canonical
		}
		return
	}
}

func (s *State) archiveDroppedRefs(
	prevText, prevDisplay string,
	beforeRefs []composercore.TrackedRef,
	redo, coalesced bool,
	burst *editBurst,
) bool {
	if coalesced && burst != nil {
		if burst.archived {
			for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
				entry := &s.ed.refArchive[i]
				if entry.redo {
					continue
				}
				if entry.display == burst.display && entry.text == burst.text {
					entry.materials.capture(s, entry.refs)
					s.trimHistoryData()
					return true
				}
				break
			}
		}
		s.archiveRefsSnapshot(burst.text, burst.display, burst.refs, false)
		burst.archived = true
		return true
	}
	s.archiveRefsSnapshot(prevText, prevDisplay, beforeRefs, redo)
	return true
}

func sharedOuterPad(proj composercore.PillProjection, left, right composercore.ProjectedSpan) bool {
	return left.PillDisplayRuneEnd+1 == right.PillDisplayRuneStart && proj.IsPadAt(left.PillDisplayRuneEnd)
}

// Prose edits can shift every pill without changing any display padding.
func paddedSpansChanged(prev, next composercore.PillProjection) bool {
	j := 0
	var prevA, prevB composercore.ProjectedSpan
	hasPrev := false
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
			prev.IsPadAt(a.PillDisplayRuneEnd) != next.IsPadAt(b.PillDisplayRuneEnd) ||
			hasPrev && sharedOuterPad(prev, prevA, a) != sharedOuterPad(next, prevB, b) {
			return true
		}
		prevA, prevB, hasPrev = a, b, true
		j++
	}
	for ; j < len(next.Spans); j++ {
		if next.Spans[j].Padded {
			return true
		}
	}
	return false
}

func (s *State) restoreHistoryCard(materials *materialHistory, redo bool) {
	card := materials.card
	if card == nil || len(s.ed.refArchive) == 0 {
		return
	}
	a := card.value
	i := s.draftCardIndex(a.ID)
	switch {
	case !redo && i < 0:
		s.observeAttachmentID(a.ID)
		s.tray.draftBox.cardRevision++
		s.att.draftAttachments = slices.Insert(s.att.draftAttachments, min(card.index, len(s.att.draftAttachments)), a)
		if card.excluded {
			s.toggleDraftCard(a.ID)
		}
	case redo && i >= 0 && s.att.draftAttachments[i].Kind == a.Kind && s.att.draftAttachments[i].Name == a.Name:
		card = &cardUndo{s.att.draftAttachments[i], i, s.att.draftExcludedIDs[a.ID]}
		s.removeDraftAttachment(a.ID)
	default:
		card = nil
	}
	materials.card = card
	s.ed.refArchive[len(s.ed.refArchive)-1].materials.card = card
}

func (s *State) armSameDisplayHistory(display string, redo bool) bool {
	if s == nil || len(s.ed.refArchive) == 0 {
		return false
	}
	s.disarmSameDisplayHistory()
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		entry := &s.ed.refArchive[i]
		if entry.redo != redo {
			continue
		}
		if entry.sameDisplay && entry.display == display {
			entry.pendingSync = true
			return true
		}
		return false
	}
	return false
}

func (s *State) disarmSameDisplayHistory() {
	if s == nil {
		return
	}
	for i := range s.ed.refArchive {
		s.ed.refArchive[i].pendingSync = false
	}
}

func (s *State) flushPendingSameDisplayHistory(files *dropzone.State, o resolvedOptions) (applied, redo bool) {
	if s == nil || s.closed || o.disabled || o.readOnly {
		return false, false
	}
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		if s.ed.refArchive[i].pendingSync {
			redo = s.ed.refArchive[i].redo
			s.disarmSameDisplayHistory()
			return s.applySameDisplayHistory(files, o, redo), redo
		}
	}
	return false, false
}

func (s *State) hasSameDisplayHistory(display string, redo bool) bool {
	if s == nil || len(s.ed.refArchive) == 0 {
		return false
	}
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		entry := s.ed.refArchive[i]
		if entry.redo != redo {
			continue
		}
		return entry.sameDisplay && entry.display == display
	}
	return false
}

func (s *State) restoreSameDisplaySnapshot(rawDisplay string, redo bool) (materialHistory, bool) {
	if s == nil || len(s.ed.refArchive) == 0 {
		return materialHistory{}, false
	}
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		entry := s.ed.refArchive[i]
		if entry.redo != redo {
			continue
		}
		if !entry.sameDisplay || entry.display != rawDisplay || entry.conflictsWithSurvivors(s.Text, s.ed.refs) {
			break
		}
		s.ed.refArchive = slices.Delete(s.ed.refArchive, i, i+1)
		s.Text = entry.text
		s.ed.lastText = entry.text
		s.ed.refs = entry.refs
		ensureAttachmentAnchorsFromRefs(s, s.ed.refs)
		s.ed.pillProjValid = false
		return entry.materials, true
	}
	return materialHistory{}, false
}

func (s *State) applySameDisplayHistory(files *dropzone.State, o resolvedOptions, redo bool) bool {
	if s == nil || s.closed || s.Text != s.ed.lastText {
		return false
	}
	prevText := s.Text
	beforeRefs := s.ed.refs
	prevProj := s.ed.pillProj
	if !s.ed.pillProjValid || prevProj.Canonical != prevText {
		prevProj = displayProjection(s, o)
	}
	rawDisplay := prevProj.Display
	if s.ed.lastEditorText != rawDisplay {
		return false
	}
	materials, restored := s.restoreSameDisplaySnapshot(rawDisplay, redo)
	if !restored {
		return false
	}
	s.comp.escapedTrigger = triggerPosition{}
	s.archiveSameDisplaySnapshot(prevText, rawDisplay, beforeRefs, !redo, materials.labelOnlyIDs...)
	s.restoreHistoryCard(&materials, redo)
	dropped := collectDroppedAttachmentRefs(beforeRefs, s.ed.refs)
	if !s.restoreMaterials(materials, files, o, dropped...) {
		return true
	}
	s.notifyCurrentTextChange(prevText)
	return true
}

// Keep reference history aligned with native redo when an edit replaces the buffer.
func (s *State) clearRedoRefArchive() {
	archive := s.ed.refArchive
	kept := archive[:0]
	for _, entry := range archive {
		if !entry.redo {
			kept = append(kept, entry)
		}
	}
	clear(archive[len(kept):])
	s.ed.refArchive = kept
}

func (s *State) archivedAttachmentAnchorRestorable(ref composercore.TrackedRef, h materialHistory) bool {
	if _, ok := s.att.attachmentAnchors[ref.ID]; ok {
		return true
	}
	if anchorFromRef(ref).Category != "paste" && s.draftCardIndex(ref.ID) < 0 && h.hadFiles && !h.sameSource(s.anchorFiles()) {
		return false
	}
	cat := ref.Category
	if cat == "" {
		cat = ref.Meta["anchor_kind"]
	}
	return s.hasBackingAnchorTarget(s.anchorFiles(), ref.ID, cat)
}

// A keyboard completion can replace a selection with an identically
// spelled reference. A subsequent prose undo still owns the live identity.
func (entry refArchiveEntry) conflictsWithSurvivors(text string, refs []composercore.TrackedRef) bool {
	if len(entry.refs) == 0 || len(entry.refs) != len(refs) {
		return false
	}
	kept := composercore.ReconcileRefsAfterEdit(text, entry.text, -1, refs)
	if len(kept) != len(refs) {
		return false
	}
	for i, r := range kept {
		old := entry.refs[i]
		if r.Trigger != composercore.TriggerAttachment && r.Trigger == old.Trigger && r.ByteStart == old.ByteStart && r.Token == old.Token && (r.ID != old.ID || composercore.CanonicalFullToken(r) != composercore.CanonicalFullToken(old)) {
			return true
		}
	}
	return false
}

func (s *State) restoreArchivedDisplaySnapshot(rawDisplay string, redo bool) (materialHistory, bool) {
	if s == nil || len(s.ed.refArchive) == 0 {
		return materialHistory{}, false
	}
	prevDisplay := s.ed.pillProj.Display
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		entry := s.ed.refArchive[i]
		if entry.redo != redo {
			continue
		}
		if entry.sameDisplay {
			// A same-display edit that coalesced into the preceding native burst
			// is bypassed when native history jumps straight to an earlier display.
			if !redo && entry.display == prevDisplay && rawDisplay != prevDisplay {
				s.ed.refArchive = slices.Delete(s.ed.refArchive, i, i+1)
				continue
			}
			break
		}
		// Native typing may coalesce. A prose step must never consume a
		// deeper edit with the same short label but a different identity.
		if entry.display != rawDisplay || entry.conflictsWithSurvivors(s.Text, s.ed.refs) {
			break
		}
		// Consume only the matching side of history. Equal displays can
		// describe different references on opposite sides of the current edit.
		s.ed.refArchive = slices.Delete(s.ed.refArchive, i, i+1)
		s.Text = entry.text
		s.ed.lastText = entry.text
		s.ed.refs = entry.refs
		ensureAttachmentAnchorsFromRefs(s, s.ed.refs)
		s.ed.pillProjValid = false
		return entry.materials, true
	}
	return materialHistory{}, false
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
		// Literal text has no provenance. Only reattach backed attachment
		// anchors, preserving the identities of surviving ordinary references.
		candidates := s.ed.refs
		for _, ref := range entry.refs {
			if ref.Trigger == composercore.TriggerAttachment && s.archivedAttachmentAnchorRestorable(ref, entry.materials) {
				candidates = append(candidates, ref)
			}
		}
		if len(candidates) == len(s.ed.refs) {
			return
		}
		validated := composercore.ValidateRefs(s.Text, candidates)
		if len(validated) > len(s.ed.refs) {
			s.ed.refs = validated
			ensureAttachmentAnchorsFromRefs(s, s.ed.refs)
		}
		return
	}
}

// Unlabeled files never entered the native text buffer. Clearing them
// must leave the current caret and prose undo stack alone.
func (s *State) clearAttachmentHistory() {
	s.clearCardHistory()
	hasLabel := func(ref composercore.TrackedRef) bool { return ref.Trigger == composercore.TriggerAttachment }
	if slices.ContainsFunc(s.ed.refs, hasLabel) {
		s.retireMaterialHistory()
		return
	}
	for _, entry := range s.ed.refArchive {
		if slices.ContainsFunc(entry.refs, hasLabel) || len(entry.materials.files) != 0 || len(entry.materials.snippets) != 0 {
			s.retireMaterialHistory()
			return
		}
	}
}

func (s *State) clearCardHistory() {
	for i := range s.ed.refArchive {
		s.ed.refArchive[i].materials.card = nil
	}
}

func (s *State) releaseFileHistory() {
	for i := range s.ed.refArchive {
		s.ed.refArchive[i].materials.files = nil
	}
}

// Retire the native snapshots too. Replacing only the display signal would
// allow undo in the next draft to bring back text without its materials.
func (s *State) retireMaterialHistory() {
	s.ed.refArchive = nil
	s.ed.pendingHistory = false
	if s.ed.editorHandle.Valid() {
		s.preserveSelection()
		s.ed.keyTextPending = true
		s.ed.historyEpoch++
	}
}

// Native undo restores the selection used to confirm deletion. Leave the
// recovered attachment intact on the next keystroke.
func (s *State) disarmRestoredAttachment(editor *ui.TextAreaElement) {
	lo, hi := editor.TextSelection()
	a, z := s.ed.pillProj.DisplaySelectionToCanon(lo, hi)
	if i := selectedTrackedRefIndex(s.ed.refs, a, z); i >= 0 && s.ed.refs[i].Trigger == composercore.TriggerAttachment {
		editor.SetTextSelection(hi, hi)
	}
}
