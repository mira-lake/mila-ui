package tabs

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (st *tabsState) mountStrip() {
	stripRow := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Gap(theme.SpaceMicro),
		s.Dynamic(st.stripStyle),
	)
	st.stripRow = stripRow
	st.stripInView = stripRow.InView(ui.InViewOptions{})

	stripRow.OnPointerMove(func(x, y float32) {
		st.plucked.onStripPointerMove(st, x, y)
	})
	stripRow.ObserveInput(func(ev ui.InputEvent) {
		st.plucked.onStripObserveInput(st, ev)
	})
	stripRow.OnHover(func(h bool) {
		st.plucked.onStripHover(st, h)
	})

	wrapPluckedSlot := func(fn func()) {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Dynamic(st.stripSlotHeight),
		).Children(fn)
	}

	hasLeadingMemo := ui.NewMemo(func() bool { return st.readSearch() != nil })
	hasScrollMemo := ui.NewMemo(func() bool {
		if st.readOverflow() != TabOverflowCompress {
			return true
		}
		return len(st.snapMemo.Get().list) > 0
	})
	isCompressMemo := ui.NewMemo(func() bool { return st.readOverflow() == TabOverflowCompress })

	stripRow.Children(func() {
		// Leading tab search trigger.
		ui.Show(hasLeadingMemo, func() {
			wrapPluckedSlot(func() {
				renderTabSearchTrigger(st)
			})
		})

		// Backward scroll arrow (non-deck scroll overflow).
		ui.Show(st.showNavMemo, func() {
			wrapPluckedSlot(func() {
				renderTabScrollButton(st, false)
			})
		})

		ui.Show(hasScrollMemo, st.mountViewport)

		// Forward scroll arrow (non-deck scroll overflow).
		ui.Show(st.showNavMemo, func() {
			wrapPluckedSlot(func() {
				renderTabScrollButton(st, true)
			})
		})

		if st.onAdd != nil {
			ui.Show(st.hasAdd, func() {
				wrapPluckedSlot(func() { renderTabAddButton(st) })
			})
		}

		// Flexible spacer in compress mode so trailing slot docks at far end.
		ui.Show(isCompressMemo, func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0))
		})

		st.mountTrailing()
	})

	stripRow.Draw(st.drawStrip)
}

func (st *tabsState) stripStyle() s.Attr {
	tok := st.tokens.Get()
	v := st.readVariant()
	compact := st.readCompact()
	inset := st.readStripInset()
	so := st.stripOptions()
	minH := tabscore.StripMinHeight(so)
	align := s.Center
	if v == Plucked {
		align = s.Start
	}
	base := s.Of(s.MinHeight(minH), s.Align(align))
	if v == Plucked {
		if compact {
			return s.Of(base, s.Height(minH), s.Padding(0, theme.SpaceTight), s.BorderWidth(0), s.Background(s.Transparent), s.Radius(0))
		}
		pad := s.Padding(0)
		if inset > 0 {
			pad = s.Padding(0, inset)
		}
		return s.Of(base, pad, s.BorderWidth(0), s.Background(s.Transparent), s.Radius(0))
	}
	if compact {
		seam := tok.Border.Hairline
		if tok.Mode == theme.AppearanceLight {
			seam = tok.Border.Subtle
		}
		bg := s.Transparent
		if v == Deck {
			bg = tok.Surface.Inset
		}
		return s.Of(
			base,
			s.Height(36),
			s.BorderColor(seam),
			s.BorderWidth(0, 0, 1, 0),
			s.Background(bg),
			s.Padding(0, theme.SpaceTight),
			s.Radius(0),
		)
	}
	if v == Deck {
		return s.Of(
			base,
			tok.InsetStyle(),
			s.Radius(theme.OuterRadius(tok.Radius.Control, 3)),
			s.Padding(0),
		)
	}
	pad := s.Padding(0)
	if inset > 0 {
		pad = s.Padding(0, inset)
	}
	return s.Of(
		base,
		s.BorderColor(tok.Border.Subtle),
		s.BorderWidth(0, 0, 1, 0),
		s.Background(s.Transparent),
		s.Radius(0),
		pad,
	)
}

