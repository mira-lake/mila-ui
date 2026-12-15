package motion

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// TrackedAnimated returns a *ui.Animated initialized to init that smoothly
// animates toward target() using anim while motion is active, and snaps
// immediately (stopping any in-flight motion) whenever scoped reduced motion
// holds or the window is hidden. It stops any active animation on owner cleanup.
func TrackedAnimated(init float32, anim ui.Animation, target func() float32) *ui.Animated {
	if !uimath.IsFinite(init) {
		init = 0
	}
	x := ui.NewAnimated(init, anim)
	if target == nil {
		return x
	}
	c := ui.Current()
	reduced := Reduced()
	var hidden ui.Reader[bool]
	if c != nil {
		hidden = c.WindowHidden()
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
		instant := reduced.Get() || (hidden != nil && hidden.Get())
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
		if !initialized {
			initialized = true
			paintutil.Snap(x, v)
			return
		}
		if instant {
			paintutil.Snap(x, v)
			return
		}
		x.Animate(v, anim)
	})
	return x
}
