package filetree

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/filetreecore"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func (rt *treeRuntime) mountOutlineHost() {
	host := ui.Column().Style(
		s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Overflow(s.Clip),
	)
	// Observe wheel scroll on the host wrapper (NOT on tr itself, because
	// Element.OnScroll on a virtual list overrides its native scroll handler).
	host.OnScroll(func(_ ui.ScrollEvent) bool {
		rt.collapsedRow = ""
		rt.scrollTick.Set(rt.scrollTick.Peek() + 1)
		return false
	})
	// Observe pointer gestures on the private outlineHost (leaving the returned
	// root element's ObserveInput slot free for callers) before mounting rows so
	// pointerDownSeq and secondary-button steal state update ahead of row/arrow
	// observers.
	mount.ObserveInput(host, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			rt.pointerDownSeq++
			// InputEvent retains the platform click count. Row pointer
			// events restart at one when layout changes the hit target.
			point := ui.Point{X: ev.X, Y: ev.Y}
			if ev.Clicks != 2 || ev.Button != 0 || point != rt.pressPoint {
				rt.collapsedRow = ""
			}
			rt.pressPoint = point
			rt.lastDownButton = ev.Button
			if ev.Button == 0 {
				rt.stolenArrowUp = false
			}
		case ui.InputKeyDown:
			rt.collapsedRow = ""
		case ui.InputPointerUp:
			rt.collapsedRow = ""
			if ev.Button == 0 && (ev.Canceled || rt.lastDownButton != 0) {
				rt.stolenArrowUp = true
				rt.stolenArrowGen++
				gen := rt.stolenArrowGen
				rt.c.Post(func() {
					if rt.stolenArrowGen == gen {
						rt.stolenArrowUp = false
					}
				})
			}
		}
	})
	host.OnPointerMove(func(_, _ float32) { rt.pathDropPoint.Set(nil) })
	cancelDrag := func() { rt.cancelIssuedDrag() }
	host.OnPressInside(cancelDrag).OnPressOutside(func() {
		// A press on the header can interrupt an outstanding disclosure click.
		rt.lastDownButton = -1
		rt.collapsedRow = ""
		cancelDrag()
	})
	rt.outlineHost = host

	host.Children(func() {
		// Top spacer reserved when a rename draft is docked above the tree
		// (collapsed, filtered, or removed target).
		ui.Box().Style(
			s.Width(s.Fill), s.NoShrink(true),
			s.Height(func() s.Length {
				_ = rt.viewTick.Get()
				if rt.offscreenOrHidden() {
					return 0
				}
				m := rt.boundModel
				if !rt.editable || m == nil || m.Edit == (Item{}) || m.editAction != FileTreeRename || m.inlineEdit() {
					return 0
				}
				h := rt.renameHostHeight.Get()
				if h <= 0 {
					return 54
				}
				return s.Length(h)
			}),
		)

		if rt.o.HoverTrailing != nil && (rt.o.Trailing != nil || rt.o.Read != nil) {
			rt.reverseRow = ui.NewSignal("").OwnedWrite()
			ui.Watch(func() bool { return rt.c.KeyDown(ui.KeyTab) && rt.c.Modifiers() == ui.Shift }, func(down, _ bool) {
				if down {
					rt.prepareReverseTab()
				}
			})
		}
		rt.mountTreeElement()

		// Embedded keyboard actions menu fallback for unchosen or offscreen
		// cursors when HideHeader omits the toolbar. Mounted chosen rows yield
		// Shift+F10 / ContextMenu directly to their native row menu.
		if rt.o.HideHeader {
			rt.mountEmbeddedActionsMenu(host)
		}

		if rt.o.HoverTrailing != nil {
			rt.mountHoverTrailingLayer()
		}
		rt.mountRenameOverlayLayer(host)
	})
}

