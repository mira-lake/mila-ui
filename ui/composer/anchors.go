package composer

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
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
// AttachmentOptions.InlineAnchors is enabled.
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
// for the attachment dock.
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

	bStart := runeIndexToByte(s.Text, start)
	bEnd := runeIndexToByte(s.Text, end)
	oldText := s.Text
	newText := oldText[:bStart] + token + oldText[bEnd:]

	tokenRunes := utf8.RuneCountInString(token)
	newCaret := start + tokenRunes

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

	reconciled := composercore.ReconcileRefsAfterEdit(oldText, newText, newCaret, s.refs)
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
		RuneStart: start,
		RuneEnd:   newCaret,
		ByteStart: bStart,
		ByteEnd:   bStart + len(token),
	}
	reconciled = append(reconciled, tracked)
	s.Text = newText
	s.refs = composercore.ValidateRefs(newText, reconciled)
	s.lastText = newText
	s.ResetHistoryNavigation()
	s.setPendingCaret(newCaret)
	return true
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
	if o.Attachments.InlineAnchors && len(state.pendingTextAnchors) > 0 {
		queued := state.pendingTextAnchors
		state.pendingTextAnchors = nil
		for _, req := range queued {
			insertStart, insertEnd := req.startRune, req.endRune
			if state.Text != req.textAtPaste {
				insertStart, insertEnd = selStart, selEnd
			}
			token, badge, _ := allocateAttachmentAnchor(c, state, req.id, req.category)
			state.InsertAttachmentAnchor(req.id, req.category, req.label, token, badge, insertStart, insertEnd)
		}
	}
	if files == nil {
		return
	}
	summaries := files.Summaries()
	if state.knownFileIDs == nil {
		state.knownFileIDs = make(map[string]struct{}, len(summaries))
		for _, item := range summaries {
			state.knownFileIDs[item.ID] = struct{}{}
		}
		if len(state.pendingFileAnchors) == 0 {
			return
		}
	}

	var added []dropzone.ItemSummary
	current := make(map[string]struct{}, len(summaries))
	for _, item := range summaries {
		current[item.ID] = struct{}{}
		if _, known := state.knownFileIDs[item.ID]; !known {
			added = append(added, item)
		}
	}
	for prevID := range state.knownFileIDs {
		if _, stillPresent := current[prevID]; !stillPresent {
			if anchor, ok := state.attachmentAnchors[prevID]; ok && anchor.Category != "paste" {
				removeAttachmentAnchorsForID(state, prevID)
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

func removeAllAttachmentAnchors(state *State) {
	if state == nil || len(state.refs) == 0 {
		return
	}
	if state.Text != state.lastText {
		state.reconcileRefsWithCaret(-1)
	}
	for i := len(state.refs) - 1; i >= 0; i-- {
		if state.refs[i].Trigger == composercore.TriggerAttachment {
			removeTrackedReferenceAt(state, i)
		}
	}
}

func removeAttachmentAnchorsForID(state *State, id string) bool {
	if state == nil || id == "" {
		return false
	}
	if state.Text != state.lastText {
		state.reconcileRefsWithCaret(-1)
	}
	removed := false
	for i := len(state.refs) - 1; i >= 0; i-- {
		ref := state.refs[i]
		if ref.Trigger == composercore.TriggerAttachment && ref.ID == id {
			removeTrackedReferenceAt(state, i)
			removed = true
		}
	}
	delete(state.attachmentAnchors, id)
	return removed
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
	var dropped []composercore.TrackedRef
	for _, ref := range before {
		if ref.Trigger != composercore.TriggerAttachment || ref.ID == "" {
			continue
		}
		if !hasAttachmentAnchorForID(after, ref.ID) {
			dropped = append(dropped, ref)
		}
	}
	return dropped
}

func removeBackingAttachmentsForDroppedAnchors(
	state *State,
	files *dropzone.State,
	viewer *imageviewer.State,
	o Options,
	dropped []composercore.TrackedRef,
) {
	if state == nil || len(dropped) == 0 {
		return
	}
	changed := false
	seen := make(map[string]struct{}, len(dropped))
	for _, ref := range dropped {
		if _, dup := seen[ref.ID]; dup {
			continue
		}
		seen[ref.ID] = struct{}{}
		delete(state.attachmentAnchors, ref.ID)
		if ref.Category == "paste" {
			if state.RemovePastedSnippet(ref.ID) {
				changed = true
			}
			continue
		}
		if files != nil {
			if viewer != nil {
				viewer.Invalidate(imageviewer.Origin{Source: composerImageViewerSource, Item: ref.ID})
			}
			if state.viewerItemID == ref.ID {
				clearViewerTracking(state)
			}
			if files.Remove(ref.ID) {
				delete(state.knownFileIDs, ref.ID)
				changed = true
			}
		}
	}
	if changed && o.Attachments.OnAttachmentsChange != nil {
		o.Attachments.OnAttachmentsChange()
	}
}

func runeIndexToByte(s string, runeIdx int) int {
	if runeIdx <= 0 {
		return 0
	}
	n := 0
	for i := range s {
		if n == runeIdx {
			return i
		}
		n++
	}
	return len(s)
}
