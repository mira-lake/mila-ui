package tabs

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Variant selects an underlined strip, individually outlined cards, an inset
// deck rail, or a clean underline strip with elastic string-like hover indicators.
type Variant uint8

const (
	// Line renders an underlined strip with hover surface feedback and a sliding selection bar.
	Line Variant = iota
	// Card renders individually outlined top-rounded cards over the strip baseline.
	Card
	// Deck renders floating cards inside an inset rail with subtle inactive dividers.
	Deck
	// Plucked renders a transparent underline strip with width-tuned elastic string hover indicators.
	Plucked
)

// TabOverflowMode selects how the horizontal tab strip handles tabs whose
// combined width exceeds the available rail width. The zero value is
// TabOverflowScroll.
type TabOverflowMode uint8

const (
	// TabOverflowScroll keeps each tab at its natural width (up to MaxTabWidth)
	// and exposes horizontal scrolling or paging controls when overflowing.
	TabOverflowScroll TabOverflowMode = iota
	// TabOverflowCompress distributes the available rail width uniformly across
	// tabs down to a compact minimum, shedding secondary elements progressively
	// without horizontal scrollbars or scroll arrow buttons.
	TabOverflowCompress
)

// Item is a local content page with a nonempty, unique, stable ID. Attention
// is a host-owned notice, independent of selection, also exposed as a description.
// By default Content builds under a keyed native Hidden parent even when
// inactive, keeping editing state and undo; set Options.MountActiveOnly to build
// only the selected tab's Content. Reusing the same Content closure instance for
// a tab ID preserves its mounted panel subtree across item updates, whereas
// supplying a new Content closure rebuilds only that tab's panel content.
// Content must not start work or I/O merely by rendering.
type Item struct {
	ID, Label string
	// Subtitle supplies optional secondary metadata displayed in the tab search
	// popover and tab tooltip; it does not affect tab strip width.
	Subtitle           string
	Icon               *ui.SVG
	Disabled, Closable bool
	Attention          string
	Content            func()
}

// Options configures a finite, host-owned page set. A zero Accent uses the
// theme's readable emphasis. Custom accent contrast belongs to the host.
// OnClose/OnAdd/OnReorder are intents; the component never deletes data, creates
// pages, or mutates caller slice order. Missing callbacks disable the action.
// Selection changes only local content; an external controller must apply changes
// on the UI thread. Optional *Func fields override their static counterparts
// reactively when non-nil.
type Options struct {
	Label       string
	LabelFunc   func() string
	Variant     Variant
	VariantFunc func() Variant
	// Overflow selects horizontal scrolling (zero value) or dynamic uniform
	// width compression across tabs.
	Overflow     TabOverflowMode
	OverflowFunc func() TabOverflowMode
	// Search enables a leading tab search button and anchored popover when
	// non-nil. Leaving Search nil omits both trigger and keyboard shortcut.
	Search     *TabSearchOptions
	SearchFunc func() *TabSearchOptions
	Accent     s.Color
	AccentFunc func() s.Color
	// MaxTabWidth defaults to 260 DIP; constrain it to the host slot for smaller containers.
	MaxTabWidth     float32
	MaxTabWidthFunc func() float32
	// MountActiveOnly builds only the currently selected tab's Content instead of
	// mounting inactive tabs as hidden native trees, preserving O(1) active-tab
	// mounting for heavy workspace or editor views.
	MountActiveOnly     bool
	MountActiveOnlyFunc func() bool
	// Compact renders the strip at 36 DIP desktop chrome height with a flush bottom
	// hairline border, zero vertical gap before the panel body, compact tab and
	// close/add controls, and Caption typography.
	Compact     bool
	CompactFunc func() bool
	// StripInset adds symmetric horizontal padding inside non-Compact, non-Deck
	// tab strip rows while keeping the strip's bottom hairline spanning
	// edge-to-edge (useful when aligning card-mounted tabs with card body
	// padding). Zero uses the variant's default inset; ignored when Compact is
	// true or Variant is Deck.
	StripInset     float32
	StripInsetFunc func() float32
	// FillContent sizes the root and panels containers to fill their host pane
	// both horizontally and vertically.
	FillContent     bool
	FillContentFunc func() bool
	// Trailing renders optional host chrome controls at the trailing end of the
	// strip row (vertically centered, non-shrinking).
	Trailing         func()
	TrailingFunc     func() func()
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	// HideAddButton omits the built-in add control while keeping the strip
	// and its pages mounted. The button always requires OnAdd.
	HideAddButton     bool
	HideAddButtonFunc func() bool
	// SelectedIDFunc optionally swaps the bound *ui.Signal[string] reactively while mounted.
	SelectedIDFunc func() *ui.Signal[string]
	// OnSelect runs when the user explicitly activates a tab via pointer click,
	// tab-strip keyboard navigation, or choosing an open tab from the search
	// popover—including re-clicking the already-selected tab. It does not fire
	// on normal re-renders, programmatic selection changes, drag-reorder
	// releases, or fallback reconciliation when a tab is removed or disabled.
	OnSelect  func(id string)
	OnClose   func(string)
	OnAdd     func()
	OnReorder func(id string, toIndex int)
}

