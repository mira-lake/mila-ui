package reorderlist

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

// rowViewState captures one row's complete per-update presentation and policy
// snapshot so each mounted row updates reactively in place via ui.For.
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

	surface     Surface
	dragHandle  DragHandle
	compact     bool
	wrap        bool
	hideNumbers bool
	disabled    bool
	available   bool
	reduced     bool
	narrow      bool
	accent      s.Color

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
	hasSelectHandler  bool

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
		a.surface != b.surface || a.dragHandle != b.dragHandle ||
		a.compact != b.compact || a.wrap != b.wrap || a.hideNumbers != b.hideNumbers ||
		a.disabled != b.disabled || a.available != b.available || a.reduced != b.reduced || a.narrow != b.narrow ||
		a.accent != b.accent ||
		a.visActive != b.visActive || a.visFrom != b.visFrom || a.visTo != b.visTo ||
		a.isLifted != b.isLifted || a.isPressed != b.isPressed || a.isDisallowed != b.isDisallowed ||
		a.isDropGlow != b.isDropGlow || a.zIndex != b.zIndex || a.keyboardFocusActive != b.keyboardFocusActive ||
		a.isTargetGroup != b.isTargetGroup || a.isDisallowedGroup != b.isDisallowedGroup ||
		a.hasSelectHandler != b.hasSelectHandler ||
		a.hasLead != b.hasLead || a.leadVer != b.leadVer ||
		a.hasBody != b.hasBody || a.bodyVer != b.bodyVer ||
		a.hasTrail != b.hasTrail || a.trailVer != b.trailVer ||
		a.hasAct != b.hasAct || a.actVer != b.actVer ||
		a.hasHdrAct != b.hasHdrAct || a.hdrActVer != b.hdrActVer {
		return false
	}
	if a.item.ID != b.item.ID || a.item.Title != b.item.Title || a.item.Detail != b.item.Detail ||
		a.item.Icon != b.item.Icon || a.item.Disabled != b.item.Disabled {
		return false
	}
	if a.isHeader {
		ah, bh := a.header, b.header
		if ah.id != bh.id || ah.title != bh.title || ah.description != bh.description ||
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
	actionsEl  ui.Element
	poseY      *ui.Animated
	hoveredSig *ui.Signal[bool]
	snapSig    *ui.Signal[rowViewState]
}

func (ctrl *listController) mountRow(key string) {
	initSnap := ctrl.initialRowViewState(key)
	rec := &rowRecord{
		key:        key,
		poseY:      ui.NewAnimated(0, neighborSpring),
		hoveredSig: ui.NewSignal(false).OwnedWrite(),
		snapSig:    ui.NewSignalFunc(initSnap, rowViewStateEqual).OwnedWrite(),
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
	})

	if initSnap.isHeader {
		ctrl.mountGroupHeaderRow(rec)
		return
	}
	ctrl.mountItemRow(rec)
	if st := ctrl.curState; st != nil && initSnap.item.ID != "" &&
		(st.focus.PendingFocusID == initSnap.item.ID || st.focus.RevealID == initSnap.item.ID) {
		gen := ctrl.stateGen
		ctrl.c.Post(func() {
			if !ctrl.alive || ctrl.stateGen != gen || ctrl.curState != st {
				return
			}
			ctrl.consumePendingFocusAndReveal()
		})
	}
}

