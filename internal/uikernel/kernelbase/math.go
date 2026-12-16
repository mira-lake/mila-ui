package kernelbase

import "math"

// Rect is an axis-aligned rectangle in single-precision coordinates.
type Rect struct {
	X, Y, W, H float32
}

// Rect64 is an axis-aligned rectangle in double-precision coordinates.
type Rect64 struct {
	X, Y, W, H float64
}

// IsFinite32 reports whether v is neither NaN nor an infinity.
func IsFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// IsFinite64 reports whether v is neither NaN nor an infinity.
func IsFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// IsFiniteRect reports whether every coordinate and dimension of r is finite.
func IsFiniteRect(r Rect) bool {
	return IsFinite32(r.X) && IsFinite32(r.Y) && IsFinite32(r.W) && IsFinite32(r.H)
}

// FiniteOrZero32 returns v when it is finite, and 0 otherwise.
func FiniteOrZero32(v float32) float32 {
	if !IsFinite32(v) {
		return 0
	}
	return v
}

// FiniteOrZero64 returns v when it is finite, and 0 otherwise.
func FiniteOrZero64(v float64) float64 {
	if !IsFinite64(v) {
		return 0
	}
	return v
}

// NonNegFinite32 returns v when it is finite and non-negative, and 0 otherwise.
// Signed negative zero is preserved for finite zero inputs.
func NonNegFinite32(v float32) float32 {
	if !IsFinite32(v) || v < 0 {
		return 0
	}
	return v
}

// PosFinite32 reports whether v is finite and strictly greater than zero.
func PosFinite32(v float32) bool {
	return v > 0 && IsFinite32(v)
}

// PosFiniteOrDefault32 returns v when it is finite and positive, and fallback otherwise.
func PosFiniteOrDefault32(v, fallback float32) float32 {
	if !PosFinite32(v) {
		return fallback
	}
	return v
}

