package composer

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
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
	return s.attachmentAnchors[id].Token
}

// AnchorBadge returns the short dock label (for example "截图1" or "Image 1")
// bound to attachment or snippet id, or "" if unanchored.
func (s *State) AnchorBadge(id string) string {
	if s == nil || id == "" {
		return ""
	}
	return s.attachmentAnchors[id].Badge
}

// QueueAttachmentAnchor schedules a localized inline anchor token (for example
// "[截图1]" / "[Image 1]" or "[粘贴1]" / "[Paste 1]") for attachment or snippet
// id to be inserted at the last caret position on the next build frame when
// AttachmentOptions.InlineAnchors is enabled. Use category "image", "file", or "paste".
func (s *State) QueueAttachmentAnchor(id, category, label string) {
	if s == nil || id == "" {
		return
	}
	start, end := s.lastSelStart, s.lastSelEnd
	if start == 0 && end == 0 && s.lastText == "" && s.Text != "" {
		total := utf8.RuneCountInString(s.Text)
		start, end = total, total
	}
	queuePendingTextAnchor(s, id, category, label, start, end)
}

// InsertAttachmentAnchor inserts an inline attachment anchor token at
// [selStart, selEnd] (rune offsets; negative values append at the end of Text),
// tracks it as an atomic TriggerAttachment reference, and binds badge metadata
// for the attachment dock. Use category "image", "file", or "paste". An empty
// category defaults to "file".
func (s *State) InsertAttachmentAnchor(id, category, label, token, badge string, selStart, selEnd int) bool {
	if s == nil || id == "" || token == "" {
		return false
	}
	if category == "" {
		category = "file"
	}
	if badge == "" {
		badge = strings.TrimSuffix(strings.TrimPrefix(token, "["), "]")
	}
	if s.Text != s.lastText {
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
	leadSpace, trailSpace := adjacentAnchorSpacing(oldText, bStart, bEnd, s.refs)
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

	if s.attachmentAnchors == nil {
		s.attachmentAnchors = make(map[string]attachmentAnchor)
	}
	existing := s.attachmentAnchors[id]
	if existing.Seq == 0 {
		switch category {
		case "image":
			s.nextImageAnchorSeq++
			existing.Seq = s.nextImageAnchorSeq
		case "paste":
			s.nextPasteAnchorSeq++
			existing.Seq = s.nextPasteAnchorSeq
		default:
			s.nextFileAnchorSeq++
			existing.Seq = s.nextFileAnchorSeq
		}
	}
	existing.Token = token
	existing.Badge = badge
	existing.Category = category
	s.attachmentAnchors[id] = existing

	reconciled := composercore.ReconcileRefsAfterEdit(oldText, newText, editEndRune, s.refs)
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
	s.refs = composercore.ValidateRefs(newText, reconciled)
	s.lastText = newText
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

func allocateAttachmentAnchor(c *ui.Context, state *State, id, category string) (token, badge string, seq int) {
	if state == nil {
		return "", "", 0
	}
	if existing, ok := state.attachmentAnchors[id]; ok && existing.Token != "" {
		return existing.Token, existing.Badge, existing.Seq
	}
	switch category {
	case "image":
		state.nextImageAnchorSeq++
		seq = state.nextImageAnchorSeq
		token = i18n.Text(c, "composerAnchorImage", map[string]any{"index": seq})
		badge = i18n.Text(c, "composerAnchorImageBadge", map[string]any{"index": seq})
	case "paste":
		state.nextPasteAnchorSeq++
		seq = state.nextPasteAnchorSeq
		token = i18n.Text(c, "composerAnchorPaste", map[string]any{"index": seq})
		badge = i18n.Text(c, "composerAnchorPasteBadge", map[string]any{"index": seq})
	default:
		category = "file"
		state.nextFileAnchorSeq++
		seq = state.nextFileAnchorSeq
		token = i18n.Text(c, "composerAnchorFile", map[string]any{"index": seq})
		badge = i18n.Text(c, "composerAnchorFileBadge", map[string]any{"index": seq})
	}
	if state.attachmentAnchors == nil {
		state.attachmentAnchors = make(map[string]attachmentAnchor)
	}
	state.attachmentAnchors[id] = attachmentAnchor{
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
	state.pendingFileAnchors = append(state.pendingFileAnchors, pendingFileAnchor{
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
		for _, sn := range s.pastedSnippets {
			if sn.ID == id {
				return true
			}
		}
		return false
	}
	if files != nil && files.HasItem(id) {
		return true
	}
	for _, att := range s.draftAttachments {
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
	state.pendingTextAnchors = append(state.pendingTextAnchors, pendingTextAnchor{
		id:          id,
		category:    category,
		label:       label,
		startRune:   selStart,
		endRune:     selEnd,
		textAtPaste: state.Text,
	})
}

func syncInlineAttachmentAnchors(
	c *ui.Context,
	state *State,
	files *dropzone.State,
	o Options,
	selStart, selEnd int,
) {
	if state == nil || !o.Attachments.Enabled {
		return
	}
	if !o.Attachments.InlineAnchors {
		state.pendingTextAnchors = nil
		state.pendingFileAnchors = nil
		if len(state.attachmentAnchors) == 0 {
			return
		}
	} else if len(state.pendingTextAnchors) > 0 {
		queued := state.pendingTextAnchors
		state.pendingTextAnchors = nil
		for _, req := range queued {
			if !state.hasBackingAnchorTarget(files, req.id, req.category) {
				continue
			}
			insertStart, insertEnd := req.startRune, req.endRune
			if state.Text != req.textAtPaste {
				insertStart, insertEnd = selStart, selEnd
			}
			token, badge, _ := allocateAttachmentAnchor(c, state, req.id, req.category)
			if state.InsertAttachmentAnchor(req.id, req.category, req.label, token, badge, insertStart, insertEnd) {
				selStart = state.pendingSelEnd
				selEnd = selStart
			}
		}
	}
	if files == nil {
		return
	}
	fileCount := files.Len()
	if !state.knownFilesSynced {
		state.knownFilesSynced = true
		if fileCount > 0 && len(state.pendingFileAnchors) == 0 {
			state.knownFileIDs = make(map[string]struct{}, fileCount)
			files.ForEach(func(item dropzone.ItemSummary) bool {
				state.knownFileIDs[item.ID] = struct{}{}
				return true
			})
		}
		if len(state.pendingFileAnchors) == 0 {
			return
		}
	}
	if fileCount == 0 && len(state.knownFileIDs) == 0 && len(state.pendingFileAnchors) == 0 {
		return
	}

	var added []dropzone.ItemSummary
	seenKnown := 0
	files.ForEach(func(item dropzone.ItemSummary) bool {
		if _, known := state.knownFileIDs[item.ID]; known {
			seenKnown++
		} else {
			added = append(added, item)
		}
		return true
	})

	// Fast steady-state path: no files added or removed -> zero map allocations.
	if len(added) == 0 && seenKnown == len(state.knownFileIDs) {
		if !files.PendingAsync() && len(state.pendingFileAnchors) > 0 {
			state.pendingFileAnchors = nil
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
	if seenKnown < len(state.knownFileIDs) {
		removedFile := func(id string) bool {
			_, known := state.knownFileIDs[id]
			_, present := current[id]
			anchor, anchored := state.attachmentAnchors[id]
			return known && !present && anchored && anchor.Category != "paste"
		}
		editAttachmentAnchors(state, removedFile, "")
		for id := range state.knownFileIDs {
			if removedFile(id) {
				delete(state.attachmentAnchors, id)
			}
		}
	}
	state.knownFileIDs = current

	if len(added) > 0 && o.Attachments.InlineAnchors && len(state.pendingFileAnchors) > 0 {
		req := state.pendingFileAnchors[0]
		state.pendingFileAnchors = state.pendingFileAnchors[1:]
		insertStart, insertEnd := req.startRune, req.endRune
		if state.Text != req.textAtPaste {
			insertStart, insertEnd = selStart, selEnd
		}
		for _, item := range added {
			cat := "file"
			if item.Category == dropzone.CategoryImage || item.Thumbnail != nil {
				cat = "image"
			}
			token, badge, _ := allocateAttachmentAnchor(c, state, item.ID, cat)
			if state.InsertAttachmentAnchor(item.ID, cat, item.Name, token, badge, insertStart, insertEnd) {
				insertStart = state.pendingSelEnd
				insertEnd = insertStart
			}
		}
	} else if !files.PendingAsync() && len(added) == 0 && len(state.pendingFileAnchors) > 0 {
		// Drop stale pending paste anchors if preparation produced no new items
		// (for example rejected MIME/size or canceled paste).
		state.pendingFileAnchors = nil
	}
}

// syncActionDraft reconciles the live edit before sampling references or attachments.
// A synchronous removal callback can replace the draft and take over the action.
func (s *State) syncActionDraft(text string, files *dropzone.State) bool {
	s.Text = text
	return text == s.lastText || reconcileTextAndPruneDroppedAnchors(s, files, s.onAttachmentsChange, -1)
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
	prevText := state.lastText
	var beforeRefs []composercore.TrackedRef
	if state.Text != prevText && len(state.refs) > 0 {
		// Reconciliation builds a new slice. Only archived refs need a copy.
		beforeRefs = state.refs
	}
	hasAttachments := false
	for _, ref := range state.refs {
		if ref.Trigger == composercore.TriggerAttachment {
			hasAttachments = true
			break
		}
	}
	state.reconcileRefsWithCaret(caret)
	if len(beforeRefs) > len(state.refs) {
		state.archiveRefsSnapshot(prevText, state.pillProj.Display, beforeRefs)
	}
	if state.Text != prevText {
		state.restoreArchivedRefsIfMatched()
	}
	if hasAttachments && len(beforeRefs) > 0 {
		if dropped := collectDroppedAttachmentRefs(beforeRefs, state.refs); len(dropped) > 0 {
			return removeBackingAttachmentsForDroppedAnchors(state, files, onChange, dropped)
		}
	}
	return true
}

func reconcileAttachmentAnchorsFromRefs(state *State) {
	if state == nil {
		return
	}
	var rebuilt map[string]attachmentAnchor
	for _, ref := range state.refs {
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
			if seq > state.nextImageAnchorSeq {
				state.nextImageAnchorSeq = seq
			}
		case "paste":
			if seq > state.nextPasteAnchorSeq {
				state.nextPasteAnchorSeq = seq
			}
		default:
			if seq > state.nextFileAnchorSeq {
				state.nextFileAnchorSeq = seq
			}
		}
	}
	state.attachmentAnchors = rebuilt
}

func removeAllAttachmentAnchors(state *State) {
	if state != nil && len(state.refs) > 0 {
		editAttachmentAnchors(state, nil, "")
	}
}

func removeAttachmentAnchorsForID(state *State, id string) {
	if state == nil || id == "" {
		return
	}
	editAttachmentAnchors(state, func(candidate string) bool { return candidate == id }, "")
	delete(state.attachmentAnchors, id)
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
	text, revision, fileEpoch := state.Text, state.draftRevision, files.Epoch()
	stillCurrent := func() bool {
		return state.Text == text && state.draftRevision == revision && files.Epoch() == fileEpoch
	}
	pasteChanged, fileChanged := false, false
	var fileIDs []string
	seen := make(map[string]struct{}, len(dropped))
	for _, ref := range dropped {
		if _, dup := seen[ref.ID]; dup {
			continue
		}
		seen[ref.ID] = struct{}{}
		delete(state.attachmentAnchors, ref.ID)
		if ref.Category != "paste" {
			fileIDs = append(fileIDs, ref.ID)
		} else if state.RemovePastedSnippet(ref.ID) {
			pasteChanged = true
		}
	}
	// Remove snippets before files so synchronous file observers see the updated draft.
	for _, id := range fileIDs {
		if state.viewerFiles == files && state.viewerRequest.Origin.Item == id {
			state.invalidateAttachmentViewer()
		}
		if files.Remove(id) {
			if !stillCurrent() {
				return false
			}
			delete(state.knownFileIDs, id)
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
