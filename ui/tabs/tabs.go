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
	"github.com/mira-lake/mila-ui/ui/prop"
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
// only the selected tab's Content. Content is read when a tab's panel first
// mounts for its ID, so keeping a tab ID preserves its mounted panel subtree
// across item metadata updates. Content must not start work or I/O merely by
// rendering.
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
// on the UI thread. Disable the tab bar via Element.Disabled on the returned
// root or an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Label overrides the tab list's accessible name.
	Label prop.Text
	// Variant selects the tab strip appearance.
	Variant Variant
	// Overflow selects horizontal scrolling (zero value) or dynamic uniform
	// width compression across tabs.
	Overflow TabOverflowMode
	// Search enables a leading tab search button and anchored popover when
	// non-nil. Leaving Search nil omits both trigger and keyboard shortcut.
	Search *TabSearchOptions
	// Accent overrides the selected indicator and active ink color when non-zero.
	Accent s.Color
	// MaxTabWidth defaults to 260 DIP; constrain it to the host slot for smaller containers.
	MaxTabWidth float32
	// MountActiveOnly builds only the currently selected tab's Content instead of
	// mounting inactive tabs as hidden native trees, preserving O(1) active-tab
	// mounting for heavy workspace or editor views.
	MountActiveOnly bool
	// Compact renders the strip at 36 DIP desktop chrome height with a flush bottom
	// hairline border, zero vertical gap before the panel body, compact tab and
	// close/add controls, and Caption typography.
	Compact bool
	// StripInset adds symmetric horizontal padding inside non-Compact, non-Deck
	// tab strip rows while keeping the strip's bottom hairline spanning
	// edge-to-edge (useful when aligning card-mounted tabs with card body
	// padding). Zero uses the variant's default inset; ignored when Compact is
	// true or Variant is Deck.
	StripInset float32
	// FillContent sizes the root and panels containers to fill their host pane
	// both horizontally and vertically.
	FillContent bool
	// Trailing renders optional host chrome controls at the trailing end of the
	// strip row (vertically centered, non-shrinking).
	Trailing func()
	// HideAddButton omits the built-in add control while keeping the strip
	// and its pages mounted. The button always requires OnAdd.
	HideAddButton bool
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

	dis         *tabsDisabled
	tokens      ui.Reader[*theme.Tokens]
	dirReader   ui.Reader[ui.Direction]
	reduced     ui.Reader[bool]
	pace        ui.Reader[motion.FramePace]
	stripInView ui.Reader[bool]

	label           prop.Text
	variant         Variant
	overflow        TabOverflowMode
	searchOpts      *TabSearchOptions
	accent          s.Color
	maxTabWidth     float32
	mountActiveOnly bool
	compact         bool
	stripInset      float32
	fillContent     bool
	trailing        func()
	hasAdd          bool
	stripOpts       tabscore.StripOptions
	selSig          *ui.Signal[string]

	onSelect  func(id string)
	onClose   func(string)
	onAdd     func()
	onReorder func(id string, toIndex int)

	snapMemo      ui.Reader[*tabSnapshot]
	latestContent map[string]func()
	readRaw       func() []Item
	itemsDyn      bool
	selMemo       ui.Reader[*tabSelection]
	scrollState   *ui.ScrollState

	overflowState     tabscore.OverflowState
	overflowSig       *ui.Signal[tabscore.OverflowState]
	measurePostQueued bool
	compressMemo      ui.Reader[*compressGeom]
	showNavMemo       *ui.Memo[bool]

	stripState        tabscore.StripState
	revealStop        func()
	revealNeedsLayout bool
	selNormPostQueued bool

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

func (st *tabsState) isDisabled() bool {
	return st.dis != nil && st.dis.Get()
}

