package tabs

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tabRowRuntime struct {
	id               string
	shell            ui.Element
	tab              ui.Element
	item             ui.Reader[*Item]
	selected         *ui.Memo[bool]
	disabled         *ui.Memo[bool]
	layout           ui.Reader[*tabscore.TabItemLayout]
	reorderable      *ui.Memo[bool]
	animX            *ui.Animated
	animY            *ui.Animated
	hoveredSig       *ui.Signal[bool]
	pressedSig       *ui.Signal[bool]
	tabHovered       bool
	shellHovered     bool
	pressed          bool
	pressCanceled    bool
	suppressFocusVis bool
	pressGen         uint32
}

func renderTabRow(st *tabsState, key string) {
	row := &tabRowRuntime{id: st.peekSnapshot().rowID(key)}
	row.item = ui.NewMemoFunc(func() *Item {
		snap := st.snapMemo.Get()
		if idx, ok := snap.byKey[key]; ok && idx >= 0 && idx < len(snap.list) {
			// The panel owns Content. A row with unchanged metadata
			// must not retain an earlier version of its closure.
			it := snap.list[idx]
			it.Content = nil
			return &it
		}
		return &Item{ID: row.id}
	}, func(a, b *Item) bool {
		return sameTabMetadata(*a, *b)
	})

	row.selected = ui.NewMemo(func() bool {
		sel := st.selMemo.Get()
		return sel.selected >= 0 && row.id != "" && sel.id == row.id && !row.item.Get().Disabled
	})
	row.disabled = ui.NewMemo(func() bool {
		return row.item.Get().Disabled
	})
	row.layout = ui.NewMemoFunc(func() *tabscore.TabItemLayout {
		it := row.item.Get()
		on := row.selected.Get()
		so := st.stripOpts
		ov := st.overflowSig.Get()
		count := len(st.snapMemo.Get().list)
		so.MaxTabWidth = ov.CappedScrollMaxTabWidth(so, tabStripMetrics, count, st.hasAdd, st.trailing != nil)
		tabW := st.compressMemo.Get().tabW
		lay := tabscore.ResolveTabLayout(so, tabStripMetrics, it.Closable, on, tabW)
		return &lay
	}, func(a, b *tabscore.TabItemLayout) bool {
		return *a == *b
	})

	row.hoveredSig = ui.NewSignal(false).OwnedWrite()
	row.pressedSig = ui.NewSignal(false).OwnedWrite()
	clippedSig := ui.NewSignal(false).OwnedWrite()

	shell := ui.Box().Style(s.NoShrink(true))
	if st.onReorder != nil {
		row.reorderable = ui.NewMemo(func() bool {
			if st.c.WindowHidden().Get() {
				return false
			}
			return len(st.snapMemo.Get().list) > 1 && !row.item.Get().Disabled
		})
		row.animX = ui.NewAnimated(0, tabNeighborSpring)
		row.animY = ui.NewAnimated(0, tabSettleSpring)
		shell.Style(
			ui.LivePose(ui.AnimatedPose{X: row.animX, Y: row.animY}),
			s.Dynamic(func() s.Attr {
				if st.drag.activeIDSig != nil && st.drag.activeIDSig.Get() == row.id {
					return s.ZIndex(10)
				}
				if st.zIndexIDSig != nil && st.zIndexIDSig.Get() == row.id {
					return s.ZIndex(5)
				}
				return s.ZIndex(0)
			}),
		)
	}
	row.shell = shell
	shell.OnHover(func(h bool) {
		row.shellHovered = h
		row.syncHover(st)
	})
	row.attachDeckDivider(st)
	shell.Children(func() {
		row.mountTab(st, clippedSig)
		row.mountClose(st)
	})

	primaryForID := row.id != "" && key == "tab:"+row.id
	if primaryForID {
		st.tabRows[row.id] = row
		if st.searchOpts != nil && !st.hasAdd {
			// Let the strip focus a replacement tab before falling back to search.
			handoff := mount.HandoffOnRemoval{PreventScroll: true, Candidates: func() []ui.Element {
				if !st.inputEnabled() {
					return nil
				}
				return []ui.Element{st.searchTriggerEl}
			}}
			handoff.Watch(row.tab)
		}
		if panel := st.panelElems[row.id]; panel.Valid() && row.tab.Valid() {
			row.tab.Controls(panel)
		}
		if st.pendingFocusID == row.id {
			wantFocusVis := st.pendingFocusVis
			st.pendingFocusID = ""
			st.pendingFocusVis = false
			if st.activeIDPeek() == row.id {
				st.focusRecoveredTab(row, wantFocusVis)
			}
		}
		ui.OnCleanup(func() {
			st.markTabBlurred(row.id, false)
			if st.pressedRowID == row.id {
				st.pressedRowID = ""
			}
			if st.tabRows[row.id] == row {
				delete(st.tabRows, row.id)
			}
			row.shell = ui.Element{}
			row.tab = ui.Element{}
		})
	} else {
		ui.OnCleanup(func() {
			row.shell = ui.Element{}
			row.tab = ui.Element{}
		})
	}
}

