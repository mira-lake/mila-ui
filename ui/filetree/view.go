package filetree

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures one retained FileTree. Read and OnOpen retain the original
// API. OnActivate distinguishes preview (false) from Enter/double-click (true).
// Without OnAction, structural commands are unavailable, including drag/move.
// Disable the tree using native Element.Disabled on the returned element, and
// control runtime view state (Active, AutoReveal, Locate, Sort, Compact,
// HideIgnored, HideDotFiles, Refreshing) through *State methods.
type Options struct {
	// Read dispatches a host directory read for an unloaded or retrying branch.
	Read func(FileTreeRead)
	// OnOpen reports a legacy file-open activation with the item's literal FileRef.
	OnOpen func(FileRef)
	// OnOpenInTab optionally adds an "Open in tab" entry at the top of file
	// context menus (omitted for directories) and reports the chosen item.
	OnOpenInTab func(Item)
	// OnActivate reports item activation; the boolean distinguishes commit (true) from preview (false).
	OnActivate func(Item, bool)
	// OnAction reports a host filesystem mutation intent (create, rename, delete, or move).
	OnAction func(FileTreeActionRequest)
	// OnSelection reports the current ordered list of selected items when selection changes.
	OnSelection func([]Item)
	// CanMove optionally validates whether items may be moved into the destination directory.
	CanMove func([]Item, Item) bool
	// OnRefresh reports user intent to reload the tree from the host source.
	OnRefresh func(FileRef)

	// Label sets the accessible name and default header title for the file tree.
	Label prop.Text
	// RootPath optionally supplies the literal workspace root path used by the
	// Copy submenu when formatting absolute and relative paths. Empty falls
	// back to each item's literal path.
	RootPath prop.Text
	// ReadOnly prevents structural mutations while preserving browsing, selection, and copy actions.
	ReadOnly prop.Bool
	// AllowExternalDrag permits dragging rows out of the tree to external drop
	// targets even when ReadOnly is true or OnAction is nil. Intra-tree moves
	// still require OnAction != nil and !ReadOnly.
	AllowExternalDrag prop.Bool

	// Height sets the fixed or maximum tree viewport height in DIPs (defaults to 340).
	Height float32
	// FitContent lets the native tree size up to Height (default 340).
	// Taller content keeps its native scrolling and viewport rendering.
	FitContent bool
	// Frameless omits the outer border and corner radius while preserving Clip
	// for seamless embedding inside host panels and drawers.
	Frameless bool
	// FillHeight replaces fixed Height sizing with a flexible fill layout when
	// true and FitContent is false, so the virtualized native tree fills its
	// parent container edge-to-edge.
	FillHeight bool
	// HideHeader omits the built-in toolbar when a host supplies the heading.
	// Row context menus, keyboard commands and Search remain available.
	HideHeader bool
	// Multiple enables multi-row selection with range and toggle modifiers.
	Multiple bool
	// Search mounts the built-in filter input for narrowing displayed tree rows.
	Search bool
	// Density selects compact (24-DIP) or comfortable (32-DIP) row height.
	Density FileTreeDensity
	// FolderClick controls how plain primary clicks on directory rows behave.
	// The zero value (FileTreeFolderClickToggle) toggles directory expansion on
	// row click; FileTreeFolderClickSelectOnly restricts disclosure to the arrow
	// and keyboard arrows.
	FolderClick FileTreeFolderClick
	// HideGuides omits vertical indentation guide hairlines on nested rows.
	HideGuides bool
	// IconTint scales the semantic color concentration of file and folder icons
	// from 0% neutral monochrome to 100% vivid semantic tint. The zero value
	// inherits the appearance tint (40% by default). Ignored nodes stay neutral.
	IconTint theme.Tint
	// Trailing builds caller-owned metadata or independent controls for the
	// original item during row construction. TrailingWidth reserves its slot on
	// every row; zero uses 76 DIP. Built-in status accessories remain before this
	// slot. Routine state, selection, expansion, and sibling row updates do not
	// rebuild mounted trailing controls.
	Trailing func(Item)
	// TrailingWidth reserves horizontal width in DIPs for the Trailing slot (zero uses 76 DIP).
	TrailingWidth float32
	// HoverTrailing optionally builds row-level quick actions revealed on row
	// hover, when the tree cursor has keyboard focus, or while focus is in
	// the row or its actions. Return true when content was rendered so modified and
	// status accessories fade in place while keeping link, loading, retry, and
	// read-only indicators visible; return false (for example on directories) to
	// leave all accessories intact. Excluded for docked rename rows, disabled
	// trees, inline rename on the row, and active drag gestures.
	HoverTrailing func(item Item) bool
}

