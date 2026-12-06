package threadpanel

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type changeSavedNoteAnnKey struct {
	index int
	id    string
}

type changeDraftAnnKey struct{}

type indexedChangeNote struct {
	index int
	note  ChangeReviewNote
}

func openInlineDraft(state *ChangesState, scope ChangeScope, file ChangeFile, fileKey string, allowStaging bool, side editor.DiffSide, start, end int) {
	lo, hi := min(start, end), max(start, end)
	if lo < 0 {
		lo = 0
	}
	if hi < lo {
		hi = lo
	}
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
	state.draftFileKey = ""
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

func indexReviewNotesByFileKey(files []ChangeFile, notes []ChangeReviewNote, allowStaging bool, dupPaths map[string]bool) map[string][]indexedChangeNote {
	if len(notes) == 0 || len(files) == 0 {
		return nil
	}
	type fileTarget struct {
		key    string
		staged bool
	}
	byPath := make(map[string][]fileTarget, len(files))
	for i := range files {
		f := files[i]
		if f.Path == "" {
			continue
		}
		byPath[f.Path] = append(byPath[f.Path], fileTarget{
			key:    changeFileKey(f, allowStaging, dupPaths),
			staged: f.Staged,
		})
	}
	var out map[string][]indexedChangeNote
	for i, note := range notes {
		targets := byPath[note.Path]
		if len(targets) == 0 {
			continue
		}
		for _, tgt := range targets {
			if allowStaging && note.Staged != nil && *note.Staged != tgt.staged {
				continue
			}
			if out == nil {
				out = make(map[string][]indexedChangeNote)
			}
			out[tgt.key] = append(out[tgt.key], indexedChangeNote{index: i, note: note})
		}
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

func formatLineRangeLabel(c *ui.Context, side editor.DiffSide, startLine, endLine int) string {
	if startLine <= 0 {
		return ""
	}
	rng := fmt.Sprintf("L%d", startLine)
	if endLine > startLine {
		rng = fmt.Sprintf("L%d–L%d", startLine, endLine)
	}
	if side == editor.DiffOld {
		return panelText(c, "threadPanelChangesOldSideTag", nil) + " " + rng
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
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	fileKey string,
	entry *changeDiffEntry,
	sel editor.DiffLineRange,
	reduced bool,
) {
	tok := theme.TokensOf(c)
	lo, hi := min(sel.Start, sel.End), max(sel.Start, sel.End)
	if lo < 0 {
		lo = 0
	}
	if hi < lo {
		hi = lo
	}
	rangeLabel := formatLineRangeLabel(c, sel.Side, lo+1, hi+1)

	ui.Row(c.Key("selection-bar")).FillWidth().Height(changesSelectionBarHeight).MinWidth(0).
		Padding(0, theme.SpaceTight).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		Background(tok.Surface.Raised).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		ui.Text(c.Key("sel-range"), rangeLabel).Font(tok.Typography.MonoFont).
			FontSize(tok.Typography.Micro).FontFeatures("tnum").
			TextColor(tok.Text.Secondary).
			Padding(1, theme.SpaceMicro).Radius(tok.Radius.Micro).
			Background(tok.Surface.Subtle).
			Border(theme.BorderWidthBase, seamColor(tok)).SingleLine().Shrink(0)

		if o.OnAttachToChat != nil {
			attachLabel := panelText(c, "threadPanelChangesAttachToChat", nil)
			onAttach := o.OnAttachToChat
			button.Button(c.Key("sel-attach"), attachLabel, button.Options{
				Icon: icons.Paperclip(),
				Style: button.Style{
					Variant:      button.Neutral,
					Size:         button.Mini,
					ReduceMotion: reduced,
				},
			}).OnClick(func() {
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
			addNoteLabel := panelText(c, "threadPanelChangesAddNote", nil)
			button.Button(c.Key("sel-add-note"), addNoteLabel, button.Options{
				Icon: icons.MessageSquarePlus(),
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Mini,
					ReduceMotion: reduced,
				},
			}).OnClick(func() {
				openInlineDraft(state, data.Scope, file, fileKey, data.AllowStaging, sel.Side, lo, hi)
				entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
			})
		}

		ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)

		clearLabel := panelText(c, "threadPanelChangesClearSelection", nil)
		button.IconButton(c.Key("sel-clear"), clearLabel, icons.X(), button.Style{
			Variant:      button.Quiet,
			Size:         button.Mini,
			ReduceMotion: reduced,
		}).OnClick(func() {
			entry.state.SetSelectedLines(editor.DiffLineRange{}, false)
		})
	})
}

func configureDiffAnnotations(
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	file ChangeFile,
	fileKey string,
	entry *changeDiffEntry,
	fileNotes []indexedChangeNote,
	reduced bool,
) {
	canComment := o.OnAddNote != nil || o.OnSendNoteNow != nil
	if canComment {
		capturedFile := file
		capturedKey := fileKey
		capturedScope := data.Scope
		capturedStaging := data.AllowStaging
		entry.state.OnGutterButton = func(r editor.DiffLineRange) {
			openInlineDraft(state, capturedScope, capturedFile, capturedKey, capturedStaging, r.Side, r.Start, r.End)
		}
	} else {
		entry.state.OnGutterButton = nil
	}

	var anns []editor.DiffAnnotation
	var savedByKey map[changeSavedNoteAnnKey]ChangeReviewNote
	for _, item := range fileNotes {
		note := item.note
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
		key := changeSavedNoteAnnKey{index: item.index, id: note.ID}
		if savedByKey == nil {
			savedByKey = make(map[changeSavedNoteAnnKey]ChangeReviewNote)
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
		(state.draftFileKey == fileKey || (state.draftFileKey == "" && state.draftPath == file.Path))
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
				Key:    changeDraftAnnKey{},
			})
		}
	}

	entry.state.Annotations = anns
	if len(anns) == 0 {
		entry.state.RenderAnnotation = nil
		return
	}

	entry.state.RenderAnnotation = func(c *ui.Context, a editor.DiffAnnotation) {
		switch k := a.Key.(type) {
		case changeSavedNoteAnnKey:
			if note, ok := savedByKey[k]; ok {
				renderInlineSavedNote(c, note, o.OnDeleteNote, reduced)
			}
		case changeDraftAnnKey:
			renderInlineDraftCard(c, state, o, reduced)
		}
	}
}

