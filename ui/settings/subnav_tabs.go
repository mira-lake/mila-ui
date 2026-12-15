package settings

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func mountSubNavPillUnderlay(m *subNavMount) {
	// Pure-paint active pill underlay canvas (ZIndex -1).
	m.pill.canvas = ui.Box().PassThrough(true).IgnoreInput(true).AccessHidden(true).
		DimDisabled(false).Style(paintutil.UnderlayStyle)

	readers.WatchUint64(func() uint64 {
		return packFourFloat32(m.pill.x.Get(), m.pill.y.Get(), m.pill.w.Get(), m.pill.h.Get())
	}, func(_, _ uint64) {
		m.pill.repaint()
	})

	m.pill.canvas.Draw(func(p *ui.Painter, deckRect ui.Rect) {
		if deckRect.W <= 0 || deckRect.H <= 0 {
			return
		}
		id := m.resolvedIDMemo.Peek()
		if id == "" {
			return
		}
		tabEl, ok := m.tabEls[id]
		if !ok || !tabEl.Valid() || !m.deckEl.Valid() {
			return
		}
		curDeck := m.deckEl.LayoutBounds()
		curTarget := subNavRelativeBounds(tabEl.LayoutBounds(), curDeck)
		if curTarget.W <= 0 || curTarget.H <= 0 {
			return
		}

		resized := math.Abs(float64(curDeck.W-m.pill.deckSize[0])) > 0.5 ||
			math.Abs(float64(curDeck.H-m.pill.deckSize[1])) > 0.5
		moved := !rectNear(curTarget, m.pill.target)
		drawRel := curTarget
		switch {
		case !m.pill.hasRect:
			// Paint the first layout immediately, then seed the springs.
			m.postTarget(false)
		case m.pill.animating() && !resized:
			drawRel = m.pill.peek()
			if moved {
				m.postTarget(true)
			}
		case moved || resized:
			m.pill.target = curTarget
			m.pill.deckSize = [2]float32{curDeck.W, curDeck.H}
			if m.canAnimatePillNow() {
				m.postTarget(false)
			}
		default:
			drawRel = m.pill.peek()
		}
		if drawRel.W <= 0 || drawRel.H <= 0 {
			return
		}

		tok := paintutil.PainterTokens(p.Theme(), m.tokens.Peek())
		vert := m.peekVert()
		rtl := m.direction.Peek() == ui.RightToLeft
		dis := p.Disabled()

		pillRadius := tok.Radius.Card
		face, edge, mark := tok.Selection.Surface, tok.Selection.Border, tok.Selection.Mark
		if !vert {
			pillRadius = tok.Radius.Control
			if !tok.Traits.FlatRestingSurfaces {
				if tok.Mode == theme.AppearanceLight {
					face = tok.Surface.Raised
				} else {
					face = theme.Composite(tok.Selection.Surface, tok.Surface.Raised)
				}
			}
		}
		if dis {
			face, edge, mark = tok.Disabled.Surface, tok.Disabled.Border, tok.Disabled.Icon
		}

		r := ui.Rect{
			X: deckRect.X + drawRel.X,
			Y: deckRect.Y + drawRel.Y,
			W: drawRel.W,
			H: drawRel.H,
		}
		if (!vert && !tok.Traits.SuppressShadows) || (vert && tok.Mode == theme.AppearanceLight) {
			tok.Shadow.Subtle.Paint(p, r, pillRadius)
		}
		p.Fill(r, paintutil.Color(p.Theme(), face), pillRadius)
		if !tok.Traits.StrokeElevation || !vert {
			p.Border(r, paintutil.Color(p.Theme(), edge), theme.BorderWidthBase, pillRadius)
		}

		if vert {
			pillInset := float32(3)
			if tok.Traits.StrokeElevation {
				pillInset = 2
			}
			barH := min(float32(16), max(float32(10), r.H-16))
			y := r.Y + (r.H-barH)/2
			x := r.X + pillInset
			if rtl {
				x = r.X + r.W - pillInset - 2.5
			}
			p.Fill(ui.Rect{X: x, Y: y, W: 2.5, H: barH}, paintutil.Color(p.Theme(), mark), 1.25)
		} else {
			barW := min(float32(28), max(float32(14), r.W-20))
			if barW > 0 && r.H >= 10 {
				x := r.X + (r.W-barW)/2
				y := r.Y + r.H - 4.5
				p.Fill(ui.Rect{X: x, Y: y, W: barW, H: 2.5}, paintutil.Color(p.Theme(), mark), 1.25)
			}
		}
	})
}

