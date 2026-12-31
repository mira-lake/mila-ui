package filetree

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
)

type accessorySpec struct {
	file            bool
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
	if n.Directory && n.ContainsChanges {
		parts = append(parts, rt.text("ContainsChanges"))
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return strings.Join(parts, " · ")
}

func (rt *treeRuntime) mountFileRow(key string, r ui.TreeRow) {
	rowEl := r.Element()
	// The grip can be anywhere in the source row. Leave a full row
	// clear even when the pointer is at the bottom of the destination.
	rowEl.DragLook(s.Translate(0, 2*rt.rowHeight))
	rowEl.OnDragging(func(active bool) {
		if !rt.alive {
			return
		}
		if active {
			rt.dragActiveSig.Set(true)
			return
		}
		rt.dragActiveSig.Set(false)
		if rt.boundModel == nil {
			return
		}
		drag := rt.boundModel.drag
		if drag == nil || drag.rt != rt || !drag.issued {
			return
		}
		// The SDK ends dragging immediately before delivering the drop.
		rt.c.Post(func() {
			if rt.alive && rt.boundModel != nil && rt.boundModel.drag == drag {
				rt.cancelIssuedDrag()
			}
		})
	})
	rowMenuOpen := ui.NewSignal(false).OwnedWrite()
	var rowMenuSnap menuOpenSnapshot
	var rowMenuGen uint64
	mounted := &mountedRow{el: rowEl, row: r, menu: rowMenuOpen}
	rt.mountedRows[key] = mounted

	rowAlive := true
	rt.nextHoverInst++
	rowInstID := rt.nextHoverInst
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
		rowMenuGen++
		rowMenuSnap = menuOpenSnapshot{}
		stopSweepTimer()
		if rt.mountedRows[key] == mounted {
			delete(rt.mountedRows, key)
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

	rowSelected := func() bool {
		return r.Selected()
	}

	rowFill := func() s.Color {
		tok := rt.tokens()
		_ = rt.viewTick.Get()
		if rowSelected() {
			return themerecipe.TreeSelectionFill(tok, rt.winActive.Get())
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
	mounted.inView = rowInView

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
			rt.revealSweepKey == key && !p.Disabled() &&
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
			} else {
				rt.clearRevealSweep()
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
		} else if selected {
			ring = tok.Recipes.SelectableRow(true, false, false, false, false).Border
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

	// Wake row repaint when visual ring, guides, theme, focus, window, or sweep state changes.
	type rowPaintSnap struct {
		tick     uint64
		sweep    uint64
		tokStamp uint64
		flags    uint16
	}
	var (
		prevPaintSnap  rowPaintSnap
		paintSnapReady bool
	)
	readers.Watch(func() bool {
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
		if rt.winHidden.Get() {
			flags |= 1 << 4
		}
		if rowMenuOpen.Get() {
			flags |= 1 << 5
		}
		if rt.dragOverKeySig.Get() == key {
			flags |= 1 << 6
			if rt.dragOverValidSig.Get() {
				flags |= 1 << 7
			}
		}
		if rt.rtlReader.Get() {
			flags |= 1 << 8
		}
		if rt.reduced.Get() {
			flags |= 1 << 9
		}
		next := rowPaintSnap{
			tick:     rt.viewTick.Get(),
			sweep:    rt.sweepTick.Get(),
			tokStamp: paintutil.TokenStamp(rt.tokens()),
			flags:    flags,
		}
		if paintSnapReady && next == prevPaintSnap {
			return true
		}
		prevPaintSnap = next
		return false
	}, func() {
		if !paintSnapReady {
			paintSnapReady = true
			return
		}
		if rowEl.Valid() {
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
	// TreeBase remounts the row when HasChildren changes; only bind disclosure
	// interaction on branch rows so leaf gutters pass clicks through to the row.
	if r.HasChildren() {
		rt.bindDisclosureArrow(arrow, key, &rowAlive, &innerDownSeq)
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
	)
	// Tooltip lookup precedes OnPointerMove, so a fresh row must opt back in on entry.
	content.OnHover(func(in bool) {
		if at := rt.pathDropPoint.Peek(); in && at != nil && !content.Bounds().Contains(*at) {
			rt.pathDropPoint.Set(nil)
		}
	}).Tooltip(func() string {
		if rt.editorFocusWithin.Get() || rt.pathDropPoint.Get() != nil && !content.FocusVisible() {
			return ""
		}
		if rt.dragActiveSig.Get() || rt.dragOverKeySig.Get() != "" {
			return ""
		}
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
	}).OnDrop(func(payload filedrag.Payload, at ui.Point) {
		if !rowAlive || !rt.alive {
			return
		}
		rt.handleDrop(key, payload, at)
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
			mount.KeyedUint64(func() uint64 {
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
				pal := icons.NewFileTypePalette(tok, tok.Text.Muted)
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
				return rt.editable && m != nil && m.editAction == FileTreeRename && m.editKey() == key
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
			mounted.label = labelSlot
			labelSlot.Children(func() {
				ui.Show(func() bool { return !isRenaming() }, func() {
					rt.mountRowLabels(key, rowSelected, rowFill, supportingInk)
				})
			})

			// Built-in accessories (Link, Modified, ContainsChanges, Loading/Retry/Unloaded/Partial, ReadOnly, Status).
			rt.mountRowAccessories(key, mounted, supportingInk, func() {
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
			mount.KeyedUint64(rt.modelIDSig.Get, func(_ uint64) {
				m := rt.boundModel
				if m == nil || m.node(key) == nil {
					return
				}
				item := m.keys.item(key)
				trailing := ui.Row().Style(
					s.MinWidth(0), s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.End),
					s.Width(trailingW),
				)
				mount.ObserveInput(trailing, func(ev ui.InputEvent) {
					if ev.Button == 0 && ev.Kind == ui.InputPointerDown {
						innerDownSeq = rt.pointerDownSeq
						if bm := rt.boundModel; bm != nil {
							bm.dirPress = nil
						}
					}
				})
				trailing.OnKey(func(k ui.KeyEvent) bool {
					// Swallow tree navigation/command keys not consumed by the focused
					// trailing child control so they never bubble into ui.TreeBase.
					return isFileTreeBlockedChildKey(k, rt.c.FocusTakesText())
				}).Children(func() {
					readers.Untrack(func() {
						rt.o.Trailing(item)
					})
				})
			})
		}

		// Per-row native context menu bound strictly to rowMain (excluding Trailing).
		ui.Watch(rowMenuOpen.Get, func(open, prev bool) {
			if !rowAlive || !rt.alive {
				return
			}
			if open {
				if m := rt.boundModel; m != nil {
					rowMenuGen++
					rowMenuSnap = m.captureMenuSnapshot(key)
				} else {
					rowMenuGen++
					rowMenuSnap = menuOpenSnapshot{}
				}
			} else if prev {
				gen := rowMenuGen
				rt.c.Post(func() {
					if rowMenuGen == gen && !rowMenuOpen.Peek() {
						rowMenuSnap = menuOpenSnapshot{}
					}
				})
			}
		})
		rowSnapshot := func() menuOpenSnapshot {
			_ = rowMenuOpen.Get()
			_ = rt.viewTick.Get()
			if rowMenuSnap.open {
				return rowMenuSnap
			}
			if m := rt.boundModel; m != nil {
				return m.captureMenuSnapshot(key)
			}
			return menuOpenSnapshot{}
		}
		menu.ContextMenu(
			rowMain,
			rowMenuOpen,
			func() []menu.MenuGroup { return rt.fileMenuGroupsFor(rowSnapshot()) },
			menu.ContextMenuOptions{
				Label: func() string { return rt.text("Actions") },
				Title: func() string { return rt.menuTitleFor(rowSnapshot()) },
				Disabled: func() bool {
					_ = rt.viewTick.Get()
					if rt.visualDisabled() {
						return true
					}
					m := rt.boundModel
					return m == nil || m.node(key) == nil
				},
				OnAction: func(action string) {
					snap := rowMenuSnap
					if !rowMenuOpen.Peek() {
						rowMenuSnap = menuOpenSnapshot{}
					}
					rt.applyMenuActionForSnapshot(snap, action)
				},
			},
		)
	})

	if rt.reverseRow != nil {
		rt.mountRowActions(key, mounted, rowInView)
	}
}