func (rt *treeRuntime) mountTreeElement() {
	tr := ui.TreeBase(
		func() []string {
			_ = rt.projectionTick.Get()
			_ = rt.modelIDSig.Get()
			return rt.boundModel.Roots
		},
		func(key string) string { return key },
		func(key string) []string {
			_ = rt.projectionTick.Get()
			_ = rt.modelIDSig.Get()
			m := rt.boundModel
			if m == nil {
				return nil
			}
			return m.Rows[key].Children
		},
		func(key string, r ui.TreeRow) {
			rt.mountFileRow(key, r)
		},
	)
	rt.tr = tr
	st := rt.st
	filetreecore.BindSearch(&st.resultTarget, func(owner uint64, submit, repeat bool) bool {
		return st.enterResults(owner, submit, repeat)
	})

	// The owner may outlive the native list. Snapshot its committed range
	// even when scrolling only repositions already painted rows, and sync
	// active HoverTrailing overlay placements only when committed geometry changes.
	ui.AfterFrame(func() {
		rt.syncHoverOverlays()
		if !tr.Valid() {
			return
		}
		first, last := tr.Visible()
		if first < 0 || last <= first {
			return
		}
		if top, ok := rt.mountedRows[rt.visibleTopKey]; ok && top.row.Index() == first {
			rt.visibleFirst, rt.visibleLast = first, last
			return
		}
		// Search only mounted rows, independent of the size of the projection.
		for key, mounted := range rt.mountedRows {
			if mounted.row.Index() == first {
				rt.visibleFirst, rt.visibleLast, rt.visibleTopKey = first, last, key
				return
			}
		}
	})

	tr.Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(0)).
		Label(func() string { return rt.resolvedLabel() }).
		Expanded(rt.openSet).
		Select(rt.cursorSig).
		MenuKeepsSelection().
		RowLabel(func(key string) string { return rt.rowLabelFor(key) })

	if rt.o.Multiple {
		tr.SelectMany(rt.chosenSet)
		// Moving the keyboard cursor alone does not fire a selection change.
		readers.WatchString(rt.cursorSig.Get, func(key, _ string) {
			m := rt.boundModel
			if !rt.syncingTree && ui.Untrack(tr.Focused) && rt.canActFor(rt.st, m) && m.cursor != key && m.node(key) != nil {
				rt.st.setCursor(m, key)
				rt.st.bumpRev()
			}
		})
	}

	tr.SelectionColor(s.Transparent).
		EstimatedRowHeight(rt.rowHeight).
		DragRows(func(rows []int) any { return rt.dragPayload(rows) })

	// Clear transient press/drag state on press outside or window deactivation.
	tr.OnPressOutside(func() {
		rt.multiHeldArmed = false
		rt.multiHeldKey = ""
		rt.multiHeldModel = nil
		rt.rejectNextTreeChange = false
		if m := rt.boundModel; m != nil {
			m.cancelPress(rt)
		}
		rt.dragActiveSig.Set(false)
	})

	// Handle user selection changes from native TreeBase.
	tr.OnChange(func() {
		reject := rt.rejectNextTreeChange
		rt.rejectNextTreeChange = false
		st, m := rt.st, rt.boundModel
		if reject || !rt.alive || !rt.isAvailableNow() || !rt.canActFor(st, m) {
			// Roll back any premature SDK selection write (such as deferred
			// multi-select release after capture steal or zero-frame disable).
			if m != nil {
				rt.syncingTree = true
				rt.cursorSig.Set(m.cursor)
				syncReactiveSet(rt.chosenSet, &m.chosen)
				rt.syncingTree = false
			}
			return
		}
		key := rt.cursorSig.Peek()
		if st.prepare().node(key) == nil {
			if rt.o.Multiple {
				m.chosen.CopyFromReactive(rt.chosenSet)
				if rt.o.OnSelection != nil {
					rt.o.OnSelection(st.Selection())
				}
				st.bumpRev()
			}
			return
		}
		st.setCursor(m, key)
		if rt.o.Multiple {
			m.chosen.CopyFromReactive(rt.chosenSet)
		} else {
			m.chosen.Clear()
			m.chosen.Add(key)
		}
		st.bumpRev()
		if rt.o.OnSelection != nil {
			rt.o.OnSelection(st.Selection())
		}
		if !rt.o.Multiple || m.chosen.Has(key) {
			rt.activateRow(st, m, key, false)
		}
	})

	// Handle tree keyboard commands (Enter, F2, F5, Shift+F10, ContextMenu, Escape).
	// Tree activation is handled directly here (Enter when the tree itself holds focus)
	// and on guarded row double-click rather than via TreeBase.OnActivate so SDK list
	// keyDown never steals Enter from focused child controls inside Trailing slots.
	tr.OnKey(func(k ui.KeyEvent) bool {
		if !rt.alive || !rt.isAvailableNow() {
			return isFileTreeBlockedChildKey(k, rt.c.FocusTakesText())
		}
		st, m := rt.st, rt.boundModel
		if !rt.canActFor(st, m) {
			return isFileTreeBlockedChildKey(k, rt.c.FocusTakesText())
		}
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			m.dirPress = nil
			rt.multiHeldKey = ""
			rt.multiHeldModel = nil
			rt.rejectNextTreeChange = false
			m.releaseGesture(rt)
			rt.clearDropHover()
			rt.dragActiveSig.Set(false)
		}
		if rt.reverseRow != nil && k.Repeat && k.Key == ui.KeyTab && k.Mods == ui.Shift {
			rt.prepareReverseTab()
		}
		if !ui.Untrack(tr.Focused) {
			// When a child inside the tree (such as a Trailing button) has focus,
			// swallow unconsumed tree navigation/command keys so SDK TreeBase's
			// own keyDown handler never acts on the tree's unrelated cursor.
			return isFileTreeBlockedChildKey(k, rt.c.FocusTakesText())
		}
		if rt.c.FocusTakesText() {
			return false
		}
		rt.rejectNextTreeChange = false
		visibleCursor := func() string {
			st.prepare()
			key := rt.cursorSig.Peek()
			if key == "" {
				key = m.current()
			}
			if m.VisibleAncestor(key, &m.open) != key {
				return ""
			}
			return key
		}
		switch {
		case k.Key == ui.KeyEnter && k.Mods == 0:
			key := visibleCursor()
			if key != "" && m.node(key) != nil {
				rt.submitRow(st, m, key, true)
				return true
			}
			return false
		case k.Key == ui.KeyF2 && k.Mods == 0:
			if rt.canWrite() {
				key := visibleCursor()
				if key != "" {
					st.edit(m.keys.item(key), FileTreeRename, rt)
					return true
				}
			}
			return false
		case k.Key == ui.KeyF5 && k.Mods == 0:
			rt.triggerRefresh()
			return true
		case (k.Key == ui.KeyF10 && k.Mods == ui.Shift) || (k.Key == ui.KeyContextMenu && k.Mods == 0):
			key := visibleCursor()
			if key != "" && m.node(key) != nil {
				if rt.o.HideHeader && m.chosen.Has(key) && rt.rowVisibleInTree(key) {
					return false
				}
				rt.openActionsMenuFor(key)
				return true
			}
			return false
		}
		return false
	})
	mount.IgnoreInheritedRepeat(tr.Element)

	ui.OnCleanup(func() {
		if rt.tr == tr {
			rt.tr = nil
		}
	})
}

