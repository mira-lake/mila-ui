package changespanel

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func openInlineDraft(state *State, prefs *Prefs, source reviewSource, fileKey threadcore.ChangeEntryKey, side editor.DiffSide, start, end int) {
	lo, hi := threadcore.NormalizeLineRange(start, end)
	if d := state.draft; d != nil {
		if d.stale {
			return
		}
		if d.text != "" || (d.reviewSource == source && d.side == side && d.start == lo && d.end == hi) {
			if input := state.draftInputHandle; input.Valid() {
				input.Focus()
				input.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
			} else {
				data := derefChangesData(panelchrome.PeekPtr(state.source))
				file, ok := findChangeFile(data.Files, d.path, d.staged, d.hasStaged)
				if !ok {
					return
				}
				d.focusPending = true
				d.reveal = true
				state.revealChangeFile(prefs, file, d.fileKey)
				state.pendingScrollFileKey = d.fileKey
				state.pendingScrollLine = d.end + 1
				state.pendingScrollOld = d.side == editor.DiffOld
			}
			return
		}
	}
	state.draft = &inlineDraft{
		reviewSource: source,
		fileKey:      fileKey,
		side:         side,
		start:        lo,
		end:          hi,
		focusPending: true,
		fullContext:  state.ShowFullFile[source.path],
	}
}

func clearInlineDraft(state *State) {
	state.draft = nil
	state.draftInputHandle = ui.Element{}
}

func validateInlineDraft(state *State, data Data, dupPaths map[string]bool) {
	d := state.draft
	if d == nil || d.stale {
		return
	}
	file, ok := findChangeFile(data.Files, d.path, d.staged, d.hasStaged)
	current := sourceOf(data, file)
	if ok && current.sameBuffers(d.reviewSource) &&
		(current.revision == d.revision || current.oldText != "" || current.newText != "") {
		d.revision = current.revision
		d.fileKey = threadcore.ChangeEntryKeyOf(d.path, d.staged, data.AllowStaging, dupPaths)
		return
	}
	d.stale = true
	d.oldText, d.newText = "", ""
	if d.text == "" {
		clearInlineDraft(state)
	}
}

func renderStaleDraft(state *State, d *inlineDraft) {
	c := ui.Current()
	surface.Banner(surface.BannerOptions{
		Message: i18n.Live(c, "annotationChanged"),
		Wrap:    true,
		Role:    ui.RoleStatus,
		Actions: func() {
			button.CopyButton(i18n.Live(c, "copy"), d.text, button.CopyButtonOptions{Style: button.Style{Size: button.Mini}})
			panelchrome.BindClick(button.Button(i18n.Live(c, "threadPanelChangesCancel"), button.Options{Style: button.Style{Size: button.Mini, Variant: button.Quiet}}), func() {
				if state.draft == d {
					clearInlineDraft(state)
					state.Refresh()
				}
			})
		},
	}).Style(s.Width(s.Fill), s.NoShrink(true))
}

type indexedReviewNote struct {
	Index int
	Note  ReviewNote
}

func indexReviewNotesByFileKey(files []File, notes []ReviewNote, allowStaging bool, dupPaths map[string]bool) map[threadcore.ChangeEntryKey][]indexedReviewNote {
	raw := threadcore.IndexReviewNoteIndicesByKey(
		len(files),
		len(notes),
		allowStaging,
		dupPaths,
		func(i int) (string, bool) { return files[i].Path, files[i].Staged },
		func(i int) (string, *bool) { return notes[i].Path, notes[i].Staged },
	)
	if len(raw) == 0 {
		return nil
	}
	out := make(map[threadcore.ChangeEntryKey][]indexedReviewNote, len(raw))
	for k, idxs := range raw {
		list := make([]indexedReviewNote, len(idxs))
		for i, idx := range idxs {
			list[i] = indexedReviewNote{Index: idx, Note: notes[idx]}
		}
		out[k] = list
	}
	return out
}

type noteAnchors map[ReviewNote][]noteAnchor

type noteAnchor struct {
	reviewSource
	duplicate bool
	snippet   string
}

