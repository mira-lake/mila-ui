// Package uimath provides finite-number normalization and clamping primitives.
package uimath

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// Abs32 returns the absolute value of v. It preserves negative zero and NaN.
func Abs32(v float32) float32 {
	return kernelbase.Abs32(v)
}

// IsFinite reports whether v is neither NaN nor an infinity.
func IsFinite[T ~float32 | ~float64](v T) bool {
	return kernelbase.IsFinite64(float64(v))
}

// FinitePositive reports whether v is finite and greater than zero.
func FinitePositive[T ~float32 | ~float64](v T) bool {
	return v > 0 && kernelbase.IsFinite64(float64(v))
}

// FinitePositiveOr returns v when it is finite and positive, and fallback otherwise.
func FinitePositiveOr[T ~float32 | ~float64](v, fallback T) T {
	if !FinitePositive(v) {
		return fallback
	}
	return v
}

// FiniteNonNegative returns v when it is finite and nonnegative, and zero otherwise.
func FiniteNonNegative[T ~float32 | ~float64](v T) T {
	if !kernelbase.IsFinite64(float64(v)) || v < 0 {
		return 0
	}
	return v
}

// Clamp limits v to [lo, hi]. It returns lo when hi < lo or v is NaN.
// Infinite values clamp to the corresponding finite bound. Signed zero is preserved.
func Clamp[T ~float32 | ~float64](v, lo, hi T) T {
	return T(kernelbase.Clamp64(float64(v), float64(lo), float64(hi)))
}

// Clamp01 limits v to [0, 1]. NaN is returned unchanged; use Clamp01Finite
// when nonfinite input must normalize to zero.
func Clamp01[T ~float32 | ~float64](v T) T {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

// Clamp01Finite limits finite v to [0, 1] and maps every nonfinite value to zero.
func Clamp01Finite[T ~float32 | ~float64](v T) T {
	return T(kernelbase.Clamp01_64(float64(v)))
}

// ClampPercent limits finite v to [0, 100] and maps every nonfinite value to zero.
func ClampPercent[T ~float32 | ~float64](v T) T {
	if !kernelbase.IsFinite64(float64(v)) || v <= 0 {
		return 0
	}
	return T(kernelbase.Clamp64(float64(v), 0, 100))
}

// FiniteClampedOr clamps v to [lo, hi], using a clamped fallback when v is nonfinite.
func FiniteClampedOr[T ~float32 | ~float64](v, fallback, lo, hi T) T {
	if !kernelbase.IsFinite64(float64(v)) {
		return Clamp(fallback, lo, hi)
	}
	return Clamp(v, lo, hi)
}