func (row *tabRowRuntime) syncHover(st *tabsState) {
	comb := row.tabHovered || row.shellHovered
	if row.hoveredSig.Peek() != comb {
		row.hoveredSig.Set(comb)
	}
	if st.variant == Deck && st.listEl.Valid() {
		st.listEl.Repaint()
	}
}

func (row *tabRowRuntime) attachDeckDivider(st *tabsState) {
	if st.variant != Deck {
		return
	}
	// Paint Deck inactive divider on the visual left neighbor shell.
	row.shell.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !st.alive {
			return
		}
		snap := st.peekSnapshot()
		leftIdx, ok := snap.byID[row.id]
		if !ok {
			return
		}
		from, to := st.drag.activeIdx, st.drag.targetIdx
		// Invert the slot mapping in DeckDividerPair: remove the lifted
		// tab, then leave a gap at the destination, in logical order.
		slot := leftIdx
		if from >= 0 {
			if slot == from {
				return
			}
			if slot > from {
				slot--
			}
			if slot >= to {
				slot++
			}
		}
		items := snap.list
		_, rightIdx, ok := tabscore.DeckDividerPair(slot, len(items), from, to)
		if !ok {
			return
		}
		sel := st.peekSelection()
		rtl := st.dirReader.Peek() == ui.RightToLeft
		rightRow := st.rowByID(items[rightIdx].ID)
		stripDis := p.Disabled()
		leftDis := items[leftIdx].Disabled || stripDis
		rightDis := items[rightIdx].Disabled || stripDis
		leftHov := row.tabHovered || row.shellHovered
		rightHov := rightRow != nil && (rightRow.tabHovered || rightRow.shellHovered)
		if !tabscore.ShouldDrawDeckDivider(leftIdx, rightIdx, sel.selected, sel.index, leftDis, leftHov, rightDis, rightHov) {
			return
		}
		if line, ok := tabscore.DeckTabDividerRect(toCoreRect(r), theme.SpaceMicro, rtl); ok {
			tok := paintutil.PaintTokens(st.tokens.Peek(), p.Theme())
			divCol := paintutil.Color(p.Theme(), tok.Border.Subtle)
			p.Fill(fromCoreRect(line), divCol, .5)
		}
	})
}

