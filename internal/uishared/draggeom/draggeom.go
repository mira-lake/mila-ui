// Package draggeom provides drag velocity clamping helpers.
package draggeom

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// ClampVelocity limits a drag release velocity v to [-maxAbs, maxAbs] for
// spring settlement. NaN velocities normalize to 0 so non-finite input cannot
// poison a spring integrator; ±Inf clamps to ±maxAbs when maxAbs is finite and
// positive. A nonpositive or NaN bound returns 0, and a +Inf bound preserves v.
func ClampVelocity(v, maxAbs float32) float32 {
	if math.IsNaN(float64(v)) || math.IsNaN(float64(maxAbs)) || maxAbs <= 0 {
		return 0
	}
	return kernelbase.Clamp32(v, -maxAbs, maxAbs)
}
