package changespanel

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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

func openInlineDraft(state *State, o Options, source threadcore.ChangeFileIdentity, oldText, newText string, fileKey threadcore.ChangeEntryKey, side editor.DiffSide, start, end int) {
	state.finishEdit(o)
	if state.staleEdit != "" || !fileMatchesIdentity(derefChangesData(panelchrome.PeekPtr(state.source)), source) {
		return
	}
	lo, hi := threadcore.NormalizeLineRange(start, end)
	if d := state.draft; d != nil {
		if d.stale {
			return
		}
		if strings.TrimSpace(d.text) != "" || (d.ChangeFileIdentity == source && d.side == side && d.start == lo && d.end == hi) {
			if input := state.draftInputHandle; input.Valid() {
				input.Focus(ui.FocusOptions{PreventScroll: true})
				input.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, NearestContainer: true})
			} else {
				data := derefChangesData(panelchrome.PeekPtr(state.source))
				file, ok := findChangeFile(data.Files, d.Path, d.Staged, d.AllowStaging)
				if !ok {
					return
				}
				d.focusPending = true
				d.reveal = true
				if !state.ShowFullFile[d.Path] && d.fullContext {
					d.revealContext = true
				}
				state.revealChangeFile(o.Prefs, file, d.fileKey)
				state.pendingScrollFileKey = d.fileKey
				state.pendingScrollSource = d.ChangeFileIdentity
				state.pendingScrollLine = d.end + 1
				state.pendingScrollOld = d.side == editor.DiffOld
			}
			return
		}
	}
	state.draft = &inlineDraft{
		ChangeFileIdentity: source,
		oldText:            oldText,
		newText:            newText,
		fileKey:            fileKey,
		side:               side,
		start:              lo,
		end:                hi,
		focusPending:       true,
		fullContext:        state.ShowFullFile[source.Path],
	}
}

func clearInlineDraft(state *State) {
	state.draft = nil
	state.draftInputHandle = ui.Element{}
}

func validateInlineDraft(state *State, data Data, identities []threadcore.ChangeFileIdentity, dupPaths map[string]bool) {
	d := state.draft
	if d == nil || d.stale {
		return
	}
	idx := threadcore.FindChangeFileIndex(len(data.Files), d.Path, d.Staged, d.AllowStaging, func(i int) (string, bool) {
		return data.Files[i].Path, data.Files[i].Staged
	})
	if idx >= 0 && d.SameContent(identities[idx], false, false) {
		d.Revision = identities[idx].Revision
		d.fileKey = threadcore.ChangeEntryKeyOf(d.Path, d.Staged, data.AllowStaging, dupPaths)
		return
	}
	d.stale = true
	d.oldText, d.newText = "", ""
	if strings.TrimSpace(d.text) == "" {
		clearInlineDraft(state)
	}
}

func renderStaleDrafts(state *State, content ui.Reader[*changesViewSnap]) {
	c := ui.Current()
	show := func(text func() string, clear func()) {
		ui.DynamicOn(func() string { _ = content.Get(); return text() }, func(body string) {
			if body == "" {
				return
			}
			surface.Banner(surface.BannerOptions{
				Message: i18n.Live(c, "annotationChanged"), Wrap: true, Role: ui.RoleStatus,
				Actions: func() {
					panelchrome.BindClick(button.Button(i18n.Live(c, "threadPanelFilesCloseTab"), button.Options{Style: button.Style{Size: button.Mini, Variant: button.Quiet}}), func() {
						if body == text() {
							clear()
							state.Refresh()
						}
					})
					button.CopyButton(i18n.Live(c, "copy"), body, button.CopyButtonOptions{Style: button.Style{Size: button.Mini}}).Style(s.AlignSelf(s.Center))
				},
			}).Style(s.Width(s.Fill), s.NoShrink(true))
		})
	}
	show(func() string {
		if d := state.draft; d != nil && d.stale {
			return d.text
		}
		return ""
	}, func() { clearInlineDraft(state) })
	show(func() string { return state.staleEdit }, func() { state.staleEdit = "" })
}