func (row *tabRowRuntime) mountTab(st *tabsState, clippedSig *ui.Signal[bool]) {
	tipMemo := ui.NewMemo(func() string {
		it := row.item.Get()
		lay := row.layout.Get()
		force := !lay.ShowLabel || clippedSig.Get()
		return tabscore.TooltipText(it.Label, it.Subtitle, it.Attention, force)
	})

	tab := ui.Box().
		Role(ui.RoleTab).
		Focusable().
		DimDisabled(false).
		Label(func() string { return row.item.Get().Label }).
		Checked(row.selected).
		TabStop(!row.disabled.Peek() && row.selected.Peek()).
		Disabled(func() bool { return row.item.Get().Disabled })
	row.tab = tab
	dismissTip := row.bindFocus(st, tipMemo)
	// Expose Alt+Shift+Left/Right accessibility shortcut hints when reorderable.
	if st.onReorder != nil {
		tab.KeyShortcuts(ui.Alt|ui.Shift, ui.KeyLeft).KeyShortcuts(ui.Alt|ui.Shift, ui.KeyRight)
	}
	row.bindAppearance(st)
	row.bindActivation(st, dismissTip)
	row.mountContent(st, clippedSig)
}

func (row *tabRowRuntime) bindFocus(st *tabsState, tipMemo *ui.Memo[string]) func() {
	tab := row.tab
	nativeTipOnFocusSig := ui.NewSignal(false).OwnedWrite()
	focusTipDismissedSig := ui.NewSignal(false).OwnedWrite()
	ui.TooltipBase(tab, tipMemo.Get, func(tip ui.Element) {
		tip.Label(tipMemo.Get).Hidden(func() bool { return tipMemo.Get() == "" })
	})
	showFallbackTipMemo := ui.NewMemo(func() bool {
		return tab.FocusVisible() &&
			!row.disabled.Get() &&
			!st.c.WindowHidden().Get() &&
			!st.search.openSig.Get() &&
			tipMemo.Get() != "" &&
			!nativeTipOnFocusSig.Get() &&
			!focusTipDismissedSig.Get()
	})
	ui.Show(showFallbackTipMemo, func() {
		ui.AttachTo(tab, ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 6}, func(tip ui.Element) {
			tip.Role(ui.RoleTooltip).
				Label(tipMemo.Get).
				IgnoreInput(true).
				PassThrough(true).
				Style(
					s.Padding(4, 8),
					s.BorderWidth(theme.BorderWidthBase),
					s.Radius(func() float32 { return st.tokens.Get().Radius.Small }),
					s.Background(func() s.Color { return st.tokens.Get().Surface.Overlay }),
					paintutil.BorderSubtle(st.tokens),
				).
				Children(func() {
					ui.Text(tipMemo.Get).Style(
						paintutil.CaptionSize(st.tokens),
						paintutil.PrimaryText(st.tokens),
					)
				})
		})
	})
	tab.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 && !st.drag.core.IsLifted() && showFallbackTipMemo.Peek() {
			focusTipDismissedSig.Set(true)
			return true
		}
		return false
	})

	ui.Watch(func() bool {
		return !row.disabled.Get() && row.selected.Get()
	}, func(next, _ bool) {
		if tab.Valid() {
			tab.TabStop(next)
		}
	})

	tab.FocusRing(false)

	tab.OnFocus(func(f bool) {
		if f {
			nativeTipOnFocusSig.Set(tipMemo.Peek() != "")
			focusTipDismissedSig.Set(false)
			st.focusedTabID = row.id
			st.focusedTabVis = ui.Untrack(tab.FocusVisible) && !row.suppressFocusVis
			st.prevFocusedTabID = ""
			st.prevFocusedTabVis = false
		} else {
			nativeTipOnFocusSig.Set(false)
			focusTipDismissedSig.Set(false)
			row.suppressFocusVis = false
			st.markTabBlurred(row.id, st.c.WindowActive().Peek() && !row.disabled.Peek() && st.tabPresentAndEnabled(row.id))
			if st.drag.core.PressID() == row.id {
				st.drag.cancelDrag(st, true, false)
			}
		}
		st.plucked.markDirty(st)
	})
	return func() {
		if showFallbackTipMemo.Peek() {
			focusTipDismissedSig.Set(true)
		}
	}
}