func (ctrl *listController) mountItemRow(rec *rowRecord) {
	c := ctrl.c
	tokens := ctrl.tokens
	dirReader := ctrl.dirReader

	row := ui.Row().
		Role(ui.RoleListItem).
		AccessSelected(func() bool { return rec.snapSig.Get().selectedRow })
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
			st := rec.snapSig.Get()
			tok := tokens.Get()
			hovered := !st.visActive && rec.hoveredSig.Get()
			flatSurface := st.surface == SurfaceInset || st.surface == SurfaceFlush
			selection := reorderSelection(tok, st.accent)
			trayBg := resolveTrayBg(tok, st.surface)
			minRowH, _ := reordercore.RowSizing(st.compact, st.narrow)
			stackAcc := !st.compact && st.narrow && (st.hasTrail || st.hasAct)

			var padAttr s.Attr
			switch {
			case st.compact:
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
					bg := theme.Composite(resolveColor(tok.Native, fill), resolveColor(tok.Native, trayBg))
					edge = selectionEdge(tok, selection, st.accent, bg)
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
	ui.Watch(func() [4]uint64 {
		st := rec.snapSig.Get()
		_ = tokens.Get()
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
		return [4]uint64{flags, uint64(st.index), uint64(st.surface), uint64(dirReader.Get())}
	}, func(_, _ [4]uint64) {
		if row.Valid() {
			row.Repaint()
		}
	})

	row.DrawOver(func(p *ui.Painter, r ui.Rect) {
		st := rec.snapSig.Peek()
		tok := resolvePaintTokens(tokens.Peek(), p.Theme())
		flatSurface := st.surface == SurfaceInset || st.surface == SurfaceFlush
		rtl := dirReader.Peek() == ui.RightToLeft
		selection := reorderSelection(tok, st.accent)
		trayBg := resolveTrayBg(tok, st.surface)

		var mark s.Color
		if st.selectedRow {
			mark = resolveColor(p.Theme(), selection.Mark)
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
				paintRowOverlay(p, r, resolveColor(p.Theme(), border), tok.Radius.Panel, mark, true, rtl)
			} else if st.selectedRow {
				paintRowOverlay(p, r, s.Color{}, tok.Radius.Control, mark, true, rtl)
			}
			return
		}
		if st.isDropGlow && flatSurface {
			paintRowOverlay(p, r, resolveColor(p.Theme(), selection.Mark), tok.Radius.Panel, mark, true, rtl)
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
					bg := theme.Composite(resolveColor(p.Theme(), fill), resolveColor(p.Theme(), trayBg))
					edge = resolveColor(p.Theme(), selectionEdge(tok, selection, st.accent, bg))
				}
				paintRowOverlay(p, r, edge, tok.Radius.Control, mark, tok.Traits.StrokeElevation, rtl)
			}
			showTopDiv := reordercore.ShowFlatTopDivider(st.index, st.prevIsHeader, st.selectedRow, st.visActive, st.visFrom, st.visTo)
			if showTopDiv {
				insetX := float32(12)
				if st.surface == SurfaceFlush {
					insetX = 0
				}
				if r.W > insetX*2 {
					hairline := resolveColor(p.Theme(), tok.Border.Hairline)
					p.Fill(ui.Rect{X: r.X + insetX, Y: r.Y, W: r.W - insetX*2, H: 1}, hairline, 0)
				}
			}
			return
		}

		if st.selectedRow {
			paintRowOverlay(p, r, s.Color{}, tok.Radius.Control, mark, true, rtl)
		}
	})

	row.Children(func() {
		ctrl.mountGrip(rec)

		// Layout shape switches dynamically between stacked-accessory (narrow with
		// Trailing/Actions) and inline desktop layout.
		type layoutModeKey struct {
			stacked     bool
			needSurface bool
		}
		layoutModeMemo := ui.NewMemo(func() layoutModeKey {
			st := rec.snapSig.Get()
			return layoutModeKey{
				stacked:     !st.compact && st.narrow && (st.hasTrail || st.hasAct),
				needSurface: (st.dragHandle == HandleRow && st.rowReorderable) || (st.hasSelectHandler && !st.disabled),
			}
		})

		ui.DynamicOn(layoutModeMemo.Get, func(mode layoutModeKey) {
			if mode.stacked {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
					primary := ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(8),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr {
							st := rec.snapSig.Get()
							_, gSize := reordercore.RowSizing(st.compact, st.narrow)
							return s.MinHeight(gSize)
						}),
					)
					if mode.needSurface {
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

			if mode.needSurface {
				surf := ui.Row().Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						st := rec.snapSig.Get()
						gap := float32(10)
						if st.compact || st.narrow {
							gap = 8
						}
						return s.Gap(gap)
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

	_ = c
}

func (ctrl *listController) mountGrip(rec *rowRecord) {
	c := ctrl.c
	tokens := ctrl.tokens

	gripHover := ui.NewSignal(false).OwnedWrite()

	grip := ui.ButtonBase().
		Label(func() string {
			st := rec.snapSig.Get()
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
			st := rec.snapSig.Get()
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
		Disabled(func() bool { return !rec.snapSig.Get().rowReorderable }).
		TabStop(rec.snapSig.Peek().rowReorderable).
		DimDisabled(false)

	rec.gripEl = grip
	grip.OnHover(func(in bool) { gripHover.Set(in) })
	ui.Watch(func() bool { return rec.snapSig.Get().rowReorderable }, func(ok, _ bool) {
		if grip.Valid() {
			grip.TabStop(ok)
		}
	})

	tokens.Peek().ConfigureFocusRing(grip, false)
	ui.Watch(tokens.Get, func(next, _ *theme.Tokens) {
		if grip.Valid() && next != nil {
			next.ConfigureFocusRing(grip, false)
		}
	})

	grip.Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			st := rec.snapSig.Get()
			tok := tokens.Get()
			_, gSize := reordercore.RowSizing(st.compact, st.narrow)
			flatSurface := st.surface == SurfaceInset || st.surface == SurfaceFlush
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
	ui.Watch(func() [3]bool {
		st := rec.snapSig.Get()
		_ = tokens.Get()
		return [3]bool{
			st.rowReorderable && st.keyboardFocusActive,
			grip.Focused(),
			grip.FocusVisible(),
		}
	}, func(_, _ [3]bool) {
		if grip.Valid() {
			grip.Repaint()
		}
	})

	grip.DrawOver(func(p *ui.Painter, r ui.Rect) {
		st := rec.snapSig.Peek()
		if !st.rowReorderable || !st.keyboardFocusActive {
			return
		}
		if ui.Untrack(grip.Focused) && !ui.Untrack(grip.FocusVisible) {
			tok := resolvePaintTokens(tokens.Peek(), p.Theme())
			tok.PaintFocusRing(p, r, tok.Radius.Control, false)
		}
	})

	grip.OnPointer(func(ev ui.PointerEvent) {
		st := rec.snapSig.Peek()
		ctrl.handleSourcePointer(st.item.ID, false, grip, ev)
	})
	grip.OnPressOutside(func() {
		if ctrl.ptr.active && ctrl.ptr.sourceEl == grip {
			ctrl.cancelPointerGesture(true)
		}
	})
	grip.OnFocus(func(focused bool) {
		if !focused {
			id := rec.snapSig.Peek().item.ID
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
		st := rec.snapSig.Peek()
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

	pinnedMemo := ui.NewMemo(func() bool { return rec.snapSig.Get().pinnedRow })
	grip.Children(func() {
		ui.DynamicOn(pinnedMemo.Get, func(pinned bool) {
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
		st := rec.snapSig.Get()
		if !st.available {
			return s.Of()
		}
		if st.isLifted {
			if st.isDisallowed {
				return s.Cursor(s.CursorNotAllowed)
			}
			return s.Cursor(s.CursorGrabbing)
		}
		if st.dragHandle == HandleRow && st.rowReorderable {
			return s.Cursor(s.CursorGrab)
		}
		if st.hasSelectHandler {
			return s.Cursor(s.CursorPointer)
		}
		return s.Of()
	}))

	selGuard := attachPressReleaseGuard(el, ctrl.probe, func() bool {
		return !ctrl.checkAvailableBase()
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		st := rec.snapSig.Peek()
		if st.dragHandle == HandleRow && st.rowReorderable {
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
		st := rec.snapSig.Peek()
		// When HandleRow is active on a reorderable row, StepDrag handles
		// sub-threshold tap discrimination cleanly so drags/swipes never select.
		if st.dragHandle == HandleRow && st.rowReorderable {
			return
		}
		if !st.hasSelectHandler || ctrl.onSelect == nil || !selGuard.AllowClick() {
			return
		}
		if !ctrl.checkAvailableSync() {
			return
		}
		ctrl.onSelect(st.item.ID)
	})
}

func (ctrl *listController) mountLeadingSlot(rec *rowRecord) {
	tokens := ctrl.tokens
	type leadKey struct {
		hasCustom bool
		hasIcon   bool
		icon      *ui.SVG
		compact   bool
		ver       uint64
	}
	leadMemo := ui.NewMemo(func() leadKey {
		st := rec.snapSig.Get()
		if st.hasLead {
			return leadKey{hasCustom: true, ver: st.leadVer}
		}
		if st.item.Icon != nil {
			return leadKey{hasIcon: true, icon: st.item.Icon, compact: st.compact}
		}
		return leadKey{}
	})

	ui.DynamicOn(leadMemo.Get, func(k leadKey) {
		if !k.hasCustom && !k.hasIcon {
			return
		}
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
			if k.hasCustom {
				if fn := rec.snapSig.Peek().item.Leading; fn != nil {
					fn()
				}
				return
			}
			if k.compact {
				ui.Row().Style(s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(k.icon).Style(
						s.Width(15),
						s.Height(15),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							if rec.snapSig.Get().disabled {
								return s.TextColor(tok.Disabled.Icon)
							}
							return s.TextColor(tok.Text.Secondary)
						}),
					).AccessHidden(true)
				})
				return
			}
			ui.Row().Style(
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderWidth(1),
				s.Dynamic(func() s.Attr {
					st := rec.snapSig.Get()
					tok := tokens.Get()
					chipSz := float32(32)
					if st.narrow {
						chipSz = 28
					}
					return s.Of(
						s.Width(chipSz),
						s.Height(chipSz),
						s.Radius(tok.Radius.Control),
						s.Background(tok.Surface.Inset),
						s.BorderColor(tok.Border.Hairline),
					)
				}),
			).Children(func() {
				ui.Icon(k.icon).Style(
					s.Width(theme.IconDefault),
					s.Height(theme.IconDefault),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						if rec.snapSig.Get().disabled {
							return s.TextColor(tok.Disabled.Icon)
						}
						return s.TextColor(tok.Text.Secondary)
					}),
				).AccessHidden(true)
			})
		})
	})
}

func (ctrl *listController) mountCopySlot(rec *rowRecord) {
	tokens := ctrl.tokens
	type copyModeKey struct {
		hasCustom  bool
		ver        uint64
		selectable bool
	}
	copyModeMemo := ui.NewMemo(func() copyModeKey {
		st := rec.snapSig.Get()
		if st.hasBody {
			return copyModeKey{hasCustom: true, ver: st.bodyVer}
		}
		allowSel := st.dragHandle == HandleGripOnly && !st.hasSelectHandler
		return copyModeKey{selectable: allowSel}
	})

	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
		ui.DynamicOn(copyModeMemo.Get, func(k copyModeKey) {
			if k.hasCustom {
				if fn := rec.snapSig.Peek().item.Body; fn != nil {
					fn()
				}
				return
			}
			titleEl := ui.Text(func() string { return rec.snapSig.Get().item.Title }).
				Hidden(func() bool { return rec.snapSig.Get().item.Title == "" }).
				Tooltip(func() string {
					st := rec.snapSig.Get()
					if st.wrap && !st.compact {
						return ""
					}
					return st.item.Title
				}).
				Style(
					s.FontWeight(s.Medium),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						st := rec.snapSig.Get()
						tok := tokens.Get()
						col := tok.Text.Primary
						if st.disabled {
							col = tok.Disabled.Text
						}
						if st.wrap && !st.compact {
							return s.Of(
								s.FontSize(tok.Typography.Body),
								s.TextColor(col),
								s.LineHeight(theme.LineHeightHeading),
								s.SingleLine(false),
							)
						}
						return s.Of(
							s.FontSize(tok.Typography.Body),
							s.TextColor(col),
							s.SingleLine(true),
						)
					}),
				)
			if k.selectable {
				titleEl.Selectable()
			} else {
				titleEl.Unselectable()
			}

			detailEl := ui.Text(func() string { return rec.snapSig.Get().item.Detail }).
				Hidden(func() bool {
					st := rec.snapSig.Get()
					return st.item.Detail == "" || st.compact
				}).
				Tooltip(func() string {
					st := rec.snapSig.Get()
					if st.wrap && !st.compact {
						return ""
					}
					return st.item.Detail
				}).
				Style(
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						st := rec.snapSig.Get()
						tok := tokens.Get()
						col := tok.Text.Muted
						if st.disabled {
							col = tok.Disabled.Text
						} else if st.selectedRow {
							selection := reorderSelection(tok, st.accent)
							hovered := !st.visActive && rec.hoveredSig.Get()
							fill := selection.Surface
							if hovered && !st.disabled {
								fill = selection.SurfaceHover
							}
							trayBg := resolveTrayBg(tok, st.surface)
							selBg := theme.Composite(resolveColor(tok.Native, fill), resolveColor(tok.Native, trayBg))
							col = selectionSupportingInk(tok, selection, col, selBg)
						}
						if st.wrap && !st.compact {
							return s.Of(
								s.FontSize(tok.Typography.Caption),
								s.TextColor(col),
								s.LineHeight(theme.LineHeightCaption),
								s.SingleLine(false),
							)
						}
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(col),
							s.SingleLine(true),
						)
					}),
				)
			if k.selectable {
				detailEl.Selectable()
			} else {
				detailEl.Unselectable()
			}
		})
	})
}

