package filetree

import (
	"math"
	"slices"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures one retained FileTree. Read and OnOpen retain the original
// API. OnActivate distinguishes preview (false) from Enter/double-click (true).
// Without OnAction, structural commands are unavailable, including drag/move.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Read   func(FileTreeRead)
	OnOpen func(FileRef)
	// OnOpenInTab optionally adds an "Open in tab" entry at the top of file
	// context menus (omitted for directories) and reports the chosen item.
	OnOpenInTab func(Item)
	OnActivate  func(Item, bool)
	OnAction    func(FileTreeActionRequest)
	OnSelection func([]Item)
	CanMove     func([]Item, Item) bool
	// StateFunc optionally overrides the bound *State reactively while mounted.
	StateFunc func() *State
	Label     string
	LabelFunc func() string
	// RootPath optionally supplies the literal workspace root path used by the
	// Copy submenu when formatting absolute and relative paths. Empty falls
	// back to each item's literal path.
	RootPath     string
	RootPathFunc func() string
	Height       float32
	HeightFunc   func() float32
	// FitContent lets the native tree size up to Height (default 340).
	// Taller content keeps its native scrolling and viewport rendering.
	FitContent     bool
	FitContentFunc func() bool
	// Frameless omits the outer border and corner radius while preserving Clip
	// for seamless embedding inside host panels and drawers.
	Frameless     bool
	FramelessFunc func() bool
	// FillHeight replaces fixed Height sizing with a flexible fill layout when
	// true and FitContent is false, so the virtualized native tree fills its
	// parent container edge-to-edge.
	FillHeight     bool
	FillHeightFunc func() bool
	// HideHeader omits the built-in toolbar when a host supplies the heading.
	// Row context menus, keyboard commands and Search remain available.
	HideHeader       bool
	HideHeaderFunc   func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Multiple         bool
	MultipleFunc     func() bool
	Compact          bool
	CompactFunc      func() bool
	Search           bool
	SearchFunc       func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	// AllowExternalDrag permits dragging rows out of the tree to external drop
	// targets even when ReadOnly is true or OnAction is nil. Intra-tree moves
	// still require OnAction != nil and !ReadOnly.
	AllowExternalDrag     bool
	AllowExternalDragFunc func() bool
	// Active is the document shown by the host, independently of selection.
	Active         Item
	ActiveFunc     func() Item
	AutoReveal     bool
	AutoRevealFunc func() bool
	// RevealSeq expands loaded collapsed ancestors and scrolls Active into view
	// once whenever RevealSeq advances, preserving Query and triggering zero
	// remote reads. Requests for filtered-out or absent items are skipped.
	RevealSeq     uint64
	RevealSeqFunc func() uint64
	// RevealHighlight optionally plays a one-shot soft reveal sweep across the
	// Active row when RevealSeq advances (zero value is false). Suppressed when
	// reduced motion, disabled state, or a hidden window applies.
	RevealHighlight     bool
	RevealHighlightFunc func() bool
	OnRefresh           func(FileRef)
	Refreshing          bool
	RefreshingFunc      func() bool
	Density             FileTreeDensity
	DensityFunc         func() FileTreeDensity
	Sort                FileTreeSort
	SortFunc            func() FileTreeSort
	// FolderClick controls how plain primary clicks on directory rows behave.
	// The zero value (FileTreeFolderClickToggle) toggles directory expansion on
	// row click; FileTreeFolderClickSelectOnly restricts disclosure to the arrow
	// and keyboard arrows.
	FolderClick     FileTreeFolderClick
	FolderClickFunc func() FileTreeFolderClick
	HideGuides      bool
	HideGuidesFunc  func() bool
	// IconTint scales the semantic color concentration of file and folder icons
	// from 0% neutral monochrome to 100% vivid semantic tint. The zero value
	// inherits the appearance tint (40% by default). Ignored nodes stay neutral.
	IconTint         theme.Tint
	IconTintFunc     func() theme.Tint
	HideIgnored      bool
	HideIgnoredFunc  func() bool
	HideDotFiles     bool
	HideDotFilesFunc func() bool
	// Trailing builds caller-owned metadata or independent controls for the
	// original item during row construction. TrailingWidth reserves its slot on
	// every row; zero uses 76 DIP. Built-in status accessories remain before this slot.
	// Routine state, selection, expansion, and sibling row updates do not rebuild
	// mounted trailing controls; replacing the TrailingFunc closure rebuilds
	// mounted trailing slots (for per-row fine-grained updates, supply a stable
	// Trailing closure whose widgets bind to per-row signals).
	Trailing          func(Item)
	TrailingFunc      func() func(Item)
	TrailingWidth     float32
	TrailingWidthFunc func() float32
	// HoverTrailing optionally builds row-level quick actions revealed on row
	// hover or while the current row has tree keyboard focus (or focus inside
	// the action overlay). Return true when content was rendered so modified and
	// status accessories fade in place while keeping link, loading, retry, and
	// read-only indicators visible; return false (for example on directories) to
	// leave all accessories intact. Excluded for docked rename rows, disabled
	// trees, inline rename on the row, and active drag gestures. The overlay
	// guards caller buttons against secondary/middle capture steal, StateFunc
	// swaps, and zero-frame Options.DisabledFunc flips; if an external ancestor
	// above FileTree toggles Disabled(true) with zero intervening frames between
	// PointerPress and PointerRelease, verify host authority inside the button
	// callback because MyGo suppresses descendant input observers beneath a
	// disabled ancestor.
	HoverTrailing     func(item Item) bool
	HoverTrailingFunc func() func(item Item) bool
}