// The strip clips at the row edges. Fit the button ring around the content
// inside those bounds, leaving room below it for the independent selection mark.
func paintTabFocusRing(p *ui.Painter, r ui.Rect, tok *theme.Tokens, v Variant) {
	inset := tok.Focus.Offset + tok.Focus.Width
	if _, halo := tok.PaintedFocusColors(false); halo.A > 0 {
		inset += 2
	}
	x, y := inset, inset+1
	if v == Card || v == Deck {
		x, y = inset+2, inset+2
	}
	bottom := y
	if v == Line || v == Card {
		bottom = inset + 4
	}
	r.X, r.Y = r.X+x, r.Y+y
	r.W, r.H = r.W-2*x, r.H-y-bottom
	if r.W > 0 && r.H > 0 {
		tok.PaintFocusRing(p, r, tok.Radius.Control, false)
	}
}

func (row *tabRowRuntime) bindAppearance(st *tabsState) {
	tab := row.tab
	h := tabscore.RowHeight(st.stripOpts)
	compress := st.overflow == TabOverflowCompress
	tab.Style(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Height(h),
		s.Dynamic(func() s.Attr {
			tok := st.tokens.Get()
			lay := row.layout.Get()
			on := row.selected.Get()
			dis := row.disabled.Get()
			hov := !dis && row.hoveredSig.Get()
			prs := !dis && row.pressedSig.Get()
			draggingThis := st.drag.activeIDSig != nil && st.drag.activeIDSig.Get() == row.id
			rtl := st.dirReader.Get() == ui.RightToLeft
			accent := paintutil.Color(tok.Native, st.accent)
			mark := tabMarkColor(tok, accent)
			if dis {
				mark = tok.Disabled.Icon
			}

			var attrs [16]s.Attr
			n := 0
			attrs[n] = s.Gap(lay.Gap)
			n++
			attrs[n] = s.MaxWidth(lay.MaxWidth)
			n++
			attrs[n] = s.FontSize(tabFontSize(tok, st.compact))
			n++
			if compress {
				attrs[n] = s.Width(st.compressMemo.Get().tabW)
				n++
			}
			if !lay.ShowLabel {
				attrs[n] = s.Justify(s.Center)
				n++
				if !compress {
					attrs[n] = s.MinWidth(min(tabscore.CompressMinTabWidth, lay.MaxWidth))
					n++
				}
			}
			if lay.ShowClose && rtl {
				attrs[n] = s.Padding(0, lay.SidePad, 0, lay.ClosePad)
				n++
			} else if lay.ShowClose {
				attrs[n] = s.Padding(0, lay.ClosePad, 0, lay.SidePad)
				n++
			} else {
				attrs[n] = s.Padding(0, lay.SidePad, 0, lay.SidePad)
				n++
			}

			if draggingThis {
				attrs[n] = s.Cursor(s.CursorGrabbing)
				n++
			} else if row.reorderable != nil && row.reorderable.Get() && !dis {
				attrs[n] = s.Cursor(s.CursorPointer)
				n++
			}

			attrs[n] = tabSurfaceAttr(st.variant, tok, accent, on, hov, prs, dis)
			n++
			attrs[n] = tabVariantChromeAttr(st.variant, tok, accent, on, hov, prs, dis)
			n++
			if !dis {
				// Native :disabled cascade ensures ancestor Disabled renders
				// muted visuals on the same frame without posting a second frame.
				attrs[n] = s.Disabled(s.Of(
					tabSurfaceAttr(st.variant, tok, accent, on, false, false, true),
					tabVariantChromeAttr(st.variant, tok, accent, on, false, false, true),
					s.Cursor(s.CursorDefault),
				))
				n++
			}
			if draggingThis {
				attrs[n] = styleDraggedTabAttr(st.variant, tok, accent, mark)
				n++
			}
			return s.Of(attrs[:n]...)
		}),
	)

	paintutil.RepaintOn(func() any {
		return !row.layout.Get().ShowLabel && row.item.Get().Attention != ""
	}, tab)

	// Paint bottom underline (Line/Card), rounded focus ring, and compressed Attention corner dot.
	tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !st.alive {
			return
		}
		dis := p.Disabled() || row.disabled.Peek()
		mark := st.markColor(p, dis)
		lay := row.layout.Peek()
		on := row.selected.Peek()
		draggingThis := st.drag.activeIDSig != nil && st.drag.activeIDSig.Peek() == row.id
		if (st.variant == Line || st.variant == Card) && on && !draggingThis && st.indicator.id != row.id {
			p.Fill(indicatorRect(r, lay.UnderlineInset), mark, 1)
		}
		if !dis && !draggingThis && ui.Untrack(tab.FocusVisible) {
			paintTabFocusRing(p, r, paintutil.PaintTokens(st.tokens.Peek(), p.Theme()), st.variant)
		}
		it := row.item.Peek()
		if !lay.ShowLabel && it.Attention != "" {
			rtl := st.dirReader.Peek() == ui.RightToLeft
			if dot, ok := tabscore.AttentionDotRect(toCoreRect(r), rtl); ok {
				p.Fill(fromCoreRect(dot), mark, dot.W/2)
			}
		}
	})
}

