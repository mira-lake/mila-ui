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
		rt.scrollTick.Set(rt.scrollTick.Peek() + 1)
		return false
	})
	rt.outlineHost = host

	host.Children(func() {
		// Top spacer reserved when a rename draft is docked above the tree
		// (collapsed, filtered, or removed target).
		ui.Box().Style(
			s.Width(s.Fill), s.NoShrink(true),
			s.Height(func() s.Length {
				_ = rt.viewTick.Get()
				if rt.visualDisabled() {
					return 0
				}
				m := rt.boundModel
				if m == nil || m.Edit == (Item{}) || m.editAction != FileTreeRename || m.inlineEdit() {
					return 0
				}
				h := rt.renameHostHeight.Get()
				if h <= 0 {
					return 54
				}
				return s.Length(h)
			}),
		)

		if rt.multipleDyn {
			ui.DynamicOn(func() bool {
				return rt.readMultiple()
			}, func(multiple bool) {
				rt.mountTreeElement(multiple)
			})
		} else {
			rt.mountTreeElement(ui.Untrack(rt.readMultiple))
		}

		// Embedded keyboard context menu anchored to an inert sibling box so
		// Shift+F10 from focused Trailing buttons never fires the tree menu;
		// tr.OnKey explicitly opens rt.actionsOpenSig when tr itself is focused.
		mountEmbeddedMenu := func() {
			anchor := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
			menu.ContextMenu(
				anchor,
				rt.actionsOpenSig,
				func() []menu.MenuGroup {
					return rt.fileMenuGroups(rt.actionsTarget())
				},
				menu.ContextMenuOptions{
					LabelFunc: func() string { return rt.text("Actions") },
					TitleFunc: func() string {
						_ = rt.viewTick.Get()
						return rt.boundState.fileName(rt.actionsTarget())
					},
					DisabledFunc: func() bool {
						_ = rt.viewTick.Get()
						if rt.visualDisabled() {
							return true
						}
						m := rt.boundModel
						target := rt.actionsTarget()
						return m == nil || target == (Item{}) || m.Nodes[target] == nil
					},
					ReduceMotionFunc: rt.reduced.Get,
					OnAction: func(action string) {
						rt.applyMenuAction(rt.actionsOpenGen, rt.actionsTarget(), action)
					},
				},
			)
		}
		if rt.hideHeaderDyn {
			ui.Show(rt.readHideHeader, mountEmbeddedMenu)
		} else if rt.o.HideHeader {
			mountEmbeddedMenu()
		}

		rt.mountHoverTrailingLayer(host)
		rt.mountRenameOverlayLayer(host)
	})
}

