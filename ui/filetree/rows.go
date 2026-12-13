package filetree

import (
	"math"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
)

type accessorySpec struct {
	linkTarget      string
	modified        bool
	containsChanges bool
	loading         bool
	retry           bool
	unloaded        bool
	partial         bool
	readOnly        bool
	status          string
	statusLabel     string
	statusTone      FileTreeStatusTone
	reduced         bool
}

type glyphSpec struct {
	icon      *ui.SVG
	directory bool
	open      bool
	name      string
	ignored   bool
	tokStamp  uint64
}

func (rt *treeRuntime) rowLabelFor(key string) string {
	_ = rt.viewTick.Get()
	m := rt.boundModel
	if m == nil {
		return ""
	}
	n := m.node(key)
	if n == nil {
		return ""
	}
	row := m.Rows[key]
	parts := make([]string, 0, 7)
	parts = append(parts, row.Label)
	if n.Ignored {
		parts = append(parts, rt.text("Ignored"))
	}
	if n.StatusLabel != "" {
		parts = append(parts, n.StatusLabel)
	} else if n.Status != "" {
		parts = append(parts, n.Status)
	}
	if n.ReadOnly {
		parts = append(parts, rt.text("ReadOnly"))
	}
	if n.Modified {
		parts = append(parts, rt.text("Modified"))
	}
	if n.LinkTarget != "" {
		parts = append(parts, rt.text("Link")+": "+n.LinkTarget)
	}
	if n.ContainsChanges {
		parts = append(parts, rt.text("ContainsChanges"))
	}
	if len(parts) == 1 {
		return parts[0]
	}
	out := parts[0]
	for _, p := range parts[1:] {
		out += " · " + p
	}
	return out
}

