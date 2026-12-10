package statuscore

import "math"

// ValidComposition checks that nonnegative parts fit in a positive, finite capacity.
func ValidComposition[T any](total float64, parts []T, amount func(T) float64) bool {
	if !(total > 0) || math.IsInf(total, 0) {
		return false
	}
	var sum float64
	for _, part := range parts {
		v := amount(part)
		if !(v >= 0) {
			return false
		}
		sum += v
	}
	return sum <= total
}

// Percent returns a validated part's percentage of the full capacity.
func Percent(amount, total float64) float32 { return float32(amount / total * 100) }
