package threadpanel

import (
	"math"
	"runtime"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FilesPanel renders a responsive workspace file browser and editor panel with
// a 2-row 34-DIP full-width slim header: Row 1 hosts open multi-file tabs (with
// overflow dropdown, optional single-slot PreviewTab mode, close actions, and
// right-click context menu) plus trailing tree/options triggers; Row 2 (hidden
// when no file is open or while browsing the narrow full-pane tree) hosts the
// leading promote button, file type icon, full path with Copy submenu, optional
// Markdown YAML frontmatter HoverCard trigger, and active editor controls.
// At widths >= WideSplitThreshold (520 DIP), the directory tree docks beside
// the viewer with a draggable flush-seam splitter; below WideSplitThreshold,
// toggling the tree swaps the body to a full-width inline file tree while
// preserving the user's wide docked preference across resizes. All state is
// caller-owned via state; FilesPanel panics if state is nil.
func FilesPanel(state *FilesState, data FilesData, o FilesOptions) ui.Element {
	if state == nil {
		panic("threadpanel: FilesPanel requires a non-nil *FilesState")
	}
	mount.Bind(state, (*FilesState).Close)
	root := panelFrame()
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, ui.Current().Size(), data, o, o.Snapshot, func(d FilesData, options FilesOptions) { renderFilesPanel(state, d, options) }, func(d FilesData, o FilesOptions) { prepareFiles(state, d, o) })
	})
}

