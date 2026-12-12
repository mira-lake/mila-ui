package tabs

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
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

type tabRowRuntime struct {
	key              string
	id               string
	shell            ui.Element
	tab              ui.Element
	layout           *ui.Memo[tabscore.TabItemLayout]
	animX            *ui.Animated
	animY            *ui.Animated
	hoveredSig       *ui.Signal[bool]
	pressedSig       *ui.Signal[bool]
	tabHovered       bool
	shellHovered     bool
	pressed          bool
	pressCanceled    bool
	suppressFocusVis bool
}

type tabsState struct {
	c     *ui.Context
	alive bool

	root            ui.Element
	stripRow        ui.Element
	scrollEl        ui.Element
	listEl          ui.Element
	pluckedCanvas   ui.Element
	addEl           ui.Element
	trailingEl      ui.Element
	searchTriggerEl ui.Element

	probe       *disabledProbe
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
	initOverflow        TabOverflowMode
	readSearch          func() *TabSearchOptions
	searchDyn           bool
	readAccent          func() s.Color
	readMaxTabWidth     func() float32
	readMountActiveOnly func() bool
	mountActiveDyn      bool
	initMountActive     bool
	readCompact         func() bool
	compactDyn          bool
	initCompact         bool
	readStripInset      func() float32
	readFillContent     func() bool
	readTrailing        func() funcSlot
	trailingDyn         bool
	initTrailing        funcSlot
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
	snapMemo    *ui.Memo[tabSnapshot]
	readRaw     func() []Item
	itemsDyn    bool
	selMemo     *ui.Memo[tabSelection]
	scrollState *ui.ScrollState

	overflow          tabscore.OverflowState
	overflowSig       *ui.Signal[tabscore.OverflowState]
	measurePostQueued bool
	compressMemo      *ui.Memo[compressGeom]
	showNavMemo       *ui.Memo[bool]

	stripState         tabscore.StripState
	revealStop         func()
	revealNeedsLayout  bool
	revealPostQueued   bool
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
	if sig := ui.Untrack(st.readSelSig); sig != nil {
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
		if raw := ui.Untrack(st.readRaw); len(raw) > 0 {
			return raw
		}
		if st.itemsDyn {
			return nil
		}
	}
	return st.snapMemo.Peek().list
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
	return ui.Untrack(st.stripOptions)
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
	focused := st.focusedTabID == id
	if !focused {
		if row := st.rowByID(id); row != nil && row.tab.Valid() {
			focused = ui.Untrack(row.tab.Focused)
		}
	}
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
	if waitLayout {
		st.revealNeedsLayout = true
		if st.stripRow.Valid() {
			st.stripRow.Repaint()
		}
		return
	}
	st.revealNeedsLayout = false
	st.cancelRevealTimer()
	st.revealStop = st.c.After(0, func() {
		st.revealStop = nil
		st.runRevealOnly()
	})
}