func (rt *treeRuntime) mountTreeElement(multiple bool) {
	tr := ui.TreeBase(
		rt.rootsSig,
		func(key Item) Item { return key },
		func(key Item) []Item {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			if m == nil {
				return nil
			}
			return m.Rows[key].Children
		},
		func(key Item, r ui.TreeRow) {
			rt.mountFileRow(key, r)
		},
	)
	rt.tr = tr

	tr.Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(0)).
		Label(rt.resolvedLabel).
		Expanded(rt.openSet).
		Select(rt.cursorSig).
		MenuKeepsSelection().
		RowLabel(func(key Item) string { return rt.rowLabelFor(key) })

	if multiple {
		tr.SelectMany(rt.chosenSet)
	}

	tr.SelectionColor(s.Transparent).
		EstimatedRowHeight(rt.rowHeight.Peek()).
		DragRows(func(rows []int) any { return rt.dragPayload(rows) })

	// Update estimated row height when Density changes.
	if rt.o.DensityFunc != nil {
		ui.Watch(rt.rowHeight.Get, func(height, _ float32) {
			if tr.Valid() {
				tr.EstimatedRowHeight(height)
			}
		})
	}

	// Clear transient press/drag state on press outside or window deactivation.
	tr.OnPressOutside(func() {
		rt.multiHeldKey = Item{}
		rt.multiHeldState = nil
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
		st, m := rt.boundState, rt.boundModel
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
		if st.prepare(ui.Untrack(rt.readCompact)).Nodes[key] == nil {
			if multiple {
				m.chosen.CopyFromReactive(rt.chosenSet)
				if rt.o.OnSelection != nil {
					rt.o.OnSelection(st.Selection())
				}
				st.bumpRev()
			}
			return
		}
		m.cursor = key
		st.Selected, m.selected = key.ID, key.ID
		if multiple {
			m.chosen.CopyFromReactive(rt.chosenSet)
		} else {
			m.chosen.Clear()
			m.chosen.Add(key)
		}
		st.bumpRev()
		if rt.o.OnSelection != nil {
			rt.o.OnSelection(st.Selection())
		}
		rt.activateRow(st, m, key, false)
	})

	// Handle tree keyboard commands (Enter, F2, F5, Shift+F10, ContextMenu, Escape).
	// Tree activation is handled directly here (Enter when the tree itself holds focus)
	// and on guarded row double-click rather than via TreeBase.OnActivate so SDK list
	// keyDown never steals Enter from focused child controls inside Trailing slots.
	tr.OnKey(func(k ui.KeyEvent) bool {
		if !rt.alive || !rt.isAvailableNow() {
			return false
		}
		st, m := rt.boundState, rt.boundModel
		if !rt.canActFor(st, m) {
			return false
		}
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			m.dirPress = nil
			rt.multiHeldKey = Item{}
			rt.multiHeldState = nil
			rt.rejectNextTreeChange = false
			if m.drag != nil && m.drag.rt == rt {
				m.drag.active = false
				m.drag.pressed = false
			}
			rt.dragActiveSig.Set(false)
		}
		if !ui.Untrack(tr.Focused) {
			// When a child inside the tree (such as a Trailing button) has focus,
			// swallow unconsumed tree navigation/command keys so SDK TreeBase's
			// own keyDown handler never acts on the tree's unrelated cursor.
			return isFileTreeBlockedChildKey(k)
		}
		if rt.c.FocusTakesText() {
			return false
		}
		rt.rejectNextTreeChange = false
		switch {
		case k.Key == ui.KeyEnter && k.Mods == 0:
			key := rt.cursorSig.Peek()
			if key == (Item{}) {
				key = m.current()
			}
			if key != (Item{}) && m.Nodes[key] != nil {
				rt.submitRow(st, m, key, true)
				return true
			}
			return false
		case k.Key == ui.KeyF2 && k.Mods == 0:
			if !rt.liveReadOnly() && rt.o.OnAction != nil {
				key := m.current()
				if key != (Item{}) {
					st.Edit(key, FileTreeRename)
					return true
				}
			}
			return false
		case k.Key == ui.KeyF5 && k.Mods == 0:
			rt.triggerRefresh(rt.ownerGen.Peek(), st.fileRefreshRef())
			return true
		case (k.Key == ui.KeyF10 && k.Mods == ui.Shift) || (k.Key == ui.KeyContextMenu && k.Mods == 0):
			key := m.current()
			if key != (Item{}) && m.Nodes[key] != nil {
				rt.openActionsMenuFor(key)
				return true
			}
			return false
		}
		return false
	})

	ui.OnCleanup(func() {
		if rt.tr == tr {
			rt.tr = nil
		}
	})
}

