package reorderlist

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	rowColorTransition = &ui.Transition{
		Animation: ui.Animation{Duration: theme.DurationFast},
		Colors:    true,
	}
	gripColorTransition = &ui.Transition{
		Animation: ui.Animation{Duration: 110 * time.Millisecond},
		Colors:    true,
	}
)

// rowViewState captures one row's per-update presentation and policy snapshot.
// Stored directly on *rowRecord and broadcast via a scalar uint64 revision
// signal so zero custom Signal[rowViewState] monomorphization is emitted.
type rowViewState struct {
	index        int
	item         Item
	isHeader     bool
	header       groupHeaderMeta
	prevIsHeader bool
	displayOrd   int
	handlePos    int
	handleTotal  int
	groupTitle   string

	rowReorderable bool
	pinnedRow      bool
	selectedRow    bool

	disabled  bool
	available bool
	reduced   bool
	narrow    bool

	visActive      bool
	showTopDivider bool

	isLifted            bool
	isPressed           bool
	isDisallowed        bool
	isDropGlow          bool
	zIndex              int
	keyboardFocusActive bool

	isTargetGroup     bool
	isDisallowedGroup bool

	hasLead   bool
	leadVer   uint64
	hasBody   bool
	bodyVer   uint64
	hasTrail  bool
	trailVer  uint64
	hasAct    bool
	actVer    uint64
	hasHdrAct bool
	hdrActVer uint64
}

func rowViewStateEqual(a, b rowViewState) bool {
	if a.index != b.index ||
		a.isHeader != b.isHeader || a.prevIsHeader != b.prevIsHeader ||
		a.displayOrd != b.displayOrd ||
		a.handlePos != b.handlePos || a.handleTotal != b.handleTotal ||
		a.groupTitle != b.groupTitle ||
		a.rowReorderable != b.rowReorderable || a.pinnedRow != b.pinnedRow || a.selectedRow != b.selectedRow ||
		a.disabled != b.disabled || a.available != b.available || a.reduced != b.reduced || a.narrow != b.narrow ||
		a.visActive != b.visActive || a.showTopDivider != b.showTopDivider ||
		a.isLifted != b.isLifted || a.isPressed != b.isPressed || a.isDisallowed != b.isDisallowed ||
		a.isDropGlow != b.isDropGlow || a.zIndex != b.zIndex || a.keyboardFocusActive != b.keyboardFocusActive ||
		a.isTargetGroup != b.isTargetGroup || a.isDisallowedGroup != b.isDisallowedGroup ||
		a.hasLead != b.hasLead || a.leadVer != b.leadVer ||
		a.hasBody != b.hasBody || a.bodyVer != b.bodyVer ||
		a.hasTrail != b.hasTrail || a.trailVer != b.trailVer ||
		a.hasAct != b.hasAct || a.actVer != b.actVer ||
		a.hasHdrAct != b.hasHdrAct || a.hdrActVer != b.hdrActVer {
		return false
	}
	if a.item.ID != b.item.ID || a.item.Revision != b.item.Revision || a.item.Title != b.item.Title || a.item.Detail != b.item.Detail ||
		a.item.Icon != b.item.Icon || a.item.Disabled != b.item.Disabled {
		return false
	}
	if a.isHeader {
		ah, bh := a.header, b.header
		if ah.id != bh.id || ah.revision != bh.revision || ah.title != bh.title || ah.description != bh.description ||
			ah.icon != bh.icon || ah.count != bh.count || ah.rejectIncoming != bh.rejectIncoming ||
			ah.emptyMessage != bh.emptyMessage || ah.collapsed != bh.collapsed {
			return false
		}
	}
	return true
}

type rowRecord struct {
	rowEl              ui.Element
	gripEl             ui.Element
	surfaceEl          ui.Element
	poseY              *ui.Animated
	hoveredSig         *ui.Signal[bool]
	gripEnabledApplied bool
	snap               rowViewState
	rev                *ui.Signal[uint64]
}