func (st *State) setCursor(m *fileTreeModel, key string) {
	m.cursor = key
	st.Selected = m.keys.item(key).ID
	m.pendingSelect, m.reveal = false, Item{}
}

func (rt *treeRuntime) selectRow(st *State, m *fileTreeModel, key string) {
	item := m.keys.item(key)
	if st.Selected == item.ID && !m.pendingSelect && m.cursor == key && m.chosen.Len() == 1 && m.chosen.Has(key) {
		return
	}
	st.setCursor(m, key)
	m.chosen.Clear()
	m.chosen.Add(key)
	rt.syncingTree = true
	rt.cursorSig.Set(key)
	syncReactiveSet(rt.chosenSet, &m.chosen)
	rt.syncingTree = false
	st.bumpRev()
	if rt.o.OnSelection != nil {
		rt.o.OnSelection(st.Selection())
	}
}

func (rt *treeRuntime) submitRow(st *State, m *fileTreeModel, key string, enter bool) {
	if !rt.canActFor(st, m) {
		return
	}
	n := st.prepare().node(key)
	if n == nil {
		return
	}
	if n.Directory {
		if !enter || rt.o.FolderClick == FileTreeFolderClickSelectOnly {
			return
		}
		row, ok := m.Rows[key]
		if !ok || row.Children == nil || (m.editAction == FileTreeRename && m.editKey() == key) {
			return
		}
		rt.selectRow(st, m, key)
		rt.setDirectoryOpen(st, m, key, !m.open.Has(key), false)
		return
	}
	rt.activateRow(st, m, key, true)
}

