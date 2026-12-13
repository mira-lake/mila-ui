package threadpanel

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func openInlineDraft(state *ChangesState, scope ChangeScope, file ChangeFile, fileKey threadcore.ChangeEntryKey, allowStaging bool, side editor.DiffSide, start, end int) {
	lo, hi := threadcore.NormalizeLineRange(start, end)
	state.draftActive = true
	state.draftPath = file.Path
	state.draftFileKey = fileKey
	state.draftRevision = file.Revision
	state.draftScope = scope
	state.draftStaged = file.Staged
	state.draftHasStaged = allowStaging
	state.draftSide = side
	state.draftStart = lo
	state.draftEnd = hi
	state.draftText = ""
	state.draftFocusPending = true
}

func clearInlineDraft(state *ChangesState) {
	state.draftActive = false
	state.draftPath = ""
	state.draftFileKey = threadcore.ChangeEntryKey{}
	state.draftRevision = ""
	state.draftScope = ""
	state.draftStaged = false
	state.draftHasStaged = false
	state.draftText = ""
	state.draftFocusPending = false
}

func validateInlineDraft(state *ChangesState, data ChangesData, dupPaths map[string]bool) {
	if !state.draftActive {
		return
	}
	if state.draftScope != data.Scope {
		clearInlineDraft(state)
		return
	}
	for i := range data.Files {
		f := data.Files[i]
		if f.Path != state.draftPath {
			continue
		}
		if data.AllowStaging && state.draftHasStaged && f.Staged != state.draftStaged {
			continue
		}
		if f.Revision != state.draftRevision {
			clearInlineDraft(state)
			return
		}
		state.draftFileKey = changeFileKey(f, data.AllowStaging, dupPaths)
		return
	}
	clearInlineDraft(state)
}

type indexedReviewNote struct {
	Index int
	Note  ChangeReviewNote
}

func indexReviewNotesByFileKey(files []ChangeFile, notes []ChangeReviewNote, allowStaging bool, dupPaths map[string]bool) map[threadcore.ChangeEntryKey][]indexedReviewNote {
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

func buildDraftNote(state *ChangesState, body string) ChangeReviewNote {
	note := ChangeReviewNote{
		Path:    state.draftPath,
		Line:    state.draftStart + 1,
		OldSide: state.draftSide == editor.DiffOld,
		Body:    body,
	}
	if state.draftHasStaged {
		staged := state.draftStaged
		note.Staged = &staged
	}
	if state.draftEnd > state.draftStart {
		note.EndLine = state.draftEnd + 1
	}
	return note
}

func formatLineRangeLabel(side editor.DiffSide, startLine, endLine int) string {
	if startLine <= 0 {
		return ""
	}
	rng := fmt.Sprintf("L%d", startLine)
	if endLine > startLine {
		rng = fmt.Sprintf("L%d–L%d", startLine, endLine)
	}
	if side == editor.DiffOld {
		return panelText("threadPanelChangesOldSideTag", nil) + " " + rng
	}
	return rng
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
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	fileKey threadcore.ChangeEntryKey,
	entry *changeDiffEntry,
	sel editor.DiffLineRange,
	reduced bool,
) {
	tok := *theme.TokensOf().Peek()
	lo, hi := threadcore.NormalizeLineRange(sel.Start, sel.End)
	rangeLabel := formatLineRangeLabel(sel.Side, lo+1, hi+1)

	ui.Row().Key("selection-bar").Style(s.Width(s.Fill), s.Height(changesSelectionBarHeight), s.MinWidth(0), s.Padding(0, theme.SpaceTight), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.Background(tok.Surface.Raised), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
		ui.Text(rangeLabel).Key("sel-range").Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Secondary), s.Padding(1, theme.SpaceMicro), s.Radius(tok.Radius.Micro), s.Background(tok.Surface.Subtle), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(seamColor(tok)), s.SingleLine(true), s.NoShrink(true))

		if o.OnAttachToChat != nil {
			attachLabel := panelText("threadPanelChangesAttachToChat", nil)
			onAttach := o.OnAttachToChat
			onPanelClick(button.Button(attachLabel, button.Options{
				Icon: icons.Paperclip(),
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Mini,
					ReduceMotion: reduced,
				},
			}).Key("sel-attach"), func() {
				defer state.Refresh()
				buf := entry.state.New
				if sel.Side == editor.DiffOld {
					buf = entry.state.Old
				}
				onAttach(ChangeSelectionRef{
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
			addNoteLabel := panelText("threadPanelChangesAddNote", nil)
			onPanelClick(button.Button(addNoteLabel, button.Options{
				Icon: icons.MessageSquarePlus(),
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Mini,
					ReduceMotion: reduced,
				},
			}).Key("sel-add-note"), func() {
				defer state.Refresh()
				openInlineDraft(state, data.Scope, file, fileKey, data.AllowStaging, sel.Side, lo, hi)
				entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
			})
		}

		ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)

		clearLabel := panelText("threadPanelChangesClearSelection", nil)
		onPanelClick(button.IconButton(clearLabel, icons.X(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Mini,
			ReduceMotion: reduced,
		}).Key("sel-clear"), func() {
			defer state.Refresh()
			entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
		})
	})
}

