package threadpanel

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	fileViewSubHeaderHeight float32 = 36
	fileViewMinBodyH        float32 = 160
	fileViewDefaultBodyH    float32 = 420
)

// FileViewState holds caller-owned state for one mounted standalone FileView
// workspace tab (Markdown, code, image, HTML preview, or binary notice). Its
// zero value is ready to use. With RetainOnUnmount, call Close when the tab
// closes permanently. Use a separate state for each tab, even for the same file.
type FileViewState struct {
	panelUpdates
	documentRoot string
	draft        filesDocSyncKey
	codeHandle   ui.Element
	cancelSave   func()
	// Markdown retains the rich/source Markdown editor state.
	Markdown markdowneditor.State
	// Code retains the code editor buffer and cursor state.
	Code editor.State
	// ImageViewer retains the lightbox viewer state for image files.
	ImageViewer imageviewer.State
	// Scroll retains vertical scroll position for image and notice stages.
	Scroll *ui.ScrollState

	fallbackPrefs FilesPrefs
	editorMenu    filesEditorMenuBools
	fileEdits
	autoSavePending bool
	autoSaveTarget  filesDocSyncKey
	autoSaveDue     time.Time
	lastAutoSave    bool
	optionsMenuOpen bool
	pathMenuOpen    bool
	bodyHandle      ui.Element
	lastBodyW       float32
	lastBodyH       float32
}

// releaseView cancels work belonging to the old host without saving the draft.
func (s *FileViewState) releaseView() {
	retireEditor(s.codeHandle)
	s.Markdown.Close()
	s.ImageViewer.Close()
	s.cancelAutoSave()
	s.codeHandle, s.bodyHandle = ui.Element{}, ui.Element{}
	s.editorMenu = filesEditorMenuBools{}
	s.optionsMenuOpen, s.pathMenuOpen = false, false
	s.fileEdits = fileEdits{}
}

// Child controls have already detached. Keep the backing documents and undo
// history without retaining a native editor's window, input or panel hooks.
func (s *FileViewState) unmount(retain bool) {
	if retain {
		s.discardComposition()
	}
	s.releaseView()
	s.panelUpdates = panelUpdates{}
	s.Scroll = nil
	s.Code = editor.State{Buffer: s.Code.Buffer}
	if !retain {
		s.discardDocument()
		s.Markdown = markdowneditor.State{}
		return
	}
	// Only a new edit or an explicit change to auto-save may arm a timer on
	// the next host.
	s.lastAutoSave = true
	if s.draft.kind == FileKindMarkdown {
		source := s.Markdown.SourceState()
		*source = editor.State{Buffer: source.Buffer, KeepScrollbars: source.KeepScrollbars, NoScrollPastEnd: source.NoScrollPastEnd}
	}
}

func (s *FileViewState) ownsDocument(root string, key filesDocSyncKey) bool {
	return s.documentRoot == root && s.draft.path == key.path && s.draft.kind == key.kind
}

func (s *FileViewState) discardDocument() {
	hadMarkdown := s.draft.kind == FileKindMarkdown
	s.draft = filesDocSyncKey{}
	s.documentRoot = ""
	s.Code.Buffer = nil
	if hadMarkdown {
		s.Markdown.SetMarkdown("")
	}
	s.lastAutoSave = false
}

// Close cancels pending saves, releases the active view and discards the
// retained draft and its undo history. It is safe to call more than once.
func (s *FileViewState) Close() {
	if s != nil {
		s.releaseView()
		s.discardDocument()
	}
}

func (s *FileViewState) applyEditorPrefs(prefs *FilesPrefs) {
	if prefs == nil {
		return
	}
	applyEditorStatePrefs(&s.Code, prefs.Editor)
	applyEditorStatePrefs(s.Markdown.SourceState(), prefs.Editor)
}

func (s *FileViewState) cancelAutoSave() {
	if s.cancelSave != nil {
		s.cancelSave()
		s.cancelSave = nil
	}
	s.autoSavePending = false
	s.autoSaveTarget = filesDocSyncKey{}
	s.autoSaveDue = time.Time{}
}

