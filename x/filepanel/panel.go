package filepanel

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"

	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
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
	data           Data
	openFiles      []string
	kind           Kind
	readOnlyOpt    bool
	readOnly       bool
	autoSaveActive bool
	panelWidth     float32
	wide           bool

	inlineNarrowTree bool
	narrowTreeSwap   bool
	showDockedTree   bool
	treeVisible      bool
	treeEmptyChanged bool
	showRow2         bool
	viewerKey        string
	bodyMode         int
}

func (s *filesViewSnap) treeToggleDisabled() bool {
	return !s.wide && s.data.Document == nil
}

func derefFilesData(ptr *Data) Data {
	if ptr == nil {
		return Data{}
	}
	return *ptr
}

// Panel renders a responsive workspace file browser and editor panel with
// a 2-row 34-DIP full-width slim header: Row 1 hosts open multi-file tabs (with
// overflow dropdown, optional single-slot PreviewTab mode, close actions, and
// right-click context menu) plus trailing tree/options triggers; Row 2 (hidden
// when no file is open or while browsing the narrow full-pane tree) hosts the
// leading promote button, file type icon, full path with Copy submenu, optional
// Markdown YAML frontmatter HoverCard trigger, and active editor controls.
// At widths >= 520 DIP, the directory tree docks beside the viewer with a
// draggable flush-seam splitter; below 520 DIP, toggling the tree swaps the
// body to a full-width inline file tree while preserving the user's wide docked
// preference across resizes. Setting Document.Reveal to a new *Location
// positions the loaded source editor to that line/column with a brief neutral
// highlight without modifying Prefs or stealing focus. All state is caller-owned
// via state; Panel panics if state is nil. Pass a caller-owned
// *ui.Signal[*Data] for live updates; nil reads an empty snapshot.
func Panel(state *State, data *ui.Signal[*Data], o Options) ui.Element {
	if state == nil {
		panic("filepanel: Panel requires a non-nil *State")
	}
	c := ui.Current()
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}

	owner := mount.Bind(state, func(st *State) {
		st.revealActiveFn = nil
		st.detach()
		st.clearHandles()
		clear(st.tabMenuOpen)
		codechrome.ReleaseDetachedMark(&st.Code)
	})
	panelLabel := panelchrome.PropTextOrI18n(c, o.Label, "threadPanelFilesTitle")
	root := panelchrome.PanelFrame().Ref(&state.rootHandle).
		Style(s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas }))).
		Role(ui.RoleGroup).
		Label(panelLabel)
	_, disabledNow := mount.ObserveHostDisabled(root)
	gate := overlay.TrackAvailability(root, readers.FlagOf(disabledNow), nil)
	state.reveal.bindHost(c, theme.TokensOf(), gate)
	state.save.bindHost(gate, &state.updates, false, prefs, o.ReadOnly, o.OnSave, func(key docSyncKey, _ bool) (*Document, bool) {
		d := panelchrome.PeekPtr(data)
		if d == nil {
			// Only a reconciled empty snapshot has parked the outgoing file.
			return nil, state.documentRoot == "" && state.save.queue == nil
		}
		if state.documentRoot != d.RootPath {
			return nil, false
		}
		if d.Document == nil || d.Document.Path != key.path {
			return nil, true
		}
		return d.Document, key.matchesDocument(d.Document)
	})
	state.save.watchMarkdown(&state.Markdown, func() bool { return state.inputPending() })
	state.save.onSaved = o.OnDraftChange
	ui.OnCleanup(func() {
		if state.rootHandle == root {
			state.rootHandle = ui.Element{}
		}
	})

	panelWidthSig := ui.NewSignal(resolveFilesWidth(state, o.Width))
	if threadcore.IsFinitePositive(o.Width) {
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

	var treeInView *overlay.AvailabilityGate
	bindTreeInView := func(el ui.Element) {
		inView := overlay.TrackAvailability(el, nil, nil)
		treeInView = inView
		ui.OnCleanup(func() {
			if treeInView == inView {
				treeInView = nil
			}
		})
	}

	snapMemo := ui.NewSignal((*filesViewSnap)(nil)).OwnedWrite()
	tabButtons := make(map[string]ui.Element)
	activeTabButton := func() ui.Element {
		if a := gate.Peek(); a.Hidden || a.Disabled {
			return ui.Element{}
		}
		if snap := snapMemo.Peek(); snap != nil && snap.data.Document != nil {
			if el := tabButtons[snap.data.Document.Path]; el.Valid() {
				return el
			}
		}
		return ui.Element{}
	}
	tabHandoff := &mount.HandoffOnRemoval{
		PreventScroll: true,
		Candidates: func() []ui.Element {
			if el := activeTabButton(); el.Valid() {
				return []ui.Element{el}
			}
			return nil
		},
	}
	buildSnap := func(d Data, roOpt bool, pw float32, hidden, disabled bool, prior *filesViewSnap) *filesViewSnap {
		previous := snapMemo.Peek()
		// Capture viewer focus before prepareFiles/leaveEditor clears it on close.
		viewerHadFocus := !hidden && !disabled && state.viewerHandle.Valid() && ui.Untrack(state.viewerHandle.FocusWithin)
		// Reset can rebuild the same mounted snapshot without a new
		// publication. That refresh must not start a second write.
		rebind := state.save.queue == nil && previous != nil && previous.data.Document == d.Document
		prepareFiles(c, state, d, prefs, o, roOpt, hidden || disabled, rebind)

		wide := pw >= panelchrome.WideSplitThreshold
		if d.Document == nil || state.hasLastWide && state.lastWide != wide {
			state.narrowTreeView = false
			state.narrowTreeJustOpened = false
		}
		state.lastWide = wide
		state.hasLastWide = true
		treeOpen := state.narrowTreeView
		if wide {
			treeOpen = prefs.TreeOpen()
		}

		var openFiles []string
		if prior != nil {
			openFiles = prior.openFiles
		} else {
			openFiles = resolveOpenFiles(d)
		}
		state.pruneTabMenus(openFiles)
		if !state.PreviewTab {
			state.pendingPreview = ""
		} else if state.pendingPreview != "" && slices.Contains(openFiles, state.pendingPreview) {
			state.PreviewPath = state.pendingPreview
			state.pendingPreview = ""
		}
		if !state.PreviewTab || (state.PreviewPath != "" && !slices.Contains(openFiles, state.PreviewPath)) {
			state.PreviewPath = ""
		}

		isEmpty := d.Document == nil && len(openFiles) == 0
		if isEmpty && (!state.hasWasEmptyDoc || !state.wasEmptyDoc) {
			if state.hasWasEmptyDoc {
				if wide && !treeOpen {
					prefs.TreeClosed = false
					notifyPrefsChange(o.OnPrefsChange, prefs)
					treeOpen = prefs.TreeOpen()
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
			state.Tree.SetSelected("")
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
		if viewerHadFocus && !narrowTreeSwap && previous != nil && previous.data.Document != nil &&
			d.RootPath == previous.data.RootPath &&
			d.Document != nil && d.Document.Path != "" && d.Document.Path != previous.data.Document.Path &&
			!slices.Contains(openFiles, previous.data.Document.Path) {
			c.Post(func() {
				if !c.WindowActive().Peek() || c.WindowHidden().Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
					return
				}
				if el := activeTabButton(); el.Valid() {
					el.Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
		}

		if treeVisible && (prior == nil || !prior.treeVisible || prior.narrowTreeSwap != narrowTreeSwap) {
			syncFilesTreeState(state, prefs, d, narrowTreeSwap && (previous == nil || !previous.narrowTreeSwap))
		}
		treeEmptyChanged := prefs.FilterChangedOnly && len(state.Tree.Nodes) == 0

		treeOnLeft := prefs.EffectiveTreePosition() == TreeLeft
		bodyMode := 1
		if inlineNarrowTree || narrowTreeSwap {
			bodyMode = 0
		} else if treeOnLeft {
			bodyMode = 2
		}

		viewerKey := computeFilesViewerKey(state, prefs, d.RootPath, d.Document, kind)

		return &filesViewSnap{
			data:           d,
			openFiles:      openFiles,
			kind:           kind,
			readOnlyOpt:    roOpt,
			readOnly:       readOnly,
			autoSaveActive: prefs.AutoSave && !state.save.needsManualSave(state.save.queue) && !readOnly && o.OnSave != nil,
			panelWidth:     pw,
			wide:           wide,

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

	type filesSnapKey struct {
		d                *Data
		rev              uint64
		ro               bool
		pwBits           uint32
		hidden, disabled bool
	}
	readers.WatchAny(func() any {
		pw := panelWidthSig.Get()
		pwBits := math.Float32bits(pw)
		if !threadcore.IsFinitePositive(pw) {
			pwBits = 0
		}
		a := gate.Get()
		return filesSnapKey{
			d:        panelchrome.ReadPtr(data),
			rev:      state.updates.Changes(),
			ro:       prop.ReadBool(o.ReadOnly),
			pwBits:   pwBits,
			hidden:   a.Hidden,
			disabled: a.Disabled,
		}
	}, func(nextRaw, prevRaw any) {
		k := nextRaw.(filesSnapKey)
		var prior *filesViewSnap
		if prev, ok := prevRaw.(filesSnapKey); ok {
			prev.pwBits = k.pwBits
			if prev == k {
				prior = snapMemo.Peek()
			}
		}
		snapMemo.Set(buildSnap(derefFilesData(k.d), k.ro, math.Float32frombits(k.pwBits), k.hidden, k.disabled, prior))
	})

	// FileTree publishes reads on its own revision, independently of Data.
	readers.WatchBool(func() bool {
		state.Tree.SelectedValue()
		return state.readCompleted()
	}, func(changed, _ bool) {
		if changed {
			state.Refresh()
		}
	})
	toolsMemo := ui.NewMemoFunc(func() *editorTools {
		snap := snapMemo.Get()
		if snap == nil {
			return &editorTools{}
		}
		t := state.fileTools(snap.data.Document, snap.kind, snap.showRow2 && !snap.readOnly)
		if t.dirty && !state.inputPending() && snap.data.Document != nil && state.PreviewPath == snap.data.Document.Path {
			state.PreviewPath = ""
		}
		return &t
	}, func(a, b *editorTools) bool {
		return a != nil && b != nil && *a == *b
	})

	state.revealActiveFn = func(highlight bool) {
		a := gate.Peek()
		if a.Hidden {
			return
		}
		if !a.InView || treeInView == nil || !treeInView.Peek().InView {
			return
		}
		snap := snapMemo.Peek()
		if snap == nil {
			return
		}
		d := derefFilesData(panelchrome.PeekPtr(data))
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
		syncFilesTreeState(state, prefs, d, false)
		node := lookupFilesTreeNode(state, d.Document.Path)
		if node == nil {
			return
		}
		activeItem := state.Tree.Item(node)
		state.Tree.SetActive(activeItem)
		state.Tree.Locate(activeItem, highlight)
	}

	root.OnKey(func(k ui.KeyEvent) bool {
		if a := gate.Peek(); a.Hidden || a.Disabled {
			return false
		}
		cmdMod := k.Mods == ui.Cmd || (ui.Ctrl != ui.Cmd && k.Mods == ui.Ctrl)
		cmdShift := k.Mods == ui.Cmd|ui.Shift || (ui.Ctrl != ui.Cmd && k.Mods == ui.Ctrl|ui.Shift)
		cmdAlt := k.Mods == ui.Cmd|ui.Alt || (ui.Ctrl != ui.Cmd && k.Mods == ui.Ctrl|ui.Alt)
		cmdShiftAlt := k.Mods == ui.Cmd|ui.Shift|ui.Alt || (ui.Ctrl != ui.Cmd && k.Mods == ui.Ctrl|ui.Shift|ui.Alt)

		switch {
		case isSaveShortcut(k):
			snap := snapMemo.Peek()
			return snap != nil && handleSaveShortcut(
				c, gate, o.OnSave, snap.data.Document.ready(), snap.readOnly, snap.kind,
				state.save.queue, state.inputPending(), func(key docSyncKey) {
					state.saveDocument(key, o.OnSave)
					state.Refresh()
				},
			)
		case cmdMod && k.Key == ui.KeyP:
			snap := snapMemo.Peek()
			if !snap.wide && snap.data.Document == nil && len(snap.data.Tree) == 0 {
				return false
			}
			requestFilesSearchFocus(state, prefs, o.OnPrefsChange, snap.wide, snap.inlineNarrowTree, snap.treeVisible)
			return true
		case cmdShift && k.Key == ui.KeyY:
			snap := snapMemo.Peek()
			if snap.treeToggleDisabled() {
				return false
			}
			toggleFilesTree(state, prefs, o.OnPrefsChange, snap.wide, snap.treeVisible)
			state.Refresh()
			return true
		case cmdAlt && k.Key == ui.KeyC:
			snap := snapMemo.Peek()
			if snap.data.Document == nil || snap.data.Document.Path == "" {
				return false
			}
			panelchrome.CopyPathValue(panelchrome.JoinRootPath(snap.data.RootPath, snap.data.Document.Path), o.OnCopyPath)
			return true
		case cmdShiftAlt && k.Key == ui.KeyC:
			snap := snapMemo.Peek()
			if snap.data.Document == nil || snap.data.Document.Path == "" {
				return false
			}
			panelchrome.CopyPathValue(panelchrome.RelativeToRootPath(snap.data.RootPath, snap.data.Document.Path), o.OnCopyPath)
			return true
		case cmdMod && k.Key == ui.KeyW && canCloseFiles(o):
			snap := snapMemo.Peek()
			if snap.data.Document == nil || snap.data.Document.Path == "" {
				return false
			}
			defer state.Refresh()
			// A keyboard close has no pointer press to commit rich input
			// before the host decides whether to keep the document.
			if state.hasMDSynced && state.Markdown.Mode() == markdowneditor.ModeRich && state.Markdown.Composing() {
				gen, key := state.rootGeneration, state.mdSyncedKey
				input := codechrome.SavedMarkdown(&state.Markdown).CommitRich()
				current := panelchrome.PeekPtr(data)
				if owner.Owner() != state || gen != state.rootGeneration ||
					current == nil || current.RootPath != snap.data.RootPath ||
					!current.Document.ready() || !key.matchesDocument(current.Document) || current.Document.Revision != key.revision {
					return true
				}
				if input.Valid() && !c.Root().FocusWithin() && !c.FocusInOverlay() {
					input.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}
			closeFile(state, o, snap.data.Document.Path)
			return true
		case k.Mods == 0 && k.Key == ui.KeyEscape:
			snap := snapMemo.Peek()
			if !snap.narrowTreeSwap || state.optionsMenuOpen || state.overflowMenuOpen {
				return false
			}
			closeNarrowFilesTree(state, true)
			state.Refresh()
			return true
		default:
			return false
		}
	})

	currentRoot := func(rootPath string) bool {
		current := panelchrome.PeekPtr(data)
		return owner.Owner() == state && state.save.gate == gate && current != nil && current.RootPath == rootPath
	}
	return root.Children(func() {
		renderFilesRow1Header(state, prefs, snapMemo, panelLabel, toolsMemo, gate, o, currentRoot, tabButtons, tabHandoff)
		ui.Show(func() bool { return snapMemo.Get().showRow2 }, func() {
			renderFilesRow2Header(state, prefs, snapMemo, toolsMemo, gate, o)
		})
		stage := ui.Box().Key("body-stage").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip))
		dir := mount.WatchDirection(c, stage)
		stage.Children(func() {
			bodyKey := ui.NewSignal(0).OwnedWrite()
			readers.WatchInt(func() int {
				mode := snapMemo.Get().bodyMode
				dirBit := 0
				if dir.Get() == ui.RightToLeft {
					dirBit = 1
				}
				return (mode << 1) | dirBit
			}, func(packed, _ int) {
				// A tree swap can replace the source editor without changing documents.
				if state.inputPending() {
					state.leaveEditor(state.save.queue, state.codeHandle, &state.Markdown)
					state.Refresh()
				}
				bodyKey.Set(packed)
			})
			mount.KeyedInt(bodyKey.Get, func(packed int) {
				bodyMode := packed >> 1
				parentDir := ui.LeftToRight
				if packed&1 != 0 {
					parentDir = ui.RightToLeft
				}
				if bodyMode == 0 {
					inlineTree := ui.Column().Key("tree-inline").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
					bindTreeInView(inlineTree)
					// Enter can replace the entire tree. Keep keyboard shortcuts local
					// unless the host has already chosen a new focus target.
					mount.ObserveInput(inlineTree, func(ev ui.InputEvent) {
						if ev.Kind != ui.InputKeyDown || ev.Key != ui.KeyEnter || ev.Mods != 0 {
							return
						}
						gen := state.rootGeneration
						c.Post(func() {
							if !inlineTree.Valid() && root.Valid() && gen == state.rootGeneration && !c.Root().FocusWithin() && !c.FocusInOverlay() {
								state.treeToggleHandle.Focus(ui.FocusOptions{PreventScroll: true})
							}
						})
					})
					inlineTree.Children(func() {
						renderFilesTreePane(state, prefs, snapMemo, o, currentRoot)
					})
					return
				}

				treeOnLeft := bodyMode == 2
				rowDir := ui.LeftToRight
				if treeOnLeft {
					rowDir = ui.RightToLeft
				}
				preview, commitWidth := state.updates.PaneWidth(&prefs.TreeWidth)
				shownWidth := func() float32 {
					snap := snapMemo.Get()
					shownTreeW, minTreeW, maxTreeW := resolveDockedTreeWidth(prefs, snap.panelWidth)
					v := preview.Get()
					if !threadcore.IsFinitePositive(v) {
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
							renderFilesTreePane(state, prefs, snapMemo, o, currentRoot)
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
							Label:        panelchrome.TextIn(c, "threadPanelFilesSplitterLabel", nil),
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
								notifyPrefsChange(o.OnPrefsChange, prefs)
							},
						}
					},
				})
			})
		})
	})
}

func computeFilesViewerKey(state *State, prefs *Prefs, rootPath string, doc *Document, kind Kind) string {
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
	if kind == KindBinary {
		return "binary:" + rootPath + "\x00" + doc.Path + "\x00" + doc.Revision + "\x00" + doc.SizeLabel
	}
	previewMode := state.reveal.preview(prefs)
	switch kind {
	case KindMarkdown:
		return fmt.Sprintf("md:%d", state.loadGen)
	case KindImage:
		if !doc.display(kind).ShowsCodeEditor(previewMode) {
			return fmt.Sprintf("img:%d:%s\x00%s\x00%s", state.previewGen, rootPath, doc.Path, doc.Revision)
		}
		return fmt.Sprintf("code:%d", state.loadGen)
	case KindHTML:
		if !doc.display(kind).ShowsCodeEditor(previewMode) {
			return fmt.Sprintf("html:%d:%s\x00%s\x00%s", state.previewGen, rootPath, doc.Path, doc.Revision)
		}
		return fmt.Sprintf("code:%d", state.loadGen)
	default:
		return fmt.Sprintf("code:%d", state.loadGen)
	}
}

func resolveFilesWidth(state *State, explicit float32) float32 {
	c := ui.Current()
	if threadcore.IsFinitePositive(explicit) {
		return explicit
	}
	boundsW := state.rootHandle.Bounds().W
	if threadcore.IsFinitePositive(boundsW) {
		return boundsW
	}
	if threadcore.IsFinitePositive(state.lastPanelW) {
		return state.lastPanelW
	}
	winW, _ := c.Size().Peek().Width, c.Size().Peek().Height
	return threadcore.ResolvePanelWidth(explicit, boundsW, state.lastPanelW, winW)
}

func toggleFilesTree(state *State, prefs *Prefs, onPrefsChange func(Prefs), wide, treeVisible bool) {
	if wide {
		state.treeFocusPending = treeVisible && (state.dockedTreeHandle.FocusWithin() || state.treeDividerHandle.FocusWithin())
		prefs.TreeClosed = treeVisible
		notifyPrefsChange(onPrefsChange, prefs)
		return
	}
	if !treeVisible {
		state.narrowTreeView = true
		state.narrowTreeJustOpened = !state.optionsMenuOpen
	} else {
		closeNarrowFilesTree(state, !state.optionsMenuOpen)
	}
}

func closeNarrowFilesTree(state *State, restoreFocus bool) {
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
	panelchrome.RenderPromoteTabIconButton("open-in-tab", openLabel, openLabel, true, func() {
		onOpen(docPath)
	})
}

func renderFilesTreeToggleButton(state *State, prefs *Prefs, snapReader ui.Reader[*filesViewSnap], onPrefsChange func(Prefs)) {
	c := ui.Current()
	treeLabel := i18n.Live(c, "threadPanelFilesToggleTree")
	// The hint follows the pointer on the enclosing slot. Giving keyboard
	// focus back to the trigger must not open a tooltip over the tree.
	ui.Row().Style(s.NoShrink(true)).Tooltip(treeLabel).Children(func() {
		toggleBtn := panelchrome.BindClick(button.IconButton(treeLabel, icons.FolderTree(), button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			Selected: func() bool { return snapReader.Get().treeVisible },
		}).Disabled(func() bool { return snapReader.Get().treeToggleDisabled() }).Key("tree-toggle").Ref(&state.treeToggleHandle).Expanded(func() bool { return snapReader.Get().treeVisible }).Tooltip(""), func() {
			snap := snapReader.Peek()
			if !snap.treeToggleDisabled() {
				toggleFilesTree(state, prefs, onPrefsChange, snap.wide, snap.treeVisible)
				state.Refresh()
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
				panelchrome.FocusWhenMounted(toggleBtn)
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

func prepareFiles(c *ui.Context, state *State, data Data, prefs *Prefs, o Options, readOnlyOpt, unavailable, rebind bool) {
	state.save.begin()
	defer state.save.end()
	// A relative path and revision only identify a document within its root.
	rootChanged := (len(state.save.paths) != 0 || len(state.save.draftIDs) != 0 || len(state.save.recent) != 0 || len(state.save.releases) != 0 || state.lastDocKind != KindAuto || state.hasSyncedTree || state.previewKey.active) && state.documentRoot != data.RootPath
	if rootChanged {
		state.retireRoot()
		syncFilesDocument(state, data.RootPath, nil, KindAuto, false)
		state.reveal.reset(&state.Markdown)
		state.SelectedPath = ""
		state.PreviewPath = ""
	}
	state.documentRoot = data.RootPath
	autoSave := !unavailable && !readOnlyOpt && prefs.AutoSave && o.OnSave != nil
	if q := state.save.queue; q != nil {
		d := data.Document
		switch {
		case d == nil || d.Path != q.key.path:
			q.keepHistory = slices.Contains(data.OpenFiles, q.key.path)
			state.leave(autoSave && state.outgoingWritable, o.OnSave)
		case !d.ready() || q.key.kind != resolveDocumentKind(d):
			state.leaveEditor(q, state.codeHandle, &state.Markdown)
		}
	}
	state.outgoingWritable = data.Document.ready() && !data.Document.ReadOnly && !readOnlyOpt && !data.Document.Binary
	published := data.Document
	data.Document = state.reconcileSave(published)
	state.save.syncHistory(resolveOpenFiles(data))
	q := state.save.queue

	doc := data.Document
	kind := resolveDocumentKind(doc)
	if doc.ready() && state.lastDocPath == doc.Path && (state.hasCodeSynced && state.codeSyncedKey != q.key ||
		state.hasMDSynced && state.mdSyncedKey != q.key) {
		state.leaveEditor(q, state.codeHandle, &state.Markdown)
	}
	// Resetting a forced source view can reparse the previous rich document.
	// Detach it first so that the parked history remains at its saved version.
	if state.reveal.forcedMarkdown && (doc == nil || doc.Path != state.reveal.path) {
		readers.Untrack(func() { state.Markdown.SetMarkdown("") })
	}
	state.reveal.syncDocument(data.RootPath, doc, &state.Markdown)
	if state.reveal.pending(doc) {
		// A composition on the outgoing document ends in syncFilesDocument.
		sameEditor := state.lastDocPath == doc.Path && state.lastDocKind == kind
		if doc.display(kind).SupportsDualPreviewSource() && (!sameEditor || !state.composing()) {
			var existing *editor.Buffer
			if state.hasCodeSynced && state.codeSyncedKey == (docSyncKey{path: doc.Path, revision: doc.Revision, kind: kind}) {
				existing = state.Code.Buffer
			} else if q != nil {
				existing = q.buffer
			}
			state.reveal.prepareSource(doc, existing, prefs)
		}
	}
	if doc == nil || state.lastDocPath != doc.Path || state.syncedRootPath != data.RootPath {
		state.pathMenuOpen = false
	}
	showCode := doc.display(kind).ShowsCodeEditor(state.reveal.preview(prefs))
	if !showCode && state.hasCodeSynced {
		state.leaveEditor(q, state.codeHandle, &state.Markdown)
	}
	syncFilesDocument(state, data.RootPath, doc, kind, showCode)
	if published.ready() && !q.liveWrite() {
		state.save.observeDraft(published)
	}
	readOnly := readOnlyOpt || (data.Document != nil && data.Document.ReadOnly)
	state.applyEditorPrefs(prefs)
	if !showCode && kind != KindMarkdown {
		state.reveal.clearHighlight()
	} else if !state.composing() && state.reveal.apply(doc, kind, &state.Code, &state.Markdown, prefs, o.ColorMode) {
		state.narrowTreeView, state.narrowTreeJustOpened = false, false
	}

	dirtyNow := !readOnly && doc.ready() && !doc.Binary && q.editorDirty()
	if dirtyNow && !state.inputPending() && state.PreviewTab && data.Document != nil && state.PreviewPath == data.Document.Path {
		state.PreviewPath = ""
	}

	if q == nil || !doc.ready() {
		state.save.pauseAutoSave()
		return
	}
	if !prefs.AutoSave {
		q.failed = false
	}
	enabled := autoSave && !readOnly
	// A workspace replacement is not a request to save its restored draft.
	request := enabled && !rootChanged && !rebind && !q.autoEnabled && dirtyNow && !state.save.activeTarget() && !state.draftSubmitted()
	q.autoEnabled = enabled
	if state.save.updateAutoSave(c, q.key, enabled && dirtyNow, request, state.inputPending()) {
		state.save.submit(q.key, automaticSave, o.OnSave)
	}
}

func (s *State) reconcileSave(doc *Document) *Document {
	// Undoing the local edits also withdraws the draft in the last
	// published snapshot, even before the host updates that snapshot.
	if q := s.save.queue; q.conflicted() && q.flight == nil && doc.ready() && doc.Revision == q.conflict.Revision && !q.unsettled() {
		next := *doc
		next.Draft = nil
		doc = &next
	}
	synced := &s.codeSyncedKey
	if s.hasMDSynced {
		synced = &s.mdSyncedKey
	}
	doc, load := s.save.reconcile(doc, synced, false, s.saveEditor())
	doc = s.save.releaseDrafts(doc)
	if load {
		s.loadGen++
		doc = s.save.restoreDraft(doc)
	}
	return doc
}

// Track the commands exposed by the header independently of the editing
// surface. Typing with unchanged command availability leaves both in place.
type editorTools struct {
	dirty, undo, redo, format bool
	mode                      markdowneditor.Mode
	frontmatter               string
}

func (s *State) fileTools(doc *Document, kind Kind, editable bool) editorTools {
	if doc == nil || doc.Loading || doc.Error != "" || doc.TooLarge || kind == KindBinary {
		return editorTools{}
	}
	if kind == KindMarkdown {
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
	if q := s.save.queue; q != nil && q.buffer != nil {
		return editorTools{dirty: q.dirty()}
	}
	return editorTools{}
}