func configureDiffAnnotations(
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	fileKey threadcore.ChangeEntryKey,
	entry *changeDiffEntry,
	fileNotes []indexedReviewNote,
	reduced bool,
) {
	canComment := o.OnAddNote != nil || o.OnSendNoteNow != nil
	if canComment {
		entry.state.RenderGutterButton = func(btn ui.Element, line editor.DiffLineRange) {
			editor.DefaultGutterButton(btn, line)
			btn.Role(ui.RoleButton)
		}
		capturedFile := file
		capturedKey := fileKey
		capturedScope := data.Scope
		capturedStaging := data.AllowStaging
		entry.state.OnGutterButton = func(r editor.DiffLineRange) {
			defer state.Refresh()
			openInlineDraft(state, capturedScope, capturedFile, capturedKey, capturedStaging, r.Side, r.Start, r.End)
		}
	} else {
		entry.state.OnGutterButton = nil
		entry.state.RenderGutterButton = nil
	}

	var anns []editor.DiffAnnotation
	var savedByKey map[string]ChangeReviewNote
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
		key := threadPanelSafeKey(fmt.Sprintf("note-%d-", item.Index), note.ID)
		if savedByKey == nil {
			savedByKey = make(map[string]ChangeReviewNote)
		}
		savedByKey[key] = note
		anns = append(anns, editor.DiffAnnotation{
			Side:   side,
			Line:   clampAnnotationLine(buf, anchorLine),
			Height: changesSavedNoteAnnHeight,
			Key:    key,
		})
	}

	hasDraft := canComment && state.draftActive &&
		(state.draftFileKey == fileKey || (state.draftFileKey.Path == "" && state.draftPath == file.Path))
	if hasDraft {
		buf := entry.state.New
		if state.draftSide == editor.DiffOld {
			buf = entry.state.Old
		}
		if buf != nil && buf.Len() > 0 && buf.LineCount() > 0 {
			anns = append(anns, editor.DiffAnnotation{
				Side:   state.draftSide,
				Line:   clampAnnotationLine(buf, state.draftEnd),
				Height: changesDraftAnnHeight,
				Key:    "draft",
			})
		}
	}

	entry.state.Annotations = anns
	if len(anns) == 0 {
		entry.state.RenderAnnotation = nil
		return
	}

	entry.state.RenderAnnotation = func(a editor.DiffAnnotation) {
		k, _ := a.Key.(string)
		if k == "draft" {
			renderInlineDraftCard(state, o, reduced)
			return
		}
		if note, ok := savedByKey[k]; ok {
			renderInlineSavedNote(note, o.OnDeleteNote, reduced)
		}
	}
}