func (s *FileViewState) scheduleAutoSave(autoSave bool, key filesDocSyncKey, dirty, canSave bool) {
	c := ui.Current()
	if c.WindowHidden().Peek() || !autoSave || !canSave || key.path == "" || !dirty {
		s.cancelAutoSave()
		return
	}
	s.autoSavePending = true
	s.autoSaveTarget = key
	s.autoSaveDue = c.Now().Add(filesAutoSaveDelay)
	if s.cancelSave != nil {
		s.cancelSave()
	}
	s.cancelSave = c.After(filesAutoSaveDelay, s.Refresh)
}

// reconcileAutoSave validates any armed debounce timer against the current
// snapshot's path, revision, kind, and write capability, cancelling stale
// intents so an older draft never overwrites a newer host revision.
func (s *FileViewState) reconcileAutoSave(autoSave bool, key filesDocSyncKey, dirty, canSave bool, flush func()) {
	c := ui.Current()
	if c.WindowHidden().Peek() || s.marked != nil {
		s.cancelAutoSave()
		s.lastAutoSave = false
		return
	}
	if !autoSave || !canSave {
		s.cancelAutoSave()
		s.lastAutoSave = autoSave
		return
	}
	if s.autoSavePending && s.autoSaveTarget != key {
		// Target path, revision, or mode changed before debounce elapsed: cancel
		// auto-save while keeping the user's dirty draft intact for explicit save.
		s.cancelAutoSave()
	}
	if !s.lastAutoSave && dirty && !s.autoSavePending {
		// Turning AutoSave on for an already-dirty document only arms if the
		// draft matches the current host revision.
		if s.draft == key {
			s.scheduleAutoSave(autoSave, key, true, canSave)
		}
	} else if s.autoSavePending {
		if !dirty {
			s.cancelAutoSave()
		} else if now := c.Now(); !now.Before(s.autoSaveDue) {
			s.cancelAutoSave()
			if flush != nil {
				flush()
			}
		}
	}
	s.lastAutoSave = autoSave
}

// FileViewOptions configures standalone workspace document rendering, persistent
// preferences, and host callbacks for FileView.
type FileViewOptions struct {
	// RetainOnUnmount preserves the tab's document, unsaved changes and undo
	// history when its view unmounts. Close the state when retiring the tab
	// or replacing its source. Only the outer FileView options set this policy.
	RetainOnUnmount bool
	// Snapshot reads the current document and display options. It cannot
	// change RetainOnUnmount.
	Snapshot func() (*FileDocument, FileViewOptions)

	// Prefs optionally supplies caller-owned persistent editor and preview
	// preferences shared across FilesPanel and FileView. When nil, FileView
	// uses an internal per-state fallback.
	Prefs *FilesPrefs
	// OnPrefsChange reports updated persistent FilesPrefs snapshots after user
	// editor, auto-save, or preview/source preference toggles.
	OnPrefsChange func(FilesPrefs)
	// RootPath scopes document identity and supplies the root for Copy Path actions.
	RootPath string
	// MissingPath is shown as secondary context when doc is nil.
	MissingPath string
	// OriginSource optionally tags image lightbox transitions (defaults to "threadpanel-file-view").
	OriginSource string
	// OriginItem optionally tags the lightbox item ID (defaults to doc.Path).
	OriginItem string
	// ReadOnly disables editing and save actions even when doc.ReadOnly is false.
	ReadOnly bool
	// ReduceMotion additionally disables optional view transitions.
	ReduceMotion bool
	// CodeStyle optionally overrides the code editor syntax palette.
	CodeStyle codeblock.CodeStyle
	// ColorMode optionally overrides syntax color mode.
	ColorMode codeblock.CodeColorMode
	// OnChange fires when editable Markdown or code text changes.
	OnChange func(path, content string)
	// OnLink receives Markdown links for host navigation. With no handler they are inert.
	OnLink func(target string)
	// OnSave fires when the user saves or debounced AutoSave flushes edits.
	OnSave func(path, content string)
	// OnCopyPath optionally observes clipboard writes from the path Copy menu.
	OnCopyPath func(value string)
	// RenderHTML optionally renders custom HTML preview content when PreviewMode is true.
	RenderHTML func(doc FileDocument)
}

