package tabs

import (
	"math"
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
	// ID is a nonempty, unique, stable identifier for this tab and its panel subtree.
	ID string
	// Label is the display text rendered on the tab strip and in search results.
	Label string
	// Subtitle supplies optional secondary metadata displayed in the tab search
	// popover and tab tooltip; it does not affect tab strip width.
	Subtitle string
	// Icon optionally renders a leading vector icon beside Label.
	Icon *ui.SVG
	// Disabled prevents selecting, closing, or reordering this tab.
	Disabled bool
	// Closable reserves a close button when the tab layout allows one.
	Closable bool
	// Attention displays a host-owned notice indicator and accessible description.
	Attention string
	// Content builds the tab's panel subtree when the tab first mounts for its ID.
	Content func()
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
	// MaxTabWidth defaults to 260 DIP for scrolling and 220 DIP for compression
	// (200 DIP when compact). Compressed tabs have a minimum width of 32 DIP.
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
	OnSelect func(id string)
	// OnClose handles close intent by ID. When nil, strip close buttons are
	// disabled and search results omit them.
	OnClose func(string)
	// OnAdd handles new-tab intent; nil hides the built-in add button.
	OnAdd func()
	// OnReorder handles drag or keyboard reorder intent for id moved to toIndex; nil disables reordering.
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
	st.mountActiveOnly = o.MountActiveOnly
	st.compact = o.Compact
	if o.StripInset > 0 && o.StripInset <= math.MaxFloat32 {
		st.stripInset = o.StripInset
	}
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
		StripInset:  st.stripInset,
	}

	if selectedID != nil {
		st.selSig = selectedID
	} else {
		st.selSig = ui.NewSignal("").OwnedWrite()
	}
	st.snapMemo = newTabSnapshotMemo(st.readRaw, &st.latestContent)
	st.reduced = motion.Reduced()
}