// Compare the original buffers, never the whitespace-normalized display.
func (a noteAnchor) matchesNote(n ReviewNote, current reviewSource, duplicate bool) bool {
	if n.Revision != "" && n.Revision != a.revision {
		return false
	}
	if !duplicate && !a.duplicate && current.hasStaged {
		current.staged = a.staged
	}
	if current.oldText != "" || current.newText != "" {
		current.revision = a.revision
	}
	return a.reviewSource == current
}

func (anchors noteAnchors) matches(n ReviewNote, current reviewSource, duplicate bool) bool {
	for _, anchor := range anchors[noteIdentity(n)] {
		if anchor.matchesNote(n, current, duplicate) {
			return true
		}
	}
	return false
}

func (anchors noteAnchors) complete(n ReviewNote) ReviewNote {
	for _, a := range anchors[noteIdentity(n)] {
		if n.Revision != "" && n.Revision != a.revision {
			continue
		}
		if n.Revision == "" {
			n.Revision = a.revision
		}
		if n.Snippet == "" {
			n.Snippet = a.snippet
		}
		break
	}
	return n
}

func (source reviewSource) excerpt(n ReviewNote) string {
	if n.Line <= 0 {
		return ""
	}
	text := source.newText
	if n.OldSide {
		text = source.oldText
	}
	for line := 1; line < n.Line; line++ {
		_, rest, ok := strings.Cut(text, "\n")
		if !ok {
			return ""
		}
		text = rest
	}
	const limit = 4096
	if len(text) > limit {
		end := limit
		for end > 0 && !utf8.RuneStart(text[end]) {
			end--
		}
		text = text[:end]
	}
	remaining := max(n.Line, n.EndLine) - n.Line
	for i, c := range text {
		if c == '\n' {
			if remaining == 0 {
				return strings.Clone(text[:i])
			}
			remaining--
		}
	}
	return strings.Clone(text)
}

// A note supplied in successive snapshots stays anchored to its first
// source until removed. A path-only note can initially cover both sides.
func (s *State) syncNoteSources(data Data, dupPaths map[string]bool) map[threadcore.ChangeEntryKey][]indexedReviewNote {
	indexed := indexReviewNotesByFileKey(data.Files, data.Notes, data.AllowStaging, dupPaths)
	if len(data.Notes) == 0 {
		delete(s.noteSources, data.Scope)
		return nil
	}
	if s.noteSources == nil {
		s.noteSources = make(map[Scope]noteAnchors)
	}
	previous := s.noteSources[data.Scope]
	next := make(noteAnchors)
	for _, note := range data.Notes {
		key := noteIdentity(note)
		if sources := previous[key]; sources != nil {
			next[key] = sources
		}
	}
	for _, file := range data.Files {
		key := changeFileKey(file, data.AllowStaging, dupPaths)
		items := indexed[key]
		if len(items) == 0 {
			continue
		}
		source := sourceOf(data, file)
		keep := items[:0]
		for _, item := range items {
			id := noteIdentity(item.Note)
			if prev := previous[id]; prev != nil {
				if !previous.matches(item.Note, source, dupPaths[file.Path]) {
					continue
				}
			} else {
				if item.Note.Revision != "" && item.Note.Revision != source.revision {
					continue
				}
				a := noteAnchor{reviewSource: source, duplicate: dupPaths[file.Path], snippet: source.excerpt(item.Note)}
				next[id] = append(next[id], a)
			}
			keep = append(keep, item)
		}
		indexed[key] = keep
	}
	s.noteSources[data.Scope] = next
	return indexed
}

func noteIdentity(n ReviewNote) ReviewNote {
	if n.ID != "" {
		return ReviewNote{ID: n.ID}
	}
	n.Staged = nil
	return n
}

func buildDraftNote(d *inlineDraft, body string) ReviewNote {
	note := ReviewNote{
		Path:    d.path,
		Line:    d.start + 1,
		OldSide: d.side == editor.DiffOld,
		Body:    body,
	}
	if d.hasStaged {
		staged := d.staged
		note.Staged = &staged
	}
	if d.end > d.start {
		note.EndLine = d.end + 1
	}
	note.Revision = d.revision
	note.Snippet = d.excerpt(note)
	return note
}