// FileView renders a single promoted workspace file tab (Markdown with a single
// unified 36-DIP header, or Code/Image/HTML/Binary with a 36-DIP sub-header),
// sharing editor preferences, auto-save debounce, status guards, and language
// detection with FilesPanel. Supply a retained, non-nil state per open file tab.
func FileView(state *FileViewState, doc *FileDocument, o FileViewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: FileView requires a non-nil *FileViewState")
	}
	retain := o.RetainOnUnmount
	mount.Bind(state, func(s *FileViewState) { s.unmount(retain) })
	root := panelFrame()
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, ui.Current().Size(), doc, o, o.Snapshot, func(d *FileDocument, options FileViewOptions) { renderFileView(state, d, options) }, func(d *FileDocument, o FileViewOptions) { prepareFileView(state, d, o) })
	})
}

func renderFileView(state *FileViewState, doc *FileDocument, o FileViewOptions) ui.Element {
	tok := *theme.TokensOf().Peek()
	reduced := motion.Reduced(o.ReduceMotion).Peek()

	if doc == nil {
		state.cancelAutoSave()
		return ui.Column().Key("file-view-missing").Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceMicro)).Children(func() {
			ui.Text(panelText("threadPanelFileNotFound", nil)).
				Style(style.FontSize(tok.Typography.Body), style.TextColor(tok.Text.Secondary))
			if o.MissingPath != "" {
				ui.Text(o.MissingPath).Style(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
			}
		})
	}

	// Guard transient, error, and oversized snapshots before allocating editors.
	if doc.Loading {
		state.cancelAutoSave()
		return ui.Column().Key("file-view-loading").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			renderFilesLoadingState(reduced)
		})
	}
	if doc.Error != "" {
		state.cancelAutoSave()
		return ui.Column().Key("file-view-error").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			renderFilesErrorState(doc.Error)
		})
	}
	if doc.TooLarge {
		state.cancelAutoSave()
		return ui.Column().Key("file-view-large").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			renderFilesNoticeCard(icons.FileWarning(),
				panelText("threadPanelFilesTooLargeTitle", nil),
				joinMiddleDot(pathcore.LiteralBase(doc.Path), doc.SizeLabel),
				panelText("threadPanelFilesTooLargeDetail", nil),
				doc.Path, nil, nil, "", reduced)
		})
	}

	kind := ResolveFileKind(doc.Path, doc.Kind)
	if doc.Binary {
		kind = FileKindBinary
	}
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	readOnly := o.ReadOnly || doc.ReadOnly
	name, dir := pathcore.SplitDisplayPath(doc.Path)
	if name == "" {
		name = doc.Path
	}

	if kind == FileKindMarkdown {
		palette := icons.NewFileTypePalette(tok, tok.Text.Muted)
		return renderFileViewMarkdown(state, prefs, doc, o, palette, name, dir, readOnly, reduced)
	}
	return renderFileViewStandard(state, prefs, doc, o, kind, name, dir, readOnly, reduced)
}

func observeFileViewBounds(state *FileViewState, el ui.Element, hasSubHeader bool) (float32, float32) {
	c := ui.Current()
	el.Ref(&state.bodyHandle)
	readers.WatchSnapshot(el.Size().Get, func(v, _ ui.Size) {
		hChanged := isFinitePositive(v.Height) && math.Abs(float64(v.Height-state.lastBodyH)) > 0.5
		wChanged := isFinitePositive(v.Width) && math.Abs(float64(v.Width-state.lastBodyW)) > 0.5
		if hChanged || wChanged {
			if isFinitePositive(v.Height) {
				state.lastBodyH = v.Height
			}
			if isFinitePositive(v.Width) {
				state.lastBodyW = v.Width
			}
			state.Refresh()
		}
	})
	h := state.bodyHandle.Bounds().H
	w := state.bodyHandle.Bounds().W
	if !isFinitePositive(h) {
		h = state.lastBodyH
	}
	if !isFinitePositive(h) {
		_, winH := c.Size().Peek().Width, c.Size().Peek().Height
		inset := float32(72)
		if hasSubHeader {
			inset += fileViewSubHeaderHeight
		}
		if winH > inset {
			h = winH - inset
		} else {
			h = fileViewDefaultBodyH
		}
	}
	if !isFinitePositive(w) {
		w = state.lastBodyW
	}
	if !isFinitePositive(w) {
		w, _ = c.Size().Peek().Width, c.Size().Peek().Height
	}
	return max(fileViewMinBodyH, h), w
}