func (st *tabsState) mount() ui.Element {
	st.pace = motion.PaceOf(motion.CadenceInteractive)
	st.fontGen = ui.NewSignal(0).OwnedWrite()
	// A window locale change already invalidates all native text layouts.
	readers.WatchString(st.c.Locale, func(_, _ string) {
		st.seenTextGen = st.textGeneration()
	})
	st.scrollState = ui.NewScrollState()
	st.overflowSig = ui.NewSignal(tabscore.OverflowState{}).OwnedWrite()
	st.tabRows = make(map[string]*tabRowRuntime)
	st.panelElems = make(map[string]ui.Element)
	if st.onReorder != nil {
		st.zIndexIDSig = ui.NewSignal("").OwnedWrite()
	}
	st.drag = newTabDragHost(st.onReorder != nil)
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
		st.bodyEl = ui.Element{}
		st.cancelRevealTimer()
		st.drag.dispose(st)
		st.plucked.dispose()
		st.search.dispose()
		clear(st.tabRows)
		clear(st.panelElems)
		st.latestContent = nil
	})

	st.bodyEl = body
	body.OnFocusLeave(func() {
		if !st.alive {
			return
		}
		if st.tabPresentAndEnabled(st.focusedTabID) {
			st.markTabBlurred(st.focusedTabID, true)
			st.prevFocusedTabID = ""
			st.prevFocusedTabVis = false
		}
		if id := st.focusedPanelID; id != "" && st.activeIDPeek() == id && st.tabPresentAndEnabled(id) {
			st.markPanelBlurred(id, true)
			st.prevFocusedPanID = ""
		}
		if st.tabPresentAndEnabled(st.stripState.CloseFocusID) {
			st.stripState.CloseFocusID = ""
		}
		if st.pendingFocusID != "" && st.c.FocusTakesText() {
			st.pendingFocusID = ""
			st.pendingFocusVis = false
		}
	})

	st.bindStripMemos()

	// Scoped Ctrl/Super+Shift+A shortcut for tab search (never steals text editor shortcuts).
	if st.searchOpts != nil && st.searchOpts.EnableShortcut {
		body.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyA || (k.Mods != ui.Ctrl|ui.Shift && k.Mods != ui.Super|ui.Shift) || st.c.FocusTakesText() {
				return false
			}
			return st.search.open(st)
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
		return ov.NeedsNavigation(st.stripOpts, tabStripMetrics, st.hasAdd, st.trailing != nil)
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

	type itemsSnap struct {
		rawSel   string
		resolved tabSelection
		snapGen  uint64
	}
	prevResolvedID := initResolved.id
	prevSnapGen := initSnap.gen
	prevSelectedIndex := st.stripState.Index
	prevEmpty := len(initSnap.list) == 0
	readers.WatchAny(func() any {
		snap := st.snapMemo.Get()
		return itemsSnap{
			rawSel:   st.selSig.Get(),
			resolved: *st.selMemo.Get(),
			snapGen:  snap.gen,
		}
	}, func(nextRaw, _ any) {
		if !st.alive {
			return
		}
		next := nextRaw.(itemsSnap)
		rawSel := next.rawSel
		resolved := next.resolved
		snapGen := next.snapGen
		snap := st.peekSnapshot()
		empty := len(snap.list) == 0
		if st.variant == Deck && st.searchOpts == nil && empty != prevEmpty && st.addEl.Valid() {
			st.addEl.Repaint()
		}
		prevEmpty = empty
		if empty {
			// Compression unmounts the canvas before it can paint an empty list.
			st.plucked.dispose()
			st.overflowState.ListWidth = 0
			st.scrollState.ScrollTo(0, 0)
			st.drag.dispose(st)
			st.stripState.Index = 0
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
		// A renamed neighbor can move an unchanged selection offscreen.
		// Respect deliberate paging away from the active tab.
		follow := itemsChanged && resolved.id == prevResolvedID && resolved.selected == prevSelectedIndex &&
			!st.drag.hasActiveWork(st) && !st.stripState.SuppressRevealOnce && st.selectedInView(resolved.id)
		st.reconcileRevealAndFocus(snap.list, resolved.selected, resolved.id, prevSelectedIndex, true, itemsChanged)
		if follow {
			st.stripState.Reveal = true
			st.scheduleRevealPass(true)
		}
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
		if st.drag.core.IsLifted() && st.drag.activeTick != 0 && st.drag.scrollRefreshTick != st.drag.activeTick {
			ticket := st.drag.activeTick
			st.drag.scrollRefreshTick = ticket
			st.c.Post(func() {
				if st.drag.scrollRefreshTick == ticket {
					st.drag.scrollRefreshTick = 0
				}
				if st.alive && ticket == st.drag.activeTick && st.drag.core.IsLifted() {
					st.drag.reprojectHeldDrag(st, false)
				}
			})
		}
	})

	// Repaint strip & plucked when tokens or direction change.
	type styleSnap struct {
		stamp uint64
		dir   ui.Direction
	}
	readers.WatchAny(func() any {
		return styleSnap{
			stamp: paintutil.TokenStamp(st.tokens.Get()),
			dir:   st.dirReader.Get(),
		}
	}, func(nextRaw, prevRaw any) {
		if !st.alive {
			return
		}
		next := nextRaw.(styleSnap)
		if prevRaw != nil {
			prev := prevRaw.(styleSnap)
			if next.dir != prev.dir {
				st.stripState.Reveal = true
				st.scheduleRevealPass(true)
			}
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

	// Keep the Controls target stable while mounting active content on demand.
	mountedRows := readers.MemoFunc(func() []string {
		return st.snapMemo.Get().rows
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

	inactive := func() bool {
		sel := st.selMemo.Get()
		if sel.selected < 0 {
			return true
		}
		snap := st.snapMemo.Get()
		if sel.selected >= len(snap.rows) {
			return true
		}
		return snap.rows[sel.selected] != key
	}
	panel.Hidden(inactive)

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
				st.markPanelBlurred(id, st.activeIDPeek() == id && st.tabPresentAndEnabled(id))
			}
		})
		ui.OnCleanup(func() {
			st.markPanelBlurred(id, false)
			if st.panelElems[id] == panel {
				delete(st.panelElems, id)
			}
		})
	}

	panel.Children(func() {
		ui.Show(func() bool {
			return itemMemo.Get().hasContent && (!st.mountActiveOnly || !inactive())
		}, func() {
			if fn := st.latestContent[key]; fn != nil {
				fn()
			}
		})
	})
}