func (st *tabsState) isDisabledPeek() bool {
	return st.dis != nil && st.dis.Peek()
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

func (st *tabsState) peekSelection() tabSelection {
	if sel := st.selMemo.Peek(); sel != nil {
		return *sel
	}
	return tabSelection{index: -1, selected: -1}
}

func (st *tabsState) activeIDPeek() string {
	return st.peekSelection().id
}

func (st *tabsState) selectedIndexPeek() int {
	return st.peekSelection().selected
}

func (st *tabsState) rowByID(id string) *tabRowRuntime {
	if id == "" || st.tabRows == nil {
		return nil
	}
	return st.tabRows[id]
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
		if live := st.selMemo.Peek(); live != nil && st.selSig.Peek() != live.id {
			st.selSig.Set(live.id)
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
	if !st.alive || st.isDisabledPeek() || st.dis.syncNow() || id == "" {
		return
	}
	ui.Flush()
	items := st.liveItemsPeek()
	idx := tabscore.IndexByID(tabItemList(items), id)
	if idx < 0 || items[idx].Disabled {
		return
	}
	prevIndex := st.stripState.Index
	changed := st.selSig.Peek() != id
	st.stripState.Index = idx
	if changed {
		if slide {
			st.startIndicator(id)
		}
		st.selSig.Set(id)
	}
	ui.Flush()
	if !changed {
		// Re-clicking an already-selected tab may still need reveal or search focus recovery.
		st.reconcileRevealAndFocus(st.liveItemsPeek(), idx, id, prevIndex, true, false)
	}
	if focusTab {
		if row := st.rowByID(id); row != nil && row.tab.Valid() && !st.isDisabledPeek() && !st.dis.syncNow() && !st.c.WindowHidden().Peek() {
			row.tab.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	if st.onSelect != nil {
		st.onSelect(id)
	}
	st.plucked.markDirty(st)
}

func (st *tabsState) closeByID(id string) {
	if !st.alive || st.onClose == nil || st.dis.syncNow() {
		return
	}
	ui.Flush()
	items := st.liveItemsPeek()
	if !tabscore.CanCloseTab(tabItemList(items), id, st.isDisabledPeek() || st.dis.syncNow(), st.onClose != nil) {
		return
	}
	focused := st.focusedTabID == id || st.tabFocused(id)
	st.stripState.RecordCloseFocus(id, focused)
	st.onClose(id)
	ui.Flush()
}

func (st *tabsState) reorderByID(id string, delta int) {
	if !st.alive || st.onReorder == nil || st.dis.syncNow() {
		return
	}
	ui.Flush()
	items := st.liveItemsPeek()
	to, ok := tabscore.ResolveKeyboardReorder(tabItemList(items), id, delta, st.isDisabledPeek() || st.dis.syncNow(), st.onReorder != nil)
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
	if st.stripRow.Valid() {
		st.stripRow.Repaint()
	}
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
			if st.alive && st.revealNeedsLayout && st.revealStop == nil && st.stripRow.Valid() {
				st.measureStrip(st.stripRow.LayoutBounds().W)
			}
		})
	})
}

