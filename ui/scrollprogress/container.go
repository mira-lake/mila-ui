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
// indicators then read their own Scroll, ScrollFunc, or explicit Progress /
// ProgressFunc, defaulting to 0), and a nil content callback is safe. By
// default MyGo's native vertical scrollbar remains enabled and a Top Bar tracks
// scroll. Set ScrollOptions.HideScrollbar (or HideScrollbarFunc) to hide MyGo's
// native vertical scrollbar while keeping wheel, trackpad, keyboard, and
// programmatic scrolling intact.
func Scroll(scroll *ui.ScrollState, o ScrollOptions, content func()) ui.Element {
	inset := finiteClamped(o.RingInset, defaultRingInset, minRingInset, maxRingInset)

	outer := ui.Box().Style(s.Overflow(s.Clip))
	outer.Children(func() {
		scroller := ui.ScrollView().Key("scrollprogress-viewport").Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
		)
		if o.HideScrollbarFunc != nil {
			hideMemo := ui.NewMemo(o.HideScrollbarFunc)
			ui.Watch(hideMemo.Get, func(hide, _ bool) {
				if scroller.Valid() {
					scroller.ScrollbarAxes(true, !hide)
				}
			})
		} else {
			scroller.ScrollbarAxes(true, !o.HideScrollbar)
		}
		if scroll != nil {
			scroller.TrackScroll(scroll)
		}
		if content != nil {
			scroller.Children(content)
		}

		if !o.NoBar {
			barOpts := o.Bar
			if !barOpts.HasProgress && barOpts.HasProgressFunc == nil && barOpts.Scroll == nil && barOpts.ScrollFunc == nil {
				barOpts.Scroll = scroll
			}
			barOpts.NoSpring, barOpts.NoSpringFunc = combineBoolFuncs(
				o.NoSpring, o.NoSpringFunc,
				barOpts.NoSpring, barOpts.NoSpringFunc,
			)
			barOpts.ReduceMotion, barOpts.ReduceMotionFunc = combineBoolFuncs(
				o.ReduceMotion, o.ReduceMotionFunc,
				barOpts.ReduceMotion, barOpts.ReduceMotionFunc,
			)
			Bar(barOpts).Key("scrollprogress-bar")
		}

		if o.ShowRing {
			ringOpts := o.Ring
			if !ringOpts.HasProgress && ringOpts.HasProgressFunc == nil && ringOpts.Scroll == nil && ringOpts.ScrollFunc == nil {
				ringOpts.Scroll = scroll
			}
			ringOpts.NoSpring, ringOpts.NoSpringFunc = combineBoolFuncs(
				o.NoSpring, o.NoSpringFunc,
				ringOpts.NoSpring, ringOpts.NoSpringFunc,
			)
			ringOpts.ReduceMotion, ringOpts.ReduceMotionFunc = combineBoolFuncs(
				o.ReduceMotion, o.ReduceMotionFunc,
				ringOpts.ReduceMotion, ringOpts.ReduceMotionFunc,
			)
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