func (rt *treeRuntime) submitRow(st *State, m *fileTreeModel, key Item, enter bool) {
	if !rt.canActFor(st, m) {
		return
	}
	n := st.prepare(ui.Untrack(rt.readCompact)).Nodes[key]
	if n == nil {
		return
	}
	if n.Directory {
		if !enter || rt.selectFolderOnly() {
			return
		}
		row, ok := m.Rows[key]
		if !ok || row.Children == nil || (m.Edit == key && m.editAction == FileTreeRename) {
			return
		}
		if st.Selected != key.ID || m.selected != key.ID || m.chosen.Len() != 1 || !m.chosen.Has(key) {
			st.Selected, m.selected = key.ID, key.ID
			m.cursor = key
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
		rt.toggleDirectory(st, m, key)
		return
	}
	rt.activateRow(st, m, key, true)
}

func (rt *treeRuntime) activateRow(st *State, m *fileTreeModel, key Item, permanent bool) {
	if !rt.canActFor(st, m) {
		return
	}
	n := st.prepare(ui.Untrack(rt.readCompact)).Nodes[key]
	if n == nil || n.Directory {
		return
	}
	if rt.o.OnActivate != nil {
		rt.o.OnActivate(key, permanent)
	} else if rt.o.OnOpen != nil {
		rt.o.OnOpen(key.Ref)
	}
}

func (rt *treeRuntime) allowHoverTrailingFor(key Item) bool {
	if key == (Item{}) || rt.readHoverTrailing().fn == nil {
		return false
	}
	if rt.visualDisabled() {
		return false
	}
	if rt.dragActiveSig.Get() || rt.dragOverKeySig.Get() != (Item{}) {
		return false
	}
	m := rt.boundModel
	if m == nil || m.Edit == key || m.Nodes[key] == nil {
		return false
	}
	return true
}

type hoverCandidate struct {
	key      Item
	ver      uint64
	gen      uint64
	guardVer uint64
}

// String returns the compact key shown in the automation tree.
func (c hoverCandidate) String() string {
	ref := c.key.Ref
	return keyutil.HashKey("filetree-hover-", c.key.ID,
		ref.Server, ref.Session, ref.Root, ref.Source, ref.Window, ref.Path,
		strconv.FormatUint(c.ver, 10), strconv.FormatUint(c.gen, 10), strconv.FormatUint(c.guardVer, 10))
}

func (rt *treeRuntime) mountHoverTrailingLayer(host ui.Element) {
	hoverLayer := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true)

	type hoverSnapshot struct {
		keys  []string
		byKey map[string]hoverCandidate
	}
	candidates := ui.NewMemoFunc(func() *hoverSnapshot {
		snap := &hoverSnapshot{}
		_ = rt.viewTick.Get()
		entry := rt.readHoverTrailing()
		if entry.fn == nil || rt.visualDisabled() {
			return snap
		}
		if rt.dragActiveSig.Get() || rt.dragOverKeySig.Get() != (Item{}) {
			return snap
		}
		gen := rt.ownerGen.Get()
		guardVer := rt.hoverSlotGuardVer.Get()
		snap.byKey = make(map[string]hoverCandidate, 4)
		add := func(k Item) {
			if k == (Item{}) || !rt.allowHoverTrailingFor(k) {
				return
			}
			cand := hoverCandidate{key: k, ver: entry.ver, gen: gen, guardVer: guardVer}
			id := cand.String()
			if _, ok := snap.byKey[id]; !ok {
				snap.keys = append(snap.keys, id)
				snap.byKey[id] = cand
			}
		}
		add(rt.hoveredRowSig.Get())
		add(rt.hoverOverlayHoverSig.Get())
		if (rt.tr != nil && rt.tr.Valid() && rt.tr.Focused()) || hoverLayer.FocusWithin() {
			add(rt.cursorSig.Get())
		}
		add(rt.hoverOverlayFocusSig.Get())
		return snap
	}, func(a, b *hoverSnapshot) bool { return slices.Equal(a.keys, b.keys) })

	hostSize := host.Size()

	hoverLayer.Children(func() {
		ui.For[string, string](func() []string { return candidates.Get().keys }, func(k string) string { return k }, func(id string) {
			cand := candidates.Peek().byKey[id]
			key := cand.key
			var entry *hoverTrailingEntry
			readers.Untrack(func() { entry = rt.readHoverTrailing() })
			if entry.fn == nil {
				return
			}
			rowEl := rt.rowElements[key]
			hasAction := false

			ov := ui.Row().Style(
				s.Position(s.Absolute),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.End),
				s.Dynamic(func() s.Attr {
					_ = hostSize.Get()
					_ = rt.scrollTick.Get()
					_ = rt.viewTick.Get()
					rtl := rt.rtlReader.Get()
					hasTrailing := rt.readTrailing().fn != nil
					endInset := fileTreeEdge
					if hasTrailing {
						endInset += positiveSize(rt.readTrailingWidth(), 76) + 6
					}
					hb := host.LayoutBounds()
					var rb ui.Rect
					if rowEl.Valid() {
						rb = rowEl.LayoutBounds()
					}
					if hb.W <= 0 || hb.H <= 0 || rb.W <= 0 || rb.H <= 0 || rb.Y+rb.H <= hb.Y || rb.Y >= hb.Y+hb.H {
						return s.Of(s.Opacity(0))
					}
					top := rb.Y - hb.Y
					gap := (hb.X + hb.W) - (rb.X + rb.W)
					if rtl {
						gap = rb.X - hb.X
					}
					return s.Of(s.Top(top), s.Height(rb.H), s.InsetEnd(max(0, gap+endInset)))
				}),
			).Role(ui.RoleNone)

			ov.Children(func() {
				hasAction = ui.Untrack(func() bool { return entry.fn(key) })
			})

			if !hasAction {
				ov.Style(s.Opacity(0)).IgnoreInput(true).AccessHidden(true)
				return
			}

			// Record active hover-action overlay so the row fades Modified/ContainsChanges/Status.
			ovInstID := rt.nextHoverInst.Add(1)
			rt.hoverActionSet[key] = struct{}{}
			rt.hoverActionVer.Set(rt.hoverActionVer.Peek() + 1)
			ov.OnClick(func() {})
			ov.ObserveInput(func(ev ui.InputEvent) {
				if !rt.alive {
					return
				}
				switch ev.Kind {
				case ui.InputPointerDown:
					if ev.Button == 0 && rt.isAvailableNow() {
						rt.hoverSlotPressed = true
						rt.hoverSlotPressKey = key
						rt.hoverSlotPressState = rt.liveState()
						rt.hoverSlotPressGen = rt.ownerGen.Peek()
					} else {
						rt.hoverSlotPressed = false
					}
				case ui.InputPointerUp:
					if ev.Button == 0 && !ev.Canceled {
						valid := rt.hoverSlotPressed &&
							rt.hoverSlotPressKey == key &&
							rt.hoverSlotPressGen == rt.ownerGen.Peek() &&
							rt.hoverSlotPressState == rt.liveState() &&
							rt.isAvailableNow()
						rt.hoverSlotPressed = false
						if !valid {
							rt.hoverSlotGuardVer.Set(rt.hoverSlotGuardVer.Peek() + 1)
						}
					} else {
						rt.hoverSlotPressed = false
					}
				}
			})
			ovHovered := false
			ov.OnHover(func(in bool) {
				if !rt.alive {
					return
				}
				ovHovered = in
				if in {
					rt.hoverOverlayInst = ovInstID
					rt.hoverOverlayHoverSig.Set(key)
				} else {
					rt.c.Post(func() {
						if rt.alive && !ovHovered && rt.hoverOverlayInst == ovInstID && rt.hoverOverlayHoverSig.Peek() == key {
							rt.hoverOverlayInst = 0
							rt.hoverOverlayHoverSig.Set(Item{})
						}
					})
				}
			})
			ov.OnKey(func(k ui.KeyEvent) bool {
				if k.Mods == 0 && k.Key == ui.KeyEscape && ui.Untrack(ov.FocusWithin) {
					if rt.tr != nil && rt.tr.Valid() {
						rt.tr.Focus(ui.FocusOptions{PreventScroll: true})
					}
					return true
				}
				return false
			})
			ui.Watch(ov.FocusWithin, func(foc, _ bool) {
				if !rt.alive {
					return
				}
				if foc {
					rt.hoverOverlayFocusSig.Set(key)
				} else if rt.hoverOverlayFocusSig.Peek() == key {
					rt.hoverOverlayFocusSig.Set(Item{})
				}
			})

			ui.OnCleanup(func() {
				ovHovered = false
				if _, ok := rt.hoverActionSet[key]; ok {
					delete(rt.hoverActionSet, key)
					rt.hoverActionVer.Set(rt.hoverActionVer.Peek() + 1)
				}
				if rt.hoverOverlayInst == ovInstID && rt.hoverOverlayHoverSig.Peek() == key {
					rt.hoverOverlayInst = 0
					rt.hoverOverlayHoverSig.Set(Item{})
				}
				if rt.hoverOverlayFocusSig.Peek() == key {
					rt.hoverOverlayFocusSig.Set(Item{})
				}
			})
		})
	})
}