func (ctrl *listController) mountTrailingSlot(rec *rowRecord, inlineDesktop bool) {
	type trailKey struct {
		has bool
		ver uint64
	}
	trailMemo := ui.NewMemo(func() trailKey {
		st := rec.snapSig.Get()
		if !st.hasTrail {
			return trailKey{}
		}
		return trailKey{has: true, ver: st.trailVer}
	})

	ui.DynamicOn(trailMemo.Get, func(k trailKey) {
		if !k.has {
			return
		}
		ui.Row().Style(
			s.NoShrink(true),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				st := rec.snapSig.Get()
				var attrs []s.Attr
				if inlineDesktop && st.hasAct {
					attrs = append(attrs, s.PaddingEnd(2))
				}
				if st.visActive {
					attrs = append(attrs, s.Opacity(0.62))
				} else {
					attrs = append(attrs, s.Opacity(1))
				}
				return s.Of(attrs...)
			}),
		).Children(func() {
			if fn := rec.snapSig.Peek().item.Trailing; fn != nil {
				fn()
			}
		})
	})
}

func (ctrl *listController) mountActionsSlot(rec *rowRecord) {
	hasActions := ui.NewMemo(func() bool {
		return rec.snapSig.Get().hasAct
	})
	ui.Show(hasActions, func() {
		actRow := ui.Row().Style(
			s.NoShrink(true),
			s.Gap(2),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				if rec.snapSig.Get().visActive {
					return s.Opacity(0.58)
				}
				return s.Opacity(1)
			}),
		)
		rec.actionsEl = actRow
		ui.OnCleanup(func() {
			if rec.actionsEl == actRow {
				rec.actionsEl = ui.Element{}
			}
		})

		type actKey struct {
			has bool
			ver uint64
		}
		actKeySig := ui.NewSignal(actKey{
			has: rec.snapSig.Peek().hasAct,
			ver: rec.snapSig.Peek().actVer,
		}).OwnedWrite()
		actAlive := true
		ui.OnCleanup(func() { actAlive = false })

		ui.Watch(func() actKey {
			st := rec.snapSig.Get()
			return actKey{has: st.hasAct, ver: st.actVer}
		}, func(next, _ actKey) {
			if !actAlive || next == actKeySig.Peek() {
				return
			}
			// Immediately retire the replaced Actions subtree even while focused
			// so stale business callbacks cannot fire on subsequent Enter/Space;
			// move focus off the retiring subtree onto the row's grip first.
			hadFocus := actRow.Valid() && ui.Untrack(actRow.FocusWithin)
			if hadFocus && rec.gripEl.Valid() && rec.snapSig.Peek().rowReorderable {
				rec.gripEl.Focus(ui.FocusOptions{PreventScroll: true})
			}
			actKeySig.Set(next)
		})

		actRow.Children(func() {
			ui.DynamicOn(actKeySig.Get, func(k actKey) {
				if !k.has {
					return
				}
				if fn := rec.snapSig.Peek().item.Actions; fn != nil {
					fn()
				}
			})
		})
	})
}