func (rt *treeRuntime) mountFileRow(key string, r ui.TreeRow) {
	rowEl := r.Element()
	rt.rowElements[key] = rowEl
	rowMenuOpen := ui.NewSignal(false).OwnedWrite()
	rt.rowMenuSigs[key] = rowMenuOpen

	rowAlive := true
	rowInstID := rt.nextHoverInst.Add(1)
	var cancelSweepTimer func()
	stopSweepTimer := func() {
		if cancelSweepTimer != nil {
			fn := cancelSweepTimer
			cancelSweepTimer = nil
			fn()
		}
	}
	ui.OnCleanup(func() {
		rowAlive = false
		stopSweepTimer()
		if rt.rowElements[key] == rowEl {
			delete(rt.rowElements, key)
		}
		if rt.rowMenuSigs[key] == rowMenuOpen {
			delete(rt.rowMenuSigs, key)
		}
		if rowMenuOpen.Peek() {
			rowMenuOpen.Set(false)
		}
		if rt.hoveredRowInst == rowInstID && rt.hoveredRowSig.Peek() == key {
			rt.hoveredRowInst = 0
			rt.hoveredRowSig.Set("")
		}
		if rt.dragOverKeySig.Peek() == key {
			rt.clearDropHover()
		}
	})

	rowEl.Label(func() string { return rt.rowLabelFor(key) })

	rowSelected := func() bool {
		return r.Selected()
	}

	rowFill := func() s.Color {
		tok := rt.tokens()
		_ = rt.viewTick.Get()
		if rowSelected() {
			return fileTreeSelectionFill(tok, rt.winActive.Get())
		}
		if rt.allowHoverTrailingFor(key) && rt.hoverOverlayHoverSig.Get() == key {
			return tok.Surface.Hover
		}
		return s.Transparent
	}

	rowEl.Style(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Padding(0),
		s.Gap(0),
		s.Radius(func() float32 { return rt.tokens().Radius.Small }),
		s.Background(rowFill),
		paintutil.PrimaryText(rt.tokensReader),
	)

	// Hover tracking for HoverTrailing sibling overlay. Defer clearing via c.Post
	// scoped to this row's mount instance ID so moving from the row onto the
	// sibling overlay preserves hover and an old unmounted row's queued Post can
	// never clear a newly mounted instance's hover for the same key.
	if rt.o.HoverTrailing != nil {
		rowHovered := false
		rowEl.OnHover(func(in bool) {
			if !rowAlive || !rt.alive {
				return
			}
			rowHovered = in
			if in {
				rt.hoveredRowInst = rowInstID
				rt.hoveredRowSig.Set(key)
			} else {
				rt.c.Post(func() {
					if rt.alive && !rowHovered && rt.hoveredRowInst == rowInstID && rt.hoveredRowSig.Peek() == key {
						rt.hoveredRowInst = 0
						rt.hoveredRowSig.Set("")
					}
				})
			}
		})
	}

	// Paint hierarchy guides behind row children.
	if !rt.o.HideGuides {
		rowEl.Draw(func(p *ui.Painter, bounds ui.Rect) {
			if !rowAlive {
				return
			}
			m := rt.boundModel
			if m == nil {
				return
			}
			row, ok := m.Rows[key]
			if !ok || row.Depth == 0 {
				return
			}
			tok := paintutil.PaintTokens(rt.tokensReader.Peek(), p.Theme())
			paintRowGuides(p, bounds, m, row, tok.Border, rt.rtlReader.Peek())
		})
	}

	// Paint selection mark, row ring (focus, OLED strong selection border, open
	// menu, drop target), and pure-paint one-shot reveal sweep over the full row
	// bounds driven by an immediately-cancelable c.After pacer so stop
	// transitions leave zero timers.
	pace := motion.PaceOf(motion.CadenceInteractive)
	rowInView := rowEl.InView(ui.InViewOptions{})
	paintutil.RepaintOnWindowState(rowEl)

	seenRowInView := false
	sweepPainted := false
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if rt.reduced.Get() {
			bits |= 1
		}
		if rt.winActive.Get() {
			bits |= 2
		}
		if rt.winHidden.Get() {
			bits |= 4
		}
		if rt.effDisabled.Get() {
			bits |= 8
		}
		if rowInView.Get() {
			bits |= 16
		}
		bits |= rt.sweepTick.Get() << 5
		return bits
	}, func(cur, _ uint64) {
		inView := cur&16 != 0
		if inView {
			seenRowInView = true
		}
		if !rowAlive || !rt.alive {
			stopSweepTimer()
			sweepPainted = false
			return
		}
		m := rt.boundModel
		stop := cur&1 != 0 || cur&2 == 0 || cur&4 != 0 || cur&8 != 0 ||
			(seenRowInView && !inView) || m == nil || rt.revealSweepKey != key
		if stop {
			hadActive := cancelSweepTimer != nil || sweepPainted
			stopSweepTimer()
			sweepPainted = false
			if hadActive && rowEl.Valid() {
				rowEl.Repaint()
			}
		}
	})

	rowEl.DrawOver(func(p *ui.Painter, bounds ui.Rect) {
		if !rowAlive || !rt.alive || bounds.W <= 0 || bounds.H <= 0 {
			stopSweepTimer()
			sweepPainted = false
			return
		}
		tok := paintutil.PaintTokens(rt.tokensReader.Peek(), p.Theme())
		m := rt.boundModel
		rtl := rt.rtlReader.Peek()

		// Reveal sweep: pure paint, immediately cancelable c.After pacer, stops
		// cleanly on disabled/hidden/inactive/offscreen/reduced.
		sweepContinued := false
		if m != nil && !rt.reduced.Peek() &&
			rt.revealSweepKey == key && !p.Disabled() && !rt.isDisabledSync() &&
			paintutil.PaintActive(rt.c, bounds, p.Visible()) {
			if rt.revealSweepArmed {
				rt.revealSweepArmed = false
				rt.revealSweep.Trigger(key, p.Now())
			}
			if elapsed, ok := rt.revealSweep.ActiveFor(key, p.Now(), paintutil.RevealSweepDuration); ok {
				ink := paintutil.Color(p.Theme(), tok.Selection.Mark)
				if paintutil.PaintRevealSweep(p, bounds, tok.Radius.Small, elapsed, paintutil.RevealSweepDuration, ink, fileTreeRevealPeakAlpha(tok), rtl) {
					sweepContinued = true
					sweepPainted = true
					if cancelSweepTimer == nil {
						fps := pace.Peek().EffectiveFPS(p.Accelerated())
						d, _ := motion.FrameInterval(float64(fps))
						cancelSweepTimer = rt.c.After(motion.FrameDelayOrDefault(d), func() {
							cancelSweepTimer = nil
							if !rowAlive || !rt.alive || !rowEl.Valid() {
								return
							}
							if rt.reduced.Peek() || rt.revealSweepKey != key ||
								rt.winHidden.Peek() || !rt.winActive.Peek() ||
								rt.isDisabledSync() {
								return
							}
							rowEl.Repaint()
						})
					}
				}
			}
		}
		if !sweepContinued {
			stopSweepTimer()
			sweepPainted = false
		}

		var ring s.Color
		current := rt.cursorSig.Peek() == key
		selected := ui.Untrack(rowSelected)
		if selected && !p.Disabled() {
			paintutil.PaintSelectionMark(p, bounds, tok, rtl, paintutil.SelectionMark{InsetX: 2, InsetY: 5, Width: 2})
		}
		treeFocused := rt.tr != nil && rt.tr.Valid() && ui.Untrack(rt.tr.Focused)
		if current && treeFocused && rt.winActive.Peek() {
			ring = tok.Focus.Ring
		} else if selected && tok.Traits.StrongBorders {
			ring = tok.Selection.Border
		}
		if rowMenuOpen.Peek() {
			ring = tok.Focus.Ring
		}
		if rt.dragOverKeySig.Peek() == key {
			if rt.dragOverValidSig.Peek() {
				ring = tok.Action.Primary
			} else {
				ring = tok.Status.Danger.Text
			}
		}
		if ring.A != 0 {
			paintRowRing(p, bounds, ring)
		}
	})

	// Wake row repaint when visual ring, guides, theme, focus, or sweep state changes.
	var (
		rpInited   bool
		rpRev      uint64
		rpTick     uint64
		rpSweep    uint64
		rpFlags    uint16
		rpTokStamp uint64
	)
	readers.WatchUint64(func() uint64 {
		tick := rt.viewTick.Get()
		sweep := rt.sweepTick.Get()
		tokStamp := paintutil.TokenStamp(rt.tokens())
		var flags uint16
		if rowSelected() {
			flags |= 1 << 0
		}
		if rt.cursorSig.Get() == key {
			flags |= 1 << 1
		}
		if rt.tr != nil && rt.tr.Valid() && rt.tr.Focused() {
			flags |= 1 << 2
		}
		if rt.winActive.Get() {
			flags |= 1 << 3
		}
		if rowMenuOpen.Get() {
			flags |= 1 << 4
		}
		if rt.dragOverKeySig.Get() == key {
			flags |= 1 << 5
		}
		if rt.dragOverValidSig.Get() {
			flags |= 1 << 6
		}
		if rt.rtlReader.Get() {
			flags |= 1 << 7
		}
		if rt.reduced.Get() {
			flags |= 1 << 8
		}
		if !rpInited || tick != rpTick || sweep != rpSweep || flags != rpFlags || tokStamp != rpTokStamp {
			rpInited = true
			rpTick, rpSweep, rpFlags, rpTokStamp = tick, sweep, flags, tokStamp
			rpRev++
		}
		return rpRev
	}, func(_, _ uint64) {
		if rowAlive && rowEl.Valid() {
			rowEl.Repaint()
		}
	})

	var innerDownSeq uint64
	rt.bindRowPointer(rowEl, key, &rowAlive, &innerDownSeq)

	// Prefix: indent + disclosure arrow.
	ui.Box().Style(
		s.Width(func() s.Length {
			_ = rt.viewTick.Get()
			return s.Length(6 + fileTreeIndent*float32(r.Depth()))
		}),
		s.MinHeight(rt.rowHeight),
		s.AlignSelf(s.Stretch),
		s.NoShrink(true),
	)

	arrow := r.Arrow().Style(
		s.Width(fileTreeArrow),
		s.Height(rt.rowHeight),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	rt.bindDisclosureArrow(arrow, key, &rowAlive, &innerDownSeq)
	// TreeBase remounts the row when HasChildren changes.
	if r.HasChildren() {
		arrow.Children(func() { rt.mountDisclosure(r) })
	}

	// Row content area.
	content := ui.Row().Style(
		s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center),
		s.PaddingStart(2), s.PaddingEnd(fileTreeEdge),
		s.MinHeight(rt.rowHeight),
		s.Cursor(func() s.CursorShape {
			if rt.dragOverKeySig.Get() == key && !rt.dragOverValidSig.Get() {
				return s.CursorNotAllowed
			}
			return s.CursorDefault
		}),
	).Tooltip(func() string {
		_ = rt.viewTick.Get()
		m := rt.boundModel
		if m == nil {
			return ""
		}
		n := m.node(key)
		if n == nil {
			return ""
		}
		if n.Ignored {
			return n.Path + "\n" + rt.text("Ignored")
		}
		return n.Path
	})

	// Drag-over and drop target hooks on the row content.
	content.OnDragOver(func(payload filedrag.Payload, over bool) {
		if !rowAlive || !rt.alive {
			return
		}
		rt.handleDragOver(key, payload, over)
	}).OnDrop(func(payload filedrag.Payload, _ ui.Point) {
		if !rowAlive || !rt.alive {
			return
		}
		rt.handleDrop(key, payload)
	})

	supportingInk := func() s.Color {
		tok := rt.tokens()
		return paintutil.SupportingInk(tok, rowFill(), tok.Surface.Canvas)
	}

	content.Children(func() {
		// Split rowMain (context menu target) from caller Trailing slot so
		// Shift+F10 from focused Trailing buttons never fires the row menu.
		rowMain := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center))
		rowMain.Children(func() {
			// File or folder glyph.
			var (
				glyphInited bool
				glyphRev    uint64
				lastGlyph   glyphSpec
			)
			mount.Keyed(func() uint64 {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				var next glyphSpec
				if m != nil {
					if n := m.node(key); n != nil {
						next = glyphSpec{
							icon:      n.Icon,
							directory: n.Directory,
							open:      r.Expanded(),
							name:      n.Name,
							ignored:   n.Ignored,
						}
					} else {
						next.name = pathcore.LiteralBase(m.keys.item(key).Ref.Path)
					}
				}
				if next.icon == nil {
					next.tokStamp = paintutil.TokenStamp(rt.tokens())
				}
				if !glyphInited || next != lastGlyph {
					glyphInited = true
					lastGlyph = next
					glyphRev++
				}
				return glyphRev
			}, func(_ uint64) {
				gk := lastGlyph
				if gk.icon != nil {
					ui.Icon(gk.icon).Style(
						s.Width(16), s.Height(16),
						s.TextColor(supportingInk),
						s.NoShrink(true),
					).AccessHidden(true)
					return
				}
				tok := rt.tokensReader.Peek()
				if tok == nil {
					return
				}
				pal := icons.NewFileTypePalette(*tok, tok.Text.Muted)
				tint := fileTreeIconTint(rt.o.IconTint, gk.ignored)
				if gk.directory {
					pal.DrawFolder(gk.open, 16, tint)
				} else {
					pal.DrawFile(gk.name, 16, tint)
				}
			})

			// Label slot: registers geometry for the persistent inline rename overlay
			// and hides labels while inline-renaming this row.
			isRenaming := func() bool {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				return m != nil && m.editAction == FileTreeRename && m.editKey() == key
			}
			labelSlot := ui.Column().Style(
				s.Grow(1), s.MinWidth(0), s.Justify(s.Center),
				s.MinHeight(func() s.Length {
					if isRenaming() {
						return s.Length(max(rt.rowHeight, 28))
					}
					return 0
				}),
			)
			rt.rowLabelSlots[key] = labelSlot
			slotSize := labelSlot.Size()
			readers.WatchUint64(func() uint64 {
				sz := slotSize.Get()
				return uint64(math.Float32bits(sz.Width))<<32 | uint64(math.Float32bits(sz.Height))
			}, func(_, _ uint64) {
				if !rowAlive || !rt.alive {
					return
				}
				if m := rt.boundModel; m != nil && m.editAction == FileTreeRename && m.editKey() == key {
					rt.labelSlotVer.Set(rt.labelSlotVer.Peek() + 1)
				}
			})
			ui.OnCleanup(func() {
				if rt.rowLabelSlots[key] == labelSlot {
					delete(rt.rowLabelSlots, key)
				}
			})
			labelSlot.Children(func() {
				ui.Show(func() bool { return !isRenaming() }, func() {
					rt.mountRowLabels(key, rowSelected, rowFill, supportingInk)
				})
			})

			// Built-in accessories (Link, Modified, ContainsChanges, Loading/Retry/Unloaded/Partial, ReadOnly, Status).
			rt.mountRowAccessories(key, supportingInk, func() {
				innerDownSeq = rt.pointerDownSeq
				if m := rt.boundModel; m != nil {
					m.dirPress = nil
				}
			})
		})

		// Permanent caller Trailing slot (keyed only by model instance so routine
		// state, selection, expansion, and sibling updates never rebuild controls).
		if rt.o.Trailing != nil {
			trailingW := positiveSize(rt.o.TrailingWidth, 76)
			mount.Keyed(rt.modelIDSig.Get, func(_ uint64) {
				m := rt.boundModel
				if m == nil {
					return
				}
				item := m.keys.item(key)
				ui.Row().Style(
					s.MinWidth(0), s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.End),
					s.Width(trailingW),
				).ObserveInput(func(ev ui.InputEvent) {
					if ev.Button == 0 && ev.Kind == ui.InputPointerDown {
						innerDownSeq = rt.pointerDownSeq
						if bm := rt.boundModel; bm != nil {
							bm.dirPress = nil
						}
					}
				}).OnKey(func(k ui.KeyEvent) bool {
					// Swallow tree navigation/command keys not consumed by the focused
					// trailing child control so they never bubble into ui.TreeBase.
					return isFileTreeBlockedChildKey(k)
				}).Children(func() {
					readers.Untrack(func() {
						rt.o.Trailing(item)
					})
				})
			})
		}

		// Per-row native context menu bound strictly to rowMain (excluding Trailing).
		rowMenuOpenModel := rt.boundModel
		var rowMenuOpenItem Item
		if rowMenuOpenModel != nil {
			rowMenuOpenItem = rowMenuOpenModel.keys.item(key)
		}
		ui.Watch(rowMenuOpen.Get, func(open, _ bool) {
			if open && rt.alive {
				rowMenuOpenModel = rt.boundModel
				if rowMenuOpenModel != nil {
					rowMenuOpenItem = rowMenuOpenModel.keys.item(key)
				} else {
					rowMenuOpenItem = Item{}
				}
			}
		})
		menu.ContextMenu(
			rowMain,
			rowMenuOpen,
			func() []menu.MenuGroup { return rt.fileMenuGroups(key) },
			menu.ContextMenuOptions{
				LabelFunc: func() string { return rt.text("Actions") },
				TitleFunc: func() string {
					_ = rt.viewTick.Get()
					return rt.st.fileName(key)
				},
				DisabledFunc: func() bool {
					_ = rt.viewTick.Get()
					if rt.visualDisabled() {
						return true
					}
					m := rt.boundModel
					return m == nil || m.node(key) == nil
				},
				ReduceMotionFunc: rt.reduced.Get,
				OnAction: func(action string) {
					rt.applyMenuActionForItem(rowMenuOpenModel, key, rowMenuOpenItem, action)
				},
			},
		)
	})
}

