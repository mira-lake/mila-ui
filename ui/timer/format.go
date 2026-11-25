package timer

import (
	"fmt"
	"time"
)

// Format selects a duration's visible precision.
type Format uint8

const (
	// Clock shows mm:ss, expanding to h:mm:ss at one hour.
	Clock Format = iota
	// Decimal shows seconds and hundredths, such as 12.80.
	Decimal
	// Hours always includes hours, such as 00:01:23.
	Hours
)

// FormatDuration formats a nonnegative duration without wrapping at 24 hours.
// Fractions below the selected precision are truncated. Negative values clamp
// to zero; overdue time is supplied as a positive duration with Status Overdue.
// Unrecognized formats use Clock.
func FormatDuration(value time.Duration, format Format) string {
	value = max(0, value)
	const hundredth = time.Second / 100
	return formatParts(int64(value/time.Second), int64(value%time.Second/hundredth), format)
}

func formatParts(seconds, hundredths int64, format Format) string {
	switch format {
	case Decimal:
		return fmt.Sprintf("%02d.%02d", seconds, hundredths)
	case Hours:
		return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	default:
		if seconds >= 3600 {
			return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
		}
		return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
	}
}
