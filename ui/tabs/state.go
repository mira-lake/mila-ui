package tabs

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tabSelection struct {
	index    int
	selected int
	id       string
}

type compressGeom struct {
	availViewportW float32
	tabW           float32
	measured       bool
}

type tabsState struct {
	c     *ui.Context
	alive bool

	fontGen         *ui.Signal[int]
	seenTextGen     int
	fontPostQueued  bool
	bodyEl          ui.Element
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
	pressedRowID      string
	pendingFocusID    string
	pendingFocusVis   bool

	tabRows     map[string]*tabRowRuntime
	panelElems  map[string]ui.Element
	zIndexIDSig *ui.Signal[string]

	indicator tabIndicator
	drag      tabDragHost
	plucked   tabsPluckedHost
	search    tabSearchHost
}

func (st *tabsState) textGeneration() int {
	if sys := st.c.TextSystem(); sys != nil {
		// Both counters increase monotonically. Generation also imports
		// pending registrations before FontGeneration counts them.
		return int(sys.Generation() + sys.FontGeneration())
	}
	return 0
}

func (st *tabsState) isDisabled() bool {
	return st.dis != nil && st.dis.Get()
}

// Flushing input bindings may synchronously unmount the strip.
func (st *tabsState) inputEnabled() bool {
	if !st.alive {
		return false
	}
	return !st.dis.syncNow() && st.alive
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
		// A suspended memo still exposes its previous selection through Peek.
		var live *tabSelection
		if ui.IsPending(func() { live = st.selMemo.Get() }) {
			return
		}
		if live != nil && st.selSig.Peek() != live.id {
			st.selSig.Set(live.id)
		}
	})
}

func (st *tabsState) handleBodyFocusLeave() {
	if !st.alive || (st.bodyEl.Valid() && ui.Untrack(st.bodyEl.FocusWithin)) {
		return
	}
	if ui.Untrack(st.c.Root().FocusWithin) || st.c.FocusInOverlay() {
		st.pendingFocusID = ""
		st.pendingFocusVis = false
		st.stripState.CloseFocusID = ""
	}
}

func (st *tabsState) markTabBlurred(id string, voluntary bool) {
	if st.focusedTabID == id {
		if !voluntary {
			st.prevFocusedTabID = id
			st.prevFocusedTabVis = st.focusedTabVis
			st.scheduleTabFocusCleanup()
		}
		st.focusedTabID = ""
		st.focusedTabVis = false
	}
	if voluntary && st.stripState.CloseFocusID == id {
		st.stripState.CloseFocusID = ""
	}
}

func (st *tabsState) scheduleTabFocusCleanup() {
	if st.clearTabFocPost || !st.alive {
		return
	}
	st.clearTabFocPost = true
	st.c.Post(func() {
		st.clearTabFocPost = false
		if !st.alive {
			return
		}
		st.prevFocusedTabID = ""
		st.prevFocusedTabVis = false
		st.prevFocusedPanID = ""
		st.pendingFocusID = ""
		st.pendingFocusVis = false
		// Several focus changes can share this post. Keep an outstanding
		// close only for a focused tab or a removal awaiting reconciliation.
		id := st.stripState.CloseFocusID
		if id != "" && st.c.WindowActive().Peek() && st.focusedTabID != id && !st.tabFocused(id) {
			if _, present := st.peekSnapshot().byID[id]; present {
				st.stripState.CloseFocusID = ""
			}
		}
	})
}

func (st *tabsState) markPanelBlurred(id string, voluntary bool) {
	if st.focusedPanelID == id {
		if !voluntary {
			st.prevFocusedPanID = id
			st.scheduleTabFocusCleanup()
		}
		st.focusedPanelID = ""
	}
}