func formatLineRangeLabelLive(c *ui.Context, side editor.DiffSide, startLine, endLine int) prop.Text {
	if startLine <= 0 {
		return prop.Str("")
	}
	rng := fmt.Sprintf("L%d", startLine)
	if endLine > startLine {
		rng = fmt.Sprintf("L%d–L%d", startLine, endLine)
	}
	if side == editor.DiffOld {
		return func() string { return panelchrome.TextIn(c, "threadPanelChangesOldSideTag", nil) + " " + rng }
	}
	return prop.Str(rng)
}

func extractDiffSnippet(buf *editor.Buffer, start, end int) string {
	if buf == nil || buf.LineCount() == 0 {
		return ""
	}
	lo := max(0, min(start, buf.LineCount()-1))
	hi := max(lo, min(end, buf.LineCount()-1))
	lines := make([]string, 0, hi-lo+1)
	for i := lo; i <= hi; i++ {
		lines = append(lines, buf.Line(i))
	}
	return strings.Join(lines, "\n")
}

func clampAnnotationLine(buf *editor.Buffer, line int) int {
	if buf == nil || buf.LineCount() <= 0 || line < 0 {
		return 0
	}
	last := buf.LineCount() - 1
	if last > 0 && buf.Line(last) == "" {
		last--
	}
	if line > last {
		return last
	}
	return line
}

func renderLineSelectionBar(
	state *State,
	data Data,
	o Options,
	file File,
	fileKey threadcore.ChangeEntryKey,
	entry *changeDiffEntry,
	sel editor.DiffLineRange,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	lo, hi := threadcore.NormalizeLineRange(sel.Start, sel.End)
	source := sourceOf(data, file)
	current := func() bool {
		r, ok := entry.state.SelectedLines()
		return ok && r == sel && entry.source == source && state.diffEntries[fileKey] == entry && source.matches(derefChangesData(panelchrome.PeekPtr(state.source)))
	}
	rangeLabel := formatLineRangeLabelLive(c, sel.Side, lo+1, hi+1)

	ui.Row().Key("selection-bar").Style(
		s.Width(s.Fill),
		s.Height(changesSelectionBarHeight),
		s.MinWidth(0),
		s.Padding(0, theme.SpaceTight),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
		paintutil.SurfaceRaised(tokens),
		panelchrome.SeamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		ui.Text(rangeLabel).Key("sel-range").Style(
			panelchrome.MonoFont(tokens),
			paintutil.MicroSize(tokens),
			s.FontFeatures("tnum"),
			paintutil.SecondaryText(tokens),
			s.Padding(1, theme.SpaceMicro),
			paintutil.MicroRadius(tokens),
			paintutil.SurfaceSubtle(tokens),
			s.BorderWidth(theme.BorderWidthBase),
			panelchrome.SeamBorderColor(tokens),
			s.SingleLine(true),
			s.NoShrink(true),
		)

		if o.OnAttachToChat != nil {
			attachLabel := i18n.Live(c, "threadPanelChangesAttachToChat")
			onAttach := o.OnAttachToChat
			panelchrome.BindClick(button.Button(attachLabel, button.Options{
				Icon: icons.Paperclip,
				Style: button.Style{
					Variant: button.Neutral,
					Size:    button.Mini,
				},
			}).Key("sel-attach"), func() {
				if !current() {
					return
				}
				defer state.Refresh()
				buf := entry.state.New
				if sel.Side == editor.DiffOld {
					buf = entry.state.Old
					if entry.diffKey.IgnoreWhitespace {
						buf = editor.NewBuffer(file.OldText)
					}
				}
				onAttach(SelectionRef{
					Path:      file.Path,
					Side:      sel.Side,
					StartLine: lo + 1,
					EndLine:   hi + 1,
					Snippet:   extractDiffSnippet(buf, lo, hi),
				})
				entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
			})
		}

		if o.OnAddNote != nil || o.OnSendNoteNow != nil {
			addNoteLabel := i18n.Live(c, "threadPanelChangesAddNote")
			panelchrome.BindClick(button.Button(addNoteLabel, button.Options{
				Icon: icons.MessageSquarePlus,
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
				},
			}).Key("sel-add-note"), func() {
				if !current() {
					return
				}
				defer state.Refresh()
				openInlineDraft(state, o.Prefs, source, fileKey, sel.Side, lo, hi)
				entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
			})
		}

		ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)

		clearLabel := i18n.Live(c, "threadPanelChangesClearSelection")
		panelchrome.BindClick(button.IconButton(clearLabel, icons.X(), button.Style{
			Variant: button.Quiet,
			Size:    button.Mini,
		}).Key("sel-clear"), func() {
			if !current() {
				return
			}
			defer state.Refresh()
			entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
		})
	})
}