func (rt *treeRuntime) bindRowPointer(rowEl ui.Element, key string, rowAlive *bool, innerDownSeq *uint64) {
	// Plain primary click on directory row toggles expansion on clean release
	// (FileTreeFolderClickToggle), immune to drag, cancel, off-row release,
	// modifier clicks, arrow clicks, trailing controls, and secondary/middle
	// capture steal. Inner control presses bind strictly to the single pointer
	// gesture sequence rt.pointerDownSeq so a click on arrow/trailing never
	// swallows the next plain directory click.
	var (
		rowPrimaryPressed bool
		rowPressModel     *fileTreeModel
		rowPressRef       FileRef
	)
	rowEl.OnPointer(func(ev ui.PointerEvent) {
		if !*rowAlive || !rt.alive {
			return
		}
		st, m := rt.st, rt.boundModel
		if st == nil || m == nil {
			return
		}
		if ev.Button != 0 {
			if ev.Kind == ui.PointerPress {
				rowPrimaryPressed = false
				m.dirPress = nil
				rt.multiHeldKey = ""
				rt.multiHeldModel = nil
				if m.drag != nil && m.drag.rt == rt {
					m.drag.pressed = false
					m.drag.active = false
				}
			}
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			m.enterSubmitted = false
			rt.rejectNextTreeChange = false
			fromInner := *innerDownSeq != 0 && *innerDownSeq == rt.pointerDownSeq
			if !fromInner && rt.canActFor(st, m) {
				rowPrimaryPressed = true
				rowPressModel = m
				rowPressRef = st.Ref
			} else {
				rowPrimaryPressed = false
			}
			if rt.o.Multiple && rt.chosenSet.PeekLen() > 1 && rt.chosenSet.PeekHas(key) && ev.Mods == 0 && ev.Clicks < 2 && rt.canActFor(st, m) {
				rt.multiHeldKey = key
				rt.multiHeldModel = m
				rt.multiHeldRef = st.Ref
			} else {
				rt.multiHeldKey = ""
				rt.multiHeldModel = nil
			}
			if d := rt.ensureDragSource(st, m); d != nil {
				d.pressed = true
				d.active = false
			}
			if fromInner || !rt.canActFor(st, m) || ev.Mods != 0 || rt.o.FolderClick == FileTreeFolderClickSelectOnly {
				m.dirPress = nil
				return
			}
			n := m.node(key)
			row, ok := m.Rows[key]
			if !ok || n == nil || !n.Directory || row.Children == nil || (m.editAction == FileTreeRename && m.editKey() == key) {
				m.dirPress = nil
				return
			}
			m.dirPress = &dirClickCandidate{key: key, owner: rt}
		case ui.PointerCancel:
			rowPrimaryPressed = false
			m.dirPress = nil
			rt.multiHeldKey = ""
			rt.multiHeldModel = nil
			rt.rejectNextTreeChange = false
			if m.drag != nil && m.drag.rt == rt {
				m.drag.pressed = false
				m.drag.active = false
			}
			rt.dragActiveSig.Set(false)
		case ui.PointerRelease:
			heldOK := rt.multiHeldKey == key &&
				rt.multiHeldModel == m &&
				st.Ref == rt.multiHeldRef &&
				rt.canActFor(st, m)
			rt.multiHeldKey = ""
			rt.multiHeldModel = nil
			if !heldOK {
				// Reject any deferred SDK multi-select release when capture was
				// stolen by button 1/2, ancestor disabled at 0 frames, or Ref
				// swapped mid-press.
				rt.rejectNextTreeChange = true
				rt.c.Post(func() {
					rt.rejectNextTreeChange = false
				})
			}
			wasDragged := m.drag != nil && m.drag.rt == rt && m.drag.active
			if m.drag != nil && m.drag.rt == rt {
				m.drag.pressed = false
				m.drag.active = false
			}
			rt.dragActiveSig.Set(false)

			validPrimary := rowPrimaryPressed &&
				rowPressModel == m &&
				st.Ref == rowPressRef &&
				!wasDragged &&
				rt.canActFor(st, m)
			rowPrimaryPressed = false

			b := rowEl.LayoutBounds()
			lx, ly, locOK := rowEl.WindowToLocal(ev.Window.X, ev.Window.Y)
			inBounds := locOK && lx >= 0 && ly >= 0 && lx <= b.W && ly <= b.H

			cand := m.dirPress
			m.dirPress = nil

			if validPrimary && inBounds && ev.Clicks == 2 && ev.Mods == 0 && !rt.c.FocusTakesText() {
				rt.submitRow(st, m, key, false)
			}
			if cand == nil || cand.owner != rt || cand.key != key || ev.Mods != 0 {
				return
			}
			if !rt.canActFor(st, m) || rt.o.FolderClick == FileTreeFolderClickSelectOnly || !inBounds {
				return
			}
			rt.toggleDirectory(st, m, key)
		}
	})
}

