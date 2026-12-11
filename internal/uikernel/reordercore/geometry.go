package reordercore

import (
	"math"
	"time"
)

// AutoScrollConfig configures edge auto-scroll behavior during an active
// pointer drag inside a scrollable viewport.
type AutoScrollConfig struct {
	EdgeZone    float32
	Overshoot   float32
	HorizMargin float32
	MinSpeed    float32
	MaxSpeed    float32
	InitDT      time.Duration
	MinDT       time.Duration
	MaxDT       time.Duration
}

// DefaultAutoScrollConfig returns the default edge auto-scroll geometry and
// velocity parameters. Callers may supply InitDT and MaxDT from their frame
// cadence constants.
func DefaultAutoScrollConfig(initDT, maxDT time.Duration) AutoScrollConfig {
	if initDT <= 0 {
		initDT = 16 * time.Millisecond
	}
	if maxDT <= 0 {
		maxDT = 40 * time.Millisecond
	}
	return AutoScrollConfig{
		EdgeZone:    44,
		Overshoot:   96,
		HorizMargin: 48,
		MinSpeed:    90,
		MaxSpeed:    420,
		InitDT:      initDT,
		MinDT:       initDT / 4,
		MaxDT:       maxDT,
	}
}

// AutoScrollInput supplies one frame's viewport, list bounds, current scroll
// offset, pointer coordinates relative to list, and clock timestamp.
type AutoScrollInput struct {
	Viewport      Rect
	ListBounds    Rect
	ScrollY       float32
	MaxScrollY    float32
	PointerLocalX float32
	PointerLocalY float32
	Now           time.Time
}

// AutoScrollResult reports the next scroll offset and scheduling request from
// StepAutoScroll.
type AutoScrollResult struct {
	NextScrollY float32
	Scrolled    bool
	Wait        time.Duration
	Schedule    bool
}

// StepAutoScroll computes vertical edge auto-scroll velocity and clamping for
// one drag frame, updating lastTick in place. It returns Schedule=false and
// resets lastTick when outside the scroll zone, at scroll boundaries, or on
// non-finite input so idle frames never spin.
func StepAutoScroll(lastTick *time.Time, in AutoScrollInput, cfg AutoScrollConfig) AutoScrollResult {
	reset := func() AutoScrollResult {
		if lastTick != nil {
			*lastTick = time.Time{}
		}
		return AutoScrollResult{NextScrollY: finiteOrZero(in.ScrollY)}
	}
	if !isFiniteRect(in.Viewport) || !isFiniteRect(in.ListBounds) ||
		!isFinite32(in.ScrollY) || !isFinite32(in.MaxScrollY) ||
		!isFinite32(in.PointerLocalX) || !isFinite32(in.PointerLocalY) {
		return reset()
	}
	if !isFinite32(cfg.EdgeZone) || !isFinite32(cfg.Overshoot) || !isFinite32(cfg.HorizMargin) ||
		!isFinite32(cfg.MinSpeed) || !isFinite32(cfg.MaxSpeed) || cfg.InitDT <= 0 {
		return reset()
	}

	vp := in.Viewport
	lb := in.ListBounds
	maxScroll := in.MaxScrollY
	if maxScroll <= 0 && lb.H > vp.H {
		maxScroll = lb.H - vp.H
	}
	if vp.H <= 0 || maxScroll <= 0 || !isFinite32(maxScroll) {
		return reset()
	}

	winPtrX := lb.X + in.PointerLocalX
	winPtrY := lb.Y + in.PointerLocalY
	if !isFinite32(winPtrX) || !isFinite32(winPtrY) {
		return reset()
	}
	if winPtrX < vp.X-cfg.HorizMargin || winPtrX > vp.X+vp.W+cfg.HorizMargin ||
		winPtrY < vp.Y-cfg.Overshoot || winPtrY > vp.Y+vp.H+cfg.Overshoot {
		return reset()
	}

	zone := min(cfg.EdgeZone, vp.H*.26)
	if !isFinite32(zone) || zone <= 0 {
		return reset()
	}

	speed := float32(0)
	if winPtrY < vp.Y+zone {
		ratio := min(float32(1), max(float32(0), (vp.Y+zone-winPtrY)/zone))
		speed = -(cfg.MinSpeed + (cfg.MaxSpeed-cfg.MinSpeed)*ratio)
	} else if winPtrY > vp.Y+vp.H-zone {
		ratio := min(float32(1), max(float32(0), (winPtrY-(vp.Y+vp.H-zone))/zone))
		speed = cfg.MinSpeed + (cfg.MaxSpeed-cfg.MinSpeed)*ratio
	}
	if !isFinite32(speed) || speed == 0 {
		return reset()
	}
	if (speed < 0 && in.ScrollY <= .05) || (speed > 0 && in.ScrollY >= maxScroll-.05) {
		return reset()
	}

	dt := cfg.InitDT
	if lastTick != nil && !lastTick.IsZero() {
		elapsed := in.Now.Sub(*lastTick)
		if elapsed < cfg.MinDT {
			return AutoScrollResult{
				NextScrollY: in.ScrollY,
				Wait:        cfg.InitDT - elapsed,
				Schedule:    true,
			}
		}
		maxDT := cfg.MaxDT
		if maxDT <= 0 {
			maxDT = cfg.InitDT
		}
		dt = min(maxDT, elapsed)
	}

	delta := speed * float32(dt.Seconds())
	if !isFinite32(delta) {
		return reset()
	}
	nextY := max(float32(0), min(maxScroll, in.ScrollY+delta))
	if !isFinite32(nextY) || abs32(nextY-in.ScrollY) < .05 {
		return reset()
	}
	if lastTick != nil {
		*lastTick = in.Now
	}
	return AutoScrollResult{
		NextScrollY: nextY,
		Scrolled:    true,
		Wait:        cfg.InitDT,
		Schedule:    true,
	}
}

