package reordercore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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
		return AutoScrollResult{NextScrollY: kernelbase.FiniteOrZero32(in.ScrollY)}
	}
	if !kernelbase.IsFiniteRect(in.Viewport) || !kernelbase.IsFiniteRect(in.ListBounds) ||
		!kernelbase.IsFinite32(in.ScrollY) || !kernelbase.IsFinite32(in.MaxScrollY) ||
		!kernelbase.IsFinite32(in.PointerLocalX) || !kernelbase.IsFinite32(in.PointerLocalY) {
		return reset()
	}
	if !kernelbase.IsFinite32(cfg.EdgeZone) || !kernelbase.IsFinite32(cfg.Overshoot) || !kernelbase.IsFinite32(cfg.HorizMargin) ||
		!kernelbase.IsFinite32(cfg.MinSpeed) || !kernelbase.IsFinite32(cfg.MaxSpeed) || cfg.InitDT <= 0 {
		return reset()
	}

	vp := in.Viewport
	lb := in.ListBounds
	maxScroll := in.MaxScrollY
	if maxScroll <= 0 && lb.H > vp.H {
		maxScroll = lb.H - vp.H
	}
	if vp.W <= 0 || vp.H <= 0 || maxScroll <= 0 || !kernelbase.IsFinite32(maxScroll) {
		return reset()
	}

	winPtrX := lb.X + in.PointerLocalX
	winPtrY := lb.Y + in.PointerLocalY
	if !kernelbase.IsFinite32(winPtrX) || !kernelbase.IsFinite32(winPtrY) {
		return reset()
	}
	if winPtrX < vp.X-cfg.HorizMargin || winPtrX > vp.X+vp.W+cfg.HorizMargin ||
		winPtrY < vp.Y-cfg.Overshoot || winPtrY > vp.Y+vp.H+cfg.Overshoot {
		return reset()
	}

	zone := min(cfg.EdgeZone, vp.H*.26)
	if !kernelbase.PosFinite32(zone) {
		return reset()
	}

	speed := float32(0)
	if winPtrY < vp.Y+zone {
		ratio := kernelbase.Clamp01((vp.Y + zone - winPtrY) / zone)
		speed = -(cfg.MinSpeed + (cfg.MaxSpeed-cfg.MinSpeed)*ratio)
	} else if winPtrY > vp.Y+vp.H-zone {
		ratio := kernelbase.Clamp01((winPtrY - (vp.Y + vp.H - zone)) / zone)
		speed = cfg.MinSpeed + (cfg.MaxSpeed-cfg.MinSpeed)*ratio
	}
	if !kernelbase.IsFinite32(speed) || speed == 0 {
		return reset()
	}
	if (speed < 0 && in.ScrollY <= .05) || (speed > 0 && in.ScrollY >= maxScroll-.05) {
		return reset()
	}

	dt := cfg.InitDT
	if lastTick != nil && !lastTick.IsZero() {
		elapsed := in.Now.Sub(*lastTick)
		maxDT := cfg.MaxDT
		if maxDT <= 0 {
			maxDT = cfg.InitDT
		}
		if elapsed < -maxDT {
			// Large backward clock step (e.g. NTP adjustment): reset pacing
			// instead of stalling or overflowing Duration arithmetic.
			dt = cfg.InitDT
		} else if elapsed < cfg.MinDT {
			return AutoScrollResult{
				NextScrollY: in.ScrollY,
				Wait:        cfg.InitDT - elapsed,
				Schedule:    true,
			}
		} else {
			dt = min(maxDT, elapsed)
		}
	}

	delta := speed * float32(dt.Seconds())
	if !kernelbase.IsFinite32(delta) {
		return reset()
	}
	nextY := max(float32(0), min(maxScroll, in.ScrollY+delta))
	if !kernelbase.IsFinite32(nextY) || kernelbase.Abs32(nextY-in.ScrollY) < .05 {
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
	if !kernelbase.IsFiniteRect(listBounds) || !kernelbase.IsFiniteRect(rowBounds) || listBounds.W <= 0 || rowBounds.H <= 0 {
		return kernelbase.FiniteOrZero32(fallback)
	}
	top := rowBounds.Y - listBounds.Y
	if !kernelbase.IsFinite32(top) {
		return kernelbase.FiniteOrZero32(fallback)
	}
	return top
}