func (st *tabsState) stripSlotHeight() s.Attr {
	if st.readVariant() != Plucked {
		return s.Attr{}
	}
	return s.Height(tabscore.RowHeight(st.stripOptions()))
}

func (st *tabsState) mountViewport() {
	scrollView := ui.Box().Style(
		s.Overflow(s.ScrollX),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			if st.readOverflow() == TabOverflowCompress {
				cg := st.compressMemo.Get()
				if cg.measured {
					return s.Of(s.Grow(0), s.Shrink(1), s.MaxWidth(cg.availViewportW))
				}
				return s.Of(s.Grow(0), s.Shrink(1))
			}
			return s.Of(s.Grow(1), s.Shrink(1))
		}),
	).Role(ui.RoleScroll).TrackScroll(st.scrollState)

	st.scrollEl = scrollView
	ui.OnCleanup(func() {
		if st.scrollEl == scrollView {
			st.scrollEl = ui.Element{}
		}
	})

	applyScrollbars := func(ov TabOverflowMode, v Variant) {
		if !scrollView.Valid() {
			return
		}
		show := ov != TabOverflowCompress && v == Deck
		scrollView.Scrollbars(show)
	}
	applyScrollbars(ui.Untrack(st.readOverflow), ui.Untrack(st.readVariant))
	if st.overflowDyn || st.variantDyn {
		ui.Watch(func() [2]uint8 {
			return [2]uint8{uint8(st.readOverflow()), uint8(st.readVariant())}
		}, func(next, _ [2]uint8) {
			applyScrollbars(TabOverflowMode(next[0]), Variant(next[1]))
		})
	}

	scrollView.ObserveInput(func(ev ui.InputEvent) {
		st.drag.observeViewportInput(st, ev)
	})

	scrollView.Children(st.mountList)

	// Label widths and paging controls can change the scroll range without
	// painting a clipped strip. Ordinary scrolling leaves the range alone.
	ui.Watch(st.scrollState.MaxX, func(next, prev float32) {
		if next != prev {
			st.measureStrip(st.stripRow.LayoutBounds().W, st.peekStripOptions())
			st.runRevealOnly()
		}
	})
	attachTabOverflowPaint(st, scrollView)
}

func (st *tabsState) mountList() {
	labelFn := func() string {
		if l := st.readLabel(); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsLabel", nil)
	}
	list := ui.Row().Role(ui.RoleTabList).Label(labelFn).Style(
		s.NoShrink(true),
		s.Gap(theme.SpaceMicro),
		s.Dynamic(func() s.Attr {
			v := st.readVariant()
			compact := st.readCompact()
			switch v {
			case Deck:
				if compact {
					return s.Of(s.Align(s.Center), s.Padding(2, 0))
				}
				return s.Of(s.Align(s.Center), s.Padding(3))
			case Plucked:
				return s.Of(s.Align(s.Start), s.Padding(0, 0, tabscore.PluckedSwingRoom(compact), 0))
			default:
				return s.Of(s.Align(s.Center), s.Padding(0))
			}
		}),
	)
	st.listEl = list
	ui.OnCleanup(func() {
		if st.listEl == list {
			st.listEl = ui.Element{}
		}
	})

	attachDragWellPaint(st, list)
	st.attachIndicator(list)

	list.OnKey(st.onListKey)

	rowRefs := ui.NewMemoFunc(func() []tabRowRef {
		return st.snapMemo.Get().rows
	}, slices.Equal)

	list.Children(func() {
		ui.For(rowRefs, func(r tabRowRef) string { return r.key }, func(ref tabRowRef) {
			renderTabRow(st, ref)
		})
	})

	st.pluckedCanvas = attachPluckedCanvas(st, list)
	ui.OnCleanup(func() {
		st.pluckedCanvas = ui.Element{}
	})
}

