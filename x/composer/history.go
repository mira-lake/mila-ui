package composer

import (
	"slices"
	"sort"
	"weak"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

// Match the native editor history depth.
const maxRefArchiveEntries = 200

type refArchiveEntry struct {
	materials materialHistory
	redo      bool
	text      string
	display   string
	refs      []composercore.TrackedRef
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
	if s == nil {
		return
	}
	if display == "" {
		display = text
	}
	entry := refArchiveEntry{
		redo:    redo,
		text:    text,
		display: display,
		refs:    composercore.CloneTrackedRefs(refs),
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
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		entry := s.ed.refArchive[i]
		if entry.redo != redo {
			continue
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