func renderFileViewMarkdown(
	state *FileViewState,
	prefs *FilesPrefs,
	doc *FileDocument,
	o FileViewOptions,
	palette icons.FileTypePalette,
	name, dir string,
	readOnly, reduced bool,
) ui.Element {
	tok := *theme.TokensOf().Peek()
	docPath := doc.Path
	key := filesDocSyncKey{path: docPath, revision: doc.Revision, kind: FileKindMarkdown}
	canSave := !readOnly && o.OnSave != nil

	var saveMD func(string)
	if canSave {
		onSave := o.OnSave
		saveMD = func(md string) {
			if state.marked != nil || !state.ownsDocument(o.RootPath, key) {
				return
			}
			state.cancelAutoSave()
			onSave(docPath, md)
			if state.ownsDocument(o.RootPath, key) && state.Markdown.Markdown() == md {
				state.Markdown.MarkSaved()
				state.draft = key
			}
		}
	}

	mount.ScheduleAction(func() {
		state.reconcileAutoSave(prefs.AutoSave, key, ui.Untrack(state.Markdown.Dirty), canSave, func() {
			if saveMD != nil {
				saveMD(state.Markdown.Markdown())
			}
		})
	})

	autoSaveActive := prefs.AutoSave && canSave

	root := ui.Column().Key("file-view").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip))
	fullH, _ := observeFileViewBounds(state, root, false)
	root.Children(func() {
		changed := func(md string, edited bool) {
			if readOnly || state.marked != nil || !state.ownsDocument(o.RootPath, key) {
				return
			}
			if autoSaveActive && state.draft == key {
				state.scheduleAutoSave(prefs.AutoSave, key, ui.Untrack(state.Markdown.Dirty), canSave)
			}
			if edited && o.OnChange != nil {
				o.OnChange(docPath, md)
			}
		}
		var handle ui.Element
		withPanelReduced(reduced, func() {
			handle = markdowneditor.MarkdownEditor(&state.Markdown, markdowneditor.Options{
				Label:             prop.Str(docPath),
				Frameless:         true,
				HideStatus:        true,
				Height:            fullH,
				ReadOnly:          prop.Flag(readOnly),
				CodeStyle:         o.CodeStyle,
				ColorMode:         o.ColorMode,
				HideSaveWhenClean: true,
				OnLink:            markdownLink(o.OnLink),
				AutoSave:          prop.Flag(autoSaveActive),
				Leading: func() {
					idRow := ui.Row().Key("file-view-md-leading").Style(style.Shrink(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Tooltip(docPath)
					idRow.Children(func() {
						palette.DrawFile(docPath, theme.IconSmall, theme.Tint{})
						ui.Text(name).Style(style.FontSize(tok.Typography.Caption), style.FontWeight(600), style.TextColor(tok.Text.Primary), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
						if dir != "" {
							ui.Text(dir).Style(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(2))
						}
						ui.Show(func() bool { return !readOnly && state.Markdown.Dirty() && !autoSaveActive }, func() {
							badge.Badge(badge.Options{
								Dot:   true,
								Tone:  func() badge.Tone { return badge.BadgeWarning },
								Label: func() string { return panelText("threadPanelFilesUnsaved", nil) },
							}).Key("dirty").Style(style.Width(6), style.Height(6))
						})
					})
					attachFileViewPathContextMenu(idRow, state, o.RootPath, docPath, o.OnCopyPath)
				},
				TrailingActions: func() {
					divider.Divider(divider.Options{
						Orientation: ui.Vertical,
						Hairline:    true,
						Length:      16,
						Decorative:  true,
					}).Key("file-view-md-options-divider").Style(style.Margin(0, theme.SpaceHairline))
					renderFileViewOptionsMenu(state, prefs, o.OnPrefsChange, canSave, reduced)
				},
				OnChange: func(md string) { changed(md, true) },
				OnSave:   saveMD,
			}).Key("file-view-md")
		}, style.Width(style.Fill), style.MinWidth(0))
		state.watchComposition(state.Markdown.SourceState(), handle, state.cancelAutoSave, func(edited bool) {
			changed(state.Markdown.Markdown(), edited)
		})
	})
	return root
}

func renderFileViewStandard(
	state *FileViewState,
	prefs *FilesPrefs,
	doc *FileDocument,
	o FileViewOptions,
	kind FileKind,
	name, dir string,
	readOnly, reduced bool,
) ui.Element {
	docPath := doc.Path
	key := filesDocSyncKey{path: docPath, revision: doc.Revision, kind: kind}
	canSave := !readOnly && o.OnSave != nil

	// Decide the active viewer once so buffer sync, header controls, and body stay aligned.
	previewMode := prefs.PreviewMode()
	canPreviewImage := kind == FileKindImage && doc.Image != nil
	canPreviewHTML := kind == FileKindHTML && o.RenderHTML != nil
	showsPreview := (canPreviewImage && previewMode) || (canPreviewHTML && previewMode)
	showCode := kind == FileKindCode || (!showsPreview && (kind == FileKindImage || kind == FileKindHTML) && doc.Content != "")
	dualToggle := (canPreviewImage || canPreviewHTML) && doc.Content != ""

	var saveCode func()
	if showCode && canSave {
		onSave := o.OnSave
		saveCode = func() {
			if state.Code.Buffer == nil || state.marked != nil || !state.ownsDocument(o.RootPath, key) {
				return
			}
			buf := state.Code.Buffer
			ver := buf.Version()
			body := buf.String()
			state.cancelAutoSave()
			onSave(docPath, body)
			if state.Code.Buffer == buf && buf.Version() == ver && state.ownsDocument(o.RootPath, key) {
				buf.MarkSaved()
				state.draft = key
				state.lastCodeBuf = buf
				state.lastCodeVer = buf.Version()
			}
		}
	}

	if showCode {
		dirtyNow := state.Code.Buffer != nil && state.Code.Buffer.Modified()
		mount.ScheduleAction(func() { state.reconcileAutoSave(prefs.AutoSave, key, dirtyNow, canSave, saveCode) })
	}

	autoSaveActive := prefs.AutoSave && canSave

	editableCode := showCode && !readOnly

	return ui.Column().Key("file-view").Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
		// Keep locale reads in a binding so translating toolbar labels does
		// not cause the window to unmount the document and discard its draft.
		dirtyState := ui.NewMemo(func() bool { return fileTools(nil, &state.Code, kind, editableCode).dirty })
		ui.Dynamic(func() {
			tok := *theme.TokensOf().Peek()
			dirty := dirtyState.Get()
			showCodeSave := editableCode && canSave && !autoSaveActive && dirty
			ui.Row().Key("file-view-bar").Style(style.Width(style.Fill), style.Height(fileViewSubHeaderHeight), style.NoShrink(true), style.MinWidth(0), style.Padding(0, theme.SpaceTight), style.Gap(theme.SpaceMicro), style.Align(style.Center), style.Background(tok.Surface.Subtle), style.BorderColor(seamColor(tok)), style.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
				idRow := ui.Row().Key("file-view-identity").Style(style.Shrink(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Tooltip(docPath)
				idRow.Children(func() {
					icons.DrawFileType(docPath, theme.IconSmall, theme.Tint{})
					ui.Text(name).Style(style.FontSize(tok.Typography.Caption), style.FontWeight(600), style.TextColor(tok.Text.Primary), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(1))
					if dir != "" {
						ui.Text(dir).Style(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0), style.Shrink(2))
					}
					if dirty && !autoSaveActive {
						badge.Badge(badge.Options{
							Dot:   true,
							Tone:  func() badge.Tone { return badge.BadgeWarning },
							Label: func() string { return panelText("threadPanelFilesUnsaved", nil) },
						}).Key("dirty").Style(style.Width(6), style.Height(6))
					}
				})
				attachFileViewPathContextMenu(idRow, state, o.RootPath, docPath, o.OnCopyPath)

				ui.Box().Style(style.Grow(1), style.MinWidth(0)).AccessHidden(true)

				if editableCode {
					canUndo := state.Code.Buffer != nil && state.Code.Buffer.CanUndo()
					canRedo := state.Code.Buffer != nil && state.Code.Buffer.CanRedo()
					undoLabel := panelText("markdownEditorUndo", nil)
					undoTip := undoLabel + " (" + filesShortcutHint("⌘Z", "Ctrl+Z") + ")"
					onPanelClick(button.IconButton(undoLabel, icons.Undo2(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Disabled(!canUndo).Key("code-undo").KeepFocus().Tooltip(undoTip).Description(undoTip).
						KeyShortcuts(ui.Cmd, ui.KeyZ), func() {
						defer state.Refresh()
						if !state.Code.Run(editor.Undo) && state.Code.Buffer != nil {
							state.Code.Buffer.Undo()
						}
					})
					redoLabel := panelText("markdownEditorRedo", nil)
					redoTip := redoLabel + " (" + filesShortcutHint("⇧⌘Z", "Ctrl+Shift+Z") + ")"
					onPanelClick(button.IconButton(redoLabel, icons.Redo2(), button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					}).Disabled(!canRedo).Key("code-redo").KeepFocus().Tooltip(redoTip).Description(redoTip).
						KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyZ), func() {
						defer state.Refresh()
						if !state.Code.Run(editor.Redo) && state.Code.Buffer != nil {
							state.Code.Buffer.Redo()
						}
					})
					if showCodeSave || dualToggle || showCode {
						divider.Divider(divider.Options{
							Orientation: ui.Vertical,
							Hairline:    true,
							Length:      16,
							Decorative:  true,
						}).Key("code-divider").Style(style.Margin(0, theme.SpaceHairline))
					}
				}
				if showCodeSave && saveCode != nil {
					saveLabel := panelText("threadPanelFilesSave", nil)
					saveTip := saveLabel + " (" + filesShortcutHint("⌘S", "Ctrl+S") + ")"
					onPanelClick(button.IconButton(saveLabel, icons.Save(), button.Style{
						Variant: button.Primary,
						Size:    button.Compact,
					}).Key("save-code").KeepFocus().Tooltip(saveTip).Description(saveTip).
						KeyShortcuts(ui.Cmd, ui.KeyS), saveCode)
				}
				if dualToggle {
					lbl := panelText("threadPanelFilesViewSource", nil)
					ic := icons.Code()
					if !previewMode {
						lbl = panelText("threadPanelFilesViewPreview", nil)
						ic = icons.Eye()
					}
					onPanelClick(button.IconButton(lbl, ic, button.Style{
						Variant:  button.Quiet,
						Size:     button.Compact,
						Selected: prop.Flag(!previewMode),
					}).Key("toggle-preview").KeepFocus().Tooltip(lbl), func() {
						defer state.Refresh()
						prefs.DisablePreview = !prefs.DisablePreview
						notifyFilesPrefsChange(o.OnPrefsChange, prefs)
					})
				}
				if showCode {
					renderFileViewOptionsMenu(state, prefs, o.OnPrefsChange, canSave, reduced)
				}
			})
		})
		body := ui.Column().Key("file-view-body").Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip))
		var bodyH float32
		if showCode {
			bodyH, _ = observeFileViewBounds(state, body, true)
		}
		body.Children(func() {
			tok := theme.TokensOf().Peek()
			switch {
			case kind == FileKindBinary:
				ui.Column().Key("file-view-bin").Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceMicro)).Children(func() {
					ui.Icon(icons.Binary()).Style(style.Width(theme.IconDefault), style.Height(theme.IconDefault), style.TextColor(tok.Text.Muted)).AccessHidden(true)
					ui.Text(panelText("threadPanelFilesBinaryTitle", nil)).
						Style(style.FontSize(tok.Typography.Body), style.FontWeight(600), style.TextColor(tok.Text.Primary))
					if doc.SizeLabel != "" {
						ui.Text(doc.SizeLabel).Style(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted), style.FontFeatures("tnum"))
					}
				})
			case showsPreview && kind == FileKindImage:
				// A size notification arrives after layout. Keep the laid-out
				// thumbnail mounted so the first click has a live target.
				pane, window := body.Size(), ui.Current().Size()
				size := ui.NewMemoFunc(func() *ui.Size {
					v := pane.Get()
					if !isFinitePositive(v.Width) || !isFinitePositive(v.Height) {
						v = window.Get()
						v.Height -= 72 + fileViewSubHeaderHeight
					}
					v.Height = max(fileViewMinBodyH, v.Height)
					return &v
				}, func(a, b *ui.Size) bool { return *a == *b })
				src := o.OriginSource
				if src == "" {
					src = "threadpanel-file-view"
				}
				itemID := o.OriginItem
				if itemID == "" {
					itemID = docPath
				}
				ui.ScrollView().Key("img-scroll").TrackScroll(scrollState(&state.Scroll)).Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).Children(func() {
					ui.Column().Key("img-stage").Style(style.Width(style.Fill), style.MinHeight(func() float32 { return size.Get().Height }), style.Align(style.Center), style.Justify(style.Center), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceTight)).Children(func() {
						ui.DynamicOn(func() uint64 {
							v := size.Get()
							w := min(640, max(200, v.Width-2*theme.SpaceSection))
							h := min(460, max(160, v.Height-112))
							return (uint64(math.Float32bits(w)) << 32) | uint64(math.Float32bits(h))
						}, func(bits uint64) {
							w := math.Float32frombits(uint32(bits >> 32))
							h := math.Float32frombits(uint32(bits))
							withPanelReduced(reduced, func() {
								imageviewer.Thumbnail(&state.ImageViewer, imageviewer.Item{
									Origin:   imageviewer.Origin{Source: src, Item: itemID},
									Image:    doc.Image,
									Title:    name,
									Caption:  doc.ImageCaption,
									Metadata: doc.ImageMetadata,
								}, imageviewer.ThumbnailOptions{
									Width:  w,
									Height: h,
									Fit:    ui.Contain,
								}).Key("img-thumb")
							})
						})
						if doc.ImageCaption != "" {
							ui.Text(doc.ImageCaption).Style(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Secondary))
						}
					})
				})
				withPanelOverlayReduced(reduced, func() {
					imageviewer.Viewer(&state.ImageViewer, imageviewer.Options{}).Key("img-viewer")
				})
			case showsPreview && kind == FileKindHTML:
				o.RenderHTML(*doc)
			case showCode:
				// The native editor reads the locale while mounting its commands.
				ui.Dynamic(func() {
					renderFileViewCodeEditor(state, prefs, doc, o, kind, bodyH, readOnly, canSave, saveCode)
				})
			case kind == FileKindImage:
				renderFilesNoticeCard(icons.Image(),
					panelText("threadPanelFilesImageUnavailable", nil),
					joinMiddleDot(name, joinMiddleDot(doc.ImageMetadata, doc.SizeLabel)),
					"", "", nil, nil, "", reduced)
			default:
				renderFilesNoticeCard(icons.Globe(),
					panelText("threadPanelFilesHTMLNoticeTitle", nil),
					joinMiddleDot(name, doc.SizeLabel),
					panelText("threadPanelFilesHTMLNoticeDetail", nil),
					"", nil, nil, "", reduced)
			}
		})
	})
}

