package metercore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Rect is a rectangle in display-independent units.
type Rect = kernelbase.Rect

// ItemKind identifies the semantic role of a segment or row within a meter track.
type ItemKind uint8

const (
	// ItemCategory identifies a caller-supplied usage or context category.
	ItemCategory ItemKind = 0
	// ItemFree identifies remaining or available capacity.
	ItemFree ItemKind = 1
	// ItemUsed identifies aggregate observed usage.
	ItemUsed ItemKind = 2
	// ItemReserve identifies explicitly reserved capacity.
	ItemReserve ItemKind = 3
	// ItemUnknown identifies unmeasured or unclassified capacity cells.
	ItemUnknown ItemKind = 4
)

// ItemKey uniquely identifies a track segment, legend item, or grid cell.
// Fallback is a one-based position for display-only items with missing or
// duplicate IDs.
type ItemKey struct {
	ID       string
	Kind     ItemKind
	Fallback int
}

// TrackItem describes one projected segment along a capacity or context track.
// ColorSlot is the deterministic palette index for category items (-1 when not
// applicable); SourceIndex references the caller's original segment/category
// slice (-1 for synthetic items such as aggregate used, free, or reserve).
type TrackItem struct {
	Key         ItemKey
	Label       string
	Value       float64
	AmountLabel string
	ColorSlot   int
	SourceIndex int
}

// InspectionState tracks pinned and keyboard-focused segment inspection
// independently of rendering elements.
type InspectionState struct {
	pinned        ItemKey
	lastFocus     ItemKey
	hasPinned     bool
	hadFocus      bool
	suppressFocus bool
}

// Reset clears pinned and focus tracking state.
func (s *InspectionState) Reset() {
	*s = InspectionState{}
}

// HasPinned reports whether a segment is currently pinned.
func (s *InspectionState) HasPinned() bool {
	return s.hasPinned
}

// pinnedItem returns the currently pinned item key and true, or the zero key and false.
func (s *InspectionState) pinnedItem() (ItemKey, bool) {
	return s.pinned, s.hasPinned
}

// IsPinned reports whether key is currently pinned.
func (s *InspectionState) IsPinned(key ItemKey) bool {
	return s.hasPinned && s.pinned == key
}

// ClearPinned clears any pinned segment and suppresses focus highlighting on
// the currently focused item until focus moves.
func (s *InspectionState) ClearPinned() {
	s.hasPinned = false
	s.suppressFocus = true
}

// Reconcile drops the pinned item if it is no longer present in items.
func (s *InspectionState) Reconcile(items []TrackItem) {
	if !s.hasPinned {
		return
	}
	for i := range items {
		if items[i].Key == s.pinned {
			return
		}
	}
	s.hasPinned = false
}

// Toggle pins key or unpins it if it is already pinned.
func (s *InspectionState) Toggle(key ItemKey) {
	if s.hasPinned && s.pinned == key {
		s.hasPinned = false
		return
	}
	s.pinned = key
	s.hasPinned = true
}

// Active resolves the currently highlighted item index from pointer hover,
// keyboard focus, and pinned state, returning -1 when no item is active.
func (s *InspectionState) Active(items []TrackItem, hovered, focused int) int {
	n := len(items)
	if hovered < 0 || hovered >= n {
		hovered = -1
	}
	if focused < 0 || focused >= n {
		focused = -1
	}
	if focused < 0 {
		s.hadFocus = false
		s.suppressFocus = false
	} else {
		if !s.hadFocus || s.lastFocus != items[focused].Key {
			s.suppressFocus = false
		}
		s.lastFocus = items[focused].Key
		s.hadFocus = true
	}
	if hovered >= 0 {
		return hovered
	}
	if focused >= 0 && !s.suppressFocus {
		return focused
	}
	if s.hasPinned {
		for i := range items {
			if items[i].Key == s.pinned {
				return i
			}
		}
	}
	return -1
}

// CapacityBarGeometry describes the track, outer marker lane, and reference
// mark heights in DIPs.
type CapacityBarGeometry struct {
	Track, Lane, Mark float32
}

// TrackRadius clamps the corner radius so it never exceeds half the track height.
func TrackRadius(height, controlRadius float32) float32 {
	if !FinitePositive32(height) {
		return 0
	}
	if !FinitePositive32(controlRadius) {
		return 0
	}
	return min(controlRadius, height/2)
}

// MarkHeight computes the projecting reference mark height for a track height.
func MarkHeight(height float32) float32 {
	if !FinitePositive32(height) {
		return 0
	}
	const overhang float32 = 4
	return height + 2*min(overhang, height/2)
}

// BarGeometry returns the track, lane, and reference mark heights for compact
// or regular capacity bars.
func BarGeometry(compact bool, compactTrack, regularTrack float32) CapacityBarGeometry {
	if compact {
		return CapacityBarGeometry{
			Track: compactTrack,
			Lane:  14,
			Mark:  MarkHeight(compactTrack),
		}
	}
	return CapacityBarGeometry{
		Track: regularTrack,
		Lane:  28,
		Mark:  MarkHeight(regularTrack),
	}
}

