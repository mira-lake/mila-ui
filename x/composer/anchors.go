package composer

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

type attachmentAnchor struct {
	Token    string
	Badge    string
	Category string // "image", "file", or "paste"
	Seq      int
}

type pendingFileAnchor struct {
	startRune    int
	endRune      int
	textAtPaste  string
	editSequence uint64
}

type pendingTextAnchor struct {
	token, badge string
	fileEpoch    uint64
	fileSource   weak.Pointer[dropzone.State]
	id           string
	category     string
	label        string
	pendingFileAnchor
}

// AnchorToken returns the inline draft anchor token (for example "[截图1]" or
// "[Image 1]") bound to attachment or snippet id, or "" if unanchored.
func (s *State) AnchorToken(id string) string {
	if s == nil || id == "" {
		return ""
	}
	return s.att.attachmentAnchors[id].Token
}

// AnchorBadge returns the short dock label (for example "截图1" or "Image 1")
// bound to attachment or snippet id, or "" if unanchored.
func (s *State) AnchorBadge(id string) string {
	if s == nil || id == "" {
		return ""
	}
	return s.att.attachmentAnchors[id].Badge
}

func (s *State) acceptsInsertion() bool {
	return s != nil && !s.closed && (s.mountedOptions == nil || s.canInteract != nil && s.canInteract() && !readers.PeekBool(s.mountedOptions.ReadOnly))
}

// QueueAttachmentAnchor schedules a localized inline anchor token (for example
// "[截图1]" / "[Image 1]" or "[粘贴1]" / "[Paste 1]") for attachment or snippet
// id to be inserted at the last caret position on the next update when
// AttachmentOptions.InlineAnchors is enabled. Use category "image", "file", or "paste".
// Undoing or redoing a file label leaves the selected files unchanged.
func (s *State) QueueAttachmentAnchor(id, category, label string) {
	if !s.acceptsInsertion() || id == "" {
		return
	}
	start, end := s.TextSelection()
	if start == 0 && end == 0 && s.ed.lastText == "" && s.Text != "" {
		total := utf8.RuneCountInString(s.Text)
		start, end = total, total
	}
	queuePendingTextAnchor(s, id, category, label, start, end)
	if s.deferAnchors != nil {
		s.deferAnchors()
	}
}

// InsertAttachmentAnchor inserts an inline attachment anchor token at
// [selStart, selEnd] (rune offsets; negative values append at the end of Text),
// tracks it as an atomic TriggerAttachment reference, and binds badge metadata
// for the attachment dock. Use category "image", "file", or "paste". An empty
// category defaults to "file".
// Undoing or redoing a file label leaves the selected files unchanged.
func (s *State) InsertAttachmentAnchor(id, category, label, token, badge string, selStart, selEnd int) bool {
	if !s.acceptsInsertion() || id == "" || token == "" {
		return false
	}
	// Replace can reuse a file ID before the next binding pass.
	if files := s.orch.activeFiles; category != "paste" && files != nil && !s.currentFileSelection(files) {
		selection := composercore.DraftSelection{Start: selStart, End: selEnd}
		s.bindFileSelectionAt(files, &selection)
		selStart, selEnd = selection.Start, selection.End
	}
	text, display, refs := s.Text, s.ed.pillProj.Display, s.ed.refs
	dropped := s.insertAnchors([]pendingTextAnchor{{id: id, category: category, label: label, token: token, badge: badge}}, selStart, selEnd)
	var labels []string
	if category != "paste" {
		labels = append(labels, id)
	}
	for _, ref := range dropped {
		if anchorFromRef(ref).Category != "paste" {
			labels = append(labels, ref.ID)
		}
	}
	s.recordMaterialEdit(text, display, refs, labels...)
	// Rebinding an inline label leaves independently selected files available.
	// A collapsed paste, however, must not be sent after its last token is replaced.
	changed := false
	for _, ref := range dropped {
		if anchorFromRef(ref).Category == "paste" && s.RemovePastedSnippet(ref.ID) {
			changed = true
		}
	}
	if changed && s.att.onAttachmentsChange != nil {
		s.att.onAttachmentsChange()
	}
	s.Refresh()
	return true
}

