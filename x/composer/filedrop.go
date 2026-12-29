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
	card.OnDrop(func(dropped filedrag.Payload, point ui.Point) {
		state := b.state
		state.att.fileRefDragActive = false
		defer state.Refresh()
		if !canEdit() || !dropped.IsValid() {
			return
		}
		o := b.o
		files := resolveAttachmentFiles(state, o.Attachments, readers.PeekBool(o.Attachments.Enabled))
		editorFocused := state.ed.editorHandle.Focused()
		if at, ok := b.dropCaret(point); ok {
			state.setPendingCaret(at)
			editorFocused = true
		}
		// Give the drop target focus before any host callback can redirect it.
		revision := state.ed.draftRevision
		state.ed.editorHandle.Focus()
		if !canEdit() || revision != state.ed.draftRevision {
			return
		}
		prevText := state.Text
		inserted, changed := state.insertDraggedFileReferences(dropped.Items, files, o, editorFocused, o.Completion.OnSelect != nil)
		if changed {
			state.clearDraftPreviewImmediate()
			defer state.finishDockEdit(state.ed.editorHandle, true)
			text, rev := state.Text, state.ed.draftRevision
			state.notifyCurrentTextChange(prevText)
			if o.Completion.OnSelect != nil {
				for _, ref := range inserted {
					if !canEdit() || state.ed.draftRevision != rev || state.Text != text {
						return
					}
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
	newTracked := make([]composercore.TrackedRef, 0, len(entries))
	for _, entry := range entries {
		rawPath := entry.Ref.Path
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
		token := "@" + displayPath
		newTracked = append(newTracked, composercore.TrackedRef{
			ID: id, Trigger: composercore.TriggerMention, Category: category,
			Token: token, FullToken: token, Label: label, Subtitle: subtitle, Meta: meta,
		})
	}
	if len(newTracked) == 0 {
		return nil, false
	}

	start, end := s.TextSelection()
	s.reconcileRefsWithCaret(-1)
	oldText := s.Text
	total := utf8.RuneCountInString(oldText)
	if !editorFocused && start == 0 && end == 0 && total > 0 {
		start, end = total, total
	}
	start, end = clampRuneSelection(total, start, end)
	bStart := runeByteOffset(oldText, start)
	bEnd := runeByteOffset(oldText, end)

	var insert strings.Builder
	if bStart > 0 {
		prevR, _ := utf8.DecodeLastRuneInString(oldText[:bStart])
		if !unicode.IsSpace(prevR) {
			insert.WriteByte(' ')
		}
	}

	for i := range newTracked {
		if i > 0 {
			insert.WriteByte(' ')
		}
		ref := &newTracked[i]
		ref.ByteStart = bStart + insert.Len()
		insert.WriteString(ref.Token)
		ref.ByteEnd = bStart + insert.Len()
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

	beforeRefs, display := s.ed.refs, s.ed.pillProj.Display
	insertedStr := insert.String()
	newText := oldText[:bStart] + insertedStr + oldText[bEnd:]
	s.ed.refs = s.refsAfterReplacement(newText, bStart, bEnd, newTracked)
	s.Text = newText
	s.ed.lastText = newText
	// Validated tokens are sorted and shortening preserves their order.
	// Only the newly inserted mentions can occupy this interval.
	first, last := 0, 0
	if needResult {
		for first < len(s.ed.refs) && s.ed.refs[first].ByteStart < bStart {
			first++
		}
		last = first
		for last < len(s.ed.refs) && s.ed.refs[last].ByteStart < bStart+len(insertedStr) {
			last++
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
	inserted := toPublicReferences(s.ed.refs[first:last])
	s.recordMaterialEdit(oldText, display, beforeRefs)
	s.invalidateDisplaySync()
	dropped := collectDroppedAttachmentRefs(beforeRefs, s.ed.refs)
	if len(dropped) > 0 && !removeBackingAttachmentsForDroppedAnchors(s, files, o.Attachments.OnAttachmentsChange, dropped) {
		return nil, false
	}
	s.resetCompletionPopup()
	s.setPendingCaret(newCaret)
	return inserted, true
}

// The drag point is in window coordinates. Use the same paragraph geometry
// as the inline highlights and preserve an explicit replacement selection.
func (b *composerBinding) dropCaret(point ui.Point) (int, bool) {
	s := b.state
	start, end := s.TextSelection()
	if start != end || b.editor == nil || !b.editor.Valid() || b.editor.Composing() || !s.ed.pillProjValid || s.ed.pillProj.Canonical != s.Text {
		return 0, false
	}
	area := b.editor.Bounds()
	if !area.Contains(point) {
		return 0, false
	}
	lines := s.ed.editorLines
	y := point.Y - area.Y - lines.Origin.Y + lines.ScrollY
	x := point.X - area.X - lines.Origin.X + lines.ScrollX
	para := lines.At(y)
	proj := s.ed.pillProj
	pos := 0
	for range para {
		i := strings.IndexByte(proj.Display[pos:], '\n')
		if i < 0 {
			return 0, false
		}
		pos += i + 1
	}
	text, _, _ := strings.Cut(proj.Display[pos:], "\n")
	f := b.frame.Peek()
	font := ui.Font{Family: f.tok.Typography.UIFont, Size: f.tok.Typography.Body, Lang: b.ctx.Locale()}
	// TrackLines includes host font overrides and the editor's actual wrap count.
	if b.o.OnEditor != nil && para < lines.Count() {
		rows := lines.Rows(para)
		if height := lines.Top(para+1) - lines.Top(para); height > 0 {
			font.Size = height / float32(len(rows)) / inlinePillLineHeight
		}
	}
	width := area.W - f.clearance - 1
	if width <= 0 {
		return 0, false
	}
	at := utf8.RuneCountInString(proj.Display[:pos])
	first, last := paragraphSpanRange(proj.Spans, 0, pos, pos+len(text))
	spans := proj.Spans[first:last]
	if layout := shapeEditorParagraph(text, pos, spans, width, font, b.gate.Dir.Peek()); layout != nil {
		at += layout.IndexAt(x, y-lines.Top(para))
	}
	at = proj.DisplayToCanon(at)
	for _, r := range spans {
		if r.RefIndex < 0 && r.Kind != composercore.TriggerVerbatim {
			continue
		}
		if at > r.RuneStart && at < r.RuneEnd {
			if at-r.RuneStart < r.RuneEnd-at {
				return r.RuneStart, true
			}
			return r.RuneEnd, true
		}
	}
	return at, true
}