func (r *rowRecord) get() *rowViewState {
	_ = r.rev.Get()
	return &r.snap
}

func (r *rowRecord) peek() *rowViewState {
	return &r.snap
}

func (r *rowRecord) set(next rowViewState) {
	if rowViewStateEqual(r.snap, next) {
		return
	}
	r.snap = next
	r.rev.Set(r.rev.Peek() + 1)
}

func bindClickReleaseCheck(el ui.Element) func() bool {
	blocked := mount.GuardPassiveRelease(el)
	return func() bool { return !blocked() }
}

func (ctrl *listController) mountRow(key string) {
	initSnap := ctrl.initialRowViewState(key)
	rec := &rowRecord{
		poseY:      ui.NewAnimated(0, neighborSpring),
		hoveredSig: ui.NewSignal(false).OwnedWrite(),
		snap:       initSnap,
		rev:        ui.NewSignal[uint64](0).OwnedWrite(),
	}
	ctrl.rows[key] = rec
	ui.OnCleanup(func() {
		if ctrl.rows[key] == rec {
			delete(ctrl.rows, key)
		}
		if ctrl.ptr.active && ctrl.ptr.sourceEl != (ui.Element{}) &&
			(ctrl.ptr.sourceEl == rec.gripEl || ctrl.ptr.sourceEl == rec.surfaceEl) {
			ctrl.abortDetachedPointerGesture()
		}
		rec.rowEl = ui.Element{}
		rec.gripEl = ui.Element{}
		rec.surfaceEl = ui.Element{}
	})

	if initSnap.isHeader {
		ctrl.mountGroupHeaderRow(rec)
		return
	}
	ctrl.mountItemRow(rec)
	if ctrl.curState != nil && initSnap.item.ID != "" &&
		(ctrl.curState.focus.PendingFocusID == initSnap.item.ID || ctrl.curState.focus.RevealID == initSnap.item.ID) {
		ctrl.consumePendingFocusAndReveal()
	}
}