// A known selection is unambiguous even when the inserted token has
// exactly the same bytes as the previous reference.
func (s *State) insertAnchors(batch []pendingTextAnchor, selStart, selEnd int) []composercore.TrackedRef {
	if s.Text != s.ed.lastText {
		s.reconcileRefsWithCaret(-1)
	}
	total := utf8.RuneCountInString(s.Text)
	start, end := selStart, selEnd
	if start < 0 || end < 0 {
		start, end = total, total
	}
	start, end = clampRuneSelection(total, start, end)
	bStart := runeByteOffset(s.Text, start)
	bEnd := runeByteOffset(s.Text, end)
	oldText := s.Text
	anchors := make([]attachmentAnchor, len(batch))
	for i, req := range batch {
		anchors[i] = s.bindAnchor(req)
	}
	var leadSpace, trailSpace bool
	if len(anchors) > 0 {
		leadSpace, trailSpace = adjacentAnchorSpacing(oldText, bStart, bEnd, s.ed.refs, anchors[0].Category, anchors[len(anchors)-1].Category)
	}
	var draft strings.Builder
	draft.Grow(len(oldText))
	draft.WriteString(oldText[:bStart])
	caret := start
	added := make([]composercore.TrackedRef, 0, len(batch))
	for i, req := range batch {
		anchor := anchors[i]
		if i == 0 {
			if leadSpace {
				draft.WriteByte(' ')
				caret++
			}
		} else if !(anchors[i-1].Category == "paste" && anchor.Category == "paste") {
			draft.WriteByte(' ')
			caret++
		}
		meta := map[string]string{"anchor_kind": anchor.Category, "anchor_seq": strconv.Itoa(anchor.Seq)}
		if anchor.Category == "paste" {
			meta["snippet_id"] = req.id
		} else {
			meta["attachment_id"] = req.id
		}
		pos := draft.Len()
		draft.WriteString(anchor.Token)
		caret += utf8.RuneCountInString(anchor.Token)
		added = append(added, composercore.TrackedRef{
			ID: req.id, Trigger: composercore.TriggerAttachment, Category: anchor.Category,
			Token: anchor.Token, Label: req.label, Meta: meta, ByteStart: pos, ByteEnd: draft.Len(),
		})
	}
	if trailSpace {
		draft.WriteByte(' ')
	}
	draft.WriteString(oldText[bEnd:])
	before := s.ed.refs
	s.ed.refs = s.refsAfterReplacement(draft.String(), bStart, bEnd, added)
	s.Text = draft.String()
	s.ed.lastText = s.Text
	dropped := collectDroppedAttachmentRefs(before, s.ed.refs)
	for _, ref := range dropped {
		delete(s.att.attachmentAnchors, ref.ID)
	}
	s.invalidateDisplaySync()
	s.setPendingCaret(caret)
	return dropped
}

// adjacentAnchorSpacing reports whether inserting an anchor batch at [bStart, bEnd]
// requires a separating ASCII space on its leading or trailing edge so adjacent
// tracked references stay distinct and wrap cleanly between tokens without
// altering ordinary bracketed prose. Adjacent paste anchors omit this canonical
// space to preserve verbatim expansion fidelity, relying on display projection
// for visual separation and line wrapping.
func adjacentAnchorSpacing(text string, bStart, bEnd int, refs []composercore.TrackedRef, firstCategory, lastCategory string) (lead, trail bool) {
	if bStart > 0 {
		if prevR, _ := utf8.DecodeLastRuneInString(text[:bStart]); !unicode.IsSpace(prevR) {
			for _, ref := range refs {
				if ref.ByteEnd == bStart {
					lead = !(firstCategory == "paste" && isPasteAnchorRef(ref))
					break
				}
			}
		}
	}
	if bEnd < len(text) {
		if nextR, _ := utf8.DecodeRuneInString(text[bEnd:]); !unicode.IsSpace(nextR) {
			for _, ref := range refs {
				if ref.ByteStart == bEnd {
					trail = !(lastCategory == "paste" && isPasteAnchorRef(ref))
					break
				}
			}
		}
	}
	return lead, trail
}