type treeRuntime struct {
	c             *ui.Context
	o             Options
	staticState   *State
	fallbackState *State

	readState             func() *State
	readLabel             func() string
	readRootPath          func() string
	readHeight            func() float32
	readFitContent        func() bool
	readFrameless         func() bool
	readFillHeight        func() bool
	readHideHeader        func() bool
	hideHeaderDyn         bool
	readDisabled          func() bool
	readMultiple          func() bool
	multipleDyn           bool
	readCompact           func() bool
	readSearch            func() bool
	searchDyn             bool
	readReadOnly          func() bool
	readAllowExternalDrag func() bool
	readActive            func() Item
	readAutoReveal        func() bool
	readRevealSeq         func() uint64
	readRevealHighlight   func() bool
	readRefreshing        func() bool
	readDensity           func() FileTreeDensity
	densityDyn            bool
	readSort              func() FileTreeSort
	readFolderClick       func() FileTreeFolderClick
	readHideGuides        func() bool
	readIconTint          func() theme.Tint
	readHideIgnored       func() bool
	readHideDotFiles      func() bool
	readTrailing          func() trailingEntry
	readTrailingWidth     func() float32
	readHoverTrailing     func() hoverTrailingEntry
	reduced               ui.Reader[bool]

	baseTokens ui.Reader[*theme.Tokens]
	winActive  ui.Reader[bool]
	winHidden  ui.Reader[bool]
	probe      *hostProbe
	rtlReader  ui.Reader[bool]
	rootInView ui.Reader[bool]

	root        ui.Element
	body        ui.Element
	outlineHost ui.Element
	tr          *ui.TreeElement[Item, Item]

	alive         bool
	inViewSeen    *ui.Signal[bool]
	availableMemo *ui.Memo[bool]

	hover             Item
	hoverCancel       func()
	revealSweep       paintutil.RevealSweep
	revealSweepKey    Item
	revealSweepActive Item
	revealSweepArmed  bool
	resumeTop         Item
	scrollRequested   bool
	receivedViewport  bool

	boundState *State
	boundModel *fileTreeModel
	ownerGen   *ui.Signal[uint64]
	viewTick   *ui.Signal[uint64]
	sweepTick  *ui.Signal[uint64]
	scrollTick *ui.Signal[uint64]

	rootsSig    *ui.Signal[[]Item]
	openSet     *ui.Set[Item]
	cursorSig   *ui.Signal[Item]
	chosenSet   *ui.Set[Item]
	syncingTree bool

	actionsOpenSig   *ui.Signal[bool]
	actionsTargetSig *ui.Signal[Item]
	actionsOpenGen   uint64

	rowElements      map[Item]ui.Element
	rowLabelSlots    map[Item]ui.Element
	rowMenuSigs      map[Item]*ui.Signal[bool]
	labelSlotVer     *ui.Signal[uint64]
	renameHostHeight *ui.Signal[float32]
	firstFrameLoop   *ui.FrameLoop

	hoveredRowSig        *ui.Signal[Item]
	hoverOverlayHoverSig *ui.Signal[Item]
	hoverOverlayFocusSig *ui.Signal[Item]
	hoveredRowInst       uint64
	hoverOverlayInst     uint64
	nextHoverInst        atomic.Uint64
	hoverActionSet       map[Item]struct{}
	hoverActionVer       *ui.Signal[uint64]
	hoverSlotGuardVer    *ui.Signal[uint64]
	hoverSlotPressed     bool
	hoverSlotPressKey    Item
	hoverSlotPressState  *State
	hoverSlotPressGen    uint64

	pointerDownSeq       uint64
	multiHeldKey         Item
	multiHeldGen         uint64
	multiHeldState       *State
	multiHeldRef         FileRef
	rejectNextTreeChange bool

	dragActiveSig    *ui.Signal[bool]
	dragOverKeySig   *ui.Signal[Item]
	dragOverValidSig *ui.Signal[bool]
	dragOverPayload  *filedrag.Payload

	activeSearchInput   *ui.TextInputElement
	activeEditorInput   *ui.TextInputElement
	activeEditorPreedit *overlay.PreeditTracker
	activeEditorGen     uint64
	editorFocusWithin   *ui.Signal[bool]
	editorHadFocus      bool
	lastSyncedEdit      Item
}

func (rt *treeRuntime) text(key string) string {
	return i18n.TextFor(i18n.ResolveLocaleIn(rt.c), "fileTree"+key, nil)
}

func (rt *treeRuntime) resolvedLabel() string {
	if l := rt.readLabel(); l != "" {
		return l
	}
	return rt.text("Label")
}

func (rt *treeRuntime) tokens() *theme.Tokens {
	return rt.probe.Tokens(rt.baseTokens.Get())
}

func (rt *treeRuntime) activeState() *State {
	if st := rt.readState(); st != nil {
		return st
	}
	return rt.fallbackState
}

// liveState reads the current *State directly from StateFunc (when set) without
// waiting for a reactive batch's deferred Watch flush.
func (rt *treeRuntime) liveState() *State {
	var st *State
	if rt.o.StateFunc != nil {
		st = ui.Untrack(rt.o.StateFunc)
	} else {
		st = rt.staticState
	}
	if st != nil {
		return st
	}
	return rt.fallbackState
}

