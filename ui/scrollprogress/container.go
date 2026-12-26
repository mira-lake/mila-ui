package scrollprogress

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Scroll renders a clipped scrollable container bound to scroll with an
// optional edge-attached Bar and optional corner Ring. Key it when sibling
// order can change.
//
// Callers size and style the returned outer container (for example
// .Style(s.Height(340), s.Width(s.Fill), ...)). Passing a nil scroll renders
// the clipped scrollable container without forwarding a scroll state to child
// indicators (they read their own Scroll or explicit Progress, defaulting to
// 0), and a nil content callback is safe. By default MyGo's native vertical
// scrollbar remains enabled and a Top Bar tracks scroll. Set
// ScrollOptions.HideScrollbar to hide MyGo's native vertical scrollbar while
// keeping wheel, trackpad, keyboard, and programmatic scrolling intact.
func Scroll(scroll *ui.ScrollState, o ScrollOptions, content func()) ui.Element {
	c := ui.Current()
	inset := finiteClamped(o.RingInset, defaultRingInset, minRingInset, maxRingInset)
	tokens := theme.TokensOf()

	vpScroll := scroll
	if vpScroll == nil {
		vpScroll = ui.NewScrollState()
	}

	outer := ui.Box().Style(s.Overflow(s.Clip))
	dirReader := mount.WatchDirection(c, outer)

	var (
		hasPending bool
		pendingX   float32
		pendingY   float32
		lastSeenX  float32
		lastSeenY  float32
		postArmed  bool
	)
	forwardScroll := func(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		if ev.Mods&ui.Shift != 0 && dx == 0 {
			dx, dy = dy, 0
		}
		if dx == 0 && dy == 0 {
			return false
		}
		if dirReader.Peek() == ui.RightToLeft {
			dx = -dx
		}
		curX := ui.Untrack(vpScroll.X)
		curY := ui.Untrack(vpScroll.Y)
		maxX := ui.Untrack(vpScroll.MaxX)
		maxY := ui.Untrack(vpScroll.MaxY)
		if maxX <= 0 {
			dx = 0
		}
		if maxY <= 0 {
			dy = 0
		}
		if dx == 0 && dy == 0 {
			return false
		}

		baseX, baseY := curX, curY
		if hasPending && (curX == lastSeenX && curY == lastSeenY || ui.Untrack(vpScroll.Scrolling)) {
			baseX, baseY = pendingX, pendingY
		} else {
			hasPending = false
		}

		nextX := min(max(baseX+dx, 0), maxX)
		nextY := min(max(baseY+dy, 0), maxY)
		if nextX == baseX && nextY == baseY {
			return false
		}

		pendingX, pendingY = nextX, nextY
		lastSeenX, lastSeenY = curX, curY
		hasPending = true
		if !postArmed {
			postArmed = true
			c.Post(func() {
				postArmed = false
				if !ui.Untrack(vpScroll.Scrolling) {
					hasPending = false
				}
			})
		}

		if ev.Precise || tokens.Peek().ReduceMotion || c.Instant() {
			vpScroll.ScrollTo(nextX, nextY)
		} else {
			vpScroll.ScrollTo(nextX, nextY, ui.Animation{Duration: theme.DurationFast, Ease: ui.EaseOut})
		}
		return true
	}

	outer.Children(func() {
		scroller := ui.ScrollView().Key("scrollprogress-viewport").Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
		).ScrollbarAxes(true, !o.HideScrollbar).TrackScroll(vpScroll)
		if content != nil {
			scroller.Children(content)
		}

		if !o.NoBar {
			barOpts := o.Bar
			if barOpts.Progress == nil && barOpts.Scroll == nil {
				barOpts.Scroll = scroll
			}
			barOpts.NoSpring = o.NoSpring || barOpts.NoSpring
			if !o.HideScrollbar && barScrubRequested(barOpts) {
				scroller.ScrollbarInsets(barScrubInsets(normalizePosition(barOpts.Position)))
			}
			Bar(barOpts).Key("scrollprogress-bar").OnScroll(forwardScroll)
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
			).OnScroll(forwardScroll)
		}
	})
	return outer
}

func barScrubRequested(o BarOptions) bool {
	if !o.Scrub {
		return false
	}
	return o.OnSeek != nil || (o.Progress == nil && o.Scroll != nil)
}

func barScrubInsets(pos Position) s.Edges {
	switch pos {
	case Right:
		return s.Pad(0, barScrubHitSize, 0, 0)
	case Left:
		return s.Pad(0, 0, 0, barScrubHitSize)
	case Bottom:
		return s.Pad(0, 0, barScrubHitSize, 0)
	default:
		return s.Pad(barScrubHitSize, 0, 0, 0)
	}
}