func renderInlineSavedNote(c *ui.Context, note ChangeReviewNote, onDelete func(string), reduced bool) {
	tok := theme.TokensOf(c)
	side := editor.DiffNew
	if note.OldSide {
		side = editor.DiffOld
	}
	rangeLabel := formatLineRangeLabel(c, side, note.Line, note.EndLine)

	ui.Box(c).Fill().Padding(theme.SpaceHairline, theme.SpaceTight).Children(func() {
		ui.Column(c).Fill().MinWidth(0).Padding(theme.SpaceMicro, theme.SpaceTight).Gap(theme.SpaceHairline).
			Background(tok.Surface.Raised).
			Border(theme.BorderWidthBase, tok.Border.Base).
			Radius(tok.Radius.Control).Clip().Children(func() {
			ui.Row(c.Key("note-head")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				if rangeLabel != "" {
					ui.Text(c.Key("note-range"), rangeLabel).Font(tok.Typography.MonoFont).
						FontSize(tok.Typography.Micro).FontFeatures("tnum").
						TextColor(tok.Text.Muted).SingleLine().Shrink(0)
				}
				ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
				if onDelete != nil && note.ID != "" {
					delLabel := panelText(c, "threadPanelChangesDeleteNote", nil)
					id := note.ID
					button.IconButton(c.Key("note-delete"), delLabel, icons.Trash2(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Mini,
						ReduceMotion: reduced,
					}).OnClick(func() {
						onDelete(id)
					})
				}
			})
			ui.Text(c.Key("note-body"), note.Body).FontSize(tok.Typography.Caption).
				TextColor(tok.Text.Primary).Selectable().FillWidth().MinWidth(0)
		})
	})
}