func (st *tabsState) selectTab(id string, focusTab, focusVisible, slide bool) {
	if id == "" || !st.inputEnabled() {
		return
	}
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
	if !st.alive {
		return
	}
	if !changed {
		st.stripState.Reveal = true
		// Re-clicking an already-selected tab may still need reveal or search focus recovery.
		st.reconcileRevealAndFocus(st.peekSnapshot().list, idx, id, prevIndex, true, false)
	}
	if focusTab {
		if row := st.rowByID(id); row != nil && row.tab.Valid() && !st.isDisabledPeek() && !st.c.WindowHidden().Peek() {
			row.suppressFocusVis = false
			row.tab.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: focusVisible})
			if st.focusedTabID == id {
				st.focusedTabVis = ui.Untrack(row.tab.FocusVisible)
			}
		}
	} else if st.focusedTabID == id {
		if row := st.rowByID(id); row != nil && row.tab.Valid() {
			st.focusedTabVis = ui.Untrack(row.tab.FocusVisible) && !row.suppressFocusVis
		}
	}
	if st.alive && st.onSelect != nil {
		st.onSelect(id)
	}
	st.plucked.markDirty(st)
}

func (st *tabsState) closeByID(id string) {
	if st.onClose == nil || !st.inputEnabled() {
		return
	}
	items := st.liveItemsPeek()
	if !tabscore.CanCloseTab(tabItemList(items), id, false, true) {
		return
	}
	focused := st.focusedTabID == id || st.tabFocused(id)
	st.stripState.RecordCloseFocus(id, focused)
	st.onClose(id)
	// A pointer close preserves external focus, so there may be no blur.
	if st.alive && !focused && st.stripState.CloseFocusID == id {
		st.scheduleTabFocusCleanup()
	}
}

func (st *tabsState) reorderByID(id string, delta int) {
	if st.onReorder == nil || !st.inputEnabled() {
		return
	}
	items := st.liveItemsPeek()
	to, ok := tabscore.ResolveKeyboardReorder(tabItemList(items), id, delta, false, true)
	if !ok {
		return
	}
	// The selection watcher reveals the tab when its index actually changes.
	st.onReorder(id, to)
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

func (st *tabsState) selectedInView(id string) bool {
	row := st.rowByID(id)
	if row == nil || !row.tab.Valid() || !st.scrollEl.Valid() {
		return false
	}
	box, vp := row.tab.LayoutBounds(), st.scrollEl.LayoutBounds()
	return box.W > 0 && box.X >= vp.X-0.5 && box.X+box.W <= vp.X+vp.W+0.5
}

func (st *tabsState) runRevealOnly() {
	if !st.alive || !st.stripState.Reveal {
		return
	}
	items := st.peekSnapshot().list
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
	var savedCloseFocus string
	if allowFocusRecovery {
		st.collectFocus(st.peekSnapshot(), &in)
	} else {
		savedCloseFocus = st.stripState.CloseFocusID
	}
	in.StripDisabled = st.isDisabledPeek()
	in.WindowHidden = st.c.WindowHidden().Peek()
	in.HasAdd = st.hasAdd
	in.HasSearch = st.searchOpts != nil
	in.RTL = st.dirReader.Peek() == ui.RightToLeft

	res := tabscore.ReconcileRevealAndFocus(&st.stripState, itemList, in)
	if !allowFocusRecovery {
		st.stripState.CloseFocusID = savedCloseFocus
	}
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

func (st *tabsState) tabPresentAndEnabled(id string) bool {
	if id == "" {
		return false
	}
	snap := st.peekSnapshot()
	idx, ok := snap.byID[id]
	return ok && idx >= 0 && idx < len(snap.list) && !snap.list[idx].Disabled
}

// A removed row or panel can blur before the selection watcher runs.
func (st *tabsState) collectFocus(snap *tabSnapshot, in *tabscore.ReconcileInput) {
	items := snap.list
	if id := st.focusedTabID; id != "" {
		if row := st.rowByID(id); row != nil && row.tab.Valid() && ui.Untrack(row.tab.Focused) {
			st.focusedTabVis = ui.Untrack(row.tab.FocusVisible) && !row.suppressFocusVis
			if idx, ok := snap.byID[id]; ok && idx >= 0 && idx < len(items) && !items[idx].Disabled {
				in.RetainedListFocus = true
			}
		}
	}
	in.HadListFocus = in.RetainedListFocus ||
		(st.focusedTabID != "" && !st.tabPresentAndEnabled(st.focusedTabID)) ||
		(st.prevFocusedTabID != "" && !st.tabPresentAndEnabled(st.prevFocusedTabID))
	in.HadPanelFocus = st.focusedPanelID != "" || st.prevFocusedPanID != ""
	if !in.HadPanelFocus && st.stripState.ShownID != "" {
		panel := st.panelElems[st.stripState.ShownID]
		in.HadPanelFocus = panel.Valid() && ui.Untrack(panel.FocusWithin)
	}
}

func (st *tabsState) focusOnDepartingTabOrPanel() bool {
	if id := st.focusedTabID; id != "" && !st.tabPresentAndEnabled(id) && st.tabFocused(id) {
		return true
	}
	if id := st.focusedPanelID; id != "" && (!st.tabPresentAndEnabled(id) || id != st.activeIDPeek()) {
		if p := st.panelElems[id]; p.Valid() && ui.Untrack(p.FocusWithin) {
			return true
		}
	}
	return false
}

// canRecoverFocus enforces the single recovery rule across all automatic focus
// recovery paths: recover only while the strip is alive, enabled, visible, and
// in an active window, and focus either still sits on the departing origin or
// has dropped to no element at all. Focus held elsewhere is never stolen.
func (st *tabsState) canRecoverFocus(originActive bool) bool {
	if !st.alive || st.isDisabledPeek() || st.c.WindowHidden().Peek() || !st.c.WindowActive().Peek() {
		return false
	}
	if originActive {
		return true
	}
	return !ui.Untrack(st.c.Root().FocusWithin) && !st.c.FocusInOverlay()
}

func (st *tabsState) focusRecoveredTab(row *tabRowRuntime, wantFocusVis bool) {
	if row == nil || !row.tab.Valid() || !st.canRecoverFocus(st.focusOnDepartingTabOrPanel()) {
		return
	}
	// Pointer close must not trigger a keyboard-focus ring or pluck.
	if !wantFocusVis {
		row.suppressFocusVis = true
	}
	row.tab.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: wantFocusVis})
}

