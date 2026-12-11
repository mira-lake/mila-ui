package tabs

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func toButtonSize(s tabscore.ControlSize) button.Size {
	switch s {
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

func tabScrollButton(c *ui.Context, local *tabsLocal, forward, rtl, compact bool) {
	key, label, icon := "scroll-back", "tabsScrollBack", icons.ChevronLeft()
	if forward {
		key, label, icon = "scroll-forward", "tabsScrollForward", icons.ChevronRight()
	}
	if rtl {
		if forward {
			icon = icons.ChevronLeft()
		} else {
			icon = icons.ChevronRight()
		}
	}
	atEdge := tabscore.ScrollButtonAtEdge(local.strip.X, local.strip.MaxX, forward)
	size := button.Small
	if compact {
		size = button.Compact
	}
	c.Key(key)
	button.IconButton(c, i18n.Text(c, label, nil), icon, button.Style{
		Variant: button.Quiet, Size: size, Disabled: atEdge, ReduceMotion: true,
	}).TabStop(false).OnClick(func() {
		local.strip.X = tabscore.StepScrollX(local.strip.X, local.strip.MaxX, local.strip.Bounds(c).W, forward)
	})
}

func drawTabOverflow(viewport, list ui.Element, fill ui.Color, deck bool, leftRadius, rightRadius float32) {
	viewport.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !list.Valid() {
			return
		}
		showLeft, showRight, width, inset := tabscore.OverflowFadeGeometry(toCoreRect(r), toCoreRect(list.LayoutBounds()), deck)
		if !showLeft && !showRight {
			return
		}
		paint := func(x, angle, radius float32) {
			box := ui.Rect{X: x, Y: r.Y + inset, W: width, H: r.H - 2*inset}
			gradient := ui.LinearGradient{From: fill, To: paintutil.TransparentOf(fill), Angle: angle}
			if deck {
				p.Clip(box, radius, func() { p.FillGradient(box, gradient, 0) })
			} else {
				p.FillGradient(box, gradient, 0)
			}
		}
		if showLeft {
			paint(r.X, 90, leftRadius)
		}
		if showRight {
			paint(r.X+r.W-width, 270, rightRadius)
		}
	})
}

// drawTabOverflowSeam paints crisp hairline edge cues on scrolled non-deck
// strips without stamping an opaque Canvas patch over host surfaces or card edges.
// When maxH > 0, the vertical seam stops within the visible tab band above any
// downward swing room (such as Plucked).
func drawTabOverflowSeam(viewport, list ui.Element, seam ui.Color, maxH float32) {
	viewport.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !list.Valid() {
			return
		}
		showLeft, showRight, y, h := tabscore.OverflowSeamGeometry(toCoreRect(r), toCoreRect(list.LayoutBounds()), maxH)
		if showLeft {
			p.Fill(ui.Rect{X: r.X, Y: y, W: 1, H: h}, seam, 0)
		}
		if showRight {
			p.Fill(ui.Rect{X: r.X + r.W - 1, Y: y, W: 1, H: h}, seam, 0)
		}
	})
}