func (row *tabRowRuntime) bindActivation(st *tabsState, dismissTip func()) {
	tab := row.tab
	tab.OnHover(func(h bool) {
		row.tabHovered = h
		row.syncHover(st)
		st.plucked.onTabHover(st, h)
	})

	rowDisPeek := func() bool {
		return row.item.Peek().Disabled || st.isDisabledPeek()
	}
	var onPtr func(ui.PointerEvent)
	if st.onReorder != nil {
		onPtr = func(ev ui.PointerEvent) {
			st.drag.onTabPointer(st, row.id, ev)
		}
	}
	allow := row.bindTabPress(st, rowDisPeek, dismissTip, onPtr)
	tab.OnClick(func() {
		if !allow() {
			return
		}
		if st.drag.consumeClickSuppressed(row.id) {
			return
		}
		st.selectTab(row.id, false, false, true)
	})
}

func (row *tabRowRuntime) setPressed(st *tabsState, down, canceled bool) {
	row.pressed = down
	if down {
		row.pressCanceled = false
		if row.id != "" {
			st.pressedRowID = row.id
		}
		if st.focusedTabID == row.id && row.tab.Valid() {
			st.focusedTabVis = ui.Untrack(row.tab.FocusVisible) && !row.suppressFocusVis
		}
	} else {
		if canceled {
			row.pressCanceled = true
		}
		if st.pressedRowID == row.id {
			st.pressedRowID = ""
		}
	}
	if row.pressedSig.Peek() != down {
		row.pressedSig.Set(down)
	}
	st.plucked.markDirty(st)
}