var tabStripMetrics = tabscore.StripMetrics{
	SpaceHairline:   theme.SpaceHairline,
	SpaceMicro:      theme.SpaceMicro,
	SpaceInline:     theme.SpaceInline,
	SpaceTight:      theme.SpaceTight,
	SpaceControl:    theme.SpaceControl,
	BorderWidthBase: theme.BorderWidthBase,
}

type tabItemList []Item

// Len returns the number of tabs in the slice.
func (l tabItemList) Len() int { return len(l) }

// TabAt projects the i-th tab into UI-independent metadata.
func (l tabItemList) TabAt(i int) tabscore.TabMeta {
	it := &l[i]
	return tabscore.TabMeta{
		ID:       it.ID,
		Label:    it.Label,
		Subtitle: it.Subtitle,
		Disabled: it.Disabled,
		Closable: it.Closable,
		HasIcon:  it.Icon != nil,
	}
}

func toCoreVariant(v Variant) tabscore.Variant {
	switch v {
	case Card:
		return tabscore.VariantCard
	case Deck:
		return tabscore.VariantDeck
	case Plucked:
		return tabscore.VariantPlucked
	default:
		return tabscore.VariantLine
	}
}

type tabSelection struct {
	index    int
	selected int
	id       string
}

type compressGeom struct {
	availViewportW float32
	availTabW      float32
	tabW           float32
	measured       bool
}

type tabsState struct {
	c     *ui.Context
	alive bool

	stripRow        ui.Element
	scrollEl        ui.Element
	listEl          ui.Element
	pluckedCanvas   ui.Element
	addEl           ui.Element
	trailingEl      ui.Element
	searchTriggerEl ui.Element

	probe       *paintutil.ControlProbe
	tokens      ui.Reader[*theme.Tokens]
	dirReader   ui.Reader[ui.Direction]
	reduced     ui.Reader[bool]
	pace        ui.Reader[motion.FramePace]
	stripInView ui.Reader[bool]

	readLabel           func() string
	readVariant         func() Variant
	variantDyn          bool
	initVariant         Variant
	readOverflow        func() TabOverflowMode
	overflowDyn         bool
	readSearch          func() *TabSearchOptions
	searchDyn           bool
	readAccent          func() s.Color
	readMaxTabWidth     func() float32
	readMountActiveOnly func() bool
	readCompact         func() bool
	compactDyn          bool
	initCompact         bool
	readStripInset      func() float32
	readFillContent     func() bool
	readTrailing        func() funcSlot
	trailingDyn         bool
	readHideAdd         func() bool
	readOwnDisabled     func() bool
	ownDisabledDyn      bool
	initOwnDisabled     bool
	readSelSig          func() *ui.Signal[string]

	onSelect  func(id string)
	onClose   func(string)
	onAdd     func()
	onReorder func(id string, toIndex int)

	fallbackSel *ui.Signal[string]
	snapMemo    ui.Reader[*tabSnapshot]
	readRaw     func() []Item
	itemsDyn    bool
	selMemo     ui.Reader[tabSelection]
	scrollState *ui.ScrollState

	overflow          tabscore.OverflowState
	overflowSig       *ui.Signal[tabscore.OverflowState]
	measurePostQueued bool
	compressMemo      ui.Reader[compressGeom]
	showNavMemo       *ui.Memo[bool]

	stripState         tabscore.StripState
	revealStop         func()
	revealNeedsLayout  bool
	selNormPostQueued  bool
	lastObservedSelSig *ui.Signal[string]
	selOwnerGen        uint64

	focusedTabID      string
	focusedTabVis     bool
	prevFocusedTabID  string
	prevFocusedTabVis bool
	clearTabFocPost   bool
	focusedPanelID    string
	prevFocusedPanID  string
	clearPanFocPost   bool

	tabRows     map[string]*tabRowRuntime
	panelElems  map[string]ui.Element
	zIndexIDSig *ui.Signal[string]

	indicator tabIndicator
	drag      tabDragHost
	plucked   tabsPluckedHost
	search    tabSearchHost
}

func (st *tabsState) activeSelSig() *ui.Signal[string] {
	if sig := st.readSelSig(); sig != nil {
		return sig
	}
	return st.fallbackSel
}

func (st *tabsState) activeSelSigPeek() *ui.Signal[string] {
	if sig := readers.UntrackValue(st.readSelSig); sig != nil {
		return sig
	}
	return st.fallbackSel
}

