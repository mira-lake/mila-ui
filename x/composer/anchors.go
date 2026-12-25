package composer

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

type attachmentAnchor struct {
	Token    string
	Badge    string
	Category string // "image", "file", or "paste"
	Seq      int
}

type pendingFileAnchor struct {
	startRune   int
	endRune     int
	textAtPaste string
}

type pendingTextAnchor struct {
	id          string
	category    string
	label       string
	startRune   int
	endRune     int
	textAtPaste string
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

// QueueAttachmentAnchor schedules a localized inline anchor token (for example
// "[截图1]" / "[Image 1]" or "[粘贴1]" / "[Paste 1]") for attachment or snippet
// id to be inserted at the last caret position on the next update when
// AttachmentOptions.InlineAnchors is enabled. Use category "image", "file", or "paste".
func (s *State) QueueAttachmentAnchor(id, category, label string) {
	if s == nil || s.closed || id == "" {
		return
	}
	start, end := s.ed.lastSelStart, s.ed.lastSelEnd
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
func (s *State) InsertAttachmentAnchor(id, category, label, token, badge string, selStart, selEnd int) bool {
	if s == nil || s.closed || id == "" || token == "" {
		return false
	}
	defer s.Refresh()
	if category == "" {
		category = "file"
	}
	if badge == "" {
		badge = strings.TrimSuffix(strings.TrimPrefix(token, "["), "]")
	}
	if s.Text != s.ed.lastText {
		s.reconcileRefsWithCaret(-1)
	}
	total := utf8.RuneCountInString(s.Text)
	start, end := selStart, selEnd
	if start < 0 || end < 0 {
		start, end = total, total
	}
	if start > end {
		start, end = end, start
	}
	start = min(max(0, start), total)
	end = min(max(start, end), total)

	bStart := runeByteOffset(s.Text, start)
	bEnd := runeByteOffset(s.Text, end)
	oldText := s.Text
	leadSpace, trailSpace := adjacentAnchorSpacing(oldText, bStart, bEnd, s.ed.refs)
	prefix := ""
	if leadSpace {
		prefix = " "
	}
	suffix := ""
	if trailSpace {
		suffix = " "
	}
	inserted := prefix + token + suffix
	newText := oldText[:bStart] + inserted + oldText[bEnd:]

	tokenRunes := utf8.RuneCountInString(token)
	tokenRuneStart := start + len(prefix)
	tokenRuneEnd := tokenRuneStart + tokenRunes
	editEndRune := tokenRuneEnd + len(suffix)
	tokenByteStart := bStart + len(prefix)
	tokenByteEnd := tokenByteStart + len(token)

	if s.att.attachmentAnchors == nil {
		s.att.attachmentAnchors = make(map[string]attachmentAnchor)
	}
	existing := s.att.attachmentAnchors[id]
	if existing.Seq == 0 {
		switch category {
		case "image":
			s.att.nextImageAnchorSeq++
			existing.Seq = s.att.nextImageAnchorSeq
		case "paste":
			s.att.nextPasteAnchorSeq++
			existing.Seq = s.att.nextPasteAnchorSeq
		default:
			s.att.nextFileAnchorSeq++
			existing.Seq = s.att.nextFileAnchorSeq
		}
	}
	existing.Token = token
	existing.Badge = badge
	existing.Category = category
	s.att.attachmentAnchors[id] = existing

	prevRefs := s.ed.refs
	reconciled := composercore.ReconcileRefsAfterEdit(oldText, newText, editEndRune, prevRefs)
	meta := map[string]string{
		"anchor_kind": category,
	}
	if category == "paste" {
		meta["snippet_id"] = id
	} else {
		meta["attachment_id"] = id
	}
	if existing.Seq > 0 {
		meta["anchor_seq"] = strconv.Itoa(existing.Seq)
	}
	tracked := composercore.TrackedRef{
		ID:        id,
		Trigger:   composercore.TriggerAttachment,
		Category:  category,
		Token:     token,
		Label:     label,
		Meta:      meta,
		RuneStart: tokenRuneStart,
		RuneEnd:   tokenRuneEnd,
		ByteStart: tokenByteStart,
		ByteEnd:   tokenByteEnd,
	}
	reconciled = append(reconciled, tracked)
	s.Text = newText
	s.ed.refs = composercore.ValidateRefs(newText, reconciled)
	s.ed.lastText = newText
	for _, dropped := range collectDroppedAttachmentRefs(prevRefs, s.ed.refs) {
		delete(s.att.attachmentAnchors, dropped.ID)
	}
	s.invalidateDisplaySync()
	s.setPendingCaret(tokenRuneEnd)
	return true
}

// adjacentAnchorSpacing reports whether inserting an anchor token at [bStart, bEnd]
// requires a separating ASCII space on its leading or trailing edge so adjacent
// tracked references stay distinct and wrap cleanly between tokens without
// altering ordinary bracketed prose.
func adjacentAnchorSpacing(text string, bStart, bEnd int, refs []composercore.TrackedRef) (lead, trail bool) {
	if bStart > 0 {
		if prevR, _ := utf8.DecodeLastRuneInString(text[:bStart]); !unicode.IsSpace(prevR) {
			for _, ref := range refs {
				if ref.ByteEnd == bStart {
					lead = true
					break
				}
			}
		}
	}
	if bEnd < len(text) {
		if nextR, _ := utf8.DecodeRuneInString(text[bEnd:]); !unicode.IsSpace(nextR) {
			for _, ref := range refs {
				if ref.ByteStart == bEnd {
					trail = true
					break
				}
			}
		}
	}
	return lead, trail
}

func allocateAttachmentAnchor(state *State, id, category string) (token, badge string, seq int) {
	if state == nil {
		return "", "", 0
	}
	if existing, ok := state.att.attachmentAnchors[id]; ok && existing.Token != "" {
		return existing.Token, existing.Badge, existing.Seq
	}
	switch category {
	case "image":
		state.att.nextImageAnchorSeq++
		seq = state.att.nextImageAnchorSeq
		token = i18n.Text("composerAnchorImage", map[string]any{"index": seq})
		badge = i18n.Text("composerAnchorImageBadge", map[string]any{"index": seq})
	case "paste":
		state.att.nextPasteAnchorSeq++
		seq = state.att.nextPasteAnchorSeq
		token = i18n.Text("composerAnchorPaste", map[string]any{"index": seq})
		badge = i18n.Text("composerAnchorPasteBadge", map[string]any{"index": seq})
	default:
		category = "file"
		state.att.nextFileAnchorSeq++
		seq = state.att.nextFileAnchorSeq
		token = i18n.Text("composerAnchorFile", map[string]any{"index": seq})
		badge = i18n.Text("composerAnchorFileBadge", map[string]any{"index": seq})
	}
	if state.att.attachmentAnchors == nil {
		state.att.attachmentAnchors = make(map[string]attachmentAnchor)
	}
	state.att.attachmentAnchors[id] = attachmentAnchor{
		Token:    token,
		Badge:    badge,
		Category: category,
		Seq:      seq,
	}
	return token, badge, seq
}

func queuePendingFileAnchor(state *State, selStart, selEnd int) {
	if state == nil {
		return
	}
	state.att.pendingFileAnchors = append(state.att.pendingFileAnchors, pendingFileAnchor{
		startRune:   selStart,
		endRune:     selEnd,
		textAtPaste: state.Text,
	})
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
	if files != nil && files.HasItem(id) {
		return true
	}
	for _, att := range s.att.draftAttachments {
		if att.ID == id {
			return true
		}
	}
	return false
}

func queuePendingTextAnchor(state *State, id, category, label string, selStart, selEnd int) {
	if state == nil || id == "" {
		return
	}
	state.att.pendingTextAnchors = append(state.att.pendingTextAnchors, pendingTextAnchor{
		id:          id,
		category:    category,
		label:       label,
		startRune:   selStart,
		endRune:     selEnd,
		textAtPaste: state.Text,
	})
}

func syncInlineAttachmentAnchors(

	state *State,
	files *dropzone.State,
	o resolvedOptions,
	holdAnchors bool,
	selStart, selEnd int,
) {
	if state == nil || !o.attEnabled {
		return
	}
	if !o.attInlineAnchors {
		state.att.pendingTextAnchors = nil
		state.att.pendingFileAnchors = nil
		if len(state.att.attachmentAnchors) == 0 {
			return
		}
	} else if !holdAnchors && len(state.att.pendingTextAnchors) > 0 {
		prevText := state.Text
		queued := state.att.pendingTextAnchors
		state.att.pendingTextAnchors = nil
		for _, req := range queued {
			if !state.hasBackingAnchorTarget(files, req.id, req.category) {
				continue
			}
			insertStart, insertEnd := req.startRune, req.endRune
			if state.Text != req.textAtPaste {
				insertStart, insertEnd = selStart, selEnd
			}
			token, badge, _ := allocateAttachmentAnchor(state, req.id, req.category)
			if state.InsertAttachmentAnchor(req.id, req.category, req.label, token, badge, insertStart, insertEnd) {
				selStart = state.ed.pendingSelEnd
				selEnd = selStart
			}
		}
		notifyTextChange(prevText, state, o.OnTextChange)
	}
	if files == nil {
		return
	}
	fileCount := files.Len()
	if !state.att.knownFilesSynced {
		state.att.knownFilesSynced = true
		if fileCount > 0 && len(state.att.pendingFileAnchors) == 0 {
			state.att.knownFileIDs = make(map[string]struct{}, fileCount)
			files.ForEach(func(item dropzone.ItemSummary) bool {
				state.att.knownFileIDs[item.ID] = struct{}{}
				return true
			})
		}
		if len(state.att.pendingFileAnchors) == 0 {
			return
		}
	}
	if fileCount == 0 && len(state.att.knownFileIDs) == 0 && len(state.att.pendingFileAnchors) == 0 {
		return
	}

	var added []dropzone.ItemSummary
	seenKnown := 0
	files.ForEach(func(item dropzone.ItemSummary) bool {
		if _, known := state.att.knownFileIDs[item.ID]; known {
			seenKnown++
		} else {
			added = append(added, item)
		}
		return true
	})

	// Fast steady-state path: no files added or removed -> zero map allocations.
	if len(added) == 0 && seenKnown == len(state.att.knownFileIDs) {
		if !files.PendingAsync() && len(state.att.pendingFileAnchors) > 0 {
			state.att.pendingFileAnchors = nil
		}
		return
	}

	// Files changed: rebuild known set and prune any anchors whose backing file vanished.
	var current map[string]struct{}
	if fileCount > 0 {
		current = make(map[string]struct{}, fileCount)
		files.ForEach(func(item dropzone.ItemSummary) bool {
			current[item.ID] = struct{}{}
			return true
		})
	}
	if seenKnown < len(state.att.knownFileIDs) {
		removedFile := func(id string) bool {
			_, known := state.att.knownFileIDs[id]
			_, present := current[id]
			anchor, anchored := state.att.attachmentAnchors[id]
			return known && !present && anchored && anchor.Category != "paste"
		}
		editAttachmentAnchors(state, removedFile, "")
		for id := range state.att.knownFileIDs {
			if removedFile(id) {
				delete(state.att.attachmentAnchors, id)
			}
		}
	}
	state.att.knownFileIDs = current

	if len(added) > 0 && o.attInlineAnchors && len(state.att.pendingFileAnchors) > 0 {
		prevText := state.Text
		req := state.att.pendingFileAnchors[0]
		state.att.pendingFileAnchors = state.att.pendingFileAnchors[1:]
		insertStart, insertEnd := req.startRune, req.endRune
		if state.Text != req.textAtPaste {
			insertStart, insertEnd = selStart, selEnd
		}
		for _, item := range added {
			cat := "file"
			if item.Category == dropzone.CategoryImage || item.Thumbnail != nil {
				cat = "image"
			}
			token, badge, _ := allocateAttachmentAnchor(state, item.ID, cat)
			if state.InsertAttachmentAnchor(item.ID, cat, item.Name, token, badge, insertStart, insertEnd) {
				insertStart = state.ed.pendingSelEnd
				insertEnd = insertStart
			}
		}
		notifyTextChange(prevText, state, o.OnTextChange)
	} else if !files.PendingAsync() && len(added) == 0 && len(state.att.pendingFileAnchors) > 0 {
		// Drop stale pending paste anchors if preparation produced no new items
		// (for example rejected MIME/size or canceled paste).
		state.att.pendingFileAnchors = nil
	}
}

// syncActionDraft reconciles the live edit before sampling references or attachments.
// A synchronous removal callback can replace the draft and take over the action.
func (s *State) syncActionDraft(text string, files *dropzone.State) bool {
	s.Text = text
	return text == s.ed.lastText || reconcileTextAndPruneDroppedAnchors(s, files, s.att.onAttachmentsChange, -1)
}

func reconcileTextAndPruneDroppedAnchors(
	state *State,
	files *dropzone.State,
	onChange func(),
	caret int,
) bool {
	if state == nil {
		return false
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
		state.archiveRefsSnapshot(prevText, state.ed.pillProj.Display, beforeRefs)
	}
	if state.Text != prevText {
		state.restoreArchivedRefsIfMatched()
	}
	if hasAttachments && len(beforeRefs) > 0 {
		if dropped := collectDroppedAttachmentRefs(beforeRefs, state.ed.refs); len(dropped) > 0 {
			return removeBackingAttachmentsForDroppedAnchors(state, files, onChange, dropped)
		}
	}
	return true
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
		cat := ref.Category
		if cat == "" {
			cat = ref.Meta["anchor_kind"]
		}
		if cat == "" {
			cat = "file"
		}
		seq := 0
		if raw := ref.Meta["anchor_seq"]; raw != "" {
			seq, _ = strconv.Atoi(raw)
		}
		badge := strings.TrimSuffix(strings.TrimPrefix(ref.Token, "["), "]")
		state.att.attachmentAnchors[ref.ID] = attachmentAnchor{
			Token:    ref.Token,
			Badge:    badge,
			Category: cat,
			Seq:      seq,
		}
	}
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
		cat := ref.Category
		if cat == "" {
			cat = ref.Meta["anchor_kind"]
		}
		if cat == "" {
			cat = "file"
		}
		seq := 0
		if raw := ref.Meta["anchor_seq"]; raw != "" {
			seq, _ = strconv.Atoi(raw)
		}
		badge := strings.TrimSuffix(strings.TrimPrefix(ref.Token, "["), "]")
		rebuilt[ref.ID] = attachmentAnchor{
			Token:    ref.Token,
			Badge:    badge,
			Category: cat,
			Seq:      seq,
		}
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

func removeAttachmentAnchorsForID(state *State, id string) {
	if state == nil || id == "" {
		return
	}
	editAttachmentAnchors(state, func(candidate string) bool { return candidate == id }, "")
	delete(state.att.attachmentAnchors, id)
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

func removeBackingAttachmentsForDroppedAnchors(
	state *State,
	files *dropzone.State,
	onChange func(),
	dropped []composercore.TrackedRef,
) bool {
	if state == nil || len(dropped) == 0 {
		return true
	}
	text, revision, fileEpoch := state.Text, state.ed.draftRevision, files.Epoch()
	stillCurrent := func() bool {
		return state.Text == text && state.ed.draftRevision == revision && files.Epoch() == fileEpoch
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
		if ref.Category != "paste" {
			fileIDs = append(fileIDs, ref.ID)
		} else if state.RemovePastedSnippet(ref.ID) {
			pasteChanged = true
		}
	}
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
	// A successful file removal has already notified the attachment observer.
	if pasteChanged && !fileChanged && onChange != nil {
		onChange()
		return stillCurrent()
	}
	return true
}

// editAttachmentAnchors removes matching attachment occurrences, writing replacement
// at the first match. A nil match selects every attachment.
func editAttachmentAnchors(s *State, match func(string) bool, replacement string) bool {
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
	writeKept := func(part string) {
		for trimSpaces > 0 && len(part) > 0 && part[0] == ' ' {
			part = part[1:]
			trimSpaces--
		}
		if len(part) > 0 {
			trimSpaces = 0
			draft.WriteString(part)
		}
	}
	for i := first; i < len(s.ed.refs); i++ {
		ref := s.ed.refs[i]
		writeKept(text[pos:ref.ByteStart])
		pos = ref.ByteEnd
		if selected(&ref) {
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
