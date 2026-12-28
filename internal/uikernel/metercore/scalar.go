package metercore

import (
	"math"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// RelativeTolerance is the relative floating-point reconciliation tolerance
	// used when verifying that segment sums or budget components match totals.
	RelativeTolerance = 1e-9

	// DefaultUsageWarnAt is the default warning ratio threshold for usage meters.
	DefaultUsageWarnAt = 0.9

	// DefaultQuotaWarnAt is the default remaining percentage threshold (25%)
	// at or below which a quota pool or window enters warning severity.
	DefaultQuotaWarnAt = 25.0

	// DefaultQuotaDangerAt is the default remaining percentage threshold (10%)
	// at or below which a quota pool or window enters danger severity.
	DefaultQuotaDangerAt = 10.0

	// MinPoolSize is the minimum allowed diameter for a compact quota pool.
	MinPoolSize float32 = 24

	// MaxPoolSize is the maximum allowed diameter for a compact quota pool.
	MaxPoolSize float32 = 96

	// DefaultReadingLabelWidth is the default label column width in DIPs.
	DefaultReadingLabelWidth float32 = 96

	// DefaultReadingValueWidth is the default value column width in DIPs for regular rows.
	DefaultReadingValueWidth float32 = 104

	// CompactReadingValueWidth is the default value column width in DIPs for compact rows.
	CompactReadingValueWidth float32 = 88
)

// OccupancySeverity classifies a context occupancy ratio into presentation bands.
type OccupancySeverity uint8

const (
	// OccupancyUnknown indicates missing, non-finite, or invalid capacity observations.
	OccupancyUnknown OccupancySeverity = iota
	// OccupancyNormal indicates occupancy below 70%.
	OccupancyNormal
	// OccupancyWarning indicates occupancy in [70%, 90%).
	OccupancyWarning
	// OccupancyDanger indicates occupancy at or above 90%.
	OccupancyDanger
)

// UsageSeverity classifies a usage meter observation against its limit and warning threshold.
type UsageSeverity uint8

const (
	// UsageUnknown indicates missing, non-finite, or invalid usage observations.
	UsageUnknown UsageSeverity = iota
	// UsageNormal indicates usage below the warning threshold.
	UsageNormal
	// UsageNear indicates usage at or above the warning threshold up to the limit.
	UsageNear
	// UsageOver indicates usage exceeding the limit.
	UsageOver
)

// HealthTier classifies a quota pool or window remaining percentage against thresholds.
type HealthTier uint8

const (
	// HealthNormal indicates remaining quota strictly above the warning threshold.
	HealthNormal HealthTier = iota
	// HealthWarn indicates remaining quota at or below the warning threshold and above danger.
	HealthWarn
	// HealthDanger indicates remaining quota at or below the danger threshold.
	HealthDanger
	// HealthUnknown indicates missing or non-finite quota observations.
	HealthUnknown
)

// UsageClassification summarizes validated usage meter ratio, severity, and deltas.
type UsageClassification struct {
	Valid     bool
	Ratio     float64
	WarnAt    float64
	Remaining float64
	Overage   float64
	Severity  UsageSeverity
}

// IsFinite reports whether v is neither NaN nor an infinity.
func IsFinite(v float64) bool {
	return kernelbase.IsFinite64(v)
}

// IsFinite32 reports whether v is neither NaN nor an infinity.
func IsFinite32(v float32) bool {
	return kernelbase.IsFinite32(v)
}

// FinitePositive reports whether v is finite and strictly greater than zero.
func FinitePositive(v float64) bool {
	return v > 0 && kernelbase.IsFinite64(v)
}

// FinitePositive32 reports whether v is finite and strictly greater than zero.
func FinitePositive32(v float32) bool {
	return kernelbase.PosFinite32(v)
}

// Clamp01 limits finite v to [0, 1] and maps non-finite or non-positive values to zero.
func Clamp01(v float64) float64 {
	return kernelbase.Clamp01_64(v)
}

// Clamp01Float32 limits finite v to [0, 1] and maps non-finite or non-positive values to zero.
func Clamp01Float32(v float32) float32 {
	return kernelbase.Clamp01(v)
}

// ClampPercent limits finite v to [0, 100] and maps non-finite or non-positive values to zero.
func ClampPercent(v float64) float64 {
	if !IsFinite(v) || v <= 0 {
		return 0
	}
	if v >= 100 {
		return 100
	}
	return v
}

// PositiveOr returns v when finite and strictly positive, otherwise fallback.
func PositiveOr(v, fallback float32) float32 {
	return kernelbase.PosFiniteOrDefault32(v, fallback)
}

