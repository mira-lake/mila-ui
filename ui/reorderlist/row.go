package reorderlist

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tag"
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

func (ctrl *listController) mountGrip(rec *rowRecord) {
	c := ui.Current()
	tokens := ctrl.tokens
	opts := ctrl.opts
	flatSurface := opts.Surface == SurfaceInset || opts.Surface == SurfaceFlush

	gripHover := ui.NewSignal(false).OwnedWrite()

	grip := ui.ButtonBase().
		Label(func() string {
			st := rec.get()
			title := st.item.Title
			if title == "" {
				title = i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListUntitled", map[string]any{"position": st.handlePos})
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListHandle", map[string]any{
				"title":    title,
				"position": st.handlePos,
				"total":    st.handleTotal,
			})
		}).
		Description(func() string {
			st := rec.get()
			hint := ""
			if st.rowReorderable {
				hint = i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListHandleHint", nil)
			}
			if st.groupTitle != "" {
				if hint != "" {
					hint = st.groupTitle + " · " + hint
				} else {
					hint = st.groupTitle
				}
			}
			return hint
		}).
		Disabled(func() bool { return !rec.get().rowReorderable }).
		TabStop(rec.peek().rowReorderable).
		DimDisabled(false)

	rec.gripEl = grip
	grip.OnHover(func(in bool) { gripHover.Set(in) })
	readers.WatchBool(func() bool { return rec.get().rowReorderable }, func(ok, _ bool) {
		if grip.Valid() {
			grip.TabStop(ok)
		}
	})

	paintutil.BindFocusRing(grip, tokens, nil)

	grip.Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			st := rec.get()
			tok := tokens.Get()
			_, gSize := reordercore.RowSizing(opts.Compact, st.narrow)
			rowHovered := !st.visActive && rec.hoveredSig.Get()
			gHovered := gripHover.Get()
			focused := grip.Focused()
			fv := grip.FocusVisible()
			kbFocus := st.rowReorderable && (fv || (focused && st.keyboardFocusActive))

			gripFill, gripInk := s.Transparent, tok.Text.Secondary
			if tok.Mode != theme.AppearanceLight && !flatSurface {
				gripFill = tok.Surface.Inset
			}
			var cursor s.CursorShape
			hasCursor := false
			if st.isLifted || st.isPressed {
				gripFill = tok.Action.GhostPressed
				gripInk = tok.Text.Primary
				cursor = s.CursorGrabbing
				if st.isDisallowed {
					cursor = s.CursorNotAllowed
				}
				hasCursor = true
			} else if !st.rowReorderable {
				gripInk = tok.Disabled.Icon
			} else {
				cursor = s.CursorGrab
				hasCursor = true
				if gHovered || kbFocus {
					gripFill = tok.Action.GhostHover
					gripInk = tok.Text.Primary
				} else if rowHovered {
					gripFill = tok.Surface.Subtle
				}
			}

			attrs := []s.Attr{
				s.Width(gSize),
				s.Height(gSize),
				s.Radius(tok.Radius.Control),
				s.Background(gripFill),
				s.TextColor(gripInk),
			}
			if hasCursor {
				attrs = append(attrs, s.Cursor(cursor))
			}
			if !st.reduced {
				attrs = append(attrs, ui.Animate(gripColorTransition))
			}
			return s.Of(attrs...)
		}),
	)

	// Repaint grip focus ring overlay when focus / keyboardFocusActive / tokens change.
	var (
		lastGripBits uint64
		lastGripTok  uint64
		gripPaintRev uint64
		gripPaintIni bool
	)
	readers.WatchUint64(func() uint64 {
		st := rec.get()
		ts := paintutil.TokenStamp(tokens.Get())
		var bits uint64
		if st.rowReorderable && st.keyboardFocusActive {
			bits |= 1 << 0
		}
		if grip.Focused() {
			bits |= 1 << 1
		}
		if grip.FocusVisible() {
			bits |= 1 << 2
		}
		if !gripPaintIni || bits != lastGripBits || ts != lastGripTok {
			lastGripBits, lastGripTok = bits, ts
			gripPaintRev++
		}
		return gripPaintRev
	}, func(_, _ uint64) {
		if !gripPaintIni {
			gripPaintIni = true
			return
		}
		if grip.Valid() {
			grip.Repaint()
		}
	})

	grip.DrawOver(func(p *ui.Painter, r ui.Rect) {
		st := rec.peek()
		if !st.rowReorderable || !st.keyboardFocusActive {
			return
		}
		if ui.Untrack(grip.Focused) && !ui.Untrack(grip.FocusVisible) {
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			tok.PaintFocusRing(p, r, tok.Radius.Control, false)
		}
	})

	grip.OnPointer(func(ev ui.PointerEvent) {
		st := rec.peek()
		ctrl.handleSourcePointer(st.item.ID, false, grip, ev)
	})
	grip.OnPressOutside(func() {
		if ctrl.ptr.active && ctrl.ptr.sourceEl == grip {
			ctrl.cancelPointerGesture(true)
		}
	})
	grip.OnFocus(func(focused bool) {
		if !focused {
			id := rec.peek().item.ID
			if ctrl.curState != nil {
				if ctrl.curState.focus.KeyboardFocusID == id {
					ctrl.curState.focus.KeyboardFocusID = ""
				}
				if p := ctrl.curState.drag.Commit; p != nil && p.Phase != reordercore.PhaseDelivered && p.Move.ID == id {
					ctrl.curState.drag.Commit = nil
					ctrl.clearDragVisualAndPoses(false)
					ctrl.curState.bump()
				}
			}
			if ctrl.ptr.active && ctrl.ptr.sourceEl == grip {
				ctrl.cancelPointerGesture(false)
			} else {
				ctrl.syncVisualState()
			}
		}
	})

	grip.OnKey(func(ev ui.KeyEvent) bool {
		st := rec.peek()
		if ev.Key == ui.KeyEscape && ev.Mods == 0 && ctrl.ptr.active && !ctrl.ptr.canceled {
			ctrl.handleEscapeCancel()
			return true
		}
		if !st.rowReorderable {
			return false
		}
		switch {
		case (ev.Mods == 0 || ev.Mods == ui.Alt) && ev.Key == ui.KeyUp:
			return ctrl.handleKeyboardMove(st.item.ID, reordercore.KeyMoveUp)
		case (ev.Mods == 0 || ev.Mods == ui.Alt) && ev.Key == ui.KeyDown:
			return ctrl.handleKeyboardMove(st.item.ID, reordercore.KeyMoveDown)
		case ev.Mods == 0 && ev.Key == ui.KeyHome:
			return ctrl.handleKeyboardMove(st.item.ID, reordercore.KeyMoveHome)
		case ev.Mods == 0 && ev.Key == ui.KeyEnd:
			return ctrl.handleKeyboardMove(st.item.ID, reordercore.KeyMoveEnd)
		}
		return false
	})

	readPinned := func() bool { return rec.get().pinnedRow }
	grip.Children(func() {
		ui.DynamicOn(readPinned, func(pinned bool) {
			if pinned {
				ui.Icon(icons.Lock()).Style(
					s.Width(theme.IconSmall),
					s.Height(theme.IconSmall),
					s.NoShrink(true),
				).AccessHidden(true)
				return
			}
			ui.Icon(icons.GripVertical()).Style(
				s.Width(theme.IconDefault),
				s.Height(theme.IconDefault),
				s.NoShrink(true),
			).AccessHidden(true)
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

const (
	leadSlotNone uint64 = iota
	leadSlotCustom
	leadSlotIcon
)

func (ctrl *listController) mountLeadingSlot(rec *rowRecord) {
	tokens := ctrl.tokens
	compact := ctrl.opts.Compact
	mount.KeyedUint64(func() uint64 {
		st := rec.get()
		if st.hasLead {
			return (st.leadVer << 2) | leadSlotCustom
		}
		if st.item.Icon != nil {
			return leadSlotIcon
		}
		return leadSlotNone
	}, func(k uint64) {
		kind := k & 3
		if kind == leadSlotNone {
			return
		}
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
			if kind == leadSlotCustom {
				if fn := rec.peek().item.Leading; fn != nil {
					fn()
				}
				return
			}
			iconColor := func() s.Color {
				tok := tokens.Get()
				if rec.get().disabled {
					return tok.Disabled.Icon
				}
				return tok.Text.Secondary
			}
			if compact {
				ui.Row().Style(s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(func() *ui.SVG { return rec.get().item.Icon }).Style(
						s.Width(15),
						s.Height(15),
						s.NoShrink(true),
						s.TextColor(iconColor),
					).AccessHidden(true)
				})
				return
			}
			chipSz := func() float32 {
				if rec.get().narrow {
					return 28
				}
				return 32
			}
			ui.Row().Style(
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderWidth(1),
				s.Width(chipSz),
				s.Height(chipSz),
				paintutil.ControlRadius(tokens),
				paintutil.SurfaceInset(tokens),
				paintutil.BorderHairline(tokens),
			).Children(func() {
				ui.Icon(func() *ui.SVG { return rec.get().item.Icon }).Style(
					s.Width(theme.IconDefault),
					s.Height(theme.IconDefault),
					s.NoShrink(true),
					s.TextColor(iconColor),
				).AccessHidden(true)
			})
		})
	})
}

func (ctrl *listController) mountCopySlot(rec *rowRecord) {
	tokens := ctrl.tokens
	opts := ctrl.opts
	allowSel := opts.DragHandle == HandleGripOnly && opts.OnSelect == nil
	wrapText := opts.Wrap && !opts.Compact

	copyCol := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3))
	rec.copyEl = copyCol
	ui.OnCleanup(func() {
		if rec.copyEl == copyCol {
			rec.copyEl = ui.Element{}
		}
	})

	copyCol.Children(func() {
		mount.KeyedUint64(func() uint64 {
			st := rec.get()
			if st.hasBody {
				return (st.bodyVer << 1) | 1
			}
			return 0
		}, func(k uint64) {
			if k&1 != 0 {
				if fn := rec.peek().item.Body; fn != nil {
					fn()
				}
				return
			}
			titleAttrs := []s.Attr{
				s.FontWeight(s.Medium),
				s.MinWidth(0),
				paintutil.BodySize(tokens),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					if rec.get().disabled {
						return tok.Disabled.Text
					}
					return tok.Text.Primary
				}),
			}
			if wrapText {
				titleAttrs = append(titleAttrs, s.LineHeight(theme.LineHeightHeading), s.SingleLine(false))
			} else {
				titleAttrs = append(titleAttrs, s.SingleLine(true))
			}
			titleEl := ui.Text(func() string { return rec.get().item.Title }).
				Hidden(func() bool { return rec.get().item.Title == "" }).
				Style(titleAttrs...)
			if !wrapText {
				titleEl.Tooltip(func() string { return rec.get().item.Title })
			}
			if allowSel {
				titleEl.Selectable()
			} else {
				titleEl.Unselectable()
			}

			if !opts.Compact {
				detailAttrs := []s.Attr{
					s.MinWidth(0),
					paintutil.CaptionSize(tokens),
					s.TextColor(func() s.Color {
						st := rec.get()
						tok := tokens.Get()
						if st.disabled {
							return tok.Disabled.Text
						}
						col := tok.Text.Muted
						if st.selectedRow {
							selection := reorderSelection(tok, opts.Accent)
							hovered := !st.visActive && rec.hoveredSig.Get()
							fill := selection.Surface
							if hovered && !st.disabled {
								fill = selection.SurfaceHover
							}
							trayBg := resolveTrayBg(tok, opts.Surface)
							selBg := theme.Composite(paintutil.Color(tok.Native, fill), paintutil.Color(tok.Native, trayBg))
							col = selectionSupportingInk(tok, selection, col, selBg)
						}
						return col
					}),
				}
				if wrapText {
					detailAttrs = append(detailAttrs, s.LineHeight(theme.LineHeightCaption), s.SingleLine(false))
				} else {
					detailAttrs = append(detailAttrs, s.SingleLine(true))
				}
				detailEl := ui.Text(func() string { return rec.get().item.Detail }).
					Hidden(func() bool { return rec.get().item.Detail == "" }).
					Style(detailAttrs...)
				if !wrapText {
					detailEl.Tooltip(func() string { return rec.get().item.Detail })
				}
				if allowSel {
					detailEl.Selectable()
				} else {
					detailEl.Unselectable()
				}
			}
		})
	})
}

