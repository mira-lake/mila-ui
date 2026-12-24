package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/divider"
)

func (m *toolbarMount) mountInlineNode(nodeKey string) {
	readNode := func() inlineNodeSnap { return m.layoutMemo.Get().nodeByKey[nodeKey] }
	if m.layoutMemo.Peek().nodeByKey[nodeKey].kind == inlineNodeDivider {
		divider.Divider(divider.Options{
			Orientation: ui.Vertical,
			Hairline:    true,
			Length:      toolbarcore.DividerLength(coreSize(m.opts.Size)),
			Decorative:  true,
		}).Style(s.Margin(0, 2))
		return
	}

	readItem := func() Item { return readNode().item }
	readItemW := func() float32 { return readNode().width }
	readItemNativeDis := ui.NewMemo(func() bool {
		return m.nativeBarDisabled.Get() || itemMeta(readItem()).Disabled
	})
	readItemVisualDis := ui.NewMemo(func() bool {
		return m.effDisabled.Get() || itemMeta(readItem()).Disabled
	})
	readItemBusy := func() bool { return readItem().Busy }

	mount.KeyedInt(func() int {
		node := readNode()
		return int(node.inlineKind)<<4 | int(mapButtonVariant(itemMeta(node.item).ButtonVariant()))
	}, func(mountKey int) {
		ik := toolbarcore.InlineItemKind(mountKey >> 4)
		itemHostValid := func() bool {
			return m.alive && !m.winHidden.Peek() && !m.syncUnavailable()
		}

		handle := &inlineSlotHandle{}
		m.inlineHandles[nodeKey] = handle
		ui.OnCleanup(func() {
			if m.inlineHandles[nodeKey] == handle {
				delete(m.inlineHandles, nodeKey)
			}
			if handle.openSig != nil && handle.openSig.Peek() {
				handle.openSig.Set(false)
			}
		})

		var elem ui.Element
		switch ik {
		case toolbarcore.InlineSubmenu:
			elem = m.mountInlineSubmenu(nodeKey, handle, readItem, readItemW, readItemNativeDis.Get, readItemVisualDis.Get, readItemBusy)
		case toolbarcore.InlineSwitch:
			elem = renderInlineSwitch(
				m.c.Value(),
				&m.alive,
				readItem,
				readItemW,
				readItemNativeDis.Get,
				readItemVisualDis.Get,
				readItemBusy,
				m.opts.Chrome,
				m.opts.Size,
				m.readFontSize.Get,
				m.opts.OnAction,
				m.reduced,
				m.tokens,
				itemHostValid,
			)
		default:
			elem = renderInlineActionOrToggle(
				m.c.Value(),
				&m.alive,
				readItem,
				readItemW,
				readItemNativeDis.Get,
				readItemVisualDis.Get,
				readItemBusy,
				m.opts.Chrome,
				m.opts.Size,
				m.readFontSize.Get,
				m.opts.OnAction,
				m.reduced,
				m.tokens,
				itemHostValid,
				ik == toolbarcore.InlineToggle,
			)
		}

		handle.elem = elem
		elem.OnFocus(func(in bool) {
			if !m.alive || !in {
				return
			}
			sn := m.layoutMemo.Peek().nodeByKey[nodeKey]
			m.core.FocusIndex = sn.flatIdx
			m.core.FocusKey = sn.itemKey
			m.core.MoreFocused = false
			m.prevMoreFocus = false
			m.hadFocusWithin = true
		})
	})
}

func (m *toolbarMount) mountInlineSubmenu(
	nodeKey string,
	handle *inlineSlotHandle,
	readItem func() Item,
	readItemW func() float32,
	readNativeDis func() bool,
	readVisualDis func() bool,
	readBusy func() bool,
) ui.Element {
	epoch := popupEpoch{closeGen: m.core.CloseGen}
	canOpenInline := func() bool {
		return m.alive && !m.syncUnavailable() && !itemMeta(m.layoutMemo.Peek().nodeByKey[nodeKey].item).Unavailable()
	}
	openSig := ui.NewSignal(false).OwnedWrite()
	handle.openSig = openSig
	var trigBlock bool
	parts := renderInlineMenuTrigger(
		m.c.Value(),
		openSig,
		readItem,
		readItemW,
		readNativeDis,
		readVisualDis,
		readBusy,
		m.opts.Chrome,
		m.opts.Size,
		m.readFontSize.Get,
		m.reduced,
		m.tokens,
		canOpenInline,
		func() { m.blockTrigger(&trigBlock) },
	)
	elem := parts.Trigger

	trigInView := elem.InView(ui.InViewOptions{})
	seenTrigInView := trigInView.Peek()
	ui.Watch(trigInView.Get, func(iv, _ bool) {
		if iv {
			seenTrigInView = true
			return
		}
		if seenTrigInView && openSig.Peek() {
			openSig.Set(false)
		}
	})

	ui.Watch(openSig.Get, func(open, prev bool) {
		if !m.alive || m.syncingPopups || open == prev {
			return
		}
		if open {
			if trigBlock || !canOpenInline() || (seenTrigInView && !trigInView.Peek()) {
				m.syncingPopups = true
				openSig.Set(false)
				m.syncingPopups = false
				return
			}
			epoch.capture(m.state)
			m.syncingPopups = true
			m.closeInlineMenusExcept(nodeKey)
			if m.moreSig.Peek() {
				m.moreSig.Set(false)
			}
			key := m.layoutMemo.Peek().nodeByKey[nodeKey].itemKey
			m.activeInline.Set(key)
			m.core.InlineKey = key
			m.hadFocusWithin = true
			m.syncingPopups = false
			return
		}
		if m.activeInline.Peek() == m.layoutMemo.Peek().nodeByKey[nodeKey].itemKey {
			m.syncingPopups = true
			m.activeInline.Set(toolbarcore.ItemKey{})
			m.core.InlineKey = toolbarcore.ItemKey{}
			m.syncingPopups = false
		}
	})

	buildInlinePopup(
		m.c.Value(),
		&m.measureTable,
		parts,
		openSig,
		readItem,
		m.opts.MenuWidth,
		m.opts.MenuMaxHeight,
		m.opts.OnAction,
		m.tokens,
		func() bool {
			if !m.alive || !epoch.generationsMatch(&m.core, m.state) || m.syncUnavailable() {
				return false
			}
			if !elem.Valid() || (seenTrigInView && !trigInView.Peek()) {
				return false
			}
			return !itemMeta(m.layoutMemo.Peek().nodeByKey[nodeKey].item).Unavailable()
		},
	)
	return elem
}