type mountedRow struct {
	inView    ui.Reader[bool]
	label     ui.Element
	menu      *ui.Signal[bool]
	protected ui.Element
	el        ui.Element
	row       ui.TreeRow
}

type hoverPlacement struct {
	visible  bool
	top      float32
	height   float32
	insetEnd float32
}

type treeRuntime struct {
	c         *ui.Context
	o         Options
	st        *State
	rowHeight float32
	reduced   ui.Reader[bool]

	winActive    ui.Reader[bool]
	winHidden    ui.Reader[bool]
	tokensReader ui.Reader[*theme.Tokens]
	effDisabled  ui.Reader[bool]
	disProbe     ui.Element
	rtlReader    ui.Reader[bool]
	rootInView   ui.Reader[bool]

	root        ui.Element
	outlineHost ui.Element
	tr          *ui.TreeElement[string, string]

	alive             bool
	inViewSeen        *ui.Signal[bool]
	availableMemo     *ui.Memo[bool]
	cancelFirstLayout func()

	hoverKey         string
	hoverCancel      func()
	revealSweep      paintutil.RevealSweep
	revealSweepKey   string
	revealSweepSeq   uint64
	revealSweepArmed bool
	pendingLocateSeq uint64
	pendingScrollKey string
	scrolledDraft    uint64
	resumeTopKey     string
	visibleFirst     int
	visibleLast      int
	visibleTopKey    string
	scrollRequested  bool
	receivedViewport bool
	hasHandoff       bool
	handoffIndex     int
	handoffAlign     s.Alignment

	boundModel     *fileTreeModel
	modelIDSig     *ui.Signal[uint64]
	viewTick       *ui.Signal[uint64]
	projectionTick *ui.Signal[uint64]
	gestureSeq     uint64
	sweepTick      *ui.Signal[uint64]
	scrollTick     *ui.Signal[uint64]

	openSet     *ui.Set[string]
	cursorSig   *ui.Signal[string]
	chosenSet   *ui.Set[string]
	syncingTree bool

	actionsOpenSig    *ui.Signal[bool]
	actionsTargetSig  *ui.Signal[string]
	actionsMenuSnap   menuOpenSnapshot
	actionsMenuGen    uint64
	actionsMenuPreset bool

	firstLayoutDone bool

	mountedRows      map[string]*mountedRow
	labelSlotVer     *ui.Signal[uint64]
	renameHostHeight *ui.Signal[float32]

	reverseRow            *ui.Signal[string]
	hoveredRowSig         *ui.Signal[string]
	hoverOverlayHoverSig  *ui.Signal[string]
	hoverOverlayFocusSig  *ui.Signal[string]
	hoveredRowInst        uint64
	hoverOverlayInst      uint64
	hoverOverlayFocusInst uint64
	nextHoverInst         uint64
	hoverActionSet        map[string]ui.Element
	hoverActionVer        *ui.Signal[uint64]
	hoverOverlays         map[string]*hoverPlacementCell

	pointerDownSeq       uint64
	pressPoint           ui.Point
	collapsedRow         string
	lastDownButton       int
	stolenArrowUp        bool
	stolenArrowGen       uint64
	multiHeldArmed       bool
	multiHeldKey         string
	multiHeldModel       *fileTreeModel
	rejectNextTreeChange bool

	dragActiveSig    *ui.Signal[bool]
	pathDropPoint    *ui.Signal[*ui.Point]
	dragOverKeySig   *ui.Signal[string]
	dragOverValidSig *ui.Signal[bool]
	dragOverPayload  *filedrag.Payload
	dragOverRev      uint64

	activeSearchInput, activeEditorInput *ui.TextInputElement
	activeEditorRow                      ui.Element
	activeEditorPreedit                  *overlay.PreeditTracker
	editorFocusWithin                    *ui.Signal[bool]
	lastSyncedEdit                       Item
	editable                             bool
}

func (rt *treeRuntime) text(key string) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(rt.c), "fileTree"+key, nil)
}

func (rt *treeRuntime) resolvedLabel() string {
	if l := prop.ReadText(rt.o.Label); l != "" {
		return l
	}
	return rt.text("Label")
}

func (rt *treeRuntime) tokens() *theme.Tokens {
	return rt.tokensReader.Get()
}

func (rt *treeRuntime) isDisabledSync() bool {
	if rt.root.Valid() && rt.disProbe.Valid() {
		return paintutil.DisabledNow(rt.root, rt.disProbe)
	}
	return rt.effDisabled.Peek()
}

