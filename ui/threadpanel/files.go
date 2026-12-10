package threadpanel

import (
	"math"
	"runtime"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
func FilesPanel(c *ui.Context, state *FilesState, data FilesData, o FilesOptions) ui.Element {
	if state == nil {
		panic("threadpanel: FilesPanel requires a non-nil *FilesState")
	}

	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	panelWidth := resolveFilesWidth(c, state, o.Width)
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

	// Flush pending debounced auto-save before switching away from a dirty file,
	// or cancel immediately when auto-save / writer eligibility drops.
	if !prefs.AutoSave || o.OnSave == nil || o.ReadOnly {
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
		} else if data.Document.ReadOnly || data.Document.Loading || data.Document.Error != "" || data.Document.TooLarge {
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

	kind := syncFilesDocument(state, prefs, data.Document)
	readOnly := o.ReadOnly || (data.Document != nil && data.Document.ReadOnly)
	state.applyEditorPrefs(prefs)

	dirtyNow := filesDocDirty(state, prefs, data.Document, kind, readOnly)
	if dirtyNow && state.PreviewTab && data.Document != nil && state.PreviewPath == data.Document.Path {
		state.PreviewPath = ""
	}

	// Schedule or execute debounced auto-save on the active document.
	if !prefs.AutoSave || readOnly || o.OnSave == nil || data.Document == nil {
		state.cancelAutoSave()
	} else {
		if !state.lastAutoSaveEnabled && dirtyNow && !state.autoSavePending {
			state.scheduleAutoSave(c, prefs.AutoSave, data.Document.Path, kind, dirtyNow, readOnly)
		} else if state.autoSavePending && state.autoSavePath == data.Document.Path {
			if !dirtyNow {
				state.cancelAutoSave()
			} else {
				now := c.Now()
				if !now.Before(state.autoSaveDue) {
					savePath := state.autoSavePath
					content, ok := state.pendingAutoSaveContent()
					state.cancelAutoSave()
					if ok {
						o.OnSave(savePath, content)
					}
				} else {
					c.After(state.autoSaveDue.Sub(now))
				}
			}
		}
	}
	state.lastAutoSaveEnabled = prefs.AutoSave

	inlineNarrowTree := !wide && data.Document == nil && len(data.Tree) > 0
	narrowTreeSwap := !wide && data.Document != nil && treeOpen
	showDockedTree := wide && treeOpen
	treeVisible := showDockedTree || narrowTreeSwap || inlineNarrowTree

	if c.WindowHidden() {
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
		label = panelText(c, "threadPanelFilesTitle", nil)
	}

	root := ui.Column(c).Fill().MinWidth(0).MinHeight(0).Bind(&state.rootHandle).
		Background(tok.Surface.Canvas).Role(ui.RoleGroup).Label(label)
	mount.Bind(c, root, "files-panel-mount", state, (*FilesState).Close)
	if isFinitePositive(o.Width) {
		root.Width(o.Width)
	} else {
		services := c.Services()
		root.Draw(func(_ *ui.Painter, r ui.Rect) {
			if isFinitePositive(r.W) && math.Abs(float64(r.W-state.lastPanelW)) > 0.5 {
				state.lastPanelW = r.W
				services.Invalidate()
			}
		})
	}

	openSearch := func() {
		requestFilesSearchFocus(c, state, prefs, o.OnPrefsChange, wide, inlineNarrowTree, treeVisible)
	}
	root.OnShortcut(ui.Cmd, ui.KeyP, openSearch)
	if ui.Ctrl != ui.Cmd {
		root.OnShortcut(ui.Ctrl, ui.KeyP, openSearch)
	}
	if !inlineNarrowTree {
		toggleTree := func() {
			toggleFilesTree(c, state, prefs, o.OnPrefsChange, wide, treeVisible)
		}
		root.OnShortcut(ui.Cmd|ui.Shift, ui.KeyY, toggleTree)
		if ui.Ctrl != ui.Cmd {
			root.OnShortcut(ui.Ctrl|ui.Shift, ui.KeyY, toggleTree)
		}
	}
	if data.Document != nil && data.Document.Path != "" {
		docPath := data.Document.Path
		rootPath := data.RootPath
		services := c.Services()
		onCopy := o.OnCopyPath
		copyAbs := func() {
			copyPathValue(services, joinRootPath(rootPath, docPath), onCopy)
		}
		copyRel := func() {
			copyPathValue(services, relativeToRootPath(rootPath, docPath), onCopy)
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
			closeNarrowFilesTree(c, state, true)
		})
	}

	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)
	parentDir := c.Direction()
	autoSaveActive := prefs.AutoSave && !readOnly && o.OnSave != nil

	el := root.Children(func() {
		renderFilesRow1Header(c, state, prefs, data, o, openFiles, label, dirtyNow, autoSaveActive, readOnly, wide, inlineNarrowTree, treeVisible, reduced, palette, panelWidth)
		if showRow2 {
			renderFilesRow2Header(c, state, prefs, data, o, kind, readOnly, palette, panelWidth, reduced)
		}

		ui.Box(c.Key("body-stage")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() {
			if inlineNarrowTree || narrowTreeSwap {
				ui.Column(c.Key("tree-inline")).Fill().MinWidth(0).MinHeight(0).Children(func() {
					renderFilesTreePane(c, state, prefs, data, o, openFiles, narrowTreeSwap, reduced)
				})
				return
			}

			if showDockedTree {
				shownTreeW, minTreeW, maxTreeW := resolveDockedTreeWidth(prefs, panelWidth)
				treeOnLeft := prefs.EffectiveTreePosition() == FilesTreeLeft

				ui.Row(c.Key("body-row")).Fill().MinWidth(0).MinHeight(0).Direction(ui.LeftToRight).Children(func() {
					renderTreeCol := func() {
						ui.Column(c.Key("tree-docked")).Width(shownTreeW).FillHeight().Shrink(0).
							MinWidth(0).MinHeight(0).Direction(parentDir).Background(tok.Surface.Canvas).
							Bind(&state.dockedTreeHandle).Children(func() {
							renderFilesTreePane(c, state, prefs, data, o, openFiles, false, reduced)
						})
					}
					renderViewerCol := func() {
						ui.Column(c.Key("viewer-column")).Grow(1).FillHeight().MinWidth(0).MinHeight(0).Direction(parentDir).Clip().Children(func() {
							renderFilesViewerPane(c, state, prefs, data, o, kind, readOnly, showRow2, reduced)
						})
					}
					if treeOnLeft {
						renderTreeCol()
						renderViewerCol()
					} else {
						renderViewerCol()
						renderTreeCol()
					}
				})

				seamX := panelWidth - shownTreeW
				sign := float32(-1)
				if treeOnLeft {
					seamX = shownTreeW
					sign = 1
				}
				seamdivider.Render(c, seamdivider.Options{
					Key:          "files-tree-splitter",
					Label:        panelText(c, "threadPanelFilesSplitterLabel", nil),
					Visible:      true,
					Physical:     true,
					SeamX:        seamX,
					Sign:         sign,
					Width:        &prefs.TreeWidth,
					Shown:        shownTreeW,
					Reset:        filesDockedTreeWidth,
					DefaultWidth: filesDockedTreeWidth,
					DragMin:      minTreeW,
					DragMax:      maxTreeW,
					MinBound:     minTreeW,
					StaticMax:    filesTreeMaxWidth,
					FocusHandle:  &state.treeDividerHandle,
					OnCommit: func(float32) {
						notifyFilesPrefsChange(o.OnPrefsChange, prefs)
					},
				})
				return
			}

			ui.Column(c.Key("body-row")).Fill().MinWidth(0).MinHeight(0).Children(func() {
				renderFilesViewerPane(c, state, prefs, data, o, kind, readOnly, showRow2, reduced)
			})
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

func resolveFilesWidth(c *ui.Context, state *FilesState, explicit float32) float32 {
	if isFinitePositive(explicit) {
		return explicit
	}
	boundsW := state.rootHandle.Bounds(c).W
	if isFinitePositive(boundsW) {
		return boundsW
	}
	if isFinitePositive(state.lastPanelW) {
		return state.lastPanelW
	}
	winW, _ := c.Size()
	return threadcore.ResolvePanelWidth(explicit, boundsW, state.lastPanelW, winW)
}

func toggleFilesTree(c *ui.Context, state *FilesState, prefs *FilesPrefs, onPrefsChange func(FilesPrefs), wide, treeVisible bool) {
	if wide {
		if treeVisible && c != nil && (state.dockedTreeHandle.FocusWithin(c) || state.treeDividerHandle.FocusWithin(c)) {
			state.treeFocusPending = true
		}
		prefs.TreeClosed = treeVisible
		notifyFilesPrefsChange(onPrefsChange, prefs)
		return
	}
	if !treeVisible {
		state.narrowTreeView = true
		state.narrowTreeJustOpened = true
	} else {
		closeNarrowFilesTree(c, state, true)
	}
}

func closeNarrowFilesTree(c *ui.Context, state *FilesState, restoreFocus bool) {
	state.narrowTreeView = false
	state.narrowTreeJustOpened = false
	if restoreFocus {
		state.treeFocusPending = true
		if c != nil {
			state.treeToggleHandle.Focus(c)
		}
	}
}

func renderFilesOpenInTabButton(c *ui.Context, doc *FileDocument, onOpen func(string), reduced bool) {
	if onOpen == nil || doc == nil || doc.Path == "" {
		return
	}
	docPath := doc.Path
	openLabel := panelText(c, "threadPanelFilesOpenInTab", nil)
	renderPromoteTabIconButton(c, "open-in-tab", openLabel, openLabel, true, reduced, func() {
		onOpen(docPath)
	})
}

func renderFilesTreeToggleButton(c *ui.Context, state *FilesState, prefs *FilesPrefs, onPrefsChange func(FilesPrefs), wide, inlineNarrowTree, treeVisible, reduced bool) {
	treeLabel := panelText(c, "threadPanelFilesToggleTree", nil)
	toggleBtn := button.IconButton(c.Key("tree-toggle"), treeLabel, icons.FolderTree(), button.Style{
		Variant:      button.Quiet,
		Size:         button.Compact,
		Selected:     treeVisible,
		Disabled:     inlineNarrowTree,
		ReduceMotion: reduced,
	}).Bind(&state.treeToggleHandle).Expanded(treeVisible).Tooltip(treeLabel).OnClick(func() {
		if !inlineNarrowTree {
			toggleFilesTree(c, state, prefs, onPrefsChange, wide, treeVisible)
		}
	})
	if state.treeFocusPending {
		state.treeFocusPending = false
		toggleBtn.Focus(ui.FocusOptions{PreventScroll: true})
	}
}

func renderFilesHeaderDivider(c *ui.Context, key string) {
	c.Key(key)
	divider.Divider(c, divider.Options{
		Orientation: ui.Vertical,
		Hairline:    true,
		Length:      16,
		Decorative:  true,
	}).Margin(0, theme.SpaceHairline)
}