func (m *subNavMount) markTabBlurred(itemID string) {
	if m.focusedTabID != itemID {
		return
	}
	m.focusedTabID = ""
	m.prevFocusedTabID = itemID
	m.justLostListFocus = true
	if c := m.cWeak.Value(); c != nil {
		c.Post(func() {
			if m.alive {
				m.justLostListFocus = false
				m.prevFocusedTabID = ""
			}
		})
	}
}

func bindSubNavWatchers(m *subNavMount, rootSize ui.Reader[ui.Size]) {
	// Selection changes: scroll active tab into view, preserve list focus on
	// disable/removal, reset unmanaged panel scroll, link ARIA Controls, animate pill.
	lastTabID := m.resolvedIDMemo.Peek()
	selInit := false
	ui.Watch(m.resolvedIDMemo.Get, func(nextID, _ string) {
		if !selInit {
			selInit = true
			if nextID != "" {
				if tab, ok := m.tabEls[nextID]; ok && tab.Valid() && m.panelEl.Valid() {
					tab.Controls(m.panelEl)
				}
			}
			return
		}
		hadFocus := m.listEl.Valid() && ui.Untrack(m.listEl.FocusWithin)
		if !hadFocus && m.justLostListFocus && m.prevFocusedTabID != "" {
			if prev, ok := m.snapMemo.Peek().byID[m.prevFocusedTabID]; !ok || prev.Disabled {
				hadFocus = true
			}
		}
		if nextID != "" && lastTabID != "" && lastTabID != nextID && m.o.Scroll == nil {
			m.panelScroll.ScrollTo(0, 0)
		}
		if nextID != "" {
			lastTabID = nextID
		}
		if nextID == "" {
			if hadFocus && m.listEl.Valid() {
				// Keep focus off disabled tabs and let Tab leave the empty group.
				m.listEl.TabStop(false).Focus()
			}
			m.pill.clear()
			return
		}
		if tab, ok := m.tabEls[nextID]; ok && tab.Valid() {
			if m.panelEl.Valid() {
				tab.Controls(m.panelEl)
			}
			if hadFocus && !ui.Untrack(tab.Focused) {
				tab.Focus()
			}
			if m.bounded {
				tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}
		m.retargetPill(true)
	})

	// Layout/order/resize changes (excluding pure selection changes): snap pill
	// and reveal active tab after the new layout settles.
	layoutInit := false
	readers.WatchUint64(func() uint64 {
		sz := rootSize.Get()
		return hashSubNavLayout(m.isVert(), m.direction.Get(), m.snapMemo.Get().keys, math.Round(float64(sz.Width)), math.Round(float64(sz.Height)))
	}, func(_, _ uint64) {
		if !layoutInit {
			layoutInit = true
			return
		}
		if m.bounded {
			if c := m.cWeak.Value(); c != nil {
				c.Post(func() {
					if !m.alive {
						return
					}
					if id := m.resolvedIDMemo.Peek(); id != "" {
						if tab, ok := m.tabEls[id]; ok && tab.Valid() {
							tab.ScrollIntoView(ui.ScrollIntoViewOptions{})
						}
					}
				})
			}
		}
		m.retargetPill(false)
	})

	// Stop in-flight pill spring immediately when any guard engages.
	canAnimate := func() bool {
		dis := m.hostDisabled.Get()
		red := m.reduced.Get()
		hid := m.winHidden.Get()
		act := m.winActive.Get()
		vis := m.rootInView.Get()
		dVis := true
		if m.deckInView != nil {
			dVis = m.deckInView.Get()
		}
		return !dis && !red && !hid && act && vis && dVis
	}
	ui.Watch(canAnimate, func(ok, _ bool) {
		if !ok && m.pill.animating() {
			if m.pill.hasRect {
				m.pill.move(m.pill.target, m.deckEl, false)
			} else {
				m.pill.clear()
			}
		}
	})
}

func hashSubNavLayout(vert bool, dir ui.Direction, keys []string, w, h float64) uint64 {
	var sum uint64 = 14695981039346656037
	mix := func(v uint64) {
		sum ^= v
		sum *= 1099511628211
	}
	if vert {
		mix(1)
	} else {
		mix(0)
	}
	mix(uint64(dir) + 2)
	mix(math.Float64bits(w))
	mix(math.Float64bits(h))
	mix(uint64(len(keys)))
	for _, k := range keys {
		for i := 0; i < len(k); i++ {
			mix(uint64(k[i]))
		}
		mix(0xff)
	}
	return sum
}

// The four springs repaint one passive canvas without invalidating layout.
type subNavPill struct {
	x, y, w, h *ui.Animated
	canvas     ui.Element
	target     ui.Rect
	deckSize   [2]float32
	hasRect    bool
}

func newSubNavPill() *subNavPill {
	return &subNavPill{
		x: ui.NewAnimated(0, subNavPillSpring), y: ui.NewAnimated(0, subNavPillSpring),
		w: ui.NewAnimated(0, subNavPillSpring), h: ui.NewAnimated(0, subNavPillSpring),
	}
}

func (p *subNavPill) peek() ui.Rect {
	return ui.Rect{X: p.x.Peek(), Y: p.y.Peek(), W: p.w.Peek(), H: p.h.Peek()}
}

func (p *subNavPill) animating() bool {
	return !ui.Untrack(p.x.Settled) || !ui.Untrack(p.y.Settled) || !ui.Untrack(p.w.Settled) || !ui.Untrack(p.h.Settled)
}

func (p *subNavPill) repaint() {
	if p.canvas.Valid() {
		p.canvas.Repaint()
	}
}

func (p *subNavPill) clear() {
	p.hasRect = false
	p.target = ui.Rect{}
	p.x.Stop()
	p.y.Stop()
	p.w.Stop()
	p.h.Stop()
	p.repaint()
}

func (p *subNavPill) move(r ui.Rect, deck ui.Element, animate bool) {
	p.hasRect = true
	p.target = r
	if deck.Valid() {
		db := deck.LayoutBounds()
		p.deckSize = [2]float32{db.W, db.H}
	}
	if animate {
		p.x.Animate(r.X, subNavPillSpring)
		p.y.Animate(r.Y, subNavPillSpring)
		p.w.Animate(r.W, subNavPillSpring)
		p.h.Animate(r.H, subNavPillSpring)
		return
	}
	paintutil.Snap(p.x, r.X)
	paintutil.Snap(p.y, r.Y)
	paintutil.Snap(p.w, r.W)
	paintutil.Snap(p.h, r.H)
	p.repaint()
}

func bindPanelFade(sc ui.Element, scroll *ui.ScrollState, observe func(ui.Element), background func(*ui.Painter) s.Color) {
	var visible bool
	ui.Watch(func() bool { return scroll.Y() > 2 }, func(on, _ bool) {
		visible = on
		if sc.Valid() {
			sc.Repaint()
		}
	})
	ui.OnCleanup(func() {
		sc = ui.Element{}
	})
	sc.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if observe != nil {
			observe(sc)
		}
		h := min(float32(18), r.H*0.24)
		if !visible || h <= 0 || r.W <= 0 {
			return
		}
		bg := paintutil.Color(p.Theme(), background(p))
		p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: h}, ui.LinearGradient{
			From: bg, To: paintutil.TransparentOf(bg), Angle: 180, Start: 0.18,
		}, 0)
	})
}

