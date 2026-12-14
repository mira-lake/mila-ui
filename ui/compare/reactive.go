package compare

import (
	"time"

	"github.com/mira-lake/mila-ui/ui/motion"
)

type dragVelocityTracker struct {
	samples motion.DragSamples
}

func (v *dragVelocityTracker) reset(at time.Time, x float32) {
	v.clear()
	v.sample(at, x)
}

func (v *dragVelocityTracker) clear() {
	v.samples = motion.DragSamples{}
}

func (v *dragVelocityTracker) sample(at time.Time, x float32) {
	v.samples.Move(at, x)
}

func (v *dragVelocityTracker) velocity(now time.Time) float32 {
	return v.samples.FlingVelocity(now)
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