func renderFileViewCodeEditor(
	state *FileViewState,
	prefs *FilesPrefs,
	doc *FileDocument,
	o FileViewOptions,
	kind FileKind,
	bodyH float32,
	readOnly, canSave bool,
	saveCode func(),
) {
	state.Code.ReadOnly = readOnly
	docPath := doc.Path
	key := filesDocSyncKey{path: docPath, revision: doc.Revision, kind: kind}
	codeeditor.CodeEditor(&state.Code, codeeditor.Options{
		Label:      prop.Str(docPath),
		Frameless:  true,
		HideHeader: true,
		HideStatus: true,
		Height:     bodyH,
		Style:      o.CodeStyle,
		ColorMode:  o.ColorMode,
		OnSave:     saveCode,
	}).Key("file-view-code").Ref(&state.codeHandle)

	state.watchCode(&state.Code, state.codeHandle, state.cancelAutoSave, func(buf *editor.Buffer, edited bool) {
		if !readOnly && state.marked == nil && state.ownsDocument(o.RootPath, key) {
			if prefs.AutoSave && canSave && state.draft == key {
				state.scheduleAutoSave(prefs.AutoSave, key, buf.Modified(), canSave)
			}
			if edited && o.OnChange != nil {
				o.OnChange(docPath, buf.String())
			}
		}
	})
}