type renameOverlayKey struct {
	ownerGen uint64
	editGen  uint64
	target   Item
}

func (rt *treeRuntime) mountRenameOverlayLayer(host ui.Element) {
	hostSize := host.Size()

	// Keyed strictly by (ownerGen, editGen, target) — NOT docked state — so
	// collapsing, filtering, or temporary removal moves the same live TextInput
	// between inline row placement and top-docked placement without discarding
	// native undo history or IME state.
	mount.Keyed(func() renameOverlayKey {
		_ = rt.viewTick.Get()
		m := rt.boundModel
		if m == nil || m.Edit == (Item{}) || m.editAction != FileTreeRename {
			return renameOverlayKey{}
		}
		return renameOverlayKey{
			ownerGen: rt.ownerGen.Get(),
			editGen:  m.editGen,
			target:   m.Edit,
		}
	}, func(rk renameOverlayKey) {
		if rk.editGen == 0 {
			return
		}
		isDocked := func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m != nil && m.Edit == rk.target && m.editAction == FileTreeRename && !m.inlineEdit()
		}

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
				if slot, ok := rt.rowLabelSlots[rk.target]; ok && slot.Valid() {
					lb = slot.LayoutBounds()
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
				return s.Of(
					s.Top(0), s.InsetStart(fileTreeIndent), s.InsetEnd(fileTreeEdge),
					s.MinHeight(max(rt.rowHeight.Get(), 28)),
					s.Justify(s.Center),
				)
			}),
		)

		panelSize := panel.Size()
		readers.WatchSnapshot(panelSize.Get, func(sz ui.Size, _ ui.Size) {
			if rt.alive && sz.Height > 0 && ui.Untrack(isDocked) {
				rt.renameHostHeight.Set(sz.Height)
			}
		})

		panel.Children(func() {
			rt.mountNameEditor(rk.ownerGen, rk.editGen, rk.target, FileTreeRename)
			ui.Show(isDocked, func() {
				ui.Text(rk.target.Ref.Path).Style(
					s.Dynamic(func() s.Attr {
						tok := rt.tokens()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
					s.SingleLine(true), s.Ellipsis("…"), s.Width(s.Fill),
				)
				ui.Show(func() bool {
					_ = rt.viewTick.Get()
					m := rt.boundModel
					return m == nil || m.Nodes[rk.target] == nil
				}, func() {
					ui.Text(func() string { return rt.text("Missing") }).Style(
						s.Dynamic(func() s.Attr {
							tok := rt.tokens()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text))
						}),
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
	flat := flatRowList(m.flatItems())

	// Initial selection is reconciled before TreeBase exists. Defer the
	// scroll until mount, giving explicit navigation priority over resuming.
	if m.scrollReveal != (Item{}) || m.reveal != (Item{}) || st.Selected != m.selected {
		rt.scrollRequested = true
		rt.resumeTop = Item{}
	} else if rt.resumeTop != (Item{}) && tr != nil && tr.Valid() {
		if i := filetreecore.RowIndex(flat, 0, rt.resumeTop); i >= 0 {
			tr.ScrollTo(i, s.Start)
		}
		rt.resumeTop = Item{}
	}

	if m.restore != (Item{}) {
		if i := filetreecore.RowIndex(flat, 0, m.restore); i >= 0 {
			m.cursor = m.restore
		} else {
			m.cursor = Item{}
		}
		m.restore = Item{}
	}

	if st.Selected != m.selected || m.reveal != (Item{}) {
		m.cursor = Item{}
		m.chosen.Clear()
		target, id := m.Aliases[m.reveal], st.Selected
		if m.reveal != (Item{}) {
			id = ""
		}
		if i := filetreecore.FindRow(flat, 0, func(k Item) bool { return k == target || k.ID == id }); i >= 0 {
			chosenKey := flat[i]
			m.cursor = chosenKey
			m.chosen.Add(chosenKey)
			if tr != nil && tr.Valid() {
				tr.ScrollTo(i, 0)
			}
		}
		st.Selected = m.cursor.ID
		m.selected, m.reveal = st.Selected, Item{}
	}

	if m.scrollReveal != (Item{}) && tr != nil && tr.Valid() {
		if i := filetreecore.RowIndex(flat, 0, m.scrollReveal); i >= 0 {
			tr.ScrollTo(i, 0)
		}
		m.scrollReveal = Item{}
	}

	if rt.isAvailableNow() && m.focusEdit && m.editAction == FileTreeRename && m.scrolledDraft != m.editGen {
		if tr != nil && tr.Valid() {
			if i := filetreecore.RowIndex(flat, 0, m.Edit); i >= 0 {
				m.scrolledDraft = m.editGen
				tr.ScrollTo(i, 0)
			}
		}
	}
}