func (st *tabsState) onListKey(k ui.KeyEvent) bool {
	if k.Key == ui.KeyEscape && k.Mods == 0 {
		return st.drag.onEscape(st)
	}
	if st.isDisabledPeek() {
		return false
	}
	ui.Flush()
	items := st.liveItemsPeek()
	focusedIdx := -1
	for i, it := range items {
		if st.tabFocused(it.ID) {
			focusedIdx = i
			break
		}
	}
	if focusedIdx < 0 {
		return false
	}
	focusedID := items[focusedIdx].ID

	if k.Mods == 0 && k.Key == ui.KeyDelete {
		if st.onClose != nil && !items[focusedIdx].Disabled && items[focusedIdx].Closable {
			st.closeByID(focusedID)
			return true
		}
		return false
	}
	if k.Mods == ui.Alt|ui.Shift && (k.Key == ui.KeyLeft || k.Key == ui.KeyRight) {
		if st.onReorder != nil && !items[focusedIdx].Disabled {
			rtl := st.dirReader.Peek() == ui.RightToLeft
			leftStep, rightStep := tabscore.KeyboardReorderSteps(rtl)
			delta := rightStep
			if k.Key == ui.KeyLeft {
				delta = leftStep
			}
			st.reorderByID(focusedID, delta)
			return true
		}
		return false
	}
	if k.Mods != 0 {
		return false
	}

	rtl := st.dirReader.Peek() == ui.RightToLeft
	choose := func(start, step int) bool {
		n := len(items)
		i := start
		for range n {
			i = (i%n + n) % n
			if !items[i].Disabled {
				st.selectTab(items[i].ID, true, true)
				return true
			}
			i += step
		}
		return false
	}
	switch k.Key {
	case ui.KeyRight:
		if rtl {
			return choose(focusedIdx-1, -1)
		}
		return choose(focusedIdx+1, 1)
	case ui.KeyLeft:
		if rtl {
			return choose(focusedIdx+1, 1)
		}
		return choose(focusedIdx-1, -1)
	case ui.KeyDown:
		return choose(focusedIdx+1, 1)
	case ui.KeyUp:
		return choose(focusedIdx-1, -1)
	case ui.KeyHome:
		return choose(0, 1)
	case ui.KeyEnd:
		return choose(len(items)-1, -1)
	default:
		return false
	}
}

func (st *tabsState) mountTrailing() {
	// Optional trailing host chrome slot.
	renderTrailing := func(slot funcSlot) {
		if slot.fn == nil {
			st.trailingEl = ui.Element{}
			return
		}
		tr := ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Gap(theme.SpaceMicro),
			s.Dynamic(st.stripSlotHeight),
		)
		st.trailingEl = tr
		ui.OnCleanup(func() {
			if st.trailingEl == tr {
				st.trailingEl = ui.Element{}
			}
		})
		tr.Children(slot.fn)
	}
	if st.trailingDyn {
		ui.DynamicOn(func() uint64 {
			return st.readTrailing().gen
		}, func(_ uint64) {
			renderTrailing(ui.Untrack(st.readTrailing))
		})
	} else {
		renderTrailing(ui.Untrack(st.readTrailing))
	}
}

func (st *tabsState) drawStrip(p *ui.Painter, r ui.Rect) {
	if !st.alive {
		return
	}
	so := st.peekStripOptions()
	if so.Variant == tabscore.VariantPlucked {
		rowH := tabscore.RowHeight(so)
		if r.W > 0 && r.H > rowH {
			tok := paintutil.PaintTokens(st.tokens.Peek(), p.Theme())
			seamCol := paintutil.Color(p.Theme(), pluckedSeamColor(so.Compact, *tok))
			p.Fill(ui.Rect{X: r.X, Y: r.Y + rowH, W: r.W, H: theme.BorderWidthBase}, seamCol, 0)
		}
	}
	st.measureStrip(r.W, so)
}