func (row *tabRowRuntime) mountContent(st *tabsState, clippedSig *ui.Signal[bool]) {
	tab := row.tab
	// Tab content children: icon/first-rune, label (with clipped probe), attention bullet, close spacer.
	tab.Children(func() {
		showLabelMemo := ui.NewMemo(func() bool { return row.layout.Get().ShowLabel })

		// Leading icon when present (both full and icon-only compressed modes).
		ui.DynamicOn(func() *ui.SVG { return row.item.Get().Icon }, func(svg *ui.SVG) {
			if svg == nil {
				return
			}
			icon := ui.Icon(svg).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.NoShrink(true),
			).AccessHidden(true)
			if st.variant == Deck {
				icon.Style(s.Dynamic(func() s.Attr {
					if row.selected.Get() && !row.disabled.Get() {
						tok := st.tokens.Get()
						return s.Of(
							s.TextColor(tabMarkColor(tok, paintutil.Color(tok.Native, st.accent))),
							s.Disabled(s.TextColor(tok.Disabled.Text)),
						)
					}
					return s.Attr{}
				}))
			}
		})

		// Text-only fallback rune when compressed below label threshold without an icon.
		ui.Show(func() bool {
			return !showLabelMemo.Get() && row.item.Get().Icon == nil
		}, func() {
			ui.Box().Style(
				s.MinWidth(theme.IconSmall),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
			).AccessHidden(true).Children(func() {
				ui.Text(func() string {
					return tabscore.FirstVisibleRune(row.item.Get().Label)
				}).Style(s.SingleLine(true), s.NoShrink(true)).AccessHidden(true)
			})
		})

		// Refresh only the native label and its width reservation.
		ui.DynamicOn(func() int {
			if !showLabelMemo.Get() {
				return -1
			}
			return st.fontGen.Get()
		}, func(gen int) {
			if gen < 0 {
				return
			}
			readLabel := func() string { return row.item.Get().Label }
			var labelEl ui.Element
			if st.overflow == TabOverflowCompress {
				labelEl = ui.Text(readLabel).Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Grow(1),
					s.Ellipsis("…"),
				)
			} else {
				// Pair the visible label with an opacity-0, zero-height semibold
				// native text node so the container reserves the exact inherited
				// bold width (including ancestor letter-spacing and font changes)
				// without shifting on selection, adding paint-time shaping, or
				// blocking MaxTabWidth shrinking.
				ui.Column().Style(s.MinWidth(0), s.Shrink(1)).Children(func() {
					labelEl = ui.Text(readLabel).Style(
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
					ui.Text(readLabel).Style(
						s.MinWidth(0),
						s.Height(0),
						s.Overflow(s.Clip),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.FontWeight(s.Semibold),
						s.Opacity(0),
					).AccessHidden(true).IgnoreInput(true)
				})
			}
			cut := labelEl.Truncated()
			readCut := cut.Get
			if clippedSig.Peek() {
				// A replacement label reports false until its first layout.
				// Keep a visible tooltip through that unmeasured frame.
				size := labelEl.Size()
				readCut = func() bool { return cut.Get() || size.Get() == (ui.Size{}) }
			}
			readers.WatchBool(readCut, func(next, _ bool) { clippedSig.Set(next) })
		})

		ui.Show(func() bool {
			return showLabelMemo.Get() && row.item.Get().Attention != ""
		}, func() {
			ui.Text("\u2022").Style(
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := st.tokens.Get()
					if row.disabled.Get() {
						return s.TextColor(tok.Disabled.Icon)
					}
					return s.Of(
						s.TextColor(tabMarkColor(tok, paintutil.Color(tok.Native, st.accent))),
						s.Disabled(s.TextColor(tok.Disabled.Icon)),
					)
				}),
			).AccessHidden(true)
		})

		// Reserve exact horizontal space for the sibling close button so labels
		// ellipsize before the × without colliding.
		ui.Show(func() bool { return row.layout.Get().ShowClose }, func() {
			ui.Box().Style(
				s.NoShrink(true),
				s.Height(1),
				s.Width(func() float32 {
					return toButtonSize(row.layout.Get().CloseSize).Height()
				}),
			).AccessHidden(true)
		})
	})
}

func (row *tabRowRuntime) mountClose(st *tabsState) {
	// Sibling close button inside shell so RoleTab never prunes RoleButton
	// from the accessibility tree, and toggling visibility never remounts tab.
	tabH := tabscore.RowHeight(st.stripOpts)
	ui.Show(func() bool { return row.layout.Get().ShowClose }, func() {
		mount.KeyedInt(func() int {
			return int(toButtonSize(row.layout.Get().CloseSize))
		}, func(rawSize int) {
			ctrlSize := button.Size(rawSize)
			closeLabelFn := func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsClose", map[string]any{"label": row.item.Get().Label})
			}
			closeDisFn := func() bool {
				return st.onClose == nil || row.disabled.Get()
			}
			closeBtn := button.IconButton(closeLabelFn, icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    ctrlSize,
			}).Disabled(closeDisFn).TabStop(false).KeepFocus()

			topOff := max(float32(0), (tabH-ctrlSize.Height())/2)
			closeBtn.Style(
				s.Position(s.Absolute),
				s.Top(topOff),
				s.Dynamic(func() s.Attr {
					tok := st.tokens.Get()
					return s.Of(
						s.InsetEnd(row.layout.Get().ClosePad),
						// Separate close hover from the hovered tab surface (Surface.Hover)
						// using semantic ghost-pressed fill and strong-border hover stroke.
						s.Hover(
							s.Background(tok.Action.GhostPressed),
							s.BorderColor(tok.Action.GhostBorderHover),
							s.TextColor(tok.Text.Primary),
						),
						s.Pressed(
							s.Background(tok.Action.GhostPressed),
							s.BorderColor(tok.Border.Control),
							s.TextColor(tok.Text.Primary),
						),
					)
				}),
			)
			st.bindButtonClick(closeBtn, func() bool {
				return ui.Untrack(closeDisFn)
			}, func() {
				st.closeByID(row.id)
			})
		})
	})
}

