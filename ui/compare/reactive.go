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