func configureDiffAnnotations(
	state *State,
	data Data,
	o Options,
	file File,
	fileKey threadcore.ChangeEntryKey,
	entry *changeDiffEntry,
	fileNotes []indexedReviewNote,
) bool {
	canComment := o.OnAddNote != nil || o.OnSendNoteNow != nil
	commentChanged := entry.canComment != canComment
	entry.canComment = canComment
	if canComment {
		entry.state.RenderGutterButton = func(btn ui.Element, line editor.DiffLineRange) {
			readers.Untrack(func() {
				editor.DefaultGutterButton(btn, line)
			})
			btn.Role(ui.RoleButton)
		}
		source := sourceOf(data, file)
		entry.state.OnGutterButton = func(r editor.DiffLineRange) {
			if entry.source != source || state.diffEntries[fileKey] != entry || !source.matches(derefChangesData(panelchrome.PeekPtr(state.source))) {
				return
			}
			defer state.Refresh()
			openInlineDraft(state, o.Prefs, source, fileKey, r.Side, r.Start, r.End)
		}
	} else {
		entry.state.OnGutterButton = nil
		entry.state.RenderGutterButton = nil
	}

	var anns []editor.DiffAnnotation
	var savedByKey map[string]ReviewNote
	for _, item := range fileNotes {
		note := item.Note
		if note.Line <= 0 {
			continue
		}
		side := editor.DiffNew
		buf := entry.state.New
		if note.OldSide {
			side = editor.DiffOld
			buf = entry.state.Old
		}
		if buf == nil || buf.Len() == 0 || buf.LineCount() <= 0 {
			continue
		}
		anchorLine := note.Line - 1
		if note.EndLine > note.Line {
			anchorLine = note.EndLine - 1
		}
		key := keyutil.SafeKey(fmt.Sprintf("note-%d-", item.Index), note.ID)
		if savedByKey == nil {
			savedByKey = make(map[string]ReviewNote)
		}
		savedByKey[key] = note
		anns = append(anns, editor.DiffAnnotation{
			Side:   side,
			Line:   clampAnnotationLine(buf, anchorLine),
			Height: changesSavedNoteAnnHeight,
			Key:    key,
		})
	}

	draftKey := ""
	d := state.draft
	hasDraft := canComment && d != nil && !d.stale && d.fileKey == fileKey && d.reviewSource == entry.source
	if hasDraft {
		buf := entry.state.New
		if d.side == editor.DiffOld {
			buf = entry.state.Old
		}
		if buf != nil && buf.Len() > 0 && buf.LineCount() > 0 {
			draftKey = fmt.Sprintf("draft:%d:%d:%d", d.side, d.start, d.end)
			anns = append(anns, editor.DiffAnnotation{
				Side:   d.side,
				Line:   clampAnnotationLine(buf, d.end),
				Height: changesDraftAnnHeight,
				Key:    draftKey,
			})
		}
	}

	sameAnns := slices.Equal(entry.state.Annotations, anns) && maps.Equal(entry.savedNotes, savedByKey)
	entry.savedNotes = savedByKey
	entry.state.Annotations = anns
	if len(anns) == 0 {
		entry.state.RenderAnnotation = nil
		return commentChanged || !sameAnns
	}

	capturedDraftKey := draftKey
	entry.state.RenderAnnotation = func(a editor.DiffAnnotation) {
		k, _ := a.Key.(string)
		if capturedDraftKey != "" && k == capturedDraftKey {
			renderInlineDraftCard(state, o)
			return
		}
		if note, ok := entry.savedNotes[k]; ok {
			renderInlineSavedNote(note, o.OnDeleteNote)
		}
	}
	return commentChanged || !sameAnns
}

