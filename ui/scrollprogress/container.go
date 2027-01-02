package scrollprogress

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	reduced := motion.Reduced()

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
		animating  bool
	)
	type scrollSample struct {
		x, y      float32
		scrolling bool
	}
	var curSample, prevSample scrollSample
	hasSample := false
	readers.Watch(func() bool {
		curSample = scrollSample{
			x:         vpScroll.X(),
			y:         vpScroll.Y(),
			scrolling: vpScroll.Scrolling(),
		}
		return hasSample && curSample == prevSample
	}, func() {
		first := !hasSample
		prevSample = curSample
		hasSample = true
		if first || !hasPending {
			return
		}
		if !curSample.scrolling {
			hasPending = false
			animating = false
			return
		}
		if animating {
			dirX := pendingX - lastSeenX
			dirY := pendingY - lastSeenY
			if dirX*(curSample.x-lastSeenX) < -0.5 || dirY*(curSample.y-lastSeenY) < -0.5 ||
				(dirX > 0 && curSample.x > pendingX+1) || (dirX < 0 && curSample.x < pendingX-1) ||
				(dirY > 0 && curSample.y > pendingY+1) || (dirY < 0 && curSample.y < pendingY-1) {
				hasPending = false
				animating = false
				return
			}
		}
		animating = true
		lastSeenX, lastSeenY = curSample.x, curSample.y
	})
	forwardScroll := func(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		if !uimath.IsFinite(dx) || !uimath.IsFinite(dy) {
			return true
		}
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
		if !uimath.IsFinite(curX) || !uimath.IsFinite(curY) || !uimath.IsFinite(maxX) || !uimath.IsFinite(maxY) {
			return false
		}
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
		if hasPending {
			if animating && !ui.Untrack(vpScroll.Scrolling) {
				hasPending = false
				animating = false
			} else {
				baseX, baseY = pendingX, pendingY
				if (baseX-curX)*dx < 0 {
					baseX = curX
				}
				if (baseY-curY)*dy < 0 {
					baseY = curY
				}
			}
		}

		nextX := min(max(baseX+dx, 0), maxX)
		nextY := min(max(baseY+dy, 0), maxY)
		if !uimath.IsFinite(nextX) || !uimath.IsFinite(nextY) {
			return true
		}
		if nextX == baseX && nextY == baseY {
			if hasPending && (pendingX != curX || pendingY != curY) &&
				((pendingX-curX)*dx < 0 || (pendingY-curY)*dy < 0) {
				hasPending = false
				animating = false
				vpScroll.ScrollTo(curX, curY)
			}
			return false
		}

		pendingX, pendingY = nextX, nextY
		lastSeenX, lastSeenY = curX, curY
		hasPending = true
		animating = false

		if ev.Precise || reduced.Peek() || c.Instant() {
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