func (st *tabsState) hasAdd() bool {
	return st.onAdd != nil && !st.readHideAdd()
}

func (st *tabsState) isDisabled() bool {
	if st.readOwnDisabled() {
		return true
	}
	if st.probe != nil && st.probe.Get() {
		return true
	}
	return false
}

func (st *tabsState) isDisabledPeek() bool {
	if ui.Untrack(st.readOwnDisabled) {
		return true
	}
	if st.probe != nil && st.probe.Peek() {
		return true
	}
	return false
}

func (st *tabsState) liveItemsPeek() []Item {
	if st.readRaw != nil {
		if raw := readers.UntrackValue(st.readRaw); len(raw) > 0 {
			return raw
		}
		if st.itemsDyn {
			return nil
		}
	}
	return st.peekSnapshot().list
}

func (st *tabsState) activeIDPeek() string {
	return st.selMemo.Peek().id
}

func (st *tabsState) selectedIndexPeek() int {
	return st.selMemo.Peek().selected
}

func (st *tabsState) rowByID(id string) *tabRowRuntime {
	if id == "" || st.tabRows == nil {
		return nil
	}
	return st.tabRows[id]
}

func (st *tabsState) stripOptions() tabscore.StripOptions {
	overflow := tabscore.OverflowScroll
	if st.readOverflow() == TabOverflowCompress {
		overflow = tabscore.OverflowCompress
	}
	return tabscore.StripOptions{
		Variant:     toCoreVariant(st.readVariant()),
		Overflow:    overflow,
		Compact:     st.readCompact(),
		MaxTabWidth: st.readMaxTabWidth(),
		StripInset:  st.readStripInset(),
	}
}

func (st *tabsState) peekStripOptions() tabscore.StripOptions {
	return readers.UntrackValue(st.stripOptions)
}

func (st *tabsState) currentSelOwnerGen() uint64 {
	if cur := st.activeSelSigPeek(); cur != st.lastObservedSelSig {
		st.lastObservedSelSig = cur
		st.selOwnerGen++
	}
	return st.selOwnerGen
}

func (st *tabsState) scheduleSelectionNormalize() {
	if !st.alive || st.selNormPostQueued {
		return
	}
	st.selNormPostQueued = true
	st.c.Post(func() {
		st.selNormPostQueued = false
		if !st.alive {
			return
		}
		ui.Flush()
		curSig := st.activeSelSigPeek()
		live := st.selMemo.Peek()
		if curSig.Peek() != live.id {
			curSig.Set(live.id)
		}
	})
}

func (st *tabsState) markTabBlurred(id string) {
	if st.focusedTabID == id {
		st.prevFocusedTabID = id
		st.prevFocusedTabVis = st.focusedTabVis
		st.focusedTabID = ""
		st.focusedTabVis = false
		if !st.clearTabFocPost {
			st.clearTabFocPost = true
			st.c.Post(func() {
				st.clearTabFocPost = false
				if st.alive {
					st.prevFocusedTabID = ""
					st.prevFocusedTabVis = false
				}
			})
		}
	}
}

func (st *tabsState) markPanelBlurred(id string) {
	if st.focusedPanelID == id {
		st.prevFocusedPanID = id
		st.focusedPanelID = ""
		if !st.clearPanFocPost {
			st.clearPanFocPost = true
			st.c.Post(func() {
				st.clearPanFocPost = false
				if st.alive {
					st.prevFocusedPanID = ""
				}
			})
		}
	}
}

// A search result can reveal a tab outside the current viewport.
func (st *tabsState) activateUserSelection(id string, focusTab bool) {
	st.selectTab(id, focusTab, false)
}