func renderFilesPanel(state *FilesState, data FilesData, o FilesOptions) ui.Element {
	c := ui.Current()

	tok := *theme.TokensOf().Peek()
	reduced := motion.Reduced(o.ReduceMotion).Peek()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	panelWidth := resolveFilesWidth(state, o.Width)
	wide := panelWidth >= WideSplitThreshold
	if state.hasLastWide && state.lastWide != wide {
		state.narrowTreeView = false
		state.narrowTreeJustOpened = false
	}
	state.lastWide = wide
	state.hasLastWide = true
	treeOpen := state.narrowTreeView
	if wide {
		treeOpen = prefs.TreeOpen()
	}

	openFiles := resolveOpenFiles(data)
	state.pruneTabMenus(openFiles)
	if !state.PreviewTab || (state.PreviewPath != "" && !slices.Contains(openFiles, state.PreviewPath)) {
		state.PreviewPath = ""
	}

	isEmpty := data.Document == nil && len(openFiles) == 0
	if isEmpty && (!state.hasWasEmptyDoc || !state.wasEmptyDoc) {
		if state.hasWasEmptyDoc {
			if wide && !treeOpen {
				prefs.TreeClosed = false
				treeOpen = true
				notifyFilesPrefsChange(o.OnPrefsChange, prefs)
			}
			if len(data.Tree) > 0 {
				state.focusSearchPending = true
			}
		} else {
			if len(data.Tree) > 0 && (treeOpen || !wide) {
				state.focusSearchPending = true
			}
		}
	}
	state.wasEmptyDoc = isEmpty
	state.hasWasEmptyDoc = true

	if data.Document != nil && data.Document.Path != "" {
		state.SelectedPath = data.Document.Path
	}

	kind := resolveDocumentKind(data.Document)
	readOnly := o.ReadOnly || (data.Document != nil && data.Document.ReadOnly)
	inlineNarrowTree := !wide && data.Document == nil && len(data.Tree) > 0
	narrowTreeSwap := !wide && data.Document != nil && treeOpen
	showDockedTree := wide && treeOpen
	treeVisible := showDockedTree || narrowTreeSwap || inlineNarrowTree

	if c.WindowHidden().Peek() {
		state.overflowMenuOpen = false
		state.pathMenuOpen = false
		state.optionsMenuOpen = false
		if narrowTreeSwap {
			state.narrowTreeView = false
			state.narrowTreeJustOpened = false
			narrowTreeSwap = false
			treeVisible = false
		}
	}
	showRow2 := data.Document != nil && !narrowTreeSwap
	if !showRow2 {
		state.pathMenuOpen = false
	}

	label := o.Label
	if label == "" {
		label = panelText("threadPanelFilesTitle", nil)
	}

	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Background(tok.Surface.Canvas)).Ref(&state.rootHandle).
		Role(ui.RoleGroup).Label(label)

	if isFinitePositive(o.Width) {
		root.Style(s.Width(o.Width))
	} else {
		readers.WatchSnapshot(root.Size().Get, func(v, _ ui.Size) {
			if isFinitePositive(v.Width) && math.Abs(float64(v.Width-state.lastPanelW)) > 0.5 {
				state.lastPanelW = v.Width
				state.Refresh()
			}
		})
	}

	openSearch := func() {
		requestFilesSearchFocus(state, prefs, o.OnPrefsChange, wide, inlineNarrowTree, treeVisible)
	}
	root.OnShortcut(ui.Cmd, ui.KeyP, openSearch)
	if ui.Ctrl != ui.Cmd {
		root.OnShortcut(ui.Ctrl, ui.KeyP, openSearch)
	}
	if !inlineNarrowTree {
		toggleTree := func() {
			toggleFilesTree(state, prefs, o.OnPrefsChange, wide, treeVisible)
		}
		root.OnShortcut(ui.Cmd|ui.Shift, ui.KeyY, toggleTree)
		if ui.Ctrl != ui.Cmd {
			root.OnShortcut(ui.Ctrl|ui.Shift, ui.KeyY, toggleTree)
		}
	}
	if data.Document != nil && data.Document.Path != "" {
		docPath := data.Document.Path
		rootPath := data.RootPath
		onCopy := o.OnCopyPath
		copyAbs := func() {
			copyPathValue(joinRootPath(rootPath, docPath), onCopy)
		}
		copyRel := func() {
			copyPathValue(relativeToRootPath(rootPath, docPath), onCopy)
		}
		root.OnShortcut(ui.Cmd|ui.Alt, ui.KeyC, copyAbs)
		root.OnShortcut(ui.Cmd|ui.Shift|ui.Alt, ui.KeyC, copyRel)
		if ui.Ctrl != ui.Cmd {
			root.OnShortcut(ui.Ctrl|ui.Alt, ui.KeyC, copyAbs)
			root.OnShortcut(ui.Ctrl|ui.Shift|ui.Alt, ui.KeyC, copyRel)
		}
		if canCloseFiles(o) {
			closeActive := func() {
				closeFilesBatch(state, o, []string{docPath})
			}
			root.OnShortcut(ui.Cmd, ui.KeyW, closeActive)
			if ui.Ctrl != ui.Cmd {
				root.OnShortcut(ui.Ctrl, ui.KeyW, closeActive)
			}
		}
	}
	if narrowTreeSwap && !state.optionsMenuOpen && !state.overflowMenuOpen {
		root.OnShortcut(0, ui.KeyEscape, func() {
			closeNarrowFilesTree(state, true)
		})
	}

	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)
	parentDir := readers.UntrackValue(c.Direction)
	autoSaveActive := prefs.AutoSave && !readOnly && o.OnSave != nil

	el := root.Children(func() {
		mount.Keyed(func() editorTools {
			return fileTools(&state.Markdown, &state.Code, kind, showRow2 && !readOnly)
		}, func(tools editorTools) {
			dirtyNow := tools.dirty
			if dirtyNow && state.marked == nil && data.Document != nil && state.PreviewPath == data.Document.Path {
				state.PreviewPath = ""
			}
			renderFilesRow1Header(state, prefs, data, o, openFiles, label, dirtyNow, autoSaveActive, readOnly, wide, inlineNarrowTree, treeVisible, reduced, palette, panelWidth)
			if showRow2 {
				renderFilesRow2Header(state, prefs, data, o, kind, readOnly, palette, panelWidth, reduced)
			}
		})
		ui.Box().Key("body-stage").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
			if inlineNarrowTree || narrowTreeSwap {
				ui.Column().Key("tree-inline").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
					renderFilesTreePane(state, prefs, data, o, openFiles, narrowTreeSwap, reduced)
				})
				return
			}

			// Keep the editor in the first child slot as the tree opens or
			// closes. Row direction places the tree on the requested physical
			// side. Each pane keeps the window's own reading direction.
			body := ui.Row().Key("body-row").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Direction(ui.LeftToRight)
			renderViewerCol := func() {
				ui.Column().Key("viewer-column").Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Direction(parentDir).Children(func() {
					renderFilesViewerPane(state, prefs, data, o, kind, readOnly, showRow2, reduced)
				})
			}
			if showDockedTree {
				shownTreeW, minTreeW, maxTreeW := resolveDockedTreeWidth(prefs, panelWidth)
				treeOnLeft := prefs.EffectiveTreePosition() == FilesTreeLeft
				if treeOnLeft {
					body.Direction(ui.RightToLeft)
				}

				preview, commitWidth := state.paneWidth(&prefs.TreeWidth)
				initial := prefs.TreeWidth
				shownWidth := func() float32 {
					v := preview.Get()
					if v == initial || !isFinitePositive(v) {
						return shownTreeW
					}
					return min(maxTreeW, max(minTreeW, v))
				}
				body.Children(func() {
					renderViewerCol()
					ui.Column().Key("tree-docked").Style(s.Width(shownWidth), s.Height(s.Fill), s.NoShrink(true), s.MinWidth(0), s.MinHeight(0), s.Background(tok.Surface.Canvas)).Direction(parentDir).
						Ref(&state.dockedTreeHandle).Children(func() {
						renderFilesTreePane(state, prefs, data, o, openFiles, false, reduced)
					})
				})

				sign := float32(-1)
				if treeOnLeft {
					sign = 1
				}
				splitLabel := panelText("threadPanelFilesSplitterLabel", nil)
				seamdivider.Render(seamdivider.Options{
					Key: "files-tree-splitter",
					Ref: &state.treeDividerHandle,
					Read: func() seamdivider.Spec {
						shown := shownWidth()
						seamX := panelWidth - shown
						if sign > 0 {
							seamX = shown
						}
						return seamdivider.Spec{
							Label:        splitLabel,
							Visible:      true,
							Physical:     true,
							SeamX:        seamX,
							Sign:         sign,
							Width:        preview,
							Shown:        shown,
							Reset:        filesDockedTreeWidth,
							DefaultWidth: filesDockedTreeWidth,
							DragMin:      minTreeW,
							DragMax:      maxTreeW,
							MinBound:     minTreeW,
							StaticMax:    filesTreeMaxWidth,
							OnCommit: func(v float32) {
								commitWidth(v)
								state.Refresh()
								notifyFilesPrefsChange(o.OnPrefsChange, prefs)
							}}
					},
				})
				return
			}
			body.Children(renderViewerCol)
		})
	})

	// Always consume RevealSeq after building so bumps while the tree is hidden
	// never replay a stale reveal sweep when opened later.
	if o.RevealSeq == 0 {
		state.appliedRevealSeq = 0
	}
	state.seenRevealSeq = o.RevealSeq
	return el
}

