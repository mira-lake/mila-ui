package threadpanel

import (
	"fmt"
	"math"
	"runtime"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type filesViewSnap struct {
	data             FilesData
	openFiles        []string
	kind             FileKind
	readOnlyOpt      bool
	readOnly         bool
	autoSaveActive   bool
	panelWidth       float32
	wide             bool
	treeOpen         bool
	treeOnLeft       bool
	inlineNarrowTree bool
	narrowTreeSwap   bool
	showDockedTree   bool
	treeVisible      bool
	treeEmptyChanged bool
	showRow2         bool
	viewerKey        string
	bodyMode         int
}

func derefFilesData(ptr *FilesData) FilesData {
	if ptr == nil {
		return FilesData{}
	}
	return *ptr
}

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
// preserving the user's wide docked preference across resizes. Setting
// FileDocument.Reveal to a new *FileLocation positions the loaded source
// editor to that line/column with a brief neutral highlight without modifying
// FilesPrefs or stealing focus. All state is caller-owned via state;
// FilesPanel panics if state is nil. Pass a caller-owned
// *ui.Signal[*FilesData] for live updates; nil reads an empty snapshot.
func FilesPanel(state *FilesState, data *ui.Signal[*FilesData], o FilesOptions) ui.Element {
	if state == nil {
		panic("threadpanel: FilesPanel requires a non-nil *FilesState")
	}
	c := ui.Current()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	owner := mount.Bind(state, func(st *FilesState) {
		st.revealActiveFn = nil
		st.Reset()
		codechrome.ReleaseDetachedMark(&st.Code)
	})
	state.reveal.bindHost(c, theme.TokensOf())
	// Rich text can unmark before it applies the committed text in the
	// same event. Wait for that edit before switching to the source.
	readers.WatchBool(func() bool {
		d := readPtr(data)
		if d == nil || !state.reveal.pending(d.Document) {
			return false
		}
		return resolveDocumentKind(d.Document) == FileKindMarkdown && state.Markdown.Composing()
	}, func(active, prev bool) {
		if prev && !active {
			c.Post(func() {
				if owner.Owner() != state {
					return
				}
				if d := peekPtr(data); d != nil && state.reveal.pending(d.Document) {
					state.Refresh()
				}
			})
		}
	})

	panelLabel := propTextOrI18n(c, o.Label, "threadPanelFilesTitle")
	root := panelFrame().Ref(&state.rootHandle).
		Style(s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))).
		Role(ui.RoleGroup).
		Label(panelLabel)
	rootProbe := paintutil.DisabledProbe(root)
	ui.OnCleanup(func() {
		if state.rootHandle == root {
			state.rootHandle = ui.Element{}
		}
		if rootProbe.Valid() {
			rootProbe.Remove()
		}
		rootProbe = ui.Element{}
	})

	panelWidthSig := ui.NewSignal(resolveFilesWidth(state, o.Width))
	if isFinitePositive(o.Width) {
		root.Style(s.Width(o.Width))
	} else {
		lastSize := ui.Size{Width: state.lastPanelW}
		mount.WatchSize(root, &lastSize, func(wChanged, _ bool) {
			if wChanged {
				state.lastPanelW = lastSize.Width
				panelWidthSig.Set(lastSize.Width)
			}
		})
	}

	rootInView := root.InView(ui.InViewOptions{})
	var treeInView ui.Reader[bool]
	bindTreeInView := func(el ui.Element) {
		inView := el.InView(ui.InViewOptions{})
		treeInView = inView
		ui.OnCleanup(func() {
			if treeInView == inView {
				treeInView = nil
			}
		})
	}

	buildSnap := func(d FilesData, roOpt bool, pw float32, hidden bool) *filesViewSnap {
		prepareFiles(c, state, d, prefs, o, roOpt, hidden)

		wide := pw >= WideSplitThreshold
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

		openFiles := resolveOpenFiles(d)
		state.pruneTabMenus(openFiles)
		if !state.PreviewTab || (state.PreviewPath != "" && !slices.Contains(openFiles, state.PreviewPath)) {
			state.PreviewPath = ""
		}

		isEmpty := d.Document == nil && len(openFiles) == 0
		if isEmpty && (!state.hasWasEmptyDoc || !state.wasEmptyDoc) {
			if state.hasWasEmptyDoc {
				if wide && !treeOpen {
					prefs.TreeClosed = false
					treeOpen = true
					notifyFilesPrefsChange(o.OnPrefsChange, prefs)
				}
				if len(d.Tree) > 0 {
					state.focusSearchPending = true
				}
			} else {
				if len(d.Tree) > 0 && (treeOpen || !wide) {
					state.focusSearchPending = true
				}
			}
		}
		if d.Document != nil && d.Document.Path != "" {
			state.SelectedPath = d.Document.Path
		} else if isEmpty && state.hasWasEmptyDoc && !state.wasEmptyDoc {
			state.SelectedPath = ""
		}
		state.wasEmptyDoc = isEmpty
		state.hasWasEmptyDoc = true

		kind := resolveDocumentKind(d.Document)
		readOnly := roOpt || (d.Document != nil && d.Document.ReadOnly)
		inlineNarrowTree := !wide && d.Document == nil && len(d.Tree) > 0
		narrowTreeSwap := !wide && d.Document != nil && treeOpen
		if narrowTreeSwap {
			state.reveal.clearHighlight()
		}
		showDockedTree := wide && treeOpen
		treeVisible := showDockedTree || narrowTreeSwap || inlineNarrowTree

		if hidden {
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
		showRow2 := d.Document != nil && !narrowTreeSwap
		if !showRow2 {
			state.pathMenuOpen = false
		}

		if treeVisible {
			syncFilesTreeState(state, prefs, d, narrowTreeSwap)
		}
		treeEmptyChanged := prefs.FilterChangedOnly && len(state.Tree.Nodes) == 0

		treeOnLeft := prefs.EffectiveTreePosition() == FilesTreeLeft
		bodyMode := 1
		if inlineNarrowTree || narrowTreeSwap {
			bodyMode = 0
		} else if treeOnLeft {
			bodyMode = 2
		}

		viewerKey := computeFilesViewerKey(state, prefs, d.RootPath, d.Document, kind)

		return &filesViewSnap{
			data:             d,
			openFiles:        openFiles,
			kind:             kind,
			readOnlyOpt:      roOpt,
			readOnly:         readOnly,
			autoSaveActive:   prefs.AutoSave && !readOnly && o.OnSave != nil,
			panelWidth:       pw,
			wide:             wide,
			treeOpen:         treeOpen,
			treeOnLeft:       treeOnLeft,
			inlineNarrowTree: inlineNarrowTree,
			narrowTreeSwap:   narrowTreeSwap,
			showDockedTree:   showDockedTree,
			treeVisible:      treeVisible,
			treeEmptyChanged: treeEmptyChanged,
			showRow2:         showRow2,
			viewerKey:        viewerKey,
			bodyMode:         bodyMode,
		}
	}

	snapMemo := ui.NewSignal((*filesViewSnap)(nil)).OwnedWrite()
	type filesSnapKey struct {
		d      *FilesData
		rev    uint64
		ro     bool
		pwBits uint32
		hidden bool
	}
	readers.WatchAny(func() any {
		pw := panelWidthSig.Get()
		pwBits := math.Float32bits(pw)
		if !isFinitePositive(pw) {
			pwBits = 0
		}
		return filesSnapKey{
			d:      readPtr(data),
			rev:    state.changes(),
			ro:     prop.ReadBool(o.ReadOnly),
			pwBits: pwBits,
			hidden: c.WindowHidden().Get(),
		}
	}, func(nextRaw, _ any) {
		k := nextRaw.(filesSnapKey)
		snapMemo.Set(buildSnap(derefFilesData(k.d), k.ro, math.Float32frombits(k.pwBits), k.hidden))
	})

	toolsMemo := ui.NewMemoFunc(func() *editorTools {
		snap := snapMemo.Get()
		if snap == nil {
			return &editorTools{}
		}
		t := state.fileTools(snap.data.Document, snap.kind, snap.showRow2 && !snap.readOnly)
		if t.dirty && !state.composing() && snap.data.Document != nil && state.PreviewPath == snap.data.Document.Path {
			state.PreviewPath = ""
		}
		return &t
	}, func(a, b *editorTools) bool {
		return a != nil && b != nil && *a == *b
	})

	state.revealActiveFn = func(highlight bool) {
		if c.WindowHidden().Peek() {
			return
		}
		if !rootInView.Peek() || treeInView == nil || !treeInView.Peek() {
			return
		}
		snap := snapMemo.Peek()
		if snap == nil {
			return
		}
		d := derefFilesData(peekPtr(data))
		if d.Document == nil || d.Document.Path == "" {
			return
		}
		treeOpen := state.narrowTreeView
		if snap.wide {
			treeOpen = prefs.TreeOpen()
		}
		if !treeOpen {
			return
		}
		narrowTreeSwap := !snap.wide && treeOpen
		syncFilesTreeState(state, prefs, d, narrowTreeSwap)
		node := lookupFilesTreeNode(state, d.Document.Path)
		if node == nil {
			return
		}
		activeItem := state.Tree.Item(node)
		state.Tree.SetActive(activeItem)
		state.Tree.Locate(activeItem, highlight)
	}

	rootHidden := c.WindowHidden()
	root.OnKey(func(k ui.KeyEvent) bool {
		if rootHidden.Peek() || mount.DisabledSync(root, rootProbe) {
			return false
		}
		cmdMod := k.Mods == ui.Cmd || (ui.Ctrl != ui.Cmd && k.Mods == ui.Ctrl)
		cmdShift := k.Mods == ui.Cmd|ui.Shift || (ui.Ctrl != ui.Cmd && k.Mods == ui.Ctrl|ui.Shift)
		cmdAlt := k.Mods == ui.Cmd|ui.Alt || (ui.Ctrl != ui.Cmd && k.Mods == ui.Ctrl|ui.Alt)
		cmdShiftAlt := k.Mods == ui.Cmd|ui.Shift|ui.Alt || (ui.Ctrl != ui.Cmd && k.Mods == ui.Ctrl|ui.Shift|ui.Alt)

		switch {
		case cmdMod && k.Key == ui.KeyP:
			snap := snapMemo.Peek()
			if !snap.wide && snap.data.Document == nil && len(snap.data.Tree) == 0 {
				return false
			}
			requestFilesSearchFocus(state, prefs, o.OnPrefsChange, snap.wide, snap.inlineNarrowTree, snap.treeVisible)
			return true
		case cmdShift && k.Key == ui.KeyY:
			snap := snapMemo.Peek()
			if snap.inlineNarrowTree || (!snap.wide && snap.data.Document == nil && len(snap.data.Tree) == 0) {
				return false
			}
			toggleFilesTree(state, prefs, o.OnPrefsChange, snap.wide, snap.treeVisible)
			return true
		case cmdAlt && k.Key == ui.KeyC:
			snap := snapMemo.Peek()
			if snap.data.Document == nil || snap.data.Document.Path == "" {
				return false
			}
			copyPathValue(joinRootPath(snap.data.RootPath, snap.data.Document.Path), o.OnCopyPath)
			return true
		case cmdShiftAlt && k.Key == ui.KeyC:
			snap := snapMemo.Peek()
			if snap.data.Document == nil || snap.data.Document.Path == "" {
				return false
			}
			copyPathValue(relativeToRootPath(snap.data.RootPath, snap.data.Document.Path), o.OnCopyPath)
			return true
		case cmdMod && k.Key == ui.KeyW && canCloseFiles(o):
			snap := snapMemo.Peek()
			if snap.data.Document == nil || snap.data.Document.Path == "" {
				return false
			}
			closeFilesBatch(state, o, []string{snap.data.Document.Path})
			return true
		case k.Mods == 0 && k.Key == ui.KeyEscape:
			snap := snapMemo.Peek()
			if !snap.narrowTreeSwap || state.optionsMenuOpen || state.overflowMenuOpen {
				return false
			}
			closeNarrowFilesTree(state, true)
			return true
		default:
			return false
		}
	})

	return root.Children(func() {
		renderFilesRow1Header(state, prefs, snapMemo, panelLabel, toolsMemo, o)
		ui.Show(func() bool { return snapMemo.Get().showRow2 }, func() {
			renderFilesRow2Header(state, prefs, snapMemo, toolsMemo, o)
		})
		ui.Box().Key("body-stage").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
			mount.KeyedInt(func() int {
				mode := snapMemo.Get().bodyMode
				dirBit := 0
				if c.Direction() == ui.RightToLeft {
					dirBit = 1
				}
				return (mode << 1) | dirBit
			}, func(packed int) {
				bodyMode := packed >> 1
				parentDir := ui.LeftToRight
				if packed&1 != 0 {
					parentDir = ui.RightToLeft
				}
				if bodyMode == 0 {
					inlineTree := ui.Column().Key("tree-inline").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
					bindTreeInView(inlineTree)
					inlineTree.Children(func() {
						renderFilesTreePane(state, prefs, snapMemo, o, snapMemo.Peek().narrowTreeSwap)
					})
					return
				}

				treeOnLeft := bodyMode == 2
				rowDir := ui.LeftToRight
				if treeOnLeft {
					rowDir = ui.RightToLeft
				}
				preview, commitWidth := state.paneWidth(&prefs.TreeWidth)
				shownWidth := func() float32 {
					snap := snapMemo.Get()
					shownTreeW, minTreeW, maxTreeW := resolveDockedTreeWidth(prefs, snap.panelWidth)
					v := preview.Get()
					if !isFinitePositive(v) {
						return shownTreeW
					}
					return min(maxTreeW, max(minTreeW, v))
				}

				// Keep the editor in the first child slot as the tree opens or
				// closes. Row direction places the tree on the requested physical
				// side. Each pane keeps the window's own reading direction.
				body := ui.Row().Key("body-row").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Direction(rowDir)
				body.Children(func() {
					ui.Column().Key("viewer-column").Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Direction(parentDir).Children(func() {
						renderFilesViewerPane(state, prefs, snapMemo, o)
					})
					ui.Show(func() bool { return snapMemo.Get().showDockedTree }, func() {
						dockedTree := ui.Column().Key("tree-docked").Style(
							s.Width(shownWidth),
							s.Height(s.Fill),
							s.NoShrink(true),
							s.MinWidth(0),
							s.MinHeight(0),
							s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
						).Direction(parentDir).Ref(&state.dockedTreeHandle)
						ui.OnCleanup(func() {
							if state.dockedTreeHandle == dockedTree {
								state.dockedTreeHandle = ui.Element{}
							}
						})
						bindTreeInView(dockedTree)
						dockedTree.Children(func() {
							renderFilesTreePane(state, prefs, snapMemo, o, false)
						})
					})
				})

				sign := float32(-1)
				if treeOnLeft {
					sign = 1
				}
				seamdivider.Render(seamdivider.Options{
					Key: "files-tree-splitter",
					Ref: &state.treeDividerHandle,
					Read: func() seamdivider.Spec {
						_ = c.Locale()
						snap := snapMemo.Get()
						if !snap.showDockedTree {
							return seamdivider.Spec{Visible: false}
						}
						_, minTreeW, maxTreeW := resolveDockedTreeWidth(prefs, snap.panelWidth)
						shown := shownWidth()
						seamX := snap.panelWidth - shown
						if sign > 0 {
							seamX = shown
						}
						return seamdivider.Spec{
							Label:        panelTextIn(c, "threadPanelFilesSplitterLabel", nil),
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
							},
						}
					},
				})
			})
		})
	})
}