func renderInlineSavedNote(note ReviewNote, onDelete func(string)) {
	c := ui.Current()
	tokens := theme.TokensOf()
	side := editor.DiffNew
	if note.OldSide {
		side = editor.DiffOld
	}
	rangeLabel := formatLineRangeLabelLive(c, side, note.Line, note.EndLine)

	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.SpaceHairline, theme.SpaceTight)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.Padding(theme.SpaceMicro, theme.SpaceTight),
			s.Gap(theme.SpaceHairline),
			paintutil.SurfaceRaised(tokens),
			s.BorderWidth(theme.BorderWidthBase),
			paintutil.BorderBase(tokens),
			paintutil.ControlRadius(tokens),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Row().Key("note-head").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				if note.Line > 0 {
					ui.Text(rangeLabel).Key("note-range").Style(panelchrome.MonoFont(tokens), panelchrome.MutedMicro(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
				}
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)
				if onDelete != nil && note.ID != "" {
					delLabel := i18n.Live(c, "threadPanelChangesDeleteNote")
					id := note.ID
					panelchrome.BindClick(button.IconButton(delLabel, icons.Trash2(), button.Style{
						Variant: button.Quiet,
						Size:    button.Mini,
					}).Key("note-delete"), func() {
						onDelete(id)
					})
				}
			})
			ui.Text(note.Body).Key("note-body").Style(panelchrome.PrimaryCaption(tokens), s.Width(s.Fill), s.MinWidth(0)).Selectable()
		})
	})
}

func renderInlineDraftCard(state *State, o Options) {
	d := state.draft
	if d == nil {
		return
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	rangeLabel := formatLineRangeLabelLive(c, d.side, d.start+1, d.end+1)
	draft := panelchrome.FieldString(&d.text)
	emptyDraft := func() bool { return strings.TrimSpace(draft.Get()) == "" }

	submit := func(send func(ReviewNote)) {
		if send == nil || state.draft != d || d.stale || !d.matches(derefChangesData(panelchrome.PeekPtr(state.source))) {
			return
		}
		body := strings.TrimSpace(draft.Peek())
		if body == "" {
			return
		}
		note := buildDraftNote(d, body)
		clearInlineDraft(state)
		defer state.Refresh()
		send(note)
	}
	cancel := func() {
		if state.draft == d && !d.stale {
			clearInlineDraft(state)
			state.Refresh()
		}
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.SpaceHairline, theme.SpaceTight)).Children(func() {
		ui.Column().Key("draft-card").Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.Padding(theme.SpaceMicro, theme.SpaceTight),
			s.Gap(theme.SpaceMicro),
			paintutil.SurfaceRaised(tokens),
			s.BorderWidth(theme.BorderWidthBase),
			paintutil.BorderBase(tokens),
			paintutil.ControlRadius(tokens),
		).Children(func() {
			ed := textarea.TextArea(draft, textarea.Options{
				Label:       i18n.Live(c, "threadPanelChangesAddNote"),
				Placeholder: i18n.Live(c, "threadPanelChangesNotePlaceholder"),
				MinLines:    2,
				MaxLines:    2,
				FillHeight:  true,
			})
			ed.Key("draft-input").Ref(&state.draftInputHandle)
			ui.OnCleanup(func() {
				if state.draftInputHandle == ed.Element {
					state.draftInputHandle = ui.Element{}
				}
			})

			preedit := overlay.TrackPreedit(ed, nil)
			ed.OnTextKey(func(k ui.TextKey) bool {
				composing := overlay.TextKeyComposing(k, preedit.Marked())
				if k.Key == ui.KeyEnter && k.Mods&(ui.Ctrl|ui.Super) != 0 && k.Mods&(ui.Alt|ui.Shift) == 0 {
					if composing {
						return false
					}
					if o.OnAddNote != nil {
						submit(o.OnAddNote)
					} else {
						submit(o.OnSendNoteNow)
					}
					return true
				}
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					if composing {
						return false
					}
					cancel()
					return true
				}
				return false
			})

			if d.focusPending {
				panelchrome.FocusWhenMounted(ed.Element)
				d.focusPending = false
			}

			ui.Row().Key("draft-footer").Style(s.Width(s.Fill), s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Text(rangeLabel).Key("draft-range").Style(panelchrome.MonoFont(tokens), panelchrome.MutedMicro(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)

				panelchrome.BindClick(button.Button(i18n.Live(c, "threadPanelChangesCancel"), button.Options{
					Style: button.Style{
						Variant: button.Quiet,
						Size:    button.Mini,
					},
				}).Key("draft-cancel"), cancel)

				if o.OnAddNote != nil {
					onAdd := o.OnAddNote
					panelchrome.BindClick(button.Button(i18n.Live(c, "threadPanelChangesAddToQueue"), button.Options{
						Style: button.Style{
							Variant: button.Neutral,
							Size:    button.Mini,
						},
					}).Disabled(emptyDraft).Key("draft-add"), func() {
						submit(onAdd)
					})
				}

				if o.OnSendNoteNow != nil {
					onSendNow := o.OnSendNoteNow
					panelchrome.BindClick(button.Button(i18n.Live(c, "threadPanelChangesSendNow"), button.Options{
						Style: button.Style{
							Variant: button.Primary,
							Size:    button.Mini,
						},
					}).Disabled(emptyDraft).Key("draft-send-now"), func() {
						submit(onSendNow)
					})
				}
			})
		})
	})
}