// PositiveOrZero returns v when finite and strictly positive, otherwise zero.
func PositiveOrZero(v float32) float32 {
	return kernelbase.ClampNonNeg32(v)
}

// ClampPoolSize validates a quota pool diameter, substituting fallback for
// non-finite or non-positive inputs and clamping valid values to [24, 96].
func ClampPoolSize(size, fallback float32) float32 {
	if !FinitePositive32(size) {
		return fallback
	}
	return kernelbase.Clamp32(size, MinPoolSize, MaxPoolSize)
}

// UsageValid reports whether used and limit form a valid non-negative ratio
// whose percentage representation is finite.
func UsageValid(used, limit float64) bool {
	return IsFinite(used) && IsFinite(limit) && used >= 0 && limit > 0 && IsFinite(used/limit*100)
}

// CapacityRatio computes value/capacity when known is not forced false and
// UsageValid(value, capacity) holds. Invalid observations return (0, false).
func CapacityRatio(value, capacity float64, unknown bool) (float64, bool) {
	if unknown || !UsageValid(value, capacity) {
		return 0, false
	}
	ratio := value / capacity
	if ratio == 0 {
		ratio = 0
	}
	return ratio, true
}

// ReferenceRatio validates an optional reference value against capacity and
// returns its normalized share in [0, 1].
func ReferenceRatio(ref *float64, capacity float64) (float64, bool) {
	if ref == nil || !IsFinite(*ref) || !IsFinite(capacity) || capacity <= 0 || *ref < 0 || *ref > capacity {
		return 0, false
	}
	ratio := *ref / capacity
	if ratio == 0 {
		ratio = 0
	}
	return ratio, true
}

// ThresholdValid reports whether v is a finite fraction in (0, 1].
func ThresholdValid(v float64) bool {
	return IsFinite(v) && v > 0 && v <= 1
}

// NormalizeWarnAt returns warnAt when it is a valid fraction in (0, 1],
// otherwise DefaultUsageWarnAt (0.9).
func NormalizeWarnAt(warnAt float64) float64 {
	if !ThresholdValid(warnAt) {
		return DefaultUsageWarnAt
	}
	return warnAt
}

// UsageMatches reports whether sum reconciles with observed within RelativeTolerance.
func UsageMatches(sum, observed float64) bool {
	return IsFinite(sum) && IsFinite(observed) && observed >= 0 && math.Abs(sum-observed) <= RelativeTolerance*observed
}

// ClassifyOccupancy maps a context occupancy ratio and validity flag to its
// presentation band: below 70% normal, [70%, 90%) warning, and >=90% danger.
func ClassifyOccupancy(ratio float64, known bool) OccupancySeverity {
	if !known || !IsFinite(ratio) {
		return OccupancyUnknown
	}
	if ratio >= 0.9 {
		return OccupancyDanger
	}
	if ratio >= 0.7 {
		return OccupancyWarning
	}
	return OccupancyNormal
}

// ClassifyUsage evaluates a usage meter's validity, ratio, warning threshold,
// remaining/overage delta, and severity band.
func ClassifyUsage(used, limit, warnAt float64, unknown bool) UsageClassification {
	if unknown || !UsageValid(used, limit) {
		return UsageClassification{Severity: UsageUnknown}
	}
	ratio := used / limit
	if ratio == 0 {
		ratio = 0
	}
	normWarn := NormalizeWarnAt(warnAt)
	out := UsageClassification{
		Valid:     true,
		Ratio:     ratio,
		WarnAt:    normWarn,
		Remaining: math.Max(0, limit-used),
		Severity:  UsageNormal,
	}
	if ratio > 1 {
		out.Severity = UsageOver
		out.Overage = used - limit
	} else if ratio >= normWarn {
		out.Severity = UsageNear
	}
	return out
}

// ResolveQuotaThresholds validates warning and danger percentage thresholds on
// a 0..100 remaining scale, applying defaults for non-finite or out-of-range
// inputs and ensuring danger never exceeds warn.
func ResolveQuotaThresholds(warnAt, dangerAt float64) (warn, danger float64) {
	warn = DefaultQuotaWarnAt
	if IsFinite(warnAt) && warnAt > 0 && warnAt <= 100 {
		warn = warnAt
	}
	danger = DefaultQuotaDangerAt
	if IsFinite(dangerAt) && dangerAt > 0 && dangerAt <= 100 {
		danger = dangerAt
	}
	if danger > warn {
		danger = warn
	}
	return warn, danger
}