func (rt *treeRuntime) activateRow(st *State, m *fileTreeModel, key string, permanent bool) {
	if !rt.canActFor(st, m) {
		return
	}
	n := st.prepare().node(key)
	if n == nil || n.Directory {
		return
	}
	item := m.keys.item(key)
	if rt.o.OnActivate != nil {
		rt.o.OnActivate(item, permanent)
	} else if rt.o.OnOpen != nil {
		rt.o.OnOpen(item.Ref)
	}
}

func (rt *treeRuntime) allowHoverTrailingFor(key string) bool {
	if key == "" || rt.o.HoverTrailing == nil {
		return false
	}
	if rt.visualDisabled() {
		return false
	}
	if rt.dragActiveSig.Get() || rt.dragOverKeySig.Get() != "" {
		return false
	}
	m := rt.boundModel
	if m == nil || m.editKey() == key || m.node(key) == nil {
		return false
	}
	return true
}

func hoverOverlayKey(modelID uint64, rowKey string) string {
	return keyutil.HashKey("filetree-hover-", strconv.FormatUint(modelID, 36), rowKey)
}

func (rt *treeRuntime) hoverEndInset() float32 {
	endInset := fileTreeEdge
	if rt.o.Trailing != nil {
		endInset += positiveSize(rt.o.TrailingWidth, 76) + 6
	}
	return endInset
}

func (rt *treeRuntime) rowVisibleInTree(key string) bool {
	if rt.tr == nil || !rt.tr.Valid() {
		return false
	}
	row := rt.mountedRows[key]
	if row == nil || !row.el.Valid() {
		return false
	}
	tb := rt.tr.LayoutBounds()
	rb := row.el.LayoutBounds()
	return tb.W > 0 && tb.H > 0 && rb.W > 0 && rb.H > 0 && rb.Y+rb.H > tb.Y && rb.Y < tb.Y+tb.H
}

func (rt *treeRuntime) mountEmbeddedActionsMenu(host ui.Element) {
	anchorPt := ui.NewSignal(ui.Point{}).OwnedWrite()
	updateAnchor := func() {
		if !rt.alive || !host.Valid() {
			return
		}
		hb := host.LayoutBounds()
		if hb.W <= 0 || hb.H <= 0 {
			return
		}
		r := hb
		if rt.rowVisibleInTree(rt.actionsMenuSnap.key) {
			r = rt.mountedRows[rt.actionsMenuSnap.key].el.LayoutBounds()
		}
		start := r.X - hb.X
		if rt.rtlReader.Peek() {
			start = (hb.X + hb.W) - (r.X + r.W)
		}
		top := (r.Y + min(r.H, 32)) - hb.Y
		anchorPt.Set(ui.Point{
			X: min(max(start, 0), hb.W),
			Y: min(max(top, 0), hb.H),
		})
	}

	anchor := ui.Box().Style(
		s.Position(s.Absolute),
		s.Size(0, 0),
		s.InsetStart(func() float32 { return anchorPt.Get().X }),
		s.Top(func() float32 { return anchorPt.Get().Y }),
	).IgnoreInput(true).AccessHidden(true).TabStop(false)

	ui.Watch(rt.actionsOpenSig.Get, func(open, _ bool) {
		if open && rt.alive {
			updateAnchor()
		}
	})

	parts := anchor.MenuBase(rt.actionsOpenSig)
	menu.BuildPopup(
		parts,
		func() []menu.MenuGroup { return rt.actionsMenuGroups() },
		menu.Options{
			Label:    func() string { return rt.text("Actions") },
			Title:    func() string { return rt.actionsMenuTitle() },
			OnAction: func(action string) { rt.runActionsMenu(action) },
		},
		false,
	)
}