func renderInlineSavedNote(note ChangeReviewNote, onDelete func(string), reduced bool) {
	tok := *theme.TokensOf().Peek()
	side := editor.DiffNew
	if note.OldSide {
		side = editor.DiffOld
	}
	rangeLabel := formatLineRangeLabel(side, note.Line, note.EndLine)

	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.SpaceHairline, theme.SpaceTight)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro, theme.SpaceTight), s.Gap(theme.SpaceHairline), s.Background(tok.Surface.Raised), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base), s.Radius(tok.Radius.Control), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Key("note-head").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				if rangeLabel != "" {
					ui.Text(rangeLabel).Key("note-range").Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.NoShrink(true))
				}
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)
				if onDelete != nil && note.ID != "" {
					delLabel := panelText("threadPanelChangesDeleteNote", nil)
					id := note.ID
					onPanelClick(button.IconButton(delLabel, icons.Trash2(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Mini,
						ReduceMotion: reduced,
					}).Key("note-delete"), func() {
						onDelete(id)
					})
				}
			})
			ui.Text(note.Body).Key("note-body").Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary), s.Width(s.Fill), s.MinWidth(0)).Selectable()
		})
	})
}

func renderInlineDraftCard(state *ChangesState, o ChangesOptions, reduced bool) {
	tok := *theme.TokensOf().Peek()
	rangeLabel := formatLineRangeLabel(state.draftSide, state.draftStart+1, state.draftEnd+1)
	placeholder := panelText("threadPanelChangesNotePlaceholder", nil)
	draft := fieldSignal(&state.draftText)
	emptyDraft := func() bool { return strings.TrimSpace(draft.Get()) == "" }

	submitDefault := func() {
		defer state.Refresh()
		if !state.draftActive {
			return
		}
		body := strings.TrimSpace(draft.Peek())
		if body == "" {
			return
		}
		note := buildDraftNote(state, body)
		clearInlineDraft(state)
		if o.OnAddNote != nil {
			o.OnAddNote(note)
		} else if o.OnSendNoteNow != nil {
			o.OnSendNoteNow(note)
		}
	}

	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(theme.SpaceHairline, theme.SpaceTight)).Children(func() {
		ui.Column().Key("draft-card").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro, theme.SpaceTight), s.Gap(theme.SpaceMicro), s.Background(tok.Surface.Raised), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base), s.Radius(tok.Radius.Control)).Children(func() {
			ed := textarea.TextArea(draft, textarea.Options{
				Label:       panelText("threadPanelChangesAddNote", nil),
				Placeholder: placeholder,
				MinLines:    2,
				MaxLines:    2,
				FillHeight:  true,
			})
			ed.Key("draft-input").Ref(&state.draftInputHandle)

			preedit := overlay.TrackPreedit(ed, nil)
			ed.OnTextKey(func(k ui.TextKey) bool {
				composing := overlay.TextKeyComposing(k, preedit.Marked())
				if k.Key == ui.KeyEnter && k.Mods&(ui.Ctrl|ui.Super) != 0 && k.Mods&(ui.Alt|ui.Shift) == 0 {
					if composing {
						return false
					}
					submitDefault()
					return true
				}
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					if composing {
						return false
					}
					clearInlineDraft(state)
					state.Refresh()
					return true
				}
				return false
			})

			if state.draftFocusPending {
				focusWhenMounted(ed.Element)
				state.draftFocusPending = false
			}

			ui.Row().Key("draft-footer").Style(s.Width(s.Fill), s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Text(rangeLabel).Key("draft-range").Style(s.Font(tok.Typography.MonoFont), s.FontSize(tok.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.NoShrink(true))
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)

				onPanelClick(button.Button(panelText("threadPanelChangesCancel", nil), button.Options{
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Mini,
						ReduceMotion: reduced,
					},
				}).Key("draft-cancel"), func() {
					defer state.Refresh()
					clearInlineDraft(state)
				})

				if o.OnAddNote != nil {
					onAdd := o.OnAddNote
					onPanelClick(button.Button(panelText("threadPanelChangesAddToQueue", nil), button.Options{
						Style: button.Style{
							Variant:      button.Neutral,
							Size:         button.Mini,
							DisabledFunc: emptyDraft,
							ReduceMotion: reduced,
						},
					}).Key("draft-add"), func() {
						defer state.Refresh()
						if !state.draftActive {
							return
						}
						body := strings.TrimSpace(draft.Peek())
						if body == "" {
							return
						}
						note := buildDraftNote(state, body)
						clearInlineDraft(state)
						onAdd(note)
					})
				}

				if o.OnSendNoteNow != nil {
					onSendNow := o.OnSendNoteNow
					onPanelClick(button.Button(panelText("threadPanelChangesSendNow", nil), button.Options{
						Style: button.Style{
							Variant:      button.Primary,
							Size:         button.Mini,
							DisabledFunc: emptyDraft,
							ReduceMotion: reduced,
						},
					}).Key("draft-send-now"), func() {
						defer state.Refresh()
						if !state.draftActive {
							return
						}
						body := strings.TrimSpace(draft.Peek())
						if body == "" {
							return
						}
						note := buildDraftNote(state, body)
						clearInlineDraft(state)
						onSendNow(note)
					})
				}
			})
		})
	})
}