func (st *tabsState) selectTab(id string, focusTab, slide bool) {
	if !st.alive || st.isDisabledPeek() || st.probe.IsDisabledSync() || id == "" {
		return
	}
	ui.Flush()
	items := st.liveItemsPeek()
	idx := tabscore.IndexByID(tabItemList(items), id)
	if idx < 0 || items[idx].Disabled {
		return
	}
	prevIndex := st.stripState.Index
	selSig := st.activeSelSigPeek()
	changed := selSig.Peek() != id
	st.stripState.Index = idx
	if changed {
		if slide {
			st.startIndicator(id)
		}
		selSig.Set(id)
	}
	ui.Flush()
	if !changed {
		// Re-clicking an already-selected tab may still need reveal or search focus recovery.
		st.reconcileRevealAndFocus(st.liveItemsPeek(), idx, id, prevIndex, true, false)
	}
	if focusTab {
		if row := st.rowByID(id); row != nil && row.tab.Valid() && !st.isDisabledPeek() && !st.probe.IsDisabledSync() && !st.c.WindowHidden().Peek() {
			row.tab.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	if st.onSelect != nil {
		st.onSelect(id)
	}
	st.plucked.markDirty(st)
}

func (st *tabsState) closeByID(id string) {
	if !st.alive || st.onClose == nil {
		return
	}
	ui.Flush()
	items := st.liveItemsPeek()
	if !tabscore.CanCloseTab(tabItemList(items), id, st.isDisabledPeek(), st.onClose != nil) {
		return
	}
	focused := st.focusedTabID == id || st.tabFocused(id)
	st.stripState.RecordCloseFocus(id, focused)
	st.onClose(id)
	ui.Flush()
}

func (st *tabsState) reorderByID(id string, delta int) {
	if !st.alive || st.onReorder == nil {
		return
	}
	ui.Flush()
	items := st.liveItemsPeek()
	to, ok := tabscore.ResolveKeyboardReorder(tabItemList(items), id, delta, st.isDisabledPeek(), st.onReorder != nil)
	if !ok {
		return
	}
	st.stripState.MarkRevealForID(id, false)
	st.onReorder(id, to)
	ui.Flush()
}

func (st *tabsState) cancelRevealTimer() {
	if st.revealStop != nil {
		st.revealStop()
		st.revealStop = nil
	}
}

func (st *tabsState) scheduleRevealPass(waitLayout bool) {
	if !st.alive || !st.stripState.Reveal {
		return
	}
	st.cancelRevealTimer()
	// A new selection can change label widths even for the same list.
	st.revealNeedsLayout = true
	st.stripRow.Repaint()
	if waitLayout && st.stripInView.Peek() {
		return
	}
	st.revealStop = st.c.After(0, func() {
		st.revealStop = nil
		if !waitLayout && st.stripState.Reveal {
			// Keep the first-frame scroll, then check the committed geometry.
			st.runRevealOnly()
		}
		if st.stripInView.Peek() {
			return
		}
		// A clipped strip may skip paint. Measure it once after layout.
		st.c.Post(func() {
			if st.alive && st.revealNeedsLayout && st.revealStop == nil {
				st.measureStrip(st.stripRow.LayoutBounds().W, st.peekStripOptions())
			}
		})
	})
}

func (st *tabsState) runRevealOnly() {
	if !st.alive || !st.stripState.Reveal {
		return
	}
	items := st.liveItemsPeek()
	sel := st.selMemo.Peek()
	st.reconcileRevealAndFocus(items, sel.selected, sel.id, st.stripState.Index, false, false)
}

func (st *tabsState) reconcileRevealAndFocus(items []Item, selected int, selectedID string, previousIndex int, allowFocusRecovery, waitLayout bool) {
	if !st.alive {
		return
	}
	itemList := tabItemList(items)
	revealIdx, hasRevealTarget := tabscore.ResolveRevealTarget(&st.stripState, itemList)

	var viewport, targetBounds tabscore.Rect
	if st.stripState.WillMeasureReveal(selected, selectedID, previousIndex, hasRevealTarget) && st.scrollEl.Valid() {
		viewport = toCoreRect(st.scrollEl.LayoutBounds())
		targetID := selectedID
		if hasRevealTarget && revealIdx >= 0 && revealIdx < len(items) {
			targetID = items[revealIdx].ID
		}
		if row := st.rowByID(targetID); row != nil && row.tab.Valid() {
			targetBounds = toCoreRect(row.tab.LayoutBounds())
		}
	}

	in := tabscore.ReconcileInput{
		Selected:        selected,
		SelectedID:      selectedID,
		PreviousIndex:   previousIndex,
		HasRevealTarget: hasRevealTarget,
		Viewport:        viewport,
		TargetBounds:    targetBounds,
	}
	if allowFocusRecovery {
		st.collectFocus(itemList, &in)
	}
	in.StripDisabled = st.isDisabledPeek()
	in.WindowHidden = st.c.WindowHidden().Peek()
	in.HasAdd = ui.Untrack(st.hasAdd)
	in.RTL = st.dirReader.Peek() == ui.RightToLeft

	res := tabscore.ReconcileRevealAndFocus(&st.stripState, itemList, in)
	if res.ScrollDelta != 0 && st.scrollEl.Valid() {
		// A deferred layout can be newer than the last presented ScrollState.
		// Element.ScrollTo takes a physical offset and clamps it to this layout.
		delta := res.ScrollDelta
		if in.RTL {
			delta = -delta
		}
		st.scrollEl.ScrollTo(viewport.X-st.listEl.LayoutBounds().X+delta, 0)
	}
	if res.ScheduleFrame {
		st.scheduleRevealPass(waitLayout)
	}
	if allowFocusRecovery {
		st.recoverFocus(res.FocusTarget, selectedID)
	}
}

func (st *tabsState) tabFocused(id string) bool {
	row := st.rowByID(id)
	return row != nil && row.tab.Valid() && ui.Untrack(row.tab.Focused)
}

// A removed row or panel can blur before the selection watcher runs.
func (st *tabsState) collectFocus(items tabItemList, in *tabscore.ReconcileInput) {
	for _, it := range items {
		if !it.Disabled && st.tabFocused(it.ID) {
			in.RetainedListFocus = true
			break
		}
	}
	lost := func(id string) bool {
		if id == "" {
			return false
		}
		idx := tabscore.IndexByID(items, id)
		return idx < 0 || items[idx].Disabled
	}
	in.HadListFocus = in.RetainedListFocus || lost(st.focusedTabID) || lost(st.prevFocusedTabID)
	in.HadPanelFocus = st.focusedPanelID != "" || st.prevFocusedPanID != ""
	if !in.HadPanelFocus && st.stripState.ShownID != "" {
		panel := st.panelElems[st.stripState.ShownID]
		in.HadPanelFocus = panel.Valid() && ui.Untrack(panel.FocusWithin)
	}
	in.SearchFocusSelectedID = st.search.core.TakeFocusSelectedID()
}

func (st *tabsState) recoverFocus(target tabscore.FocusTarget, selectedID string) {
	switch target {
	case tabscore.FocusSelectedTab:
		if row := st.rowByID(selectedID); row != nil && row.tab.Valid() {
			// Pointer close must not trigger a keyboard-focus pluck.
			if !st.focusedTabVis && !st.prevFocusedTabVis {
				row.suppressFocusVis = true
			}
			row.tab.Focus(ui.FocusOptions{PreventScroll: true})
		}
	case tabscore.FocusAddButton:
		if st.addEl.Valid() {
			st.addEl.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
}

// Tabs renders a horizontal, scrollable, and optionally reorderable tab bar
// paired with keyed content panels.
//
// The selected ID signal is caller-owned (a nil signal falls back to internal
// state). Empty, removed, or disabled selections choose an enabled neighbor at
// the previous position, then to its right, then left; no enabled pages clears
// the ID. Reordering or renaming preserves existing IDs and native panel state
// unless MountActiveOnly is set.
//
// Programmatic selection and attention never explicitly move keyboard focus.
// Arrow keys, Home, and End switch pages; Delete requests close for a focused
// tab; when OnReorder is set, horizontal pointer drag and Alt+Shift+Left/Right
// emit reorder intents without replacing page state or accidentally switching
// selection.
func Tabs[V ui.ListValue[Item]](selectedID *ui.Signal[string], items V, o Options) ui.Element {
	return mountTabs(selectedID, readers.SplitList[Item](items), o)
}

func mountTabs(selectedID *ui.Signal[string], source readers.List[Item], o Options) ui.Element {
	st := &tabsState{c: ui.Current(), alive: true}
	st.readRaw, st.itemsDyn = source.Getter(), source.Live != nil
	st.bindInputs(selectedID, &o)
	return st.mount()
}

func (st *tabsState) bindInputs(selectedID *ui.Signal[string], o *Options) {
	st.readLabel, _, _ = readers.InitialString(o.Label, o.LabelFunc)
	st.readVariant, st.variantDyn, st.initVariant = readers.Initial(o.Variant, o.VariantFunc)
	st.readOverflow, st.overflowDyn, _ = readers.Initial(o.Overflow, o.OverflowFunc)
	st.readSearch, st.searchDyn, _ = readers.Initial(o.Search, o.SearchFunc)
	st.readAccent, _, _ = readers.Initial(o.Accent, o.AccentFunc)
	st.readMaxTabWidth, _, _ = readers.Initial(o.MaxTabWidth, o.MaxTabWidthFunc)
	st.readMountActiveOnly, _, _ = readers.InitialBool(o.MountActiveOnly, o.MountActiveOnlyFunc)
	st.readCompact, st.compactDyn, st.initCompact = readers.InitialBool(o.Compact, o.CompactFunc)
	st.readStripInset, _, _ = readers.Initial(o.StripInset, o.StripInsetFunc)
	st.readFillContent, _, _ = readers.InitialBool(o.FillContent, o.FillContentFunc)
	st.readTrailing, st.trailingDyn = funcOpt(o.Trailing, o.TrailingFunc)
	st.readHideAdd, _, _ = readers.InitialBool(o.HideAddButton, o.HideAddButtonFunc)
	st.readOwnDisabled, st.ownDisabledDyn, st.initOwnDisabled = readers.InitialBool(o.Disabled, o.DisabledFunc)
	st.readSelSig, _, _ = readers.Initial(selectedID, o.SelectedIDFunc)
	st.snapMemo = newTabSnapshotMemo(st.readRaw)
	st.reduced = mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	st.onSelect = o.OnSelect
	st.onClose = o.OnClose
	st.onAdd = o.OnAdd
	st.onReorder = o.OnReorder
}

func (st *tabsState) mount() ui.Element {
	st.pace = motion.PaceOf(motion.CadenceInteractive)
	st.fallbackSel = ui.NewSignal("").OwnedWrite()
	st.scrollState = ui.NewScrollState()
	st.overflowSig = ui.NewSignal(tabscore.OverflowState{}).OwnedWrite()
	st.tabRows = make(map[string]*tabRowRuntime)
	st.panelElems = make(map[string]ui.Element)
	st.zIndexIDSig = ui.NewSignal("").OwnedWrite()
	st.drag = newTabDragHost()
	st.search = newTabSearchHost()

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			if st.readFillContent() {
				return s.Of(s.Height(s.Fill), s.Grow(1), s.MinHeight(0))
			}
			return s.Attr{}
		}),
	)

	var body ui.Element
	root.Children(func() {
		body = ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				gap := float32(theme.SpaceControl)
				if st.readCompact() {
					gap = 0
				}
				if st.readFillContent() {
					return s.Of(s.Gap(gap), s.Height(s.Fill), s.Grow(1), s.MinHeight(0))
				}
				return s.Gap(gap)
			}),
		)
		if st.ownDisabledDyn {
			body.Disabled(st.readOwnDisabled)
		} else if st.initOwnDisabled {
			body.Disabled(true)
		}
	})
	st.probe = paintutil.ObserveControl(root, body, false, nil)
	st.probe.IsOpen = func() bool {
		return st.alive && (st.search.openSig.Peek() || st.drag.hasActiveWork())
	}
	st.probe.Close = func() {
		st.search.reset()
		st.drag.handleCutoff(st)
	}
	st.tokens = st.probe.Tokens()
	st.dirReader = mount.WatchDirection(st.c, body)

	ui.OnCleanup(func() {
		st.alive = false
		st.cancelRevealTimer()
		st.drag.dispose(st)
		st.plucked.dispose()
		st.search.dispose()
		clear(st.tabRows)
		clear(st.panelElems)
	})

	st.bindStripMemos()

	// Scoped Ctrl/Super+Shift+A shortcut for tab search (never steals text editor shortcuts).
	body.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyA || (k.Mods != ui.Ctrl|ui.Shift && k.Mods != ui.Super|ui.Shift) {
			return false
		}
		if st.c.FocusTakesText() || st.isDisabledPeek() || st.probe.IsDisabledSync() || st.c.WindowHidden().Peek() {
			return false
		}
		so := readers.UntrackValue(st.readSearch)
		if so == nil || !ui.Untrack(func() bool { return resolveSearchEnableShortcut(so) }) {
			return false
		}
		st.search.open(st)
		return true
	})

	// Cancel active drag if any secondary button presses anywhere inside body.
	body.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown && ev.Button != 0 && st.drag.core.PressID() != "" {
			st.drag.cancelByHostOrBlur(st, false)
		}
	})

	// Mount strip and panels.
	body.Children(func() {
		st.mountStrip()
		if st.searchDyn {
			ui.Show(func() bool { return st.readSearch() != nil }, func() {
				mountTabSearchPopover(st)
			})
		} else if readers.UntrackValue(st.readSearch) != nil {
			mountTabSearchPopover(st)
		}
		renderTabPanels(st)
	})

	st.watchSelection()
	st.watchEnvironment()
	return root
}