func buildDraftNote(d *inlineDraft, body string) ReviewNote {
	note := ReviewNote{
		Path:    d.Path,
		Line:    d.start + 1,
		OldSide: d.side == editor.DiffOld,
		Body:    body,
	}
	if d.AllowStaging {
		staged := d.Staged
		note.Staged = &staged
	}
	if d.end > d.start {
		note.EndLine = d.end + 1
	}
	note.Revision = d.Revision
	note.Snippet = excerptLines(d.oldText, d.newText, note)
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
	model ui.Reader[*changesStreamModel],
	o Options,
	file File,
	source threadcore.ChangeFileIdentity,
	fileKey threadcore.ChangeEntryKey,
	entry *changeDiffEntry,
	selection ui.Reader[diffLineSelection],
	handoff *mount.HandoffOnRemoval,
) {
	c := ui.Current()
	tokens := theme.TokensOf()
	current := func() (editor.DiffLineRange, bool) {
		r, ok := entry.state.SelectedLines()
		sel := selection.Peek()
		return r, ok && sel.entry == entry && sel.lines == r && entry.source == source &&
			state.diffEntries[fileKey] == entry && fileMatchesIdentity(derefChangesData(panelchrome.PeekPtr(state.source)), source)
	}
	rangeLabel := func() string {
		r := selection.Get().lines
		lo, hi := threadcore.NormalizeLineRange(r.Start, r.End)
		return formatLineRangeLabelLive(c, r.Side, lo+1, hi+1)()
	}
	bar := ui.Row().Key("selection-bar").KeepFocus()
	handoff.WatchWithin(bar)
	bar.Style(
		s.Shrink(1),
		s.Height(changesSelectionBarHeight),
		s.MinWidth(0),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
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
			}).Key("sel-attach").Style(s.Shrink(1), s.MinWidth(0)), func() {
				sel, ok := current()
				if !ok {
					return
				}
				defer state.Refresh()
				lo, hi := threadcore.NormalizeLineRange(sel.Start, sel.End)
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
			blocked := func() bool {
				_ = model.Get()
				return state.draft != nil && state.draft.stale
			}
			addNoteLabel := i18n.Live(c, "threadPanelChangesAddNote")
			panelchrome.BindClick(button.Button(addNoteLabel, button.Options{
				Icon: icons.MessageSquarePlus,
				Style: button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
				},
			}).Key("sel-add-note").Style(s.Shrink(1), s.MinWidth(0)).Disabled(blocked), func() {
				sel, ok := current()
				if !ok || ui.Untrack(blocked) {
					return
				}
				defer state.Refresh()
				openInlineDraft(state, o, source, file.OldText, file.NewText, fileKey, sel.Side, sel.Start, sel.End)
				entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
			})
		}

		clearLabel := i18n.Live(c, "threadPanelChangesClearSelection")
		panelchrome.BindClick(button.IconButton(clearLabel, icons.X(), button.Style{
			Variant: button.Quiet,
			Size:    button.Mini,
		}).Key("sel-clear").Style(s.NoShrink(true)), func() {
			if _, ok := current(); !ok {
				return
			}
			defer state.Refresh()
			entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
		})
	})
}

type noteView struct {
	blocked bool
	body    string
	edit    *noteEdit
}
type savedAnnotation struct {
	view  *ui.Signal[noteView]
	note  ReviewNote
	index int
}