// Publish committed bounds after paint. A reveal waiting on layout can
// still need a pass when the measured widths didn't change.
func (st *tabsState) measureStrip(width float32, so tabscore.StripOptions) {
	m := tabscore.OverflowState{Width: width}
	if st.scrollEl.Valid() {
		m.ViewportWidth = st.scrollEl.LayoutBounds().W
	}
	if st.listEl.Valid() {
		m.ListWidth = st.listEl.LayoutBounds().W
	}
	if ui.Untrack(st.readSearch) != nil && st.searchTriggerEl.Valid() {
		if lw := st.searchTriggerEl.LayoutBounds().W; lw > 0 {
			m.LeadingWidth = lw + tabscore.LeadingMarginH(so.Compact)
		}
	}
	if st.addEl.Valid() && ui.Untrack(st.hasAdd) {
		if aw := st.addEl.LayoutBounds().W; aw > 0 {
			m.AddWidth = aw + tabscore.AddMarginH(so.Variant)
		}
	}
	if ui.Untrack(st.readTrailing).fn != nil && st.trailingEl.Valid() {
		if tw := st.trailingEl.LayoutBounds().W; tw > 0 {
			m.TrailingWidth = tw
		}
	}
	changed, vpChanged := st.overflow.UpdateMeasurements(m)
	if vpChanged || (changed && st.revealNeedsLayout) {
		st.stripState.Reveal = true
	}
	if st.stripState.Reveal && m.ViewportWidth > 0 && m.ListWidth <= m.ViewportWidth+0.5 {
		// Nothing overflows the horizontal viewport, so no scroll reveal is needed.
		st.stripState.Reveal = false
		st.stripState.RevealID = ""
	}
	pending := st.stripState.Reveal && st.revealNeedsLayout
	st.revealNeedsLayout = false
	if st.measurePostQueued || (!changed && !pending) {
		return
	}
	st.measurePostQueued = true
	st.c.Post(func() {
		st.measurePostQueued = false
		if !st.alive {
			return
		}
		if st.overflowSig.Peek() != st.overflow {
			st.overflowSig.Set(st.overflow)
		}
		// An earlier measurement must not consume a newer selection.
		if !st.revealNeedsLayout {
			st.runRevealOnly()
		}
	})
}

func renderTabAddButton(st *tabsState) {
	labelFn := func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsAdd", nil)
	}
	mountAdd := func(compact bool) {
		addSize := button.Small
		divH := float32(16)
		if compact {
			addSize = button.Compact
			divH = 14
		}
		btn := button.IconButton(labelFn, icons.Plus(), button.Style{
			Variant:      button.Quiet,
			Size:         addSize,
			DisabledFunc: st.isDisabled,
			ReduceMotion: true,
		})
		btn.Style(s.Dynamic(func() s.Attr {
			if st.readVariant() == Deck {
				if st.dirReader.Get() == ui.RightToLeft {
					return s.Margin(0, 0, 0, 4)
				}
				return s.Margin(0, 4, 0, 0)
			}
			return s.Margin(0, 4)
		}))
		applyFocusRing := func(v Variant) {
			if !btn.Valid() {
				return
			}
			if v != Deck {
				btn.FocusRingOffset(-2)
			} else {
				btn.FocusRingOffset(st.tokens.Peek().Focus.Offset)
			}
		}
		applyFocusRing(ui.Untrack(st.readVariant))
		if st.variantDyn {
			readers.WatchSnapshot(st.readVariant, func(next, _ Variant) {
				applyFocusRing(next)
			})
		}

		btn.Draw(func(p *ui.Painter, r ui.Rect) {
			if !st.alive || ui.Untrack(st.readVariant) != Deck {
				return
			}
			if len(st.snapMemo.Peek().list) == 0 && ui.Untrack(st.readSearch) == nil {
				return
			}
			rtl := st.dirReader.Peek() == ui.RightToLeft
			if line, ok := tabscore.DeckAddDividerRect(toCoreRect(r), theme.SpaceMicro, divH, rtl); ok {
				tok := paintutil.PaintTokens(st.tokens.Peek(), p.Theme())
				divCol := paintutil.Color(p.Theme(), tok.Border.Subtle)
				p.Fill(fromCoreRect(line), divCol, .5)
			}
		})

		guard := attachPressReleaseGuard(btn, st.probe, st.isDisabledPeek)
		btn.OnClick(func() {
			if !guard.AllowClick() {
				return
			}
			if st.addEl == btn && ui.Untrack(st.hasAdd) {
				st.onAdd()
			}
		})

		st.addEl = btn
		ui.OnCleanup(func() {
			if st.addEl == btn {
				st.addEl = ui.Element{}
			}
		})
	}

	if st.compactDyn {
		ui.DynamicOn(st.readCompact, mountAdd)
	} else {
		mountAdd(st.initCompact)
	}
}