func (st *tabsState) runRevealOnly() {
	if !st.alive {
		return
	}
	st.revealNeedsLayout = false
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

	retainedListFocus := false
	hadListFocus := false
	hadPanelFocus := false
	if allowFocusRecovery {
		for _, it := range items {
			if it.Disabled {
				continue
			}
			if row := st.rowByID(it.ID); row != nil && row.tab.Valid() && ui.Untrack(row.tab.Focused) {
				retainedListFocus = true
				break
			}
		}
		lostFocusedTab := false
		if st.focusedTabID != "" {
			idx := tabscore.IndexByID(itemList, st.focusedTabID)
			lostFocusedTab = idx < 0 || items[idx].Disabled
		}
		if !lostFocusedTab && st.prevFocusedTabID != "" {
			idx := tabscore.IndexByID(itemList, st.prevFocusedTabID)
			lostFocusedTab = idx < 0 || items[idx].Disabled
		}
		hadListFocus = lostFocusedTab || retainedListFocus
		hadPanelFocus = st.focusedPanelID != "" || st.prevFocusedPanID != ""
		if !hadPanelFocus && st.stripState.ShownID != "" {
			if pel, ok := st.panelElems[st.stripState.ShownID]; ok && pel.Valid() && ui.Untrack(pel.FocusWithin) {
				hadPanelFocus = true
			}
		}
	}

	searchFocusID := ""
	if allowFocusRecovery {
		searchFocusID = st.search.core.TakeFocusSelectedID()
	}

	res := tabscore.ReconcileRevealAndFocus(&st.stripState, itemList, tabscore.ReconcileInput{
		Selected:              selected,
		SelectedID:            selectedID,
		PreviousIndex:         previousIndex,
		HasRevealTarget:       hasRevealTarget,
		Viewport:              viewport,
		TargetBounds:          targetBounds,
		SearchFocusSelectedID: searchFocusID,
		StripDisabled:         st.isDisabledPeek(),
		WindowHidden:          st.c.WindowHidden().Peek(),
		HasAdd:                ui.Untrack(st.hasAdd),
		HadListFocus:          hadListFocus,
		RetainedListFocus:     retainedListFocus,
		HadPanelFocus:         hadPanelFocus,
		RTL:                   st.dirReader.Peek() == ui.RightToLeft,
	})

	if res.ScrollDelta != 0 && st.scrollEl.Valid() {
		sx := ui.Untrack(st.scrollState.X)
		mx := ui.Untrack(st.scrollState.MaxX)
		next := max(float32(0), sx+res.ScrollDelta)
		if mx > 0 && next > mx {
			next = mx
		}
		st.scrollState.ScrollTo(next, 0)
	}
	if res.ScheduleFrame {
		st.scheduleRevealPass(waitLayout)
	}
	if allowFocusRecovery {
		switch res.FocusTarget {
		case tabscore.FocusSelectedTab:
			if selectedID != "" {
				if row := st.rowByID(selectedID); row != nil && row.tab.Valid() {
					// Recovering focus after a pointer close of a non-keyboard-focused tab
					// must not falsely trigger a keyboard-focus pluck on the already-selected tab.
					if !st.focusedTabVis && !st.prevFocusedTabVis {
						row.suppressFocusVis = true
					}
					row.tab.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}
		case tabscore.FocusAddButton:
			if st.addEl.Valid() {
				st.addEl.Focus(ui.FocusOptions{PreventScroll: true})
			}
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
	c := ui.Current()
	readLabel, _, _ := stringOpt(o.Label, o.LabelFunc)
	readVariant, variantDyn, initVariant := variantOpt(o.Variant, o.VariantFunc)
	readOverflow, overflowDyn, initOverflow := overflowOpt(o.Overflow, o.OverflowFunc)
	readSearch, searchDyn, _ := searchOpt(o.Search, o.SearchFunc)
	readAccent, _, _ := colorOpt(o.Accent, o.AccentFunc)
	readMaxTabW, _, _ := float32Opt(o.MaxTabWidth, o.MaxTabWidthFunc)
	readMountActive, mountActiveDyn, initMountActive := boolOpt(o.MountActiveOnly, o.MountActiveOnlyFunc)
	readCompact, compactDyn, initCompact := boolOpt(o.Compact, o.CompactFunc)
	readStripInset, _, _ := float32Opt(o.StripInset, o.StripInsetFunc)
	readFillContent, _, _ := boolOpt(o.FillContent, o.FillContentFunc)
	readTrailing, trailingDyn, initTrailing := funcOpt(o.Trailing, o.TrailingFunc)
	readHideAdd, _, _ := boolOpt(o.HideAddButton, o.HideAddButtonFunc)
	readOwnDis, ownDisDyn, initOwnDis := boolOpt(o.Disabled, o.DisabledFunc)
	readSelSig, _, _ := signalPtrOpt(selectedID, o.SelectedIDFunc)
	snapMemo, readRaw, itemsDyn := newTabSnapshotMemo(items)

	st := &tabsState{
		c:                   c,
		alive:               true,
		reduced:             combineReduce(o.ReduceMotion, o.ReduceMotionFunc),
		pace:                motion.PaceOf(motion.CadenceInteractive),
		readLabel:           readLabel,
		readVariant:         readVariant,
		variantDyn:          variantDyn,
		initVariant:         initVariant,
		readOverflow:        readOverflow,
		overflowDyn:         overflowDyn,
		initOverflow:        initOverflow,
		readSearch:          readSearch,
		searchDyn:           searchDyn,
		readAccent:          readAccent,
		readMaxTabWidth:     readMaxTabW,
		readMountActiveOnly: readMountActive,
		mountActiveDyn:      mountActiveDyn,
		initMountActive:     initMountActive,
		readCompact:         readCompact,
		compactDyn:          compactDyn,
		initCompact:         initCompact,
		readStripInset:      readStripInset,
		readFillContent:     readFillContent,
		readTrailing:        readTrailing,
		trailingDyn:         trailingDyn,
		initTrailing:        initTrailing,
		readHideAdd:         readHideAdd,
		readOwnDisabled:     readOwnDis,
		ownDisabledDyn:      ownDisDyn,
		initOwnDisabled:     initOwnDis,
		readSelSig:          readSelSig,
		onSelect:            o.OnSelect,
		onClose:             o.OnClose,
		onAdd:               o.OnAdd,
		onReorder:           o.OnReorder,
		fallbackSel:         ui.NewSignal("").OwnedWrite(),
		snapMemo:            snapMemo,
		readRaw:             readRaw,
		itemsDyn:            itemsDyn,
		scrollState:         ui.NewScrollState(),
		overflowSig:         ui.NewSignal(tabscore.OverflowState{}).OwnedWrite(),
		tabRows:             make(map[string]*tabRowRuntime),
		panelElems:          make(map[string]ui.Element),
		zIndexIDSig:         ui.NewSignal("").OwnedWrite(),
		drag:                newTabDragHost(),
		search:              newTabSearchHost(),
	}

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
	st.root = root

	st.probe = attachDisabledProbe(root, ui.Element{}, nil, func(dis bool) bool {
		return dis && (st.search.openSig.Peek() || st.drag.hasActiveWork())
	}, func(dis bool) {
		if !st.alive {
			return
		}
		if dis {
			st.search.reset()
			st.drag.handleCutoff(st)
		}
	})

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
		if ownDisDyn {
			body.Disabled(readOwnDis)
		} else if initOwnDis {
			body.Disabled(true)
		}
	})
	st.probe.attachSentinel(body)
	st.tokens = st.probe.Tokens()
	st.dirReader = watchElementDirection(c, body)

	ui.OnCleanup(func() {
		st.alive = false
		st.cancelRevealTimer()
		st.drag.dispose(st)
		st.plucked.dispose()
		st.search.dispose()
		clear(st.tabRows)
		clear(st.panelElems)
	})

	// Reactive selection resolution against live items.
	st.selMemo = ui.NewMemo(func() tabSelection {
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
	st.compressMemo = ui.NewMemo(func() compressGeom {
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

	// Scoped Ctrl/Super+Shift+A shortcut for tab search (never steals text editor shortcuts).
	body.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyA || (k.Mods != ui.Ctrl|ui.Shift && k.Mods != ui.Super|ui.Shift) {
			return false
		}
		if st.c.FocusTakesText() || st.isDisabledPeek() || st.probe.IsDisabledSync() || st.c.WindowHidden().Peek() {
			return false
		}
		so := ui.Untrack(st.readSearch)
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
		buildTabStrip(st)
		if st.searchDyn {
			ui.Show(func() bool { return st.readSearch() != nil }, func() {
				mountTabSearchPopover(st)
			})
		} else if ui.Untrack(st.readSearch) != nil {
			mountTabSearchPopover(st)
		}
		renderTabPanels(st)
	})

	// Initial selection normalization posted before Frame 1 layout/paint (zero OwnedWrites).
	initSelSig := st.activeSelSigPeek()
	st.lastObservedSelSig = initSelSig
	initRaw := initSelSig.Peek()
	initSnap := st.snapMemo.Peek()
	initResolved := st.selMemo.Peek()
	if initResolved.selected >= 0 {
		st.stripState.Index = initResolved.selected
	}
	st.stripState.ShownID = initResolved.id
	if initRaw != initResolved.id {
		st.scheduleSelectionNormalize()
	}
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
	ui.Watch(func() selWatchKey {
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
		snap := st.snapMemo.Peek()
		if len(snap.list) == 0 {
			st.overflow.ListWidth = 0
			st.scrollState.ScrollTo(0, 0)
			if ui.Untrack(st.readOverflow) == TabOverflowCompress {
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
		}
		st.reconcileRevealAndFocus(snap.list, next.resolved.selected, next.resolved.id, prevSelectedIndex, true, itemsChanged)
		prevSelectedIndex = st.stripState.Index
		st.plucked.markDirty(st)
	})

	// Watch window visibility, activity, strip InView, ReduceMotion, disabled, variant, search availability.
	type envKey struct {
		hidden   bool
		active   bool
		inView   bool
		reduced  bool
		disabled bool
		variant  Variant
		hasSrch  bool
	}
	ui.Watch(func() envKey {
		inV := true
		if st.stripInView != nil {
			inV = st.stripInView.Get()
		}
		return envKey{
			hidden:   c.WindowHidden().Get(),
			active:   c.WindowActive().Get(),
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
	ui.Watch(func() [2]any {
		return [2]any{st.tokens.Get(), st.dirReader.Get()}
	}, func(_, _ [2]any) {
		if !st.alive {
			return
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

	return root
}

func buildTabStrip(st *tabsState) {
	stripRow := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Gap(theme.SpaceMicro),
		s.Dynamic(func() s.Attr {
			tok := st.tokens.Get()
			v := st.readVariant()
			compact := st.readCompact()
			inset := st.readStripInset()
			so := st.stripOptions()
			minH := tabscore.StripMinHeight(so)
			align := s.Center
			if v == Plucked {
				align = s.Start
			}
			base := s.Of(s.MinHeight(minH), s.Align(align))
			if v == Plucked {
				if compact {
					return s.Of(base, s.Height(minH), s.Padding(0, theme.SpaceTight), s.BorderWidth(0), s.Background(s.Transparent), s.Radius(0))
				}
				pad := s.Padding(0)
				if inset > 0 {
					pad = s.Padding(0, inset)
				}
				return s.Of(base, pad, s.BorderWidth(0), s.Background(s.Transparent), s.Radius(0))
			}
			if compact {
				seam := tok.Border.Hairline
				if tok.Mode == theme.AppearanceLight {
					seam = tok.Border.Subtle
				}
				bg := s.Transparent
				if v == Deck {
					bg = tok.Surface.Inset
				}
				return s.Of(
					base,
					s.Height(36),
					s.BorderColor(seam),
					s.BorderWidth(0, 0, 1, 0),
					s.Background(bg),
					s.Padding(0, theme.SpaceTight),
					s.Radius(0),
				)
			}
			if v == Deck {
				return s.Of(
					base,
					tok.InsetStyle(),
					s.Radius(theme.OuterRadius(tok.Radius.Control, 3)),
					s.Padding(0),
				)
			}
			pad := s.Padding(0)
			if inset > 0 {
				pad = s.Padding(0, inset)
			}
			return s.Of(
				base,
				s.BorderColor(tok.Border.Subtle),
				s.BorderWidth(0, 0, 1, 0),
				s.Background(s.Transparent),
				s.Radius(0),
				pad,
			)
		}),
	)
	st.stripRow = stripRow
	st.stripInView = stripRow.InView(ui.InViewOptions{})

	stripRow.OnPointerMove(func(x, y float32) {
		st.plucked.onStripPointerMove(st, x, y)
	})
	stripRow.ObserveInput(func(ev ui.InputEvent) {
		st.plucked.onStripObserveInput(st, ev)
	})
	stripRow.OnHover(func(h bool) {
		st.plucked.onStripHover(st, h)
	})

	wrapPluckedSlot := func(fn func()) {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				if st.readVariant() != Plucked {
					return s.Attr{}
				}
				return s.Height(tabscore.RowHeight(st.stripOptions()))
			}),
		).Children(fn)
	}

	hasLeadingMemo := ui.NewMemo(func() bool { return st.readSearch() != nil })
	hasScrollMemo := ui.NewMemo(func() bool {
		if st.readOverflow() != TabOverflowCompress {
			return true
		}
		return len(st.snapMemo.Get().list) > 0
	})
	isCompressMemo := ui.NewMemo(func() bool { return st.readOverflow() == TabOverflowCompress })

	stripRow.Children(func() {
		// Leading tab search trigger.
		ui.Show(hasLeadingMemo, func() {
			wrapPluckedSlot(func() {
				renderTabSearchTrigger(st)
			})
		})

		// Backward scroll arrow (non-deck scroll overflow).
		ui.Show(st.showNavMemo, func() {
			wrapPluckedSlot(func() {
				renderTabScrollButton(st, false)
			})
		})

		// Horizontal scroll viewport containing the tab list.
		ui.Show(hasScrollMemo, func() {
			scrollView := ui.Box().Style(
				s.Overflow(s.ScrollX),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					if st.readOverflow() == TabOverflowCompress {
						cg := st.compressMemo.Get()
						if cg.measured {
							return s.Of(s.Grow(0), s.Shrink(1), s.MaxWidth(cg.availViewportW))
						}
						return s.Of(s.Grow(0), s.Shrink(1))
					}
					return s.Of(s.Grow(1), s.Shrink(1))
				}),
			).Role(ui.RoleScroll).TrackScroll(st.scrollState)

			st.scrollEl = scrollView
			ui.OnCleanup(func() {
				if st.scrollEl == scrollView {
					st.scrollEl = ui.Element{}
				}
			})

			applyScrollbars := func(ov TabOverflowMode, v Variant) {
				if !scrollView.Valid() {
					return
				}
				show := ov != TabOverflowCompress && v == Deck
				scrollView.Scrollbars(show)
			}
			applyScrollbars(ui.Untrack(st.readOverflow), ui.Untrack(st.readVariant))
			if st.overflowDyn || st.variantDyn {
				ui.Watch(func() [2]uint8 {
					return [2]uint8{uint8(st.readOverflow()), uint8(st.readVariant())}
				}, func(next, _ [2]uint8) {
					applyScrollbars(TabOverflowMode(next[0]), Variant(next[1]))
				})
			}

			scrollView.ObserveInput(func(ev ui.InputEvent) {
				st.drag.observeViewportInput(st, ev)
			})

			scrollView.Children(func() {
				labelFn := func() string {
					if l := st.readLabel(); l != "" {
						return l
					}
					return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsLabel", nil)
				}
				list := ui.Row().Role(ui.RoleTabList).Label(labelFn).Style(
					s.NoShrink(true),
					s.Gap(theme.SpaceMicro),
					s.Dynamic(func() s.Attr {
						v := st.readVariant()
						compact := st.readCompact()
						switch v {
						case Deck:
							if compact {
								return s.Of(s.Align(s.Center), s.Padding(2, 0))
							}
							return s.Of(s.Align(s.Center), s.Padding(3))
						case Plucked:
							return s.Of(s.Align(s.Start), s.Padding(0, 0, tabscore.PluckedSwingRoom(compact), 0))
						default:
							return s.Of(s.Align(s.Center), s.Padding(0))
						}
					}),
				)
				st.listEl = list
				ui.OnCleanup(func() {
					if st.listEl == list {
						st.listEl = ui.Element{}
					}
				})

				attachDragWellPaint(st, list)
				st.attachIndicator(list)

				// Keyboard navigation, Escape drag cancel, Delete close, Alt+Shift+Arrow reorder.
				list.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						return st.drag.onEscape(st)
					}
					if st.isDisabledPeek() {
						return false
					}
					ui.Flush()
					items := st.liveItemsPeek()
					if len(items) == 0 {
						return false
					}
					focusedIdx := -1
					for i, it := range items {
						if row := st.rowByID(it.ID); row != nil && row.tab.Valid() && ui.Untrack(row.tab.Focused) {
							focusedIdx = i
							break
						}
					}
					if focusedIdx < 0 {
						return false
					}
					focusedID := items[focusedIdx].ID

					if k.Mods == 0 && k.Key == ui.KeyDelete {
						if st.onClose != nil && !items[focusedIdx].Disabled && items[focusedIdx].Closable {
							st.closeByID(focusedID)
							return true
						}
						return false
					}
					if k.Mods == ui.Alt|ui.Shift && (k.Key == ui.KeyLeft || k.Key == ui.KeyRight) {
						if st.onReorder != nil && !items[focusedIdx].Disabled {
							rtl := st.dirReader.Peek() == ui.RightToLeft
							leftStep, rightStep := tabscore.KeyboardReorderSteps(rtl)
							delta := rightStep
							if k.Key == ui.KeyLeft {
								delta = leftStep
							}
							st.reorderByID(focusedID, delta)
							return true
						}
						return false
					}
					if k.Mods != 0 {
						return false
					}

					rtl := st.dirReader.Peek() == ui.RightToLeft
					choose := func(start, step int) bool {
						n := len(items)
						i := start
						for range n {
							i = (i%n + n) % n
							if !items[i].Disabled {
								st.selectTab(items[i].ID, true, true)
								return true
							}
							i += step
						}
						return false
					}
					switch k.Key {
					case ui.KeyRight:
						if rtl {
							return choose(focusedIdx-1, -1)
						}
						return choose(focusedIdx+1, 1)
					case ui.KeyLeft:
						if rtl {
							return choose(focusedIdx+1, 1)
						}
						return choose(focusedIdx-1, -1)
					case ui.KeyDown:
						return choose(focusedIdx+1, 1)
					case ui.KeyUp:
						return choose(focusedIdx-1, -1)
					case ui.KeyHome:
						return choose(0, 1)
					case ui.KeyEnd:
						return choose(len(items)-1, -1)
					default:
						return false
					}
				})

				rowRefs := ui.NewMemoFunc(func() []tabRowRef {
					return st.snapMemo.Get().rows
				}, slices.Equal)

				list.Children(func() {
					ui.For(rowRefs, func(r tabRowRef) string { return r.key }, func(ref tabRowRef) {
						renderTabRow(st, ref)
					})
				})

				st.pluckedCanvas = attachPluckedCanvas(st, list)
				ui.OnCleanup(func() {
					st.pluckedCanvas = ui.Element{}
				})
			})

			attachTabOverflowPaint(st, scrollView)
		})

		// Forward scroll arrow (non-deck scroll overflow).
		ui.Show(st.showNavMemo, func() {
			wrapPluckedSlot(func() {
				renderTabScrollButton(st, true)
			})
		})

		if st.onAdd != nil {
			ui.Show(st.hasAdd, func() {
				wrapPluckedSlot(func() { renderTabAddButton(st) })
			})
		}

		// Flexible spacer in compress mode so trailing slot docks at far end.
		ui.Show(isCompressMemo, func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0))
		})

		// Optional trailing host chrome slot.
		renderTrailing := func(slot funcSlot) {
			if slot.fn == nil {
				st.trailingEl = ui.Element{}
				return
			}
			tr := ui.Row().Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Gap(theme.SpaceMicro),
				s.Dynamic(func() s.Attr {
					if st.readVariant() != Plucked {
						return s.Attr{}
					}
					return s.Height(tabscore.RowHeight(st.stripOptions()))
				}),
			)
			st.trailingEl = tr
			ui.OnCleanup(func() {
				if st.trailingEl == tr {
					st.trailingEl = ui.Element{}
				}
			})
			tr.Children(slot.fn)
		}
		if st.trailingDyn {
			ui.DynamicOn(func() uint64 {
				return st.readTrailing().gen
			}, func(_ uint64) {
				renderTrailing(ui.Untrack(st.readTrailing))
			})
		} else if st.initTrailing.fn != nil {
			renderTrailing(st.initTrailing)
		}
	})

	// Measurement & Plucked seam paint probe on stripRow (never sets signals synchronously inside Draw).
	stripRow.Draw(func(p *ui.Painter, r ui.Rect) {
		if !st.alive {
			return
		}
		so := st.peekStripOptions()
		variant := ui.Untrack(st.readVariant)
		compact := ui.Untrack(st.readCompact)
		if variant == Plucked {
			rowH := tabscore.RowHeight(so)
			if r.W > 0 && r.H > rowH {
				tok := resolvePaintTokens(st.tokens.Peek(), p.Theme())
				seamCol := resolveColor(p.Theme(), pluckedSeamColor(compact, *tok))
				p.Fill(ui.Rect{X: r.X, Y: r.Y + rowH, W: r.W, H: theme.BorderWidthBase}, seamCol, 0)
			}
		}

		m := tabscore.OverflowState{Width: r.W}
		if st.scrollEl.Valid() {
			m.ViewportWidth = st.scrollEl.LayoutBounds().W
		}
		if st.listEl.Valid() {
			m.ListWidth = st.listEl.LayoutBounds().W
		}
		if ui.Untrack(st.readSearch) != nil && st.searchTriggerEl.Valid() {
			if lw := st.searchTriggerEl.LayoutBounds().W; lw > 0 {
				m.LeadingWidth = lw + tabscore.LeadingMarginH(compact)
			}
		}
		if st.addEl.Valid() && ui.Untrack(st.hasAdd) {
			if aw := st.addEl.LayoutBounds().W; aw > 0 {
				m.AddWidth = aw + tabscore.AddMarginH(so.Variant)
			}
		}
		if ui.Untrack(st.readTrailing).fn != nil && st.trailingEl.Valid() {
			if tw := st.trailingEl.LayoutBounds().W; tw > 0 {
				m.TrailingWidth = tw
			}
		}
		changed, vpChanged := st.overflow.UpdateMeasurements(m)
		if vpChanged {
			st.stripState.Reveal = true
		}
		if st.stripState.Reveal && m.ViewportWidth > 0 && m.ListWidth <= m.ViewportWidth+0.5 {
			// Nothing overflows the horizontal viewport, so no scroll reveal is needed.
			st.stripState.Reveal = false
			st.stripState.RevealID = ""
			st.revealNeedsLayout = false
		}
		if changed && !st.measurePostQueued {
			st.measurePostQueued = true
			st.c.Post(func() {
				st.measurePostQueued = false
				if !st.alive {
					return
				}
				st.overflowSig.Set(st.overflow)
				if st.stripState.Reveal {
					st.runRevealOnly()
				}
			})
		} else if st.stripState.Reveal && st.revealNeedsLayout && !st.revealPostQueued {
			st.revealPostQueued = true
			st.c.Post(func() {
				st.revealPostQueued = false
				if st.alive && st.stripState.Reveal {
					st.runRevealOnly()
				}
			})
		}
	})
}

