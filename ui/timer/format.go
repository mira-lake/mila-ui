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
	// Compact shows whole minutes, hours with minutes, or days with hours.
	// A day is 24 hours. Omit a smaller unit when it is zero, as in 2d or 1h.
	Compact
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

// FormatCountdown formats time remaining. Positive Clock and Hours readings
// round up to a second, Compact rounds up to a minute, and Decimal keeps
// the same precision as FormatDuration. Expired durations display zero.
func FormatCountdown(value time.Duration, format Format) string {
	if value <= 0 || format == Decimal {
		return FormatDuration(value, format)
	}
	// Count whole units before rounding to avoid overflowing time.Duration.
	if format == Compact {
		return compactMinutes(int64((value-1)/time.Minute) + 1)
	}
	return formatParts(int64((value-1)/time.Second)+1, 0, format)
}

func formatParts(seconds, hundredths int64, format Format) string {
	switch format {
	case Decimal:
		return fmt.Sprintf("%02d.%02d", seconds, hundredths)
	case Hours:
		return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	case Compact:
		return compactMinutes(seconds / 60)
	default:
		if seconds >= 3600 {
			return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
		}
		return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
	}
}

func compactMinutes(minutes int64) string {
	if minutes < 60 {
		return fmt.Sprintf("%dm", minutes)
	}
	whole, rest, unit, subunit := minutes/60, minutes%60, "h", "m"
	if whole >= 24 {
		whole, rest, unit, subunit = whole/24, whole%24, "d", "h"
	}
	if rest == 0 {
		return fmt.Sprintf("%d%s", whole, unit)
	}
	return fmt.Sprintf("%d%s %d%s", whole, unit, rest, subunit)
}