func renderChangesNotesTray(
	state *ChangesState,
	prefs *ChangesPrefs,
	data ChangesData,
	o ChangesOptions,
	dupPaths map[string]bool,
	wide, reduced bool,
) {
	total := len(data.Notes)
	if total == 0 {
		return
	}
	tok := *theme.TokensOf().Peek()
	title := panelText("threadPanelChangesNotes", map[string]any{"count": total})
	copyLabel := panelText("threadPanelChangesCopyNotes", nil)
	sendLabel := panelText("threadPanelChangesSendNotesCount", map[string]any{"count": total})
	formatted := formatReviewNotes(data.Notes)
	activeIdx := clampNoteIndex(state.ActiveNoteIndex, total)
	navDisabled := total <= 1

	chevron := icons.ChevronUp()
	if state.NotesOpen {
		chevron = icons.ChevronDown()
	}

	ui.Column().Key("notes-tray").Style(s.Width(s.Fill), s.NoShrink(true), s.MinWidth(0), s.Background(tok.Surface.Subtle), s.BorderColor(seamColor(tok)), s.BorderWidth(theme.BorderWidthBase, 0, 0, 0)).Children(func() {
		ui.Row().Key("notes-bar").Style(s.Width(s.Fill), s.Height(changesNotesTrayHeight), s.MinWidth(0), s.Padding(0, theme.SpaceTight), s.Gap(theme.SpaceHairline), s.Align(s.Center)).Children(func() {
			onPanelClick(button.Button(title, button.Options{
				Icon: chevron,
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
			}).Key("notes-toggle").Style(s.MinWidth(0)).Style(s.Shrink(1)).Expanded(state.NotesOpen), func() {
				defer state.Refresh()
				state.NotesOpen = !state.NotesOpen
			})

			ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)

			onPanelClick(button.IconButton(title+" ↑", icons.ChevronUp(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Disabled:     navDisabled,
				ReduceMotion: reduced,
			}).Key("note-prev"), func() {
				defer state.Refresh()
				stepReviewNote(state, prefs, data, dupPaths, -1, o.OnSelectFile)
			})
			if wide {
				ui.Textf("%d/%d", activeIdx+1, total).Key("note-counter").
					Style(s.FontSize(tok.Typography.Caption), s.FontFeatures("tnum"), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.NoShrink(true))
			}
			onPanelClick(button.IconButton(title+" ↓", icons.ChevronDown(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Disabled:     navDisabled,
				ReduceMotion: reduced,
			}).Key("note-next"), func() {
				defer state.Refresh()
				stepReviewNote(state, prefs, data, dupPaths, 1, o.OnSelectFile)
			})

			button.CopyButton(copyLabel, formatted, button.CopyButtonOptions{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					IconOnly:     !wide,
					ReduceMotion: reduced,
				},
			}).Key("copy-notes").Style(s.AlignSelf(s.Center))

			onPanelClick(button.Button(sendLabel, button.Options{
				Icon: icons.Send(),
				Style: button.Style{
					Variant:      button.Primary,
					Size:         button.Compact,
					Disabled:     o.OnSendNotes == nil,
					ReduceMotion: reduced,
				},
			}).Key("send-notes"), func() {
				if o.OnSendNotes != nil {
					o.OnSendNotes(slices.Clone(data.Notes))
				}
			})
		})

		if !state.NotesOpen {
			return
		}

		ui.ScrollView().Key("notes-scroll").TrackScroll(scrollState(&state.notesScroll)).
			Style(s.Width(s.Fill), s.MaxHeight(changesNotesMaxHeight), s.MinWidth(0), s.BorderColor(seamColor(tok)), s.BorderWidth(theme.BorderWidthBase, 0, 0, 0)).Children(func() {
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
					row := ui.Column().Key(threadPanelSafeKey("note-row-", key)).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceMicro, theme.SpaceTight), s.Gap(theme.SpaceHairline), s.Radius(tok.Radius.Control))
					if isActive {
						row.Style(s.Background(tok.Selection.Surface)).Style(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Selection.Border))
					} else {
						row.Style(s.Background(tok.Surface.Canvas)).Style(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(seamColor(tok)))
					}
					row.Children(func() {
						loc := formatNoteLocation(current)
						ui.Row().Key("row-head").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
							if loc != "" {
								onPanelClick(button.Button(loc, button.Options{
									Icon: icons.MessageSquare(),
									Style: button.Style{
										Variant:      button.Quiet,
										Size:         button.Mini,
										ReduceMotion: reduced,
									},
								}).Key("jump").Style(s.Padding(0, theme.SpaceHairline)).Style(s.Font(tok.Typography.MonoFont)), func() {
									defer state.Refresh()
									jumpToReviewNote(state, prefs, data, dupPaths, idx, o.OnSelectFile)
								})
							}
							ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)
							if o.OnDeleteNote != nil && current.ID != "" {
								delLabel := panelText("threadPanelChangesDeleteNote", nil)
								id := current.ID
								onPanelClick(button.IconButton(delLabel, icons.Trash2(), button.Style{
									Variant:      button.Quiet,
									Size:         button.Mini,
									ReduceMotion: reduced,
								}).Key("delete"), func() {
									o.OnDeleteNote(id)
								})
							}
						})
						if current.Body != "" {
							ui.Text(current.Body).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary), s.Width(s.Fill), s.MinWidth(0))
						}
					})
				}
			})
		})
	})
}