func (rt *treeRuntime) bindDisclosureArrow(arrow ui.Element, key string, rowAlive *bool, innerDownSeq *uint64) {
	var (
		arrowPressed    bool
		arrowPressModel *fileTreeModel
		arrowPressRef   FileRef
		arrowPressMods  ui.Modifiers
		arrowHasRelease bool
		arrowAllowRel   bool
	)
	// Guard arrow disclosure before openSet is written: require this arrow's own
	// primary press receipt, verify live model, and check synchronous zero-frame
	// availability (DisabledNow / clipped / hidden) before mutating expansion.
	arrow.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				*innerDownSeq = rt.pointerDownSeq
				if m := rt.boundModel; m != nil {
					m.dirPress = nil
				}
				arrowPressed = rt.boundModel != nil && rt.st != nil
				arrowPressModel = rt.boundModel
				if rt.st != nil {
					arrowPressRef = rt.st.Ref
				} else {
					arrowPressRef = FileRef{}
				}
				arrowPressMods = ev.Mods
				arrowHasRelease = false
				arrowAllowRel = false
			} else {
				arrowPressed = false
				arrowPressModel = nil
				arrowHasRelease = false
				arrowAllowRel = false
			}
		case ui.InputPointerUp:
			if ev.Button == 0 {
				arrowHasRelease = true
				arrowAllowRel = arrowPressed &&
					!ev.Canceled &&
					arrowPressModel != nil &&
					rt.boundModel == arrowPressModel &&
					rt.st != nil &&
					rt.st.Ref == arrowPressRef
				arrowPressed = false
				arrowPressModel = nil
			} else {
				arrowPressed = false
				arrowPressModel = nil
			}
		case ui.InputKeyDown:
			arrowHasRelease = false
			arrowAllowRel = false
		}
	}).OnClick(func() {
		if !*rowAlive || !rt.alive || !rt.isAvailableNow() {
			arrowHasRelease = false
			arrowAllowRel = false
			return
		}
		if arrowHasRelease {
			ok := arrowAllowRel
			arrowHasRelease = false
			arrowAllowRel = false
			if !ok {
				return
			}
		}
		st, m := rt.st, rt.boundModel
		if !rt.canActFor(st, m) {
			return
		}
		all := arrowPressMods&fileTreeAllMod() != 0 || rt.c.Modifiers()&fileTreeAllMod() != 0
		rt.setDirectoryOpen(st, m, key, !m.open.Has(key), all)
	})
}