func (rt *treeRuntime) hoverPlacementFor(key string, endInset float32) hoverPlacement {
	if !rt.alive || !rt.outlineHost.Valid() || rt.tr == nil || !rt.tr.Valid() {
		return hoverPlacement{}
	}
	hb := rt.outlineHost.LayoutBounds()
	tb := rt.tr.LayoutBounds()
	row := rt.mountedRows[key]
	if row == nil || !row.el.Valid() {
		return hoverPlacement{}
	}
	rb := row.el.LayoutBounds()
	if hb.W <= 0 || hb.H <= 0 || tb.W <= 0 || tb.H <= 0 || rb.W <= 0 || rb.H <= 0 || rb.Y+rb.H <= tb.Y || rb.Y >= tb.Y+tb.H {
		return hoverPlacement{}
	}
	if fixed := row.protected; fixed.Valid() {
		b := fixed.LayoutBounds()
		if b.W > 0 {
			inset := rb.X + rb.W - b.X
			if rt.rtlReader.Peek() {
				inset = b.X + b.W - rb.X
			}
			endInset = max(endInset, inset)
		}
	}
	top := rb.Y - hb.Y
	gap := (hb.X + hb.W) - (rb.X + rb.W)
	if rt.rtlReader.Peek() {
		gap = rb.X - hb.X
	}
	return hoverPlacement{
		visible:  true,
		top:      top,
		height:   rb.H,
		insetEnd: max(0, gap+endInset),
	}
}

type hoverPlacementCell struct {
	panel ui.Element
	val   hoverPlacement
	rev   *ui.Signal[uint64]
}

func (rt *treeRuntime) trackHoverPlacement(key string) *hoverPlacementCell {
	cell := &hoverPlacementCell{val: rt.hoverPlacementFor(key, rt.hoverEndInset()), rev: ui.NewSignal[uint64](0).OwnedWrite()}
	if rt.hoverOverlays == nil {
		rt.hoverOverlays = make(map[string]*hoverPlacementCell)
	}
	rt.hoverOverlays[key] = cell
	ui.OnCleanup(func() {
		if rt.hoverOverlays[key] == cell {
			delete(rt.hoverOverlays, key)
		}
	})
	return cell
}

func (rt *treeRuntime) syncHoverOverlays() {
	if !rt.alive || len(rt.hoverOverlays) == 0 {
		return
	}
	endInset := rt.hoverEndInset()
	for key, cell := range rt.hoverOverlays {
		next := rt.hoverPlacementFor(key, endInset)
		if cell.val != next {
			cell.val = next
			cell.rev.Set(cell.rev.Peek() + 1)
		}
	}
}