// Abs32 returns the absolute value of v, preserving negative zero and NaN.
func Abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// Clamp32 restricts v to [lo, hi]. It returns lo when hi < lo or v is NaN.
// Infinite inputs clamp to the corresponding bound, and signed zero is preserved.
func Clamp32(v, lo, hi float32) float32 {
	if hi < lo || math.IsNaN(float64(v)) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Clamp64 restricts v to [lo, hi]. It returns lo when hi < lo or v is NaN.
// Infinite inputs clamp to the corresponding bound, and signed zero is preserved.
func Clamp64(v, lo, hi float64) float64 {
	if hi < lo || math.IsNaN(v) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Clamp01 limits finite v to [0, 1] and maps non-finite or non-positive values to 0.
func Clamp01(v float32) float32 {
	if !IsFinite32(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

// Clamp01_64 limits finite v to [0, 1] and maps non-finite or non-positive values to 0.
func Clamp01_64(v float64) float64 {
	if !IsFinite64(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

// ClampNonNeg32 returns v when it is finite and strictly positive, and +0 otherwise.
func ClampNonNeg32(v float32) float32 {
	if !IsFinite32(v) || v <= 0 {
		return 0
	}
	return v
}

// Saturate32 converts v to a finite float32, mapping NaN to 0 and clamping
// values outside [-math.MaxFloat32, math.MaxFloat32] to the finite bounds.
func Saturate32(v float64) float32 {
	if math.IsNaN(v) {
		return 0
	}
	if v >= math.MaxFloat32 {
		return math.MaxFloat32
	}
	if v <= -math.MaxFloat32 {
		return -math.MaxFloat32
	}
	return float32(v)
}

// FiniteAdd32 returns a + b, falling back to saturated float64 arithmetic when
// single-precision addition overflows or involves non-finite operands.
func FiniteAdd32(a, b float32) float32 {
	r := a + b
	if IsFinite32(r) {
		return r
	}
	return Saturate32(float64(a) + float64(b))
}

// FiniteSub32 returns a - b, falling back to saturated float64 arithmetic when
// single-precision subtraction overflows or involves non-finite operands.
func FiniteSub32(a, b float32) float32 {
	r := a - b
	if IsFinite32(r) {
		return r
	}
	return Saturate32(float64(a) - float64(b))
}

// FiniteLerp32 linearly interpolates between a and b by t, falling back to
// saturated float64 arithmetic when intermediate float32 operations overflow.
func FiniteLerp32(a, b, t float32) float32 {
	r := a + (b-a)*t
	if IsFinite32(r) {
		return r
	}
	return Saturate32(float64(a) + (float64(b)-float64(a))*float64(t))
}

// Smoothstep64 evaluates the Hermite smoothstep curve between edge0 and edge1.
// Non-finite inputs fail closed to 0; when edge1 <= edge0 it acts as a step at edge1.
func Smoothstep64(edge0, edge1, x float64) float64 {
	if math.IsNaN(edge0) || math.IsNaN(edge1) || math.IsNaN(x) {
		return 0
	}
	if edge1 <= edge0 {
		if x >= edge1 {
			return 1
		}
		return 0
	}
	if x <= edge0 {
		return 0
	}
	if x >= edge1 {
		return 1
	}
	d := edge1 - edge0
	if !IsFinite64(d) || d <= 0 {
		return 0
	}
	t := Clamp01_64((x - edge0) / d)
	return t * t * (3 - 2*t)
}

// Smoothstep32 evaluates the Hermite smoothstep curve between edge0 and edge1 in float32.
func Smoothstep32(edge0, edge1, x float32) float32 {
	return float32(Smoothstep64(float64(edge0), float64(edge1), float64(x)))
}

// EaseOutQuad evaluates the quadratic ease-out curve for t clamped to [0, 1].
func EaseOutQuad(t float64) float64 {
	u := 1 - Clamp01_64(t)
	return 1 - u*u
}

// EaseInOutQuad evaluates the symmetric quadratic ease-in-out curve for t clamped to [0, 1].
func EaseInOutQuad(t float64) float64 {
	t = Clamp01_64(t)
	if t < 0.5 {
		return 2 * t * t
	}
	inv := -2*t + 2
	return 1 - inv*inv/2
}

// EaseOutCubic evaluates the cubic ease-out curve in float32 for t clamped to [0, 1].
func EaseOutCubic(t float32) float32 {
	u := 1 - Clamp01(t)
	return 1 - u*u*u
}

// easeOutCubic64 evaluates the cubic ease-out curve in float64 for t clamped to [0, 1].
func easeOutCubic64(t float64) float64 {
	u := 1 - Clamp01_64(t)
	return 1 - u*u*u
}

// EaseInOutCubic64 evaluates the symmetric cubic ease-in-out curve for t clamped to [0, 1].
func EaseInOutCubic64(t float64) float64 {
	t = Clamp01_64(t)
	if t < 0.5 {
		return 4 * t * t * t
	}
	inv := -2*t + 2
	return 1 - inv*inv*inv/2
}

// SaturatingAddUint64 adds a and b, saturating at math.MaxUint64 and reporting
// whether unsigned overflow occurred.
func SaturatingAddUint64(a, b uint64) (uint64, bool) {
	if a > math.MaxUint64-b {
		return math.MaxUint64, true
	}
	return a + b, false
}

// PointerMoved reports whether (x, y) differs from (px, py) by more than tol
// on either axis. Non-finite coordinates or NaN tolerance fail closed to false.
func PointerMoved(x, y, px, py float32, tol float64) bool {
	if !IsFinite32(x) || !IsFinite32(y) || !IsFinite32(px) || !IsFinite32(py) || math.IsNaN(tol) {
		return false
	}
	if tol <= 0 {
		return x != px || y != py
	}
	dx := math.Abs(float64(x) - float64(px))
	dy := math.Abs(float64(y) - float64(py))
	return dx > tol || dy > tol
}