func (rt *treeRuntime) mountRowLabels(
	key string,
	rowSelected func() bool,
	rowFill func() s.Color,
	supportingInk func() s.Color,
) {
	labelColor := func() s.Color {
		_ = rt.viewTick.Get()
		tok := rt.tokens()
		if m := rt.boundModel; m != nil {
			if n := m.node(key); n != nil {
				if n.Ignored {
					return supportingInk()
				}
				if n.Status != "" && n.StatusTone != FileTreeStatusNormal {
					return fileTreeTone(tok, n.StatusTone)
				}
			}
		}
		return tok.Text.Primary
	}
	labelWeight := func() s.Weight {
		_ = rt.viewTick.Get()
		if m := rt.boundModel; m != nil {
			if n := m.node(key); n != nil {
				if n.Directory || m.keys.item(key) == rt.st.Active() {
					return s.Medium
				}
			}
		}
		return s.Regular
	}

	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
		// Primary label (switches cleanly between plain Text and searchmatch highlights).
		ui.DynamicOn(func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m == nil || m.compiledQuery.Empty()
		}, func(emptyQuery bool) {
			if emptyQuery {
				ui.Text(func() string {
					_ = rt.viewTick.Get()
					m := rt.boundModel
					if m == nil {
						return ""
					}
					return m.Rows[key].Label
				}).Style(
					paintutil.BodySize(rt.tokensReader),
					s.FontWeight(labelWeight),
					s.TextColor(labelColor),
					s.SingleLine(true), s.Ellipsis("…"), s.Width(s.Fill),
				)
				return
			}
			searchmatch.TextFunc(func() (string, searchmatch.Query, searchmatch.Options) {
				_ = rt.viewTick.Get()
				tok := rt.tokens()
				m := rt.boundModel
				if m == nil {
					return "", searchmatch.Query{}, searchmatch.Options{}
				}
				label := m.Rows[key].Label
				fill := rowFill()
				sel := rowSelected()
				color := labelColor()
				weight := labelWeight()
				matchStyle, matchBg, matchColor := fileTreeMatchStyle(tok, sel, fill, color)
				return label, m.compiledQuery, searchmatch.Options{
					Mode:            searchmatch.ModeSubstring,
					Size:            tok.Typography.Body,
					Weight:          weight,
					Color:           color,
					MatchColor:      matchColor,
					MatchBackground: matchBg,
					Style:           matchStyle,
				}
			}).Style(s.Width(s.Fill))
		})

		// Matching parent directory path caption for file results under active Search.
		ui.Show(func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			if m == nil || m.compiledQuery.Empty() {
				return false
			}
			n := m.node(key)
			return n != nil && !n.Directory
		}, func() {
			searchmatch.TextFunc(func() (string, searchmatch.Query, searchmatch.Options) {
				_ = rt.viewTick.Get()
				tok := rt.tokens()
				m := rt.boundModel
				if m == nil {
					return "", searchmatch.Query{}, searchmatch.Options{}
				}
				dir := ""
				if n := m.node(key); n != nil {
					dir = pathcore.LiteralDir(n.Path)
				}
				fill := rowFill()
				sel := rowSelected()
				sup := supportingInk()
				matchStyle, matchBg, matchColor := fileTreeMatchStyle(tok, sel, fill, sup)
				return dir, m.compiledQuery, searchmatch.Options{
					Mode:            searchmatch.ModeSubstring,
					Size:            tok.Typography.Caption,
					Color:           sup,
					MatchColor:      matchColor,
					MatchBackground: matchBg,
					Style:           matchStyle,
				}
			}).Style(s.Width(s.Fill))
		})

		// Inline directory/file error caption.
		ui.Show(func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			if m == nil {
				return false
			}
			n := m.node(key)
			return n != nil && n.Error != ""
		}, func() {
			ui.Text(func() string {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				if m == nil {
					return ""
				}
				if n := m.node(key); n != nil {
					return n.Error
				}
				return ""
			}).Style(
				paintutil.DangerCaption(rt.tokensReader),
				s.Width(s.Fill),
			)
		})
	})
}