// ComputeReferenceMark calculates pixel-snapped cutout and indicator rectangles
// for a reference marker along rail at normalized share in [0, 1].
func ComputeReferenceMark(rail Rect, share float64, markHeight, scale float32) (cutout, mark Rect, ok bool) {
	if !FinitePositive32(rail.W) || !IsFinite32(rail.X) || !IsFinite32(rail.Y) || !IsFinite32(rail.H) || !IsFinite(share) || !FinitePositive32(markHeight) {
		return Rect{}, Rect{}, false
	}
	if !FinitePositive32(scale) {
		scale = 1
	}
	clampedShare := Clamp01(share)
	px := max(float32(1), float32(math.Round(float64(scale)))) / scale
	stroke := min(rail.W, px)
	gap := px
	x := float32(math.Round(float64((rail.X+rail.W*float32(clampedShare)-stroke/2)*scale))) / scale
	x = max(rail.X, min(rail.X+rail.W-stroke, x))
	left := max(rail.X, x-gap)
	right := min(rail.X+rail.W, x+stroke+gap)
	cutout = Rect{X: left, Y: rail.Y, W: right - left, H: rail.H}
	mark = Rect{X: x, Y: rail.Y + (rail.H-markHeight)/2, W: stroke, H: markHeight}
	return cutout, mark, true
}

// TrackSegmentLayout describes the proportional layout and trailing remainder
// of one track segment.
type TrackSegmentLayout struct {
	WidthPercent           float32
	UnclaimedBeforePercent float32
	Actionable             bool
	RestAfter              float64
}

// ProjectTrackLayout computes proportional segment widths, reserve leading gaps,
// actionability, and trailing remainder into dst without allocating when dst
// has sufficient capacity. It always emits len(items) entries, filling zeros
// when denominator is non-positive or non-finite.
func ProjectTrackLayout(dst []TrackSegmentLayout, items []TrackItem, denominator float64, watchWidth, railHasWidth bool) []TrackSegmentLayout {
	dst = dst[:0]
	if len(items) == 0 {
		return dst
	}
	if cap(dst) < len(items) {
		dst = make([]TrackSegmentLayout, 0, len(items))
	}
	if !FinitePositive(denominator) {
		for range items {
			dst = append(dst, TrackSegmentLayout{})
		}
		return dst
	}
	end := 0.0
	for i := range items {
		item := items[i]
		val := item.Value
		if !IsFinite(val) || val < 0 {
			val = 0
		}
		end += val
		var unclaimed float32
		if item.Key.Kind == ItemReserve && end < denominator {
			unclaimed = float32((denominator - end) / denominator * 100)
		}
		width := float32(val / denominator * 100)
		actionable := val > 0 && (!watchWidth || railHasWidth && width > 0)
		rest := math.Max(0, denominator-end)
		if item.Key.Kind == ItemReserve {
			rest = 0
		}
		dst = append(dst, TrackSegmentLayout{
			WidthPercent:           width,
			UnclaimedBeforePercent: unclaimed,
			Actionable:             actionable,
			RestAfter:              rest,
		})
	}
	return dst
}

// ResolveSegmentBox snaps one segment span to physical device pixels and trims
// separating gutters without erasing narrow segments. It returns the painted
// box, whether the following neighbor must supply a leading gutter, and whether
// the box has positive width.
func ResolveSegmentBox(rail, span Rect, amount, rest float64, gapDIP, scale float32, needsLeadingGap bool) (box Rect, nextLeadingGap bool, visible bool) {
	if !FinitePositive(amount) || !FinitePositive32(span.W) || !IsFinite32(span.X) || !IsFinite32(rail.Y) || !IsFinite32(rail.H) {
		return Rect{}, needsLeadingGap, false
	}
	if !FinitePositive32(scale) {
		scale = 1
	}
	if !IsFinite32(gapDIP) || gapDIP < 0 {
		gapDIP = 0
	}
	x0 := float32(math.Round(float64(span.X * scale)))
	x1 := float32(math.Round(float64((span.X + span.W) * scale)))
	width := x1 - x0
	if width <= 0 {
		return Rect{}, needsLeadingGap, false
	}
	gap := max(float32(1), float32(math.Round(float64(gapDIP*scale))))
	var left, right float32
	// A narrow span keeps its visible pixel. Its following neighbor supplies
	// the gutter instead of erasing it and widening the hole.
	if needsLeadingGap && width > gap {
		left = gap
	}
	if FinitePositive(rest) && width-left > gap {
		right = gap
	}
	nextLeadingGap = FinitePositive(rest) && right == 0
	y0 := float32(math.Round(float64(rail.Y * scale)))
	y1 := float32(math.Round(float64((rail.Y + rail.H) * scale)))
	box = Rect{
		X: (x0 + left) / scale,
		Y: y0 / scale,
		W: (width - left - right) / scale,
		H: (y1 - y0) / scale,
	}
	return box, nextLeadingGap, box.W > 0
}