// InheritQuotaThresholds resolves a child window's warning and danger
// thresholds by falling back to parent thresholds when child values are unset
// or non-finite, then normalizing with ResolveQuotaThresholds.
func InheritQuotaThresholds(childWarn, childDanger, parentWarn, parentDanger float64) (warn, danger float64) {
	w := childWarn
	if w <= 0 || !IsFinite(w) {
		w = parentWarn
	}
	d := childDanger
	if d <= 0 || !IsFinite(d) {
		d = parentDanger
	}
	return ResolveQuotaThresholds(w, d)
}

// ClassifyHealth clamps remaining quota to [0, 100] and classifies its health tier.
func ClassifyHealth(remaining float64, unknown bool, warnAt, dangerAt float64) (float64, HealthTier) {
	if unknown || !IsFinite(remaining) {
		return 0, HealthUnknown
	}
	v := ClampPercent(remaining)
	warn, danger := ResolveQuotaThresholds(warnAt, dangerAt)
	switch {
	case v <= danger:
		return v, HealthDanger
	case v <= warn:
		return v, HealthWarn
	default:
		return v, HealthNormal
	}
}

// ColorSlotIndex wraps an arbitrary index into a non-negative palette slot in [0, count).
// It returns 0 when count <= 0.
func ColorSlotIndex(index, count int) int {
	if count <= 0 {
		return 0
	}
	if index < 0 {
		return 0
	}
	return index % count
}

// FormatUsageNumber formats a usage quantity with one decimal place, using a
// "k" suffix for values >= 1000.
func FormatUsageNumber(value float64) string {
	if !IsFinite(value) {
		return "—"
	}
	if value == 0 {
		value = 0
	}
	if value >= 1000 {
		var buf [32]byte
		b := strconv.AppendFloat(buf[:0], value/1000, 'f', 1, 64)
		return string(append(b, 'k'))
	}
	return strconv.FormatFloat(value, 'f', 1, 64)
}

// FormatUsageQuantity formats a usage number with an optional trailing unit.
func FormatUsageQuantity(value float64, unit string) string {
	s := FormatUsageNumber(value)
	if unit != "" {
		s += " " + unit
	}
	return s
}

// FormatContextUsageAmount formats a context amount for usage panels and window
// readouts, preserving host Text and Quality prefixes when present.
func FormatContextUsageAmount(v Amount) string {
	if !AmountValid(v) {
		return "—"
	}
	value := v.Text
	if value == "" {
		amt := v.Amount
		if amt == 0 {
			amt = 0
		}
		if amt >= 1000 {
			var buf [32]byte
			b := strconv.AppendFloat(buf[:0], amt/1000, 'f', 1, 64)
			value = string(append(b, 'k'))
		} else {
			value = strconv.FormatFloat(amt, 'f', 0, 64)
		}
	}
	if v.Quality != "" && !strings.Contains(value, v.Quality) {
		value = v.Quality + " " + value
	}
	return value
}

// FormatContextCapacityAmount formats a context amount for capacity popovers
// without rounding small fractional amounts to integers.
func FormatContextCapacityAmount(v Amount) string {
	if !AmountValid(v) {
		return "—"
	}
	if v.Text != "" {
		return v.Text
	}
	amt := v.Amount
	if amt == 0 {
		amt = 0
	}
	return strconv.FormatFloat(amt, 'g', -1, 64)
}

// FormatContextPercent formats v's share of window as a percentage string,
// returning "<0.1%" for positive shares below 0.05% and "—" when invalid.
func FormatContextPercent(v, window Amount) string {
	if !v.Known || !window.Known || !UsageValid(v.Amount, window.Amount) {
		return "—"
	}
	p := v.Amount / window.Amount * 100
	if p == 0 {
		p = 0
	}
	if v.Amount > 0 && p < 0.05 {
		return "<0.1%"
	}
	var buf [24]byte
	b := strconv.AppendFloat(buf[:0], p, 'f', 1, 64)
	b = append(b, '%')
	return string(b)
}

// FormatOccupancyPercent formats a context occupancy percentage, honoring
// hostPercent when known and returning unknownFallback when unknown.
func FormatOccupancyPercent(ratio float64, known bool, hostPercent, unknownFallback string) string {
	if !known || !IsFinite(ratio*100) {
		return unknownFallback
	}
	if hostPercent != "" {
		return hostPercent
	}
	p := ratio * 100
	if p == 0 {
		p = 0
	}
	var buf [24]byte
	b := strconv.AppendFloat(buf[:0], p, 'f', 1, 64)
	return string(append(b, '%'))
}

// FormatThresholdPercent formats a fraction in (0, 1] as a compact percentage
// string without a trailing ".0".
func FormatThresholdPercent(threshold float64) string {
	if !IsFinite(threshold) {
		return "0"
	}
	p := threshold * 100
	if p == 0 {
		p = 0
	}
	return strings.TrimSuffix(strconv.FormatFloat(p, 'f', 1, 64), ".0")
}