// CaptureRowVisualYs captures each measured row's painted Y relative to
// listBounds.Y into a fresh or cleared map, ignoring non-finite or zero-height
// bounds.
func CaptureRowVisualYs(listBounds Rect, count int, itemID func(int) string, rowBounds func(int) Rect) map[string]float32 {
	if !kernelbase.IsFiniteRect(listBounds) || listBounds.W <= 0 || count <= 0 || itemID == nil || rowBounds == nil {
		return nil
	}
	out := make(map[string]float32, count)
	for i := range count {
		b := rowBounds(i)
		if !kernelbase.IsFiniteRect(b) || b.H <= 0 {
			continue
		}
		y := b.Y - listBounds.Y
		if !kernelbase.IsFinite32(y) {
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
	canPreserve := preserveExisting && len(dst) == count
	if !kernelbase.IsFiniteRect(listBounds) || listBounds.W <= 0 {
		if canPreserve {
			for i := range count {
				if dst[i].ID != itemID(i) || !kernelbase.PosFinite32(dst[i].H) {
					clear(dst)
					return dst[:0]
				}
			}
			return dst
		}
		clear(dst)
		return dst[:0]
	}
	topPad = kernelbase.FiniteOrZero32(topPad)
	gap = kernelbase.FiniteOrZero32(gap)

	if !canPreserve {
		if cap(dst) < count {
			clear(dst)
			dst = make([]RowSlot, count)
		} else {
			clear(dst)
			dst = dst[:count]
			clear(dst)
		}
	}

	cursor := topPad
	for i := range count {
		id := itemID(i)
		b := rowBounds(i)
		if kernelbase.IsFiniteRect(b) && b.W > 0 && b.H > 0 {
			relX := b.X - listBounds.X
			if !kernelbase.IsFinite32(relX) {
				clear(dst)
				return dst[:0]
			}
			dst[i] = RowSlot{ID: id, X: relX, W: b.W, H: b.H}
		} else if !canPreserve || !kernelbase.PosFinite32(dst[i].H) || dst[i].ID != id {
			clear(dst)
			return dst[:0]
		}
		dst[i].Y = cursor
		cursor += dst[i].H + gap
		if !kernelbase.IsFinite32(cursor) {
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
	return kernelbase.SlotsSpan(len(slots), func(i int) kernelbase.SlotSpan {
		return kernelbase.SlotSpan{Start: slots[i].Y, Extent: slots[i].H}
	})
}

// SlotLandingY returns the leading Y coordinate of the moving item from index
// from when placed in slot to. Out-of-range or non-finite inputs return 0.
func SlotLandingY(slots []RowSlot, from, to int) float32 {
	return kernelbase.SlotLanding(len(slots), func(i int) kernelbase.SlotSpan {
		return kernelbase.SlotSpan{Start: slots[i].Y, Extent: slots[i].H}
	}, from, to, false)
}

// NearestLandingSlotY picks the closest landing slot index in slots for
// dragTop, applying slight hysteresis (min(5, h*0.12) DIP) around currentTo
// to prevent boundary chatter. Non-finite dragTop values resolve safely.
func NearestLandingSlotY(slots []RowSlot, from, currentTo int, dragTop float32) int {
	return kernelbase.NearestSlot(len(slots), func(i int) kernelbase.SlotSpan {
		return kernelbase.SlotSpan{Start: slots[i].Y, Extent: slots[i].H}
	}, from, currentTo, dragTop, 5, 0.12, false)
}

// AllowedLandingSlot resolves the raw landing slot for y, optionally
// normalizes it using the current slot geometry and dragTop, and validates it
// against allow. When allow rejects rawTarget, target falls back to from with
// disallowed=true.
func AllowedLandingSlot(
	slots []RowSlot,
	from, currentTo int,
	y float32,
	normalize func(slots []RowSlot, from, rawSlot int, dragTop float32) int,
	allow func(from, to int) bool,
) (target, rawTarget int, disallowed bool) {
	rawTarget = NearestLandingSlotY(slots, from, currentTo, y)
	if normalize != nil {
		rawTarget = normalize(slots, from, rawTarget, y)
	}
	if rawTarget < 0 || rawTarget >= len(slots) {
		rawTarget = from
	}
	if allow != nil && rawTarget != from && !allow(from, rawTarget) {
		return from, rawTarget, true
	}
	return rawTarget, rawTarget, false
}

// ClampDragVisualY clamps a dragged row's visual top Y to the list span with
// a 4-DIP rubber-band allowance, normalizing non-finite coordinates safely.
func ClampDragVisualY(slots []RowSlot, from int, pointerY, grabOffsetY float32) float32 {
	if from < 0 || from >= len(slots) {
		return 0
	}
	minY, maxBottom := RowSlotsSpan(slots)
	h := kernelbase.NonNegFinite32(slots[from].H)
	lo := minY - 4
	hi := maxBottom - h + 4
	if hi < lo {
		hi = lo
	}
	fallback := slots[from].Y
	if !kernelbase.IsFinite32(fallback) {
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
	if !kernelbase.IsFinite32(grabOffsetY) {
		return fallback
	}
	raw := pointerY - grabOffsetY
	if !kernelbase.IsFinite32(raw) {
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
	h := kernelbase.NonNegFinite32(slotHeight)
	hi := max(float32(4), h-4)
	if !kernelbase.IsFinite32(pointerY) || !kernelbase.IsFinite32(rawDY) || !kernelbase.IsFinite32(visualTop) {
		return max(float32(4), min(h*.5, hi))
	}
	grab := (pointerY - rawDY) - visualTop
	if !kernelbase.IsFinite32(grab) {
		return max(float32(4), min(h*.5, hi))
	}
	return max(float32(4), min(grab, hi))
}

// ScrollEdgeFade computes the top and bottom scroll overflow fade alphas and
// fade band height in DIP for a bounded list viewport.
func ScrollEdgeFade(viewport, listBounds Rect) (topAlpha, bottomAlpha, fadeH float32, show bool) {
	if !kernelbase.IsFiniteRect(viewport) || !kernelbase.IsFiniteRect(listBounds) ||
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