// RowVisualTop returns rowBounds.Y relative to listBounds.Y, or fallback when
// either rectangle is non-finite or unmeasured.
func RowVisualTop(listBounds, rowBounds Rect, fallback float32) float32 {
	if !isFiniteRect(listBounds) || !isFiniteRect(rowBounds) || listBounds.W <= 0 || rowBounds.H <= 0 {
		return finiteOrZero(fallback)
	}
	top := rowBounds.Y - listBounds.Y
	if !isFinite32(top) {
		return finiteOrZero(fallback)
	}
	return top
}

// CaptureRowVisualYs captures each measured row's painted Y relative to
// listBounds.Y into a fresh or cleared map, ignoring non-finite or zero-height
// bounds.
func CaptureRowVisualYs(listBounds Rect, count int, itemID func(int) string, rowBounds func(int) Rect) map[string]float32 {
	if !isFiniteRect(listBounds) || listBounds.W <= 0 || count <= 0 || itemID == nil || rowBounds == nil {
		return nil
	}
	out := make(map[string]float32, count)
	for i := range count {
		b := rowBounds(i)
		if !isFiniteRect(b) || b.H <= 0 {
			continue
		}
		y := b.Y - listBounds.Y
		if !isFinite32(y) {
			continue
		}
		out[itemID(i)] = y
	}
	return out
}

// CaptureRowSlots measures resting vertical row slots into dst (reusing its
// capacity for zero allocations on steady-state frames). When preserveExisting
// is true and len(dst) == count, rows whose current bounds are unmeasured keep
// their prior measured size; otherwise every row must have positive finite
// bounds or dst[:0] is returned.
func CaptureRowSlots(
	dst []RowSlot,
	preserveExisting bool,
	listBounds Rect,
	count int,
	itemID func(int) string,
	rowBounds func(int) Rect,
	topPad, gap float32,
) []RowSlot {
	if count <= 0 || itemID == nil || rowBounds == nil {
		clear(dst)
		return dst[:0]
	}
	if !isFiniteRect(listBounds) || listBounds.W <= 0 {
		if preserveExisting {
			return dst
		}
		clear(dst)
		return dst[:0]
	}
	topPad = finiteOrZero(topPad)
	gap = finiteOrZero(gap)

	if !preserveExisting || len(dst) != count {
		if cap(dst) < count {
			dst = make([]RowSlot, count)
		} else {
			dst = dst[:count]
			clear(dst)
		}
	}

	cursor := topPad
	for i := range count {
		b := rowBounds(i)
		if isFiniteRect(b) && b.W > 0 && b.H > 0 {
			relX := b.X - listBounds.X
			if !isFinite32(relX) {
				clear(dst)
				return dst[:0]
			}
			dst[i] = RowSlot{ID: itemID(i), X: relX, W: b.W, H: b.H}
		} else if !isFinite32(dst[i].H) || dst[i].H <= 0 {
			clear(dst)
			return dst[:0]
		}
		dst[i].Y = cursor
		cursor += dst[i].H + gap
		if !isFinite32(cursor) {
			clear(dst)
			return dst[:0]
		}
	}
	return dst
}