// FormatWindowPercent rounds a clamped [0, 100] quota percentage to the
// nearest tenth, breaking ties to even and omitting a trailing ".0".
func FormatWindowPercent(v float64) string {
	return formatTenths(windowTenths(v), true)
}

func windowTenths(v float64) int {
	return int(math.RoundToEven(ClampPercent(v) * 10))
}

func formatTenths(tenths int, compact bool) string {
	var buf [6]byte
	b := strconv.AppendInt(buf[:0], int64(tenths/10), 10)
	if digit := tenths % 10; !compact || digit != 0 {
		b = append(b, '.', '0'+byte(digit))
	}
	return string(append(b, '%'))
}

// FormatCenterPercent formats the compact centered percentage label inside a
// corner-badge quota pool indicator.
func FormatCenterPercent(val float64, tier HealthTier, size float32) string {
	if tier == HealthUnknown || !IsFinite(val) {
		return "—"
	}
	pct := int(math.Round(ClampPercent(val)))
	if pct >= 100 && size <= 44 {
		return "100"
	}
	var buf [24]byte
	b := strconv.AppendInt(buf[:0], int64(pct), 10)
	return string(append(b, '%'))
}

// ShortBadgeText trims whitespace and limits a short badge string to two runes.
func ShortBadgeText(badge string) string {
	s := strings.TrimSpace(badge)
	if s == "" {
		return ""
	}
	var prefix [2]rune
	n := 0
	for _, r := range s {
		if n == len(prefix) {
			return string(prefix[:])
		}
		prefix[n] = r
		n++
	}
	return s
}

// FormatCapacityBarLabel assembles the accessible label for a capacity bar.
func FormatCapacityBarLabel(label string, ratio float64, known bool, text string, textIncludesValue bool) string {
	if textIncludesValue && text != "" {
		return kernelbase.JoinMiddleDot(label, text)
	}
	pct := "—"
	if known && ratio >= 0 && ratio <= 1 {
		// Converting a percentage to a ratio and back can move a tie by
		// one ULP. Restore the midpoint only if it gives the same ratio.
		percent := ratio * 100
		if midpoint := (math.Floor(percent*10) + 0.5) / 10; midpoint/100 == ratio {
			percent = midpoint
		}
		pct = formatTenths(windowTenths(percent), false)
	} else if known && IsFinite(ratio*100) {
		var buf [24]byte
		pct = string(append(strconv.AppendFloat(buf[:0], ratio*100, 'f', 1, 64), '%'))
	}
	return kernelbase.JoinMiddleDot(label, pct, text)
}

// ComparisonLabel keeps a shared scale out of the spoken reading.
func ComparisonLabel(label, text string, value float64, known bool) string {
	if text == "" {
		text = "—"
		if known {
			if value == 0 {
				value = 0
			}
			text = strconv.FormatFloat(value, 'f', -1, 64)
		}
	}
	return kernelbase.JoinMiddleDot(label, text)
}

// ResolveReadingWidths normalizes label and value column widths for a single-line reading row.
func ResolveReadingWidths(labelWidth, valueWidth float32, compact bool) (lw, vw float32) {
	lw = labelWidth
	if !FinitePositive32(lw) {
		lw = DefaultReadingLabelWidth
	}
	vw = valueWidth
	if !FinitePositive32(vw) {
		if compact {
			vw = CompactReadingValueWidth
		} else {
			vw = DefaultReadingValueWidth
		}
	}
	return lw, vw
}

// FormatReadingValue resolves the displayed reading value and combined accessible
// text for a reading row or capacity reading, substituting "—" when unknown.
func FormatReadingValue(valueText, valueLabel string, known bool) (value, reading string) {
	value = valueText
	if !known {
		value = "—"
	}
	reading = value
	if valueLabel != "" {
		reading = valueLabel + " " + value
	}
	return value, reading
}

// CategoryReadLabel composes the accessible label for an addressable category row.
func CategoryReadLabel(name, amount, quality, share string) string {
	label := name + ", " + amount
	if quality != "" && !strings.Contains(amount, quality) {
		label += ", " + quality
	}
	if share != "" && share != "—" {
		label += ", " + share
	}
	return label
}

// JoinNonEmpty joins all non-empty parts with sep.
func JoinNonEmpty(sep string, parts ...string) string {
	var b strings.Builder
	wrote := false
	for _, s := range parts {
		if s == "" {
			continue
		}
		if wrote {
			b.WriteString(sep)
		}
		b.WriteString(s)
		wrote = true
	}
	return b.String()
}