func filesShortcutHint(macHint, otherHint string) string {
	if runtime.GOOS == "darwin" {
		return macHint
	}
	return otherHint
}

func resolveFilesWidth(state *FilesState, explicit float32) float32 {
	c := ui.Current()
	if isFinitePositive(explicit) {
		return explicit
	}
	boundsW := state.rootHandle.Bounds().W
	if isFinitePositive(boundsW) {
		return boundsW
	}
	if isFinitePositive(state.lastPanelW) {
		return state.lastPanelW
	}
	winW, _ := c.Size().Peek().Width, c.Size().Peek().Height
	return threadcore.ResolvePanelWidth(explicit, boundsW, state.lastPanelW, winW)
}

func toggleFilesTree(state *FilesState, prefs *FilesPrefs, onPrefsChange func(FilesPrefs), wide, treeVisible bool) {
	defer state.Refresh()
	if wide {
		state.treeFocusPending = treeVisible && (state.dockedTreeHandle.FocusWithin() || state.treeDividerHandle.FocusWithin())
		prefs.TreeClosed = treeVisible
		notifyFilesPrefsChange(onPrefsChange, prefs)
		return
	}
	if !treeVisible {
		state.narrowTreeView = true
		state.narrowTreeJustOpened = true
	} else {
		closeNarrowFilesTree(state, true)
	}
}

func closeNarrowFilesTree(state *FilesState, restoreFocus bool) {
	defer state.Refresh()
	state.narrowTreeView = false
	state.narrowTreeJustOpened = false
	if restoreFocus {
		state.treeFocusPending = true
	}
}

func renderFilesOpenInTabButton(doc *FileDocument, onOpen func(string), reduced bool) {
	if onOpen == nil || doc == nil || doc.Path == "" {
		return
	}
	docPath := doc.Path
	openLabel := panelText("threadPanelFilesOpenInTab", nil)
	renderPromoteTabIconButton("open-in-tab", openLabel, openLabel, true, reduced, func() {
		onOpen(docPath)
	})
}

func renderFilesTreeToggleButton(state *FilesState, prefs *FilesPrefs, onPrefsChange func(FilesPrefs), wide, inlineNarrowTree, treeVisible, reduced bool) {
	treeLabel := panelText("threadPanelFilesToggleTree", nil)
	// The hint follows the pointer on the enclosing slot. Giving keyboard
	// focus back to the trigger must not open a tooltip over the tree.
	ui.Row().Style(s.NoShrink(true)).Tooltip(treeLabel).Children(func() {
		toggleBtn := onPanelClick(button.IconButton(treeLabel, icons.FolderTree(), button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			Selected: prop.Flag(treeVisible),
		}).Disabled(inlineNarrowTree).Key("tree-toggle").Ref(&state.treeToggleHandle).Expanded(treeVisible).Tooltip(""), func() {
			if !inlineNarrowTree {
				toggleFilesTree(state, prefs, onPrefsChange, wide, treeVisible)
			}
		})
		if state.treeFocusPending {
			state.treeFocusPending = false
			focusWhenMounted(toggleBtn)
		}
	})
}

func renderFilesHeaderDivider(key string) {
	divider.Divider(divider.Options{
		Orientation: ui.Vertical,
		Hairline:    true,
		Length:      16,
		Decorative:  true,
	}).Key(key).Style(s.Margin(0, theme.SpaceHairline))
}

