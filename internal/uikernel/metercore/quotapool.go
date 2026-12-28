package metercore

import (
	"math"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// DisplayMode selects whether quota detail windows plot consumed or remaining quota.
type DisplayMode uint8

const (
	// DisplayUsed plots consumed percentage (100 - Remaining) with elapsed marker at Elapsed.
	DisplayUsed DisplayMode = iota
	// DisplayRemaining plots remaining percentage (Remaining) with elapsed marker at 100 - Elapsed.
	DisplayRemaining
)

// NextDisplayMode returns the alternate display mode when toggled.
func NextDisplayMode(mode DisplayMode) DisplayMode {
	if mode == DisplayRemaining {
		return DisplayUsed
	}
	return DisplayRemaining
}

// WindowInput describes the UI-independent inputs for a single quota detail window.
type WindowInput struct {
	ID         string
	Label      string
	Remaining  float64
	Unknown    bool
	ValueText  string
	ValueLabel string
	Elapsed    *float64
	Detail     string
	Meta       string
	WarnAt     float64
	DangerAt   float64
}

// WindowProjection holds the evaluated values, inversion math, elapsed marker,
// and derived text fields for one quota detail window. HealthUnknown marks
// both Remaining and Used as zero placeholders.
type WindowProjection struct {
	Remaining            float64
	Used                 float64
	BarValue             float64
	Tier                 HealthTier
	IsRemaining          bool
	HasElapsed           bool
	ElapsedPercent       float64
	ElapsedRounded       int
	ReferenceMarker      float64
	ValueText            string
	ActivePercentText    string
	UsedPercentText      string
	RemainingPercentText string
	InlineNote           string
}

// ProjectWindow classifies health, computes used-vs-remaining inversion math,
// inverts the elapsed cycle reference marker in DisplayRemaining mode, and
// prepares host-preserving formatted strings.
func ProjectWindow(w WindowInput, parentWarnAt, parentDangerAt float64, mode DisplayMode) WindowProjection {
	warnAt, dangerAt := InheritQuotaThresholds(w.WarnAt, w.DangerAt, parentWarnAt, parentDangerAt)
	rem, tier := ClassifyHealth(w.Remaining, w.Unknown, warnAt, dangerAt)
	used := 0.0
	if tier != HealthUnknown {
		used = 100 - rem
	}
	isRemaining := mode == DisplayRemaining

	barValue := used
	if isRemaining {
		barValue = rem
	} else if tier != HealthUnknown {
		if t := rem * 10; t == math.Floor(t)+0.5 {
			barValue = (1000 - t) / 10
		}
	}

	var elapsedPct float64
	var elapsedRounded int
	var refMarker float64
	hasElapsed := w.Elapsed != nil && IsFinite(*w.Elapsed)
	if hasElapsed {
		elapsedPct = ClampPercent(*w.Elapsed)
		elapsedRounded = int(math.Round(elapsedPct))
		refMarker = elapsedPct
		if isRemaining {
			refMarker = ClampPercent(100 - elapsedPct)
		}
	}

	valText := w.ValueText
	var activeStr, usedStr, remStr string
	if tier == HealthUnknown {
		if valText == "" {
			valText = "—"
		}
	} else {
		// Derive both labels from rounded remaining quota so they add up to 100%.
		remStr = FormatWindowPercent(rem)
		usedStr = formatTenths(1000-windowTenths(rem), true)
		activeStr = usedStr
		if isRemaining {
			activeStr = remStr
		}
		if valText == "" {
			valText = activeStr
		}
	}

	inlineNote := w.Meta
	if inlineNote == "" {
		inlineNote = w.Detail
	} else if w.Detail != "" {
		inlineNote = w.Detail + " · " + w.Meta
	}

	return WindowProjection{
		Remaining:            rem,
		Used:                 used,
		BarValue:             barValue,
		Tier:                 tier,
		IsRemaining:          isRemaining,
		HasElapsed:           hasElapsed,
		ElapsedPercent:       elapsedPct,
		ElapsedRounded:       elapsedRounded,
		ReferenceMarker:      refMarker,
		ValueText:            valText,
		ActivePercentText:    activeStr,
		UsedPercentText:      usedStr,
		RemainingPercentText: remStr,
		InlineNote:           inlineNote,
	}
}

// ElapsedTickLeft computes the clamped horizontal pixel offset for the elapsed
// reference marker tooltip hitbox along a measured bar of width barWidth.
// When barWidth <= 0, usePixel is false and callers should use percentage positioning.
func ElapsedTickLeft(barWidth float32, markerPercent float64, tickWidth float32) (left float32, usePixel bool) {
	if !FinitePositive32(barWidth) || !IsFinite(markerPercent) || !IsFinite32(tickWidth) || tickWidth < 0 {
		return 0, false
	}
	clamped := ClampPercent(markerPercent)
	maxLeft := max(float32(0), barWidth-tickWidth)
	raw := barWidth*float32(clamped/100) - tickWidth/2
	return min(max(float32(0), raw), maxLeft), true
}

// OccurrenceKey distinguishes explicit IDs (with occurrence counter) from
// anonymous positional slots.
type OccurrenceKey struct {
	Explicit bool
	ID       string
	Occ      int
}

// ResolveOccurrenceKeys assigns stable OccurrenceKey entries for ids into dst,
// borrowing dst until its next reuse and clearing seen when non-nil.
// Pass the previous result at its original length to clear discarded entries.
func ResolveOccurrenceKeys(dst []OccurrenceKey, seen map[string]int, ids []string) ([]OccurrenceKey, map[string]int) {
	clearTail(dst, len(ids))
	dst = dst[:0]
	if cap(dst) < len(ids) {
		dst = make([]OccurrenceKey, 0, len(ids))
	}
	if seen == nil {
		seen = make(map[string]int, len(ids))
	} else {
		clear(seen)
	}
	for i, id := range ids {
		if id != "" {
			occ := seen[id]
			seen[id] = occ + 1
			dst = append(dst, OccurrenceKey{Explicit: true, ID: id, Occ: occ})
		} else {
			dst = append(dst, OccurrenceKey{Explicit: false, Occ: i})
		}
	}
	return dst, seen
}

// PoolIndicatorInput contains the UI-independent inputs for a compact quota pool indicator.
type PoolIndicatorInput struct {
	Primary          float64
	PrimaryUnknown   bool
	HasSecondary     bool
	Secondary        float64
	SecondaryUnknown bool
	WarnAt           float64
	DangerAt         float64
	Badge            string
	Size             float32
	CornerBadge      bool
	HidePercent      bool
}

// PoolIndicatorProjection holds the classified health, normalized target
// fractions, and typographic metrics for a compact quota pool indicator.
type PoolIndicatorProjection struct {
	PrimaryVal      float64
	PrimaryTier     HealthTier
	PrimaryTarget   float32
	SecondaryVal    float64
	SecondaryTier   HealthTier
	SecondaryTarget float32
	CenterText      string
	CenterFontSize  float32
	Badge           string
	BadgeFontSize   float32
	BadgeHeight     float32
	BadgePadH       float32
}

// ProjectPoolIndicator evaluates primary/secondary health tiers, normalized
// liquid/ring target fractions, centered percentage text, and badge dimensions.
func ProjectPoolIndicator(in PoolIndicatorInput) PoolIndicatorProjection {
	primaryVal, primaryTier := ClassifyHealth(in.Primary, in.PrimaryUnknown, in.WarnAt, in.DangerAt)
	secondaryVal, secondaryTier := ClassifyHealth(in.Secondary, in.SecondaryUnknown || !in.HasSecondary, in.WarnAt, in.DangerAt)
	if !in.HasSecondary {
		secondaryTier = HealthNormal
	}
	primaryTarget := float32(primaryVal / 100)
	if primaryTier == HealthUnknown {
		primaryTarget = 0
	}
	secondaryTarget := float32(secondaryVal / 100)
	if !in.HasSecondary || secondaryTier == HealthUnknown {
		secondaryTarget = 0
	}
	centerText := ""
	if in.CornerBadge && !in.HidePercent {
		centerText = FormatCenterPercent(primaryVal, primaryTier, in.Size)
	}
	centerFont := kernelbase.Clamp32(in.Size*0.285, 8.5, 22)
	runes := utf8.RuneCountInString(centerText)
	if runes >= 4 {
		centerFont *= 0.84
	} else if runes == 3 && in.Size <= 42 {
		centerFont *= 0.88
	}
	badge := ShortBadgeText(in.Badge)
	return PoolIndicatorProjection{
		PrimaryVal:      primaryVal,
		PrimaryTier:     primaryTier,
		PrimaryTarget:   primaryTarget,
		SecondaryVal:    secondaryVal,
		SecondaryTier:   secondaryTier,
		SecondaryTarget: secondaryTarget,
		CenterText:      centerText,
		CenterFontSize:  centerFont,
		Badge:           badge,
		BadgeFontSize:   kernelbase.Clamp32(in.Size*0.195, 6.8, 11.5),
		BadgeHeight:     kernelbase.Clamp32(in.Size*0.30, 10.5, 18.0),
		BadgePadH:       kernelbase.Clamp32(in.Size*0.085, 2.2, 5.0),
	}
}

// IndicatorTargetScale computes the interactive hover/press/selection scale factor.
func IndicatorTargetScale(interactive, disabled, reduced, pressed, hovered, focusVisible, selected bool) float32 {
	if !interactive || disabled || reduced {
		return 1
	}
	switch {
	case pressed:
		return 0.90
	case hovered || focusVisible:
		return 1.15
	case selected:
		return 1.06
	default:
		return 1
	}
}

// IndicatorZIndex determines the stacking priority for an interactive pool indicator.
func IndicatorZIndex(hovered, focusVisible, pressed, selected, disabled bool, scale float32) int {
	if disabled {
		return 0
	}
	switch {
	case hovered || focusVisible || pressed || scale > 1.02:
		return 2
	case selected:
		return 1
	default:
		return 0
	}
}