func (ctrl *listController) mountTrailingSlot(rec *rowRecord, inlineDesktop bool) {
	mount.KeyedUint64(func() uint64 {
		st := rec.get()
		if !st.hasTrail {
			return 0
		}
		return st.trailVer
	}, func(ver uint64) {
		if ver == 0 {
			return
		}
		attrs := []s.Attr{
			s.NoShrink(true),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			s.Opacity(func() float32 {
				if rec.get().visActive {
					return 0.62
				}
				return 1
			}),
		}
		if inlineDesktop {
			attrs = append(attrs, s.PaddingEnd(func() float32 {
				if rec.get().hasAct {
					return 2
				}
				return 0
			}))
		}
		ui.Row().Style(attrs...).Children(func() {
			if fn := rec.peek().item.Trailing; fn != nil {
				fn()
			}
		})
	})
}

func (ctrl *listController) mountActionsSlot(rec *rowRecord) {
	hasActions := ui.NewMemo(func() bool {
		return rec.get().hasAct
	})
	ui.Show(hasActions, func() {
		actRow := ui.Row().Style(
			s.NoShrink(true),
			s.Gap(2),
			s.Align(s.Center),
			s.Opacity(func() float32 {
				if rec.get().visActive {
					return 0.58
				}
				return 1
			}),
		)
		rec.actionsEl = actRow
		ui.OnCleanup(func() {
			if rec.actionsEl == actRow {
				rec.actionsEl = ui.Element{}
			}
		})

		initVer := uint64(0)
		if st := rec.peek(); st.hasAct {
			initVer = st.actVer
		}
		actKeySig := ui.NewSignal(initVer).OwnedWrite()
		actAlive := true
		ui.OnCleanup(func() { actAlive = false })

		readers.WatchUint64(func() uint64 {
			st := rec.get()
			if !st.hasAct {
				return 0
			}
			return st.actVer
		}, func(next, _ uint64) {
			if !actAlive || next == actKeySig.Peek() {
				return
			}
			// Immediately retire the replaced Actions subtree even while focused
			// so stale business callbacks cannot fire on subsequent Enter/Space;
			// move focus off the retiring subtree onto the row's grip first.
			hadFocus := actRow.Valid() && ui.Untrack(actRow.FocusWithin)
			if hadFocus && rec.gripEl.Valid() && rec.peek().rowReorderable {
				rec.gripEl.Focus(ui.FocusOptions{PreventScroll: true})
			}
			actKeySig.Set(next)
		})

		actRow.Children(func() {
			mount.KeyedUint64(actKeySig.Get, func(ver uint64) {
				if ver == 0 {
					return
				}
				if fn := rec.peek().item.Actions; fn != nil {
					fn()
				}
			})
		})
	})
}