func (ctrl *listController) mountOrdinalSlot(rec *rowRecord, allowDivider bool) {
	tokens := ctrl.tokens
	showOrd := ui.NewMemo(func() bool { return !rec.snapSig.Get().hideNumbers })
	ui.Show(showOrd, func() {
		showDivMemo := ui.NewMemo(func() bool {
			if !allowDivider {
				return false
			}
			st := rec.snapSig.Get()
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
				return reordercore.FormatOrdinal(rec.snapSig.Get().displayOrd)
			}
			ordValFn := func() float64 {
				return float64(rec.snapSig.Get().displayOrd)
			}
			motion.NumericText(ordTextFn, ordValFn, motion.NumericOptions{
				Animation:        &ordinalSpring,
				ReduceMotionFunc: func() bool { return rec.snapSig.Get().reduced },
			}).Style(
				s.FontWeight(s.Medium),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					st := rec.snapSig.Get()
					tok := tokens.Get()
					selection := reorderSelection(tok, st.accent)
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
						trayBg := resolveTrayBg(tok, st.surface)
						selBg := theme.Composite(resolveColor(tok.Native, fill), resolveColor(tok.Native, trayBg))
						ordCol = selectionSupportingInk(tok, selection, ordCol, selBg)
					}
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.TextColor(ordCol),
					)
				}),
			)
		})
	})
}

