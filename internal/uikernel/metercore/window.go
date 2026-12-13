package metercore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// WindowColumns is the fixed horizontal cell count of the context occupancy map.
	WindowColumns = 20
	// WindowRows is the fixed vertical cell count of the context occupancy map.
	WindowRows = 10
	// WindowCells is the total cell count (WindowColumns * WindowRows) of the occupancy map.
	WindowCells = WindowColumns * WindowRows
	// WindowGap is the default inter-cell gap in DIPs for the occupancy map.
	WindowGap float32 = 2
	// RingSweepPieces is the polyline segment count used to paint the orbiting compaction sweep.
	RingSweepPieces = 18
	// RingSweepArcRadians is the angular span of the orbiting compaction sweep.
	RingSweepArcRadians = 0.78 * math.Pi
	// RingSettleDurationSeconds is the duration of the occupancy retraction ripple.
	RingSettleDurationSeconds = 1.35
)

// CyclePhase maps now onto a periodic [0, 1) phase modulo period using exact
// 128-bit reduction so timestamps outside time.UnixNano's range never overflow.
// Non-positive periods return 0.
func CyclePhase(now time.Time, period time.Duration) float64 {
	return kernelbase.CyclePhase64(now, period)
}

// WindowMetric tracks one numeric headline/budget metric and whether it is known.
type WindowMetric struct {
	Amount float64
	Known  bool
}

// WindowMetrics groups the four interpolated context window metrics:
// [0] Used, [1] Window, [2] Remaining, and [3] Reserve/Buffer.
type WindowMetrics [4]WindowMetric

// ExtractWindowMetrics validates the four context window metrics from snapshot
// amounts and an optional reserve buffer.
func ExtractWindowMetrics(used, window, remaining Amount, buffer *Amount) WindowMetrics {
	values := [4]Amount{used, window, remaining, {Known: true}}
	if buffer != nil {
		values[3] = *buffer
	}
	var out WindowMetrics
	for i, v := range values {
		if AmountValid(v) {
			out[i] = WindowMetric{Amount: v.Amount, Known: true}
		}
	}
	return out
}

// SameKnownMetrics reports whether all four metrics share identical Known flags.
func SameKnownMetrics(a, b WindowMetrics) bool {
	for i := range a {
		if a[i].Known != b[i].Known {
			return false
		}
	}
	return true
}

// LerpWindowMetrics linearly interpolates known metric pairs from a toward b by p.
func LerpWindowMetrics(a, b WindowMetrics, p float32) WindowMetrics {
	var out WindowMetrics
	fp := float64(p)
	if !IsFinite(fp) {
		fp = 1
	}
	for i := range a {
		out[i] = b[i]
		if a[i].Known && b[i].Known {
			out[i].Amount = a[i].Amount + (b[i].Amount-a[i].Amount)*fp
		}
	}
	return out
}

// DisplayedWindowAmount formats a window metric during an active transition,
// clearing caller Text while p < 1 so animated intermediate values stay readable.
func DisplayedWindowAmount(v Amount, m WindowMetric, p float32) string {
	if p < 1 && m.Known {
		v.Amount = m.Amount
		v.Text = ""
	}
	return FormatContextUsageAmount(v)
}

// InterpolatedSnapshotReading applies interpolated Used/Window values from m
// onto used and window, reporting whether host Percent formatting must be cleared.
func InterpolatedSnapshotReading(used, window Amount, m WindowMetrics) (interpUsed, interpWindow Amount, clearPercent bool) {
	interpUsed = used
	if m[0].Known {
		interpUsed.Amount = m[0].Amount
		if interpUsed.Amount != used.Amount {
			interpUsed.Text = ""
		}
	}
	interpWindow = window
	if m[1].Known {
		interpWindow.Amount = m[1].Amount
		if interpWindow.Amount != window.Amount {
			interpWindow.Text = ""
		}
	}
	clearPercent = interpUsed.Amount != used.Amount || interpWindow.Amount != window.Amount
	return interpUsed, interpWindow, clearPercent
}

// WindowCellSlot records the semantic owner of one cell in the 20x10 occupancy grid.
// ItemIndex indexes into the projected TrackItem slice when positive/zero, or is -1
// for synthetic budget/unknown tail cells.
type WindowCellSlot struct {
	Key       ItemKey
	ItemIndex int
}

