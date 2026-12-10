package tabs

import (
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	compressMinTabWidth       float32 = 32
	compressDefaultMaxWidth   float32 = 220
	compressCompactMaxWidth   float32 = 200
	compressCloseAllWidth     float32 = 110
	compressLabelMinWidth     float32 = 56
	compressActiveCloseMinW   float32 = 48
	compressMiniCloseMaxWidth float32 = 72
)

// Measure against the whole rail, so the arrows cannot keep themselves visible
// by making an otherwise fitting list overflow. In compression mode, budget
// derives solely from stripRow and fixed accessory bounds (never listWidth).
type tabOverflow struct {
	list                                                                   *ui.Handle
	width, viewportWidth, listWidth, leadingWidth, addWidth, trailingWidth float32
}

func reserveWithGap(w float32) float32 {
	if w > 0 {
		return w + theme.SpaceMicro
	}
	return 0
}

func tabAddReserve(compact bool) float32 {
	if compact {
		return 36 // 24 DIP add target, 8 DIP margins and 4 DIP rail gap.
	}
	return 40 // 28 DIP add target, 8 DIP margins and 4 DIP rail gap.
}

func tabStripInsetH(o Options) float32 {
	if o.Compact {
		return 2 * theme.SpaceTight
	}
	if o.Variant == Deck {
		return 2 * theme.BorderWidthBase
	}
	if o.StripInset > 0 {
		return 2 * o.StripInset
	}
	return 0
}

func tabListInsetH(o Options) float32 {
	if o.Variant == Deck && !o.Compact {
		return 6
	}
	return 0
}

func tabLeadingMarginH(o Options) float32 {
	if o.Compact {
		return 0
	}
	return 4
}

func tabAddMarginH(o Options) float32 {
	if o.Variant == Deck {
		return 4
	}
	return 8
}

func compressMaxTabWidth(o Options) float32 {
	if o.MaxTabWidth > 0 {
		return o.MaxTabWidth
	}
	if o.Compact {
		return compressCompactMaxWidth
	}
	return compressDefaultMaxWidth
}

func (s *tabOverflow) compressBudget(o Options, hasLeading, hasAdd, hasTrailing bool) (availViewportW, availTabW float32, measured bool) {
	if s.width <= 0 {
		return 0, 0, false
	}
	childCount := 2 // scroll viewport and trailing flexible spacer
	used := tabStripInsetH(o)
	if hasLeading {
		childCount++
		used += s.leadingWidth
	}
	if hasAdd {
		childCount++
		used += s.addWidth
	}
	if hasTrailing {
		childCount++
		used += s.trailingWidth
	}
	used += float32(childCount-1) * theme.SpaceMicro
	availViewportW = max(float32(0), s.width-used)
	availTabW = max(float32(0), availViewportW-tabListInsetH(o))
	return availViewportW, availTabW, true
}

func compressTabWidth(availTabW float32, count int, o Options, measured bool) float32 {
	maxW := compressMaxTabWidth(o)
	if !measured || count <= 0 {
		return maxW
	}
	slotW := min(maxW, (availTabW-float32(count-1)*theme.SpaceMicro)/float32(count))
	return max(compressMinTabWidth, slotW)
}

func tabCloseButtonSize(o Options, compress bool, tabW float32) button.Size {
	if compress {
		if tabW < compressMiniCloseMaxWidth {
			return button.Mini
		}
		if tabW < compressCloseAllWidth {
			return button.Compact
		}
	}
	if o.Compact {
		return button.Compact
	}
	return button.Small
}

func firstVisibleRune(s string) string {
	for _, r := range []rune(s) {
		if !unicode.IsSpace(r) {
			return string(r)
		}
	}
	return "\u2022"
}

func (s *tabOverflow) needsNavigation(o Options, hasAdd bool) bool {
	width := s.width - tabStripInsetH(o) - reserveWithGap(s.leadingWidth) - reserveWithGap(s.trailingWidth)
	if hasAdd {
		width -= tabAddReserve(o.Compact)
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
		if !list.Valid() {
			return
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

// drawTabOverflowSeam paints crisp hairline edge cues on scrolled non-deck
// strips without stamping an opaque Canvas patch over host surfaces or card edges.
// When maxH > 0, the vertical seam stops within the visible tab band above any
// downward swing room (such as Plucked).
func drawTabOverflowSeam(viewport, list ui.Element, seam ui.Color, maxH float32) {
	viewport.DrawOver(func(p *ui.Painter, r ui.Rect) {
		const tolerance = float32(0.5)
		if !list.Valid() {
			return
		}
		bounds := list.LayoutBounds()
		effH := r.H
		if maxH > 0 && maxH < effH {
			effH = maxH
		}
		if r.W <= 0 || effH <= 8 || bounds.W <= r.W+tolerance {
			return
		}
		y := r.Y + 4
		h := effH - 8
		if bounds.X < r.X-tolerance {
			p.Fill(ui.Rect{X: r.X, Y: y, W: 1, H: h}, seam, 0)
		}
		if bounds.X+bounds.W > r.X+r.W+tolerance {
			p.Fill(ui.Rect{X: r.X + r.W - 1, Y: y, W: 1, H: h}, seam, 0)
		}
	})
}