func renderChangesNotesTray(
	state *State,
	prefs *Prefs,
	traySnap ui.Reader[*changesViewSnap],
	o Options,
) {
	c := ui.Current()
	tokens := theme.TokensOf()

	notesOpen := ui.NewMemo(func() bool {
		_ = traySnap.Get()
		return state.NotesOpen
	})

	ui.Show(func() bool { return len(traySnap.Get().data.Notes) > 0 }, func() {
		ui.Column().Key("notes-tray").Style(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.MinWidth(0),
			paintutil.SurfaceSubtle(tokens),
			panelchrome.SeamBorderColor(tokens),
			s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		).Children(func() {
			// Keep the toolbar mounted across unrelated file and viewport updates.
			type barKey struct {
				first         *ReviewNote
				total, active int
				open, wide    bool
			}
			mount.KeyedAny(func() any {
				snap := traySnap.Get()
				notes := snap.data.Notes
				return barKey{&notes[0], len(notes), clampNoteIndex(state.ActiveNoteIndex, len(notes)), state.NotesOpen, snap.panelWidth >= panelchrome.WideSplitThreshold}
			}, func(value any) {
				key := value.(barKey)
				wide, total, activeIdx := key.wide, key.total, key.active
				step := func(delta int) {
					defer state.Refresh()
					snap := traySnap.Peek()
					stepReviewNote(state, prefs, snap.data, snap.dupPaths, delta, o.OnSelectFile)
				}
				title := panelchrome.TextLive("threadPanelChangesNotes", map[string]any{"count": total})
				copyLabel := i18n.Live(c, "threadPanelChangesCopyNotes")
				sendLabel := panelchrome.TextLive("threadPanelChangesSendNotesCount", map[string]any{"count": total})
				formatted := func() string { return formatReviewNotes(traySnap.Peek().data.Notes) }
				navDisabled := total <= 1

				chevron := icons.ChevronUp()
				if state.NotesOpen {
					chevron = icons.ChevronDown()
				}

				ui.Row().Key("notes-bar").Style(s.Width(s.Fill), s.Height(changesNotesTrayHeight), s.MinWidth(0), s.Padding(0, theme.SpaceTight), s.Gap(theme.SpaceHairline), s.Align(s.Center)).Children(func() {
					panelchrome.BindClick(button.Button(title, button.Options{
						Icon: func() *ui.SVG { return chevron },
						Style: button.Style{
							Variant: button.Quiet,
							Size:    button.Compact,
						},
					}).Key("notes-toggle").Style(s.MinWidth(0), s.Shrink(1)).Expanded(state.NotesOpen), func() {
						defer state.Refresh()
						state.NotesOpen = !state.NotesOpen
					})

					ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)

					panelchrome.BindClick(button.IconButton(func() string { return title() + " ↑" }, icons.ChevronUp(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Disabled(navDisabled).Key("note-prev"), func() {
						step(-1)
					})
					if wide {
						ui.Textf("%d/%d", activeIdx+1, total).Key("note-counter").
							Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
					}
					panelchrome.BindClick(button.IconButton(func() string { return title() + " ↓" }, icons.ChevronDown(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Disabled(navDisabled).Key("note-next"), func() {
						step(1)
					})

					button.CopyButton(copyLabel, formatted, button.CopyButtonOptions{
						SourceVersion: func() int { return 0 }, // A new notes slice remounts the toolbar.
						Style: button.Style{
							Variant:  button.Quiet,
							Size:     button.Compact,
							IconOnly: !wide,
						},
					}).Key("copy-notes").Style(s.AlignSelf(s.Center))

					panelchrome.BindClick(button.Button(sendLabel, button.Options{
						Icon: icons.Send,
						Style: button.Style{
							Variant: button.Primary,
							Size:    button.Compact,
						},
					}).Disabled(o.OnSendNotes == nil).Key("send-notes"), func() {
						if o.OnSendNotes != nil {
							data := traySnap.Peek().data
							notes := slices.Clone(data.Notes)
							for i, note := range notes {
								notes[i] = state.noteSources[data.Scope].complete(note)
								if note.Staged != nil {
									staged := *note.Staged
									notes[i].Staged = &staged
								}
							}
							o.OnSendNotes(notes)
						}
					})
				})
			})

			ui.Show(notesOpen, func() {
				ui.ScrollView().Key("notes-scroll").TrackScroll(panelchrome.ScrollState(&state.notesScroll)).
					Style(
						s.Width(s.Fill),
						s.MaxHeight(changesNotesMaxHeight),
						s.MinWidth(0),
						panelchrome.SeamBorderColor(tokens),
						s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
					).Children(func() {
					ui.DynamicOn(traySnap.Get, func(snap *changesViewSnap) {
						data := snap.data
						dupPaths := snap.dupPaths
						total := len(data.Notes)
						if total == 0 {
							return
						}
						currentNotes := make(map[int]bool, total)
						for _, items := range snap.notesByKey {
							for _, item := range items {
								currentNotes[item.Index] = true
							}
						}
						activeIdx := clampNoteIndex(state.ActiveNoteIndex, total)
						ui.Column().Key("notes-items").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro, theme.SpaceTight), s.Gap(theme.SpaceMicro)).Children(func() {
							seenIDs := make(map[string]int, len(data.Notes))
							for i, note := range data.Notes {
								base := fmt.Sprintf("idx:%d", i)
								if note.ID != "" {
									base = "id:" + note.ID
								}
								key := base
								if n := seenIDs[base]; n > 0 {
									key = fmt.Sprintf("%s#%d", base, n)
								}
								seenIDs[base]++

								idx := i
								current := note
								isActive := idx == activeIdx
								row := ui.Column().Key(keyutil.SafeKey("note-row-", key)).Style(
									s.Width(s.Fill),
									s.MinWidth(0),
									s.Padding(theme.SpaceMicro, theme.SpaceTight),
									s.Gap(theme.SpaceHairline),
									paintutil.ControlRadius(tokens),
									s.BorderWidth(theme.BorderWidthBase),
								)
								if isActive {
									row.Style(
										s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Selection.Surface })),
										s.BorderColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Selection.Border })),
									)
								} else {
									row.Style(
										s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
										panelchrome.SeamBorderColor(tokens),
									)
								}
								row.Children(func() {
									loc := formatNoteLocation(current)
									stale := !currentNotes[idx] && (current.Revision != "" || len(state.noteSources[data.Scope][noteIdentity(current)]) > 0)
									ui.Row().Key("row-head").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
										if loc != "" {
											panelchrome.BindClick(button.Button(loc, button.Options{
												Icon: icons.MessageSquare,
												Style: button.Style{
													Variant: button.Quiet,
													Size:    button.Mini,
												},
											}).Key("jump").Disabled(stale).Style(s.Padding(0, theme.SpaceHairline), panelchrome.MonoFont(tokens)), func() {
												defer state.Refresh()
												jumpToReviewNote(state, prefs, data, dupPaths, idx, o.OnSelectFile)
											})
										}
										ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)
										if o.OnDeleteNote != nil && current.ID != "" {
											delLabel := i18n.Live(c, "threadPanelChangesDeleteNote")
											id := current.ID
											panelchrome.BindClick(button.IconButton(delLabel, icons.Trash2(), button.Style{
												Variant: button.Quiet,
												Size:    button.Mini,
											}).Key("delete"), func() {
												o.OnDeleteNote(id)
											})
										}
									})
									if stale {
										surface.Banner(surface.BannerOptions{
											Message: i18n.Live(c, "annotationChanged"), Wrap: true, Role: ui.RoleStatus, Actions: func() {
												button.CopyButton(i18n.Live(c, "copy"), current.Body, button.CopyButtonOptions{Style: button.Style{Size: button.Mini}})
											},
										}).Style(s.Width(s.Fill), s.NoShrink(true))
									}
									if current.Body != "" {
										ui.Text(current.Body).Style(panelchrome.PrimaryCaption(tokens), s.Width(s.Fill), s.MinWidth(0))
									}
								})
							}
						})
					})
				})
			})
		})
	})
}