func isPasteAnchorRef(ref composercore.TrackedRef) bool {
	return ref.Trigger == composercore.TriggerAttachment && anchorFromRef(ref).Category == "paste"
}

func (s *State) bindAnchor(req pendingTextAnchor) attachmentAnchor {
	if s.att.attachmentAnchors == nil {
		s.att.attachmentAnchors = make(map[string]attachmentAnchor)
	}
	a := s.att.attachmentAnchors[req.id]
	if req.token == "" && a.Token != "" {
		return a
	}
	a.Category = req.category
	key, seq := "composerAnchorFile", &s.att.nextFileAnchorSeq
	switch a.Category {
	case "image":
		key, seq = "composerAnchorImage", &s.att.nextImageAnchorSeq
	case "paste":
		key, seq = "composerAnchorPaste", &s.att.nextPasteAnchorSeq
	case "":
		a.Category = "file"
	}
	if a.Seq == 0 {
		*seq++
		a.Seq = *seq
	}
	a.Token, a.Badge = req.token, req.badge
	if a.Token == "" {
		args := map[string]any{"index": a.Seq}
		a.Token = i18n.Text(key, args)
		a.Badge = i18n.Text(key+"Badge", args)
	} else if a.Badge == "" {
		a.Badge = strings.TrimSuffix(strings.TrimPrefix(a.Token, "["), "]")
	}
	s.att.attachmentAnchors[req.id] = a
	return a
}

func (s *State) hasBackingAnchorTarget(files *dropzone.State, id, category string) bool {
	if s == nil || id == "" {
		return false
	}
	if category == "paste" {
		for _, sn := range s.att.pastedSnippets {
			if sn.ID == id {
				return true
			}
		}
		return false
	}
	return files.HasItem(id) || s.draftCardIndex(id) >= 0
}

func queuePendingTextAnchor(state *State, id, category, label string, selStart, selEnd int) {
	if state == nil || id == "" {
		return
	}
	state.att.pendingTextAnchors = append(state.att.pendingTextAnchors, pendingTextAnchor{
		id:                id,
		category:          category,
		label:             label,
		pendingFileAnchor: pendingFileAnchor{startRune: selStart, endRune: selEnd, textAtPaste: state.Text, editSequence: state.att.editSequence},
	})
}

func syncInlineAttachmentAnchors(
	state *State,
	files *dropzone.State,
	o resolvedOptions,
	holdAnchors bool,
	_, _ int,
) {
	if state == nil || !o.attEnabled {
		return
	}
	if !o.attInlineAnchors || o.disabled || o.readOnly {
		state.att.pendingTextAnchors = nil
		state.att.pendingFileAnchors = nil
		if len(state.att.attachmentAnchors) == 0 {
			return
		}
	} else if !holdAnchors && len(state.att.pendingTextAnchors) > 0 {
		queued := state.att.pendingTextAnchors
		state.att.pendingTextAnchors = nil
		if !state.applyPendingAnchors(state.Text, queued, files, o) {
			return
		}
	}
	if files == nil {
		return
	}
	// Only the originating batch callback can place an inline file.
	// An unrelated file addition may arrive while a paste is preparing.
	if len(state.att.pendingFileAnchors) > 0 && !state.pendingFiles(files) {
		state.att.pendingFileAnchors = nil
	}
	if !state.att.knownFilesSynced {
		state.att.knownFilesSynced = true
		state.att.knownFileIDs = fileIDs(files)
		return
	}
	if files.Len() == 0 && len(state.att.knownFileIDs) == 0 {
		return
	}
	seenKnown := 0
	files.ForEach(func(item dropzone.ItemSummary) bool {
		if _, known := state.att.knownFileIDs[item.ID]; known {
			seenKnown++
		}
		return true
	})
	if seenKnown == files.Len() && seenKnown == len(state.att.knownFileIDs) {
		return
	}
	current := fileIDs(files)
	prev := state.Text
	if seenKnown < len(state.att.knownFileIDs) {
		state.pruneFileAnchors(current, false, nil)
	}
	state.att.knownFileIDs = current
	state.notifyCurrentTextChange(prev)
}

