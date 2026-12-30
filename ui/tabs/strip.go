package tabs

import (
	"slices"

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
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (st *tabsState) mountStrip() {
	stripRow := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Gap(theme.SpaceMicro),
		st.stripStaticAttr(),
	)
	st.stripRow = stripRow
	st.stripInView = stripRow.InView(ui.InViewOptions{})
	ui.OnCleanup(func() {
		if st.stripRow == stripRow {
			st.stripRow = ui.Element{}
		}
	})

	if st.variant == Plucked {
		stripRow.OnPointerMove(func(x, y float32) {
			st.plucked.onStripPointerMove(st, x, y)
		})
		mount.ObserveInput(stripRow, func(ev ui.InputEvent) {
			st.plucked.onStripObserveInput(st, ev)
		})
		stripRow.OnHover(func(h bool) {
			st.plucked.onStripHover(st, h)
		})
	}

	slotHeight := s.Attr{}
	if st.variant == Plucked {
		slotHeight = s.Height(tabscore.RowHeight(st.stripOpts))
	}
	wrapPluckedSlot := func(fn func()) {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			slotHeight,
		).Children(fn)
	}

	stripRow.Children(func() {
		// Leading tab search trigger.
		if st.searchOpts != nil {
			wrapPluckedSlot(func() {
				renderTabSearchTrigger(st)
			})
		}

		// Backward scroll arrow (non-deck scroll overflow).
		ui.Show(st.showNavMemo, func() {
			wrapPluckedSlot(func() {
				renderTabScrollButton(st, false)
			})
		})

		if st.overflow == TabOverflowCompress {
			ui.Show(func() bool {
				return len(st.snapMemo.Get().list) > 0
			}, func() {
				st.mountViewport()
			})
		} else {
			st.mountViewport()
		}

		// Forward scroll arrow (non-deck scroll overflow).
		ui.Show(st.showNavMemo, func() {
			wrapPluckedSlot(func() {
				renderTabScrollButton(st, true)
			})
		})

		if st.hasAdd {
			wrapPluckedSlot(func() { renderTabAddButton(st) })
		}

		// Flexible spacer in compress mode so trailing slot docks at far end.
		if st.overflow == TabOverflowCompress {
			ui.Box().Style(s.Grow(1), s.MinWidth(0))
		}

		st.mountTrailing(slotHeight)
	})

	stripRow.Draw(func(p *ui.Painter, r ui.Rect) {
		st.drawStrip(p, r)
	})
}

func (st *tabsState) stripStaticAttr() s.Attr {
	minH := tabscore.StripMinHeight(st.stripOpts)
	align := s.Center
	if st.variant == Plucked {
		align = s.Start
	}
	base := s.Of(s.MinHeight(minH), s.Align(align))
	if st.variant == Plucked {
		if st.compact {
			return s.Of(base, s.Height(minH), s.Padding(0, theme.SpaceTight), s.BorderWidth(0), s.Background(s.Transparent), s.Radius(0))
		}
		pad := s.Padding(0)
		if st.stripInset > 0 {
			pad = s.Padding(0, st.stripInset)
		}
		return s.Of(base, pad, s.BorderWidth(0), s.Background(s.Transparent), s.Radius(0))
	}
	if st.compact {
		bg := s.Background(s.Transparent)
		if st.variant == Deck {
			bg = paintutil.SurfaceInset(st.tokens)
		}
		return s.Of(
			base,
			s.Height(36),
			s.BorderColor(func() s.Color {
				return themerecipe.SeamInk(st.tokens.Get())
			}),
			s.BorderWidth(0, 0, 1, 0),
			bg,
			s.Padding(0, theme.SpaceTight),
			s.Radius(0),
		)
	}
	if st.variant == Deck {
		return s.Of(
			base,
			paintutil.Inset(st.tokens),
			s.Radius(func() float32 { return theme.OuterRadius(st.tokens.Get().Radius.Control, 3) }),
			s.Padding(0),
		)
	}
	pad := s.Padding(0)
	if st.stripInset > 0 {
		pad = s.Padding(0, st.stripInset)
	}
	return s.Of(
		base,
		paintutil.BorderSubtle(st.tokens),
		s.BorderWidth(0, 0, 1, 0),
		s.Background(s.Transparent),
		s.Radius(0),
		pad,
	)
}

