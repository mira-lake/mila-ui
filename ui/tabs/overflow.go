package tabs

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// Measure against the whole rail, so the arrows cannot keep themselves visible
// by making an otherwise fitting list overflow. Handles survive build passes.
type tabOverflow struct {
	rail, list           *ui.Handle
	width, viewportWidth float32
	probePending         bool
}

func (s *tabOverflow) viewportResized(c *ui.Context, width float32) bool {
	resized := s.viewportWidth > 0 && s.viewportWidth != width
	s.viewportWidth = width
	// Layout is committed after the build. Pair each build burst with one
	// trailing measurement pass, including host-only resizes and label edits.
	// The trailing pass never schedules itself, so idle strips stop.
	s.probePending = !s.probePending
	if s.probePending {
		c.After(0)
	}
	return resized
}

func (s *tabOverflow) measure(c *ui.Context, hasAdd bool) bool {
	s.width = s.rail.Bounds(c).W
	width, content := s.width, s.list.Bounds(c).W
	if hasAdd {
		width -= 40 // 28 DIP add target, 8 DIP margins and 4 DIP rail gap.
	}
	return width > 0 && content > width+.5
}

func tabScrollButton(c *ui.Context, local *tabsLocal, forward, rtl bool) {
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
	c.Key(key)
	button.IconButton(c, i18n.Text(c, label, nil), icon, button.ButtonStyle{
		Variant: button.Quiet, Size: button.Small, Disabled: atEdge, ReduceMotion: true,
	}).TabStop(false).OnClick(func() {
		step := max(float32(40), local.strip.Bounds(c).W*.7)
		if !forward {
			step = -step
		}
		local.strip.X = max(float32(0), min(local.strip.MaxX, local.strip.X+step))
	})
}

func drawTabOverflow(c *ui.Context, viewport, list ui.Element) {
	fill := c.Theme().Background
	viewport.DrawOver(func(p *ui.Painter, r ui.Rect) {
		bounds := list.Bounds()
		if r.W <= 0 || bounds.W <= r.W+.5 {
			return
		}
		width := min(float32(24), r.W*.18)
		if bounds.X < r.X-.5 {
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: width, H: r.H}, ui.LinearGradient{
				From: fill, To: fill.Alpha(0), Angle: 90,
			}, 0)
		}
		if bounds.X+bounds.W > r.X+r.W+.5 {
			p.FillGradient(ui.Rect{X: r.X + r.W - width, Y: r.Y, W: width, H: r.H}, ui.LinearGradient{
				From: fill, To: fill.Alpha(0), Angle: 270,
			}, 0)
		}
	})
}