func (rt *treeRuntime) offscreenOrHidden() bool {
	if rt.winHidden.Get() {
		return true
	}
	return rt.inViewSeen.Get() && !rt.rootInView.Get()
}

func (rt *treeRuntime) visualDisabled() bool {
	return rt.effDisabled.Get() || rt.offscreenOrHidden()
}

func (rt *treeRuntime) isAvailableNow() bool {
	if !rt.alive || !rt.root.Valid() {
		return false
	}
	if rt.winHidden.Peek() {
		return false
	}
	if rt.isDisabledSync() {
		rt.suspendSyncDisabled()
		return false
	}
	if b := rt.root.Bounds(); b.W > 0 && b.H > 0 {
		if rb := rt.c.Root().Bounds(); rb.W > 0 && rb.H > 0 && b.Intersect(rb).Empty() {
			return false
		}
	}
	return rt.rootInView.Peek()
}

func (rt *treeRuntime) suspendSyncDisabled() {
	rt.closeAllMenus()
	rt.clearDropHover()
	rt.multiHeldKey = ""
	rt.multiHeldModel = nil
	rt.dragActiveSig.Set(false)
	if m := rt.boundModel; m != nil {
		if m.suspend(rt, false) && rt.st != nil {
			rt.st.bumpRev()
		}
	}
	rt.blurOwnedInputs()
}

// Event handlers can run before the view has synchronized ReadOnly.
func (rt *treeRuntime) canWrite() bool {
	return rt.o.OnAction != nil && !readers.PeekBool(rt.o.ReadOnly)
}

func (rt *treeRuntime) canActFor(st *State, m *fileTreeModel) bool {
	if !rt.isAvailableNow() || st == nil || m == nil {
		return false
	}
	return rt.st == st && rt.boundModel == m && st.view == m && st.Ref == m.ref
}

func (rt *treeRuntime) clearActionsMenuSnapshot() {
	rt.actionsMenuSnap = menuOpenSnapshot{}
	rt.actionsMenuPreset = false
}

func (rt *treeRuntime) openActionsMenuFor(key string) {
	m := rt.boundModel
	if key == "" || m == nil || !rt.isAvailableNow() {
		return
	}
	rt.actionsMenuGen++
	rt.actionsMenuSnap = m.captureMenuSnapshot(key)
	rt.actionsMenuPreset = !rt.actionsOpenSig.Peek()
	rt.actionsTargetSig.Set(key)
	rt.actionsOpenSig.Set(true)
}

func (rt *treeRuntime) closeAllMenus() {
	if rt.actionsOpenSig.Peek() {
		rt.actionsOpenSig.Set(false)
	}
	for _, row := range rt.mountedRows {
		if row.menu.Peek() {
			row.menu.Set(false)
		}
	}
}

func (rt *treeRuntime) blurOwnedInputs() {
	if rt.activeSearchInput != nil && rt.activeSearchInput.Valid() {
		rt.activeSearchInput.SetTextSelection(0, 0)
	}
	if rt.activeEditorInput != nil && rt.activeEditorInput.Valid() {
		rt.activeEditorInput.SetTextSelection(0, 0)
	}
}

func (rt *treeRuntime) clearRevealSweep() {
	rt.revealSweepKey = ""
	rt.revealSweepSeq = 0
	rt.revealSweepArmed = false
	rt.revealSweep.Clear()
}

func (rt *treeRuntime) receiveLocateHandoff(m *fileTreeModel, key string, seq uint64) {
	if !rt.alive || key == "" || m == nil {
		return
	}
	if rt.tr != nil && rt.tr.Valid() {
		if _, i := m.findVisible(key, ""); i >= 0 {
			rt.tr.ScrollTo(i, 0)
			rt.scrollRequested = true
		}
	}
	if !rt.reduced.Peek() && !rt.winHidden.Peek() && rt.winActive.Peek() && !rt.isDisabledSync() {
		rt.revealSweepKey = key
		rt.revealSweepSeq = seq
		rt.revealSweepArmed = true
		rt.revealSweep.Clear()
		rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
	}
}