func renderSubNavTab(m *subNavMount, itemID string) {
	itemMemo := ui.NewMemoFunc(func() *SubNavItem {
		item := m.snapMemo.Get().byID[itemID]
		return &item
	}, func(a, b *SubNavItem) bool { return *a == *b })
	itemDisabled := func() bool { return itemMemo.Get().Disabled }
	disabled := func() bool { return m.hostDisabled.Get() || itemDisabled() }
	activeMemo := ui.NewMemo(func() bool {
		return !itemDisabled() && m.resolvedIDMemo.Get() == itemID
	})
	label := func() string { return itemMemo.Get().Label }

	renderContent := func() {
		renderSubNavTabContent(m, itemMemo, activeMemo, disabled, label)
	}

	tab := settingsAction(label, itemDisabled, renderContent).
		Role(ui.RoleTab).
		Checked(activeMemo).
		TabStop(activeMemo.Peek()).
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.MinWidth(0),
			s.MinHeight(34),
			s.Cursor(s.CursorPointer),
			s.Disabled(s.Cursor(s.CursorDefault)),
			s.Dynamic(func() s.Attr {
				tok := m.tokens.Get()
				vert := m.isVert()
				active := activeMemo.Get()
				rad := tok.Radius.Control
				if vert {
					rad = tok.Radius.Card
				}
				attrs := []s.Attr{s.Radius(rad)}
				if vert {
					attrs = append(attrs,
						s.Width(s.Fill),
						s.MaxWidth(s.Auto),
						s.Shrink(0),
						s.Padding(7, 10),
						s.PaddingStart(12),
						s.Gap(8),
						s.Justify(s.Start),
					)
				} else {
					attrs = append(attrs,
						s.Width(s.Auto),
						s.Shrink(1),
						s.MaxWidth(s.Percent(100)),
						s.Padding(6, 13),
						s.Gap(7),
						s.Justify(s.Center),
					)
				}
				if !tok.Traits.StrokeElevation && !active {
					if vert {
						attrs = append(attrs,
							s.Hover(s.Background(tok.Action.GhostHover)),
							s.Pressed(s.Background(tok.Action.GhostPressed)),
						)
					} else {
						attrs = append(attrs,
							s.Hover(s.Background(tok.Surface.Hover)),
							s.Pressed(s.Background(tok.Surface.Pressed)),
						)
					}
				}
				attrs = append(attrs, s.Disabled(s.Background(s.Transparent), s.Cursor(s.CursorDefault)))
				return s.Of(attrs...)
			}),
		)

	tab.OnFocus(func(focused bool) {
		if focused {
			m.focusedTabID = itemID
			m.prevFocusedTabID = ""
			m.justLostListFocus = false
		} else {
			m.markTabBlurred(itemID)
		}
	})

	m.tabEls[itemID] = tab
	ui.OnCleanup(func() {
		m.markTabBlurred(itemID)
		if cur, ok := m.tabEls[itemID]; ok && cur == tab {
			delete(m.tabEls, itemID)
		}
		tab = ui.Element{}
	})

	ui.Watch(activeMemo.Get, func(on, _ bool) {
		if tab.Valid() {
			tab.TabStop(on)
		}
	})

	bindActionRing(tab, m.tokens, func(*theme.Tokens) float32 { return -2 })
	bindSubNavTabOverlay(m, tab, itemMemo, activeMemo, itemID)
}