func (rt *treeRuntime) mountHoverTrailingLayer() {
	hoverLayer := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true)
	hoverRowByID := make(map[string]string, 4)

	var curCandidates []string
	var hasCandidates bool
	candidatesVer := readers.VersionMemo(func() bool {
		_ = rt.viewTick.Get()
		var next []string
		if rt.visualDisabled() || rt.dragActiveSig.Get() || rt.dragOverKeySig.Get() != "" {
			clear(hoverRowByID)
		} else {
			modelID := rt.modelIDSig.Get()
			clear(hoverRowByID)
			add := func(k string) {
				if k == "" || !rt.allowHoverTrailingFor(k) || rt.rowHasControls(k) {
					return
				}
				id := hoverOverlayKey(modelID, k) + strconv.FormatBool(rt.boundModel.node(k).Directory)
				for _, existing := range next {
					if existing == id {
						return
					}
				}
				hoverRowByID[id] = k
				next = append(next, id)
			}
			if rt.tr != nil && rt.tr.Valid() && rt.tr.Focused() {
				add(rt.cursorSig.Get())
			} else if hoverLayer.FocusWithin() {
				// Focus moves before the per-action watcher publishes the new key.
				for k, cell := range rt.hoverOverlays {
					if cell.panel.Valid() && cell.panel.FocusWithin() {
						add(k)
						break
					}
				}
			}
			add(rt.hoveredRowSig.Get())
			add(rt.hoverOverlayHoverSig.Get())
			add(rt.hoverOverlayFocusSig.Get())
		}
		if !hasCandidates || !slices.Equal(curCandidates, next) {
			curCandidates = next
			hasCandidates = true
			return true
		}
		return false
	})

	hoverLayer.Children(func() {
		mount.ForStrings(func() []string {
			candidatesVer.Get()
			return curCandidates
		}, func(id string) {
			key, ok := hoverRowByID[id]
			if !ok || key == "" {
				return
			}
			m := rt.boundModel
			if m == nil {
				return
			}
			item := m.keys.item(key)
			hasAction := false

			placeCell := rt.trackHoverPlacement(key)

			ov := ui.Row().Style(
				s.Position(s.Absolute),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.End),
				s.Dynamic(func() s.Attr {
					placeCell.rev.Get()
					p := placeCell.val
					if !p.visible {
						return s.Of(s.Opacity(0))
					}
					return s.Of(s.Top(p.top), s.Height(p.height), s.InsetEnd(p.insetEnd))
				}),
			).Role(ui.RoleNone)

			placeCell.panel = ov
			ov.Children(func() {
				hasAction = ui.Untrack(func() bool { return rt.o.HoverTrailing(item) })
			})

			if !hasAction {
				if rt.hoverOverlays[key] == placeCell {
					delete(rt.hoverOverlays, key)
				}
				ov.Style(s.Opacity(0)).IgnoreInput(true).AccessHidden(true)
				return
			}
			ovHidden := func() bool {
				placeCell.rev.Get()
				return !placeCell.val.visible
			}
			ov.IgnoreInput(ovHidden).AccessHidden(ovHidden).Disabled(ovHidden)

			rt.bindHoverAction(key, ov)
		})
	})
}