func fileIDs(files *dropzone.State) map[string]struct{} {
	if files.Len() == 0 {
		return nil
	}
	ids := make(map[string]struct{}, files.Len())
	files.ForEach(func(item dropzone.ItemSummary) bool {
		ids[item.ID] = struct{}{}
		return true
	})
	return ids
}

// Retiring a source also cancels pending anchors for its known files.
func (s *State) pruneFileAnchors(current map[string]struct{}, retiring bool, selection *composercore.DraftSelection) {
	removed := func(id string) bool {
		_, known := s.att.knownFileIDs[id]
		_, present := current[id]
		anchor, anchored := s.att.attachmentAnchors[id]
		return known && !present && (retiring || anchored) && anchor.Category != "paste"
	}
	// A host removal bypasses the editor. Older native prose steps can
	// still contain the retired selection's padded labels.
	if rewriteAnchors(s, removed, "", selection) {
		s.retireMaterialHistory()
	}
	for id := range s.att.knownFileIDs {
		if removed(id) {
			delete(s.att.attachmentAnchors, id)
		}
	}
}

func fileAnchorRequest(item dropzone.ItemSummary, req pendingFileAnchor, files *dropzone.State) pendingTextAnchor {
	category := "file"
	if item.Category == dropzone.CategoryImage || item.Thumbnail != nil {
		category = "image"
	}
	return pendingTextAnchor{
		id: item.ID, label: item.Name, category: category,
		pendingFileAnchor: req,
		fileEpoch:         files.Epoch(), fileSource: weak.Make(files),
	}
}

// Keep a captured range on an unchanged flank. If edits overlap it,
// insert at the caret without replacing a later selection.
func (p pendingTextAnchor) placement(s *State) (int, int) {
	caret := func() (int, int) {
		_, at := s.TextSelection()
		return at, at
	}
	selected := p.startRune != p.endRune
	if p.textAtPaste == s.Text && (!selected || p.editSequence == s.att.editSequence) {
		return p.startRune, p.endRune
	}
	// Equal flanks alone cannot distinguish surviving text from a
	// replacement with the same prefix. Require a known disjoint input.
	if selected && (s.att.editSequence != p.editSequence+1 || s.att.editStart < 0) {
		return caret()
	}
	old, next := []rune(p.textAtPaste), []rune(s.Text)
	limit := min(len(old), len(next))
	prefix, suffix := 0, 0
	for prefix < limit && old[prefix] == next[prefix] {
		prefix++
	}
	// Overlapping matches can describe different surviving copies of the same text.
	for suffix < limit && old[len(old)-1-suffix] == next[len(next)-1-suffix] {
		suffix++
	}
	if prefix+suffix <= limit {
		if prefix > 0 && prefix >= p.endRune && (!selected || s.att.editStart >= p.endRune) {
			return p.startRune, p.endRune
		}
		if suffix > 0 && len(old)-suffix <= p.startRune && (!selected || s.att.editEnd <= p.startRune) {
			delta := len(next) - len(old)
			return p.startRune + delta, p.endRune + delta
		}
	}
	return caret()
}