// ProjectWindowCells partitions the 200 occupancy cells across items using
// cell-center sampling against window.Amount without allocating.
func ProjectWindowCells(window Amount, items []TrackItem, out *[WindowCells]WindowCellSlot) {
	unknown := WindowCellSlot{Key: ItemKey{Kind: ItemUnknown}, ItemIndex: -1}
	if !AmountValid(window) || window.Amount <= 0 {
		for i := range out {
			out[i] = unknown
		}
		return
	}
	winAmt := window.Amount
	center := func(i int) float64 { return (float64(i) + 0.5) / WindowCells * winAmt }
	free := false
	reserveStart := math.Inf(1)
	i, end := 0, 0.0
	for idx := range items {
		item := items[idx]
		val := item.Value
		if !IsFinite(val) || val < 0 {
			val = 0
		}
		switch item.Key.Kind {
		case ItemFree:
			free = true
		case ItemReserve:
			reserveStart = min(reserveStart, winAmt-val)
		default:
			end += val
			for i < len(out) && center(i) < end {
				out[i] = WindowCellSlot{Key: item.Key, ItemIndex: idx}
				i++
			}
		}
	}
	// Occupied cells win over budget cells. Reserve overrides free only
	// in the unoccupied tail, including when the remaining amount is unknown.
	for ; i < len(out); i++ {
		switch {
		case center(i) >= reserveStart:
			out[i] = WindowCellSlot{Key: ItemKey{Kind: ItemReserve}, ItemIndex: -1}
		case free:
			out[i] = WindowCellSlot{Key: ItemKey{Kind: ItemFree}, ItemIndex: -1}
		default:
			out[i] = unknown
		}
	}
}

// WindowGridGeometry stores pixel-snapped grid origin, cell side, and gap in DIPs.
type WindowGridGeometry struct {
	X, Y, Side, Gap float32
}

// ComputeWindowGridGeometry snaps the 20x10 occupancy grid cells and gaps to
// integer device pixels centered within r.
func ComputeWindowGridGeometry(r Rect, scale float32) WindowGridGeometry {
	if !IsFinite32(r.X) || !IsFinite32(r.Y) || !FinitePositive32(r.W) || !FinitePositive32(r.H) {
		return WindowGridGeometry{}
	}
	if !FinitePositive32(scale) {
		scale = 1
	}
	left := float32(math.Ceil(float64(r.X * scale)))
	top := float32(math.Ceil(float64(r.Y * scale)))
	width := float32(math.Floor(float64((r.X+r.W)*scale))) - left
	height := float32(math.Floor(float64((r.Y+r.H)*scale))) - top
	gap := max(float32(1), float32(math.Round(float64(WindowGap*scale))))
	side := float32(math.Floor(float64(min(
		(width-(WindowColumns-1)*gap)/WindowColumns,
		(height-(WindowRows-1)*gap)/WindowRows,
	))))
	if side < 1 {
		return WindowGridGeometry{}
	}
	left += float32(math.Floor(float64((width - WindowColumns*side - (WindowColumns-1)*gap) / 2)))
	top += float32(math.Floor(float64((height - WindowRows*side - (WindowRows-1)*gap) / 2)))
	return WindowGridGeometry{
		X:    left / scale,
		Y:    top / scale,
		Side: side / scale,
		Gap:  gap / scale,
	}
}

// CellRect returns the display-independent bounds of cell index in [0, WindowCells).
func (g WindowGridGeometry) CellRect(index int) Rect {
	if index < 0 || index >= WindowCells || g.Side <= 0 {
		return Rect{}
	}
	step := g.Side + g.Gap
	return Rect{
		X: g.X + float32(index%WindowColumns)*step,
		Y: g.Y + float32(index/WindowColumns)*step,
		W: g.Side,
		H: g.Side,
	}
}

// CellAt maps a point in the grid's coordinate space to the nearest cell index,
// assigning inter-cell gaps to the nearest cell, or returns -1 outside the grid.
func (g WindowGridGeometry) CellAt(x, y float32) int {
	if !IsFinite32(x) || !IsFinite32(y) || !FinitePositive32(g.Side) || !IsFinite32(g.Gap) || g.Gap < 0 {
		return -1
	}
	step := g.Side + g.Gap
	if step <= 0 {
		return -1
	}
	dx, dy := x-g.X, y-g.Y
	if dx < 0 || dy < 0 || dx >= WindowColumns*step-g.Gap || dy >= WindowRows*step-g.Gap {
		return -1
	}
	col := int((dx + g.Gap/2) / step)
	row := int((dy + g.Gap/2) / step)
	if col < 0 || col >= WindowColumns || row < 0 || row >= WindowRows {
		return -1
	}
	return row*WindowColumns + col
}