func (st *tabsState) mountViewport() {
	var vpSizeAttr s.Attr
	if st.overflow == TabOverflowCompress {
		vpSizeAttr = s.Dynamic(func() s.Attr {
			cg := st.compressMemo.Get()
			if cg.measured {
				return s.Of(s.Grow(0), s.Shrink(1), s.MaxWidth(cg.availViewportW))
			}
			return s.Of(s.Grow(0), s.Shrink(1))
		})
	} else {
		vpSizeAttr = s.Of(s.Grow(1), s.Shrink(1))
	}
	scrollView := ui.Box().Style(
		s.Overflow(s.ScrollX),
		s.MinWidth(0),
		vpSizeAttr,
	).Role(ui.RoleScroll).TrackScroll(st.scrollState)

	scrollView.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DX != 0 || ev.DY == 0 || ev.Mods != 0 || ev.Precise || ev.Momentum || ev.Phase != ui.ScrollNoPhase {
			return false
		}
		// Consecutive wheel ticks can arrive before layout publishes X.
		limit := ui.Untrack(st.scrollState.MaxX)
		x, _, pending := st.scrollState.Target()
		if !pending {
			x = ui.Untrack(st.scrollState.X)
		}
		x = min(max(x, 0), limit)
		next := min(max(x+ev.DY, 0), limit)
		if next == x {
			return false
		}
		st.scrollState.ScrollTo(next, 0)
		return true
	})
	st.scrollEl = scrollView
	ui.OnCleanup(func() {
		if st.scrollEl == scrollView {
			st.scrollEl = ui.Element{}
		}
	})

	scrollView.Scrollbars(st.overflow != TabOverflowCompress && st.variant == Deck)

	mount.ObserveInput(scrollView, func(ev ui.InputEvent) {
		st.drag.observeViewportInput(st, ev)
	})

	scrollView.Children(func() {
		st.mountList()
	})

	// Label widths and paging controls can change the scroll range without
	// painting a clipped strip. Ordinary scrolling leaves the range alone.
	ui.Watch(st.scrollState.MaxX, func(next, prev float32) {
		if next != prev {
			st.measureStrip(st.stripRow.LayoutBounds().W)
			st.runRevealOnly()
		}
	})
	attachTabOverflowPaint(st, scrollView)
}

func (st *tabsState) mountList() {
	labelFn := func() string {
		if l := prop.ReadText(st.label); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(st.c), "tabsLabel", nil)
	}
	var listLayoutAttr s.Attr
	switch st.variant {
	case Deck:
		if st.compact {
			listLayoutAttr = s.Of(s.Align(s.Center), s.Padding(2, 0))
		} else {
			listLayoutAttr = s.Of(s.Align(s.Center), s.Padding(3))
		}
	case Plucked:
		listLayoutAttr = s.Of(s.Align(s.Start), s.Padding(0, 0, tabscore.PluckedSwingRoom(st.compact), 0))
	default:
		listLayoutAttr = s.Of(s.Align(s.Center), s.Padding(0))
	}
	list := ui.Row().Role(ui.RoleTabList).Label(labelFn).Style(
		s.NoShrink(true),
		s.Gap(theme.SpaceMicro),
		listLayoutAttr,
	)
	st.listEl = list
	ui.OnCleanup(func() {
		if st.listEl == list {
			st.listEl = ui.Element{}
		}
	})

	attachDragWellPaint(st, list)
	st.attachIndicator(list)

	list.OnKey(func(k ui.KeyEvent) bool {
		return st.onListKey(k)
	})
	list.OnPressOutside(func() {
		st.onCaptureStolen()
	})

	rowRefs := readers.MemoFunc(func() []string {
		return st.snapMemo.Get().rows
	}, slices.Equal)

	list.Children(func() {
		ui.For(rowRefs.Get, func(key string) string { return key }, func(key string) {
			renderTabRow(st, key)
		})
	})

	canvas := attachPluckedCanvas(st, list)
	st.pluckedCanvas = canvas
	ui.OnCleanup(func() {
		if st.pluckedCanvas == canvas {
			st.pluckedCanvas = ui.Element{}
		}
	})
}

func (st *tabsState) onListKey(k ui.KeyEvent) bool {
	if k.Key == ui.KeyEscape && k.Mods == 0 {
		return st.drag.onEscape(st)
	}
	if k.Mods == 0 {
		switch k.Key {
		case ui.KeyDelete, ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd:
		default:
			return false
		}
	} else if k.Mods != ui.Alt|ui.Shift || (k.Key != ui.KeyLeft && k.Key != ui.KeyRight) {
		return false
	}
	if st.drag.core.IsLifted() {
		return true
	}
	if st.dis.syncNow() || !st.alive {
		return false
	}
	// Choose among rendered IDs. Each action validates the target against live data.
	items := st.peekSnapshot().list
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
			if !k.Repeat {
				st.closeByID(focusedID)
			}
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
				st.selectTab(items[i].ID, true, true, true)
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

func (st *tabsState) mountTrailing(slotHeight s.Attr) {
	if st.trailing == nil {
		return
	}
	tr := ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(theme.SpaceMicro),
		slotHeight,
	)
	st.trailingEl = tr
	ui.OnCleanup(func() {
		if st.trailingEl == tr {
			st.trailingEl = ui.Element{}
		}
	})
	tr.Children(st.trailing)
}