func (rt *treeRuntime) mountRenameOverlayLayer(host ui.Element) {
	hostSize := host.Size()

	// Keyed strictly by (modelID, editGen) — NOT docked state — so collapsing,
	// filtering, or temporary removal moves the same live TextInput between
	// inline row placement and top-docked placement without discarding native
	// undo history or IME state.
	mount.KeyedUint64(func() uint64 {
		_ = rt.viewTick.Get()
		m := rt.boundModel
		if !rt.editable || m == nil || m.Edit == (Item{}) || m.editAction != FileTreeRename {
			return 0
		}
		return (m.instanceID << 32) | (m.editGen & 0xFFFFFFFF)
	}, func(rk uint64) {
		if rk == 0 {
			return
		}
		m := rt.boundModel
		if !rt.editable || m == nil || m.Edit == (Item{}) || m.editAction != FileTreeRename {
			return
		}
		target := m.Edit
		editGen := m.editGen
		isDocked := func() bool {
			_ = rt.viewTick.Get()
			cur := rt.boundModel
			return cur == m && cur.Edit == target && cur.editAction == FileTreeRename && !cur.inlineEdit()
		}

		// Position-only changes (including virtual scrolling) do not
		// invalidate Size. Observe the committed slot relative to the host.
		var previous ui.Rect
		offscreen := false
		ui.AfterFrame(func() {
			if !rt.alive || rt.boundModel != m || m.editGen != editGen {
				return
			}
			var next ui.Rect
			if row := rt.mountedRows[m.editKey()]; row != nil && row.label.Valid() {
				next = row.label.LayoutBounds()
				hb := host.LayoutBounds()
				next.X -= hb.X
				next.Y -= hb.Y
			}
			missing := next.Empty() && m.inlineEdit()
			if next != previous || missing != offscreen {
				offscreen = missing
				previous = next
				rt.labelSlotVer.Set(rt.labelSlotVer.Peek() + 1)
			}
		})

		panel := ui.Column().Style(
			s.Position(s.Absolute),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				_ = hostSize.Get()
				_ = rt.scrollTick.Get()
				_ = rt.viewTick.Get()
				_ = rt.labelSlotVer.Get()
				tok := rt.tokens()
				if isDocked() {
					return s.Of(
						s.Top(0), s.Left(0), s.Right(0),
						s.Padding(4, 10, 6), s.Gap(2),
						s.Background(tok.Surface.Canvas),
					)
				}
				hb := host.LayoutBounds()
				var lb ui.Rect
				if row := rt.mountedRows[m.editKey()]; row != nil && row.label.Valid() {
					lb = row.label.LayoutBounds()
				}
				if hb.W > 0 && lb.W > 0 && lb.H > 0 {
					// Convert the committed slot to a logical inset. A direction
					// change alone mirrors that inset before new bounds exist.
					start := lb.X - hb.X
					if rt.rtlReader.Peek() {
						start = hb.X + hb.W - (lb.X + lb.W)
					}
					return s.Of(
						s.Top(lb.Y-hb.Y), s.InsetStart(start),
						s.Width(lb.W), s.MinHeight(lb.H),
						s.Justify(s.Center),
					)
				}
				var top float32
				if offscreen {
					top = -max(rt.rowHeight, 28)
				}
				return s.Of(
					s.Top(top), s.InsetStart(fileTreeIndent), s.InsetEnd(fileTreeEdge),
					s.MinHeight(max(rt.rowHeight, 28)),
					s.Justify(s.Center),
				)
			}),
		)

		panelSize := panel.Size()
		readers.WatchFloat32(func() float32 { return panelSize.Get().Height }, func(h, _ float32) {
			if rt.alive && h > 0 && ui.Untrack(isDocked) {
				rt.renameHostHeight.Set(h)
			}
		})

		panel.Children(func() {
			rt.mountNameEditor(m, editGen, target, FileTreeRename)
			ui.Show(isDocked, func() {
				ui.Text(target.Ref.Path).Style(
					paintutil.MutedCaption(rt.tokensReader),
					s.SingleLine(true), s.Ellipsis("…"), s.Width(s.Fill),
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
			})
		})

		ui.OnCleanup(func() {
			rt.renameHostHeight.Set(0)
		})
	})
}