func (rt *treeRuntime) liveDisabled() bool {
	if rt.o.DisabledFunc != nil {
		return ui.Untrack(rt.o.DisabledFunc)
	}
	return rt.o.Disabled
}

func (rt *treeRuntime) liveReadOnly() bool {
	if rt.o.ReadOnlyFunc != nil {
		return ui.Untrack(rt.o.ReadOnlyFunc)
	}
	return rt.o.ReadOnly
}

func (rt *treeRuntime) liveSearch() bool {
	if rt.o.SearchFunc != nil {
		return ui.Untrack(rt.o.SearchFunc)
	}
	return rt.o.Search
}

func (rt *treeRuntime) liveRefreshing() bool {
	if rt.o.RefreshingFunc != nil {
		return ui.Untrack(rt.o.RefreshingFunc)
	}
	return rt.o.Refreshing
}

func (rt *treeRuntime) visualDisabled() bool {
	if rt.readDisabled() || rt.probe.Disabled().Get() || rt.winHidden.Get() {
		return true
	}
	return rt.inViewSeen.Get() && !rt.rootInView.Get()
}

func (rt *treeRuntime) isAvailableNow() bool {
	if !rt.alive || !rt.root.Valid() || !rt.body.Valid() {
		return false
	}
	if rt.winHidden.Peek() || rt.liveDisabled() {
		return false
	}
	if rt.probe.SyncDisabled() {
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
	rt.multiHeldKey = Item{}
	rt.multiHeldState = nil
	syncSignal(rt.dragActiveSig, false)
	if m := rt.boundModel; m != nil {
		if m.suspend(rt, false) && rt.boundState != nil {
			rt.boundState.bumpRev()
		}
	}
	rt.blurOwnedInputs()
}

func (rt *treeRuntime) canActFor(st *State, m *fileTreeModel) bool {
	if !rt.isAvailableNow() || st == nil || m == nil {
		return false
	}
	return rt.liveState() == st && rt.boundState == st && rt.boundModel == m && st.view == m && st.Ref == m.ref
}

func (rt *treeRuntime) actionsTarget() Item {
	if rt.actionsOpenSig.Get() {
		return rt.actionsTargetSig.Get()
	}
	_ = rt.viewTick.Get()
	if m := rt.boundModel; m != nil {
		return m.current()
	}
	return Item{}
}

func (rt *treeRuntime) openActionsMenuFor(key Item) {
	if key == (Item{}) || !rt.isAvailableNow() {
		return
	}
	rt.actionsOpenGen = rt.ownerGen.Peek()
	syncSignal(rt.actionsTargetSig, key)
	rt.actionsOpenSig.Set(true)
}

func (rt *treeRuntime) closeAllMenus() {
	if rt.actionsOpenSig.Peek() {
		rt.actionsOpenSig.Set(false)
	}
	for _, sig := range rt.rowMenuSigs {
		if sig != nil && sig.Peek() {
			sig.Set(false)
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

// FileTree composes a virtualized native Tree and original-object actions.
// Retain State and use Replace/Apply/Invalidate/SetQuery/SetSelected when host
// snapshots change. Passing nil state (or a StateFunc returning nil) falls back to
// an isolated empty state.
func FileTree(st *State, o Options) ui.Element {
	c := ui.Current()
	readState, _ := optState(st, o.StateFunc)
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readRootPath, _, _ := readers.InitialString(o.RootPath, o.RootPathFunc)
	readHeight, _, _ := readers.Initial(o.Height, o.HeightFunc)
	readFitContent, _, _ := readers.InitialBool(o.FitContent, o.FitContentFunc)
	readFrameless, _, _ := readers.InitialBool(o.Frameless, o.FramelessFunc)
	readFillHeight, _, _ := readers.InitialBool(o.FillHeight, o.FillHeightFunc)
	readHideHeader, hideHeaderDyn, _ := readers.InitialBool(o.HideHeader, o.HideHeaderFunc)
	readDisabled, _, _ := readers.InitialBool(o.Disabled, o.DisabledFunc)
	readMultiple, multipleDyn, _ := readers.InitialBool(o.Multiple, o.MultipleFunc)
	readCompact, _, _ := readers.InitialBool(o.Compact, o.CompactFunc)
	readSearch, searchDyn, _ := readers.InitialBool(o.Search, o.SearchFunc)
	readReadOnly, _, _ := readers.InitialBool(o.ReadOnly, o.ReadOnlyFunc)
	readAllowExternalDrag, _, _ := readers.InitialBool(o.AllowExternalDrag, o.AllowExternalDragFunc)
	readActive, _, _ := readers.Initial(o.Active, o.ActiveFunc)
	readAutoReveal, _, _ := readers.InitialBool(o.AutoReveal, o.AutoRevealFunc)
	readRevealSeq, _, _ := readers.Initial(o.RevealSeq, o.RevealSeqFunc)
	readRevealHighlight, _, _ := readers.InitialBool(o.RevealHighlight, o.RevealHighlightFunc)
	readRefreshing, _, _ := readers.InitialBool(o.Refreshing, o.RefreshingFunc)
	readDensity, densityDyn, _ := readers.Initial(o.Density, o.DensityFunc)
	readSort, _, _ := readers.Initial(o.Sort, o.SortFunc)
	readFolderClick, _, _ := readers.Initial(o.FolderClick, o.FolderClickFunc)
	readHideGuides, _, _ := readers.InitialBool(o.HideGuides, o.HideGuidesFunc)
	readIconTint, _, _ := readers.Initial(o.IconTint, o.IconTintFunc)
	readHideIgnored, _, _ := readers.InitialBool(o.HideIgnored, o.HideIgnoredFunc)
	readHideDotFiles, _, _ := readers.InitialBool(o.HideDotFiles, o.HideDotFilesFunc)
	readTrailing, _ := optTrailing(o.Trailing, o.TrailingFunc)
	readTrailingWidth, _, _ := readers.Initial(o.TrailingWidth, o.TrailingWidthFunc)
	readHoverTrailing, _ := optHoverTrailing(o.HoverTrailing, o.HoverTrailingFunc)
	reduced := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)

	rt := &treeRuntime{
		c:                     c,
		o:                     o,
		staticState:           st,
		fallbackState:         &State{},
		readState:             readState,
		readLabel:             readLabel,
		readRootPath:          readRootPath,
		readHeight:            readHeight,
		readFitContent:        readFitContent,
		readFrameless:         readFrameless,
		readFillHeight:        readFillHeight,
		readHideHeader:        readHideHeader,
		hideHeaderDyn:         hideHeaderDyn,
		readDisabled:          readDisabled,
		readMultiple:          readMultiple,
		multipleDyn:           multipleDyn,
		readCompact:           readCompact,
		readSearch:            readSearch,
		searchDyn:             searchDyn,
		readReadOnly:          readReadOnly,
		readAllowExternalDrag: readAllowExternalDrag,
		readActive:            readActive,
		readAutoReveal:        readAutoReveal,
		readRevealSeq:         readRevealSeq,
		readRevealHighlight:   readRevealHighlight,
		readRefreshing:        readRefreshing,
		readDensity:           readDensity,
		densityDyn:            densityDyn,
		readSort:              readSort,
		readFolderClick:       readFolderClick,
		readHideGuides:        readHideGuides,
		readIconTint:          readIconTint,
		readHideIgnored:       readHideIgnored,
		readHideDotFiles:      readHideDotFiles,
		readTrailing:          readTrailing,
		readTrailingWidth:     readTrailingWidth,
		readHoverTrailing:     readHoverTrailing,
		reduced:               reduced,
		baseTokens:            theme.TokensOf(),
		winActive:             c.WindowActive(),
		winHidden:             c.WindowHidden(),
		alive:                 true,
		inViewSeen:            ui.NewSignal(false).OwnedWrite(),
		ownerGen:              ui.NewSignal[uint64](1).OwnedWrite(),
		viewTick:              ui.NewSignal[uint64](0).OwnedWrite(),
		sweepTick:             ui.NewSignal[uint64](0).OwnedWrite(),
		scrollTick:            ui.NewSignal[uint64](0).OwnedWrite(),
		rootsSig:              ui.NewSignalFunc([]Item(nil), slices.Equal).OwnedWrite(),
		cursorSig:             ui.NewSignal(Item{}).OwnedWrite(),
		actionsOpenSig:        ui.NewSignal(false).OwnedWrite(),
		actionsTargetSig:      ui.NewSignal(Item{}).OwnedWrite(),
		rowElements:           make(map[Item]ui.Element),
		rowLabelSlots:         make(map[Item]ui.Element),
		rowMenuSigs:           make(map[Item]*ui.Signal[bool]),
		labelSlotVer:          ui.NewSignal[uint64](0).OwnedWrite(),
		renameHostHeight:      ui.NewSignal[float32](0).OwnedWrite(),
		hoveredRowSig:         ui.NewSignal(Item{}).OwnedWrite(),
		hoverOverlayHoverSig:  ui.NewSignal(Item{}).OwnedWrite(),
		hoverOverlayFocusSig:  ui.NewSignal(Item{}).OwnedWrite(),
		hoverActionSet:        make(map[Item]struct{}),
		hoverActionVer:        ui.NewSignal[uint64](0).OwnedWrite(),
		hoverSlotGuardVer:     ui.NewSignal[uint64](0).OwnedWrite(),
		dragActiveSig:         ui.NewSignal(false).OwnedWrite(),
		dragOverKeySig:        ui.NewSignal(Item{}).OwnedWrite(),
		dragOverValidSig:      ui.NewSignal(false).OwnedWrite(),
		editorFocusWithin:     ui.NewSignal(false).OwnedWrite(),
	}

	// Root holds caller-chained modifiers (including caller .Disabled(true))
	// untouched. Internal Disabled lives strictly on the inner body container.
	root := ui.Column().Style(
		s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Overflow(s.Clip), s.Gap(0),
		s.Dynamic(func() s.Attr {
			tok := rt.tokens()
			height := positiveSize(rt.readHeight(), 340)
			fit := rt.readFitContent()
			fillH := rt.readFillHeight()
			frameless := rt.readFrameless()
			var attrs [6]s.Attr
			n := 0
			if !frameless {
				attrs[n] = s.BorderWidth(1)
				n++
				attrs[n] = s.BorderColor(tok.Border.Base)
				n++
				attrs[n] = s.Radius(tok.Radius.Card)
				n++
			}
			switch {
			case fit:
				attrs[n] = s.MaxHeight(height)
				n++
			case fillH:
				attrs[n] = s.Height(s.Fill)
				n++
				attrs[n] = s.Grow(1)
				n++
			default:
				attrs[n] = s.Height(height)
				n++
			}
			return s.Of(attrs[:n]...)
		}),
	)
	rt.root = root
	rt.rootInView = root.InView(ui.InViewOptions{})
	root.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			rt.pointerDownSeq++
			rt.hoverSlotPressed = false
		case ui.InputPointerUp:
			if ev.Canceled {
				rt.hoverSlotPressed = false
				return
			}
			if ev.Button == 0 && rt.hoverSlotPressed &&
				(!rt.isAvailableNow() || rt.liveState() != rt.hoverSlotPressState || rt.ownerGen.Peek() != rt.hoverSlotPressGen) {
				rt.hoverSlotPressed = false
				rt.hoverSlotGuardVer.Set(rt.hoverSlotGuardVer.Peek() + 1)
			}
		}
	})

	var body ui.Element
	root.Children(func() {
		body = ui.Column().Style(
			s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0),
			s.Grow(1), s.Gap(0),
		).Disabled(rt.readDisabled)
	})
	rt.body = body
	rt.probe = attachHostProbe(body, true)
	rt.rtlReader = watchElementRTL(c, body)

	// Avoid double-dimming when an ancestor already dimmed root.
	ui.Watch(rt.probe.Disabled().Get, func(ancDis, _ bool) {
		if rt.alive && body.Valid() {
			body.DimDisabled(!ancDis)
		}
	})

	rt.availableMemo = ui.NewMemo(func() bool {
		return !rt.winHidden.Get() && !rt.readDisabled() && !rt.probe.Disabled().Get() && rt.rootInView.Get()
	})

	// Track when root has entered view so Frame 1 renders crisp enabled controls
	// while clipping/hiding later disables controls immediately.
	ui.Watch(rt.rootInView.Get, func(in, _ bool) {
		if !rt.alive {
			return
		}
		if in {
			if rt.firstFrameLoop != nil {
				rt.firstFrameLoop.Stop()
				rt.firstFrameLoop = nil
			}
			if !rt.inViewSeen.Peek() {
				rt.inViewSeen.Set(true)
			}
		}
	})

	// Close menus and suspend transient state when availability or editing
	// authority drops (including hidden -> windowHidden / disabled).
	type availState struct {
		avail   bool
		enabled bool
	}
	readers.WatchSnapshot(func() availState {
		enabled := !rt.winHidden.Get() && !rt.readDisabled() && !rt.probe.Disabled().Get()
		avail := enabled && rt.rootInView.Get()
		return availState{avail: avail, enabled: enabled}
	}, func(cur, prev availState) {
		if !rt.alive {
			return
		}
		m := rt.boundModel
		if !cur.avail || !cur.enabled {
			rt.closeAllMenus()
			rt.clearDropHover()
			syncSignal(rt.dragActiveSig, false)
			if m != nil {
				enabled := cur.enabled && !rt.probe.SyncDisabled()
				keepRename := enabled && m.editAction == FileTreeRename && m.visibleDraft == m.editGen
				if m.suspend(rt, keepRename) {
					if rt.boundState != nil {
						rt.boundState.bumpRev()
					}
				}
			}
			rt.blurOwnedInputs()
			return
		}
		if m != nil && !prev.avail {
			// Visibility has its own bindings. Publishing another model tick
			// here would repaint every row ahead of the reveal's first tick.
			rt.reconcileScrollAndSelection(rt.boundState, m)
		}
	})

	// Clear drag/pointer press when window deactivates.
	ui.Watch(rt.winActive.Get, func(active, _ bool) {
		if !rt.alive || active {
			return
		}
		if m := rt.boundModel; m != nil {
			m.cancelPress(rt)
		}
		syncSignal(rt.dragActiveSig, false)
	})

	// Capture actions target when the shared toolbar/keyboard menu opens.
	ui.Watch(rt.actionsOpenSig.Get, func(open, _ bool) {
		if !rt.alive {
			return
		}
		if open {
			if rt.actionsOpenGen != rt.ownerGen.Peek() {
				rt.actionsOpenGen = rt.ownerGen.Peek()
			}
			if rt.actionsTargetSig.Peek() == (Item{}) {
				if m := rt.boundModel; m != nil {
					syncSignal(rt.actionsTargetSig, m.current())
				}
			}
		} else {
			syncSignal(rt.actionsTargetSig, Item{})
		}
	})

	// Central reactive synchronization from State + Options -> TreeBase & UI.
	type syncInput struct {
		st              *State
		rev             uint64
		compact         bool
		sortMode        FileTreeSort
		hideIgnored     bool
		hideDotFiles    bool
		active          Item
		autoReveal      bool
		revealSeq       uint64
		revealHighlight bool
		readOnly        bool
		allowExtDrag    bool
		multiple        bool
		hideHeader      bool
		disabled        bool
		reduced         bool
		winHidden       bool
		probeDis        bool
	}

	syncInitial := func() syncInput {
		st := rt.activeState()
		st.trackRev()
		return syncInput{
			st:              st,
			rev:             st.ensureRev().Get(),
			compact:         rt.readCompact(),
			sortMode:        rt.readSort(),
			hideIgnored:     rt.readHideIgnored(),
			hideDotFiles:    rt.readHideDotFiles(),
			active:          rt.readActive(),
			autoReveal:      rt.readAutoReveal(),
			revealSeq:       rt.readRevealSeq(),
			revealHighlight: rt.readRevealHighlight(),
			readOnly:        rt.readReadOnly(),
			allowExtDrag:    rt.readAllowExternalDrag(),
			multiple:        rt.readMultiple(),
			hideHeader:      rt.readHideHeader(),
			disabled:        rt.readDisabled(),
			reduced:         rt.reduced.Get(),
			winHidden:       rt.winHidden.Get(),
			probeDis:        rt.probe.Disabled().Get(),
		}
	}

	applySync := func(in syncInput, initial bool) {
		if !rt.alive {
			return
		}
		st := in.st
		m := st.model()

		// Detect State pointer or Ref-source model swaps (including A -> nil -> A).
		swapped := rt.boundState != nil && (rt.boundState != st || rt.boundModel != m)
		if swapped {
			rt.boundModel.retireMount(rt)
			rt.clearRevealSweep()
			rt.closeAllMenus()
			rt.clearDropHover()
			rt.blurOwnedInputs()
			syncSignal(rt.dragActiveSig, false)
			syncSignal(rt.hoveredRowSig, Item{})
			syncSignal(rt.hoverOverlayHoverSig, Item{})
			syncSignal(rt.hoverOverlayFocusSig, Item{})
			if len(rt.hoverActionSet) > 0 {
				clear(rt.hoverActionSet)
				rt.hoverActionVer.Set(rt.hoverActionVer.Peek() + 1)
			}
			rt.editorHadFocus = false
			rt.lastSyncedEdit = Item{}
			rt.ownerGen.Set(rt.ownerGen.Peek() + 1)
		}
		if initial || swapped {
			m.attach(rt)
		}
		prevEdit := rt.lastSyncedEdit
		rt.boundState = st
		rt.boundModel = m

		// Clear edits when ReadOnly or OnAction disappears.
		if (in.readOnly || rt.o.OnAction == nil) && m.Edit != (Item{}) {
			m.clearEdit()
			m.errorText = ""
		}

		revealedItem, didReveal := st.prepareView(
			in.compact, in.sortMode, in.hideIgnored, in.hideDotFiles,
			in.active, in.autoReveal, in.revealSeq,
		)

		// Close actions menu if target vanished in the refreshed snapshot.
		if rt.actionsOpenSig.Peek() {
			target := rt.actionsTargetSig.Peek()
			if m.Nodes[target] == nil {
				rt.actionsOpenSig.Set(false)
			}
		}

		// Manage reveal sweep lifecycle.
		effDisabled := in.disabled || in.probeDis || rt.probe.SyncDisabled()
		if !in.revealHighlight || in.reduced || effDisabled || in.winHidden || in.revealSeq == 0 {
			if rt.revealSweepKey != (Item{}) {
				rt.clearRevealSweep()
				rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
			}
		} else if didReveal {
			if revealedItem != (Item{}) {
				rt.revealSweepKey = revealedItem
				rt.revealSweepActive = in.active
				rt.revealSweepArmed = true
				rt.revealSweep.Clear()
				rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
			} else if rt.revealSweepKey != (Item{}) {
				rt.clearRevealSweep()
				rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
			}
		} else if rt.revealSweepKey != (Item{}) && (in.active != rt.revealSweepActive || m.Aliases[rt.revealSweepKey] == (Item{})) {
			rt.clearRevealSweep()
			rt.sweepTick.Set(rt.sweepTick.Peek() + 1)
		}

		roots := m.Roots

		rt.reconcileScrollAndSelection(st, m)
		// Return keyboard focus to the tree when a focused draft finishes.
		if !initial && !swapped && prevEdit != (Item{}) && m.Edit == (Item{}) && rt.editorHadFocus {
			rt.editorHadFocus = false
			if rt.isAvailableNow() && rt.tr != nil && rt.tr.Valid() {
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
		rt.rootsSig.Set(slices.Clone(roots))
		syncSignal(rt.cursorSig, m.cursor)
		rt.syncingTree = false

		// Recheck active drag-over hover (e.g. if CanMove/ReadOnly changed mid-drag).
		rt.recheckActiveDragHover()

		rt.viewTick.Set(rt.viewTick.Peek() + 1)
	}

	// Perform initial preparation synchronously before mounting children so
	// Frame 1 renders populated rows immediately with zero blank frame.
	applySync(ui.Untrack(syncInitial), true)

	// If a pre-mount draft exists, verify after Frame 1 layout+InView completes
	// whether the tree actually mounted visible and enabled. When visible, the
	// rootInView watch cancels this loop at the end of Frame 1 with zero extra
	// frames requested; when hidden/clipped/disabled, step 1 suspends the draft.
	if m := rt.boundModel; m != nil && m.Edit != (Item{}) {
		if rt.winHidden.Peek() || ui.Untrack(rt.readDisabled) || rt.probe.SyncDisabled() {
			if m.suspend(rt, false) && rt.boundState != nil {
				rt.boundState.bumpRev()
			}
		} else {
			step := 0
			var loop *ui.FrameLoop
			loop = ui.OnFrame(func(_ ui.Frame) bool {
				if !rt.alive {
					if rt.firstFrameLoop == loop {
						rt.firstFrameLoop = nil
					}
					return false
				}
				if step == 0 {
					step = 1
					return true
				}
				if rt.firstFrameLoop == loop {
					rt.firstFrameLoop = nil
				}
				if !rt.isAvailableNow() {
					if bm := rt.boundModel; bm != nil {
						if bm.suspend(rt, false) && rt.boundState != nil {
							rt.boundState.bumpRev()
						}
					}
				}
				return false
			})
			rt.firstFrameLoop = loop
		}
	}

	// Sync user-driven tree expansion changes (Left/Right, Option/Shift+Left/Right, AT)
	// back into fileTreeModel and host *FileNode.Expanded / Read callbacks.
	// WatchFunc with nil equality fires on every set mutation (including equal-length
	// key replacements inside a reactive batch), then compares the exact key set.
	openWatchReady := false
	ui.WatchFunc(func() int {
		return rt.openSet.Len()
	}, func(_, _ int) {
		if !openWatchReady {
			openWatchReady = true
			return
		}
		if !rt.alive || rt.syncingTree {
			return
		}
		st, m := rt.boundState, rt.boundModel
		if !rt.canActFor(st, m) {
			return
		}
		if m.open.EqualSet(rt.openSet) {
			return
		}
		m.open.CopyFromReactive(rt.openSet)
		if m.query == "" && m.ExpansionChanged(&m.open) {
			m.RememberOpen(&m.open)
			rt.syncExpansion(st, m)
		}
		st.bumpRev()
	}, nil)

	syncReady := false
	readers.WatchSnapshot(syncInitial, func(in, _ syncInput) {
		if !syncReady {
			syncReady = true
			return
		}
		applySync(in, false)
	})

	// Root Escape cancels an active name draft when available (and not composing IME).
	root.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEscape {
			return false
		}
		if !rt.isAvailableNow() {
			return false
		}
		st, m := rt.boundState, rt.boundModel
		if !rt.canActFor(st, m) || m.Edit == (Item{}) || m.pending != nil {
			return false
		}
		if rt.activeEditorPreedit != nil && rt.activeEditorPreedit.Marked() {
			return true
		}
		hadFocus := rt.editorFocusWithin.Peek()
		st.CancelEdit()
		if hadFocus && rt.tr != nil && rt.tr.Valid() && rt.isAvailableNow() {
			rt.tr.Focus(ui.FocusOptions{PreventScroll: true})
		}
		return true
	})

	body.Children(func() {
		if rt.hideHeaderDyn {
			ui.Show(func() bool { return !rt.readHideHeader() }, func() {
				rt.mountHeader()
			})
		} else if !o.HideHeader {
			rt.mountHeader()
		}

		if rt.searchDyn {
			ui.Show(rt.readSearch, func() {
				rt.mountSearchBar()
			})
		} else if o.Search {
			rt.mountSearchBar()
		}

		// Create-mode (NewFile / NewDirectory) name editor above the tree.
		mount.Keyed(func() draftMountKey {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			if m == nil || m.Edit == (Item{}) || m.editAction == FileTreeRename {
				return draftMountKey{}
			}
			if rt.visualDisabled() {
				return draftMountKey{}
			}
			return draftMountKey{
				ownerGen: rt.ownerGen.Get(),
				editGen:  m.editGen,
				action:   m.editAction,
				target:   m.Edit,
			}
		}, func(dk draftMountKey) {
			if dk.editGen == 0 {
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Padding(4, 10, 8), s.Gap(4), s.NoShrink(true)).Children(func() {
				ui.Text(dk.target.Ref.Path).Style(
					s.Dynamic(func() s.Attr {
						tok := rt.tokens()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
					s.SingleLine(true), s.Ellipsis("…"),
				)
				ui.Show(func() bool {
					_ = rt.viewTick.Get()
					m := rt.boundModel
					return m == nil || m.Nodes[dk.target] == nil
				}, func() {
					ui.Text(func() string { return rt.text("Missing") }).Style(
						s.Dynamic(func() s.Attr {
							tok := rt.tokens()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text))
						}),
					)
				})
				rt.mountNameEditor(dk.ownerGen, dk.editGen, dk.target, dk.action)
			})
		})

		rt.mountOutlineHost()
		if m := rt.boundModel; m.scrollReveal != (Item{}) || rt.resumeTop != (Item{}) {
			rt.reconcileScrollAndSelection(rt.boundState, m)
		}

		// Empty state caption.
		ui.Show(func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m == nil || len(m.Roots) == 0
		}, func() {
			ui.Text(func() string { return rt.text("Empty") }).Style(
				s.Dynamic(func() s.Attr {
					tok := rt.tokens()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
				s.Padding(10, 12),
			)
		})

		// Pending / error status caption.
		ui.Show(func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m != nil && (m.errorText != "" || m.pending != nil)
		}, func() {
			ui.Text(func() string {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				if m == nil {
					return ""
				}
				if m.pending != nil {
					return rt.text("Pending")
				}
				return m.errorText
			}).Style(
				s.Dynamic(func() s.Attr {
					_ = rt.viewTick.Get()
					tok := rt.tokens()
					col := tok.Status.Danger.Text
					if m := rt.boundModel; m != nil && m.pending != nil {
						col = tok.Text.Muted
					}
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(col))
				}),
				s.Padding(6, 12), s.Width(s.Fill),
			)
		})
	})

	ui.OnCleanup(func() {
		rt.alive = false
		if rt.firstFrameLoop != nil {
			rt.firstFrameLoop.Stop()
			rt.firstFrameLoop = nil
		}
		rt.closeAllMenus()
		rt.blurOwnedInputs()
		if rt.boundModel != nil {
			rt.boundModel.retireMount(rt)
		}
	})

	return root
}