func renderFileViewOptionsMenu(state *FileViewState, prefs *FilesPrefs, onPrefsChange func(FilesPrefs), showAutoSave, reduced bool) {
	groups := buildFilesEditorOptionGroups(&prefs.AutoSave, &prefs.Editor, &state.editorMenu, showAutoSave)
	lbl := panelText("threadPanelFilesOptions", nil)
	menu.DropdownMenu(fieldSignal(&state.optionsMenuOpen), groups, menu.Options{
		Label:     prop.Str(lbl),
		Placement: menu.MenuBelowEnd,
		MaxHeight: 480,
		Trigger: button.Options{
			Icon: icons.Ellipsis,
			Style: button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			},
		},
		OnAction: func(id string) {
			defer state.Refresh()
			if handleFilesEditorOptionAction(id, &prefs.AutoSave, &prefs.Editor, &state.editorMenu, state.cancelAutoSave, func() {
				state.applyEditorPrefs(prefs)
			}) {
				notifyFilesPrefsChange(onPrefsChange, prefs)
			}
		},
	}).Key("file-view-options").Tooltip(lbl)
}

func attachFileViewPathContextMenu(target ui.Element, state *FileViewState, rootPath, docPath string, onCopy func(string)) {
	if docPath == "" {
		return
	}
	groups := []menu.MenuGroup{
		{ID: "copy", Items: []menu.Entry{copyPathMenuEntry(docPath, false)}},
	}
	menu.ContextMenu(target, fieldSignal(&state.pathMenuOpen), groups, menu.ContextMenuOptions{
		Title: prop.Str(pathcore.LiteralBase(docPath)),
		Label: panelTextLive("threadPanelCopy", nil),
		OnAction: func(id string) {
			handleCopyPathAction(id, rootPath, docPath, onCopy)
		},
	})
}