func prepareFiles(state *FilesState, data FilesData, o FilesOptions) {
	c := ui.Current()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	// A relative path and revision only identify a document within its root.
	if state.hasLastDocPath && state.documentRoot != data.RootPath {
		state.Close()
		syncFilesDocument(state, prefs, nil)
		state.SelectedPath = ""
		state.PreviewPath = ""
	}
	state.documentRoot = data.RootPath
	state.acceptSave(data.Document)
	// Flush pending debounced auto-save before switching away from a dirty file,
	// or cancel immediately when auto-save / writer eligibility drops.
	hidden := c.WindowHidden().Peek()
	if hidden || !prefs.AutoSave || o.OnSave == nil || o.ReadOnly {
		state.cancelAutoSave()
	} else if state.autoSavePending {
		if data.Document == nil || data.Document.Path != state.autoSavePath {
			prevPath := state.autoSavePath
			if content, ok := state.pendingAutoSaveContent(); ok {
				state.cancelAutoSave()
				o.OnSave(prevPath, content)
			} else {
				state.cancelAutoSave()
			}
		} else if data.Document.ReadOnly || data.Document.Loading || data.Document.Error != "" || data.Document.TooLarge || state.autoSaveKind != resolveDocumentKind(data.Document) {
			state.cancelAutoSave()
		} else {
			// Cancel stale timer if the host replaced this path's revision.
			if state.autoSaveKind == FileKindMarkdown && state.hasMDSynced && state.mdSyncedKey.revision != data.Document.Revision {
				state.cancelAutoSave()
			} else if state.autoSaveKind != FileKindMarkdown && state.hasCodeSynced && state.codeSyncedKey.revision != data.Document.Revision {
				state.cancelAutoSave()
			}
		}
	}

	doc := data.Document
	if doc == nil || state.lastDocPath != doc.Path || state.syncedRootPath != data.RootPath {
		state.pathMenuOpen = false
	}
	if doc == nil || doc.Loading || doc.Error != "" || doc.TooLarge || state.lastDocPath != doc.Path || resolveDocumentKind(doc) != FileKindMarkdown {
		state.Markdown.Close()
	}
	if doc == nil || !showsCodeEditor(doc, resolveDocumentKind(doc), prefs.PreviewMode()) || state.codeSyncedKey.path != doc.Path || state.codeSyncedKey.revision != doc.Revision {
		retireEditor(state.codeHandle)
	}
	kind := syncFilesDocument(state, prefs, data.Document)
	readOnly := o.ReadOnly || (data.Document != nil && data.Document.ReadOnly)
	state.applyEditorPrefs(prefs)

	dirtyNow := filesDocDirty(state, prefs, data.Document, kind, readOnly)
	if dirtyNow && state.marked == nil && state.PreviewTab && data.Document != nil && state.PreviewPath == data.Document.Path {
		state.PreviewPath = ""
	}

	// Schedule or execute debounced auto-save on the active document.
	if hidden || !prefs.AutoSave || readOnly || o.OnSave == nil || data.Document == nil {
		state.cancelAutoSave()
	} else {
		if !state.lastAutoSaveEnabled && dirtyNow && !state.autoSavePending {
			state.scheduleAutoSave(prefs.AutoSave, data.Document.Path, kind, dirtyNow, readOnly)
		} else if state.autoSavePending && state.autoSavePath == data.Document.Path {
			if !dirtyNow {
				state.cancelAutoSave()
			} else {
				now := c.Now()
				if !now.Before(state.autoSaveDue) {
					if content, ok := state.pendingAutoSaveContent(); ok {
						key := state.codeSyncedKey
						if kind == FileKindMarkdown {
							key = state.mdSyncedKey
						}
						state.saveDocument(key, content, o.OnSave)
					} else {
						state.cancelAutoSave()
					}
				}
			}
		}
	}
	state.lastAutoSaveEnabled = !hidden && prefs.AutoSave
}

// Track the commands exposed by the header independently of the editing
// surface. Typing with unchanged command availability leaves both in place.
type editorTools struct {
	dirty, undo, redo, format bool
	mode                      markdowneditor.Mode
	frontmatter               string
}

func fileTools(md *markdowneditor.State, code *editor.State, kind FileKind, editable bool) editorTools {
	if kind == FileKindMarkdown && md != nil {
		return editorTools{editable && md.Dirty(), md.CanUndo(), md.CanRedo(), md.FormattingOpen(), md.Mode(), md.Frontmatter()}
	}
	if editable && code.Buffer != nil {
		code.Version()
		return editorTools{dirty: code.Buffer.Modified(), undo: code.Buffer.CanUndo(), redo: code.Buffer.CanRedo()}
	}
	return editorTools{}
}