// RecordSlotOrdinals writes each non-header slot's current 1-based ordinal
// into slots in place.
func RecordSlotOrdinals(slots []RowSlot, isHeader func(int) bool, ordinalAt func(int) int) {
	for i := range slots {
		if isHeader != nil && isHeader(i) {
			continue
		}
		ord := i + 1
		if ordinalAt != nil {
			ord = ordinalAt(i)
		}
		slots[i].Ordinal = ord
	}
}

// RowSlotsSpan returns the minimum top Y and maximum bottom Y across slots,
// skipping non-finite entries and clamping negative heights to zero.
func RowSlotsSpan(slots []RowSlot) (minY, maxBottom float32) {
	found := false
	for _, s := range slots {
		if !isFinite32(s.Y) {
			continue
		}
		h := s.H
		if !isFinite32(h) || h < 0 {
			h = 0
		}
		bot := s.Y + h
		if !isFinite32(bot) {
			continue
		}
		if !found {
			minY, maxBottom, found = s.Y, bot, true
			continue
		}
		minY = min(minY, s.Y)
		maxBottom = max(maxBottom, bot)
	}
	return minY, maxBottom
}

// SlotLandingY returns the leading Y coordinate of the moving item from index
// from when placed in slot to. Out-of-range or non-finite inputs return 0.
func SlotLandingY(slots []RowSlot, from, to int) float32 {
	if from < 0 || from >= len(slots) || to < 0 || to >= len(slots) {
		return 0
	}
	start := slots[to].Y
	if !isFinite32(start) {
		return 0
	}
	if to > from {
		extent := slots[to].H
		if !isFinite32(extent) || extent < 0 {
			extent = 0
		}
		movingExtent := slots[from].H
		if !isFinite32(movingExtent) || movingExtent < 0 {
			movingExtent = 0
		}
		res := start + extent - movingExtent
		if !isFinite32(res) {
			return start
		}
		return res
	}
	return start
}

// NearestLandingSlotY picks the closest landing slot index in slots for
// dragTop, applying slight hysteresis (min(5, h*0.12) DIP) around currentTo
// to prevent boundary chatter. Non-finite dragTop values resolve safely.
func NearestLandingSlotY(slots []RowSlot, from, currentTo int, dragTop float32) int {
	if len(slots) == 0 || from < 0 || from >= len(slots) {
		return from
	}
	if math.IsNaN(float64(dragTop)) {
		return from
	}
	if math.IsInf(float64(dragTop), -1) {
		best, bestY := from, SlotLandingY(slots, from, from)
		for cand := range slots {
			if y := SlotLandingY(slots, from, cand); y < bestY {
				best, bestY = cand, y
			}
		}
		return best
	}
	if math.IsInf(float64(dragTop), 1) {
		best, bestY := from, SlotLandingY(slots, from, from)
		for cand := range slots {
			if y := SlotLandingY(slots, from, cand); y > bestY {
				best, bestY = cand, y
			}
		}
		return best
	}

	nearest := from
	nearestDist := abs32(dragTop - SlotLandingY(slots, from, from))
	for cand := range slots {
		if d := abs32(dragTop - SlotLandingY(slots, from, cand)); d < nearestDist {
			nearest, nearestDist = cand, d
		}
	}
	if currentTo >= 0 && currentTo < len(slots) && currentTo != nearest {
		curDist := abs32(dragTop - SlotLandingY(slots, from, currentTo))
		h := slots[currentTo].H
		if !isFinite32(h) || h < 0 {
			h = 0
		}
		hysteresis := min(float32(5), h*.12)
		if nearestDist+hysteresis >= curDist {
			return currentTo
		}
	}
	return nearest
}