func tabFontSize(tok *theme.Tokens, compact bool) float32 {
	if compact {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

func tabSurfaceAttr(v Variant, tok *theme.Tokens, accent s.Color, on, hovered, pressed, disabled bool) s.Attr {
	var bg s.Color
	var ink s.Color
	weight := s.Medium
	// On dark surfaces, keep the selected underline stronger than hover.
	textOnly := v == Line && tok.Native != nil && tok.Native.Dark && !pressed

	if !on {
		ink = tok.Text.Muted
		if hovered || pressed {
			ink = tok.Text.Primary
		}
		if v == Plucked || textOnly {
			bg = s.Transparent
		} else {
			switch {
			case pressed:
				bg = tok.Surface.Pressed
			case hovered:
				bg = tok.Surface.Hover
			default:
				bg = s.Transparent
			}
		}
	} else {
		ink = tok.Selection.Text
		if accent.A != 0 {
			ink = accent
		}
		weight = s.Semibold
		bg = themerecipe.SelectedTabBackground(tok, v == Line, v == Plucked, textOnly, hovered, pressed)
	}
	if disabled {
		ink = tok.Disabled.Text
	}
	return s.Of(s.Background(bg), s.TextColor(ink), s.FontWeight(weight))
}

func tabVariantChromeAttr(v Variant, tok *theme.Tokens, accent s.Color, on, hovered, pressed, disabled bool) s.Attr {
	radius := tok.Radius.Control
	switch v {
	case Deck:
		edge := s.Transparent
		shadow := s.Shadow(s.BoxShadow{})
		if on {
			edge = selectedTabEdge(tok, accent)
			shadow = tok.Shadow.Subtle.Attr()
		} else {
			edge = themerecipe.DeckTabIdleBorder(tok, disabled, hovered, pressed)
		}
		return s.Of(
			s.Radius(radius),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(edge),
			shadow,
		)
	case Plucked:
		return s.Of(
			s.Radius(radius, radius, 0, 0),
			s.BorderWidth(0),
			s.Shadow(s.BoxShadow{}),
		)
	case Card:
		edge := tok.Border.Control
		if disabled {
			edge = tok.Disabled.Border
		} else if on {
			edge = selectedTabEdge(tok, accent)
		}
		return s.Of(
			s.Radius(radius, radius, 0, 0),
			s.BorderColor(edge),
			s.BorderWidth(1, 1, 0, 1),
			s.Shadow(s.BoxShadow{}),
		)
	default: // Line
		return s.Of(
			s.Radius(radius, radius, 0, 0),
			s.BorderWidth(0),
			s.Shadow(s.BoxShadow{}),
		)
	}
}

func tabMarkColor(tok *theme.Tokens, accent s.Color) s.Color {
	resolved := paintutil.Color(tok.Native, accent)
	if resolved.A != 0 {
		return resolved
	}
	return tok.Selection.Mark
}

func selectedTabEdge(tok *theme.Tokens, accent s.Color) s.Color {
	resolved := paintutil.Color(tok.Native, accent)
	if resolved.A != 0 {
		return tok.ToneFromSeed(resolved).Border
	}
	if edge := tok.Selection.Outline; edge.A != 0 {
		return edge
	}
	return tok.Border.Base
}