func renderInlineDraftCard(c *ui.Context, state *ChangesState, o ChangesOptions, reduced bool) {
	tok := theme.TokensOf(c)
	rangeLabel := formatLineRangeLabel(c, state.draftSide, state.draftStart+1, state.draftEnd+1)
	placeholder := panelText(c, "threadPanelChangesNotePlaceholder", nil)
	trimmed := strings.TrimSpace(state.draftText)
	emptyDraft := trimmed == ""

	submitDefault := func() {
		if !state.draftActive {
			return
		}
		body := strings.TrimSpace(state.draftText)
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

	ui.Box(c).Fill().Padding(theme.SpaceHairline, theme.SpaceTight).Children(func() {
		ui.Column(c.Key("draft-card")).Fill().MinWidth(0).Padding(theme.SpaceMicro, theme.SpaceTight).Gap(theme.SpaceMicro).
			Background(tok.Surface.Raised).
			Border(theme.BorderWidthBase, tok.Border.Base).
			Radius(tok.Radius.Control).Children(func() {
			ed := textarea.TextArea(c.Key("draft-input"), &state.draftText, textarea.Options{
				Label:       panelText(c, "threadPanelChangesAddNote", nil),
				Placeholder: placeholder,
				MinLines:    2,
				MaxLines:    2,
				FillHeight:  true,
			}).Bind(&state.draftInputHandle)

			preedit := overlay.TrackPreedit(ed)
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
					return true
				}
				return false
			})

			if state.draftFocusPending {
				ed.Focus()
				state.draftFocusPending = false
			}

			ui.Row(c.Key("draft-footer")).FillWidth().Shrink(0).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				ui.Text(c.Key("draft-range"), rangeLabel).Font(tok.Typography.MonoFont).
					FontSize(tok.Typography.Micro).FontFeatures("tnum").
					TextColor(tok.Text.Muted).SingleLine().Shrink(0)
				ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)

				button.Button(c.Key("draft-cancel"), panelText(c, "threadPanelChangesCancel", nil), button.Options{
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Mini,
						ReduceMotion: reduced,
					},
				}).OnClick(func() {
					clearInlineDraft(state)
				})

				if o.OnAddNote != nil {
					onAdd := o.OnAddNote
					button.Button(c.Key("draft-add"), panelText(c, "threadPanelChangesAddToQueue", nil), button.Options{
						Style: button.Style{
							Variant:      button.Neutral,
							Size:         button.Mini,
							Disabled:     emptyDraft,
							ReduceMotion: reduced,
						},
					}).OnClick(func() {
						if !state.draftActive {
							return
						}
						body := strings.TrimSpace(state.draftText)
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
					button.Button(c.Key("draft-send-now"), panelText(c, "threadPanelChangesSendNow", nil), button.Options{
						Style: button.Style{
							Variant:      button.Primary,
							Size:         button.Mini,
							Disabled:     emptyDraft,
							ReduceMotion: reduced,
						},
					}).OnClick(func() {
						if !state.draftActive {
							return
						}
						body := strings.TrimSpace(state.draftText)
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
	c *ui.Context,
	state *ChangesState,
	data ChangesData,
	o ChangesOptions,
	dupPaths map[string]bool,
	wide, reduced bool,
) {
	total := len(data.Notes)
	if total == 0 {
		return
	}
	tok := theme.TokensOf(c)
	title := panelText(c, "threadPanelChangesNotes", map[string]any{"count": total})
	copyLabel := panelText(c, "threadPanelChangesCopyNotes", nil)
	sendLabel := panelText(c, "threadPanelChangesSendNotesCount", map[string]any{"count": total})
	formatted := formatReviewNotes(data.Notes)
	activeIdx := clampNoteIndex(state.ActiveNoteIndex, total)
	navDisabled := total <= 1

	chevron := icons.ChevronUp()
	if state.NotesOpen {
		chevron = icons.ChevronDown()
	}

	ui.Column(c.Key("notes-tray")).FillWidth().Shrink(0).MinWidth(0).
		Background(tok.Surface.Subtle).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(seamColor(tok)).Children(func() {
		ui.Row(c.Key("notes-bar")).FillWidth().Height(changesNotesTrayHeight).MinWidth(0).
			Padding(0, theme.SpaceTight).Gap(theme.SpaceHairline).AlignItems(ui.Center).Children(func() {
			button.Button(c.Key("notes-toggle"), title, button.Options{
				Icon: chevron,
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
			}).MinWidth(0).Shrink(1).Expanded(state.NotesOpen).OnClick(func() {
				state.NotesOpen = !state.NotesOpen
			})

			ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)

			button.IconButton(c.Key("note-prev"), title+" ↑", icons.ChevronUp(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Disabled:     navDisabled,
				ReduceMotion: reduced,
			}).OnClick(func() {
				stepReviewNote(state, data, dupPaths, -1, o.OnSelectFile)
			})
			if wide {
				ui.Text(c.Key("note-counter"), fmt.Sprintf("%d/%d", activeIdx+1, total)).
					FontSize(tok.Typography.Caption).FontFeatures("tnum").
					TextColor(tok.Text.Muted).SingleLine().Shrink(0)
			}
			button.IconButton(c.Key("note-next"), title+" ↓", icons.ChevronDown(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				Disabled:     navDisabled,
				ReduceMotion: reduced,
			}).OnClick(func() {
				stepReviewNote(state, data, dupPaths, 1, o.OnSelectFile)
			})

			button.CopyButton(c.Key("copy-notes"), copyLabel, formatted, button.CopyButtonOptions{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					IconOnly:     !wide,
					ReduceMotion: reduced,
				},
			}).AlignSelf(ui.Center)

			button.Button(c.Key("send-notes"), sendLabel, button.Options{
				Icon: icons.Send(),
				Style: button.Style{
					Variant:      button.Primary,
					Size:         button.Compact,
					Disabled:     o.OnSendNotes == nil,
					ReduceMotion: reduced,
				},
			}).OnClick(func() {
				if o.OnSendNotes != nil {
					o.OnSendNotes(slices.Clone(data.Notes))
				}
			})
		})

		if !state.NotesOpen {
			return
		}

		ui.Scroll(c.Key("notes-scroll")).TrackScroll(&state.notesScroll).
			FillWidth().MaxHeight(changesNotesMaxHeight).MinWidth(0).
			BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(seamColor(tok)).Children(func() {
			ui.Column(c.Key("notes-items")).FillWidth().MinWidth(0).
				Padding(theme.SpaceMicro, theme.SpaceTight).Gap(theme.SpaceMicro).Children(func() {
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
					row := ui.Column(c.Key(key)).FillWidth().MinWidth(0).
						Padding(theme.SpaceMicro, theme.SpaceTight).Gap(theme.SpaceHairline).
						Radius(tok.Radius.Control)
					if isActive {
						row.Background(tok.Selection.Surface).Border(theme.BorderWidthBase, tok.Selection.Border)
					} else {
						row.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, seamColor(tok))
					}
					row.Children(func() {
						loc := formatNoteLocation(current)
						ui.Row(c.Key("row-head")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
							if loc != "" {
								button.Button(c.Key("jump"), loc, button.Options{
									Icon: icons.MessageSquare(),
									Style: button.Style{
										Variant:      button.Quiet,
										Size:         button.Mini,
										ReduceMotion: reduced,
									},
								}).Padding(0, theme.SpaceHairline).Font(tok.Typography.MonoFont).OnClick(func() {
									jumpToReviewNote(state, data, dupPaths, idx, o.OnSelectFile)
								})
							}
							ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
							if o.OnDeleteNote != nil && current.ID != "" {
								delLabel := panelText(c, "threadPanelChangesDeleteNote", nil)
								id := current.ID
								button.IconButton(c.Key("delete"), delLabel, icons.Trash2(), button.Style{
									Variant:      button.Quiet,
									Size:         button.Mini,
									ReduceMotion: reduced,
								}).OnClick(func() {
									o.OnDeleteNote(id)
								})
							}
						})
						if current.Body != "" {
							ui.Text(c, current.Body).FontSize(tok.Typography.Caption).
								TextColor(tok.Text.Primary).FillWidth().MinWidth(0)
						}
					})
				}
			})
		})
	})
}

