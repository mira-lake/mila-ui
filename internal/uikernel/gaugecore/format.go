package gaugecore

import "strconv"

func isNegZeroText(b []byte) bool {
	if len(b) < 2 || b[0] != '-' {
		return false
	}
	for _, c := range b[1:] {
		if c != '0' && c != '.' {
			return false
		}
	}
	return true
}

// FormatReading formats a clamped measurement, reusing previous when the
// displayed digits and unit have not changed.
func FormatReading(value, fraction float64, unit string, decimals int, previous string) string {
	if unit == "" {
		value = fraction * 100
		unit = "%"
	}
	var buf [64]byte
	out := strconv.AppendFloat(buf[:0], value, 'f', min(max(decimals, 0), 2), 64)
	if isNegZeroText(out) {
		out = out[1:]
	}
	out = append(out, unit...)
	if string(out) == previous {
		return previous
	}
	return string(out)
}