func (ctrl *listController) mountItemRow(rec *rowRecord) {
	tokens := ctrl.tokens
	dirReader := ctrl.dirReader
	opts := ctrl.opts
	flatSurface := opts.Surface == SurfaceInset || opts.Surface == SurfaceFlush

	row := ui.Row().Role(ui.RoleListItem)
	if opts.OnSelect != nil || opts.SelectedID != nil {
		row.AccessSelected(func() bool { return rec.get().selectedRow })
	}
	rec.rowEl = row

	row.OnHover(func(in bool) {
		rec.hoveredSig.Set(in)
	})

	// Attach LivePose ONCE outside s.Dynamic so drag/FLIP/neighbor springs move
	// purely in paint frames (Made == 0, Measured == 0).
	row.Style(
		ui.LivePose(ui.AnimatedPose{Y: rec.poseY}),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Origin(0.5, 0.5),
		s.Dynamic(func() s.Attr {
			st := rec.get()
			tok := tokens.Get()
			hovered := !st.visActive && rec.hoveredSig.Get()
			minRowH, _ := reordercore.RowSizing(opts.Compact, st.narrow)
			stackAcc := !opts.Compact && st.narrow && (st.hasTrail || st.hasAct)

			var padAttr s.Attr
			switch {
			case opts.Compact:
				padAttr = s.Of(s.Gap(8), s.Padding(3, 0), s.PaddingStart(3), s.PaddingEnd(8), s.Align(s.Center))
			case stackAcc:
				padAttr = s.Of(s.Gap(8), s.Padding(8, 0), s.PaddingStart(8), s.PaddingEnd(12), s.Align(s.Start))
			case st.narrow:
				padAttr = s.Of(s.Gap(8), s.Padding(7, 0), s.PaddingStart(7), s.PaddingEnd(12), s.Align(s.Center))
			default:
				padAttr = s.Of(s.Gap(10), s.Padding(7, 0), s.PaddingStart(7), s.PaddingEnd(14), s.Align(s.Center))
			}

			var attrs []s.Attr
			attrs = append(attrs, s.MinHeight(minRowH), padAttr)
			if st.zIndex != 0 {
				attrs = append(attrs, s.ZIndex(st.zIndex))
			}
			if st.isLifted {
				cur := s.CursorGrabbing
				if st.isDisallowed {
					cur = s.CursorNotAllowed
				}
				attrs = append(attrs, s.Cursor(cur))
			}

			if st.isLifted || st.isPressed {
				selection := reorderSelection(tok, opts.Accent)
				fill, border, sh := tok.Surface.Raised, selection.Border, tok.Shadow.Card
				if st.isLifted {
					fill, border, sh = tok.Surface.Overlay, selection.Mark, tok.Shadow.Floating
				}
				if st.isDisallowed {
					border = tok.Status.Danger.Mark
				}
				if fill == tok.Surface.Canvas {
					fill = tok.Surface.Hover
				}
				attrs = append(attrs, s.Radius(tok.Radius.Panel), s.Background(fill))
				if tok.Border.TopHighlight.A != 0 {
					attrs = append(attrs, s.Shadow(sh.BoxShadow(), s.BoxShadow{Y: 1, Color: tok.Border.TopHighlight, Inset: true}))
				} else {
					attrs = append(attrs, sh.Attr())
				}
				if !flatSurface {
					attrs = append(attrs, s.BorderWidth(1), s.BorderColor(border))
				}
			} else if flatSurface {
				attrs = append(attrs, s.Radius(0), s.Shadow(s.BoxShadow{}))
				if st.selectedRow {
					selection := reorderSelection(tok, opts.Accent)
					fill := selection.Surface
					if hovered && !st.disabled {
						fill = selection.SurfaceHover
					}
					attrs = append(attrs, s.Background(fill), themerecipe.StrokeControlRadius(tok))
				} else if hovered && !st.disabled {
					attrs = append(attrs, s.Background(tok.Surface.Hover))
				} else {
					attrs = append(attrs, s.Background(tok.RestingSurface(s.Transparent)))
				}
			} else {
				edge := tok.InsetBorder()
				fill := tok.Surface.Raised
				if st.selectedRow {
					selection := reorderSelection(tok, opts.Accent)
					trayBg := resolveTrayBg(tok, opts.Surface)
					fill = selection.Surface
					if hovered && !st.disabled {
						fill = selection.SurfaceHover
					}
					bg := theme.Composite(paintutil.Color(tok.Native, fill), paintutil.Color(tok.Native, trayBg))
					edge = selectionEdge(tok, selection, opts.Accent, bg)
				} else if hovered && !st.disabled {
					edge = tok.Border.Control
				}
				if st.isDropGlow {
					edge = reorderSelection(tok, opts.Accent).Mark
				}
				attrs = append(attrs,
					s.Radius(tok.Radius.Panel),
					s.BorderWidth(1),
					s.BorderColor(edge),
					s.Background(fill),
					tok.Shadow.LightSubtle.Attr(),
				)
			}

			if !st.reduced {
				attrs = append(attrs, ui.Animate(rowColorTransition))
			}
			return s.Of(attrs...)
		}),
	)

	// Repaint row overlay whenever visual state, hover, tokens, or direction changes.
	type rowPaintSnap struct {
		flags uint64
		idx   int
		dir   ui.Direction
		tok   uint64
	}
	paintutil.RepaintOn(func() any {
		st := rec.get()
		var flags uint64
		if st.selectedRow {
			flags |= 1 << 0
		}
		if st.isLifted {
			flags |= 1 << 1
		}
		if st.isPressed {
			flags |= 1 << 2
		}
		if st.isDisallowed {
			flags |= 1 << 3
		}
		if st.isDropGlow {
			flags |= 1 << 4
		}
		if st.visActive {
			flags |= 1 << 5
		}
		if st.showTopDivider {
			flags |= 1 << 6
		}
		if rec.hoveredSig.Get() {
			flags |= 1 << 7
		}
		return rowPaintSnap{
			flags: flags,
			idx:   st.index,
			dir:   dirReader.Get(),
			tok:   paintutil.TokenStamp(tokens.Get()),
		}
	}, row)

	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		st := rec.peek()
		if !flatSurface && !st.selectedRow {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		rtl := dirReader.Peek() == ui.RightToLeft

		// Lifted / pressed / dropGlow overlays on flat surfaces.
		if st.isLifted || st.isPressed {
			selection := reorderSelection(tok, opts.Accent)
			var mark s.Color
			if st.selectedRow {
				mark = selection.Mark
			}
			if flatSurface {
				border := selection.Border
				if st.isLifted {
					border = selection.Mark
				}
				if st.isDisallowed {
					border = tok.Status.Danger.Mark
				}
				paintRowOverlay(p, r, tok, paintutil.Color(p.Theme(), border), tok.Radius.Panel, mark, 2, rtl)
			} else if st.selectedRow {
				paintRowOverlay(p, r, tok, s.Color{}, tok.Radius.Control, mark, 2, rtl)
			}
			return
		}
		if st.isDropGlow && flatSurface {
			selection := reorderSelection(tok, opts.Accent)
			var mark s.Color
			if st.selectedRow {
				mark = selection.Mark
			}
			paintRowOverlay(p, r, tok, paintutil.Color(p.Theme(), selection.Mark), tok.Radius.Panel, mark, 2, rtl)
			return
		}

		if flatSurface {
			if st.selectedRow {
				selection := reorderSelection(tok, opts.Accent)
				hovered := !st.visActive && rec.hoveredSig.Peek()
				ovEdge, markInset := themerecipe.FlatSelectedRowOverlay(tok, p.Theme(), selection, opts.Accent, opts.Surface == SurfaceFlush, opts.Surface == SurfaceInset, hovered, st.disabled)
				paintRowOverlay(p, r, tok, ovEdge, tok.Radius.Control, selection.Mark, markInset, rtl)
			}
			if st.showTopDivider {
				insetX := float32(12)
				if opts.Surface == SurfaceFlush {
					insetX = 0
				}
				if r.W > insetX*2 {
					hairline := paintutil.Color(p.Theme(), tok.Border.Hairline)
					p.Fill(ui.Rect{X: r.X + insetX, Y: r.Y, W: r.W - insetX*2, H: 1}, hairline, 0)
				}
			}
			return
		}

		if st.selectedRow {
			selection := reorderSelection(tok, opts.Accent)
			paintRowOverlay(p, r, tok, s.Color{}, tok.Radius.Control, selection.Mark, 2, rtl)
		}
	})

	row.Children(func() {
		ctrl.mountGrip(rec)

		// Keep one stable flex subtree across narrow/wide breakpoints so
		// custom Leading/Body/Trailing/Actions slots retain local state and
		// focus without remounting. Order and Wrap switch between inline
		// desktop ([primary][acc][ordinal]) and stacked narrow
		// ([primary][ordinal] / [acc]) layouts.
		useSurface := ctrl.usesRowSurface()
		isStacked := func() bool {
			st := rec.get()
			return !opts.Compact && st.narrow && (st.hasTrail || st.hasAct)
		}
		content := ui.Row().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				if isStacked() {
					return s.Of(s.Wrap(true), s.GapY(6), s.GapX(8))
				}
				gap := float32(10)
				if opts.Compact || rec.get().narrow {
					gap = 8
				}
				return s.Of(s.Wrap(false), s.Gap(gap))
			}),
		)
		content.Children(func() {
			primary := ui.Row().Style(
				s.Order(0),
				s.Grow(1),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					st := rec.get()
					stacked := !opts.Compact && st.narrow && (st.hasTrail || st.hasAct)
					gap := float32(10)
					if opts.Compact || st.narrow {
						gap = 8
					}
					if stacked {
						_, gSize := reordercore.RowSizing(opts.Compact, st.narrow)
						return s.Of(s.Gap(8), s.MinHeight(gSize))
					}
					return s.Of(s.Gap(gap), s.MinHeight(0))
				}),
			)
			if useSurface {
				ctrl.bindSurfaceElement(rec, primary)
			}
			primary.Children(func() {
				ctrl.mountLeadingSlot(rec)
				ctrl.mountCopySlot(rec)
			})

			acc := ui.Row().
				Hidden(func() bool {
					st := rec.get()
					return !st.hasTrail && !st.hasAct
				}).
				Style(
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						st := rec.get()
						stacked := !opts.Compact && st.narrow && (st.hasTrail || st.hasAct)
						if stacked {
							return s.Of(
								s.Order(2),
								s.Width(s.Fill),
								s.MinWidth(0),
								s.NoShrink(false),
								s.Wrap(true),
								s.Gap(8),
							)
						}
						gap := float32(10)
						if opts.Compact || st.narrow {
							gap = 8
						}
						return s.Of(
							s.Order(1),
							s.Width(s.Auto),
							s.NoShrink(true),
							s.Wrap(false),
							s.Gap(gap),
						)
					}),
				)
			acc.Children(func() {
				ctrl.mountTrailingSlot(rec, func() bool { return !isStacked() })
				ctrl.mountActionsSlot(rec)
			})

			ctrl.mountOrdinalSlot(rec, isStacked)
		})
	})
}