func (ctrl *listController) mountOrdinalSlot(rec *rowRecord, allowDivider bool) {
	if ctrl.opts.HideNumbers {
		return
	}
	tokens := ctrl.tokens
	opts := ctrl.opts
	showDivMemo := ui.NewMemo(func() bool {
		if !allowDivider {
			return false
		}
		st := rec.get()
		return st.hasAct || st.hasTrail
	})
	ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.End),
		s.Dynamic(func() s.Attr {
			if showDivMemo.Get() {
				return s.Of(s.Gap(10), s.MinWidth(34))
			}
			return s.MinWidth(22)
		}),
	).Children(func() {
		ui.Show(showDivMemo, func() {
			divider.Divider(divider.Options{
				Orientation: ui.Vertical,
				Hairline:    true,
				Length:      14,
				Decorative:  true,
			})
		})
		ordTextFn := func() string {
			return reordercore.FormatOrdinal(rec.get().displayOrd)
		}
		ordValFn := func() float64 {
			return float64(rec.get().displayOrd)
		}
		theme.WithReducedMotion(readers.Func[bool](func() bool { return rec.get().reduced }), func() {
			motion.NumericText(ordTextFn, ordValFn, motion.NumericOptions{
				Animation: &ordinalSpring,
			}).Style(
				s.FontWeight(s.Medium),
				s.NoShrink(true),
				paintutil.CaptionSize(tokens),
				s.TextColor(func() s.Color {
					st := rec.get()
					tok := tokens.Get()
					selection := reorderSelection(tok, opts.Accent)
					ordCol := tok.Text.Muted
					if st.visActive && st.index == st.visFrom {
						ordCol = selection.Text
					} else if st.pinnedRow {
						ordCol = tok.Text.Tertiary
					}
					if st.selectedRow {
						hovered := !st.visActive && rec.hoveredSig.Get()
						fill := selection.Surface
						if hovered && !st.disabled {
							fill = selection.SurfaceHover
						}
						trayBg := resolveTrayBg(tok, opts.Surface)
						selBg := theme.Composite(paintutil.Color(tok.Native, fill), paintutil.Color(tok.Native, trayBg))
						ordCol = selectionSupportingInk(tok, selection, ordCol, selBg)
					}
					return ordCol
				}),
			)
		}).Style(s.NoShrink(true))
	})
}