func (s *State) applyPendingAnchors(prev string, queued []pendingTextAnchor, files *dropzone.State, o resolvedOptions) bool {
	rev := s.ed.draftRevision
	var posted string
	deferred := false
	for len(queued) > 0 {
		first := queued[0]
		batch := queued[:0]
		for len(queued) > 0 {
			req := queued[0]
			if req.pendingFileAnchor != first.pendingFileAnchor {
				break
			}
			queued = queued[1:]
			if req.fileSource != (weak.Pointer[dropzone.State]{}) {
				if req.fileSource == weak.Make(files) && req.fileEpoch == files.Epoch() && files.HasItem(req.id) {
					batch = append(batch, req)
				}
			} else if s.hasBackingAnchorTarget(files, req.id, req.category) {
				batch = append(batch, req)
			}
		}
		if len(batch) == 0 {
			continue
		}
		start, end := first.placement(s)
		before, display, refs := s.Text, s.ed.pillProj.Display, s.ed.refs
		dropped := s.insertAnchors(batch, start, end)
		var labels []string
		for _, req := range batch {
			if req.fileSource == (weak.Pointer[dropzone.State]{}) && req.category != "paste" {
				labels = append(labels, req.id)
			}
		}
		if len(labels) == len(batch) {
			// Replacing a label with another existing file edits only the text.
			kept := dropped[:0]
			for _, ref := range dropped {
				if anchorFromRef(ref).Category == "paste" {
					kept = append(kept, ref)
				} else {
					labels = append(labels, ref.ID)
				}
			}
			dropped = kept
		}
		// Reserve delivery before observers can post a save. A remount
		// requested during this flush still chooses the receiving observer.
		if !deferred && len(dropped) > 0 {
			deferred = true
			ui.Current().Post(func() {
				if posted != "" && s.ed.draftRevision == rev && s.Text == posted {
					s.notifyCurrentTextChange(prev)
				}
			})
		}
		s.recordMaterialEdit(before, display, refs, labels...)
		// Apply the same shift to delivered batches and to selections
		// still waiting for their files.
		if len(queued) > 0 || len(s.att.pendingFileAnchors) > 0 {
			delta := utf8.RuneCountInString(s.Text) - utf8.RuneCountInString(before)
			shift := func(req *pendingFileAnchor) {
				if req.textAtPaste != before {
					return
				}
				if req.startRune >= end {
					req.startRune += delta
					req.endRune += delta
				} else if req.endRune > start {
					// A prior paste already consumed this selection.
					req.startRune, req.endRune = end+delta, end+delta
				}
				req.textAtPaste = s.Text
			}
			for i := range queued {
				shift(&queued[i].pendingFileAnchor)
			}
			for _, req := range s.att.pendingFileAnchors {
				shift(req)
			}
		}
		if !removeBackingAttachmentsForDroppedAnchors(s, files, o.Attachments.OnAttachmentsChange, dropped) {
			return false
		}
	}
	if deferred {
		posted = s.Text
	} else {
		s.notifyCurrentTextChange(prev)
	}
	return !s.closed && rev == s.ed.draftRevision
}

// Hidden sources can lose files, but a replacement selection belongs to
// the host. Retire only the anchors that belonged to the previous selection.
func (s *State) pruneHiddenFileAnchors() {
	files := s.tray.draftBox.fileSource.Value()
	if !s.currentFileSelection(files) || files.Closed() {
		s.releaseFileHistory()
		if len(s.att.knownFileIDs) == 0 {
			return
		}
		s.pruneFileAnchors(nil, true, nil)
		s.att.knownFileIDs = nil
		return
	}
	for id := range s.att.knownFileIDs {
		if !files.HasItem(id) {
			current := fileIDs(files)
			s.pruneFileAnchors(current, false, nil)
			for known := range s.att.knownFileIDs {
				if _, ok := current[known]; !ok {
					delete(s.att.knownFileIDs, known)
				}
			}
			return
		}
	}
}

// Disabled file input hides the payload from SubmitEvent. Preserve the draft
// until the file is available again or the user removes its inline reference.
func (s *State) hasHiddenFileAnchor(enabled bool) bool {
	if enabled {
		return false
	}
	files := s.draftFiles()
	for _, ref := range s.ed.refs {
		_, known := s.att.knownFileIDs[ref.ID]
		if ref.Trigger == composercore.TriggerAttachment && anchorFromRef(ref).Category != "paste" && s.draftCardIndex(ref.ID) < 0 && (known || files.HasItem(ref.ID)) {
			return true
		}
	}
	return false
}

// syncActionDraft reconciles the live edit before sampling references or attachments.
// A synchronous removal callback can replace the draft and take over the action.
func (s *State) syncActionDraft(text string, files *dropzone.State) bool {
	if s.HasActiveCheckout() && !s.checkoutFilesAvailable() {
		return false
	}
	s.Text = text
	if text != s.ed.lastText && !reconcileTextAndPruneDroppedAnchors(s, files, s.att.onAttachmentsChange, -1, false) {
		return false
	}
	// A host can replace the selection and take a snapshot before the next frame.
	if s.mountedOptions != nil && !readers.PeekBool(s.mountedOptions.Attachments.Enabled) {
		s.pruneHiddenFileAnchors()
	} else if files != nil && !s.currentFileSelection(files) {
		s.bindFileSelection(files)
	}
	if s.mountedOptions != nil && s.Text != text {
		next, revision := s.Text, s.ed.draftRevision
		s.notifyCurrentTextChange(text)
		return !s.closed && s.ed.draftRevision == revision && s.Text == next && (files == nil || s.currentFileSelection(files))
	}
	return true
}

