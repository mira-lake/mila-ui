package filetree

import (
	"math"
	"runtime"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/filedrag"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type accessoryKey struct {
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
	isDir           bool
}

type glyphKey struct {
	icon      *ui.SVG
	directory bool
	open      bool
	name      string
	ignored   bool
}

func (rt *treeRuntime) rowLabelFor(key Item) string {
	_ = rt.viewTick.Get()
	m := rt.boundModel
	if m == nil {
		return ""
	}
	n := m.Nodes[key]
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

func (rt *treeRuntime) mountFileRow(key Item, r ui.TreeRow) {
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
			syncSignal(rt.hoveredRowSig, Item{})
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
		s.Dynamic(func() s.Attr {
			tok := rt.tokens()
			fill := rowFill()
			attrs := [3]s.Attr{
				s.Radius(tok.Radius.Small),
				s.Background(fill),
				s.TextColor(tok.Text.Primary),
			}
			return s.Of(attrs[:]...)
		}),
	)

	// Hover tracking for HoverTrailing sibling overlay. Defer clearing via c.Post
	// scoped to this row's mount instance ID so moving from the row onto the
	// sibling overlay preserves hover and an old unmounted row's queued Post can
	// never clear a newly mounted instance's hover for the same key.
	rowHovered := false
	rowEl.OnHover(func(in bool) {
		if !rowAlive || !rt.alive {
			return
		}
		rowHovered = in
		if in {
			rt.hoveredRowInst = rowInstID
			syncSignal(rt.hoveredRowSig, key)
		} else {
			rt.c.Post(func() {
				if rt.alive && !rowHovered && rt.hoveredRowInst == rowInstID && rt.hoveredRowSig.Peek() == key {
					rt.hoveredRowInst = 0
					syncSignal(rt.hoveredRowSig, Item{})
				}
			})
		}
	})

	// Paint hierarchy guides behind row children.
	rowEl.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if !rowAlive || ui.Untrack(rt.readHideGuides) {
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
		tok := resolvePaintTokens(ui.Untrack(rt.tokens), p.Theme())
		paintRowGuides(p, bounds, m, row, tok.Border, rt.rtlReader.Peek())
	})

	// Paint row ring (focus, OLED strong selection border, open menu, drop target)
	// and pure-paint one-shot reveal sweep over the full row bounds driven by an
	// immediately-cancelable c.After pacer so stop transitions leave zero timers.
	pace := motion.PaceOf(motion.CadenceInteractive)
	rowInView := rowEl.InView(ui.InViewOptions{})
	paintutil.RepaintOnWindowState(rowEl)

	seenRowInView := false
	sweepPainted := false
	type sweepGuardState struct {
		reduced   bool
		highlight bool
		winActive bool
		winHidden bool
		ownDis    bool
		ancDis    bool
		inView    bool
		sweepTick uint64
	}
	sweepGuardInit := false
	ui.Watch(func() sweepGuardState {
		return sweepGuardState{
			reduced:   rt.reduced.Get(),
			highlight: rt.readRevealHighlight(),
			winActive: rt.winActive.Get(),
			winHidden: rt.winHidden.Get(),
			ownDis:    rt.readDisabled(),
			ancDis:    rt.probe.Disabled().Get(),
			inView:    rowInView.Get(),
			sweepTick: rt.sweepTick.Get(),
		}
	}, func(cur, _ sweepGuardState) {
		if cur.inView {
			seenRowInView = true
		}
		if !sweepGuardInit {
			sweepGuardInit = true
			return
		}
		if !rowAlive || !rt.alive {
			stopSweepTimer()
			sweepPainted = false
			return
		}
		m := rt.boundModel
		stop := cur.reduced || !cur.highlight || !cur.winActive || cur.winHidden ||
			cur.ownDis || cur.ancDis || (seenRowInView && !cur.inView) ||
			m == nil || m.revealSweepKey != key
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
		tok := resolvePaintTokens(ui.Untrack(rt.tokens), p.Theme())
		m := rt.boundModel
		rtl := rt.rtlReader.Peek()

		// Reveal sweep: pure paint, immediately cancelable c.After pacer, stops
		// cleanly on disabled/hidden/inactive/offscreen/reduced.
		sweepContinued := false
		if m != nil && !rt.reduced.Peek() && ui.Untrack(rt.readRevealHighlight) &&
			m.revealSweepKey == key && !rt.probe.SyncDisabled() && !rt.liveDisabled() &&
			paintutil.PaintActive(rt.c, bounds, p.Visible()) {
			if m.revealSweepArmed {
				m.revealSweepArmed = false
				m.revealSweep.Trigger(key.ID, p.Now())
			}
			if elapsed, ok := m.revealSweep.ActiveFor(key.ID, p.Now(), paintutil.RevealSweepDuration); ok {
				ink := tok.Selection.Mark
				if pt := p.Theme(); pt != nil {
					ink = pt.Resolve(ink)
				}
				if paintutil.PaintRevealSweep(p, bounds, tok.Radius.Small, elapsed, paintutil.RevealSweepDuration, ink, fileTreeRevealPeakAlpha(tok), rtl) {
					sweepContinued = true
					sweepPainted = true
					if cancelSweepTimer == nil {
						d := fileTreeSweepInterval(pace.Peek(), p.Accelerated())
						cancelSweepTimer = rt.c.After(d, func() {
							cancelSweepTimer = nil
							if !rowAlive || !rt.alive || !rowEl.Valid() {
								return
							}
							if rt.reduced.Peek() || !ui.Untrack(rt.readRevealHighlight) ||
								rt.winHidden.Peek() || !rt.winActive.Peek() ||
								rt.liveDisabled() || rt.probe.SyncDisabled() {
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
	repaintInit := false
	ui.Watch(func() struct {
		tick      uint64
		sweep     uint64
		selected  bool
		current   bool
		focused   bool
		winActive bool
		menuOpen  bool
		dropOver  bool
		dropValid bool
		rtl       bool
		hideGuide bool
		reduced   bool
		tok       any
	} {
		focused := rt.tr != nil && rt.tr.Valid() && rt.tr.Focused()
		return struct {
			tick      uint64
			sweep     uint64
			selected  bool
			current   bool
			focused   bool
			winActive bool
			menuOpen  bool
			dropOver  bool
			dropValid bool
			rtl       bool
			hideGuide bool
			reduced   bool
			tok       any
		}{
			tick:      rt.viewTick.Get(),
			sweep:     rt.sweepTick.Get(),
			selected:  rowSelected(),
			current:   rt.cursorSig.Get() == key,
			focused:   focused,
			winActive: rt.winActive.Get(),
			menuOpen:  rowMenuOpen.Get(),
			dropOver:  rt.dragOverKeySig.Get() == key,
			dropValid: rt.dragOverValidSig.Get(),
			rtl:       rt.rtlReader.Get(),
			hideGuide: rt.readHideGuides(),
			reduced:   rt.reduced.Get(),
			tok:       rt.tokens(),
		}
	}, func(_, _ struct {
		tick      uint64
		sweep     uint64
		selected  bool
		current   bool
		focused   bool
		winActive bool
		menuOpen  bool
		dropOver  bool
		dropValid bool
		rtl       bool
		hideGuide bool
		reduced   bool
		tok       any
	}) {
		if repaintInit && rowAlive && rowEl.Valid() {
			rowEl.Repaint()
		}
		repaintInit = true
	})

	// Plain primary click on directory row toggles expansion on clean release
	// (FileTreeFolderClickToggle), immune to drag, cancel, off-row release,
	// modifier clicks, arrow clicks, trailing controls, and secondary/middle
	// capture steal. Inner control presses bind strictly to the single pointer
	// gesture sequence rt.pointerDownSeq so a click on arrow/trailing never
	// swallows the next plain directory click.
	var (
		innerDownSeq      uint64
		rowPrimaryPressed bool
		rowPressGen       uint64
		rowPressState     *State
		rowPressRef       FileRef
	)
	rowEl.OnPointer(func(ev ui.PointerEvent) {
		if !rowAlive || !rt.alive {
			return
		}
		st, m := rt.boundState, rt.boundModel
		if st == nil || m == nil {
			return
		}
		if ev.Button != 0 {
			if ev.Kind == ui.PointerPress {
				rowPrimaryPressed = false
				m.dirPress = nil
				rt.multiHeldKey = Item{}
				rt.multiHeldState = nil
				if m.drag != nil {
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
			fromInner := innerDownSeq != 0 && innerDownSeq == rt.pointerDownSeq
			if !fromInner && rt.canActFor(st, m) {
				rowPrimaryPressed = true
				rowPressGen = rt.ownerGen.Peek()
				rowPressState = st
				rowPressRef = st.Ref
			} else {
				rowPrimaryPressed = false
			}
			if ui.Untrack(rt.readMultiple) && rt.chosenSet.PeekLen() > 1 && rt.chosenSet.PeekHas(key) && ev.Mods == 0 && ev.Clicks < 2 && rt.canActFor(st, m) {
				rt.multiHeldKey = key
				rt.multiHeldGen = rt.ownerGen.Peek()
				rt.multiHeldState = st
				rt.multiHeldRef = st.Ref
			} else {
				rt.multiHeldKey = Item{}
				rt.multiHeldState = nil
			}
			if d := rt.ensureDragSource(st, m); d != nil {
				d.pressed = true
				d.active = false
			}
			if fromInner {
				m.dirPress = nil
				return
			}
			if !rt.canActFor(st, m) {
				m.dirPress = nil
				return
			}
			if ev.Mods != 0 || ui.Untrack(rt.readFolderClick) == FileTreeFolderClickSelectOnly {
				m.dirPress = nil
				return
			}
			n := m.Nodes[key]
			row, ok := m.Rows[key]
			if !ok || n == nil || !n.Directory || row.Children == nil || (m.Edit == key && m.editAction == FileTreeRename) {
				m.dirPress = nil
				return
			}
			m.dirPressGen++
			m.dirPress = &dirClickCandidate{key: key, gen: m.dirPressGen}
		case ui.PointerCancel:
			rowPrimaryPressed = false
			m.dirPress = nil
			rt.multiHeldKey = Item{}
			rt.multiHeldState = nil
			rt.rejectNextTreeChange = false
			if m.drag != nil {
				m.drag.pressed = false
				m.drag.active = false
			}
			syncSignal(rt.dragActiveSig, false)
		case ui.PointerRelease:
			heldOK := rt.multiHeldKey == key &&
				rt.multiHeldGen == rt.ownerGen.Peek() &&
				rt.multiHeldState == st &&
				rt.liveState() == st &&
				st.Ref == rt.multiHeldRef &&
				rt.canActFor(st, m)
			rt.multiHeldKey = Item{}
			rt.multiHeldState = nil
			if !heldOK {
				// Reject any deferred SDK multi-select release (list.go:386) when
				// capture was stolen by button 1/2, ancestor disabled at 0 frames,
				// or StateFunc/Ref swapped mid-press.
				rt.rejectNextTreeChange = true
				rt.c.Post(func() {
					rt.rejectNextTreeChange = false
				})
			}
			wasDragged := m.drag != nil && m.drag.active
			if m.drag != nil {
				m.drag.pressed = false
				m.drag.active = false
			}
			syncSignal(rt.dragActiveSig, false)

			validPrimary := rowPrimaryPressed &&
				rowPressGen == rt.ownerGen.Peek() &&
				rowPressState == st &&
				rt.liveState() == st &&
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
			if cand == nil || cand.key != key || cand.dragged || ev.Mods != 0 {
				return
			}
			if !rt.canActFor(st, m) || ui.Untrack(rt.readFolderClick) == FileTreeFolderClickSelectOnly {
				return
			}
			if !inBounds {
				return
			}
			rt.toggleDirectory(st, m, key)
		}
	})

	// Prefix: indent + disclosure arrow.
	ui.Box().Style(
		s.Dynamic(func() s.Attr {
			_ = rt.viewTick.Get()
			depth := r.Depth()
			h := fileTreeRowHeight(rt.readDensity())
			return s.Of(
				s.Width(6+fileTreeIndent*float32(depth)),
				s.MinHeight(h),
				s.AlignSelf(s.Stretch),
				s.NoShrink(true),
			)
		}),
	)

	arrow := r.Arrow().Style(
		s.Dynamic(func() s.Attr {
			h := fileTreeRowHeight(rt.readDensity())
			return s.Of(
				s.Width(fileTreeArrow),
				s.Height(h),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
			)
		}),
	)
	var (
		arrowPressed    bool
		arrowPressGen   uint64
		arrowPressState *State
		arrowPressRef   FileRef
		arrowPressMods  ui.Modifiers
		arrowHasRelease bool
		arrowAllowRel   bool
	)
	// Guard arrow disclosure before openSet is written: require this arrow's own
	// primary press receipt, verify live owner, and check synchronous zero-frame
	// availability (SyncDisabled / clipped / hidden) before mutating expansion.
	arrow.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				innerDownSeq = rt.pointerDownSeq
				if m := rt.boundModel; m != nil {
					m.dirPress = nil
				}
				st := rt.liveState()
				arrowPressed = st != nil && st == rt.boundState
				arrowPressGen = rt.ownerGen.Peek()
				arrowPressState = st
				if st != nil {
					arrowPressRef = st.Ref
				} else {
					arrowPressRef = FileRef{}
				}
				arrowPressMods = ev.Mods
				arrowHasRelease = false
				arrowAllowRel = false
			} else {
				arrowPressed = false
				arrowPressState = nil
				arrowHasRelease = false
				arrowAllowRel = false
			}
		case ui.InputPointerUp:
			if ev.Button == 0 {
				arrowHasRelease = true
				st := rt.liveState()
				arrowAllowRel = arrowPressed &&
					!ev.Canceled &&
					arrowPressGen == rt.ownerGen.Peek() &&
					arrowPressState != nil &&
					st == arrowPressState &&
					st.Ref == arrowPressRef
				arrowPressed = false
				arrowPressState = nil
			} else {
				arrowPressed = false
				arrowPressState = nil
			}
		case ui.InputKeyDown:
			arrowHasRelease = false
			arrowAllowRel = false
		}
	}).OnClick(func() {
		if !rowAlive || !rt.alive || !rt.isAvailableNow() {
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
		st, m := rt.boundState, rt.boundModel
		if !rt.canActFor(st, m) {
			return
		}
		all := arrowPressMods&fileTreeAllMod() != 0 || rt.c.Modifiers()&fileTreeAllMod() != 0
		rt.setDirectoryOpen(st, m, key, !m.open.Has(key), all)
	})
	arrow.Children(func() {
		ui.Show(func() bool {
			_ = rt.viewTick.Get()
			return r.HasChildren()
		}, func() {
			ui.Icon(func() *ui.SVG {
				if r.Expanded() {
					return icons.ChevronDown()
				}
				if rt.rtlReader.Get() {
					return icons.ChevronLeft()
				}
				return icons.ChevronRight()
			}).Style(
				s.Width(14), s.Height(14),
				s.TextColor(func() s.Color { return rt.tokens().Text.Muted }),
			).AccessHidden(true)
		})
	})

	// Row content area.
	content := ui.Row().Style(
		s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center),
		s.PaddingStart(2), s.PaddingEnd(fileTreeEdge),
		s.Dynamic(func() s.Attr {
			h := fileTreeRowHeight(rt.readDensity())
			attrs := [2]s.Attr{s.MinHeight(h), s.Cursor(s.CursorDefault)}
			if rt.dragOverKeySig.Get() == key && !rt.dragOverValidSig.Get() {
				attrs[1] = s.Cursor(s.CursorNotAllowed)
			}
			return s.Of(attrs[:]...)
		}),
	).Tooltip(func() string {
		_ = rt.viewTick.Get()
		m := rt.boundModel
		if m == nil {
			return ""
		}
		n := m.Nodes[key]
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
		return fileTreeSupportingInk(rt.tokens(), rowFill())
	}

	content.Children(func() {
		// Split rowMain (context menu target) from caller Trailing slot so
		// Shift+F10 from focused Trailing buttons never fires the row menu.
		rowMain := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center))
		rowMain.Children(func() {
			// File or folder glyph.
			ui.DynamicOn(func() glyphKey {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				var n *FileNode
				if m != nil {
					n = m.Nodes[key]
				}
				if n == nil {
					return glyphKey{name: pathcore.LiteralBase(key.Ref.Path)}
				}
				return glyphKey{
					icon:      n.Icon,
					directory: n.Directory,
					open:      r.Expanded(),
					name:      n.Name,
					ignored:   n.Ignored,
				}
			}, func(gk glyphKey) {
				if gk.icon != nil {
					ui.Icon(gk.icon).Style(
						s.Width(16), s.Height(16),
						s.TextColor(supportingInk),
						s.NoShrink(true),
					).AccessHidden(true)
					return
				}
				// Keep palette reactive to theme tokens and IconTint.
				ui.DynamicOn(func() struct {
					tok  *theme.Tokens
					tint theme.Tint
				} {
					return struct {
						tok  *theme.Tokens
						tint theme.Tint
					}{
						tok:  rt.tokens(),
						tint: fileTreeIconTint(rt.readIconTint(), gk.ignored),
					}
				}, func(pt struct {
					tok  *theme.Tokens
					tint theme.Tint
				}) {
					tok := pt.tok
					if tok == nil {
						return
					}
					pal := icons.NewFileTypePalette(*tok, tok.Text.Muted)
					if gk.directory {
						pal.DrawFolder(gk.open, 16, pt.tint)
					} else {
						pal.DrawFile(gk.name, 16, pt.tint)
					}
				})
			})

			// Label slot: registers geometry for the persistent inline rename overlay
			// and hides labels while inline-renaming this row.
			isRenaming := func() bool {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				return m != nil && m.Edit == key && m.editAction == FileTreeRename
			}
			labelSlot := ui.Column().Style(
				s.Grow(1), s.MinWidth(0), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					if isRenaming() {
						return s.MinHeight(max(fileTreeRowHeight(rt.readDensity()), 28))
					}
					return s.Attr{}
				}),
			)
			rt.rowLabelSlots[key] = labelSlot
			slotSize := labelSlot.Size()
			ui.Watch(slotSize.Get, func(_ ui.Size, _ ui.Size) {
				if !rowAlive || !rt.alive {
					return
				}
				if m := rt.boundModel; m != nil && m.Edit == key && m.editAction == FileTreeRename {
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

		// Permanent caller Trailing slot (keyed by closure version, NOT viewTick,
		// so sibling edits never rebuild focused trailing controls).
		type trailingSlotKey struct {
			has      bool
			ver      uint64
			ownerGen uint64
		}
		ui.DynamicOn(func() trailingSlotKey {
			entry := rt.readTrailing()
			if entry.fn == nil {
				return trailingSlotKey{}
			}
			return trailingSlotKey{has: true, ver: entry.ver, ownerGen: rt.ownerGen.Get()}
		}, func(tk trailingSlotKey) {
			if !tk.has {
				return
			}
			entry := ui.Untrack(rt.readTrailing)
			if entry.fn == nil {
				return
			}
			ui.Row().Style(
				s.MinWidth(0), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.End),
				s.Width(func() s.Length { return s.Length(positiveSize(rt.readTrailingWidth(), 76)) }),
			).ObserveInput(func(ev ui.InputEvent) {
				if ev.Button == 0 && ev.Kind == ui.InputPointerDown {
					innerDownSeq = rt.pointerDownSeq
					if m := rt.boundModel; m != nil {
						m.dirPress = nil
					}
				}
			}).OnKey(func(k ui.KeyEvent) bool {
				// Swallow tree navigation/command keys not consumed by the focused
				// trailing child control so they never bubble into ui.TreeBase.
				return isFileTreeBlockedChildKey(k)
			}).Children(func() {
				ui.Untrack(func() struct{} {
					entry.fn(key)
					return struct{}{}
				})
			})
		})

		// Per-row native context menu bound strictly to rowMain (excluding Trailing).
		rowMenuOpenGen := rt.ownerGen.Peek()
		ui.Watch(rowMenuOpen.Get, func(open, _ bool) {
			if open && rt.alive {
				rowMenuOpenGen = rt.ownerGen.Peek()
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
					return rt.boundState.fileName(key)
				},
				DisabledFunc: func() bool {
					_ = rt.viewTick.Get()
					if rt.visualDisabled() {
						return true
					}
					m := rt.boundModel
					return m == nil || m.Nodes[key] == nil
				},
				ReduceMotionFunc: rt.reduced.Get,
				OnAction: func(action string) {
					rt.applyMenuAction(rowMenuOpenGen, key, action)
				},
			},
		)
	})
}

func (rt *treeRuntime) mountRowLabels(
	key Item,
	rowSelected func() bool,
	rowFill func() s.Color,
	supportingInk func() s.Color,
) {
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
					s.Dynamic(func() s.Attr {
						_ = rt.viewTick.Get()
						tok := rt.tokens()
						m := rt.boundModel
						color := tok.Text.Primary
						weight := s.Regular
						if m != nil {
							if n := m.Nodes[key]; n != nil {
								if n.Ignored {
									color = supportingInk()
								} else if n.Status != "" && n.StatusTone != FileTreeStatusNormal {
									color = fileTreeTone(tok, n.StatusTone)
								}
								if n.Directory || key == rt.readActive() {
									weight = s.Medium
								}
							}
						}
						return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(weight), s.TextColor(color))
					}),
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
				n := m.Nodes[key]
				label := m.Rows[key].Label
				fill := rowFill()
				sel := rowSelected()
				color := tok.Text.Primary
				weight := s.Regular
				if n != nil {
					if n.Ignored {
						color = supportingInk()
					} else if n.Status != "" && n.StatusTone != FileTreeStatusNormal {
						color = fileTreeTone(tok, n.StatusTone)
					}
					if n.Directory || key == rt.readActive() {
						weight = s.Medium
					}
				}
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
			n := m.Nodes[key]
			return n != nil && !n.Directory
		}, func() {
			searchmatch.TextFunc(func() (string, searchmatch.Query, searchmatch.Options) {
				_ = rt.viewTick.Get()
				tok := rt.tokens()
				m := rt.boundModel
				if m == nil {
					return "", searchmatch.Query{}, searchmatch.Options{}
				}
				n := m.Nodes[key]
				dir := ""
				if n != nil {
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
			n := m.Nodes[key]
			return n != nil && n.Error != ""
		}, func() {
			ui.Text(func() string {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				if m == nil {
					return ""
				}
				if n := m.Nodes[key]; n != nil {
					return n.Error
				}
				return ""
			}).Style(
				s.Dynamic(func() s.Attr {
					tok := rt.tokens()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text))
				}),
				s.Width(s.Fill),
			)
		})
	})
}

func (rt *treeRuntime) mountRowAccessories(key Item, supportingInk func() s.Color, onInnerPress func()) {
	ui.DynamicOn(func() accessoryKey {
		_ = rt.viewTick.Get()
		m := rt.boundModel
		if m == nil {
			return accessoryKey{}
		}
		n := m.Nodes[key]
		if n == nil {
			return accessoryKey{}
		}
		retry := n.Directory && n.Error != "" && rt.o.Read != nil
		return accessoryKey{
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
			isDir:           n.Directory,
		}
	}, func(ak accessoryKey) {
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
							ink := ui.Untrack(supportingInk)
							if pt := p.Theme(); pt != nil {
								ink = pt.Resolve(ink)
							}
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
						st, m := rt.boundState, rt.boundModel
						if !rt.canActFor(st, m) || rt.o.Read == nil {
							return
						}
						cur := st.prepare(ui.Untrack(rt.readCompact)).Nodes[key]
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
							Variant:          button.Quiet,
							Size:             button.Small,
							DisabledFunc:     rt.visualDisabled,
							ReduceMotionFunc: rt.reduced.Get,
						},
					).Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot))
					rt.bindToolbarButton(retryBtn, func(gen uint64) {
						if rt.ownerGen.Peek() == gen {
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
					s.Dynamic(func() s.Attr {
						tok := rt.tokens()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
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
						s.Dynamic(func() s.Attr {
							tok := rt.tokens()
							return s.Of(
								s.Font(tok.Typography.MonoFont),
								s.FontSize(tok.Typography.Caption),
								s.FontWeight(s.Medium),
								s.TextColor(fileTreeTone(tok, ak.statusTone)),
							)
						}),
						s.SingleLine(true),
					).Tooltip(ak.statusLabel).Label(ak.statusLabel)
				})
			}
		})
	})
}

func fileTreeSweepInterval(pace motion.FramePace, accelerated bool) time.Duration {
	if fps := pace.EffectiveFPS(accelerated); fps > 0 {
		d := time.Duration(float64(time.Second) / float64(fps))
		if d > 0 {
			return d
		}
	}
	return 16 * time.Millisecond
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
