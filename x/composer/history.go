package composer

import (
	"slices"
	"sort"
	"weak"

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

type materialHistory struct {
	source   weak.Pointer[dropzone.State]
	hadFiles bool
	epoch    uint64
	files    []dropzonecore.HistoryItem
	snippets []snippetUndo
}

// A host-driven display write joins the previous native edit. Mark user
// replacements for ReplaceText and capture only the rows they displaced.
func (s *State) recordMaterialEdit(text, display string, refs []composercore.TrackedRef) {
	if text == s.Text || !s.ed.editorHandle.Valid() {
		return
	}
	s.clearRedoRefArchive()
	s.archiveRefsSnapshot(text, display, refs, false)
	s.ed.pendingHistory = true
}

func (s *State) captureMaterials(refs []composercore.TrackedRef) materialHistory {
	var h materialHistory
	files := s.draftFiles()
	if s.currentFileSelection(files) {
		h.source = weak.Make(files)
		h.epoch = files.Epoch()
		h.hadFiles = files.Len() > 0
	}
	seen := map[string]bool{}
	for _, ref := range collectDroppedAttachmentRefs(refs, s.ed.refs) {
		if seen[ref.ID] {
			continue
		}
		seen[ref.ID] = true
		if anchorFromRef(ref).Category == "paste" {
			for i, sn := range s.att.pastedSnippets {
				if sn.ID == ref.ID {
					h.snippets = append(h.snippets, snippetUndo{i, sn})
					break
				}
			}
		} else if files != nil && h.source.Value() == files {
			if item, ok := dropzonecore.CaptureHistoryItem(files, ref.ID); ok {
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
	return h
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
func (s *State) restoreMaterials(h materialHistory, files *dropzone.State, o resolvedOptions) bool {
	text, rev, changes := s.Text, s.ed.draftRevision, s.changes
	current := func() bool { return !s.closed && s.Text == text && s.ed.draftRevision == rev && s.changes == changes }
	changed := false
	for _, sn := range h.snippets {
		if !s.hasBackingAnchorTarget(files, sn.value.ID, "paste") {
			s.att.pastedSnippets = slices.Insert(s.att.pastedSnippets, min(sn.index, len(s.att.pastedSnippets)), sn.value)
			changed = true
		}
	}
	enabled := files != nil
	if !enabled {
		files = s.draftFiles()
	}
	same := h.sameSource(files) && s.currentFileSelection(files)
	var invalid map[string]bool
	for _, item := range h.files {
		if files.HasItem(item.Entry.ID) {
			if invalid == nil {
				invalid = make(map[string]bool)
			}
			invalid[item.Entry.ID] = true
		}
	}
	if enabled && same && len(h.files) > 0 {
		old := files.Len()
		dropzonecore.RestoreHistoryItems(files, h.files)
		if !current() {
			return false
		}
		same = h.sameSource(files)
		if same {
			s.att.knownFileIDs = fileIDs(files)
			if files.Len() > old {
				changed = false
			}
		}
	}
	if changed && o.Attachments.OnAttachmentsChange != nil {
		o.Attachments.OnAttachmentsChange()
		if !current() {
			return false
		}
	}
	for _, ref := range s.ed.refs {
		if ref.Trigger != composercore.TriggerAttachment {
			continue
		}
		cat := anchorFromRef(ref).Category
		lostSource := cat != "paste" && !same && s.draftCardIndex(ref.ID) < 0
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
	return true
}

func (s *State) archiveRefsSnapshot(text, display string, refs []composercore.TrackedRef, redo bool) {
	if s == nil {
		return
	}
	if display == "" {
		display = text
	}
	entry := refArchiveEntry{
		materials: s.captureMaterials(refs),
		redo:      redo,
		text:      text,
		display:   display,
		refs:      composercore.CloneTrackedRefs(refs),
	}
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
	if anchorFromRef(ref).Category != "paste" && s.draftCardIndex(ref.ID) < 0 && h.hadFiles && !h.sameSource(s.draftFiles()) {
		return false
	}
	cat := ref.Category
	if cat == "" {
		cat = ref.Meta["anchor_kind"]
	}
	return s.hasBackingAnchorTarget(s.draftFiles(), ref.ID, cat)
}

func (s *State) restoreArchivedDisplaySnapshot(rawDisplay string, redo bool) (materialHistory, bool) {
	if s == nil || len(s.ed.refArchive) == 0 {
		return materialHistory{}, false
	}
	for i := len(s.ed.refArchive) - 1; i >= 0; i-- {
		entry := s.ed.refArchive[i]
		if entry.redo != redo || entry.display != rawDisplay {
			continue
		}
		// Consume only the matching side of history. Equal displays can
		// describe different references on opposite sides of the current edit.
		s.ed.refArchive = slices.Delete(s.ed.refArchive, i, i+1)
		s.Text = entry.text
		s.ed.lastText = entry.text
		s.ed.refs = entry.refs
		ensureAttachmentAnchorsFromRefs(s, s.ed.refs)
		s.ed.pillProjValid = false
		s.ed.cachedMetaValid = false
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
			s.ed.cachedMetaValid = false
		}
		return
	}
}

func (s *State) retireReferencedDraft() {
	if len(s.ed.refs) > 0 || len(s.ed.refArchive) > 0 || len(s.att.pastedSnippets) > 0 || len(s.att.draftAttachments) > 0 || s.draftFiles().Len() > 0 {
		s.retireMaterialHistory()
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
		s.ed.pendingFocusEditor = s.ed.pendingFocusEditor || s.ed.editorHandle.Focused()
		s.ed.historyEpoch++
	}
}