func reconcileTextAndPruneDroppedAnchors(
	state *State,
	files *dropzone.State,
	onChange func(),
	caret int,
	redo bool,
) bool {
	ok, _ := reconcileTextAndPruneDroppedAnchorsForEdit(state, files, onChange, caret, redo, false, nil)
	return ok
}

func reconcileTextAndPruneDroppedAnchorsForEdit(
	state *State,
	files *dropzone.State,
	onChange func(),
	caret int,
	redo, coalesced bool,
	burst *editBurst,
) (ok, archived bool) {
	if state == nil {
		return false, false
	}
	prevText := state.ed.lastText
	var beforeRefs []composercore.TrackedRef
	if state.Text != prevText && len(state.ed.refs) > 0 {
		// Reconciliation may return a read-only prefix slice of state.ed.refs on
		// tail edits, or allocate a new slice; archiveRefsSnapshot deep-clones if saved.
		beforeRefs = state.ed.refs
	}
	hasAttachments := false
	for _, ref := range state.ed.refs {
		if ref.Trigger == composercore.TriggerAttachment {
			hasAttachments = true
			break
		}
	}
	state.reconcileRefsWithCaret(caret)
	if len(beforeRefs) > len(state.ed.refs) {
		archived = state.archiveDroppedRefs(prevText, state.ed.pillProj.Display, beforeRefs, redo, coalesced, burst)
	}
	if state.Text != prevText {
		state.restoreArchivedRefsIfMatched()
	}
	if hasAttachments && len(beforeRefs) > 0 {
		if dropped := collectDroppedAttachmentRefs(beforeRefs, state.ed.refs); len(dropped) > 0 {
			return removeBackingAttachmentsForDroppedAnchors(state, files, onChange, dropped), archived
		}
	}
	return true, archived
}

func ensureAttachmentAnchorsFromRefs(state *State, refs []composercore.TrackedRef) {
	if state == nil {
		return
	}
	for _, ref := range refs {
		if ref.Trigger != composercore.TriggerAttachment || ref.ID == "" || ref.Token == "" {
			continue
		}
		if _, exists := state.att.attachmentAnchors[ref.ID]; exists {
			continue
		}
		if state.att.attachmentAnchors == nil {
			state.att.attachmentAnchors = make(map[string]attachmentAnchor)
		}
		state.att.attachmentAnchors[ref.ID] = anchorFromRef(ref)
	}
}

func anchorFromRef(ref composercore.TrackedRef) attachmentAnchor {
	cat := ref.Category
	if cat == "" {
		cat = ref.Meta["anchor_kind"]
	}
	if cat == "" {
		cat = "file"
	}
	seq, _ := strconv.Atoi(ref.Meta["anchor_seq"])
	return attachmentAnchor{Token: ref.Token, Badge: strings.TrimSuffix(strings.TrimPrefix(ref.Token, "["), "]"), Category: cat, Seq: seq}
}

func reconcileAttachmentAnchorsFromRefs(state *State) {
	if state == nil {
		return
	}
	var rebuilt map[string]attachmentAnchor
	for _, ref := range state.ed.refs {
		if ref.Trigger != composercore.TriggerAttachment || ref.ID == "" || ref.Token == "" {
			continue
		}
		if rebuilt == nil {
			rebuilt = make(map[string]attachmentAnchor)
		}
		if _, ok := rebuilt[ref.ID]; ok {
			continue
		}
		a := anchorFromRef(ref)
		rebuilt[ref.ID] = a
		cat, seq := a.Category, a.Seq
		switch cat {
		case "image":
			if seq > state.att.nextImageAnchorSeq {
				state.att.nextImageAnchorSeq = seq
			}
		case "paste":
			if seq > state.att.nextPasteAnchorSeq {
				state.att.nextPasteAnchorSeq = seq
			}
		default:
			if seq > state.att.nextFileAnchorSeq {
				state.att.nextFileAnchorSeq = seq
			}
		}
	}
	state.att.attachmentAnchors = rebuilt
}