func (st *tabsState) drawStrip(p *ui.Painter, r ui.Rect) {
	if !st.alive {
		return
	}
	if st.variant == Plucked {
		rowH := tabscore.RowHeight(st.stripOpts)
		if r.W > 0 && r.H > rowH {
			tok := paintutil.PaintTokens(st.tokens.Peek(), p.Theme())
			seamCol := paintutil.Color(p.Theme(), pluckedSeamColor(st.compact, tok))
			p.Fill(ui.Rect{X: r.X, Y: r.Y + rowH, W: r.W, H: theme.BorderWidthBase}, seamCol, 0)
		}
	}
	// Font registration can change glyph widths without invalidating
	// existing native text nodes. Refresh just the labels on the next frame.
	if !st.fontPostQueued && st.textGeneration() != st.seenTextGen {
		st.fontPostQueued = true
		st.c.Post(func() {
			st.fontPostQueued = false
			if !st.alive {
				return
			}
			if gen := st.textGeneration(); gen != st.seenTextGen {
				st.seenTextGen = gen
				st.fontGen.Set(gen)
			}
		})
	}
	st.measureStrip(r.W)
}

// Publish committed bounds after paint. A reveal waiting on layout can
// still need a pass when the measured widths didn't change.
func (st *tabsState) measureStrip(width float32) {
	m := tabscore.OverflowState{Width: width}
	if st.scrollEl.Valid() {
		m.ViewportWidth = st.scrollEl.LayoutBounds().W
	}
	if st.listEl.Valid() {
		m.ListWidth = st.listEl.LayoutBounds().W
	}
	if st.searchOpts != nil && st.searchTriggerEl.Valid() {
		if lw := st.searchTriggerEl.LayoutBounds().W; lw > 0 {
			m.LeadingWidth = lw + tabscore.LeadingMarginH(st.compact)
		}
	}
	if st.hasAdd && st.addEl.Valid() {
		if aw := st.addEl.LayoutBounds().W; aw > 0 {
			m.AddWidth = aw + tabscore.AddMarginH(st.stripOpts.Variant)
		}
	}
	if st.trailing != nil && st.trailingEl.Valid() {
		if tw := st.trailingEl.LayoutBounds().W; tw > 0 {
			m.TrailingWidth = tw
		}
	}
	changed, vpChanged := st.overflowState.UpdateMeasurements(m)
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
	if st.measurePostQueued || (!changed && !pending && !st.drag.needsLayout) {
		return
	}
	st.measurePostQueued = true
	ticket := st.drag.activeTick
	st.c.Post(func() {
		st.measurePostQueued = false
		if !st.alive {
			return
		}
		if ticket != 0 && ticket == st.drag.activeTick && st.drag.core.IsLifted() {
			st.drag.needsLayout = false
			st.drag.reprojectHeldDrag(st, true)
		}
		if st.overflowSig.Peek() != st.overflowState {
			st.overflowSig.Set(st.overflowState)
		}
		// An earlier measurement must not consume a newer selection.
		if !st.revealNeedsLayout {
			st.runRevealOnly()
		}
	})
}

func renderTabAddButton(st *tabsState) {
	labelFn := i18n.Live(st.c, "tabsAdd")
	addSize := button.Small
	divH := float32(16)
	if st.compact {
		addSize = button.Compact
		divH = 14
	}
	btn := button.IconButton(labelFn, icons.Plus(), button.Style{
		Variant: button.Quiet,
		Size:    addSize,
	})

	if st.variant == Deck {
		btn.Style(s.Dynamic(func() s.Attr {
			if st.dirReader.Get() == ui.RightToLeft {
				return s.Margin(0, 0, 0, 4)
			}
			return s.Margin(0, 4, 0, 0)
		}))
	} else {
		btn.Style(s.Margin(0, 4))
		btn.FocusRingOffset(-2)
	}

	if st.variant == Deck {
		btn.Draw(func(p *ui.Painter, r ui.Rect) {
			if !st.alive {
				return
			}
			if len(st.peekSnapshot().list) == 0 && st.searchOpts == nil {
				return
			}
			rtl := st.dirReader.Peek() == ui.RightToLeft
			if line, ok := tabscore.DeckAddDividerRect(toCoreRect(r), theme.SpaceMicro, divH, rtl); ok {
				tok := paintutil.PaintTokens(st.tokens.Peek(), p.Theme())
				divCol := paintutil.Color(p.Theme(), tok.Border.Subtle)
				p.Fill(fromCoreRect(line), divCol, .5)
			}
		})
	}

	st.bindButtonClick(btn, func() bool { return st.isDisabledPeek() }, func() {
		if st.addEl == btn && st.hasAdd {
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
