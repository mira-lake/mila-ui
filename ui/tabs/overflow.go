package tabs

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toButtonSize(sz tabscore.ControlSize) button.Size {
	switch sz {
	case tabscore.ControlMini:
		return button.Mini
	case tabscore.ControlCompact:
		return button.Compact
	default:
		return button.Small
	}
}

func toCoreRect(r ui.Rect) tabscore.Rect {
	return tabscore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r tabscore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func renderTabScrollButton(st *tabsState, forward bool) {
	labelKey := "tabsScrollBack"
	if forward {
		labelKey = "tabsScrollForward"
	}
	labelFn := i18n.Live(st.c, labelKey)
	iconFn := func() *ui.SVG {
		rtl := st.dirReader.Get() == ui.RightToLeft
		if forward != rtl {
			return icons.ChevronRight()
		}
		return icons.ChevronLeft()
	}
	disFn := func() bool {
		return tabscore.ScrollButtonAtEdge(st.scrollState.X(), st.scrollState.MaxX(), forward)
	}

	size := button.Small
	if st.compact {
		size = button.Compact
	}
	btn := button.Button(labelFn, button.Options{
		Icon: iconFn,
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     size,
			IconOnly: true,
		},
	}).Disabled(disFn).TabStop(false)
	st.bindButtonClick(btn, func() bool {
		return ui.Untrack(disFn)
	}, func() {
		sx := ui.Untrack(st.scrollState.X)
		mx := ui.Untrack(st.scrollState.MaxX)
		vpW := st.scrollEl.LayoutBounds().W
		next := tabscore.StepScrollX(sx, mx, vpW, forward)
		st.scrollState.ScrollTo(next, 0)
	})
}

func attachTabOverflowPaint(st *tabsState, viewport ui.Element) {
	viewport.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !st.alive || !st.listEl.Valid() {
			return
		}
		tok := paintutil.PaintTokens(st.tokens.Peek(), p.Theme())
		listBounds := st.listEl.LayoutBounds()

		if st.variant == Deck {
			hasLeading := st.searchOpts != nil
			hasTrailing := st.trailing != nil
			rtl := st.dirReader.Peek() == ui.RightToLeft
			baseRadius := theme.OuterRadius(tok.Radius.Control, 2)
			leftRadius, rightRadius := tabscore.DeckOverflowRadii(baseRadius, st.compact, hasLeading, st.hasAdd, hasTrailing, rtl)
			showLeft, showRight, width, inset := tabscore.OverflowFadeGeometry(toCoreRect(r), toCoreRect(listBounds), true)
			if !showLeft && !showRight {
				return
			}
			fill := paintutil.Color(p.Theme(), tok.Surface.Inset)
			paint := func(x, angle, radius float32) {
				box := ui.Rect{X: x, Y: r.Y + inset, W: width, H: r.H - 2*inset}
				gradient := ui.LinearGradient{From: fill, To: paintutil.TransparentOf(fill), Angle: angle}
				p.Clip(box, radius, func() { p.FillGradient(box, gradient, 0) })
			}
			if showLeft {
				paint(r.X, 90, leftRadius)
			}
			if showRight {
				paint(r.X+r.W-width, 270, rightRadius)
			}
			return
		}

		seamH := float32(0)
		if st.variant == Plucked {
			seamH = tabscore.RowHeight(st.stripOpts)
		}
		showLeft, showRight, y, h := tabscore.OverflowSeamGeometry(toCoreRect(r), toCoreRect(listBounds), seamH)
		if !showLeft && !showRight {
			return
		}
		seam := paintutil.Color(p.Theme(), pluckedOverflowSeamColor(st.variant, st.compact, tok))
		if showLeft {
			p.Fill(ui.Rect{X: r.X, Y: y, W: 1, H: h}, seam, 0)
		}
		if showRight {
			p.Fill(ui.Rect{X: r.X + r.W - 1, Y: y, W: 1, H: h}, seam, 0)
		}
	})
}

func pluckedOverflowSeamColor(v Variant, compact bool, tok *theme.Tokens) s.Color {
	if v == Plucked {
		return pluckedSeamColor(compact, tok)
	}
	return tok.Border.Subtle
}
