package scrollprogress

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Scroll renders a clipped scrollable container bound to scroll with an
// optional edge-attached Bar and optional corner Ring. Key it when sibling
// order can change.
//
// Callers size and style the returned outer container (for example
// .Style(s.Height(340), s.Width(s.Fill), ...)). Passing a nil scroll renders
// the clipped scrollable container without calling TrackScroll (child
// indicators then read their own Scroll or explicit Progress, defaulting to 0),
// and a nil content callback is safe. By default MyGo's native vertical
// scrollbar remains enabled and a Top Bar tracks scroll. Set
// ScrollOptions.HideScrollbar to hide MyGo's native vertical scrollbar while
// keeping wheel, trackpad, keyboard, and programmatic scrolling intact.
func Scroll(scroll *ui.ScrollState, o ScrollOptions, content func()) ui.Element {
	inset := finiteClamped(o.RingInset, defaultRingInset, minRingInset, maxRingInset)

	outer := ui.Box().Style(s.Overflow(s.Clip))
	outer.Children(func() {
		scroller := ui.ScrollView().Key("scrollprogress-viewport").Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
		).ScrollbarAxes(true, !o.HideScrollbar)
		if scroll != nil {
			scroller.TrackScroll(scroll)
		}
		if content != nil {
			scroller.Children(content)
		}

		if !o.NoBar {
			barOpts := o.Bar
			if barOpts.Progress == nil && barOpts.Scroll == nil {
				barOpts.Scroll = scroll
			}
			barOpts.NoSpring = o.NoSpring || barOpts.NoSpring
			Bar(barOpts).Key("scrollprogress-bar")
		}

		if o.ShowRing {
			ringOpts := o.Ring
			if ringOpts.Progress == nil && ringOpts.Scroll == nil {
				ringOpts.Scroll = scroll
			}
			ringOpts.NoSpring = o.NoSpring || ringOpts.NoSpring
			Ring(ringOpts).Key("scrollprogress-ring").Style(
				s.Position(s.Absolute),
				s.Top(inset),
				s.InsetEnd(inset),
				s.ZIndex(2),
			)
		}
	})
	return outer
}
