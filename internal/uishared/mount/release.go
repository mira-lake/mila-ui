package mount

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

var releaseObserverStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(100),
)

func observeReleaseWithLeaf(host ui.Element, observe func(ui.InputEvent)) (ui.Element, bool) {
	return observeReleaseLeaf(ui.Current(), host, func(h ui.Element) (ui.Element, bool) {
		return paintutil.PassiveLeaf(h, releaseObserverStyle)
	}, observe)
}

// ObserveRelease installs a child observer that receives pointer input only
// when the host and its ancestors are enabled. Multiple calls on the same host
// share one passive child leaf so observers never shadow each other and the
// host's own ObserveInput slot remains free for callers.
func ObserveRelease(host ui.Element, observe func(ui.InputEvent)) bool {
	_, ok := observeReleaseWithLeaf(host, observe)
	return ok
}

// ReleaseGuard records whether the element accepted a pointer release.
type ReleaseGuard struct {
	obsMounted     bool
	releaseFromPtr bool
	enabledRelease bool
	fallbackBlock  bool
}

func (g *ReleaseGuard) reset() {
	g.releaseFromPtr = false
	g.enabledRelease = false
	g.fallbackBlock = false
}

// GuardRelease observes an enabled release on a child, leaving the host's
// input observer, focus and pointer capture available to its caller.
func GuardRelease(el ui.Element, knownDisabled func() bool) *ReleaseGuard {
	g := &ReleaseGuard{}
	if !el.Valid() {
		return g
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	g.obsMounted = ObserveRelease(el, func(ev ui.InputEvent) {
		if !alive || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			g.reset()
		case ui.InputPointerUp:
			g.enabledRelease = !ev.Canceled
		}
	})

	var pointerPressed bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerPressed = true
				g.reset()
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPressed := pointerPressed
			pointerPressed = false
			r := el.LayoutBounds()
			inBounds := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
			if !wasPressed || !inBounds {
				g.reset()
				return
			}
			if g.obsMounted {
				g.releaseFromPtr = true
			} else if knownDisabled != nil && knownDisabled() {
				g.fallbackBlock = true
			}
			c.Post(func() {
				if alive {
					g.reset()
				}
			})
		case ui.PointerCancel:
			pointerPressed = false
			g.reset()
		}
	})
	el.OnKey(func(ui.KeyEvent) bool {
		g.reset()
		return false
	})
	return g
}

// ConsumeBlocked takes the veto for this release once.
func (g *ReleaseGuard) ConsumeBlocked() bool {
	if g == nil {
		return false
	}
	if g.releaseFromPtr {
		ok := g.enabledRelease
		g.reset()
		return !ok
	}
	if g.fallbackBlock {
		g.fallbackBlock = false
		return true
	}
	return false
}