func (st *tabsState) runRevealOnly() {
	if !st.alive || !st.stripState.Reveal {
		return
	}
	items := st.liveItemsPeek()
	sel := st.peekSelection()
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
	in.HasAdd = st.hasAdd
	in.RTL = st.dirReader.Peek() == ui.RightToLeft

	res := tabscore.ReconcileRevealAndFocus(&st.stripState, itemList, in)
	if res.ScrollDelta != 0 && st.scrollEl.Valid() && st.listEl.Valid() {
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
	st.label = o.Label
	st.variant = o.Variant
	st.overflow = o.Overflow
	st.searchOpts = o.Search
	st.accent = o.Accent
	st.maxTabWidth = o.MaxTabWidth
	st.mountActiveOnly = o.MountActiveOnly
	st.compact = o.Compact
	st.stripInset = o.StripInset
	st.fillContent = o.FillContent
	st.trailing = o.Trailing
	st.onSelect = o.OnSelect
	st.onClose = o.OnClose
	st.onAdd = o.OnAdd
	st.onReorder = o.OnReorder
	st.hasAdd = o.OnAdd != nil && !o.HideAddButton

	ov := tabscore.OverflowScroll
	if o.Overflow == TabOverflowCompress {
		ov = tabscore.OverflowCompress
	}
	st.stripOpts = tabscore.StripOptions{
		Variant:     toCoreVariant(o.Variant),
		Overflow:    ov,
		Compact:     o.Compact,
		MaxTabWidth: o.MaxTabWidth,
		StripInset:  o.StripInset,
	}

	if selectedID != nil {
		st.selSig = selectedID
	} else {
		st.selSig = ui.NewSignal("").OwnedWrite()
	}
	st.snapMemo = newTabSnapshotMemo(st.readRaw, &st.latestContent)
	st.reduced = motion.Reduced(false)
}

func (st *tabsState) mount() ui.Element {
	st.pace = motion.PaceOf(motion.CadenceInteractive)
	st.scrollState = ui.NewScrollState()
	st.overflowSig = ui.NewSignal(tabscore.OverflowState{}).OwnedWrite()
	st.tabRows = make(map[string]*tabRowRuntime)
	st.panelElems = make(map[string]ui.Element)
	st.zIndexIDSig = ui.NewSignal("").OwnedWrite()
	st.drag = newTabDragHost()
	st.search = newTabSearchHost()

	fillAttr := s.Attr{}
	if st.fillContent {
		fillAttr = s.Of(s.Height(s.Fill), s.Grow(1), s.MinHeight(0))
	}
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		fillAttr,
	)

	// Observe theme and effective disabled state on root without touching
	// root.Disabled, root.ObserveInput, or root.OnKey.
	st.tokens = paintutil.ObserveTheme(root)
	st.dis = newTabsDisabled(root)
	st.dirReader = mount.WatchDirection(st.c, root)

	gap := float32(theme.SpaceControl)
	if st.compact {
		gap = 0
	}
	var body ui.Element
	root.Children(func() {
		body = ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(gap),
			fillAttr,
		)
	})

	ui.OnCleanup(func() {
		st.alive = false
		st.cancelRevealTimer()
		st.drag.dispose(st)
		st.plucked.dispose()
		st.search.dispose()
		clear(st.tabRows)
		clear(st.panelElems)
		st.latestContent = nil
	})

	st.bindStripMemos()

	// Scoped Ctrl/Super+Shift+A shortcut for tab search (never steals text editor shortcuts).
	if st.searchOpts != nil && st.searchOpts.EnableShortcut {
		body.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyA || (k.Mods != ui.Ctrl|ui.Shift && k.Mods != ui.Super|ui.Shift) {
				return false
			}
			if st.c.FocusTakesText() || st.isDisabledPeek() || st.dis.syncNow() || st.c.WindowHidden().Peek() {
				return false
			}
			st.search.open(st)
			return true
		})
	}

	// Cancel active drag if any secondary button presses anywhere inside body.
	if st.onReorder != nil {
		body.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button != 0 && st.drag.core.PressID() != "" {
				st.drag.cancelByHostOrBlur(st, false)
			}
		})
	}

	// Mount strip and panels.
	body.Children(func() {
		st.mountStrip()
		if st.searchOpts != nil {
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
	st.selMemo = ui.NewMemoFunc(func() *tabSelection {
		snap := st.snapMemo.Get()
		rawSel := st.selSig.Get()
		idx, sel, _ := tabscore.ResolveInitialSelection(&st.stripState, tabItemList(snap.list), rawSel)
		id := ""
		if sel >= 0 && sel < len(snap.list) {
			id = snap.list[sel].ID
		}
		return &tabSelection{index: idx, selected: sel, id: id}
	}, func(a, b *tabSelection) bool {
		return *a == *b
	})

	// Overflow compression & navigation memos derived from committed strip measurements.
	st.showNavMemo = ui.NewMemo(func() bool {
		if st.overflow == TabOverflowCompress || st.variant == Deck {
			return false
		}
		snap := st.snapMemo.Get()
		if len(snap.list) == 0 {
			return false
		}
		ov := st.overflowSig.Get()
		return ov.NeedsNavigation(st.stripOpts, tabStripMetrics, st.hasAdd)
	})
	st.compressMemo = ui.NewMemoFunc(func() *compressGeom {
		if st.overflow != TabOverflowCompress {
			return &compressGeom{}
		}
		snap := st.snapMemo.Get()
		ov := st.overflowSig.Get()
		hasLeading := st.searchOpts != nil
		hasTrailing := st.trailing != nil
		availVP, availTab, measured := ov.CompressBudget(st.stripOpts, tabStripMetrics, hasLeading, st.hasAdd, hasTrailing)
		tabW := tabscore.CompressTabWidth(availTab, len(snap.list), st.stripOpts, tabStripMetrics, measured)
		return &compressGeom{
			availViewportW: availVP,
			availTabW:      availTab,
			tabW:           tabW,
			measured:       measured,
		}
	}, func(a, b *compressGeom) bool {
		return *a == *b
	})
}

func (st *tabsState) watchSelection() {
	// Seed layout from the cached selection. Only the watch below can tell
	// a resolved empty list from an Async still waiting for its first value.
	initSnap := st.peekSnapshot()
	initResolved := st.peekSelection()
	if initResolved.selected >= 0 {
		st.stripState.Index = initResolved.selected
	}
	st.stripState.ShownID = initResolved.id
	if len(initSnap.list) > 0 && initResolved.selected > 0 {
		st.stripState.Reveal = true
		st.scheduleRevealPass(true)
	}

	var (
		watchInit         bool
		lastRawSel        string
		lastResolved      tabSelection
		lastSnapGen       uint64
		lastCount         int
		prevResolvedID    = initResolved.id
		prevSnapGen       = initSnap.gen
		prevSelectedIndex = st.stripState.Index
		watchRev          uint64
	)
	readers.WatchUint64(func() uint64 {
		snap := st.snapMemo.Get()
		rawSel := st.selSig.Get()
		res := *st.selMemo.Get()
		count := len(snap.list)
		if !watchInit || rawSel != lastRawSel || res != lastResolved || snap.gen != lastSnapGen || count != lastCount {
			watchInit = true
			lastRawSel = rawSel
			lastResolved = res
			lastSnapGen = snap.gen
			lastCount = count
			watchRev++
		}
		return watchRev
	}, func(_, _ uint64) {
		if !st.alive {
			return
		}
		rawSel := lastRawSel
		resolved := lastResolved
		snapGen := lastSnapGen
		snap := st.peekSnapshot()
		if len(snap.list) == 0 {
			// Compression unmounts the canvas before it can paint an empty list.
			st.plucked.dispose()
			st.overflowState.ListWidth = 0
			st.scrollState.ScrollTo(0, 0)
			if st.overflow == TabOverflowCompress {
				st.drag.dispose(st)
			}
		} else {
			st.drag.onItemsChanged(st, snap.list)
		}
		itemsChanged := snapGen != prevSnapGen
		if itemsChanged || resolved.id != st.indicator.id {
			st.stopIndicator()
		}
		if st.selSig.Peek() != resolved.id {
			// Defer fallback selection normalization to the next frame's pre-layout
			// post queue so callers who set selectedID before updating items in the
			// same turn never have their newly selected ID clobbered before items update.
			st.scheduleSelectionNormalize()
		}
		if resolved.selected >= 0 {
			st.stripState.Index = resolved.selected
			// A later explicit selection supersedes a keyboard move's reveal,
			// even when the host has not applied the move yet.
			if rawSel == resolved.id && rawSel != prevResolvedID && rawSel != st.stripState.RevealID {
				st.stripState.RevealID = ""
			}
		}
		st.reconcileRevealAndFocus(snap.list, resolved.selected, resolved.id, prevSelectedIndex, true, itemsChanged)
		prevSelectedIndex = st.stripState.Index
		prevResolvedID = resolved.id
		prevSnapGen = snapGen
		st.plucked.markDirty(st)
	})
}

func (st *tabsState) watchEnvironment() {
	const (
		envHidden uint64 = 1 << iota
		envActive
		envInView
		envReduced
		envDisabled
	)
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if st.c.WindowHidden().Get() {
			bits |= envHidden
		}
		if st.c.WindowActive().Get() {
			bits |= envActive
		}
		if st.stripInView == nil || st.stripInView.Get() {
			bits |= envInView
		}
		if st.reduced.Get() {
			bits |= envReduced
		}
		if st.isDisabled() {
			bits |= envDisabled
		}
		return bits
	}, func(next, prev uint64) {
		if !st.alive {
			return
		}
		hidden := next&envHidden != 0
		active := next&envActive != 0
		inView := next&envInView != 0
		reduced := next&envReduced != 0
		disabled := next&envDisabled != 0

		if disabled || hidden {
			st.search.reset()
		}
		st.stopIndicator()
		if hidden || !active || !inView || disabled || reduced {
			st.drag.handleCutoff(st)
			st.plucked.handleCutoff(st, hidden, disabled)
			return
		}
		if next != prev && (next^prev) != envDisabled {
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
	var (
		styleInit bool
		lastStamp uint64
		lastDir   ui.Direction
		prevDir   ui.Direction
		hasPrev   bool
		styleRev  uint64
	)
	readers.WatchUint64(func() uint64 {
		stamp := paintutil.TokenStamp(st.tokens.Get())
		dir := st.dirReader.Get()
		if !styleInit || stamp != lastStamp || dir != lastDir {
			styleInit = true
			lastStamp = stamp
			lastDir = dir
			styleRev++
		}
		return styleRev
	}, func(_, _ uint64) {
		if !st.alive {
			return
		}
		dir := lastDir
		if hasPrev && dir != prevDir {
			st.stripState.Reveal = true
			st.scheduleRevealPass(true)
		}
		prevDir = dir
		hasPrev = true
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
	hasContent bool
}

func renderTabPanels(st *tabsState) {
	fillAttr := s.Attr{}
	if st.fillContent {
		fillAttr = s.Of(s.Height(s.Fill), s.Grow(1))
	}
	panels := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Shrink(1),
		fillAttr,
	)

	mountedRows := readers.MemoFunc(func() []string {
		snap := st.snapMemo.Get()
		if len(snap.rows) == 0 {
			return nil
		}
		if st.mountActiveOnly {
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
	itemMemo := ui.NewMemoFunc(func() *panelItemSnap {
		snap := st.snapMemo.Get()
		if idx, ok := snap.byKey[key]; ok && idx >= 0 && idx < len(snap.list) {
			has := idx < len(snap.hasContent) && snap.hasContent[idx]
			return &panelItemSnap{
				label:      snap.list[idx].Label,
				hasContent: has,
			}
		}
		return &panelItemSnap{}
	}, func(a, b *panelItemSnap) bool {
		return a.label == b.label && a.hasContent == b.hasContent
	})

	fillAttr := s.Attr{}
	if st.fillContent {
		fillAttr = s.Of(s.Height(s.Fill), s.Grow(1))
	}
	panel := ui.Column().
		Role(ui.RoleRegion).
		Label(func() string { return itemMemo.Get().label }).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Shrink(1),
			fillAttr,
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
		ui.Show(func() bool {
			return itemMemo.Get().hasContent
		}, func() {
			if fn := st.latestContent[key]; fn != nil {
				fn()
			}
		})
	})
}