// WindowThresholdKind distinguishes row-boundary dashed lines from in-cell vertical ticks.
type WindowThresholdKind uint8

const (
	// ThresholdMarkerNone indicates no threshold marker should be drawn.
	ThresholdMarkerNone WindowThresholdKind = iota
	// ThresholdMarkerRowDivider indicates a horizontal dashed divider across the grid.
	ThresholdMarkerRowDivider
	// ThresholdMarkerCellTick indicates a vertical marker inside one cell.
	ThresholdMarkerCellTick
)

// WindowThresholdMarker describes the geometry of the context window threshold indicator.
type WindowThresholdMarker struct {
	Kind        WindowThresholdKind
	Y           float32
	Left, Right float32
	Tick        Rect
}

// ThresholdMarker projects the threshold overlay geometry within bounds.
func (g WindowGridGeometry) ThresholdMarker(bounds Rect, threshold float64) WindowThresholdMarker {
	if !ThresholdValid(threshold) || !FinitePositive32(g.Side) {
		return WindowThresholdMarker{}
	}
	at := threshold * WindowCells
	row, col := int(at)/WindowColumns, math.Mod(at, WindowColumns)
	if math.Abs(col) < 1e-6 && row > 0 {
		last := g.CellRect(WindowCells - 1)
		y := last.Y + last.H - 1
		if row < WindowRows {
			y = min(y, g.CellRect(row*WindowColumns).Y-g.Gap/2)
		}
		left := max(bounds.X, g.X-4)
		right := min(bounds.X+bounds.W, last.X+last.W+4)
		if right <= left {
			return WindowThresholdMarker{}
		}
		return WindowThresholdMarker{
			Kind:  ThresholdMarkerRowDivider,
			Y:     y,
			Left:  left,
			Right: right,
		}
	}
	if row >= 0 && row < WindowRows {
		cellBox := g.CellRect(row*WindowColumns + int(col))
		x := min(bounds.X+bounds.W-1, cellBox.X+float32(col-math.Floor(col))*cellBox.W)
		return WindowThresholdMarker{
			Kind: ThresholdMarkerCellTick,
			Tick: Rect{X: x, Y: cellBox.Y, W: 1, H: cellBox.H},
		}
	}
	return WindowThresholdMarker{}
}

// WindowCellProgress applies the cell-index stagger curve to overall transition progress.
func WindowCellProgress(index int, progress float32) float32 {
	if !IsFinite32(progress) {
		return 1
	}
	lag := float32(index) / WindowCells * 0.18
	if lag >= 1 {
		return Clamp01Float32(progress)
	}
	return Clamp01Float32((progress - lag) / (1 - lag))
}

// CompactionTargetAmount returns the largest valid target prefix amount for a
// category item, or 0 when the item is untargeted or invalid.
func CompactionTargetAmount(key ItemKey, itemValue float64, targets []CompactionTarget) float64 {
	if key.Kind != ItemCategory || key.ID == "" || !FinitePositive(itemValue) {
		return 0
	}
	var amount float64
	for i := range targets {
		t := targets[i]
		if t.CategoryID == key.ID && IsFinite(t.Amount) && t.Amount > 0 && t.Amount <= itemValue {
			amount = max(amount, t.Amount)
		}
	}
	return amount
}

// ProjectCompactionAffected marks which of the 200 occupancy cells fall within
// any valid compaction target prefix without allocating.
func ProjectCompactionAffected(window Amount, items []TrackItem, targets []CompactionTarget, out *[WindowCells]bool) {
	*out = [WindowCells]bool{}
	if !AmountValid(window) || window.Amount <= 0 || len(targets) == 0 {
		return
	}
	winAmt := window.Amount
	start := 0.0
	for idx := range items {
		item := items[idx]
		if item.Key.Kind != ItemCategory {
			continue
		}
		val := item.Value
		if !IsFinite(val) || val < 0 {
			val = 0
		}
		amount := CompactionTargetAmount(item.Key, val, targets)
		if amount > 0 {
			for i := range out {
				at := (float64(i) + 0.5) / WindowCells * winAmt
				if at >= start && at < start+amount {
					out[i] = true
				}
			}
		}
		start += val
	}
}