func renderTabAddButton(st *tabsState) {
	labelFn := func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsAdd", nil)
	}
	mountAdd := func(compact bool) {
		addSize := button.Small
		divH := float32(16)
		if compact {
			addSize = button.Compact
			divH = 14
		}
		btn := button.IconButton(labelFn, icons.Plus(), button.Style{
			Variant:      button.Quiet,
			Size:         addSize,
			DisabledFunc: st.isDisabled,
			ReduceMotion: true,
		})
		btn.Style(s.Dynamic(func() s.Attr {
			if st.readVariant() == Deck {
				if st.dirReader.Get() == ui.RightToLeft {
					return s.Margin(0, 0, 0, 4)
				}
				return s.Margin(0, 4, 0, 0)
			}
			return s.Margin(0, 4)
		}))
		applyFocusRing := func(v Variant) {
			if !btn.Valid() {
				return
			}
			if v != Deck {
				btn.FocusRingOffset(-2)
			} else {
				btn.FocusRingOffset(st.tokens.Peek().Focus.Offset)
			}
		}
		applyFocusRing(ui.Untrack(st.readVariant))
		if st.variantDyn {
			ui.Watch(st.readVariant, func(next, _ Variant) {
				applyFocusRing(next)
			})
		}

		btn.Draw(func(p *ui.Painter, r ui.Rect) {
			if !st.alive || ui.Untrack(st.readVariant) != Deck {
				return
			}
			if len(st.liveItemsPeek()) == 0 && ui.Untrack(st.readSearch) == nil {
				return
			}
			rtl := st.dirReader.Peek() == ui.RightToLeft
			if line, ok := tabscore.DeckAddDividerRect(toCoreRect(r), theme.SpaceMicro, divH, rtl); ok {
				tok := resolvePaintTokens(st.tokens.Peek(), p.Theme())
				divCol := resolveColor(p.Theme(), tok.Border.Subtle)
				p.Fill(fromCoreRect(line), divCol, .5)
			}
		})

		guard := attachPressReleaseGuard(btn, st.probe, st.isDisabledPeek)
		btn.OnClick(func() {
			if !guard.AllowClick() {
				return
			}
			if st.addEl == btn && ui.Untrack(st.hasAdd) {
				st.onAdd()
			}
		})

		st.addEl = btn
		ui.OnCleanup(func() {
			if st.addEl == btn {
				st.addEl = ui.Element{}
			}
		})
	}

	if st.compactDyn {
		ui.DynamicOn(st.readCompact, mountAdd)
	} else {
		mountAdd(st.initCompact)
	}
}