func (rt *treeRuntime) mountSearchBar() {
	// Keyed by ownerGen so source/state swaps (including A -> nil -> A) mount a
	// fresh SearchInput with an isolated undo stack and zero cross-source writes.
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 10, 8), s.NoShrink(true)).
		Disabled(rt.visualDisabled).
		Children(func() {
			ui.DynamicOn(rt.ownerGen.Get, func(gen uint64) {
				st := rt.boundState
				initQuery := ""
				var initRef FileRef
				if st != nil {
					initQuery = st.Query
					initRef = st.Ref
				}
				querySig := ui.NewSignal(initQuery).OwnedWrite()
				syncingSearch := false

				var ed *ui.TextInputElement
				searchOwnerValid := func() bool {
					return rt.alive &&
						rt.ownerGen.Peek() == gen &&
						st != nil &&
						rt.liveState() == st &&
						rt.boundState == st &&
						st.Ref == initRef &&
						rt.liveSearch() &&
						rt.isAvailableNow()
				}

				ed = inputpkg.SearchInput(querySig, inputpkg.SearchOptions{
					LabelFunc:        func() string { return rt.text("Search") },
					PlaceholderFunc:  func() string { return rt.text("Search") },
					DisabledFunc:     rt.visualDisabled,
					ReduceMotionFunc: rt.reduced.Get,
					OnClear: func() {
						if !searchOwnerValid() {
							if ed != nil && ed.Valid() {
								ed.SetTextSelection(0, 0)
							}
							return
						}
						if st.Query != "" {
							st.SetQuery("")
						}
					},
				})
				rt.activeSearchInput = ed

				ed.OnChange(func() {
					if syncingSearch {
						return
					}
					if !searchOwnerValid() {
						syncingSearch = true
						if st != nil {
							if ed != nil && ed.Valid() {
								ed.ReplaceText(0, math.MaxInt, st.Query)
							}
							if querySig.Peek() != st.Query {
								querySig.Set(st.Query)
							}
						}
						if ed != nil && ed.Valid() {
							ed.SetTextSelection(0, 0)
						}
						syncingSearch = false
						return
					}
					st.SetQuery(querySig.Peek())
				})

				// Sync external s.Query changes (Reveal, CollapseAll, SetQuery) into querySig.
				ui.Watch(func() string {
					_ = rt.viewTick.Get()
					if st == nil || rt.ownerGen.Get() != gen {
						return ""
					}
					return st.Query
				}, func(next, _ string) {
					if !rt.alive || rt.ownerGen.Peek() != gen || querySig.Peek() == next {
						return
					}
					syncingSearch = true
					querySig.Set(next)
					syncingSearch = false
				})

				ui.OnCleanup(func() {
					if ed != nil && ed.Valid() {
						ed.SetTextSelection(0, 0)
					}
					if rt.activeSearchInput == ed {
						rt.activeSearchInput = nil
					}
				})
			})
		})
}

