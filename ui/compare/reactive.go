package compare

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

type pointerVelocity struct {
	samples    motion.DragSamples
	hostTimed  bool
	lastHostMS float64
}

func (v *pointerVelocity) reset(now time.Time, evTimeMS float64, x float32) {
	v.clear()
	v.sample(now, evTimeMS, x)
}

func (v *pointerVelocity) clear() {
	v.samples = motion.DragSamples{}
	v.hostTimed = false
	v.lastHostMS = 0
}

func (v *pointerVelocity) sampleTime(now time.Time, evTimeMS float64) (time.Time, bool) {
	if evTimeMS > 0 && !math.IsNaN(evTimeMS) && !math.IsInf(evTimeMS, 0) {
		const nsPerMS = 1e6
		return time.Unix(0, int64(evTimeMS*nsPerMS)), true
	}
	return now, false
}

func (v *pointerVelocity) sample(now time.Time, evTimeMS float64, x float32) {
	at, host := v.sampleTime(now, evTimeMS)
	if host != v.hostTimed || (host && v.lastHostMS > 0 && evTimeMS < v.lastHostMS) {
		v.samples = motion.DragSamples{}
		v.hostTimed = host
	}
	if host {
		v.lastHostMS = evTimeMS
	}
	v.samples.Move(at, x)
}

func (v *pointerVelocity) velocity(now time.Time, evTimeMS float64) float32 {
	at, host := v.sampleTime(now, evTimeMS)
	if host != v.hostTimed {
		return 0
	}
	return v.samples.FlingVelocity(at)
}

func probeDisabledNow(root, sentinel ui.Element, fallback ui.Reader[bool]) bool {
	if !sentinel.Valid() || !root.Valid() {
		return fallback.Peek()
	}
	if !paintutil.DisabledNow(root, sentinel) {
		return false
	}
	_, _, ok := root.WindowToLocal(0, 0)
	return ok || fallback.Peek()
}

const fnvOffset64 uint64 = 14695981039346656037
const fnvPrime64 uint64 = 1099511628211

func mixHash64(h, v uint64) uint64 {
	return (h ^ v) * fnvPrime64
}

func mixBool64(h uint64, b bool) uint64 {
	if b {
		return mixHash64(h, 1)
	}
	return mixHash64(h, 0)
}