func renderTabRow(st *tabsState, ref tabRowRef) {
	itemMemo := ui.NewMemoFunc(func() Item {
		snap := st.snapMemo.Get()
		if idx, ok := snap.byKey[ref.key]; ok && idx >= 0 && idx < len(snap.list) {
			return snap.list[idx]
		}
		return Item{ID: ref.id}
	}, func(a, b Item) bool {
		return a.ID == b.ID &&
			a.Label == b.Label &&
			a.Subtitle == b.Subtitle &&
			a.Icon == b.Icon &&
			a.Disabled == b.Disabled &&
			a.Closable == b.Closable &&
			a.Attention == b.Attention
	})

	id := ref.id
	isSelectedMemo := ui.NewMemo(func() bool {
		sel := st.selMemo.Get()
		return sel.selected >= 0 && id != "" && sel.id == id && !itemMemo.Get().Disabled
	})
	isDisMemo := ui.NewMemo(func() bool {
		return itemMemo.Get().Disabled || st.isDisabled()
	})
	layoutMemo := ui.NewMemo(func() tabscore.TabItemLayout {
		it := itemMemo.Get()
		on := isSelectedMemo.Get()
		so := st.stripOptions()
		ov := st.overflowSig.Get()
		count := len(st.snapMemo.Get().list)
		so.MaxTabWidth = ov.CappedScrollMaxTabWidth(so, tabStripMetrics, count, st.hasAdd())
		tabW := st.compressMemo.Get().tabW
		return tabscore.ResolveTabLayout(so, tabStripMetrics, it.Closable, on, tabW)
	})
	isReorderableMemo := ui.NewMemo(func() bool {
		if st.onReorder == nil || st.isDisabled() || st.c.WindowHidden().Get() {
			return false
		}
		return len(st.snapMemo.Get().list) > 1 && !itemMemo.Get().Disabled
	})

	animX := ui.NewAnimated(0, tabNeighborSpring)
	animY := ui.NewAnimated(0, tabSettleSpring)
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	pressedSig := ui.NewSignal(false).OwnedWrite()
	clippedSig := ui.NewSignal(false).OwnedWrite()
	clippedState := false
	clippedPostQueued := false

	row := &tabRowRuntime{
		key:        ref.key,
		layout:     layoutMemo,
		id:         id,
		animX:      animX,
		animY:      animY,
		hoveredSig: hoveredSig,
		pressedSig: pressedSig,
	}

	syncHover := func() {
		comb := row.tabHovered || row.shellHovered
		if hoveredSig.Peek() != comb {
			hoveredSig.Set(comb)
		}
		if ui.Untrack(st.readVariant) == Deck && st.listEl.Valid() {
			st.listEl.Repaint()
		}
	}

	shell := ui.Box().Style(
		s.NoShrink(true),
		ui.LivePose(ui.AnimatedPose{X: animX, Y: animY}),
		s.Dynamic(func() s.Attr {
			if st.drag.activeIDSig.Get() == id {
				return s.ZIndex(10)
			}
			if st.zIndexIDSig.Get() == id {
				return s.ZIndex(5)
			}
			return s.ZIndex(0)
		}),
	)
	row.shell = shell
	shell.OnHover(func(h bool) {
		row.shellHovered = h
		syncHover()
	})

	// Paint Deck inactive divider on the visual left neighbor shell.
	shell.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !st.alive || ui.Untrack(st.readVariant) != Deck {
			return
		}
		items := st.liveItemsPeek()
		n := len(items)
		if n < 2 {
			return
		}
		myIdx := tabscore.IndexByID(tabItemList(items), id)
		if myIdx < 0 {
			return
		}
		dragFrom, dragTo := st.drag.activeIdx, st.drag.targetIdx
		sel := st.selMemo.Peek()
		rtl := st.dirReader.Peek() == ui.RightToLeft

		for k := 0; k+1 < n; k++ {
			leftIdx, rightIdx, ok := tabscore.DeckDividerPair(k, n, dragFrom, dragTo)
			if !ok || leftIdx != myIdx {
				continue
			}
			rightRow := st.rowByID(items[rightIdx].ID)
			leftDis := items[leftIdx].Disabled || st.isDisabledPeek()
			rightDis := items[rightIdx].Disabled || st.isDisabledPeek()
			leftHov := row.tabHovered || row.shellHovered
			rightHov := rightRow != nil && (rightRow.tabHovered || rightRow.shellHovered)
			if !tabscore.ShouldDrawDeckDivider(leftIdx, rightIdx, sel.selected, sel.index, leftDis, leftHov, rightDis, rightHov) {
				return
			}
			if line, ok := tabscore.DeckTabDividerRect(toCoreRect(r), theme.SpaceMicro, rtl); ok {
				tok := resolvePaintTokens(st.tokens.Peek(), p.Theme())
				divCol := resolveColor(p.Theme(), tok.Border.Subtle)
				p.Fill(fromCoreRect(line), divCol, .5)
			}
			return
		}
	})

	shell.Children(func() {
		tipMemo := ui.NewMemo(func() string {
			it := itemMemo.Get()
			lay := layoutMemo.Get()
			force := !lay.ShowLabel || clippedSig.Get()
			return tabscore.TooltipText(it.Label, it.Subtitle, it.Attention, force)
		})

		tab := ui.Box().
			Role(ui.RoleTab).
			Focusable().
			DimDisabled(false).
			Label(func() string { return itemMemo.Get().Label }).
			Description(func() string { return itemMemo.Get().Attention }).
			Checked(isSelectedMemo).
			TabStop(!isDisMemo.Peek() && isSelectedMemo.Peek()).
			Disabled(func() bool { return itemMemo.Get().Disabled })
		nativeTipOnFocusSig := ui.NewSignal(false).OwnedWrite()
		focusTipDismissedSig := ui.NewSignal(false).OwnedWrite()
		ui.TooltipBase(tab, tipMemo.Get, func(tip ui.Element) {
			tip.Label(tipMemo.Get).Hidden(func() bool { return tipMemo.Get() == "" })
		})
		showFallbackTipMemo := ui.NewMemo(func() bool {
			return tab.FocusVisible() &&
				!isDisMemo.Get() &&
				!st.c.WindowHidden().Get() &&
				!st.search.openSig.Get() &&
				tipMemo.Get() != "" &&
				!nativeTipOnFocusSig.Get() &&
				!focusTipDismissedSig.Get()
		})
		ui.Show(showFallbackTipMemo, func() {
			ui.AttachTo(tab, ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 6}, func(tip ui.Element) {
				tip.Role(ui.RoleTooltip).
					Label(tipMemo.Get).
					IgnoreInput(true).
					PassThrough(true).
					Style(
						s.Padding(4, 8),
						s.BorderWidth(theme.BorderWidthBase),
						s.Dynamic(func() s.Attr {
							tok := st.tokens.Get()
							return s.Of(
								s.Radius(tok.Radius.Small),
								s.Background(tok.Surface.Overlay),
								s.BorderColor(tok.Border.Subtle),
							)
						}),
					).
					Children(func() {
						ui.Text(tipMemo.Get).Style(
							s.Dynamic(func() s.Attr {
								tok := st.tokens.Get()
								return s.Of(
									s.FontSize(tok.Typography.Caption),
									s.TextColor(tok.Text.Primary),
								)
							}),
						)
					})
			})
		})
		tab.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 && showFallbackTipMemo.Peek() {
				focusTipDismissedSig.Set(true)
				return true
			}
			return false
		})
		tab.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && showFallbackTipMemo.Peek() {
				focusTipDismissedSig.Set(true)
			}
		})
		row.tab = tab

		ui.Watch(func() bool {
			return !isDisMemo.Get() && isSelectedMemo.Get()
		}, func(next, _ bool) {
			if tab.Valid() {
				tab.TabStop(next)
			}
		})

		// Configure native focus ring and variant-specific inset offset.
		applyTabFocusRing := func(tok *theme.Tokens, v Variant) {
			if !tab.Valid() || tok == nil {
				return
			}
			tok.ConfigureFocusRing(tab, false)
			switch v {
			case Deck:
				tab.FocusRingOffset(-tok.Focus.Width - 2)
			case Plucked:
				tab.FocusRingOffset(-tok.Focus.Width - 1)
			default:
				tab.FocusRingOffset(-tok.Focus.Width - 3)
			}
		}
		applyTabFocusRing(st.tokens.Peek(), ui.Untrack(st.readVariant))
		ui.Watch(func() struct {
			tok *theme.Tokens
			v   Variant
		} {
			return struct {
				tok *theme.Tokens
				v   Variant
			}{st.tokens.Get(), st.readVariant()}
		}, func(next, _ struct {
			tok *theme.Tokens
			v   Variant
		}) {
			applyTabFocusRing(next.tok, next.v)
		})

		// Expose Alt+Shift+Left/Right accessibility shortcut hints when reorderable.
		if st.onReorder != nil {
			tab.KeyShortcuts(ui.Alt|ui.Shift, ui.KeyLeft).KeyShortcuts(ui.Alt|ui.Shift, ui.KeyRight)
		}

		// Tab styling: layout, typography, surface face, variant chrome, and dragged card look.
		tab.Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := st.tokens.Get()
				v := st.readVariant()
				compact := st.readCompact()
				compress := st.readOverflow() == TabOverflowCompress
				lay := layoutMemo.Get()
				on := isSelectedMemo.Get()
				dis := isDisMemo.Get()
				hov := !dis && hoveredSig.Get()
				prs := !dis && pressedSig.Get()
				draggingThis := st.drag.activeIDSig.Get() == id
				rtl := st.dirReader.Get() == ui.RightToLeft
				accent := resolveColor(tok.Native, st.readAccent())
				mark := tabMark(*tok, accent)
				if dis {
					mark = tok.Disabled.Icon
				}
				so := st.stripOptions()
				h := tabscore.RowHeight(so)

				var attrs [17]s.Attr
				n := 0
				attrs[n] = s.Height(h)
				n++
				attrs[n] = s.Gap(lay.Gap)
				n++
				attrs[n] = s.MaxWidth(lay.MaxWidth)
				n++
				attrs[n] = s.FontSize(tabFontSize(*tok, compact))
				n++
				if compress {
					attrs[n] = s.Width(st.compressMemo.Get().tabW)
					n++
					if !lay.ShowLabel {
						attrs[n] = s.Justify(s.Center)
						n++
					}
				}
				if lay.ShowClose && rtl {
					attrs[n] = s.Padding(0, lay.SidePad, 0, lay.ClosePad)
					n++
				} else if lay.ShowClose {
					attrs[n] = s.Padding(0, lay.ClosePad, 0, lay.SidePad)
					n++
				} else {
					attrs[n] = s.Padding(0, lay.SidePad, 0, lay.SidePad)
					n++
				}

				if draggingThis {
					attrs[n] = s.Cursor(s.CursorGrabbing)
					n++
				} else if isReorderableMemo.Get() && !dis {
					attrs[n] = s.Cursor(s.CursorPointer)
					n++
				}

				attrs[n] = tabSurfaceAttr(v, *tok, accent, on, hov, prs, dis)
				n++
				attrs[n] = tabVariantChromeAttr(v, *tok, accent, on, hov, prs, dis)
				n++
				if !dis {
					// Native :disabled cascade ensures ancestor Disabled renders
					// muted visuals on the same frame without posting a second frame.
					attrs[n] = s.Disabled(s.Of(
						tabSurfaceAttr(v, *tok, accent, on, false, false, true),
						tabVariantChromeAttr(v, *tok, accent, on, false, false, true),
						s.Cursor(s.CursorDefault),
					))
					n++
				}
				if draggingThis {
					attrs[n] = styleDraggedTabAttr(v, *tok, accent, mark)
					n++
				}
				return s.Of(attrs[:n]...)
			}),
		)

		// Paint bottom underline (Line/Card) and compressed Attention corner dot.
		tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !st.alive {
				return
			}
			v := ui.Untrack(st.readVariant)
			mark := st.markColor(p, p.Disabled() || isDisMemo.Peek())
			lay := layoutMemo.Peek()
			on := isSelectedMemo.Peek()
			if (v == Line || v == Card) && on && st.drag.activeIDSig.Peek() != id && st.indicator.id != id {
				p.Fill(indicatorRect(r, lay.UnderlineInset), mark, 1)
			}
			it := itemMemo.Peek()
			if !lay.ShowLabel && it.Attention != "" {
				rtl := st.dirReader.Peek() == ui.RightToLeft
				if dot, ok := tabscore.AttentionDotRect(toCoreRect(r), rtl); ok {
					p.Fill(fromCoreRect(dot), mark, dot.W/2)
				}
			}
		})

		// Interaction hooks: hover, focus, press-guard, drag, click.
		tab.OnHover(func(h bool) {
			row.tabHovered = h
			syncHover()
			st.plucked.onTabHover(st, h)
		})
		tab.OnFocus(func(f bool) {
			if f {
				nativeTipOnFocusSig.Set(tipMemo.Peek() != "")
				focusTipDismissedSig.Set(false)
				st.focusedTabID = id
				st.focusedTabVis = ui.Untrack(tab.FocusVisible) && !row.suppressFocusVis
				st.prevFocusedTabID = ""
				st.prevFocusedTabVis = false
			} else {
				nativeTipOnFocusSig.Set(false)
				focusTipDismissedSig.Set(false)
				row.suppressFocusVis = false
				st.markTabBlurred(id)
				if st.drag.core.PressID() == id {
					st.drag.cancelByHostOrBlur(st, true)
				}
			}
			st.plucked.markDirty(st)
		})

		rowDisPeek := func() bool {
			return itemMemo.Peek().Disabled || st.isDisabledPeek()
		}
		var guard *pressReleaseGuard
		if st.onReorder != nil {
			guard = attachTabPressReleaseGuard(tab, st.probe, rowDisPeek, st.currentSelOwnerGen)
			tab.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button == 0 && !rowDisPeek() {
						row.pressed = true
						row.pressCanceled = false
						if !pressedSig.Peek() {
							pressedSig.Set(true)
						}
						st.plucked.markDirty(st)
					}
				case ui.PointerRelease:
					if ev.Button == 0 {
						row.pressed = false
						if pressedSig.Peek() {
							pressedSig.Set(false)
						}
						st.plucked.markDirty(st)
					}
				case ui.PointerCancel:
					row.pressed = false
					row.pressCanceled = true
					if pressedSig.Peek() {
						pressedSig.Set(false)
					}
					st.plucked.markDirty(st)
				}
				st.drag.onTabPointer(st, id, ev)
			})
		} else {
			guard = attachPressReleaseGuardNoPointer(tab, st.probe, rowDisPeek, st.currentSelOwnerGen, func(down, canceled bool) {
				if down && !rowDisPeek() {
					row.pressed = true
					row.pressCanceled = false
					if !pressedSig.Peek() {
						pressedSig.Set(true)
					}
				} else {
					row.pressed = false
					if canceled {
						row.pressCanceled = true
					}
					if pressedSig.Peek() {
						pressedSig.Set(false)
					}
				}
				st.plucked.markDirty(st)
			})
		}
		tab.OnClick(func() {
			if !guard.AllowClick() {
				return
			}
			if st.drag.consumeClickSuppressed(st, id) {
				return
			}
			st.selectTab(id, false, true)
		})

		// Tab content children: icon/first-rune, label (with clipped probe), attention bullet, close spacer.
		tab.Children(func() {
			showLabelMemo := ui.NewMemo(func() bool { return layoutMemo.Get().ShowLabel })

			// Leading icon when present (both full and icon-only compressed modes).
			ui.DynamicOn(func() *ui.SVG { return itemMemo.Get().Icon }, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						if st.readVariant() == Deck && isSelectedMemo.Get() && !isDisMemo.Get() {
							tok := st.tokens.Get()
							return s.Of(
								s.TextColor(tabMark(*tok, resolveColor(tok.Native, st.readAccent()))),
								s.Disabled(s.TextColor(tok.Disabled.Text)),
							)
						}
						return s.Attr{}
					}),
				).AccessHidden(true)
			})

			// Text-only fallback rune when compressed below label threshold without an icon.
			showFallbackRune := ui.NewMemo(func() bool {
				return !showLabelMemo.Get() && itemMemo.Get().Icon == nil
			})
			ui.Show(showFallbackRune, func() {
				ui.Box().Style(
					s.MinWidth(theme.IconSmall),
					s.NoShrink(true),
					s.Align(s.Center),
					s.Justify(s.Center),
				).AccessHidden(true).Children(func() {
					ui.Text(func() string {
						return tabscore.FirstVisibleRune(itemMemo.Get().Label)
					}).Style(s.SingleLine(true), s.NoShrink(true)).AccessHidden(true)
				})
			})

			// Full label + clipped-width tooltip probe + inline attention dot.
			ui.Show(showLabelMemo, func() {
				labelEl := ui.Text(func() string { return itemMemo.Get().Label }).Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						if st.readOverflow() == TabOverflowCompress {
							return s.Of(s.Grow(1), s.Ellipsis("…"))
						}
						return s.Ellipsis("…")
					}),
				)
				labelEl.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if !st.alive {
						return
					}
					it := itemMemo.Peek()
					clipped := false
					if it.Subtitle == "" && it.Attention == "" && r.W > 0 {
						tok := resolvePaintTokens(st.tokens.Peek(), p.Theme())
						font := tok.Typography.UIFont
						if pt := p.Theme(); pt != nil && pt.Font != "" {
							font = pt.Font
						}
						weight := s.Medium
						if isSelectedMemo.Peek() {
							weight = s.Semibold
						}
						size := tabFontSize(*tok, ui.Untrack(st.readCompact))
						shaped := st.c.ShapeText(it.Label, s.Of(s.Font(font), s.FontSize(size), s.FontWeight(weight)), 0)
						if shaped != nil {
							clipped = shaped.Width > r.W+0.5
						}
					}
					if clipped != clippedState {
						clippedState = clipped
						if !clippedPostQueued {
							clippedPostQueued = true
							st.c.Post(func() {
								clippedPostQueued = false
								if st.alive && clippedSig.Peek() != clippedState {
									clippedSig.Set(clippedState)
								}
							})
						}
					}
				})

				ui.Show(func() bool { return itemMemo.Get().Attention != "" }, func() {
					ui.Text("\u2022").Style(
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := st.tokens.Get()
							if isDisMemo.Get() {
								return s.TextColor(tok.Disabled.Icon)
							}
							return s.Of(
								s.TextColor(tabMark(*tok, resolveColor(tok.Native, st.readAccent()))),
								s.Disabled(s.TextColor(tok.Disabled.Icon)),
							)
						}),
					).AccessHidden(true)
				})
			})

			// Reserve exact horizontal space for the sibling close button so labels
			// ellipsize before the × without colliding.
			ui.Show(func() bool { return layoutMemo.Get().ShowClose }, func() {
				ui.Box().Style(
					s.NoShrink(true),
					s.Height(1),
					s.Dynamic(func() s.Attr {
						return s.Width(toButtonSize(layoutMemo.Get().CloseSize).Height())
					}),
				).AccessHidden(true)
			})
		})

		// Sibling close button inside shell so RoleTab never prunes RoleButton
		// from the accessibility tree, and toggling visibility never remounts tab.
		showCloseMemo := ui.NewMemo(func() bool { return layoutMemo.Get().ShowClose })
		ui.Show(showCloseMemo, func() {
			closeSizeMemo := ui.NewMemo(func() button.Size {
				return toButtonSize(layoutMemo.Get().CloseSize)
			})
			ui.DynamicOn(closeSizeMemo.Get, func(ctrlSize button.Size) {
				closeLabelFn := func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsClose", map[string]any{"label": itemMemo.Get().Label})
				}
				closeDisFn := func() bool {
					return st.onClose == nil || isDisMemo.Get()
				}
				closeBtn := button.IconButton(closeLabelFn, icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         ctrlSize,
					DisabledFunc: closeDisFn,
					ReduceMotion: true,
				}).TabStop(false).KeepFocus()

				closeBtn.Style(
					s.Position(s.Absolute),
					s.Dynamic(func() s.Attr {
						lay := layoutMemo.Get()
						tabH := tabscore.RowHeight(st.stripOptions())
						topOff := max(float32(0), (tabH-ctrlSize.Height())/2)
						return s.Of(s.Top(topOff), s.InsetEnd(lay.ClosePad))
					}),
				)
				closeGuard := attachPressReleaseGuard(closeBtn, st.probe, func() bool {
					return ui.Untrack(closeDisFn)
				})
				closeBtn.OnClick(func() {
					if !closeGuard.AllowClick() {
						return
					}
					st.closeByID(id)
				})
			})
		})
	})

	if id != "" {
		st.tabRows[id] = row
		ui.OnCleanup(func() {
			st.markTabBlurred(id)
			if st.tabRows[id] == row {
				delete(st.tabRows, id)
			}
		})
	}
}

