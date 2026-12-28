package metercore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// ValidComposition checks that nonnegative parts fit in a positive, finite capacity.
func ValidComposition(total float64, count int, amount func(int) float64) bool {
	if !kernelbase.IsFinite64(total) || total <= 0 || count < 0 {
		return false
	}
	if count > 0 && amount == nil {
		return false
	}
	var sum, correction float64
	for i := range count {
		v := amount(i)
		if !(v >= 0 && v <= total) {
			return false
		}
		y := v - correction
		next := sum + y
		if !kernelbase.IsFinite64(next) {
			return false
		}
		correction = (next - sum) - y
		sum = next
	}
	return sum <= total || sum-total <= total*0x1p-52
}

// Percent returns a validated part's percentage of the full capacity.
func Percent(amount, total float64) float32 { return float32(amount / total * 100) }