// FileTree composes a virtualized native Tree and original-object actions.
// Retain State and use Replace/Apply/Invalidate/SetQuery/SetSelected and view
// state setters when host snapshots or runtime flags change. Passing nil state
// falls back to an isolated empty state. Disable the tree by calling
// Element.Disabled on the returned element.
func FileTree(st *State, o Options) ui.Element {
	c := ui.Current()
	if st == nil {
		st = new(State)
	}
	rt := &treeRuntime{
		c:                    c,
		o:                    o,
		st:                   st,
		rowHeight:            fileTreeRowHeight(o.Density),
		reduced:              motion.Reduced(),
		winActive:            c.WindowActive(),
		winHidden:            c.WindowHidden(),
		alive:                true,
		inViewSeen:           ui.NewSignal(false).OwnedWrite(),
		modelIDSig:           ui.NewSignal[uint64](0).OwnedWrite(),
		viewTick:             ui.NewSignal[uint64](0).OwnedWrite(),
		projectionTick:       ui.NewSignal[uint64](0).OwnedWrite(),
		sweepTick:            ui.NewSignal[uint64](0).OwnedWrite(),
		scrollTick:           ui.NewSignal[uint64](0).OwnedWrite(),
		cursorSig:            ui.NewSignal("").OwnedWrite(),
		actionsOpenSig:       ui.NewSignal(false).OwnedWrite(),
		actionsTargetSig:     ui.NewSignal("").OwnedWrite(),
		mountedRows:          make(map[string]*mountedRow),
		labelSlotVer:         ui.NewSignal[uint64](0).OwnedWrite(),
		renameHostHeight:     ui.NewSignal[float32](0).OwnedWrite(),
		hoveredRowSig:        ui.NewSignal("").OwnedWrite(),
		hoverOverlayHoverSig: ui.NewSignal("").OwnedWrite(),
		hoverOverlayFocusSig: ui.NewSignal("").OwnedWrite(),
		hoverActionSet:       make(map[string]ui.Element),
		hoverActionVer:       ui.NewSignal[uint64](0).OwnedWrite(),
		dragActiveSig:        ui.NewSignal(false).OwnedWrite(),
		pathDropPoint:        ui.NewSignal[*ui.Point](nil).OwnedWrite(),
		dragOverKeySig:       ui.NewSignal("").OwnedWrite(),
		dragOverValidSig:     ui.NewSignal(false).OwnedWrite(),
		editorFocusWithin:    ui.NewSignal(false).OwnedWrite(),
	}

	root := ui.Column()
	rt.root = root
	rt.tokensReader = paintutil.ObserveTheme(root)
	rt.effDisabled = paintutil.EffectiveDisabled(root)
	rt.disProbe = paintutil.DisabledProbe(root)
	rt.rtlReader = mount.WatchRTL(c, root)
	rt.rootInView = root.InView(ui.InViewOptions{})

	height := positiveSize(o.Height, 340)
	rootAttrs := make([]s.Attr, 0, 10)
	rootAttrs = append(rootAttrs, s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip), s.Gap(0))
	if !o.Frameless {
		rootAttrs = append(rootAttrs, s.BorderWidth(1), paintutil.BorderBase(rt.tokensReader), paintutil.CardRadius(rt.tokensReader))
	}
	switch {
	case o.FitContent:
		rootAttrs = append(rootAttrs, s.MaxHeight(height))
	case o.FillHeight:
		rootAttrs = append(rootAttrs, s.Height(s.Fill), s.Grow(1))
	default:
		rootAttrs = append(rootAttrs, s.Height(height))
	}
	root.Style(rootAttrs...)

	rt.availableMemo = ui.NewMemo(func() bool {
		return !rt.winHidden.Get() && !rt.effDisabled.Get() && rt.rootInView.Get()
	})

	// Passively note when Frame 1 layout has completed without requesting extra
	// display frames, so later edits or locates while still unshown converge immediately.
	firstFrameDone := false
	ui.AfterFrame(func() {
		if firstFrameDone {
			return
		}
		firstFrameDone = true
		rt.firstLayoutDone = true
		if rt.revealSweepArmed && !rt.rootInView.Peek() {
			rt.c.Post(func() {
				if rt.alive && rt.revealSweepArmed && !rt.rootInView.Peek() {
					rt.clearRevealSweep()
				}
			})
		}
	})

	// Track when root has entered view so Frame 1 renders crisp enabled controls
	// while clipping/hiding later disables controls immediately.
	ui.Watch(rt.rootInView.Get, func(in, _ bool) {
		if !rt.alive {
			return
		}
		if in {
			rt.firstLayoutDone = true
			if rt.cancelFirstLayout != nil {
				cancel := rt.cancelFirstLayout
				rt.cancelFirstLayout = nil
				cancel()
			}
			if !rt.inViewSeen.Peek() {
				rt.inViewSeen.Set(true)
			}
		}
	})

	// Close menus and suspend transient state when availability drops.
	readers.WatchInt(func() int {
		enabled := !rt.winHidden.Get() && !rt.effDisabled.Get()
		avail := enabled && rt.rootInView.Get()
		bits := 0
		if enabled {
			bits |= 1
		}
		if avail {
			bits |= 2
		}
		return bits
	}, func(cur, prev int) {
		if !rt.alive {
			return
		}
		curEnabled := cur&1 != 0
		curAvail := cur&2 != 0
		prevAvail := prev&2 != 0
		m := rt.boundModel
		if !curAvail || !curEnabled {
			rt.closeAllMenus()
			rt.clearDropHover()
			rt.dragActiveSig.Set(false)
			if m != nil {
				enabled := curEnabled && !rt.isDisabledSync()
				keepRename := enabled && m.editAction == FileTreeRename && m.visibleDraft == m.editGen
				if m.suspend(rt, keepRename) {
					st.bumpRev()
				}
			}
			rt.blurOwnedInputs()
			return
		}
		if m != nil && !prevAvail {
			// Visibility has its own bindings. Publishing another model tick
			// here would repaint every row ahead of the reveal's first tick.
			rt.reconcileScrollAndSelection(st, m)
			rt.readCompactTerminals(st, m)
		}
	})

	// Clear drag/pointer press and reveal sweep when window deactivates.
	ui.Watch(rt.winActive.Get, func(active, _ bool) {
		if !rt.alive || active {
			return
		}
		if m := rt.boundModel; m != nil {
			m.releaseGesture(rt)
		}
		rt.gestureSeq++
		rt.multiHeldKey, rt.multiHeldModel = "", nil
		rt.clearDropHover()
		rt.dragActiveSig.Set(false)
		if rt.revealSweepKey != "" {
			rt.clearRevealSweep()
			rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
		}
	})

	// Capture actions target snapshot when the shared toolbar/keyboard menu opens.
	ui.Watch(rt.actionsOpenSig.Get, func(open, prev bool) {
		if !rt.alive {
			return
		}
		if open {
			if rt.actionsMenuPreset {
				rt.actionsMenuPreset = false
				return
			}
			m := rt.boundModel
			if m == nil {
				rt.clearActionsMenuSnapshot()
				return
			}
			target := m.current()
			rt.actionsMenuGen++
			rt.actionsMenuSnap = m.captureMenuSnapshot(target)
			rt.actionsTargetSig.Set(target)
		} else if prev {
			rt.actionsMenuPreset = false
			rt.actionsTargetSig.Set("")
			gen := rt.actionsMenuGen
			rt.c.Post(func() {
				if rt.actionsMenuGen == gen && !rt.actionsOpenSig.Peek() {
					rt.clearActionsMenuSnapshot()
				}
			})
		}
	})

	applySync := func(readOnly, reduced, winHidden, effDisabled, initial bool) {
		if !rt.alive {
			return
		}
		m := st.model()

		// Detect Ref-source model swaps.
		swapped := rt.boundModel != nil && rt.boundModel != m
		if swapped {
			rt.boundModel.detachView(rt)
			rt.collapsedRow = ""
			rt.multiHeldModel = nil
			rt.pendingScrollKey = ""
			rt.pendingLocateSeq = 0
			rt.scrolledDraft = 0
			rt.actionsMenuGen++
			rt.clearActionsMenuSnapshot()
			rt.clearRevealSweep()
			rt.closeAllMenus()
			rt.clearDropHover()
			rt.blurOwnedInputs()
			rt.dragActiveSig.Set(false)
			rt.pathDropPoint.Set(nil)
			rt.hoveredRowInst = 0
			rt.hoveredRowSig.Set("")
			rt.hoverOverlayInst = 0
			rt.hoverOverlayHoverSig.Set("")
			rt.hoverOverlayFocusInst = 0
			rt.hoverOverlayFocusSig.Set("")
			if len(rt.hoverActionSet) > 0 {
				clear(rt.hoverActionSet)
				rt.hoverActionVer.Set(rt.hoverActionVer.Peek() + 1)
			}
			rt.lastSyncedEdit = Item{}
		}
		if initial || swapped {
			rt.modelIDSig.Set(m.instanceID)
			m.attachView(rt)
		}
		prevEdit := rt.lastSyncedEdit
		rt.boundModel = m

		// A display-only sibling cannot revoke another editor's draft.
		rt.editable = !readOnly && rt.o.OnAction != nil
		if !initial && !rt.editable && m.discardOrphanDraft(rt) && len(m.views) > 1 {
			st.bumpRev()
		}

		locatedKey, didLocate, highlight := st.prepareView()
		if !didLocate && rt.pendingLocateSeq != 0 && rt.pendingLocateSeq == m.lastLocateSeq {
			didLocate = true
			locatedKey = m.locateKey
			highlight = m.locateHighlight
		}
		rt.pendingLocateSeq = 0
		if didLocate && locatedKey != "" {
			rt.pendingScrollKey = locatedKey
		}

		// Close actions menu if target vanished in the refreshed snapshot.
		if rt.actionsOpenSig.Peek() {
			if !rt.actionsMenuSnap.open || rt.actionsMenuSnap.modelID != m.instanceID || m.nodeForItem(rt.actionsMenuSnap.item) == nil {
				rt.actionsOpenSig.Set(false)
			}
		}

		// Suspend drafts started while this view is already unavailable (hidden,
		// clipped, disabled, or window-hidden) without dropping retained visible renames.
		effDis := effDisabled || rt.isDisabledSync()
		if !initial && m.Edit != (Item{}) {
			if winHidden || effDis {
				if m.suspend(rt, false) && len(m.views) > 1 {
					st.bumpRev()
				}
			} else if !rt.rootInView.Peek() && m.visibleDraft != m.editGen {
				if rt.firstLayoutDone {
					if m.suspend(rt, false) && len(m.views) > 1 {
						st.bumpRev()
					}
				} else if rt.cancelFirstLayout == nil {
					rt.cancelFirstLayout = mount.AfterFirstLayout(func() {
						rt.cancelFirstLayout = nil
						if rt.alive && !rt.isAvailableNow() {
							if bm := rt.boundModel; bm != nil && bm.suspend(rt, false) {
								st.bumpRev()
							}
						}
					})
				}
			}
		}

		// Manage reveal sweep lifecycle.
		if reduced || effDis || winHidden || !rt.winActive.Peek() || (rt.firstLayoutDone && !rt.rootInView.Peek()) {
			if rt.revealSweepKey != "" {
				rt.clearRevealSweep()
				rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
			}
		} else if didLocate {
			if highlight && locatedKey != "" {
				rt.revealSweepKey = locatedKey
				rt.revealSweepSeq = m.lastLocateSeq
				rt.revealSweepArmed = true
				rt.revealSweep.Clear()
				rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
			} else if rt.revealSweepKey != "" {
				rt.clearRevealSweep()
				rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
			}
		} else if rt.revealSweepKey != "" && m.Aliases[rt.revealSweepKey] != rt.revealSweepKey {
			rt.clearRevealSweep()
			rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
		}

		rt.reconcileScrollAndSelection(st, m)
		// Return keyboard focus to the tree when a focused draft finishes.
		if !initial && !swapped && prevEdit != (Item{}) && m.Edit == (Item{}) && rt.editorFocusWithin.Peek() {
			if rt.isAvailableNow() && rt.tr != nil && rt.tr.Valid() && rt.canRestoreFocus() {
				rt.tr.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
		rt.lastSyncedEdit = m.Edit

		// Sync reactive signals/sets for ui.TreeBase.
		rt.syncingTree = true
		if initial {
			rt.openSet = ui.NewSet(m.open.Slice()...)
			rt.chosenSet = ui.NewSet(m.chosen.Slice()...)
		} else {
			syncReactiveSet(rt.openSet, &m.open)
			syncReactiveSet(rt.chosenSet, &m.chosen)
		}
		rt.projectionTick.Set(m.projectionRev)
		rt.cursorSig.Set(m.cursor)
		rt.syncingTree = false

		// Recheck active drag-over hover (e.g. if CanMove/ReadOnly changed mid-drag).
		rt.recheckActiveDragHover()

		rt.viewTick.Set(rt.viewTick.Peek() + 1)
		rt.readCompactTerminals(st, m)
	}

	// Perform initial preparation synchronously before mounting children so
	// Frame 1 renders populated rows immediately with zero blank frame.
	initReadOnly := readers.PeekBool(o.ReadOnly)
	initAllowExt := readers.PeekBool(o.AllowExternalDrag)
	initReduced := rt.reduced.Peek()
	initWinHidden := rt.winHidden.Peek()
	initEffDisabled := rt.effDisabled.Peek()
	applySync(initReadOnly, initReduced, initWinHidden, initEffDisabled, true)

	// If a pre-mount draft exists, verify after Frame 1 layout+InView completes
	// whether the tree actually mounted visible and enabled. When visible, the
	// rootInView watch cancels the hook at the end of Frame 1 with zero extra
	// frames requested; when hidden/clipped/disabled, it suspends the draft.
	if m := rt.boundModel; m != nil && m.Edit != (Item{}) {
		if !rt.editable {
			// Other views sharing a pre-mount draft may register later in this build.
			rt.c.Post(func() {
				if rt.alive && rt.boundModel == m && !rt.editable && m.discardOrphanDraft(rt) {
					st.bumpRev()
				}
			})
		} else if rt.winHidden.Peek() || rt.isDisabledSync() {
			if m.suspend(rt, false) {
				st.bumpRev()
			}
		} else {
			rt.cancelFirstLayout = mount.AfterFirstLayout(func() {
				rt.cancelFirstLayout = nil
				if rt.alive && !rt.isAvailableNow() {
					if bm := rt.boundModel; bm != nil && bm.suspend(rt, false) {
						st.bumpRev()
					}
				}
			})
		}
	}

	// Sync user-driven tree expansion changes (Left/Right, Option/Shift+Left/Right, AT)
	// back into fileTreeModel and host *FileNode.Expanded / Read callbacks.
	// WatchFunc with nil equality fires on every set mutation (including equal-length
	// key replacements inside a reactive batch), then compares the exact key set.
	openWatchReady := false
	readers.WatchFunc(func() int {
		return rt.openSet.Len()
	}, func(_, _ int) {
		if !openWatchReady {
			openWatchReady = true
			return
		}
		if !rt.alive || rt.syncingTree {
			return
		}
		m := rt.boundModel
		if !rt.canActFor(st, m) {
			if m != nil {
				rt.syncingTree = true
				syncReactiveSet(rt.openSet, &m.open)
				rt.syncingTree = false
			}
			return
		}
		if m.open.EqualSet(rt.openSet) {
			return
		}
		if m.query == "" {
			// A recursive close removes descendants that are no longer visible.
			for key := range m.open.items {
				if !rt.openSet.PeekHas(key) {
					rt.applyDirectoryOpen(st, m, key, false)
				}
			}
		}
		m.open.CopyFromReactive(rt.openSet)
		if m.query == "" && m.ExpansionChanged(&m.open) {
			m.RememberOpen(&m.open)
			rt.syncExpansion(st, m)
		}
		st.bumpRev()
	}, nil)

	// Isolate async-capable option getters into independent watchers writing
	// local signals so a pending AllowExternalDrag or ReadOnly reader never
	// stalls updates from the other getter or State mutations, while seeding
	// against the initial mount snapshot avoids duplicating sync mounts.
	readOnlySig := ui.NewSignal(initReadOnly).OwnedWrite()
	if o.ReadOnly != nil {
		readers.WatchBool(func() bool {
			_ = rt.modelIDSig.Get()
			st.trackRev()
			return o.ReadOnly()
		}, func(cur, _ bool) {
			if rt.alive {
				readOnlySig.Set(cur)
			}
		})
	}
	allowExtSig := ui.NewSignal(initAllowExt).OwnedWrite()
	if o.AllowExternalDrag != nil {
		readers.WatchBool(func() bool {
			_ = rt.modelIDSig.Get()
			st.trackRev()
			return o.AllowExternalDrag()
		}, func(cur, _ bool) {
			if rt.alive {
				allowExtSig.Set(cur)
			}
		})
	}
	prevSync := packTreeSync(st.ensureRev().Peek(), initReadOnly, initAllowExt, initReduced, initWinHidden, initEffDisabled)
	var nextSync uint64
	readers.Watch(func() bool {
		nextSync = packTreeSync(
			st.ensureRev().Get(),
			readOnlySig.Get(),
			allowExtSig.Get(),
			rt.reduced.Get(),
			rt.winHidden.Get(),
			rt.effDisabled.Get(),
		)
		return nextSync == prevSync
	}, func() {
		cur := nextSync
		if cur == prevSync {
			return
		}
		applySync(cur&(1<<0) != 0, cur&(1<<2) != 0, cur&(1<<3) != 0, cur&(1<<4) != 0, false)
		prevSync = cur
	})

	// Root Escape cancels an active name draft when available (and not composing IME).
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEscape {
			return false
		}
		if !rt.isAvailableNow() {
			return false
		}
		m := rt.boundModel
		if !rt.editable || !rt.canActFor(st, m) || m.Edit == (Item{}) || m.pending != nil {
			return false
		}
		if rt.activeEditorPreedit != nil && rt.activeEditorPreedit.Marked() {
			return true
		}
		if rt.activeSearchInput != nil && rt.activeSearchInput.Valid() &&
			ui.Untrack(rt.activeSearchInput.Focused) && ui.Untrack(rt.activeSearchInput.Composing) {
			return true
		}
		hadFocus := rt.editorFocusWithin.Peek()
		st.CancelEdit()
		if hadFocus && rt.tr != nil && rt.tr.Valid() && rt.isAvailableNow() {
			rt.tr.Focus(ui.FocusOptions{PreventScroll: true})
		}
		return true
	})

	root.Children(func() {
		if !o.HideHeader {
			rt.mountHeader()
		}

		if o.Search {
			rt.mountSearchBar()
		}

		// Create-mode (NewFile / NewDirectory) name editor above the tree.
		createEditor := ui.NewMemo(func() uint64 {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			if !rt.editable || m == nil || m.Edit == (Item{}) || m.editAction == FileTreeRename || rt.visualDisabled() {
				return 0
			}
			return (m.instanceID << 32) | (m.editGen & 0xFFFFFFFF)
		})
		draftIssue := ui.NewMemo(func() string {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			if m != nil && (m.invalidName || m.errorAtDraft) && createEditor.Get() != 0 {
				return rt.issueText(m)
			}
			return ""
		})
		mount.KeyedUint64(createEditor.Get, func(dk uint64) {
			if dk == 0 {
				return
			}
			m := rt.boundModel
			if m == nil || m.Edit == (Item{}) || m.editAction == FileTreeRename {
				return
			}
			target, action, editGen := m.Edit, m.editAction, m.editGen
			ui.Column().Style(s.Width(s.Fill), s.Padding(4, 10, 8), s.Gap(4), s.NoShrink(true)).Children(func() {
				ui.Text(target.Ref.Path).Style(
					paintutil.MutedCaption(rt.tokensReader),
					s.SingleLine(true), s.Ellipsis("…"),
				)
				ui.Show(func() bool {
					_ = rt.viewTick.Get()
					cur := rt.boundModel
					return cur == nil || cur.nodeForItem(target) == nil
				}, func() {
					ui.Text(func() string { return rt.text("Missing") }).Style(
						paintutil.DangerCaption(rt.tokensReader),
					)
				})
				rt.mountNameEditor(m, editGen, target, action)
				ui.Show(func() bool { return draftIssue.Get() != "" }, func() {
					ui.Text(draftIssue.Get).Style(paintutil.DangerCaption(rt.tokensReader), s.Width(s.Fill))
				})
			})
		})

		rt.mountOutlineHost()
		if m := rt.boundModel; m.scrollRevealKey != "" || rt.pendingScrollKey != "" || rt.resumeTopKey != "" {
			rt.reconcileScrollAndSelection(st, m)
		}

		// Empty state caption.
		ui.Show(func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m == nil || len(m.Roots) == 0
		}, func() {
			ui.Text(func() string { return rt.text("Empty") }).Style(
				paintutil.MutedCaption(rt.tokensReader),
				s.Padding(10, 12),
			)
		})

		// Pending / error status caption.
		status := func() string {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			if m == nil {
				return ""
			}
			if m.pending != nil {
				return rt.text("Pending")
			}
			if createEditor.Get() == 0 {
				return rt.issueText(m)
			}
			if m.errorAtDraft {
				return ""
			}
			return m.errorText
		}
		ui.Watch(status, rt.revealRenameOnStatus)
		ui.Show(func() bool { return status() != "" }, func() {
			ui.Text(status).Style(
				paintutil.CaptionSize(rt.tokensReader),
				s.TextColor(func() s.Color {
					_ = rt.viewTick.Get()
					tok := rt.tokens()
					if m := rt.boundModel; m != nil && m.pending != nil {
						return tok.Text.Muted
					}
					return tok.Status.Danger.Text
				}),
				s.Padding(6, 12), s.Width(s.Fill),
			)
		})
	})

	ui.OnCleanup(func() {
		rt.alive = false
		if rt.cancelFirstLayout != nil {
			cancel := rt.cancelFirstLayout
			rt.cancelFirstLayout = nil
			cancel()
		}
		rt.closeAllMenus()
		rt.actionsMenuGen++
		rt.clearActionsMenuSnapshot()
		rt.blurOwnedInputs()
		if rt.boundModel != nil {
			rt.boundModel.detachView(rt)
		}
	})

	return root
}

func positiveSize(value, fallback float32) float32 {
	if !(value > 0) || math.IsInf(float64(value), 1) {
		return fallback
	}
	return value
}