func renderSubNavTabContent(
	m *subNavMount,
	itemMemo *ui.Memo[*SubNavItem],
	activeMemo *ui.Memo[bool],
	disabled func() bool,
	label prop.Text,
) {
	icon := func() *ui.SVG { return itemMemo.Get().Icon }
	badgeText := func() string { return itemMemo.Get().Badge }

	ui.Show(func() bool { return icon() != nil }, func() {
		ui.Icon(icon).AccessHidden(true).Style(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			s.TextColor(func() s.Color {
				tok := m.tokens.Get()
				if disabled() {
					return tok.Disabled.Icon
				}
				vert := m.isVert()
				if activeMemo.Get() {
					if vert || tok.Traits.FlatRestingSurfaces {
						return tok.Selection.Text
					}
					return tok.Selection.Mark
				}
				if vert {
					return tok.Text.Muted
				}
				return tok.Text.Tertiary
			}),
		)
	})

	ui.Text(label).Style(
		s.MinWidth(0),
		s.SingleLine(true),
		s.Ellipsis("…"),
		paintutil.LabelSize(m.tokens),
		s.Dynamic(func() s.Attr {
			tok := m.tokens.Get()
			vert := m.isVert()
			active := activeMemo.Get()
			dis := disabled()
			ink := tok.Text.Secondary
			if vert {
				ink = tok.Text.Tertiary
			}
			weight := 500
			if active {
				weight = 600
				if vert {
					ink = tok.Selection.Text
				} else {
					ink = tok.Text.Primary
				}
			}
			if dis {
				ink = tok.Disabled.Text
			}
			grow := float32(0)
			if vert {
				grow = 1
			}
			return s.Of(s.FontWeight(weight), s.TextColor(ink), s.Grow(grow))
		}),
	)

	ui.Show(func() bool { return itemMemo.Get().Modified && m.isVert() }, func() {
		ui.Box().AccessHidden(true).Style(
			s.Width(5),
			s.Height(5),
			s.Radius(theme.RadiusPill),
			s.NoShrink(true),
			s.Background(func() s.Color {
				tok := m.tokens.Get()
				if disabled() {
					return tok.Disabled.Icon
				}
				return tok.Selection.Mark
			}),
		)
	})

	ui.Show(func() bool { return badgeText() != "" }, func() {
		ui.Show(func() bool { return m.tokens.Get().Traits.FlatRestingSurfaces }, func() {
			// Keep stroke-elevation tab counts as unboxed tabular numerals.
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Padding(0, 2)).Children(func() {
				ui.Text(badgeText).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.FontFeatures("tnum"),
					s.FontSize(func() float32 { return max(float32(10), m.tokens.Get().Typography.Micro-0.5) }),
					s.TextColor(func() s.Color {
						tok := m.tokens.Get()
						if disabled() {
							return tok.Disabled.Text
						}
						if activeMemo.Get() {
							return tok.Text.Secondary
						}
						return tok.Text.Tertiary
					}),
				)
			})
		}, func() {
			badge.Text(badgeText, badge.Options{
				Subtle: true,
				Tone:   func() badge.Tone { return badge.Neutral },
				Size:   badge.Small,
			})
		})
	})
}