func (rt *treeRuntime) mountRowAccessories(key string, supportingInk func() s.Color, onInnerPress func()) {
	var (
		accInited bool
		accRev    uint64
		lastAcc   accessorySpec
	)
	mount.Keyed(func() uint64 {
		_ = rt.viewTick.Get()
		m := rt.boundModel
		var next accessorySpec
		if m != nil {
			if n := m.node(key); n != nil {
				retry := n.Directory && n.Error != "" && rt.o.Read != nil
				next = accessorySpec{
					linkTarget:      n.LinkTarget,
					modified:        n.Modified,
					containsChanges: n.Directory && n.ContainsChanges,
					loading:         n.Loading,
					retry:           retry,
					unloaded:        n.Directory && !n.Loaded && !n.Loading && !retry,
					partial:         n.Directory && n.Loaded && n.Partial && !n.Loading && !retry,
					readOnly:        n.ReadOnly,
					status:          n.Status,
					statusLabel:     n.StatusLabel,
					statusTone:      n.StatusTone,
					reduced:         rt.reduced.Get(),
				}
			}
		}
		if !accInited || next != lastAcc {
			accInited = true
			lastAcc = next
			accRev++
		}
		return accRev
	}, func(_ uint64) {
		ak := lastAcc
		if ak.linkTarget == "" && !ak.modified && !ak.containsChanges && !ak.loading && !ak.retry && !ak.unloaded && !ak.partial && !ak.readOnly && ak.status == "" {
			return
		}
		hideForHover := func() float32 {
			_ = rt.hoverActionVer.Get()
			if _, ok := rt.hoverActionSet[key]; ok {
				return 0
			}
			return 1
		}
		slot := func(fade bool, draw func()) {
			attrs := []s.Attr{
				s.MinWidth(fileTreeSlot), s.MinHeight(16), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center),
			}
			if fade {
				attrs = append(attrs, s.Opacity(hideForHover))
			}
			ui.Box().Style(attrs...).Children(draw)
		}

		ui.Row().Style(s.NoShrink(true), s.Gap(0), s.Align(s.Center)).Children(func() {
			if ak.linkTarget != "" {
				slot(false, func() {
					ui.Icon(icons.Link2()).Style(
						s.Width(12), s.Height(12),
						s.TextColor(supportingInk),
					).Tooltip(ak.linkTarget).Label(func() string {
						return rt.text("Link") + ": " + ak.linkTarget
					})
				})
			}
			if ak.modified {
				slot(true, func() {
					label := func() string { return rt.text("Modified") }
					badge.Badge(func() badge.Options {
						return badge.Options{
							Dot:   true,
							Size:  badge.BadgeSmall,
							Color: supportingInk(),
							Label: label(),
						}
					}).Tooltip(label)
				})
			}
			if ak.containsChanges {
				slot(true, func() {
					label := func() string { return rt.text("ContainsChanges") }
					badge.Badge(func() badge.Options {
						return badge.Options{
							Dot:   true,
							Size:  badge.BadgeSmall,
							Tone:  badge.BadgeWarning,
							Label: label(),
						}
					}).Tooltip(label)
				})
			}
			if ak.loading {
				slot(false, func() {
					label := func() string { return rt.text("Loading") }
					if ak.reduced {
						sz := float32(spinner.XSmall)
						box := ui.Box().Style(s.Width(sz), s.Height(sz), s.NoShrink(true)).
							Role(ui.RoleProgress).Range(0, 1, -1).Label(label)
						box.Draw(func(p *ui.Painter, r ui.Rect) {
							var ink s.Color
							readers.Untrack(func() { ink = supportingInk() })
							ink = paintutil.Color(p.Theme(), ink)
							spinnerpaint.PaintArc(p, r, ink, s.Transparent, -math.Pi/2)
						})
					} else {
						spinner.Spinner(spinner.Options{
							Size:      spinner.XSmall,
							ColorFunc: supportingInk,
							LabelFunc: label,
							HideTrack: true,
						})
					}
				})
			} else if ak.retry {
				slot(false, func() {
					readAgain := func() {
						st, m := rt.st, rt.boundModel
						if !rt.canActFor(st, m) || rt.o.Read == nil {
							return
						}
						cur := st.prepare().node(key)
						if cur != nil && cur.Directory && cur.Error != "" && !cur.Loading {
							if read := st.Begin(cur); read.Request != 0 {
								rt.o.Read(read)
							}
						}
					}
					retryBtn := button.IconButton(
						func() string { return rt.text("Retry") },
						icons.RotateCw(),
						button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						},
					).Disabled(func() bool { return rt.offscreenOrHidden() }).Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot))
					rt.bindToolbarButton(retryBtn, func(expected *fileTreeModel) {
						if rt.boundModel == expected {
							readAgain()
						}
					})
					retryBtn.OnKey(func(k ui.KeyEvent) bool {
						if k.Mods == 0 && k.Key == ui.KeyEnter && rt.isAvailableNow() {
							readAgain()
							return true
						}
						return false
					}).ObserveInput(func(ev ui.InputEvent) {
						if ev.Button == 0 && (ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp) {
							onInnerPress()
						}
					})
				})
			} else if ak.unloaded || ak.partial {
				textKey := "Partial"
				if ak.unloaded {
					textKey = "Unloaded"
				}
				ui.Text(func() string { return rt.text(textKey) }).Style(
					paintutil.MutedCaption(rt.tokensReader),
					s.SingleLine(true),
				)
			}
			if ak.readOnly {
				slot(false, func() {
					ui.Icon(icons.Lock()).Style(
						s.Width(12), s.Height(12),
						s.TextColor(supportingInk),
					).Label(func() string { return rt.text("ReadOnly") })
				})
			}
			if ak.status != "" {
				slot(true, func() {
					ui.Text(ak.status).Style(
						s.Font(func() string { return rt.tokens().Typography.MonoFont }),
						paintutil.CaptionSize(rt.tokensReader),
						s.FontWeight(s.Medium),
						s.TextColor(func() s.Color { return fileTreeTone(rt.tokens(), ak.statusTone) }),
						s.SingleLine(true),
					).Tooltip(ak.statusLabel).Label(ak.statusLabel)
				})
			}
		})
	})
}

func fileTreeAllMod() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Alt
	}
	return ui.Shift
}

func isFileTreeBlockedChildKey(k ui.KeyEvent) bool {
	switch k.Key {
	case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown,
		ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown,
		ui.KeyF2, ui.KeyF5, ui.KeyDelete, ui.KeyBackspace,
		ui.KeyContextMenu:
		return true
	case ui.KeySpace:
		return k.Mods == ui.Ctrl
	case ui.KeyF10:
		return k.Mods == ui.Shift
	case ui.KeyA:
		return k.Mods == ui.Cmd || k.Mods == ui.Ctrl
	default:
		return false
	}
}
