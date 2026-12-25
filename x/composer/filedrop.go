package composer

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

func handleTreeDrop(card ui.Element, b *composerBinding, canEdit func() bool) {
	card.OnDragOver(func(payload filedrag.Payload, over bool) {
		state := b.state
		state.att.fileRefDragActive = over && payload.IsValid() && canEdit()
		state.Refresh()
	})
	card.OnDrop(func(dropped filedrag.Payload, _ ui.Point) {
		state := b.state
		if !canEdit() || !dropped.IsValid() {
			return
		}
		defer state.Refresh()
		o := b.o
		files := resolveAttachmentFiles(state, o.Attachments, readers.PeekBool(o.Attachments.Enabled))
		editorFocused := state.ed.editorHandle.Focused()
		state.att.fileRefDragActive = false
		prevText := state.Text
		inserted, changed := state.insertDraggedFileReferences(dropped.Items, files, o, editorFocused, o.Completion.OnSelect != nil)
		if changed {
			state.clearDraftPreviewImmediate()
			state.ed.pendingFocusEditor = true
			notifyTextChange(prevText, state, o.OnTextChange)
			if o.Completion.OnSelect != nil {
				for _, ref := range inserted {
					o.Completion.OnSelect(ref)
				}
			}
		}
	})
}

func (s *State) insertDraggedFileReferences(
	entries []filedrag.Entry,
	files *dropzone.State,
	o Options,
	editorFocused bool,
	needResult bool,
) ([]Reference, bool) {
	if s == nil || len(entries) == 0 {
		return nil, false
	}
	// Build normalized mention specs first, skipping empty entries.
	type draggedSpec struct {
		id       string
		category string
		token    string
		label    string
		subtitle string
		meta     map[string]string
	}
	specs := make([]draggedSpec, 0, len(entries))
	for _, entry := range entries {
		rawPath := strings.TrimSpace(entry.Ref.Path)
		displayPath := rawPath
		if displayPath == "" {
			displayPath = strings.TrimSpace(entry.Name)
		}
		if displayPath == "" {
			continue
		}
		category := "file"
		if entry.Directory {
			category = "folder"
			if !strings.HasSuffix(displayPath, "/") && !strings.HasSuffix(displayPath, "\\") {
				displayPath += "/"
			}
		}
		label := strings.TrimSpace(entry.Name)
		if label == "" {
			label = pathcore.LiteralBase(displayPath)
		}
		subtitle := ""
		if rawPath != "" {
			if dir := pathcore.LiteralDir(rawPath); dir != "" && dir != "." && dir != rawPath {
				subtitle = dir
			}
		}
		if subtitle == "" {
			if entry.Ref.Root != "" {
				subtitle = entry.Ref.Root
			} else if entry.Ref.Source != "" {
				subtitle = entry.Ref.Source
			}
		}
		meta := make(map[string]string, 8)
		if entry.Ref.Path != "" {
			meta["path"] = entry.Ref.Path
		}
		if entry.Ref.Server != "" {
			meta["server"] = entry.Ref.Server
		}
		if entry.Ref.Session != "" {
			meta["session"] = entry.Ref.Session
		}
		if entry.Ref.Root != "" {
			meta["root"] = entry.Ref.Root
		}
		if entry.Ref.Source != "" {
			meta["source"] = entry.Ref.Source
		}
		if entry.Ref.Window != "" {
			meta["window"] = entry.Ref.Window
		}
		if entry.ID != "" {
			meta["item_id"] = entry.ID
		}
		if entry.Directory {
			meta["directory"] = "true"
		}
		id := entry.ID
		if id == "" {
			id = displayPath
		}
		specs = append(specs, draggedSpec{
			id:       id,
			category: category,
			token:    "@" + displayPath,
			label:    label,
			subtitle: subtitle,
			meta:     meta,
		})
	}
	if len(specs) == 0 {
		return nil, false
	}

	s.reconcileRefsWithCaret(-1)
	oldText := s.Text
	total := utf8.RuneCountInString(oldText)
	start, end := s.ed.lastSelStart, s.ed.lastSelEnd
	if !editorFocused && start == 0 && end == 0 && total > 0 {
		start, end = total, total
	}
	if start > end {
		start, end = end, start
	}
	start = min(max(0, start), total)
	end = min(max(start, end), total)

	bStart := runeByteOffset(oldText, start)
	bEnd := runeByteOffset(oldText, end)

	var insert strings.Builder
	if bStart > 0 {
		prevR, _ := utf8.DecodeLastRuneInString(oldText[:bStart])
		if !unicode.IsSpace(prevR) {
			insert.WriteByte(' ')
		}
	}

	newTracked := make([]composercore.TrackedRef, 0, len(specs))
	for i, sp := range specs {
		if i > 0 {
			insert.WriteByte(' ')
		}
		tokByteStart := bStart + insert.Len()
		insert.WriteString(sp.token)
		tokByteEnd := bStart + insert.Len()
		newTracked = append(newTracked, composercore.TrackedRef{
			ID:        sp.id,
			Trigger:   composercore.TriggerMention,
			Category:  sp.category,
			Token:     sp.token,
			FullToken: sp.token,
			Label:     sp.label,
			Subtitle:  sp.subtitle,
			Meta:      sp.meta,
			ByteStart: tokByteStart,
			ByteEnd:   tokByteEnd,
		})
	}

	needTrailingSpace := true
	if bEnd < len(oldText) {
		nextR, _ := utf8.DecodeRuneInString(oldText[bEnd:])
		if unicode.IsSpace(nextR) {
			needTrailingSpace = false
		}
	}
	if needTrailingSpace {
		insert.WriteByte(' ')
	}

	var beforeRefs []composercore.TrackedRef
	for _, ref := range s.ed.refs {
		if ref.Trigger == composercore.TriggerAttachment {
			beforeRefs = composercore.CloneTrackedRefs(s.ed.refs)
			break
		}
	}

	insertedStr := insert.String()
	newText := oldText[:bStart] + insertedStr + oldText[bEnd:]
	delta := len(newText) - len(oldText)
	nextRefs := shiftRefsForCompletion(s.ed.refs, bStart, bEnd, delta)
	nextRefs = append(nextRefs, newTracked...)

	s.Text = newText
	s.ed.lastText = newText
	s.ed.refs = composercore.ValidateRefs(newText, nextRefs)
	insertedIndices := make([]int, 0, len(newTracked))
	if needResult {
		for _, want := range newTracked {
			for idx, got := range s.ed.refs {
				if got.ByteStart == want.ByteStart && got.ByteEnd == want.ByteEnd && got.ID == want.ID {
					insertedIndices = append(insertedIndices, idx)
					break
				}
			}
		}
	}
	newCaret := start + utf8.RuneCountInString(insertedStr)
	if !readers.PeekBool(o.Completion.DisableShortRefs) && len(s.ed.refs) > 0 {
		if rewritten, rewrittenRefs, cStart, _, changed := composercore.RewriteRefTokens(
			s.Text, s.ed.refs, true, newCaret, newCaret,
		); changed {
			s.Text = rewritten
			s.ed.lastText = rewritten
			s.ed.refs = rewrittenRefs
			newCaret = cStart
		}
	}
	s.invalidateDisplaySync()
	if len(beforeRefs) > 0 {
		dropped := collectDroppedAttachmentRefs(beforeRefs, s.ed.refs)
		if len(dropped) > 0 && !removeBackingAttachmentsForDroppedAnchors(s, files, o.Attachments.OnAttachmentsChange, dropped) {
			return nil, false
		}
	}
	s.resetCompletionPopup()
	s.setPendingCaret(newCaret)

	if !needResult {
		return nil, true
	}

	inserted := make([]Reference, 0, len(insertedIndices))
	for _, idx := range insertedIndices {
		if idx >= 0 && idx < len(s.ed.refs) {
			inserted = append(inserted, toPublicReference(s.ed.refs[idx]))
		}
	}
	return inserted, true
}