func (m *toolbarMount) mountMoreSlot(moreKey string) {
	if moreKey == "" {
		m.moreHandle = nil
		return
	}
	epoch := popupEpoch{closeGen: m.core.CloseGen}
	moreOpenSig := ui.NewSignal(false).OwnedWrite()

	readers.WatchInt(func() int {
		bits := 0
		if m.moreSig.Get() {
			bits |= 1
		}
		if m.effDisabled.Get() {
			bits |= 2
		}
		if m.layoutMemo.Get().hasMore {
			bits |= 4
		}
		return bits
	}, func(_, _ int) {
		if !m.alive || m.syncingPopups {
			return
		}
		want := m.moreSig.Peek() && !m.syncUnavailable() && m.layoutMemo.Peek().hasMore
		if moreOpenSig.Peek() != want {
			m.syncingPopups = true
			if want {
				epoch.capture(m.state)
				m.closeInlineMenusExcept("")
				m.activeInline.Set(toolbarcore.ItemKey{})
				m.core.InlineKey = toolbarcore.ItemKey{}
			}
			moreOpenSig.Set(want)
			m.syncingPopups = false
		}
	})

	var trigBlock bool
	canOpenMore := func() bool {
		return m.alive && !m.syncUnavailable() && m.layoutMemo.Peek().hasMore
	}

	parts := renderMoreTrigger(
		m.c.Value(),
		moreOpenSig,
		m.layoutMemo.Get,
		m.opts,
		m.nativeBarDisabled.Get,
		m.effDisabled.Get,
		m.tokens,
		canOpenMore,
		func() { m.blockTrigger(&trigBlock) },
	)
	m.moreHandle = parts
	ui.OnCleanup(func() {
		if m.moreHandle == parts {
			m.moreHandle = nil
		}
		if moreOpenSig.Peek() {
			moreOpenSig.Set(false)
		}
	})

	parts.Trigger.OnFocus(func(in bool) {
		if !m.alive || !in {
			return
		}
		m.core.MoreFocused = true
		m.prevMoreFocus = true
		m.hadFocusWithin = true
	})

	moreInView := parts.Trigger.InView(ui.InViewOptions{})
	seenMoreInView := moreInView.Peek()
	ui.Watch(moreInView.Get, func(iv, _ bool) {
		if iv {
			seenMoreInView = true
			return
		}
		if seenMoreInView && moreOpenSig.Peek() {
			moreOpenSig.Set(false)
			m.moreSig.Set(false)
		}
	})

	ui.Watch(moreOpenSig.Get, func(open, prev bool) {
		if !m.alive || m.syncingPopups || open == prev {
			return
		}
		if open {
			if trigBlock || !canOpenMore() || (seenMoreInView && !moreInView.Peek()) {
				m.syncingPopups = true
				moreOpenSig.Set(false)
				m.syncingPopups = false
				return
			}
			epoch.capture(m.state)
			m.syncingPopups = true
			m.closeInlineMenusExcept("")
			m.activeInline.Set(toolbarcore.ItemKey{})
			m.core.InlineKey = toolbarcore.ItemKey{}
			m.moreSig.Set(true)
			m.syncingPopups = false
			return
		}
		m.syncingPopups = true
		if m.moreSig.Peek() {
			m.moreSig.Set(false)
		}
		m.syncingPopups = false
	})

	ovf := &overflowMenu{
		c:             m.c,
		mt:            &m.measureTable,
		alive:         &m.alive,
		dirReader:     m.dirReader,
		readFontSize:  m.readFontSize.Get,
		menuWidth:     m.opts.MenuWidth,
		menuMaxHeight: m.opts.MenuMaxHeight,
		readDisabled:  m.effDisabled.Get,
		onAction:      m.opts.OnAction,
		reduced:       m.reduced,
		available: func() bool {
			if !m.alive || m.syncUnavailable() || !m.layoutMemo.Peek().hasMore {
				return false
			}
			return epoch.generationsMatch(&m.core, m.state) && parts.Trigger.Valid() && (!seenMoreInView || moreInView.Peek())
		},
	}
	buildOverflowPopup(ovf, parts, m.layoutMemo.Get, m.opts.MoreLabel)
	// Run after MenuBase has returned focus. A replaced trigger or retired
	// inline item can leave the window with no return target.
	ui.Watch(moreOpenSig.Get, func(open, prev bool) {
		if !m.alive || open || !prev || m.moreSig.Peek() {
			return
		}
		if !m.hadFocusWithin || ui.Untrack(m.root.FocusWithin) {
			return
		}
		m.hadFocusWithin = false
		if m.activeInline.Peek() == (toolbarcore.ItemKey{}) && !m.hasFocusTarget() && canOpenMore() {
			parts.Trigger.Focus()
		}
	})
}

