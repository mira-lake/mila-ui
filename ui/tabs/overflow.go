package tabs

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// Measure against the whole rail, so the arrows cannot keep themselves visible
// by making an otherwise fitting list overflow.
type tabOverflow struct {
	list                                           *ui.Handle
	width, viewportWidth, listWidth, trailingWidth float32
}

func (s *tabOverflow) needsNavigation(hasAdd, compact bool) bool {
	width := s.width
	if hasAdd {
		if compact {
			width -= 36 // 24 DIP compact add target, 8 DIP margins and 4 DIP rail gap.
		} else {
			width -= 40 // 28 DIP add target, 8 DIP margins and 4 DIP rail gap.
		}
	}
	if s.trailingWidth > 0 {
		width -= s.trailingWidth + 4 // trailing container plus rail gap.
	}
	return width > 0 && s.listWidth > width+.5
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
	atEdge := local.strip.X <= .5
	if forward {
		atEdge = local.strip.X >= local.strip.MaxX-.5
	}
	size := button.Small
	if compact {
		size = button.Compact
	}
	c.Key(key)
	button.IconButton(c, i18n.Text(c, label, nil), icon, button.Style{
		Variant: button.Quiet, Size: size, Disabled: atEdge, ReduceMotion: true,
	}).TabStop(false).OnClick(func() {
		step := max(float32(40), local.strip.Bounds(c).W*.7)
		if !forward {
			step = -step
		}
		local.strip.X = max(float32(0), min(local.strip.MaxX, local.strip.X+step))
	})
}

func drawTabOverflow(viewport, list ui.Element, fill ui.Color, deck bool, leftRadius, rightRadius float32) {
	viewport.DrawOver(func(p *ui.Painter, r ui.Rect) {
		cap, tolerance, inset := float32(24), float32(.5), float32(0)
		if deck {
			if r.W <= 24 || r.H <= 4 {
				return
			}
			cap, tolerance, inset = 18, 1, 1
		}
		bounds := list.LayoutBounds()
		if r.W <= 0 || bounds.W <= r.W+tolerance {
			return
		}
		width := min(cap, r.W*.18)
		paint := func(x, angle, radius float32) {
			box := ui.Rect{X: x, Y: r.Y + inset, W: width, H: r.H - 2*inset}
			gradient := ui.LinearGradient{From: fill, To: paintutil.TransparentOf(fill), Angle: angle}
			if deck {
				p.Clip(box, radius, func() { p.FillGradient(box, gradient, 0) })
			} else {
				p.FillGradient(box, gradient, 0)
			}
		}
		if bounds.X < r.X-tolerance {
			paint(r.X, 90, leftRadius)
		}
		if bounds.X+bounds.W > r.X+r.W+tolerance {
			paint(r.X+r.W-width, 270, rightRadius)
		}
	})
}