func (st *tabsState) bindStripMemos() {
	// Reactive selection resolution against live items.
	st.selMemo = readers.Memo(func() tabSelection {
		snap := st.snapMemo.Get()
		rawSel := st.activeSelSig().Get()
		idx, sel, _ := tabscore.ResolveInitialSelection(&st.stripState, tabItemList(snap.list), rawSel)
		id := ""
		if sel >= 0 && sel < len(snap.list) {
			id = snap.list[sel].ID
		}
		return tabSelection{index: idx, selected: sel, id: id}
	})

	// Overflow compression & navigation memos derived from committed strip measurements.
	st.showNavMemo = ui.NewMemo(func() bool {
		if st.readOverflow() == TabOverflowCompress || st.readVariant() == Deck {
			return false
		}
		snap := st.snapMemo.Get()
		if len(snap.list) == 0 {
			return false
		}
		ov := st.overflowSig.Get()
		return ov.NeedsNavigation(st.stripOptions(), tabStripMetrics, st.hasAdd())
	})
	st.compressMemo = readers.Memo(func() compressGeom {
		if st.readOverflow() != TabOverflowCompress {
			return compressGeom{}
		}
		snap := st.snapMemo.Get()
		ov := st.overflowSig.Get()
		so := st.stripOptions()
		hasLeading := st.readSearch() != nil
		hasAdd := st.hasAdd()
		hasTrailing := st.readTrailing().fn != nil
		availVP, availTab, measured := ov.CompressBudget(so, tabStripMetrics, hasLeading, hasAdd, hasTrailing)
		tabW := tabscore.CompressTabWidth(availTab, len(snap.list), so, tabStripMetrics, measured)
		return compressGeom{
			availViewportW: availVP,
			availTabW:      availTab,
			tabW:           tabW,
			measured:       measured,
		}
	})
}

