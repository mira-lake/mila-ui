package reorderlist

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	total        int
	item         Item
	isHeader     bool
	header       groupHeaderMeta
	prevIsHeader bool
	ordPos       int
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

	visActive bool
	visFrom   int
	visTo     int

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
	if a.index != b.index || a.total != b.total ||
		a.isHeader != b.isHeader || a.prevIsHeader != b.prevIsHeader ||
		a.ordPos != b.ordPos || a.displayOrd != b.displayOrd ||
		a.handlePos != b.handlePos || a.handleTotal != b.handleTotal ||
		a.groupTitle != b.groupTitle ||
		a.rowReorderable != b.rowReorderable || a.pinnedRow != b.pinnedRow || a.selectedRow != b.selectedRow ||
		a.disabled != b.disabled || a.available != b.available || a.reduced != b.reduced || a.narrow != b.narrow ||
		a.visActive != b.visActive || a.visFrom != b.visFrom || a.visTo != b.visTo ||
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
	key        string
	rowEl      ui.Element
	gripEl     ui.Element
	surfaceEl  ui.Element
	copyEl     ui.Element
	actionsEl  ui.Element
	poseY      *ui.Animated
	hoveredSig *ui.Signal[bool]
	snap       rowViewState
	rev        *ui.Signal[uint64]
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
	c := ui.Current()
	alive := mount.Alive()
	var (
		pointerActive   bool
		primaryDown     bool
		awaitingRelease bool
		clearPosted     bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if *alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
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
	el.OnPress(func(down bool) {
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		pointerActive = false
		primaryDown = false
		awaitingRelease = false
		return false
	})
	return func() bool {
		if !pointerActive {
			return true
		}
		pointerActive = false
		ok := primaryDown && (!obsMounted || !awaitingRelease)
		primaryDown = false
		awaitingRelease = false
		return ok
	}
}

func (ctrl *listController) mountRow(key string) {
	initSnap := ctrl.initialRowViewState(key)
	rec := &rowRecord{
		key:        key,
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
		if ctrl.ptr.active && ctrl.ptr.sourceEl.Valid() &&
			(ctrl.ptr.sourceEl == rec.gripEl || ctrl.ptr.sourceEl == rec.surfaceEl) {
			ctrl.cancelPointerGesture(false)
		}
		rec.rowEl = ui.Element{}
		rec.gripEl = ui.Element{}
		rec.surfaceEl = ui.Element{}
		rec.copyEl = ui.Element{}
		rec.actionsEl = ui.Element{}
	})

	if initSnap.isHeader {
		ctrl.mountGroupHeaderRow(rec)
		return
	}
	ctrl.mountItemRow(rec)
	if c := ctrl.ctx(); c != nil && ctrl.curState != nil && initSnap.item.ID != "" &&
		(ctrl.curState.focus.PendingFocusID == initSnap.item.ID || ctrl.curState.focus.RevealID == initSnap.item.ID) {
		c.Post(func() {
			if !ctrl.alive {
				return
			}
			ctrl.consumePendingFocusAndReveal()
		})
	}
}