func computeFilesViewerKey(state *FilesState, prefs *FilesPrefs, rootPath string, doc *FileDocument, kind FileKind) string {
	if doc == nil {
		return "empty"
	}
	if doc.Loading {
		return "loading"
	}
	if doc.Error != "" {
		return "error:" + rootPath + "\x00" + doc.Error
	}
	if doc.TooLarge {
		return "toolarge:" + rootPath + "\x00" + doc.Path + "\x00" + doc.Revision + "\x00" + doc.SizeLabel
	}
	if kind == FileKindBinary {
		return "binary:" + rootPath + "\x00" + doc.Path + "\x00" + doc.Revision + "\x00" + doc.SizeLabel
	}
	previewMode := state.reveal.preview(prefs)
	switch kind {
	case FileKindMarkdown:
		return fmt.Sprintf("md:%d", state.mdLoadGen)
	case FileKindImage:
		if !doc.display(kind).ShowsCodeEditor(previewMode) {
			return fmt.Sprintf("img:%d:%s\x00%s\x00%s", state.previewGen, rootPath, doc.Path, doc.Revision)
		}
		return fmt.Sprintf("code:%d", state.codeLoadGen)
	case FileKindHTML:
		if !doc.display(kind).ShowsCodeEditor(previewMode) {
			return fmt.Sprintf("html:%d:%s\x00%s\x00%s", state.previewGen, rootPath, doc.Path, doc.Revision)
		}
		return fmt.Sprintf("code:%d", state.codeLoadGen)
	default:
		return fmt.Sprintf("code:%d", state.codeLoadGen)
	}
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

func renderFilesOpenInTabButton(docPath string, onOpen func(string)) {
	if onOpen == nil || docPath == "" {
		return
	}
	c := ui.Current()
	openLabel := i18n.Live(c, "threadPanelFilesOpenInTab")
	renderPromoteTabIconButton("open-in-tab", openLabel, openLabel, true, func() {
		onOpen(docPath)
	})
}

func renderFilesTreeToggleButton(state *FilesState, prefs *FilesPrefs, snapReader ui.Reader[*filesViewSnap], onPrefsChange func(FilesPrefs)) {
	c := ui.Current()
	treeLabel := i18n.Live(c, "threadPanelFilesToggleTree")
	// The hint follows the pointer on the enclosing slot. Giving keyboard
	// focus back to the trigger must not open a tooltip over the tree.
	ui.Row().Style(s.NoShrink(true)).Tooltip(treeLabel).Children(func() {
		toggleBtn := bindPanelClick(button.IconButton(treeLabel, icons.FolderTree(), button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			Selected: func() bool { return snapReader.Get().treeVisible },
		}).Disabled(func() bool { return snapReader.Get().inlineNarrowTree }).Key("tree-toggle").Ref(&state.treeToggleHandle).Expanded(func() bool { return snapReader.Get().treeVisible }).Tooltip(""), func() {
			snap := snapReader.Peek()
			if !snap.inlineNarrowTree {
				toggleFilesTree(state, prefs, onPrefsChange, snap.wide, snap.treeVisible)
			}
		})
		ui.OnCleanup(func() {
			if state.treeToggleHandle == toggleBtn {
				state.treeToggleHandle = ui.Element{}
			}
		})
		flushTreeFocus := func() {
			if state.treeFocusPending {
				state.treeFocusPending = false
				focusWhenMounted(toggleBtn)
			}
		}
		flushTreeFocus()
		readers.WatchAny(func() any { return snapReader.Get() }, func(_, _ any) {
			flushTreeFocus()
		})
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

func prepareFiles(c *ui.Context, state *FilesState, data FilesData, prefs *FilesPrefs, o FilesOptions, readOnlyOpt, hidden bool) {
	// A relative path and revision only identify a document within its root.
	if (state.lastDocKind != FileKindAuto || state.hasSyncedTree || state.previewKey.active) && state.documentRoot != data.RootPath {
		state.retireRoot()
		syncFilesDocument(state, data.RootPath, nil, FileKindAuto, false)
		state.reveal.reset(&state.Markdown)
		state.SelectedPath = ""
		state.PreviewPath = ""
	}
	state.documentRoot = data.RootPath
	confirmed := state.acceptSave(data.Document)
	if confirmed && o.OnDraftChange != nil {
		o.OnDraftChange(data.Document.Path, state.draftAfterSave(data.Document.Content))
	}
	// Flush pending debounced auto-save before switching away from a dirty file,
	// or cancel immediately when auto-save / writer eligibility drops.
	if hidden || !prefs.AutoSave || o.OnSave == nil || readOnlyOpt {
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
	kind := resolveDocumentKind(doc)
	state.reveal.syncDocument(data.RootPath, doc, &state.Markdown)
	if state.reveal.pending(doc) {
		// A composition on the outgoing document ends in syncFilesDocument.
		sameEditor := state.lastDocPath == doc.Path && state.lastDocKind == kind
		if doc.display(kind).SupportsDualPreviewSource() && (!sameEditor || !state.composing()) {
			var existing *editor.Buffer
			if state.hasCodeSynced && state.codeSyncedKey == (filesDocSyncKey{path: doc.Path, revision: doc.Revision, kind: kind}) {
				existing = state.Code.Buffer
			}
			state.reveal.prepareSource(doc, existing, prefs)
		}
	}
	if doc == nil || state.lastDocPath != doc.Path || state.syncedRootPath != data.RootPath {
		state.pathMenuOpen = false
	}
	if doc == nil || doc.Loading || doc.Error != "" || doc.TooLarge || state.lastDocPath != doc.Path || kind != FileKindMarkdown {
		state.Markdown.Dismiss()
	}
	showCode := doc.display(kind).ShowsCodeEditor(state.reveal.preview(prefs))
	if !showCode || state.codeSyncedKey.path != doc.Path || state.codeSyncedKey.revision != doc.Revision || state.codeSyncedKey.kind != kind {
		retireEditor(state.codeHandle)
	}
	syncFilesDocument(state, data.RootPath, doc, kind, showCode)
	readOnly := readOnlyOpt || (data.Document != nil && data.Document.ReadOnly)
	state.applyEditorPrefs(prefs)
	if !showCode && kind != FileKindMarkdown {
		state.reveal.clearHighlight()
	} else if !state.composing() && state.reveal.apply(doc, kind, &state.Code, &state.Markdown, prefs, o.ColorMode) {
		state.narrowTreeView, state.narrowTreeJustOpened = false, false
	}

	dirtyNow := filesDocDirty(state, prefs, data.Document, kind, readOnly)
	if dirtyNow && !state.composing() && state.PreviewTab && data.Document != nil && state.PreviewPath == data.Document.Path {
		state.PreviewPath = ""
	}

	// Schedule or execute debounced auto-save on the active document.
	if hidden || !prefs.AutoSave || readOnly || o.OnSave == nil || data.Document == nil {
		state.cancelAutoSave()
	} else {
		// Returning to the old baseline cancels the timer. A late save
		// can make that text dirty again. Keep any running deadline.
		if dirtyNow && !state.autoSavePending && (!state.lastAutoSaveEnabled || confirmed) && !state.draftSubmitted() {
			state.scheduleAutoSaveIn(c, prefs.AutoSave, data.Document.Path, kind, dirtyNow, readOnly)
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

func (s *FilesState) fileTools(doc *FileDocument, kind FileKind, editable bool) editorTools {
	if doc == nil || doc.Loading || doc.Error != "" || doc.TooLarge || kind == FileKindBinary {
		return editorTools{}
	}
	if kind == FileKindMarkdown {
		if !s.hasMDSynced || s.mdSyncedKey.path != doc.Path {
			return editorTools{}
		}
		md := &s.Markdown
		return editorTools{editable && md.Dirty(), md.CanUndo(), md.CanRedo(), md.FormattingOpen(), md.Mode(), md.Frontmatter()}
	}
	if !editable {
		return editorTools{}
	}
	if s.hasCodeSynced && s.codeSyncedKey.path == doc.Path && s.codeSyncedKey.kind == kind && s.Code.Buffer != nil {
		s.Code.Version()
		return editorTools{dirty: s.codeDirty(), undo: s.Code.Buffer.CanUndo(), redo: s.Code.Buffer.CanRedo()}
	}
	if doc.display(kind).SupportsDualPreviewSource() && doc.Draft != nil && *doc.Draft != doc.Content {
		return editorTools{dirty: true}
	}
	return editorTools{}
}