func (ctrl *listController) mountGroupHeaderRow(rec *rowRecord) {
	c := ctrl.c
	tokens := ctrl.tokens
	dirReader := ctrl.dirReader

	wrap := ui.Column().Style(
		ui.LivePose(ui.AnimatedPose{Y: rec.poseY}),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(4),
		s.Origin(0.5, 0.5),
		s.Dynamic(func() s.Attr {
			st := rec.snapSig.Get()
			tok := tokens.Get()
			flatSurface := st.surface == SurfaceInset || st.surface == SurfaceFlush
			padTop := float32(6)
			if st.index > 0 && flatSurface {
				padTop = 10
			}
			bg := s.Transparent
			if st.isTargetGroup {
				bg = reorderSelection(tok, st.accent).SurfaceHover
			} else if st.isDisallowedGroup {
				bg = tok.Status.Danger.Surface
			}
			return s.Of(
				s.Padding(padTop, 10, 4, 10),
				s.Radius(theme.NestedRadius(tok.Radius.Panel, 2)),
				s.Background(bg),
			)
		}),
	)
	rec.rowEl = wrap

	wrap.Children(func() {
		showDiv := ui.NewMemo(func() bool {
			st := rec.snapSig.Get()
			flatSurface := st.surface == SurfaceInset || st.surface == SurfaceFlush
			return !st.isTargetGroup && !st.isDisallowedGroup && flatSurface && st.index > 0
		})
		ui.Show(showDiv, func() {
			divider.Divider(divider.Options{Hairline: true, Decorative: true}).
				Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0)).
				IgnoreInput(true)
		})

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(24), s.Gap(6), s.Align(s.Center)).Children(func() {
			if ctrl.onToggleCollapse != nil {
				type toggleGlyphKey struct {
					collapsed bool
					rtl       bool
				}
				glyphMemo := ui.NewMemo(func() toggleGlyphKey {
					st := rec.snapSig.Get()
					return toggleGlyphKey{
						collapsed: st.header.collapsed,
						rtl:       dirReader.Get() == ui.RightToLeft,
					}
				})
				restoreToggleFocus := false
				ui.DynamicOn(glyphMemo.Get, func(gk toggleGlyphKey) {
					glyph := icons.ChevronDown()
					if gk.collapsed {
						glyph = icons.ChevronRight()
						if gk.rtl {
							glyph = icons.ChevronLeft()
						}
					}
					toggleLabel := func() string {
						st := rec.snapSig.Get()
						if st.header.collapsed {
							return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupExpand", map[string]any{"title": st.header.title})
						}
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupCollapse", map[string]any{"title": st.header.title})
					}
					btn := button.IconButton(toggleLabel, glyph, button.Style{
						Size:             button.Mini,
						Variant:          button.Quiet,
						ReduceMotionFunc: func() bool { return rec.snapSig.Get().reduced },
					}).Expanded(func() bool { return !rec.snapSig.Get().header.collapsed }).
						Style(s.Cursor(s.CursorPointer))
					if restoreToggleFocus {
						restoreToggleFocus = false
						btn.AutoFocus(ui.FocusOptions{PreventScroll: true})
					}
					btnGuard := attachPressReleaseGuard(btn, ctrl.probe, func() bool {
						return !ctrl.checkAvailableBase()
					})
					btn.OnClick(func() {
						if !btnGuard.AllowClick() || !ctrl.checkAvailableSync() {
							return
						}
						wasFocused := btn.Valid() && ui.Untrack(btn.Focused)
						st := rec.snapSig.Peek()
						if ctrl.onToggleCollapse != nil {
							restoreToggleFocus = wasFocused
							ctrl.onToggleCollapse(st.header.id, !st.header.collapsed)
							ui.Flush()
							restoreToggleFocus = false
						}
					})
				})
			}

			iconMemo := ui.NewMemo(func() *ui.SVG { return rec.snapSig.Get().header.icon })
			ui.DynamicOn(iconMemo.Get, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(
					s.Width(13),
					s.Height(13),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						st := rec.snapSig.Get()
						tok := tokens.Get()
						col := tok.Text.Muted
						if st.isTargetGroup {
							col = reorderSelection(tok, st.accent).Mark
						}
						return s.TextColor(col)
					}),
				).AccessHidden(true)
			})

			ui.Row().
				Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).
				Role(ui.RoleHeading).
				Label(func() string { return rec.snapSig.Get().item.Title }).
				Description(func() string {
					if rec.snapSig.Get().header.rejectIncoming {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupRejectIncoming", nil)
					}
					return ""
				}).
				Children(func() {
					ui.Text(func() string { return rec.snapSig.Get().header.title }).
						Tooltip(func() string { return rec.snapSig.Get().header.title }).
						Style(
							s.FontWeight(s.Semibold),
							s.SingleLine(true),
							s.MinWidth(0),
							s.Dynamic(func() s.Attr {
								st := rec.snapSig.Get()
								tok := tokens.Get()
								col := tok.Text.Muted
								if st.isTargetGroup {
									selection := reorderSelection(tok, st.accent)
									trayBg := resolveTrayBg(tok, st.surface)
									targetBg := theme.Composite(resolveColor(tok.Native, selection.SurfaceHover), resolveColor(tok.Native, trayBg))
									col = selectionSupportingInk(tok, selection, selection.Text, targetBg)
								} else if st.isDisallowedGroup {
									col = tok.Status.Danger.Text
								}
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(col))
							}),
						)

					countLabel := func() string { return strconv.Itoa(rec.snapSig.Get().header.count) }
					tag.Tag(countLabel, tag.Options{
						Size:       tag.TagMicro,
						Pill:       true,
						Borderless: true,
						ToneFunc: func() tag.Tone {
							if rec.snapSig.Get().isDisallowedGroup {
								return tag.TagDanger
							}
							return tag.TagNeutral
						},
						ColorFunc: func() s.Color {
							st := rec.snapSig.Get()
							if st.isTargetGroup {
								return reorderSelection(tokens.Get(), st.accent).Mark
							}
							return s.Color{}
						},
					}).Style(
						s.FontFeatures("tnum"),
						s.Dynamic(func() s.Attr {
							st := rec.snapSig.Get()
							tok := tokens.Get()
							if st.isTargetGroup {
								return s.Background(reorderSelection(tok, st.accent).SurfacePressed)
							}
							if !st.isDisallowedGroup {
								return s.Background(tok.Surface.Inset)
							}
							return s.Of()
						}),
					)

					showBan := ui.NewMemo(func() bool { return rec.snapSig.Get().header.rejectIncoming })
					ui.Show(showBan, func() {
						ui.Icon(icons.Ban()).
							Tooltip(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "reorderListGroupRejectIncoming", nil)
							}).
							Style(
								s.Width(12),
								s.Height(12),
								s.NoShrink(true),
								s.Dynamic(func() s.Attr {
									st := rec.snapSig.Get()
									tok := tokens.Get()
									if st.isDisallowedGroup {
										return s.TextColor(tok.Status.Danger.Mark)
									}
									return s.TextColor(tok.Text.Secondary)
								}),
							).AccessHidden(true)
					})

					showDesc := ui.NewMemo(func() bool { return rec.snapSig.Get().header.description != "" })
					ui.Show(showDesc, func() {
						ui.Text(func() string { return rec.snapSig.Get().header.description }).
							Tooltip(func() string { return rec.snapSig.Get().header.description }).
							Style(
								s.SingleLine(true),
								s.MinWidth(0),
								s.Dynamic(func() s.Attr {
									st := rec.snapSig.Get()
									tok := tokens.Get()
									supporting := tok.Text.Muted
									if st.isTargetGroup {
										selection := reorderSelection(tok, st.accent)
										trayBg := resolveTrayBg(tok, st.surface)
										targetBg := theme.Composite(resolveColor(tok.Native, selection.SurfaceHover), resolveColor(tok.Native, trayBg))
										supporting = selectionSupportingInk(tok, selection, supporting, targetBg)
									}
									return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(supporting))
								}),
							)
					})
				})

			type hdrActKey struct {
				has bool
				ver uint64
			}
			hdrActMemo := ui.NewMemo(func() hdrActKey {
				st := rec.snapSig.Get()
				if !st.hasHdrAct {
					return hdrActKey{}
				}
				return hdrActKey{has: true, ver: st.hdrActVer}
			})
			ui.DynamicOn(hdrActMemo.Get, func(k hdrActKey) {
				if !k.has {
					return
				}
				ui.Row().Style(s.NoShrink(true), s.Gap(4), s.Align(s.Center)).Children(func() {
					if fn := rec.snapSig.Peek().header.headerActions; fn != nil {
						fn()
					}
				})
			})
		})

		showEmptyHint := ui.NewMemo(func() bool {
			h := rec.snapSig.Get().header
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
				s.Dynamic(func() s.Attr {
					st := rec.snapSig.Get()
					tok := tokens.Get()
					dropBorder, dropBg := tok.Border.Subtle, tok.Surface.Inset
					if st.isTargetGroup {
						selection := reorderSelection(tok, st.accent)
						trayBg := resolveTrayBg(tok, st.surface)
						targetBg := theme.Composite(resolveColor(tok.Native, selection.SurfaceHover), resolveColor(tok.Native, trayBg))
						dropBg = selection.SurfaceHover
						bg := theme.Composite(resolveColor(tok.Native, dropBg), targetBg)
						dropBorder = selectionEdge(tok, selection, st.accent, bg)
					} else if st.isDisallowedGroup {
						dropBorder = tok.Status.Danger.Border
					}
					return s.Of(
						s.Radius(theme.NestedRadius(tok.Radius.Panel, 2)),
						s.BorderColor(dropBorder),
						s.Background(dropBg),
					)
				}),
			).Children(func() {
				ui.Text(func() string { return rec.snapSig.Get().header.emptyMessage }).
					Tooltip(func() string { return rec.snapSig.Get().header.emptyMessage }).
					Style(
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							st := rec.snapSig.Get()
							tok := tokens.Get()
							dropText := tok.Text.Muted
							if st.isTargetGroup {
								selection := reorderSelection(tok, st.accent)
								trayBg := resolveTrayBg(tok, st.surface)
								targetBg := theme.Composite(resolveColor(tok.Native, selection.SurfaceHover), resolveColor(tok.Native, trayBg))
								bg := theme.Composite(resolveColor(tok.Native, selection.SurfaceHover), targetBg)
								dropText = selectionSupportingInk(tok, selection, selection.Text, bg)
							}
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(dropText))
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
	return theme.Composite(resolveColor(tok.Native, trayFill), resolveColor(tok.Native, tok.Surface.Canvas))
}

func reorderSelection(tok *theme.Tokens, accent s.Color) theme.SelectionTokens {
	selection := tok.Selection
	if !accent.IsSet() {
		return selection
	}
	resolved := resolveColor(tok.Native, accent)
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
		resolveColor(tok.Native, preferred),
		resolveColor(tok.Native, bg),
		theme.ContrastNormalText,
		resolveColor(tok.Native, selection.Text),
	)
}

func selectionEdge(tok *theme.Tokens, selection theme.SelectionTokens, accent, bg s.Color) s.Color {
	if !accent.IsSet() || resolveColor(tok.Native, accent).SRGB().A == 0 {
		return selection.Border
	}
	return paintutil.FitInk(
		resolveColor(tok.Native, selection.Border),
		resolveColor(tok.Native, bg),
		theme.ContrastNonText+0.05,
		resolveColor(tok.Native, selection.Mark),
	)
}

func paintRowOverlay(p *ui.Painter, r ui.Rect, edge s.Color, radius float32, mark s.Color, inset, rtl bool) {
	// Paint the perimeter first so the selection mark stays visible inside
	// it. An overlay stroke leaves flat rows' layout width intact on lift.
	if edge.IsSet() && edge.SRGB().A != 0 {
		p.Border(r, edge, 1, radius)
	}
	if !mark.IsSet() || mark.SRGB().A == 0 {
		return
	}
	const width = float32(2)
	offset := float32(0)
	if inset {
		offset = 2
	}
	x := r.X + offset
	if rtl {
		x = r.X + r.W - offset - width
	}
	p.Fill(ui.Rect{X: x, Y: r.Y + 4, W: width, H: max(4, r.H-8)}, mark, 1)
}
