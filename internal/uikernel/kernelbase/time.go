package kernelbase

import (
	"math"
	"math/bits"
	"time"
)

// CyclePhase64 returns the fraction of a Unix-aligned period elapsed at now,
// in [0, 1). A non-positive period returns 0. It uses 128-bit integer reduction
// so timestamps outside time.UnixNano's range remain exact without overflow.
func CyclePhase64(now time.Time, period time.Duration) float64 {
	if period <= 0 {
		return 0
	}
	// Reduce whole seconds before converting to nanoseconds. Even the reduced
	// product can exceed 64 bits for a long period.
	seconds := now.Unix() % int64(period)
	if seconds < 0 {
		seconds += int64(period)
	}
	return scaledRemainderPhase(uint64(seconds), uint64(now.Nanosecond()), uint64(period))
}

// CyclePhase returns the single-precision fraction of a Unix-aligned period
// elapsed at now, strictly in [0, 1). A non-positive period returns 0.
func CyclePhase(now time.Time, period time.Duration) float32 {
	return float32Phase(CyclePhase64(now, period))
}

// ElapsedLoopPhase returns the periodic phase in [0, 1) elapsed since startAt
// modulo period. Non-positive periods or timestamps at or before startAt return 0.
// Spans exceeding time.Duration's 292-year range fall back to exact 128-bit
// wall-clock reduction so long-running loops never stall on saturation.
func ElapsedLoopPhase(now, startAt time.Time, period time.Duration) float32 {
	if period <= 0 {
		return 0
	}
	elapsed := now.Sub(startAt)
	if elapsed <= 0 {
		return 0
	}
	p := uint64(period)
	if elapsed < math.MaxInt64 {
		rem := uint64(elapsed % period)
		return float32Phase(remainderToFraction(rem, p))
	}
	// Exact wall-clock difference modulo period using 128-bit arithmetic.
	pi := int64(period)
	sNow := now.Unix() % pi
	if sNow < 0 {
		sNow += pi
	}
	sStart := startAt.Unix() % pi
	if sStart < 0 {
		sStart += pi
	}
	secDiff := sNow - sStart
	nsDiff := now.Nanosecond() - startAt.Nanosecond()
	if nsDiff < 0 {
		nsDiff += int(time.Second)
		secDiff--
	}
	if secDiff < 0 {
		secDiff += pi
	}
	return float32Phase(scaledRemainderPhase(uint64(secDiff), uint64(nsDiff), p))
}

func scaledRemainderPhase(seconds, nanos, period uint64) float64 {
	hi, lo := bits.Mul64(seconds, uint64(time.Second))
	lo, carry := bits.Add64(lo, nanos, 0)
	_, remainder := bits.Div64(hi+carry, lo, period)
	return remainderToFraction(remainder, period)
}

func remainderToFraction(remainder, period uint64) float64 {
	if period <= 1<<53 || remainder == 0 {
		return float64(remainder) / float64(period)
	}
	return longCycleFraction(remainder, period)
}

// longCycleFraction rounds r/p once when p exceeds float64's exact 53-bit
// integer range and 0 < r < p. Both inputs fit in a positive time.Duration.
func longCycleFraction(r, p uint64) float64 {
	shift := bits.Len64(p) - bits.Len64(r)
	normalized := r << shift
	if normalized < p {
		normalized <<= 1
		shift++
	}
	// normalized/p is in [1, 2). Retain its leading bit and 52 fraction bits,
	// using the exact remainder to round ties to even.
	mantissa, tail := bits.Div64(normalized>>12, normalized<<52, p)
	if twice := 2 * tail; twice > p || twice == p && mantissa&1 != 0 {
		mantissa++
	}
	return min(math.Ldexp(float64(mantissa), -52-shift), math.Nextafter(1, 0))
}

func float32Phase(phase64 float64) float32 {
	p := float32(phase64)
	if !IsFinite32(p) || p < 0 {
		return 0
	}
	if p >= 1 {
		return math.Nextafter32(1, 0)
	}
	return p
}