func clampNoteIndex(index, total int) int {
	return threadcore.ClampNoteIndex(index, total)
}

func stepReviewNote(state *ChangesState, prefs *ChangesPrefs, data ChangesData, dupPaths map[string]bool, delta int, onSelect func(string)) {
	total := len(data.Notes)
	if total <= 1 {
		return
	}
	next := threadcore.StepNoteIndex(state.ActiveNoteIndex, total, delta)
	jumpToReviewNote(state, prefs, data, dupPaths, next, onSelect)
}

func jumpToReviewNote(state *ChangesState, prefs *ChangesPrefs, data ChangesData, dupPaths map[string]bool, index int, onSelect func(string)) {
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
	var file ChangeFile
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
	if !ok {
		return
	}
	jumpToChangeFile(state, prefs, file, data.AllowStaging, dupPaths, onSelect)
	if note.Line > 0 {
		state.pendingScrollFileKey = changeFileKey(file, data.AllowStaging, dupPaths)
		state.pendingScrollLine = note.Line
		state.pendingScrollOld = note.OldSide
	} else {
		state.pendingScrollFileKey = threadcore.ChangeEntryKey{}
		state.pendingScrollLine = 0
		state.pendingScrollOld = false
	}
}

func formatNoteLocation(note ChangeReviewNote) string {
	return threadcore.FormatNoteLocation(note.Path, note.Line, note.EndLine)
}

func formatReviewNotes(notes []ChangeReviewNote) string {
	return threadcore.FormatReviewNotes(len(notes), func(i int) (string, int, int, string) {
		n := notes[i]
		return n.Path, n.Line, n.EndLine, n.Body
	})
}