type panelItemSnap struct {
	item       Item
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

	mountedRows := ui.NewMemoFunc(func() []tabRowRef {
		snap := st.snapMemo.Get()
		if len(snap.rows) == 0 {
			return nil
		}
		if st.readMountActiveOnly() {
			sel := st.selMemo.Get()
			if sel.selected < 0 || sel.selected >= len(snap.rows) {
				return nil
			}
			return []tabRowRef{snap.rows[sel.selected]}
		}
		return snap.rows
	}, slices.Equal)

	panels.Children(func() {
		ui.For(mountedRows, func(r tabRowRef) string { return r.key }, func(ref tabRowRef) {
			renderSinglePanel(st, ref)
		})
	})
}

func renderSinglePanel(st *tabsState, ref tabRowRef) {
	id := ref.id
	key := ref.key
	itemMemo := ui.NewMemoFunc(func() panelItemSnap {
		snap := st.snapMemo.Get()
		if idx, ok := snap.byKey[key]; ok && idx >= 0 && idx < len(snap.list) {
			return panelItemSnap{
				item:       snap.list[idx],
				contentVer: snap.contentVer[key],
			}
		}
		return panelItemSnap{item: Item{ID: id}}
	}, func(a, b panelItemSnap) bool {
		return a.item.ID == b.item.ID &&
			a.item.Label == b.item.Label &&
			a.contentVer == b.contentVer
	})

	panel := ui.Column().
		Role(ui.RoleRegion).
		Label(func() string { return itemMemo.Get().item.Label }).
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
		return snap.rows[sel.selected].key != key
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
			if fn := itemMemo.Peek().item.Content; fn != nil {
				fn()
			}
		})
	})
}