func (st *tabsState) recoverFocus(target tabscore.FocusTarget, selectedID string) {
	if target == 0 {
		return
	}
	if !st.canRecoverFocus(st.focusOnDepartingTabOrPanel()) {
		st.pendingFocusID = ""
		st.pendingFocusVis = false
		return
	}
	switch target {
	case tabscore.FocusSelectedTab:
		wantFocusVis := st.focusedTabVis || st.prevFocusedTabVis
		if row := st.rowByID(selectedID); row != nil && row.tab.Valid() {
			st.pendingFocusID = ""
			st.pendingFocusVis = false
			if !wantFocusVis {
				row.suppressFocusVis = true
			}
			row.tab.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: wantFocusVis})
		} else if selectedID != "" {
			// The replacement tab row may mount later in the same reactive drain
			// (e.g., via ui.For or nested under ui.Show in compression mode).
			st.pendingFocusID = selectedID
			st.pendingFocusVis = wantFocusVis
			st.scheduleTabFocusCleanup()
		}
	case tabscore.FocusAddButton:
		st.pendingFocusID = ""
		st.pendingFocusVis = false
		if st.addEl.Valid() {
			st.addEl.Focus(ui.FocusOptions{PreventScroll: true})
		}
	case tabscore.FocusSearchButton:
		st.pendingFocusID = ""
		st.pendingFocusVis = false
		// A host may clear and replace the list in the same turn.
		st.c.Post(func() {
			if !st.inputEnabled() {
				return
			}
			var noEnabledTabs bool
			ui.IsPending(func() { noEnabledTabs = st.selMemo.Get().selected < 0 })
			if noEnabledTabs && st.canRecoverFocus(false) && st.searchTriggerEl.Valid() {
				st.searchTriggerEl.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	}
}

func (st *tabsState) onCaptureStolen() {
	if !st.alive {
		return
	}
	if id := st.pressedRowID; id != "" {
		if row := st.rowByID(id); row != nil {
			row.pressGen++
			row.setPressed(st, false, true)
		}
		st.pressedRowID = ""
	}
	if st.drag.core.PressID() != "" {
		st.drag.cancelDrag(st, true, true)
	}
}
