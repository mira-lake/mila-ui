package paintutil

import (
	"math"
	"math/bits"
	"time"
)

// CyclePhase returns the fraction of a Unix-aligned period elapsed at now,
// in [0, 1). A nonpositive period returns zero.
func CyclePhase(now time.Time, period time.Duration) float64 {
	if period <= 0 {
		return 0
	}
	// Reduce whole seconds before converting to nanoseconds. Even the
	// reduced product can exceed 64 bits for a long period.
	seconds := now.Unix() % int64(period)
	if seconds < 0 {
		seconds += int64(period)
	}
	hi, lo := bits.Mul64(uint64(seconds), uint64(time.Second))
	lo, carry := bits.Add64(lo, uint64(now.Nanosecond()), 0)
	_, remainder := bits.Div64(hi+carry, lo, uint64(period))
	if period <= 1<<53 || remainder == 0 {
		return float64(remainder) / float64(period)
	}
	return longCycleFraction(remainder, uint64(period))
}

// longCycleFraction rounds r/p once when p exceeds float64's exact integer
// range and 0 < r < p. Both inputs fit in a positive time.Duration.
func longCycleFraction(r, p uint64) float64 {
	shift := bits.Len64(p) - bits.Len64(r)
	normalized := r << shift
	if normalized < p {
		normalized <<= 1
		shift++
	}
	// normalized/p is in [1, 2). Retain its leading bit and 52 fraction
	// bits, using the exact remainder to round ties to even.
	mantissa, tail := bits.Div64(normalized>>12, normalized<<52, p)
	if twice := 2 * tail; twice > p || twice == p && mantissa&1 != 0 {
		mantissa++
	}
	return min(math.Ldexp(float64(mantissa), -52-shift), math.Nextafter(1, 0))
}