func (ctrl *listController) surfacePassThrough(rec *rowRecord) bool {
	st := rec.get()
	canDrag := ctrl.opts.DragHandle.usesSurface() && st.rowReorderable
	canSelect := ctrl.opts.OnSelect != nil && !st.disabled
	return !canDrag && !canSelect
}

func (ctrl *listController) bindSurfaceElement(rec *rowRecord, el ui.Element) {
	c := ui.Current()
	alive := mount.Alive()
	opts := ctrl.opts
	rec.surfaceEl = el
	ui.OnCleanup(func() {
		if rec.surfaceEl == el {
			rec.surfaceEl = ui.Element{}
		}
		if ctrl.ptr.active && ctrl.ptr.sourceEl == el {
			// Capturing surface unmounted mid-drag: end gesture cleanly so
			// stale PressID never blocks subsequent keyboard reordering.
			ctrl.abortDetachedPointerGesture()
		}
	})

	el.PassThrough(func() bool { return ctrl.surfacePassThrough(rec) })

	el.Style(s.Dynamic(func() s.Attr {
		st := rec.get()
		if !st.available {
			return s.Of()
		}
		if st.isLifted {
			if st.isDisallowed {
				return s.Cursor(s.CursorNotAllowed)
			}
			return s.Cursor(s.CursorGrabbing)
		}
		if opts.DragHandle.usesSurface() && st.rowReorderable {
			return s.Cursor(s.CursorGrab)
		}
		if opts.OnSelect != nil && !st.disabled {
			return s.Cursor(s.CursorPointer)
		}
		return s.Of()
	}))

	if !(opts.DragHandle.usesSurface() && ctrl.hasReorderHandler) {
		// Select-only row bodies leave touch drags with the surrounding scroll view.
		blocked := mount.GuardPassiveRelease(el, func() func() bool {
			st := rec.peek()
			if st.disabled {
				return readers.False
			}
			capturedID, capturedGen, capturedIDsValid := st.item.ID, ctrl.snap.sourceGen, ctrl.idsValid
			return func() bool {
				cur := rec.peek()
				return !cur.disabled && cur.item.ID == capturedID &&
					((capturedIDsValid && ctrl.idsValid) || ctrl.snap.sourceGen == capturedGen)
			}
		})
		el.OnClick(func() {
			if opts.OnSelect == nil || blocked() || ctrl.ptr.active || !ctrl.checkAvailableSync() {
				return
			}
			if st := rec.peek(); !st.disabled {
				opts.OnSelect(st.item.ID)
			}
		})
		return
	}

	var (
		pointerActive   bool
		primaryDown     bool
		awaitingRelease bool
		dragClaimed     bool
		pressItemID     string
		pressSourceGen  uint64
		pressIDsValid   bool
		clearGen        uint64
	)
	scheduleClear := func() {
		clearGen++
		gen := clearGen
		c.Post(func() {
			if *alive && clearGen == gen && !awaitingRelease {
				pointerActive = false
				primaryDown = false
				dragClaimed = false
				pressItemID = ""
			}
		})
	}
	obsMounted := false
	if opts.OnSelect != nil {
		obsMounted = mount.ObserveRelease(el, func(ev ui.InputEvent) {
			if ev.Button == 0 {
				switch ev.Kind {
				case ui.InputPointerDown:
					awaitingRelease = true
				case ui.InputPointerUp:
					if !ev.Canceled {
						awaitingRelease = false
					}
				}
			}
		})
	}
	el.OnPress(func(down bool) {
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		st := rec.peek()
		switch ev.Kind {
		case ui.PointerPress:
			clearGen++
			pointerActive = true
			primaryDown = ev.Button == 0
			dragClaimed = false
			if ev.Button == 0 {
				pressItemID = st.item.ID
				pressSourceGen = ctrl.snap.sourceGen
				pressIDsValid = ctrl.idsValid
			} else {
				pressItemID = ""
			}
		case ui.PointerCancel:
			clearGen++
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
			dragClaimed = false
			pressItemID = ""
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
		activeSource := ctrl.ptr.active && ctrl.ptr.sourceEl == el
		switch ev.Kind {
		case ui.PointerPress:
			if opts.DragHandle.usesSurface() && st.rowReorderable {
				dragClaimed = ev.Button == 0
				ctrl.handleSourcePointer(st.item.ID, true, el, ev)
			} else if ev.Button != 0 && ctrl.ptr.active {
				ctrl.cancelPointerGesture(true)
			}
		case ui.PointerMove:
			if activeSource {
				ctrl.handleSourcePointer(ctrl.ptr.itemID, true, el, ev)
			} else if opts.DragHandle.usesSurface() && st.rowReorderable {
				ctrl.handleSourcePointer(st.item.ID, true, el, ev)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if activeSource {
				if ev.Kind == ui.PointerRelease {
					dragClaimed = true
				}
				ctrl.handleSourcePointer(ctrl.ptr.itemID, true, el, ev)
			} else if opts.DragHandle.usesSurface() && st.rowReorderable {
				ctrl.handleSourcePointer(st.item.ID, true, el, ev)
			}
		}
	})
	el.OnPressOutside(func() {
		if ctrl.ptr.active && ctrl.ptr.sourceEl == el {
			ctrl.cancelPointerGesture(true)
		}
	})
	el.OnClick(func() {
		fromPointer := pointerActive
		allowClick := true
		capturedID := pressItemID
		capturedGen := pressSourceGen
		capturedIDsValid := pressIDsValid
		if pointerActive {
			pointerActive = false
			allowClick = primaryDown && (!obsMounted || !awaitingRelease)
			primaryDown = false
			awaitingRelease = false
		}
		pressItemID = ""
		wasDrag := dragClaimed
		dragClaimed = false
		st := rec.peek()
		// When a drag surface handled this pointer gesture, StepDrag owns
		// sub-threshold tap discrimination and mid-drag cleanup. Non-pointer
		// activation (such as assistive technology Press) selects directly.
		if wasDrag || (fromPointer && opts.DragHandle.usesSurface() && st.rowReorderable) {
			return
		}
		if opts.OnSelect == nil || !allowClick || st.disabled {
			return
		}
		if !fromPointer && ctrl.ptr.active {
			return
		}
		if !ctrl.checkAvailableSync() {
			return
		}
		st = rec.peek()
		if st.disabled {
			return
		}
		if fromPointer {
			if st.item.ID != capturedID {
				return
			}
			if (!capturedIDsValid || !ctrl.idsValid) && ctrl.snap.sourceGen != capturedGen {
				return
			}
		}
		opts.OnSelect(st.item.ID)
	})
}

func resolveTrayBg(tok *theme.Tokens, surf Surface) s.Color {
	if surf == SurfaceFlush {
		return tok.Surface.Canvas
	}
	trayFill := tok.Surface.Subtle
	if surf == SurfaceInset {
		trayFill = tok.Surface.Inset
	}
	return theme.Composite(paintutil.Color(tok.Native, trayFill), paintutil.Color(tok.Native, tok.Surface.Canvas))
}

func reorderSelection(tok *theme.Tokens, accent s.Color) theme.SelectionTokens {
	selection := tok.Selection
	if !accent.IsSet() {
		return selection
	}
	resolved := paintutil.Color(tok.Native, accent)
	if resolved.SRGB().A == 0 {
		return selection
	}
	tone := tok.ToneFromSeed(resolved)
	selection.Border, selection.Mark, selection.Text = tone.Border, tone.Mark, tone.Text
	selection.SurfaceHover, selection.SurfacePressed = tone.SurfaceHover, tone.SurfacePressed
	if tone.Surface != tok.Surface.Canvas {
		selection.Surface = tone.Surface
	}
	return selection
}

func selectedSupportingInk(tok *theme.Tokens, accent s.Color, surf Surface, hovered, disabled bool, preferred s.Color) s.Color {
	selection := reorderSelection(tok, accent)
	fill := selection.Surface
	if hovered && !disabled {
		fill = selection.SurfaceHover
	}
	trayBg := resolveTrayBg(tok, surf)
	selBg := theme.Composite(paintutil.Color(tok.Native, fill), paintutil.Color(tok.Native, trayBg))
	return selectionSupportingInk(tok, selection, preferred, selBg)
}

func selectionSupportingInk(tok *theme.Tokens, selection theme.SelectionTokens, preferred, bg s.Color) s.Color {
	if !bg.IsSet() || bg.SRGB().A == 0 {
		return preferred
	}
	return paintutil.FitInk(
		paintutil.Color(tok.Native, preferred),
		paintutil.Color(tok.Native, bg),
		theme.ContrastNormalText,
		paintutil.Color(tok.Native, selection.Text),
	)
}

func selectionEdge(tok *theme.Tokens, selection theme.SelectionTokens, accent, bg s.Color) s.Color {
	if !accent.IsSet() || paintutil.Color(tok.Native, accent).SRGB().A == 0 {
		return selection.Border
	}
	return paintutil.FitInk(
		paintutil.Color(tok.Native, selection.Border),
		paintutil.Color(tok.Native, bg),
		theme.ContrastNonText+0.05,
		paintutil.Color(tok.Native, selection.Mark),
	)
}

func paintRowOverlay(p *ui.Painter, r ui.Rect, tok *theme.Tokens, edge s.Color, radius float32, mark s.Color, markInset float32, rtl bool) {
	// Paint the perimeter first so the selection mark stays visible inside
	// it. An overlay stroke leaves flat rows' layout width intact on lift.
	if edge.IsSet() && edge.SRGB().A != 0 {
		p.Border(r, edge, 1, radius)
	}
	if !mark.IsSet() || mark.SRGB().A == 0 {
		return
	}
	paintutil.PaintSelectionMark(p, r, tok, rtl, paintutil.SelectionMark{
		InsetX: markInset,
		InsetY: 4,
		Width:  2,
		Radius: 1,
		Color:  mark,
	})
}
