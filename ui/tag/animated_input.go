package tag

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (rt *animatedTagsRuntime) blocked() bool {
	return rt.selected == nil || !rt.alive || !rt.body.Valid() || paintutil.DisabledNow(rt.root, rt.disProbe)
}

type animatedTap struct {
	at     time.Time
	point  ui.Point
	button ui.Element
}

// Scrolling can bring a new target under a stationary pointer. Compare
// taps in the control's own space, outside the moving button poses.
func (rt *animatedTagsRuntime) tapPoint(window ui.Point) (ui.Point, bool) {
	x, y, ok := rt.body.WindowToLocal(window.X, window.Y)
	if !ok {
		rt.lastTap = animatedTap{}
	}
	return ui.Point{X: x, Y: y}, ok
}

// Keep quick reversals on the same button, but protect against a sibling
// sliding under a repeat press, even when reduced motion snaps it there.
func (rt *animatedTagsRuntime) repeatTap(btn ui.Element, point ui.Point) bool {
	last := rt.lastTap
	dx, dy := point.X-last.point.X, point.Y-last.point.Y
	if last.at.IsZero() || dx*dx+dy*dy > theme.SpaceMicro*theme.SpaceMicro {
		return false
	}
	elapsed := rt.c.Now().Sub(last.at)
	if last.button == btn {
		return elapsed < theme.DurationPress && !rt.readReduced()
	}
	return rt.multiPress || elapsed < theme.DurationSpring
}

// Keep the press tied to the action the user saw, even if the same button
// changes zones or another mouse button takes capture before release.
func bindAnimatedAction(rt *animatedTagsRuntime, btn ui.Element, generation func() uint64, act func(pointer bool)) {
	consumeBlocked := bindReleaseBlocked(btn, func() bool { return rt.blocked() })
	var primary, space, enter uint64
	var spaceCanceled bool
	var released, doubleTap, local bool
	var release ui.Point
	// Blur can commit another selection before PointerPress. A focus
	// change alone must not cancel an otherwise unchanged tag action.
	mount.ObserveRelease(btn, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			primary = generation()
		}
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			released, doubleTap = false, false
			if ev.Button != 0 || rt.blocked() {
				primary = 0
				return
			}
			var press ui.Point
			press, local = rt.tapPoint(ev.Window)
			doubleTap = local && rt.repeatTap(btn, press)
		case ui.PointerRelease:
			released = ev.Button == 0
			if released {
				if local {
					release, local = rt.tapPoint(ev.Window)
				}
				// An off-element release has no following click.
				rt.c.Post(func() { released = false })
			}
		case ui.PointerCancel:
			released, primary = false, 0
		}
	})
	btn.OnFocusLeave(func() { space, enter = 0, 0 })
	btn.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
			return false
		}
		if k.Repeat {
			return true
		}
		released = false
		if k.Key == ui.KeySpace {
			space, spaceCanceled = generation(), false
		} else {
			enter = generation()
		}
		return false
	})
	btn.OnClick(func() {
		pointer, key := released, enter
		released, enter = false, 0
		spaceUp := !pointer && key == 0 && space != 0 && !rt.c.KeyDown(ui.KeySpace)
		if spaceUp {
			key, space = space, 0
			if spaceCanceled {
				return
			}
		}
		if consumeBlocked() || !btn.Valid() {
			return
		}
		if pointer {
			if local && doubleTap || primary == 0 || primary != generation() {
				return
			}
			if local {
				rt.lastTap = animatedTap{at: rt.c.Now(), point: release, button: btn}
			}
		} else if key != 0 && key != generation() {
			return
		}
		if space != 0 {
			spaceCanceled = true
		}
		act(pointer)
	})
}