// reserveHatchLines computes diagonal hatch segments inside r, reusing dst.
func reserveHatchLines(dst [][2][2]float32, r Rect) [][2][2]float32 {
	dst = dst[:0]
	if !IsFinite32(r.X) || !IsFinite32(r.Y) || !FinitePositive32(r.W) || !FinitePositive32(r.H) {
		return dst
	}
	left, right, top, bottom := r.X+1, r.X+r.W-1, r.Y+1, r.Y+r.H-1
	height := bottom - top
	if height <= 0 || right <= left {
		return dst
	}
	for x := left - height; x < right; x += 5 {
		from, to := max(float32(0), left-x), min(height, right-x)
		if to > from {
			dst = append(dst, [2][2]float32{{x + from, bottom - from}, {x + to, bottom - to}})
		}
	}
	return dst
}

// UsageSegmentInput is the UI-independent input for one UsageMeter segment.
type UsageSegmentInput struct {
	ID, Label string
	Value     float64
}

// UsageSegmentValidation reports whether usage segments have valid IDs and
// reconcile with the observed total.
type UsageSegmentValidation struct {
	Sum        float64
	Aligned    bool
	IDsValid   bool
	Comparable bool
}

// ValidateUsageSegments checks segment values, sum reconciliation against used,
// and ID uniqueness. When seen is non-nil it is cleared and reused to avoid
// heap allocations.
func ValidateUsageSegments(segments []UsageSegmentInput, used float64, seen map[string]struct{}) UsageSegmentValidation {
	if !IsFinite(used) || used < 0 {
		return UsageSegmentValidation{}
	}
	sum := 0.0
	valuesValid := true
	for i := range segments {
		v := segments[i].Value
		if !IsFinite(v) || v < 0 {
			valuesValid = false
			break
		}
		sum += v
	}
	aligned := valuesValid && IsFinite(sum) && math.Abs(sum-used) <= RelativeTolerance*used

	idsValid := true
	if len(segments) > 0 {
		if seen == nil {
			seen = make(map[string]struct{}, len(segments))
		} else {
			clear(seen)
		}
		for i := range segments {
			id := segments[i].ID
			if id == "" {
				idsValid = false
				break
			}
			if _, dup := seen[id]; dup {
				idsValid = false
				break
			}
			seen[id] = struct{}{}
		}
	}
	return UsageSegmentValidation{
		Sum:        sum,
		Aligned:    aligned,
		IDsValid:   idsValid,
		Comparable: aligned && idsValid,
	}
}

// UsageDenominator computes the track scale denominator for a usage meter.
func UsageDenominator(used, limit, segmentSum float64, comparable bool) float64 {
	denominator := math.Max(limit, used)
	if comparable {
		denominator = math.Max(denominator, segmentSum)
	}
	return denominator
}

// UsageMeterPlan holds the complete headless projection for UsageMeter.
type UsageMeterPlan struct {
	Classification UsageClassification
	Validation     UsageSegmentValidation
	Denominator    float64
	Items          []TrackItem
}

// PlanUsageMeter validates used/limit/segments and builds track items into dst.
// usedLabel and freeLabel supply localized labels for synthetic aggregate items.
// seen is an optional reusable scratch map for segment ID validation.
func PlanUsageMeter(dst []TrackItem, seen map[string]struct{}, used, limit, warnAt float64, unknown bool, segments []UsageSegmentInput, usedLabel, freeLabel string) UsageMeterPlan {
	cls := ClassifyUsage(used, limit, warnAt, unknown)
	if !cls.Valid {
		return UsageMeterPlan{Classification: cls, Items: dst[:0]}
	}
	val := ValidateUsageSegments(segments, used, seen)
	denom := UsageDenominator(used, limit, val.Sum, val.Comparable)

	need := 2
	if len(segments) > 0 && val.Comparable {
		need = len(segments) + 1
	}
	items := dst[:0]
	if cap(items) < need {
		items = make([]TrackItem, 0, need)
	}
	if len(segments) > 0 && val.Comparable {
		for i := range segments {
			items = append(items, TrackItem{
				Key:         ItemKey{ID: segments[i].ID, Kind: ItemCategory},
				Label:       segments[i].Label,
				Value:       segments[i].Value,
				ColorSlot:   i,
				SourceIndex: i,
			})
		}
	} else {
		items = append(items, TrackItem{
			Key:         ItemKey{Kind: ItemUsed},
			Label:       usedLabel,
			Value:       used,
			ColorSlot:   -1,
			SourceIndex: -1,
		})
	}
	items = append(items, TrackItem{
		Key:         ItemKey{Kind: ItemFree},
		Label:       freeLabel,
		Value:       math.Max(0, limit-used),
		ColorSlot:   -1,
		SourceIndex: -1,
	})
	return UsageMeterPlan{
		Classification: cls,
		Validation:     val,
		Denominator:    denom,
		Items:          items,
	}
}
