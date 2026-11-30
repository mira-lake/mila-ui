package scrollprogress

import "github.com/egoist/mygo/ui"

// Scroll renders a clipped scrollable container bound to scroll with an
// optional edge-attached Bar and optional corner Ring. Key it with c.Key(...)
// when sibling order can change.
//
// Callers size and style the returned outer container (for example .Height(340),
// .Fill(), .Border(...), or .Radius(...)). Passing a nil scroll renders the
// clipped scrollable container without calling TrackScroll (child indicators
// then read their own Scroll or explicit Progress/HasProgress, defaulting to
// 0), and a nil content callback is safe. By default MyGo's native vertical
// scrollbar remains enabled and a Top Bar tracks scroll. Set
// ScrollOptions.HideScrollbar to hide MyGo's native vertical scrollbar while
// keeping wheel, trackpad, keyboard, and programmatic scrolling intact.
func Scroll(c *ui.Context, scroll *ui.ScrollState, o ScrollOptions, content func()) ui.Element {
	rtl := c.Direction() == ui.RightToLeft
	inset := finiteClamped(o.RingInset, defaultRingInset, minRingInset, maxRingInset)

	outer := ui.Box(c).Clip()
	outer.Children(func() {
		scroller := ui.Scroll(c.Key("scrollprogress-viewport")).Fill().
			ScrollbarAxes(true, !o.HideScrollbar)
		if scroll != nil {
			scroller.TrackScroll(scroll)
		}
		if content != nil {
			scroller.Children(content)
		}

		if !o.NoBar {
			barOpts := o.Bar
			if !barOpts.HasProgress && barOpts.Scroll == nil {
				barOpts.Scroll = scroll
			}
			if o.NoSpring {
				barOpts.NoSpring = true
			}
			if o.ReduceMotion {
				barOpts.ReduceMotion = true
			}
			Bar(c.Key("scrollprogress-bar"), barOpts)
		}

		if o.ShowRing {
			ringOpts := o.Ring
			if !ringOpts.HasProgress && ringOpts.Scroll == nil {
				ringOpts.Scroll = scroll
			}
			if o.NoSpring {
				ringOpts.NoSpring = true
			}
			if o.ReduceMotion {
				ringOpts.ReduceMotion = true
			}
			ring := Ring(c.Key("scrollprogress-ring"), ringOpts).Absolute().Top(inset).ZIndex(2)
			if rtl {
				ring.Left(inset)
			} else {
				ring.Right(inset)
			}
		}
	})
	return outer
}