func (st *tabsState) watchSelection() {
	// Seed layout from the cached selection. Only the watch below can tell
	// a resolved empty list from an Async still waiting for its first value.
	initSelSig := st.activeSelSigPeek()
	st.lastObservedSelSig = initSelSig
	initSnap := st.peekSnapshot()
	initResolved := st.selMemo.Peek()
	if initResolved.selected >= 0 {
		st.stripState.Index = initResolved.selected
	}
	st.stripState.ShownID = initResolved.id
	if len(initSnap.list) > 0 && initResolved.selected > 0 {
		st.stripState.Reveal = true
		st.scheduleRevealPass(true)
	}

	// Watch selection, items, and owner-signal swaps.
	type selWatchKey struct {
		selSig   *ui.Signal[string]
		rawSel   string
		resolved tabSelection
		snapGen  uint64
		count    int
	}
	prevSelSig := initSelSig
	prevSelectedIndex := st.stripState.Index
	readers.WatchSnapshot(func() selWatchKey {
		sig := st.activeSelSig()
		snap := st.snapMemo.Get()
		return selWatchKey{
			selSig:   sig,
			rawSel:   sig.Get(),
			resolved: st.selMemo.Get(),
			snapGen:  snap.gen,
			count:    len(snap.list),
		}
	}, func(next, prev selWatchKey) {
		if !st.alive {
			return
		}
		if next.selSig != prevSelSig {
			prevSelSig = next.selSig
			if next.selSig != st.lastObservedSelSig {
				st.lastObservedSelSig = next.selSig
				st.selOwnerGen++
			}
			st.drag.cancelByHostOrBlur(st, false)
		}
		snap := st.peekSnapshot()
		if len(snap.list) == 0 {
			// Compression unmounts the canvas before it can paint an empty list.
			st.plucked.dispose()
			st.overflow.ListWidth = 0
			st.scrollState.ScrollTo(0, 0)
			if readers.UntrackValue(st.readOverflow) == TabOverflowCompress {
				st.drag.dispose(st)
			}
		} else {
			st.drag.onItemsChanged(st, snap.list)
		}
		itemsChanged := next.snapGen != prev.snapGen
		if itemsChanged || next.selSig != prev.selSig || next.resolved.id != st.indicator.id {
			st.stopIndicator()
		}
		if next.selSig.Peek() != next.resolved.id {
			// Defer fallback selection normalization to the next frame's pre-layout
			// post queue so callers who set selectedID before updating items in the
			// same turn (e.g. selected.Set("39"); items.Set(new40Items)) never have
			// their newly selected ID clobbered before items update.
			st.scheduleSelectionNormalize()
		}
		if next.resolved.selected >= 0 {
			st.stripState.Index = next.resolved.selected
			// A later explicit selection supersedes a keyboard move's reveal,
			// even when the host has not applied the move yet.
			if next.rawSel == next.resolved.id && next.rawSel != prev.resolved.id && next.rawSel != st.stripState.RevealID {
				st.stripState.RevealID = ""
			}
		}
		st.reconcileRevealAndFocus(snap.list, next.resolved.selected, next.resolved.id, prevSelectedIndex, true, itemsChanged)
		prevSelectedIndex = st.stripState.Index
		st.plucked.markDirty(st)
	})
}