func (ctrl *listController) mountItemRow(rec *rowRecord) {
	tokens := ctrl.tokens
	dirReader := ctrl.dirReader
	opts := ctrl.opts
	flatSurface := opts.Surface == SurfaceInset || opts.Surface == SurfaceFlush

	row := ui.Row().
		Role(ui.RoleListItem).
		AccessSelected(func() bool { return rec.get().selectedRow })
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
			selection := reorderSelection(tok, opts.Accent)
			trayBg := resolveTrayBg(tok, opts.Surface)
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
				fill, border, sh := tok.Surface.Raised, selection.Border, tok.Shadow.Card
				if st.isLifted {
					fill, border, sh = tok.Surface.Overlay, selection.Mark, tok.Shadow.Floating
				}
				if st.isDisallowed {
					border = tok.Status.Danger.Mark
				}
				if tok.Traits.FlatRestingSurfaces {
					fill = tok.Surface.Hover
				}
				attrs = append(attrs, s.Radius(tok.Radius.Panel), s.Background(fill))
				if tok.Mode == theme.AppearanceDark {
					attrs = append(attrs, s.Shadow(sh.BoxShadow(), s.BoxShadow{Y: 1, Color: tok.Border.Hairline, Inset: true}))
				} else {
					attrs = append(attrs, sh.Attr())
				}
				if !flatSurface {
					attrs = append(attrs, s.BorderWidth(1), s.BorderColor(border))
				}
			} else if flatSurface {
				attrs = append(attrs, s.Radius(0), s.Shadow(s.BoxShadow{}))
				if st.selectedRow {
					fill := selection.Surface
					if hovered && !st.disabled {
						fill = selection.SurfaceHover
					}
					attrs = append(attrs, s.Background(fill))
					if tok.Traits.StrokeElevation {
						attrs = append(attrs, s.Radius(tok.Radius.Control))
					}
				} else if hovered && !st.disabled {
					attrs = append(attrs, s.Background(tok.Surface.Hover))
				} else {
					attrs = append(attrs, s.Background(tok.RestingSurface(s.Transparent)))
				}
			} else {
				edge := tok.InsetBorder()
				fill := tok.Surface.Raised
				if st.selectedRow {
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
					edge = selection.Mark
				}
				attrs = append(attrs,
					s.Radius(tok.Radius.Panel),
					s.BorderWidth(1),
					s.BorderColor(edge),
					s.Background(fill),
					tok.Shadow.Subtle.Attr(),
				)
			}

			if !st.reduced {
				attrs = append(attrs, ui.Animate(rowColorTransition))
			}
			return s.Of(attrs...)
		}),
	)

	// Repaint row overlay whenever visual state, hover, tokens, or direction changes.
	var (
		lastFlags uint64
		lastIdx   int
		lastDir   ui.Direction
		lastTok   uint64
		paintRev  uint64
		paintInit bool
	)
	readers.WatchUint64(func() uint64 {
		st := rec.get()
		ts := paintutil.TokenStamp(tokens.Get())
		dir := dirReader.Get()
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
		if st.prevIsHeader {
			flags |= 1 << 6
		}
		if rec.hoveredSig.Get() {
			flags |= 1 << 7
		}
		if !paintInit || flags != lastFlags || st.index != lastIdx || dir != lastDir || ts != lastTok {
			lastFlags, lastIdx, lastDir, lastTok = flags, st.index, dir, ts
			paintRev++
		}
		return paintRev
	}, func(_, _ uint64) {
		if !paintInit {
			paintInit = true
			return
		}
		if row.Valid() {
			row.Repaint()
		}
	})

	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		st := rec.peek()
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		rtl := dirReader.Peek() == ui.RightToLeft
		selection := reorderSelection(tok, opts.Accent)
		trayBg := resolveTrayBg(tok, opts.Surface)

		var mark s.Color
		if st.selectedRow {
			mark = selection.Mark
		}

		// Lifted / pressed / dropGlow overlays on flat surfaces.
		if st.isLifted || st.isPressed {
			if flatSurface {
				border := selection.Border
				if st.isLifted {
					border = selection.Mark
				}
				if st.isDisallowed {
					border = tok.Status.Danger.Mark
				}
				paintRowOverlay(p, r, tok, paintutil.Color(p.Theme(), border), tok.Radius.Panel, mark, true, rtl)
			} else if st.selectedRow {
				paintRowOverlay(p, r, tok, s.Color{}, tok.Radius.Control, mark, true, rtl)
			}
			return
		}
		if st.isDropGlow && flatSurface {
			paintRowOverlay(p, r, tok, paintutil.Color(p.Theme(), selection.Mark), tok.Radius.Panel, mark, true, rtl)
			return
		}

		if flatSurface {
			if st.selectedRow {
				var edge s.Color
				if tok.Traits.StrokeElevation {
					hovered := !st.visActive && rec.hoveredSig.Peek()
					fill := selection.Surface
					if hovered && !st.disabled {
						fill = selection.SurfaceHover
					}
					bg := theme.Composite(paintutil.Color(p.Theme(), fill), paintutil.Color(p.Theme(), trayBg))
					edge = paintutil.Color(p.Theme(), selectionEdge(tok, selection, opts.Accent, bg))
				}
				paintRowOverlay(p, r, tok, edge, tok.Radius.Control, mark, tok.Traits.StrokeElevation, rtl)
			}
			showTopDiv := reordercore.ShowFlatTopDivider(st.index, st.prevIsHeader, st.selectedRow, st.visActive, st.visFrom, st.visTo)
			if showTopDiv {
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
			paintRowOverlay(p, r, tok, s.Color{}, tok.Radius.Control, mark, true, rtl)
		}
	})

	row.Children(func() {
		ctrl.mountGrip(rec)

		// Layout shape switches dynamically between stacked-accessory (narrow with
		// Trailing/Actions) and inline desktop layout.
		mount.KeyedUint64(func() uint64 {
			st := rec.get()
			var bits uint64
			if !opts.Compact && st.narrow && (st.hasTrail || st.hasAct) {
				bits |= 1 << 0
			}
			if (opts.DragHandle == HandleRow && st.rowReorderable) || (opts.OnSelect != nil && !st.disabled) {
				bits |= 1 << 1
			}
			return bits
		}, func(mode uint64) {
			stacked := mode&(1<<0) != 0
			needSurface := mode&(1<<1) != 0
			if stacked {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
					primary := ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(8),
						s.Align(s.Center),
						s.MinHeight(func() float32 {
							_, gSize := reordercore.RowSizing(opts.Compact, rec.get().narrow)
							return gSize
						}),
					)
					if needSurface {
						ctrl.bindSurfaceElement(rec, primary)
					}
					primary.Children(func() {
						ctrl.mountLeadingSlot(rec)
						ctrl.mountCopySlot(rec)
						ctrl.mountOrdinalSlot(rec, false)
					})
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
						ctrl.mountTrailingSlot(rec, false)
						ctrl.mountActionsSlot(rec)
					})
				})
				return
			}

			if needSurface {
				surf := ui.Row().Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Gap(func() float32 {
						if opts.Compact || rec.get().narrow {
							return 8
						}
						return 10
					}),
				)
				ctrl.bindSurfaceElement(rec, surf)
				surf.Children(func() {
					ctrl.mountLeadingSlot(rec)
					ctrl.mountCopySlot(rec)
				})
			} else {
				ctrl.mountLeadingSlot(rec)
				ctrl.mountCopySlot(rec)
			}
			ctrl.mountTrailingSlot(rec, true)
			ctrl.mountActionsSlot(rec)
			ctrl.mountOrdinalSlot(rec, true)
		})
	})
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
			// Width breakpoint layout switch unmounted the active body surface
			// mid-drag: cancel without committing on release!
			ctrl.cancelPointerGesture(false)
		}
	})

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
		if opts.DragHandle == HandleRow && st.rowReorderable {
			return s.Cursor(s.CursorGrab)
		}
		if opts.OnSelect != nil {
			return s.Cursor(s.CursorPointer)
		}
		return s.Of()
	}))

	var (
		pointerActive   bool
		primaryDown     bool
		awaitingRelease bool
		clearPosted     bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if *alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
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
	el.OnPress(func(down bool) {
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
		st := rec.peek()
		if opts.DragHandle == HandleRow && st.rowReorderable {
			ctrl.handleSourcePointer(st.item.ID, true, el, ev)
		} else if ev.Kind == ui.PointerPress && ev.Button != 0 && ctrl.ptr.active {
			ctrl.cancelPointerGesture(true)
		}
	})
	el.OnPressOutside(func() {
		if ctrl.ptr.active && ctrl.ptr.sourceEl == el {
			ctrl.cancelPointerGesture(true)
		}
	})
	el.OnClick(func() {
		allowClick := true
		if pointerActive {
			pointerActive = false
			allowClick = primaryDown && (!obsMounted || !awaitingRelease)
			primaryDown = false
			awaitingRelease = false
		}
		st := rec.peek()
		// When HandleRow is active on a reorderable row, StepDrag handles
		// sub-threshold tap discrimination cleanly so drags/swipes never select.
		if opts.DragHandle == HandleRow && st.rowReorderable {
			return
		}
		if opts.OnSelect == nil || !allowClick {
			return
		}
		if !ctrl.checkAvailableSync() {
			return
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
	if !tok.Traits.FlatRestingSurfaces {
		selection.Surface = tone.Surface
	}
	return selection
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

func paintRowOverlay(p *ui.Painter, r ui.Rect, tok *theme.Tokens, edge s.Color, radius float32, mark s.Color, inset, rtl bool) {
	// Paint the perimeter first so the selection mark stays visible inside
	// it. An overlay stroke leaves flat rows' layout width intact on lift.
	if edge.IsSet() && edge.SRGB().A != 0 {
		p.Border(r, edge, 1, radius)
	}
	if !mark.IsSet() || mark.SRGB().A == 0 {
		return
	}
	offset := float32(0)
	if inset {
		offset = 2
	}
	paintutil.PaintSelectionMark(p, r, tok, rtl, paintutil.SelectionMark{
		InsetX: offset,
		InsetY: 4,
		Width:  2,
		Radius: 1,
		Color:  mark,
	})
}
