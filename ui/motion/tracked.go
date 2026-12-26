package motion

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// TrackedAnimated creates an animation in the current UI scope. The first
// target sample applies immediately. Later samples animate, with non-finite
// samples falling back to init (zero if init itself is non-finite).
//
// With a nil target the caller drives the animation with Set, starting at
// init. In either mode scoped reduced motion or a hidden window settles the
// animation at its target on the reactive flush, including new manual starts.
// Owner cleanup stops the animation.
func TrackedAnimated(init float32, anim ui.Animation, target func() float32) *ui.Animated {
	if !uimath.IsFinite(init) {
		init = 0
	}
	x := ui.NewAnimated(init, anim)
	reduced := Reduced()
	hidden := ui.Current().WindowHidden()
	if target == nil {
		ui.OnCleanup(x.Stop)
		readers.WatchBool(func() bool {
			return !x.Settled() && (reduced.Get() || hidden.Get() || extremeRange(x.Peek(), x.Target()))
		}, func(stop, _ bool) {
			if stop {
				paintutil.Snap(x, x.Target())
			}
		})
		return x
	}
	alive := true
	ui.OnCleanup(func() {
		alive = false
		x.Stop()
	})
	initialized := false
	readers.WatchUint64(func() uint64 {
		v := target()
		if !uimath.IsFinite(v) {
			v = init
		}
		instant := reduced.Get() || hidden.Get()
		bits := uint64(math.Float32bits(v)) << 1
		if instant {
			bits |= 1
		}
		return bits
	}, func(next, _ uint64) {
		if !alive {
			return
		}
		v := math.Float32frombits(uint32(next >> 1))
		instant := next&1 != 0
		if !initialized || instant || extremeRange(x.Peek(), v) {
			initialized = true
			paintutil.Snap(x, v)
			return
		}

		x.Animate(v, anim)
	})
	return x
}

// Leave headroom for the span between opposite endpoints and spring overshoot
// when the native trajectory is sampled back into a float32.
func extremeRange(from, to float32) bool {
	const limit = math.MaxFloat32 / 4
	return from > limit || from < -limit || to > limit || to < -limit
}