func tabFontSize(tok theme.Tokens, compact bool) float32 {
	if compact {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

func tabSurfaceAttr(v Variant, tok theme.Tokens, accent s.Color, on, hovered, pressed, disabled bool) s.Attr {
	var bg s.Color
	var ink s.Color
	weight := s.Medium

	if !on {
		ink = tok.Text.Muted
		if hovered || pressed {
			ink = tok.Text.Primary
		}
		if v == Plucked {
			bg = s.Transparent
		} else {
			switch {
			case pressed:
				bg = tok.Surface.Pressed
			case hovered:
				bg = tok.Surface.Hover
			default:
				bg = s.Transparent
			}
		}
	} else {
		ink = tok.Selection.Text
		if accent.A != 0 {
			ink = accent
		}
		weight = s.Semibold
		switch {
		case v == Plucked:
			bg = s.Transparent
		case v == Line && tok.Traits.FlatRestingSurfaces:
			switch {
			case pressed:
				bg = tok.Surface.Pressed
			case hovered:
				bg = tok.Surface.Hover
			default:
				bg = s.Transparent
			}
		case pressed:
			bg = tok.Selection.SurfacePressed
		case hovered:
			bg = tok.Selection.SurfaceHover
		case tok.Traits.FlatRestingSurfaces:
			bg = tok.Selection.Surface
		case v != Line:
			bg = tok.Surface.Raised
		default:
			bg = s.Transparent
		}
	}
	if disabled {
		ink = tok.Disabled.Text
	}
	return s.Of(s.Background(bg), s.TextColor(ink), s.FontWeight(weight))
}

func tabVariantChromeAttr(v Variant, tok theme.Tokens, accent s.Color, on, hovered, pressed, disabled bool) s.Attr {
	radius := tok.Radius.Control
	switch v {
	case Deck:
		edge := s.Transparent
		shadow := s.Shadow(s.BoxShadow{})
		switch {
		case on:
			edge = selectedTabEdge(tok, accent)
			shadow = tok.Shadow.Subtle.Attr()
		case pressed:
			edge = tok.Action.GhostBorderPressed
		case hovered && tok.Traits.StrongBorders:
			edge = tok.Action.GhostBorderHover
		}
		return s.Of(
			s.Radius(radius),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(edge),
			shadow,
		)
	case Plucked:
		return s.Of(
			s.Radius(radius, radius, 0, 0),
			s.BorderWidth(0),
			s.Shadow(s.BoxShadow{}),
		)
	case Card:
		edge := tok.Border.Control
		if disabled {
			edge = tok.Disabled.Border
		} else if on {
			edge = selectedTabEdge(tok, accent)
		}
		return s.Of(
			s.Radius(radius, radius, 0, 0),
			s.BorderColor(edge),
			s.BorderWidth(1, 1, 0, 1),
			s.Shadow(s.BoxShadow{}),
		)
	default: // Line
		return s.Of(
			s.Radius(radius, radius, 0, 0),
			s.BorderWidth(0),
			s.Shadow(s.BoxShadow{}),
		)
	}
}

func tabMark(tok theme.Tokens, accent s.Color) s.Color {
	resolved := resolveColor(tok.Native, accent)
	if resolved.A != 0 {
		return resolved
	}
	return tok.Selection.Mark
}

func selectedTabEdge(tok theme.Tokens, accent s.Color) s.Color {
	resolved := resolveColor(tok.Native, accent)
	if resolved.A != 0 {
		return tok.ToneFromSeed(resolved).Border
	}
	if tok.Traits.StrongBorders {
		return tok.Selection.Border
	}
	return tok.Border.Base
}