// CompactionPulse evaluates the periodic shimmer blend factor for running compaction.
func CompactionPulse(seconds float64) float32 {
	if !IsFinite(seconds) {
		return 0.1
	}
	s := math.Max(0, math.Sin(seconds*math.Pi*2/1.25))
	return float32(0.1 + 0.6*s*s)
}

// CompactionCellPulse evaluates the staggered shimmer blend factor for cellIndex.
func CompactionCellPulse(elapsedSec float64, cellIndex int) float32 {
	if !IsFinite(elapsedSec) {
		return 0.1
	}
	lag := math.Min(0.36, float64(cellIndex)/WindowCells*0.36)
	return CompactionPulse(elapsedSec - lag)
}

// RingState tracks the UI-independent state transitions of a ContextRing.
type RingState struct {
	Initialized    bool
	LastKnown      bool
	LastRatio      float64
	LastCompacting bool
	SettleAt       time.Time
}

// RingStepResult describes the animation actions required after updating RingState.
type RingStepResult struct {
	ClampedRatio  float64
	JumpRatio     bool
	TriggerSettle bool
}

// Step advances RingState for one frame and returns the animation transition decisions.
func (s *RingState) Step(now time.Time, ratio float64, known, compacting, reduced bool) RingStepResult {
	clamped := 0.0
	if known && IsFinite(ratio) {
		clamped = Clamp01(ratio)
	}
	res := RingStepResult{ClampedRatio: clamped}
	if !s.Initialized {
		s.Initialized = true
		s.LastKnown = known
		s.LastRatio = clamped
		s.LastCompacting = compacting
		res.JumpRatio = true
		if reduced {
			s.SettleAt = time.Time{}
		}
		return res
	}
	if s.LastKnown != known {
		res.JumpRatio = true
	}
	if known && !reduced && !compacting && ((s.LastKnown && clamped <= s.LastRatio-0.05) || (s.LastCompacting && clamped < s.LastRatio)) {
		s.SettleAt = now
		res.TriggerSettle = true
	}
	s.LastKnown = known
	s.LastRatio = clamped
	s.LastCompacting = compacting
	if reduced {
		s.SettleAt = time.Time{}
		res.JumpRatio = true
	}
	return res
}

// RingGeometry returns the center coordinates and stroke radius for a ContextRing in r.
func RingGeometry(r Rect) (cx, cy, radius float32) {
	return r.X + r.W/2, r.Y + r.H/2, (r.W - 2) / 2
}

// RingCompactionAngles computes the pulse intensity [0, 1] and sweep head angle
// in radians for an active compaction ring. Under reduced motion it returns
// static twelve-o'clock values with zero time dependency.
func RingCompactionAngles(now time.Time, pulsePeriod, sweepPeriod time.Duration, reduced bool) (pulse, head float64) {
	if reduced {
		return 0.55, -math.Pi / 2
	}
	pulse = 0.5 + 0.5*math.Sin(2*math.Pi*CyclePhase(now, pulsePeriod))
	head = -math.Pi/2 + 2*math.Pi*CyclePhase(now, sweepPeriod)
	return pulse, head
}

// RingSweepVertices samples the RingSweepPieces+1 polyline vertices along the
// circular compaction sweep arc without allocating.
func RingSweepVertices(cx, cy, radius float32, head, sweep float64, out *[RingSweepPieces + 1][2]float32) {
	fcx, fcy, fr := float64(cx), float64(cy), float64(radius)
	for i := range out {
		u := float64(i) / RingSweepPieces
		a := head - sweep*(1-u)
		sin, cos := math.Sincos(a)
		out[i] = [2]float32{float32(fcx + fr*cos), float32(fcy + fr*sin)}
	}
}

// RingSettleRipple computes the expanding completion halo radius, alpha, and
// stroke width for elapsedSec within durationSec.
func RingSettleRipple(elapsedSec, durationSec float64, baseRadius float32) (haloRadius, alpha, strokeWidth float32, active bool) {
	if !IsFinite(elapsedSec) || !FinitePositive(durationSec) || elapsedSec < 0 || elapsedSec >= durationSec {
		return 0, 0, 0, false
	}
	u := float32(elapsedSec / durationSec)
	ease := 1 - (1-u)*(1-u)
	haloRadius = baseRadius + 1.3*ease
	alpha = 0.38 * (1 - u)
	strokeWidth = 1.6 * (1 - 0.4*u)
	return haloRadius, alpha, strokeWidth, true
}