func clampNoteIndex(index, total int) int {
	if total <= 0 || index < 0 {
		return 0
	}
	if index >= total {
		return total - 1
	}
	return index
}

func stepReviewNote(state *ChangesState, data ChangesData, dupPaths map[string]bool, delta int, onSelect func(string)) {
	total := len(data.Notes)
	if total <= 1 {
		return
	}
	cur := clampNoteIndex(state.ActiveNoteIndex, total)
	next := (cur + delta%total + total) % total
	jumpToReviewNote(state, data, dupPaths, next, onSelect)
}

func jumpToReviewNote(state *ChangesState, data ChangesData, dupPaths map[string]bool, index int, onSelect func(string)) {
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
	jumpToChangeFile(state, file, data.AllowStaging, dupPaths, true, onSelect)
	if note.Line > 0 {
		state.pendingScrollFileKey = changeFileKey(file, data.AllowStaging, dupPaths)
		state.pendingScrollLine = note.Line
		state.pendingScrollOld = note.OldSide
	} else {
		state.pendingScrollFileKey = ""
		state.pendingScrollLine = 0
		state.pendingScrollOld = false
	}
}

func formatNoteLocation(note ChangeReviewNote) string {
	linePart := ""
	if note.Line > 0 {
		if note.EndLine > note.Line {
			linePart = fmt.Sprintf(":%d-%d", note.Line, note.EndLine)
		} else {
			linePart = fmt.Sprintf(":%d", note.Line)
		}
	}
	switch {
	case note.Path != "" && linePart != "":
		return note.Path + linePart
	case note.Path != "":
		return note.Path
	case linePart != "":
		return linePart
	default:
		return ""
	}
}

func formatReviewNotes(notes []ChangeReviewNote) string {
	lines := make([]string, 0, len(notes))
	for _, note := range notes {
		loc := formatNoteLocation(note)
		switch {
		case loc != "" && note.Body != "":
			lines = append(lines, loc+": "+note.Body)
		case loc != "":
			lines = append(lines, loc)
		default:
			lines = append(lines, note.Body)
		}
	}
	return strings.Join(lines, "\n")
}
