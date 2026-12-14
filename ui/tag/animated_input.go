package tag

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (rt *animatedTagsRuntime) blocked() bool {
	return rt.selected == nil || !rt.alive || !rt.body.Valid() || paintutil.DisabledNow(rt.root, rt.disProbe)
}

// Keep the press tied to the action the user saw, even if the same button
// changes zones or another mouse button takes capture before release.
func bindAnimatedAction(rt *animatedTagsRuntime, btn ui.Element, generation func() uint64, act func(pointer bool)) {
	consumeBlocked := bindReleaseBlocked(btn, func() bool { return rt.blocked() })
	var primary, space uint64
	var released, doubleTap bool
	var release, lastPoint ui.Point
	var lastTransfer time.Time
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			released, doubleTap, primary = false, false, 0
			if ev.Button != 0 || rt.blocked() {
				return
			}
			primary = generation()
			// Reject a double tap on the departing face, but let a user
			// grab the moving button at its new position immediately.
			if !lastTransfer.IsZero() && rt.c.Now().Sub(lastTransfer) < theme.DurationPress && !rt.readReduced() {
				dx, dy := ev.Window.X-lastPoint.X, ev.Window.Y-lastPoint.Y
				doubleTap = dx*dx+dy*dy <= theme.SpaceMicro*theme.SpaceMicro
			}
		case ui.PointerRelease:
			released, release = ev.Button == 0, ev.Window
			if released {
				// An off-element release has no following click.
				rt.c.Post(func() { released = false })
			}
		case ui.PointerCancel:
			released, primary = false, 0
		}
	})
	btn.OnFocusLeave(func() { space = 0 })
	btn.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
			return false
		}
		if k.Repeat {
			return true
		}
		released, space = false, 0
		if k.Key == ui.KeySpace {
			space = generation()
		}
		return false
	})
	btn.OnClick(func() {
		ui.Flush()
		pointer, key := released, space
		released, space = false, 0
		if consumeBlocked() || rt.blocked() || !btn.Valid() {
			return
		}
		if pointer {
			if doubleTap || primary == 0 || primary != generation() {
				return
			}
			lastTransfer, lastPoint = rt.c.Now(), release
		} else if key != 0 && key != generation() {
			return
		}
		act(pointer)
	})
}