func (rt *treeRuntime) reconcileScrollAndSelection(st *State, m *fileTreeModel) {
	tr := rt.tr
	indexOf := func(key string) int {
		_, i := m.findVisible(key, "")
		return i
	}

	// Initial selection is reconciled before TreeBase exists. Defer the
	// scroll until mount, giving explicit navigation priority over resuming.
	if m.scrollRevealKey != "" || rt.pendingScrollKey != "" || m.pendingSelect {
		rt.scrollRequested = true
		rt.resumeTopKey = ""
	} else if rt.resumeTopKey != "" && tr != nil && tr.Valid() {
		if i := indexOf(rt.resumeTopKey); i >= 0 {
			tr.ScrollTo(i, s.Start)
		}
		rt.resumeTopKey = ""
	}

	if m.restoreKey != "" {
		if i := indexOf(m.restoreKey); i >= 0 {
			m.cursor = m.restoreKey
		} else {
			m.cursor = ""
		}
		m.restoreKey = ""
	}

	if m.pendingSelect {
		m.hiddenSelection = ""
		m.cursor = ""
		m.chosen.Clear()
		if chosenKey, i := m.resolveSelection(st.Selected); i >= 0 {
			m.cursor = chosenKey
			m.chosen.Add(chosenKey)
			if tr != nil && tr.Valid() {
				tr.ScrollTo(i, 0)
			} else if rt.pendingScrollKey == "" {
				rt.pendingScrollKey = chosenKey
			}
			for _, v := range m.views {
				if v != nil && v != rt && v.pendingScrollKey == "" {
					v.pendingScrollKey = chosenKey
				}
			}
		} else if !rt.o.Multiple && m.query == "" {
			// SetSelected and SetActive may arrive in either order.
			// Keep the requested ID out of the keyboard cursor until visible.
			m.hiddenSelection = st.Selected
		}
		st.Selected = m.keys.item(m.cursor).ID
		m.pendingSelect, m.reveal = false, Item{}
	}
	if id := m.hiddenSelection; id != "" {
		switch {
		case m.cursor != "" || m.query != "" || rt.o.Multiple:
			m.hiddenSelection = ""
		case id == st.active.ID:
			key, _ := m.keys.lookup(st.active)
			alias := m.Aliases[key]
			if alias == "" {
				m.hiddenSelection = ""
			} else if m.VisibleAncestor(alias, &m.open) == alias {
				m.hiddenSelection = ""
				st.setCursor(m, alias)
				m.chosen.Clear()
				m.chosen.Add(alias)
			}
		}
	}

	scrollTarget := rt.pendingScrollKey
	if scrollTarget == "" {
		scrollTarget = m.scrollRevealKey
	}
	if scrollTarget != "" && tr != nil && tr.Valid() {
		if i := indexOf(scrollTarget); i >= 0 {
			tr.ScrollTo(i, 0)
		}
		rt.pendingScrollKey = ""
		m.scrollRevealKey = ""
	}

	if rt.editable && rt.isAvailableNow() && m.wantsEditFocus(rt) && m.editAction == FileTreeRename && rt.scrolledDraft != m.editGen {
		if tr != nil && tr.Valid() {
			if editKey := m.editKey(); editKey != "" {
				if i := indexOf(editKey); i >= 0 {
					rt.scrolledDraft = m.editGen
					tr.ScrollTo(i, 0)
				}
			}
		}
	}
}

// Descend through matching ancestors, which are visible for context but
// should not receive Enter instead of the matching file.
func (st *State) enterResults(owner uint64, submit, repeat bool) bool {
	m := st.prepare()
	if m.query == "" {
		return false
	}
	var first string
	index := -1
	m.Visible(&m.open, func(key string) bool {
		index++
		if n := m.node(key); n != nil && !n.Directory {
			if first == "" {
				first = key
				return submit
			}
			first = ""
			return false
		}
		return true
	})
	if first == "" {
		return false
	}
	for _, rt := range m.views {
		if owner != rt.root.ID() {
			continue
		}
		if rt.tr == nil || !rt.tr.Valid() || !rt.canActFor(st, m) {
			continue
		}
		if submit {
			if rt.o.OnActivate == nil && rt.o.OnOpen == nil {
				return false
			}
			if !repeat {
				rt.activateRow(st, m, first, true)
			}
		} else {
			rt.tr.ScrollTo(index, 0)
			// Focus handlers can replace the source or select another result.
			rev := st.ensureRev().Peek()
			rt.tr.Focus(ui.FocusOptions{PreventScroll: true})
			if rt.canActFor(st, m) && rev == st.rev.Peek() {
				rt.selectRow(st, m, first)
			}
		}
		return true
	}
	return false
}