func (ctrl *listController) mountGroupHeaderRow(rec *rowRecord) {
	c := ui.Current()
	tokens := ctrl.tokens
	dirReader := ctrl.dirReader
	opts := ctrl.opts
	flatSurface := opts.Surface == SurfaceInset || opts.Surface == SurfaceFlush

	wrap := ui.Column().Style(
		ui.LivePose(ui.AnimatedPose{Y: rec.poseY}),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(4),
		s.Origin(0.5, 0.5),
		s.Radius(func() float32 { return theme.NestedRadius(tokens.Get().Radius.Panel, 2) }),
		s.Background(func() s.Color {
			st := rec.get()
			tok := tokens.Get()
			if st.isTargetGroup {
				return reorderSelection(tok, opts.Accent).SurfaceHover
			}
			if st.isDisallowedGroup {
				return tok.Status.Danger.Surface
			}
			return s.Transparent
		}),
		s.Dynamic(func() s.Attr {
			padTop := float32(6)
			if rec.get().index > 0 && flatSurface {
				padTop = 10
			}
			return s.Padding(padTop, 10, 4, 10)
		}),
	)
	rec.rowEl = wrap

	wrap.Children(func() {
		if flatSurface {
			showDiv := ui.NewMemo(func() bool {
				st := rec.get()
				return !st.isTargetGroup && !st.isDisallowedGroup && st.index > 0
			})
			ui.Show(showDiv, func() {
				divider.Divider(divider.Options{Hairline: true, Decorative: true}).
					Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0)).
					IgnoreInput(true)
			})
		}

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(24), s.Gap(6), s.Align(s.Center)).Children(func() {
			if ctrl.onToggleCollapse != nil {
				restoreToggleFocus := false
				mount.KeyedUint64(func() uint64 {
					var bits uint64
					if rec.get().header.collapsed {
						bits |= 1 << 0
					}
					if dirReader.Get() == ui.RightToLeft {
						bits |= 1 << 1
					}
					return bits
				}, func(bits uint64) {
					collapsed := bits&(1<<0) != 0
					rtl := bits&(1<<1) != 0
					glyph := icons.ChevronDown()
					if collapsed {
						glyph = icons.ChevronRight()
						if rtl {
							glyph = icons.ChevronLeft()
						}
					}
					toggleLabel := func() string {
						st := rec.get()
						if st.header.collapsed {
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupExpand", map[string]any{"title": st.header.title})
						}
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupCollapse", map[string]any{"title": st.header.title})
					}
					btn := button.IconButton(toggleLabel, glyph, button.Style{
						Size:    button.Mini,
						Variant: button.Quiet,
					}).Expanded(func() bool { return !rec.get().header.collapsed }).
						Style(s.Cursor(s.CursorPointer))
					if restoreToggleFocus {
						restoreToggleFocus = false
						btn.AutoFocus(ui.FocusOptions{PreventScroll: true})
					}
					checkClick := bindClickReleaseCheck(btn)
					btn.OnClick(func() {
						if !checkClick() || !ctrl.checkAvailableSync() {
							return
						}
						wasFocused := btn.Valid() && ui.Untrack(btn.Focused)
						st := rec.peek()
						if ctrl.onToggleCollapse != nil {
							restoreToggleFocus = wasFocused
							ctrl.onToggleCollapse(st.header.id, !st.header.collapsed)
							ui.Flush()
							restoreToggleFocus = false
						}
					})
				})
			}

			ui.DynamicOn(func() *ui.SVG { return rec.get().header.icon }, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(
					s.Width(13),
					s.Height(13),
					s.NoShrink(true),
					s.TextColor(func() s.Color {
						st := rec.get()
						tok := tokens.Get()
						if st.isTargetGroup {
							return reorderSelection(tok, opts.Accent).Mark
						}
						return tok.Text.Muted
					}),
				).AccessHidden(true)
			})

			ui.Row().
				Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).
				Role(ui.RoleHeading).
				Label(func() string { return rec.get().item.Title }).
				Description(func() string {
					if rec.get().header.rejectIncoming {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupRejectIncoming", nil)
					}
					return ""
				}).
				Children(func() {
					ui.Text(func() string { return rec.get().header.title }).
						Tooltip(func() string { return rec.get().header.title }).
						Style(
							s.FontWeight(s.Semibold),
							s.SingleLine(true),
							s.MinWidth(0),
							paintutil.CaptionSize(tokens),
							s.TextColor(func() s.Color {
								st := rec.get()
								tok := tokens.Get()
								if st.isTargetGroup {
									selection := reorderSelection(tok, opts.Accent)
									trayBg := resolveTrayBg(tok, opts.Surface)
									targetBg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), paintutil.Color(tok.Native, trayBg))
									return selectionSupportingInk(tok, selection, selection.Text, targetBg)
								}
								if st.isDisallowedGroup {
									return tok.Status.Danger.Text
								}
								return tok.Text.Muted
							}),
						)

					countLabel := func() string { return strconv.Itoa(rec.get().header.count) }
					tag.Tag(countLabel, tag.Options{
						Size:       tag.TagMicro,
						Pill:       true,
						Borderless: true,
						Tone: func() tag.Tone {
							if rec.get().isDisallowedGroup {
								return tag.TagDanger
							}
							return tag.TagNeutral
						},
						Color: func() s.Color {
							if rec.get().isTargetGroup {
								return reorderSelection(tokens.Get(), opts.Accent).Mark
							}
							return s.Color{}
						},
					}).Style(
						s.FontFeatures("tnum"),
						s.Dynamic(func() s.Attr {
							st := rec.get()
							tok := tokens.Get()
							if st.isTargetGroup {
								return s.Background(reorderSelection(tok, opts.Accent).SurfacePressed)
							}
							if !st.isDisallowedGroup {
								return s.Background(tok.Surface.Inset)
							}
							return s.Of()
						}),
					)

					showBan := ui.NewMemo(func() bool { return rec.get().header.rejectIncoming })
					ui.Show(showBan, func() {
						ui.Icon(icons.Ban()).
							Tooltip(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupRejectIncoming", nil)
							}).
							Style(
								s.Width(12),
								s.Height(12),
								s.NoShrink(true),
								s.TextColor(func() s.Color {
									tok := tokens.Get()
									if rec.get().isDisallowedGroup {
										return tok.Status.Danger.Mark
									}
									return tok.Text.Secondary
								}),
							).AccessHidden(true)
					})

					showDesc := ui.NewMemo(func() bool { return rec.get().header.description != "" })
					ui.Show(showDesc, func() {
						ui.Text(func() string { return rec.get().header.description }).
							Tooltip(func() string { return rec.get().header.description }).
							Style(
								s.SingleLine(true),
								s.MinWidth(0),
								paintutil.MicroSize(tokens),
								s.TextColor(func() s.Color {
									st := rec.get()
									tok := tokens.Get()
									supporting := tok.Text.Muted
									if st.isTargetGroup {
										selection := reorderSelection(tok, opts.Accent)
										trayBg := resolveTrayBg(tok, opts.Surface)
										targetBg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), paintutil.Color(tok.Native, trayBg))
										supporting = selectionSupportingInk(tok, selection, supporting, targetBg)
									}
									return supporting
								}),
							)
					})
				})

			mount.KeyedUint64(func() uint64 {
				st := rec.get()
				if !st.hasHdrAct {
					return 0
				}
				return st.hdrActVer
			}, func(ver uint64) {
				if ver == 0 {
					return
				}
				ui.Row().Style(s.NoShrink(true), s.Gap(4), s.Align(s.Center)).Children(func() {
					if fn := rec.peek().header.headerActions; fn != nil {
						fn()
					}
				})
			})
		})

		showEmptyHint := ui.NewMemo(func() bool {
			h := rec.get().header
			return h.count == 0 && !h.collapsed && h.emptyMessage != ""
		})
		ui.Show(showEmptyHint, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(38),
				s.Padding(8, 12),
				s.BorderWidth(1),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Radius(func() float32 { return theme.NestedRadius(tokens.Get().Radius.Panel, 2) }),
				s.BorderColor(func() s.Color {
					st := rec.get()
					tok := tokens.Get()
					if st.isTargetGroup {
						selection := reorderSelection(tok, opts.Accent)
						trayBg := resolveTrayBg(tok, opts.Surface)
						targetBg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), paintutil.Color(tok.Native, trayBg))
						bg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), targetBg)
						return selectionEdge(tok, selection, opts.Accent, bg)
					}
					if st.isDisallowedGroup {
						return tok.Status.Danger.Border
					}
					return tok.Border.Subtle
				}),
				s.Background(func() s.Color {
					st := rec.get()
					tok := tokens.Get()
					if st.isTargetGroup {
						return reorderSelection(tok, opts.Accent).SurfaceHover
					}
					return tok.Surface.Inset
				}),
			).Children(func() {
				ui.Text(func() string { return rec.get().header.emptyMessage }).
					Tooltip(func() string { return rec.get().header.emptyMessage }).
					Style(
						s.SingleLine(true),
						paintutil.CaptionSize(tokens),
						s.TextColor(func() s.Color {
							st := rec.get()
							tok := tokens.Get()
							if st.isTargetGroup {
								selection := reorderSelection(tok, opts.Accent)
								trayBg := resolveTrayBg(tok, opts.Surface)
								targetBg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), paintutil.Color(tok.Native, trayBg))
								bg := theme.Composite(paintutil.Color(tok.Native, selection.SurfaceHover), targetBg)
								return selectionSupportingInk(tok, selection, selection.Text, bg)
							}
							return tok.Text.Muted
						}),
					)
			})
		})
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