func (st *tabsState) watchEnvironment() {
	type envKey struct {
		hidden   bool
		active   bool
		inView   bool
		reduced  bool
		disabled bool
		variant  Variant
		hasSrch  bool
	}
	readers.WatchSnapshot(func() envKey {
		inV := true
		if st.stripInView != nil {
			inV = st.stripInView.Get()
		}
		return envKey{
			hidden:   st.c.WindowHidden().Get(),
			active:   st.c.WindowActive().Get(),
			inView:   inV,
			reduced:  st.reduced.Get(),
			disabled: st.isDisabled(),
			variant:  st.readVariant(),
			hasSrch:  st.readSearch() != nil,
		}
	}, func(next, prev envKey) {
		if !st.alive {
			return
		}
		if !next.hasSrch || next.disabled || next.hidden {
			st.search.reset()
		}
		st.stopIndicator()
		if next.hidden || !next.active || !next.inView || next.disabled || next.reduced {
			st.drag.handleCutoff(st)
			st.plucked.handleCutoff(st, next.hidden)
			return
		}
		if next.variant != prev.variant || next.hidden != prev.hidden || next.disabled != prev.disabled ||
			next.reduced != prev.reduced || next.active != prev.active || next.inView != prev.inView {
			if prev.variant != Plucked && next.variant == Plucked {
				st.plucked.seedReenter()
			}
			st.plucked.markDirty(st)
			if st.stripRow.Valid() {
				st.stripRow.Repaint()
			}
			if st.scrollEl.Valid() {
				st.scrollEl.Repaint()
			}
		}
	})

	// Watch scroll position changes so Plucked suppresses hover plucks under a stationary pointer
	// and overflow fades/seams repaint cleanly.
	ui.Watch(func() float32 {
		return st.scrollState.X()
	}, func(_, _ float32) {
		if !st.alive {
			return
		}
		st.stopIndicator()
		st.plucked.markDirty(st)
		if st.scrollEl.Valid() {
			st.scrollEl.Repaint()
		}
	})

	// Repaint strip & plucked when tokens or direction change.
	readers.WatchSnapshot(func() [2]any {
		return [2]any{st.tokens.Get(), st.dirReader.Get()}
	}, func(next, prev [2]any) {
		if !st.alive {
			return
		}
		if prev[1] != nil && next[1] != prev[1] {
			st.stripState.Reveal = true
			st.scheduleRevealPass(true)
		}
		st.stopIndicator()
		st.plucked.markDirty(st)
		if st.stripRow.Valid() {
			st.stripRow.Repaint()
		}
		if st.listEl.Valid() {
			st.listEl.Repaint()
		}
		if st.scrollEl.Valid() {
			st.scrollEl.Repaint()
		}
	})
}

