package reorderlist

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	type gripPaintSnap struct {
		bits uint64
		tok  uint64
	}
	paintutil.RepaintOn(func() any {
		st := rec.get()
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
		return gripPaintSnap{
			bits: bits,
			tok:  paintutil.TokenStamp(tokens.Get()),
		}
	}, grip)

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
	allowSel := opts.DragHandle == HandleHeader || (opts.DragHandle == HandleGripOnly && opts.OnSelect == nil)
	wrapText := opts.Wrap && !opts.Compact

	copyCol := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3))
	rec.copyEl = copyCol
	ui.OnCleanup(func() {
		if rec.copyEl == copyCol {
			rec.copyEl = ui.Element{}
		}
	})

	inSurface := (opts.DragHandle == HandleRow && opts.OnReorder != nil) || (opts.DragHandle != HandleHeader && opts.OnSelect != nil)
	passOnInactive := func() bool { return ctrl.surfacePassThrough(rec) }

	mountTitle := func(selectable, onSurface bool) {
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
			if onSurface {
				titleEl.PassThrough(passOnInactive)
			}
		}
		if selectable {
			titleEl.Selectable()
		} else {
			titleEl.Unselectable()
		}
	}

	copyCol.Children(func() {
		if opts.DragHandle == HandleHeader {
			header := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.MinHeight(theme.IconDefault+theme.SpaceInline))
			ctrl.bindSurfaceElement(rec, header)
			header.Children(func() {
				if opts.Header != nil {
					mount.KeyedUint64(func() uint64 { return rec.get().bodyVer }, func(uint64) { opts.Header(rec.peek().item) })
				} else {
					mountTitle(false, true)
				}
			})
		}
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
			if opts.DragHandle != HandleHeader {
				mountTitle(allowSel, inSurface)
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
					if inSurface {
						detailEl.PassThrough(passOnInactive)
					}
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