func removeAllAttachmentAnchors(state *State) {
	if state != nil && len(state.ed.refs) > 0 {
		editAttachmentAnchors(state, nil, "")
	}
}

func (s *State) editAttachment(id, replacement string) bool {
	text, display, refs := s.Text, s.ed.pillProj.Display, s.ed.refs
	delete(s.att.attachmentAnchors, id)
	if !editAttachmentAnchors(s, func(candidate string) bool { return candidate == id }, replacement) {
		return false
	}
	s.recordMaterialEdit(text, display, refs)
	return true
}

func hasAttachmentAnchorForID(refs []composercore.TrackedRef, id string) bool {
	for _, ref := range refs {
		if ref.Trigger == composercore.TriggerAttachment && ref.ID == id {
			return true
		}
	}
	return false
}

func collectDroppedAttachmentRefs(before, after []composercore.TrackedRef) []composercore.TrackedRef {
	if len(before) == 0 {
		return nil
	}
	if len(before) == len(after) {
		if &before[0] == &after[0] {
			return nil
		}
		same := true
		for i := range before {
			if before[i].Trigger != after[i].Trigger || before[i].ID != after[i].ID {
				same = false
				break
			}
		}
		if same {
			return nil
		}
	}
	var surviving map[string]bool
	if len(before) > 16 && len(after) > 16 {
		surviving = make(map[string]bool, len(after))
		for i := range after {
			if after[i].Trigger == composercore.TriggerAttachment {
				surviving[after[i].ID] = true
			}
		}
	}
	var dropped []composercore.TrackedRef
	for _, ref := range before {
		if ref.Trigger != composercore.TriggerAttachment || ref.ID == "" {
			continue
		}
		if surviving != nil {
			if surviving[ref.ID] {
				continue
			}
		} else if hasAttachmentAnchorForID(after, ref.ID) {
			continue
		}
		dropped = append(dropped, ref)
	}
	return dropped
}

// Labels can point to files supplied before the first mount. Hiding
// the bar preserves that link until the source replaces its selection.
func (s *State) anchorFiles() *dropzone.State {
	if o := s.mountedOptions; o != nil && o.Attachments.Files != nil && !s.HasActiveCheckout() && s.currentFileSelection(o.Attachments.Files) {
		return o.Attachments.Files
	}
	return s.draftFiles()
}

func removeBackingAttachmentsForDroppedAnchors(
	state *State,
	files *dropzone.State,
	onChange func(),
	dropped []composercore.TrackedRef,
) bool {
	if state == nil || len(dropped) == 0 {
		return true
	}
	// Hidden files still belong to their draft when the user edits its anchors.
	if files == nil {
		files = state.anchorFiles()
	}
	// An ID only identifies a file within its original selection.
	if !state.currentFileSelection(files) || state.HasActiveCheckout() && !state.checkoutFilesAvailable() {
		files = nil
	}
	text, revision, fileEpoch := state.Text, state.ed.draftRevision, files.Epoch()
	stillCurrent := func() bool {
		return !state.closed && state.Text == text && state.ed.draftRevision == revision && files.Epoch() == fileEpoch
	}
	pasteChanged, fileChanged := false, false
	var fileIDs []string
	seen := make(map[string]struct{}, len(dropped))
	for _, ref := range dropped {
		if _, dup := seen[ref.ID]; dup {
			continue
		}
		seen[ref.ID] = struct{}{}
		delete(state.att.attachmentAnchors, ref.ID)
		if anchorFromRef(ref).Category != "paste" {
			fileIDs = append(fileIDs, ref.ID)
		} else if state.RemovePastedSnippet(ref.ID) {
			pasteChanged = true
		}
	}
	// File observers may disable attachments from inside the notification.
	forwardsChanges := files != nil && files == state.orch.activeFiles &&
		state.mountedOptions != nil && readers.PeekBool(state.mountedOptions.Attachments.Enabled)
	// Remove snippets before files so synchronous file observers see the updated draft.
	for _, id := range fileIDs {
		if state.att.viewerFiles == files && state.att.viewerRequest.Origin.Item == id {
			state.invalidateAttachmentViewer()
		}
		if files.Remove(id) {
			if !stillCurrent() {
				return false
			}
			delete(state.att.knownFileIDs, id)
			fileChanged = true
		}
	}
	if (pasteChanged || fileChanged) && !(fileChanged && forwardsChanges) && onChange != nil {
		onChange()
		return stillCurrent()
	}
	return true
}