func clampNoteIndex(index, total int) int {
	return threadcore.ClampNoteIndex(index, total)
}

func stepReviewNote(state *State, prefs *Prefs, data Data, dupPaths map[string]bool, delta int, onSelect func(string)) {
	total := len(data.Notes)
	if total <= 1 {
		return
	}
	next := threadcore.StepNoteIndex(state.ActiveNoteIndex, total, delta)
	jumpToReviewNote(state, prefs, data, dupPaths, next, onSelect)
}

func jumpToReviewNote(state *State, prefs *Prefs, data Data, dupPaths map[string]bool, index int, onSelect func(string)) {
	state.cancelJump()
	total := len(data.Notes)
	if total == 0 {
		return
	}
	idx := clampNoteIndex(index, total)
	state.ActiveNoteIndex = idx
	note := data.Notes[idx]
	if note.Path == "" {
		return
	}
	var file File
	var ok bool
	if data.AllowStaging && note.Staged != nil {
		for _, f := range data.Files {
			if f.Path == note.Path && f.Staged == *note.Staged {
				file = f
				ok = true
				break
			}
		}
	} else {
		file, ok = findChangeFile(data.Files, note.Path, state.selectedStaged, state.hasSelectedStaged)
	}
	if !ok || (prefs != nil && prefs.HideTests && file.IsTest) {
		return
	}
	if !state.noteSources[data.Scope].matches(note, sourceOf(data, file), dupPaths[file.Path]) {
		return
	}
	jumpToChangeFile(state, prefs, file, data.AllowStaging, dupPaths, onSelect)
	if note.Line > 0 {
		state.pendingScrollFileKey = changeFileKey(file, data.AllowStaging, dupPaths)
		state.pendingScrollLine = note.Line
		state.pendingScrollOld = note.OldSide
	}
}

func formatNoteLocation(note ReviewNote) string {
	return threadcore.FormatNoteLocation(note.Path, note.Line, note.EndLine)
}

func formatReviewNotes(notes []ReviewNote) string {
	return threadcore.FormatReviewNotes(len(notes), func(i int) (string, int, int, string) {
		n := notes[i]
		return n.Path, n.Line, n.EndLine, n.Body
	})
}
