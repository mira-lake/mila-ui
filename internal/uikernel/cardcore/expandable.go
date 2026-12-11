package cardcore

import "math"

// IsValidWidth reports whether v is a strictly positive, finite DIP dimension.
func IsValidWidth(v float32) bool {
	return v > 0 && !math.IsInf(float64(v), 0) && !math.IsNaN(float64(v))
}

// CeilNonNegWidth returns ceil(v) for positive finite widths and 0 otherwise.
func CeilNonNegWidth(v float32) float32 {
	if !IsValidWidth(v) {
		return 0
	}
	c := float32(math.Ceil(float64(v)))
	if math.IsInf(float64(c), 0) || math.IsNaN(float64(c)) {
		return math.MaxFloat32
	}
	return c
}

func clamp01(t float32) float32 {
	if math.IsNaN(float64(t)) || t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t
}

func sanitizeNonNegFinite(v float32) float32 {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v <= 0 {
		return 0
	}
	return v
}

func sanitizeFinite(v float32) (float32, bool) {
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return 0, false
	}
	return v, true
}

// ExpandableInput holds the pure domain options that govern ExpandableCard
// sizing, header height, disclosure availability, and arrow placement.
type ExpandableInput struct {
	Flat              bool
	HasExpanded       bool
	Expanded          bool
	HasContent        bool
	HasDescription    bool
	LeadingDisclosure bool
	Width             float32
	ExpandedWidth     float32
}

// ExpandablePlan describes the resolved sizing and disclosure structure for an
// ExpandableCard frame.
type ExpandablePlan struct {
	TargetWidth     float32
	ApplyWidth      bool
	AnimateWidth    bool
	Disclosable     bool
	Closed          bool
	HeaderMinHeight float32
	ReducedProgress float32
	LeadingArrow    bool
	TrailingArrow   bool
}

// PlanExpandable computes ExpandableCard width resolution, transition
// eligibility, header minimum height, disclosure flags, and arrow placement.
func PlanExpandable(in ExpandableInput) ExpandablePlan {
	width := in.Width
	if !in.Flat && in.HasExpanded && in.Expanded && IsValidWidth(in.ExpandedWidth) {
		width = in.ExpandedWidth
	}
	applyWidth := IsValidWidth(width)
	if !applyWidth {
		width = 0
	}
	animateWidth := !in.Flat && IsValidWidth(in.Width) && IsValidWidth(in.ExpandedWidth) && in.ExpandedWidth != in.Width
	disclosable := in.HasExpanded && in.HasContent
	closed := disclosable && !in.Expanded
	height := float32(40)
	if in.Flat {
		height = 32
	}
	if in.HasDescription {
		height += 20
	}
	reducedProgress := float32(1)
	if disclosable && !in.Expanded {
		reducedProgress = 0
	}
	return ExpandablePlan{
		TargetWidth:     width,
		ApplyWidth:      applyWidth,
		AnimateWidth:    animateWidth,
		Disclosable:     disclosable,
		Closed:          closed,
		HeaderMinHeight: height,
		ReducedProgress: reducedProgress,
		LeadingArrow:    in.Flat && in.LeadingDisclosure,
		TrailingArrow:   !in.Flat || !in.LeadingDisclosure,
	}
}

// ExpandableDetailFrame holds the computed visibility, clipped height, and
// inner opacity for an ExpandableCard details container.
type ExpandableDetailFrame struct {
	HideDetails     bool
	ApplyClipHeight bool
	ClipHeight      float32
	InnerOpacity    float32
}

// ResolveExpandableDetail computes details visibility, clip height, and inner
// fade opacity from disclosure progress and measured inner layout height.
func ResolveExpandableDetail(hasContent, closed bool, progress, innerHeight float32) ExpandableDetailFrame {
	p := clamp01(progress)
	hide := !hasContent || (closed && p == 0)
	applyClip := p < 1
	var clipH float32
	if applyClip {
		h := sanitizeNonNegFinite(innerHeight)
		clipH = p * h
		if math.IsNaN(float64(clipH)) || math.IsInf(float64(clipH), 0) || clipH < 0 {
			clipH = 0
		}
	}
	opacity := clamp01((p - .2) / .8)
	return ExpandableDetailFrame{
		HideDetails:     hide,
		ApplyClipHeight: applyClip,
		ClipHeight:      clipH,
		InnerOpacity:    opacity,
	}
}

// ExpandableChevron returns whether the chevron uses a left-pointing base glyph
// (flat RTL sections) and its clockwise rotation in degrees.
func ExpandableChevron(flat, rtl bool, progress float32) (useLeftGlyph bool, rotation float32) {
	p := clamp01(progress)
	if flat && rtl {
		return true, -90 * p
	}
	return false, 90 * p
}

// DisclosureActions holds live-validated disclosure state for deferred click
// and Escape shortcut handlers so stale closures never mutate retired or
// disabled targets.
type DisclosureActions struct {
	expanded    *bool
	disclosable bool
	unavailable bool
}

// Refresh updates the live disclosure target and availability from the latest
// completed build pass, clearing any retired pointer immediately when
// disclosure is unavailable.
func (a *DisclosureActions) Refresh(expanded *bool, disclosable, unavailable bool) {
	a.disclosable = disclosable
	a.unavailable = unavailable
	if disclosable && !unavailable && expanded != nil {
		a.expanded = expanded
	} else {
		a.expanded = nil
	}
}

// Toggle flips the live expanded flag when disclosure is still eligible.
func (a *DisclosureActions) Toggle() bool {
	if a == nil || !a.disclosable || a.unavailable || a.expanded == nil {
		return false
	}
	*a.expanded = !*a.expanded
	return true
}

// CloseEscape closes the live disclosure when it is still eligible and open.
func (a *DisclosureActions) CloseEscape() bool {
	if a == nil || !a.disclosable || a.unavailable || a.expanded == nil || !*a.expanded {
		return false
	}
	*a.expanded = false
	return true
}

// RecapShouldAutoOpen reports whether a conversation recap should open
// automatically on its first successful result with available detail.
func RecapShouldAutoOpen(revealed, succeeded, busy, failed, hasDetail bool) bool {
	return !revealed && succeeded && !busy && !failed && hasDetail
}