func bindSubNavTabOverlay(
	m *subNavMount,
	tab ui.Element,
	itemMemo *ui.Memo[*SubNavItem],
	activeMemo *ui.Memo[bool],
	itemID string,
) {
	pressed := ui.NewSignal(false).OwnedWrite()
	mount.ObservePress(tab, pressed.Set)
	tabHovered := ui.NewSignal(false).OwnedWrite()
	tab.OnHover(tabHovered.Set)

	// Repaint DrawOver when hover, press, modified, active, or direction changes.
	readers.WatchInt(func() int {
		it := itemMemo.Get()
		v := 0
		if tabHovered.Get() {
			v |= 1 << 0
		}
		if pressed.Get() {
			v |= 1 << 1
		}
		if activeMemo.Get() {
			v |= 1 << 2
		}
		if it.Modified {
			v |= 1 << 3
		}
		if it.Disabled {
			v |= 1 << 4
		}
		if m.isVert() {
			v |= 1 << 5
		}
		if m.direction.Get() == ui.RightToLeft {
			v |= 1 << 6
		}
		return v
	}, func(_, _ int) {
		if tab.Valid() {
			tab.Repaint()
		}
	})

	tab.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), m.tokens.Peek())
		it := itemMemo.Peek()
		vert := m.peekVert()
		rtl := m.direction.Peek() == ui.RightToLeft
		active := activeMemo.Peek()
		dis := p.Disabled() || it.Disabled

		tabRadius := tok.Radius.Control
		if vert {
			tabRadius = tok.Radius.Card
		}

		var perimeter s.Color
		if !dis && tok.Traits.StrokeElevation && (vert || !active) {
			if pressed.Peek() {
				perimeter = tok.Action.GhostBorderPressed
			} else if tabHovered.Peek() {
				perimeter = tok.Action.GhostBorderHover
			}
		}
		if perimeter.A != 0 {
			p.Border(r, paintutil.Color(p.Theme(), perimeter), theme.BorderWidthBase, tabRadius)
		}

		if it.Modified && !vert {
			dotInk := tok.Selection.Mark
			if dis {
				dotInk = tok.Disabled.Icon
			}
			x := r.X + r.W - 8
			if rtl {
				x = r.X + 3
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + 5, W: 5, H: 5}, paintutil.Color(p.Theme(), dotInk), 2.5)
		}
	})

	blocked := mount.GuardSelfRelease(tab)
	tab.OnClick(func() {
		if blocked() {
			return
		}
		m.selectByID(itemID, true)
	})
}

func subNavRelativeBounds(tab, deck ui.Rect) ui.Rect {
	return ui.Rect{X: tab.X - deck.X, Y: tab.Y - deck.Y, W: tab.W, H: tab.H}
}

func rectNear(a, b ui.Rect) bool {
	return math.Abs(float64(a.X-b.X)) <= 0.5 &&
		math.Abs(float64(a.Y-b.Y)) <= 0.5 &&
		math.Abs(float64(a.W-b.W)) <= 0.5 &&
		math.Abs(float64(a.H-b.H)) <= 0.5
}

func resolveSubNavIndex(activeID string, items []SubNavItem) int {
	for i, item := range items {
		if item.ID == activeID && !item.Disabled {
			return i
		}
	}
	for i, item := range items {
		if !item.Disabled {
			return i
		}
	}
	return -1
}

func firstEnabledSubNav(items []SubNavItem) int {
	for i, item := range items {
		if !item.Disabled {
			return i
		}
	}
	return -1
}

func lastEnabledSubNav(items []SubNavItem) int {
	for i := len(items) - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return i
		}
	}
	return -1
}

func stepEnabledSubNav(items []SubNavItem, cur, delta int) int {
	n := len(items)
	if n == 0 {
		return -1
	}
	for step := 1; step <= n; step++ {
		idx := (cur + delta*step + n*step) % n
		if !items[idx].Disabled {
			return idx
		}
	}
	return -1
}

func subNavRailSize(configured, width float32, vertical bool) (float32, float32) {
	railWidth := configured
	if railWidth <= 0 {
		railWidth = 176
	}
	railGap := float32(24)
	if vertical && width > 0 {
		if width < railWidth+220 {
			railWidth = min(railWidth, max(float32(108), width*0.38), width/2)
		}
		railGap = min(railGap, width*0.15)
	}
	return railWidth, railGap
}