func (m *toolbarMount) bindFocusRecovery() {
	// Synchronous post-update focus recovery using toolbarcore.FocusPass.
	// Layered two memos past nodeKeysMemo/moreSlotKeyMemo so ui.For and
	// DynamicOn always mount/unmount children BEFORE this Watch runs in the
	// same reactive flush, with zero OwnedWrites on .Focus().
	var focusTick uint64
	focusStage1 := ui.NewMemoFunc(func() uint64 {
		_ = m.nodeKeysMemo.Get()
		_ = m.moreSlotKeyMemo.Get()
		sn := m.layoutMemo.Get()
		_ = m.nativeBarDisabled.Get()
		_ = m.effDisabled.Get()
		_ = m.moreSig.Get()
		_ = m.activeInline.Get()
		for _, nd := range sn.nodes {
			if nd.kind == inlineNodeItem {
				_ = itemMeta(nd.item).Unavailable()
			}
		}
		focusTick++
		return focusTick
	}, nil)
	focusStage2 := ui.NewMemo(func() uint64 {
		return focusStage1.Get()
	})
	ui.Watch(focusStage2.Get, func(_, _ uint64) {
		if !m.alive {
			return
		}
		sn := m.layoutMemo.Peek()
		dis := m.syncUnavailable()
		moreOpen := m.moreSig.Peek() && sn.hasMore && !dis
		curInline := m.activeInline.Peek()

		focusPass := m.core.BeginFocusPass(m.prevInlineKey)
		if fi, folded := sn.foldedByItemKey[focusPass.PrevFocusKey]; folded {
			focusPass.ObserveFolded(fi.itemKey, itemMeta(fi.item).Unavailable())
		}

		var nearInline, lastInline ui.Element
		prevInlineAvail := false
		for _, nd := range sn.nodes {
			if nd.kind != inlineNodeItem {
				continue
			}
			h := m.inlineHandles[nd.key]
			if h == nil || !h.elem.Valid() {
				continue
			}
			itemUnavail := dis || itemMeta(nd.item).Unavailable()
			if nd.itemKey == m.prevInlineKey && !itemUnavail && nd.inlineKind == toolbarcore.InlineSubmenu {
				prevInlineAvail = true
			}
			focused := ui.Untrack(h.elem.Focused)
			becameNear, becameLast := focusPass.ObserveInline(nd.flatIdx, nd.itemKey, itemUnavail, focused, &m.core)
			if becameNear {
				nearInline = h.elem
			}
			if becameLast {
				lastInline = h.elem
			}
		}
		if sn.hasMore && m.moreHandle != nil && m.moreHandle.Trigger.Valid() {
			focusPass.ObserveMore(ui.Untrack(m.moreHandle.Trigger.Focused), &m.core)
		}

		// A surviving More slot handles its own layer's return after close.
		restoringMore := m.prevMoreOpen && sn.hasMore
		target := focusPass.ResolveRecovery(
			dis, moreOpen, curInline != (toolbarcore.ItemKey{}),
			m.hadFocusWithin && !restoringMore, m.prevMoreOpen, m.prevMoreFocus, sn.hasMore,
			m.prevInlineKey, prevInlineAvail,
		)
		switch {
		case dis, target.Kind != toolbarcore.FocusNone && !ui.Untrack(m.root.FocusWithin) && m.hasFocusTarget():
			m.hadFocusWithin = false
		case target.Kind == toolbarcore.FocusMore:
			if m.moreHandle != nil && m.moreHandle.Trigger.Valid() {
				m.moreHandle.Trigger.Focus()
			}
		case target.Kind == toolbarcore.FocusInline:
			if target.UseLast && lastInline.Valid() {
				lastInline.Focus()
			} else if nearInline.Valid() {
				nearInline.Focus()
			}
		}

		// A programmatically opened menu can belong to an external focus
		// target even when the overflow slot disappears during layout.
		m.prevMoreOpen = moreOpen && m.hadFocusWithin
		m.prevMoreFocus = m.core.MoreFocused
		m.prevInlineKey = curInline
	})
}