// editAttachmentAnchors removes matching attachment occurrences, writing replacement
// at the first match. A nil match selects every attachment.
func editAttachmentAnchors(s *State, match func(string) bool, replacement string) bool {
	return rewriteAnchors(s, match, replacement, nil)
}

func rewriteAnchors(s *State, match func(string) bool, replacement string, selection *composercore.DraftSelection) bool {
	n := 0
	for _, req := range s.att.pendingTextAnchors {
		if match != nil && !match(req.id) {
			s.att.pendingTextAnchors[n] = req
			n++
		}
	}
	clear(s.att.pendingTextAnchors[n:])
	s.att.pendingTextAnchors = s.att.pendingTextAnchors[:n]
	if s.Text != s.ed.lastText {
		s.reconcileRefsWithCaret(-1)
	}
	selected := func(ref *composercore.TrackedRef) bool {
		return ref.Trigger == composercore.TriggerAttachment && (match == nil || match(ref.ID))
	}
	first, count, tokenBytes := -1, 0, 0
	for i := range s.ed.refs {
		if selected(&s.ed.refs[i]) {
			if first < 0 {
				first = i
			}
			count++
			tokenBytes += len(s.ed.refs[i].Token)
		}
	}
	if first < 0 {
		return false
	}

	text := s.Text
	var draft strings.Builder
	draft.Grow(len(text) - tokenBytes + len(replacement))
	kept := make([]composercore.TrackedRef, 0, len(s.ed.refs)-count)
	kept = append(kept, s.ed.refs[:first]...)
	pos := s.ed.refs[first].ByteStart
	draft.WriteString(text[:pos])
	caret := s.ed.refs[first].RuneStart + utf8.RuneCountInString(replacement)

	// Removing an anchor between two ASCII spaces keeps the left space.
	// Adjacent removals can expose a space farther right. Carry each pending
	// trim across deleted tokens until it meets surviving text.
	trimSpaces := 0
	// Keep both endpoints in the surviving prose when a source disappears.
	cursor := s.ed.refs[first].RuneStart
	discard := func(n int) {
		if selection != nil {
			selection.Start -= min(n, max(0, selection.Start-cursor))
			selection.End -= min(n, max(0, selection.End-cursor))
		}
	}
	writeKept := func(part string) {
		for trimSpaces > 0 && len(part) > 0 && part[0] == ' ' {
			part = part[1:]
			trimSpaces--
			discard(1)
		}
		if len(part) > 0 {
			trimSpaces = 0
			draft.WriteString(part)
			if selection != nil {
				cursor += utf8.RuneCountInString(part)
			}
		}
	}
	for i := first; i < len(s.ed.refs); i++ {
		ref := s.ed.refs[i]
		writeKept(text[pos:ref.ByteStart])
		pos = ref.ByteEnd
		if selected(&ref) {
			discard(ref.RuneEnd - ref.RuneStart)
			if i == first && replacement != "" {
				draft.WriteString(replacement)
			} else if ref.ByteStart > 0 && text[ref.ByteStart-1] == ' ' {
				trimSpaces++
			}
			continue
		}
		ref.ByteStart = draft.Len()
		writeKept(ref.Token)
		ref.ByteEnd = draft.Len()
		if ref.ByteEnd-ref.ByteStart == len(ref.Token) {
			kept = append(kept, ref)
		}
	}
	writeKept(text[pos:])

	s.Text = draft.String()
	s.ed.lastText = s.Text
	s.ed.refs = composercore.ValidateRefs(s.Text, kept)
	s.invalidateDisplaySync()
	s.setPendingCaret(caret)
	return true
}