// AllowedLandingSlot resolves the raw landing slot for y, optionally normalizes
// it (e.g., for grouped headers), and validates it against allow. When allow
// rejects rawTarget, target falls back to from with disallowed=true.
func AllowedLandingSlot(
	slots []RowSlot,
	from, currentTo int,
	y float32,
	normalize func(from, rawSlot int) int,
	allow func(from, to int) bool,
) (target, rawTarget int, disallowed bool) {
	rawTarget = NearestLandingSlotY(slots, from, currentTo, y)
	if normalize != nil {
		rawTarget = normalize(from, rawTarget)
	}
	if rawTarget < 0 || rawTarget >= len(slots) {
		rawTarget = from
	}
	if allow != nil && rawTarget != from && !allow(from, rawTarget) {
		return from, rawTarget, true
	}
	return rawTarget, rawTarget, false
}

// NeighborShift returns the vertical displacement in DIP for row i when an item
// moves from from to to with stride step. Non-finite step returns 0.
func NeighborShift(i, from, to int, step float32) float32 {
	if !isFinite32(step) {
		return 0
	}
	if to > from && i > from && i <= to {
		return -step
	}
	if to < from && i >= to && i < from {
		return step
	}
	return 0
}

// ClampDragVisualY clamps a dragged row's visual top Y to the list span with
// a 4-DIP rubber-band allowance, normalizing non-finite coordinates safely.
func ClampDragVisualY(slots []RowSlot, from int, pointerY, grabOffsetY float32) float32 {
	if from < 0 || from >= len(slots) {
		return 0
	}
	minY, maxBottom := RowSlotsSpan(slots)
	h := slots[from].H
	if !isFinite32(h) || h < 0 {
		h = 0
	}
	lo := minY - 4
	hi := maxBottom - h + 4
	if hi < lo {
		hi = lo
	}
	fallback := slots[from].Y
	if !isFinite32(fallback) {
		fallback = lo
	} else {
		fallback = max(lo, min(fallback, hi))
	}
	if math.IsNaN(float64(pointerY)) || math.IsNaN(float64(grabOffsetY)) {
		return fallback
	}
	if math.IsInf(float64(pointerY), -1) {
		return lo
	}
	if math.IsInf(float64(pointerY), 1) {
		return hi
	}
	if !isFinite32(grabOffsetY) {
		return fallback
	}
	raw := pointerY - grabOffsetY
	if !isFinite32(raw) {
		if math.IsInf(float64(raw), -1) {
			return lo
		}
		if math.IsInf(float64(raw), 1) {
			return hi
		}
		return fallback
	}
	return max(lo, min(raw, hi))
}

// ComputeGrabOffsetY computes the vertical grab offset within a row clamped to
// [4, max(4, slotHeight-4)], guarding non-finite inputs and tiny heights.
func ComputeGrabOffsetY(pointerY, rawDY, visualTop, slotHeight float32) float32 {
	h := slotHeight
	if !isFinite32(h) || h < 0 {
		h = 0
	}
	hi := max(float32(4), h-4)
	if !isFinite32(pointerY) || !isFinite32(rawDY) || !isFinite32(visualTop) {
		return max(float32(4), min(h*.5, hi))
	}
	grab := (pointerY - rawDY) - visualTop
	if !isFinite32(grab) {
		return max(float32(4), min(h*.5, hi))
	}
	return max(float32(4), min(grab, hi))
}

// ScrollEdgeFade computes the top and bottom scroll overflow fade alphas and
// fade band height in DIP for a bounded list viewport.
func ScrollEdgeFade(viewport, listBounds Rect) (topAlpha, bottomAlpha, fadeH float32, show bool) {
	if !isFiniteRect(viewport) || !isFiniteRect(listBounds) ||
		viewport.W <= 0 || viewport.H <= 0 || listBounds.H <= viewport.H+1 {
		return 0, 0, 0, false
	}
	fadeH = min(float32(16), viewport.H*.14)
	if overTop := viewport.Y - listBounds.Y; overTop > 1 {
		topAlpha = min(float32(1), overTop/12)
	}
	if overBottom := (listBounds.Y + listBounds.H) - (viewport.Y + viewport.H); overBottom > 1 {
		bottomAlpha = min(float32(1), overBottom/12)
	}
	return topAlpha, bottomAlpha, fadeH, topAlpha > 0 || bottomAlpha > 0
}