func configureDiffAnnotations(
	state *State,
	data Data,
	o Options,
	file File,
	source threadcore.ChangeFileIdentity,
	fileKey threadcore.ChangeEntryKey,
	entry *changeDiffEntry,
	fileNotes []indexedReviewNote,
	refresh func(),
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
		entry.state.OnGutterButton = func(r editor.DiffLineRange) {
			if entry.source != source || state.diffEntries[fileKey] != entry || !fileMatchesIdentity(derefChangesData(panelchrome.PeekPtr(state.source)), source) {
				return
			}
			defer state.Refresh()
			openInlineDraft(state, o, source, file.OldText, file.NewText, fileKey, r.Side, r.Start, r.End)
		}
	} else {
		entry.state.OnGutterButton = nil
		entry.state.RenderGutterButton = nil
	}

	var anns []editor.DiffAnnotation
	var savedByKey map[string]savedAnnotation
	seen := make(keyutil.Occurrences)
	origin := source.ChangeFileOrigin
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
		endLine := 0
		if note.EndLine > note.Line {
			anchorLine = note.EndLine - 1
			endLine = note.EndLine
		}
		// MyGo retains the mounted card and its actions for the life of the key.
		noteRev := state.noteSources[data.Scope].complete(data.RootPath, note).Revision
		bodyKey := note.Body
		editable := o.OnEditNote != nil && note.ID != ""
		if editable {
			bodyKey = ""
		}
		identity := keyutil.HashKey(
			fmt.Sprintf("note-%d-%d-%d-%d-%t-%t-", side, note.Line, endLine, origin.Kind, origin.AllowStaging, origin.Staged),
			origin.RootPath, string(origin.Scope), origin.OldPath, file.Revision, noteRev, note.ID, bodyKey,
		)
		key := fmt.Sprintf("%s-%d", identity, seen.Next(identity).Index)
		if savedByKey == nil {
			savedByKey = make(map[string]savedAnnotation)
		}
		height := changesInitialNoteHeight
		previous, ok := entry.savedNotes[key]
		if ok {
			height = entry.state.Annotations[previous.index].Height
		}
		view := previous.view
		if editable {
			v := noteView{body: note.Body, blocked: state.staleEdit != ""}
			if e := state.edit; e != nil && e.card == key && e.source == source {
				v.edit = e
			}
			if view == nil {
				view = ui.NewSignal(v).OwnedWrite()
			} else {
				view.Set(v)
			}
		}
		savedByKey[key] = savedAnnotation{view: view, note: note, index: len(anns)}
		anns = append(anns, editor.DiffAnnotation{
			Side:   side,
			Line:   clampAnnotationLine(buf, anchorLine),
			Height: height,
			Key:    key,
		})
	}

	draftKey := ""
	d := state.draft
	hasDraft := canComment && d != nil && !d.stale && d.fileKey == fileKey && d.ChangeFileIdentity == entry.source
	if hasDraft {
		buf := entry.state.New
		if d.side == editor.DiffOld {
			buf = entry.state.Old
		}
		if buf != nil && buf.Len() > 0 && buf.LineCount() > 0 {
			draftKey = fmt.Sprintf("draft:%d:%d:%d", d.side, d.start, d.end)
			height := changesDraftAnnHeight
			if prev := entry.state.Annotations; len(prev) > 0 && prev[len(prev)-1].Key == draftKey {
				height = prev[len(prev)-1].Height
			}
			anns = append(anns, editor.DiffAnnotation{
				Side:   d.side,
				Line:   clampAnnotationLine(buf, d.end),
				Height: height,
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

	entry.state.RenderAnnotation = func(a editor.DiffAnnotation) {
		k, _ := a.Key.(string)
		var card ui.Element
		if draftKey != "" && k == draftKey && state.draft == d {
			card = renderInlineDraftCard(state, o, d)
		} else if saved, ok := entry.savedNotes[k]; ok {
			card = renderSavedCard(state, o, entry, k, saved)
		} else {
			return
		}
		var size ui.Size
		mount.WatchSize(card, &size, func(_, heightChanged bool) {
			if !heightChanged {
				return
			}
			// The draft follows all saved annotations and can move as notes change.
			i := len(entry.state.Annotations) - 1
			if saved, ok := entry.savedNotes[k]; ok {
				i = saved.index
			}
			if i < 0 || entry.state.Annotations[i].Key != k {
				return
			}
			ann := &entry.state.Annotations[i]
			if ann.Height != size.Height {
				ann.Height = size.Height
				refresh()
			}
		})
	}
	return commentChanged || !sameAnns
}

func renderInlineDraftCard(state *State, o Options, d *inlineDraft) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	rangeLabel := formatLineRangeLabelLive(c, d.side, d.start+1, d.end+1)
	draft := panelchrome.FieldString(&d.text)
	emptyDraft := func() bool { return strings.TrimSpace(draft.Get()) == "" }

	submit := func(send func(ReviewNote)) {
		if send == nil || state.draft != d || d.stale || !fileMatchesIdentity(derefChangesData(panelchrome.PeekPtr(state.source)), d.ChangeFileIdentity) {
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
	return ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.MinHeight(changesDraftAnnHeight), s.Padding(theme.SpaceHairline, theme.SpaceTight)).Children(func() {
		if d.focusPending {
			// Include the clearance below the card without changing the annotation height.
			ui.Box().Style(s.Position(s.Absolute), s.Insets(0, 0, -theme.SpaceTight)).
				AccessHidden(true).IgnoreInput(true).ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
		ui.Column().Key("draft-card").Style(
			s.Width(s.Fill),
			s.NoShrink(true), s.Grow(1),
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

			bindNoteKeys(ed, func() {
				if o.OnAddNote != nil {
					submit(o.OnAddNote)
				} else {
					submit(o.OnSendNoteNow)
				}
			}, func() {
				if strings.TrimSpace(draft.Peek()) == "" {
					cancel()
				} else if entry := state.diffEntries[d.fileKey]; entry != nil {
					entry.state.Focus()
				}
			})

			if d.focusPending {
				panelchrome.FocusWhenMounted(ed.Element)
				d.focusPending = false
			}

			ui.Row().Key("draft-footer").Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.End), s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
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
				total, active int
				open, wide    bool
			}
			mount.KeyedAny(func() any {
				snap := traySnap.Get()
				notes := snap.data.Notes
				return barKey{len(notes), clampNoteIndex(state.ActiveNoteIndex, len(notes)), state.NotesOpen, snap.panelWidth >= panelchrome.WideSplitThreshold}
			}, func(value any) {
				key := value.(barKey)
				wide, total, activeIdx := key.wide, key.total, key.active
				step := func(delta int) {
					defer state.Refresh()
					snap := traySnap.Peek()
					stepReviewNote(state, prefs, snap, delta, o.OnSelectFile)
				}
				title := panelchrome.TextLive("threadPanelChangesNotes", map[string]any{"count": total})
				copyLabel := i18n.Live(c, "threadPanelChangesCopyNotes")
				sendLabel := panelchrome.TextLive("threadPanelChangesSendNotesCount", map[string]any{"count": total})
				latest := func() Data {
					state.finishEdit(o)
					data := derefChangesData(panelchrome.PeekPtr(state.source))
					data.Scope = changesActiveScope(data)
					return state.applyNoteEdits(data)
				}
				// Copy may commit an edit. Treat its own snapshot as the receipt baseline.
				var baseline []ReviewNote
				version := readers.VersionMemo(func() bool {
					notes := traySnap.Get().data.Notes
					if slices.EqualFunc(baseline, notes, func(a, b ReviewNote) bool {
						return a.Path == b.Path && a.Line == b.Line && a.EndLine == b.EndLine && a.Body == b.Body
					}) {
						return false
					}
					baseline = notes
					return true
				})
				formatted := func() string {
					baseline = latest().Notes
					return formatReviewNotes(baseline)
				}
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
						SourceVersion: func() int { return int(version.Get()) },
						RetainFocus:   true,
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
							data := latest()
							notes := slices.Clone(data.Notes)
							for i, note := range notes {
								notes[i] = state.noteSources[data.Scope].complete(data.RootPath, note)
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
									stale := !currentNotes[idx] && (current.Revision != "" || (current.Line > 0 && current.Snippet != "") || len(state.noteSources[data.Scope][noteIdentity(data.RootPath, current)]) > 0)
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
												jumpToReviewNote(state, prefs, snap, idx, o.OnSelectFile)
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
									showBody := current.Body != ""
									body := prop.Str(current.Body)
									if e := state.edit; e != nil && e.key == noteIdentity(data.RootPath, current) {
										showBody = true
										body = func() string {
											text := e.text.Get()
											if strings.TrimSpace(text) == "" {
												return e.original
											}
											return text
										}
									}
									if showBody {
										ui.Text(body).Style(panelchrome.PrimaryCaption(tokens), s.Width(s.Fill), s.MinWidth(0))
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

func stepReviewNote(state *State, prefs *Prefs, snap *changesViewSnap, delta int, onSelect func(string)) {
	total := len(snap.data.Notes)
	if total <= 1 {
		return
	}
	next := threadcore.StepNoteIndex(state.ActiveNoteIndex, total, delta)
	jumpToReviewNote(state, prefs, snap, next, onSelect)
}

func jumpToReviewNote(state *State, prefs *Prefs, snap *changesViewSnap, index int, onSelect func(string)) {
	state.cancelJump()
	data, dupPaths := snap.data, snap.dupPaths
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
	side, prefer := state.selectedStaged, state.hasSelectedStaged
	if data.AllowStaging && note.Staged != nil {
		side, prefer = *note.Staged, true
	}
	anchors := state.noteSources[data.Scope][noteIdentity(data.RootPath, note)]
	var file File
	var fileID threadcore.ChangeFileIdentity
	ok := false
	for i, candidate := range data.Files {
		if _, _, matched := matchNoteFile(data, candidate, snap.identities[i], dupPaths[candidate.Path], note, anchors); !matched {
			continue
		}
		if !ok || (prefer && candidate.Staged == side) {
			file, fileID, ok = candidate, snap.identities[i], true
			if prefer && candidate.Staged == side {
				break
			}
		}
	}
	if !ok || isHiddenTestFile(file, prefs != nil && prefs.HideTests, state.draft) {
		return
	}
	jumpToChangeFile(state, prefs, file, data.AllowStaging, dupPaths, onSelect)
	if note.Line > 0 {
		state.pendingScrollFileKey = changeFileKey(file, data.AllowStaging, dupPaths)
		state.pendingScrollSource = fileID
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