type panelItemSnap struct {
	label      string
	content    func()
	contentVer uint64
}

func renderTabPanels(st *tabsState) {
	panels := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Shrink(1),
		s.Dynamic(func() s.Attr {
			if st.readFillContent() {
				return s.Of(s.Height(s.Fill), s.Grow(1))
			}
			return s.Attr{}
		}),
	)

	mountedRows := readers.MemoFunc(func() []string {
		snap := st.snapMemo.Get()
		if len(snap.rows) == 0 {
			return nil
		}
		if st.readMountActiveOnly() {
			sel := st.selMemo.Get()
			if sel.selected < 0 || sel.selected >= len(snap.rows) {
				return nil
			}
			return []string{snap.rows[sel.selected]}
		}
		return snap.rows
	}, slices.Equal)

	panels.Children(func() {
		ui.For(mountedRows.Get, func(key string) string { return key }, func(key string) {
			renderSinglePanel(st, key)
		})
	})
}

func renderSinglePanel(st *tabsState, key string) {
	id := st.peekSnapshot().rowID(key)
	itemMemo := readers.MemoFunc(func() panelItemSnap {
		snap := st.snapMemo.Get()
		if idx, ok := snap.byKey[key]; ok && idx >= 0 && idx < len(snap.list) {
			return panelItemSnap{
				label:      snap.list[idx].Label,
				content:    snap.list[idx].Content,
				contentVer: snap.contentVer[key],
			}
		}
		return panelItemSnap{}
	}, func(a, b panelItemSnap) bool {
		return a.label == b.label && a.contentVer == b.contentVer
	})

	panel := ui.Column().
		Role(ui.RoleRegion).
		Label(func() string { return itemMemo.Get().label }).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Shrink(1),
			s.Dynamic(func() s.Attr {
				if st.readFillContent() {
					return s.Of(s.Height(s.Fill), s.Grow(1))
				}
				return s.Attr{}
			}),
		)

	panel.Hidden(func() bool {
		sel := st.selMemo.Get()
		if sel.selected < 0 {
			return true
		}
		snap := st.snapMemo.Get()
		if sel.selected >= len(snap.rows) {
			return true
		}
		return snap.rows[sel.selected] != key
	})

	primaryForID := id != "" && key == "tab:"+id
	if primaryForID {
		if row := st.rowByID(id); row != nil && row.tab.Valid() {
			row.tab.Controls(panel)
		}
		st.panelElems[id] = panel
		ui.Watch(panel.FocusWithin, func(within, _ bool) {
			if !st.alive {
				return
			}
			if within {
				st.focusedPanelID = id
				st.prevFocusedPanID = ""
			} else {
				st.markPanelBlurred(id)
			}
		})
		ui.OnCleanup(func() {
			st.markPanelBlurred(id)
			if st.panelElems[id] == panel {
				delete(st.panelElems, id)
			}
		})
	}

	panel.Children(func() {
		ui.DynamicOn(func() uint64 {
			return itemMemo.Get().contentVer
		}, func(ver uint64) {
			if ver == 0 {
				return
			}
			if fn := itemMemo.Peek().content; fn != nil {
				fn()
			}
		})
	})
}