func (rt *treeRuntime) firstVisibleItem() Item {
	m := rt.boundModel
	if m == nil || rt.tr == nil || !rt.tr.Valid() {
		return Item{}
	}
	first, _ := rt.tr.Visible()
	if first < 0 {
		return Item{}
	}
	for item := range m.Visible(&m.open) {
		if first == 0 {
			return item
		}
		first--
	}
	return Item{}
}

func positiveSize(value, fallback float32) float32 {
	if !(value > 0) || math.IsInf(float64(value), 1) {
		return fallback
	}
	return value
}

func (s *State) prepareView(
	compact bool,
	sortMode FileTreeSort,
	hideIgnored, hideDotFiles bool,
	active Item,
	autoReveal bool,
	revealSeq uint64,
) (Item, bool) {
	m := s.model()
	if m.sort != sortMode || m.hideIgnored != hideIgnored || m.hideDotFiles != hideDotFiles {
		m.sort, m.hideIgnored, m.hideDotFiles = sortMode, hideIgnored, hideDotFiles
		m.projectionDirty = true
	}
	m = s.prepare(compact)
	if autoReveal && (!m.autoReveal || active != m.lastActive) {
		m.followPending = active
	}
	if !autoReveal {
		m.followPending = Item{}
	}
	m.autoReveal, m.lastActive = autoReveal, active
	if target := m.followPending; target != (Item{}) && m.Revealable(target) {
		if _, visible := m.Aliases[target]; m.query != "" && visible {
			s.Selected, m.reveal = target.ID, target
		} else {
			// Avoid re-entering bumpRev from inside prepareView; expand directly.
			m.ExpandAncestors(target)
			s.Query, s.Selected = "", target.ID
			m.reveal = target
			m.projectionDirty = true
			m = s.prepare(compact)
		}
		m.followPending = Item{}
	}
	var revealedItem Item
	didReveal := false
	if revealSeq != 0 && revealSeq != m.lastRevealSeq {
		m.lastRevealSeq = revealSeq
		didReveal = true
		if target := active; target != (Item{}) && m.Revealable(target) {
			if m.query == "" && m.ExpandAncestors(target) {
				m.projectionDirty = true
				m = s.prepare(compact)
			}
			if alias, visible := m.Aliases[target]; visible {
				for p := m.Rows[alias].Parent; p != (Item{}); p = m.Rows[p].Parent {
					m.open.Add(p)
				}
				m.scrollReveal = alias
				revealedItem = alias
			}
		}
	}
	m.activeDir = m.Directory(active)
	return revealedItem, didReveal
}