func prepareFileView(state *FileViewState, doc *FileDocument, o FileViewOptions) {
	ready := doc != nil && doc.Error == "" && !doc.Loading && !doc.TooLarge
	kind := resolveDocumentKind(doc)
	if state.draft.kind != FileKindAuto && (state.documentRoot != o.RootPath ||
		doc != nil && state.draft.path != doc.Path || ready && state.draft.kind != kind) {
		state.Close()
	}
	state.documentRoot = o.RootPath
	if !ready {
		state.cancelAutoSave()
		retireEditor(state.codeHandle)
		state.Markdown.Close()
		return
	}
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	// A newer revision can refresh a clean view. Keep dirty drafts bound to
	// their original revision, so the new revision cannot arm an old save.
	key := filesDocSyncKey{path: doc.Path, revision: doc.Revision, kind: kind}
	if kind == FileKindMarkdown {
		if state.draft != key && (state.draft.kind == FileKindAuto || !state.Markdown.Dirty()) {
			doc.loadMarkdown(&state.Markdown)
			state.draft = key
			state.cancelAutoSave()
		}
		state.applyEditorPrefs(prefs)
		return
	}
	preview := prefs.PreviewMode() && ((kind == FileKindHTML && o.RenderHTML != nil) || (kind == FileKindImage && doc.Image != nil))
	showCode := kind == FileKindCode || (!preview && (kind == FileKindHTML || kind == FileKindImage) && doc.Content != "")
	if !showCode || state.draft != key {
		retireEditor(state.codeHandle)
	}
	if !showCode {
		state.cancelAutoSave()
		return
	}
	if state.Code.Buffer == nil || state.draft.kind == FileKindAuto || state.draft != key && !state.Code.Buffer.Modified() {
		state.Code.Buffer = doc.newCodeBuffer()
		state.draft = key
		state.cancelAutoSave()
	}
	if state.lastCodeBuf != state.Code.Buffer {
		state.fileEdits = fileEdits{lastCodeBuf: state.Code.Buffer, lastCodeVer: state.Code.Buffer.Version()}
	}
	state.applyEditorPrefs(prefs)
}
