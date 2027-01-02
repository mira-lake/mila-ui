// Package backdropcore implements pure numeric geometry, hit-testing, edge
// attenuation, and hover-trail decay for interactive surface backdrops.
package backdropcore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// DefaultCellSize is the default nominal hexagon tile size in DIPs. Together
	// with CellGap it sets the horizontal center-to-center lattice pitch
	// (CellSize + CellGap).
	DefaultCellSize float32 = 72
	// MinCellSize is the minimum supported nominal hexagon tile size in DIPs.
	MinCellSize float32 = 28
	// MaxCellSize is the maximum supported nominal hexagon tile size in DIPs.
	MaxCellSize float32 = 160

	// DefaultCellGap is the default spacing parameter in DIPs that widens the
	// lattice pitch (CellSize + CellGap) and sets the shared seam width
	// clamp(0.40 * CellGap, 1, 6).
	DefaultCellGap float32 = 3
	// MinCellGap is the minimum supported spacing parameter in DIPs.
	MinCellGap float32 = 1
	// MaxCellGap is the maximum supported spacing parameter in DIPs.
	MaxCellGap float32 = 16

	// DefaultFadeDuration is the default trail fade-out duration after pointer leave.
	DefaultFadeDuration = time.Second
	// MinFadeDuration is the shortest supported trail fade-out duration.
	MinFadeDuration = 150 * time.Millisecond
	// MaxFadeDuration is the longest supported trail fade-out duration.
	MaxFadeDuration = 4 * time.Second

	maxTrailEntries = 256
	maxIndexBound   = 1 << 20
)

const (
	sqrt3     = 1.7320508075688772
	halfSqrt3 = sqrt3 / 2
	invSqrt3  = 1 / sqrt3
)

// CellID identifies one cell in an odd-r offset pointy-top honeycomb grid.
type CellID struct {
	Col int
	Row int
}

// HexSpec holds normalized configuration for a honeycomb hexagon backdrop.
type HexSpec struct {
	CellSize     float32
	CellGap      float32
	NoEdgeFade   bool
	FadeDuration time.Duration
}

// HexMetrics holds derived pointy-top honeycomb geometry for a normalized HexSpec.
// PitchRadius/PitchHalfWidth describe the full tessellated lattice cell shared
// with adjacent cells; SeamWidth is the single shared seam thickness between
// tiles; HalfWidth/Radius describe the inner tile inset flush against the seam.
type HexMetrics struct {
	CellSize       float32
	CellGap        float32
	PitchX         float32
	PitchY         float32
	PitchHalfWidth float32
	PitchRadius    float32
	SeamWidth      float32
	HalfWidth      float32
	Radius         float32
	RimWidth       float32
}

// NormalizeSpec fills default values for non-positive or non-finite fields and
// clamps every dimension to its supported range.
func NormalizeSpec(s HexSpec) HexSpec {
	s.CellSize = normalizeRange(s.CellSize, DefaultCellSize, MinCellSize, MaxCellSize)
	s.CellGap = normalizeRange(s.CellGap, DefaultCellGap, MinCellGap, MaxCellGap)
	if s.FadeDuration <= 0 {
		s.FadeDuration = DefaultFadeDuration
	} else if s.FadeDuration < MinFadeDuration {
		s.FadeDuration = MinFadeDuration
	} else if s.FadeDuration > MaxFadeDuration {
		s.FadeDuration = MaxFadeDuration
	}
	return s
}

func normalizeRange(v, def, lo, hi float32) float32 {
	if !kernelbase.PosFinite32(v) {
		return def
	}
	return kernelbase.Clamp32(v, lo, hi)
}

// ComputeMetrics returns derived honeycomb spacing, single-seam thickness, and
// inner tile radii for s.
func ComputeMetrics(s HexSpec) HexMetrics {
	s = NormalizeSpec(s)
	pitchX := float64(s.CellSize + s.CellGap)
	pitchHalfWidth := pitchX * 0.5
	pitchRadius := pitchX * invSqrt3
	pitchY := 1.5 * pitchRadius
	seamWidth := max(1.0, min(float64(s.CellGap)*0.40, 6.0))
	tileHalfWidth := max(1.0, pitchHalfWidth-seamWidth*0.5)
	tileRadius := (tileHalfWidth * 2) * invSqrt3
	rimWidth := max(1.2, min(float64(s.CellSize)*0.022, 2.0))
	return HexMetrics{
		CellSize:       s.CellSize,
		CellGap:        s.CellGap,
		PitchX:         float32(pitchX),
		PitchY:         float32(pitchY),
		PitchHalfWidth: float32(pitchHalfWidth),
		PitchRadius:    float32(pitchRadius),
		SeamWidth:      float32(seamWidth),
		HalfWidth:      float32(tileHalfWidth),
		Radius:         float32(tileRadius),
		RimWidth:       float32(rimWidth),
	}
}

// VisibleRangeIn returns the inclusive row and column bounds whose cells can
// overlap the intersection of [0, width] x [0, height] with the local visible
// clip rectangle [clipX, clipX+clipW] x [clipY, clipY+clipH]. Out-of-range or
// empty intersections return an empty range (rowMin > rowMax).
func VisibleRangeIn(width, height, clipX, clipY, clipW, clipH float32, m HexMetrics) (rowMin, rowMax, colMin, colMax int) {
	if !finitePositive32(width) || !finitePositive32(height) ||
		!finite32(clipX) || !finite32(clipY) || !finitePositive32(clipW) || !finitePositive32(clipH) ||
		!finitePositive32(m.PitchX) || !finitePositive32(m.PitchY) {
		return 0, -1, 0, -1
	}
	x0 := max(float64(0), float64(clipX))
	y0 := max(float64(0), float64(clipY))
	x1 := min(float64(width), float64(clipX)+float64(clipW))
	y1 := min(float64(height), float64(clipY)+float64(clipH))
	if x1 <= x0 || y1 <= y0 {
		return 0, -1, 0, -1
	}
	pitchX := float64(m.PitchX)
	pitchY := float64(m.PitchY)
	rad := float64(m.PitchRadius)
	hw := float64(m.PitchHalfWidth)

	rMinF := math.Floor((y0 - rad) / pitchY)
	rMaxF := math.Ceil((y1 + rad) / pitchY)
	cMinF := math.Floor((x0-hw)/pitchX - 0.5)
	cMaxF := math.Ceil((x1 + hw) / pitchX)

	rowMin, ok1 := clampGridIndex(rMinF)
	rowMax, ok2 := clampGridIndex(rMaxF)
	colMin, ok3 := clampGridIndex(cMinF)
	colMax, ok4 := clampGridIndex(cMaxF)
	if !ok1 || !ok2 || !ok3 || !ok4 || rowMin > rowMax || colMin > colMax {
		return 0, -1, 0, -1
	}
	return rowMin, rowMax, colMin, colMax
}

func clampGridIndex(v float64) (int, bool) {
	if !kernelbase.IsFinite64(v) || v < -maxIndexBound || v > maxIndexBound {
		return 0, false
	}
	return int(v), true
}

func cellCenter(row, col int, m HexMetrics) (cx, cy float32, ok bool) {
	if !finitePositive32(m.PitchX) || !finitePositive32(m.PitchY) {
		return 0, 0, false
	}
	offset := 0.0
	if row&1 != 0 {
		offset = 0.5
	}
	cx = float32((float64(col) + offset) * float64(m.PitchX))
	cy = float32(float64(row) * float64(m.PitchY))
	if !finite32(cx) || !finite32(cy) {
		return 0, 0, false
	}
	return cx, cy, true
}

// CellCenter returns the local center coordinate of cell id relative to the
// container's top-left origin.
func CellCenter(id CellID, m HexMetrics) (cx, cy float32) {
	cx, cy, ok := cellCenter(id.Row, id.Col, m)
	if !ok {
		return 0, 0
	}
	return cx, cy
}

// HexVerticesForApothem returns the six clockwise vertices of a pointy-top
// hexagon centered at (cx, cy) whose perpendicular center-to-edge distance is
// apothem.
func HexVerticesForApothem(cx, cy, apothem float32) [6][2]float32 {
	if !finite32(cx) || !finite32(cy) || !finitePositive32(apothem) {
		return [6][2]float32{}
	}
	r := float32(float64(apothem) * 2 * invSqrt3)
	left, right := cx-apothem, cx+apothem
	top, bot := cy-r, cy+r
	if !finitePositive32(r) || !finite32(left) || !finite32(right) || !finite32(top) || !finite32(bot) {
		return [6][2]float32{}
	}
	hr := r * 0.5
	return [6][2]float32{
		{cx, top},
		{right, cy - hr},
		{right, cy + hr},
		{cx, bot},
		{left, cy + hr},
		{left, cy - hr},
	}
}

// SharedSeamArc returns the four vertices forming the three unique shared
// right-side boundary edges (top -> upper-right -> lower-right -> bottom) owned
// by cell (cx, cy) in the tessellated pitch lattice. Drawing this polyline once
// per cell tiles the entire honeycomb with single non-overlapping seams.
func SharedSeamArc(cx, cy float32, m HexMetrics) [4][2]float32 {
	r := m.PitchRadius
	hw := m.PitchHalfWidth
	if !finite32(cx) || !finite32(cy) || !finite32(r) || !finite32(hw) || r < 0 || hw < 0 {
		return [4][2]float32{}
	}
	right := cx + hw
	top, bot := cy-r, cy+r
	if !finite32(right) || !finite32(top) || !finite32(bot) {
		return [4][2]float32{}
	}
	hr := r * 0.5
	return [4][2]float32{
		{cx, top},
		{right, cy - hr},
		{right, cy + hr},
		{cx, bot},
	}
}

// HitTest locates the pointy-top hexagon tile containing local point (x, y).
// Points that fall on the shared inter-tile seam return ok=false.
func HitTest(x, y float32, m HexMetrics) (CellID, bool) {
	if !finite32(x) || !finite32(y) ||
		!finitePositive32(m.PitchX) || !finitePositive32(m.PitchY) ||
		!finitePositive32(m.PitchRadius) || !finitePositive32(m.HalfWidth) {
		return CellID{}, false
	}
	rPitch := float64(m.PitchRadius)
	qf := (invSqrt3*float64(x) - (1.0/3.0)*float64(y)) / rPitch
	rf := ((2.0 / 3.0) * float64(y)) / rPitch
	sf := -qf - rf

	rq := math.Round(qf)
	rr := math.Round(rf)
	rs := math.Round(sf)
	dq := math.Abs(rq - qf)
	dr := math.Abs(rr - rf)
	ds := math.Abs(rs - sf)
	if dq > dr && dq > ds {
		rq = -rr - rs
	} else if dr > ds {
		rr = -rq - rs
	}

	row, okR := clampGridIndex(rr)
	colF := rq + float64(row>>1)
	col, okC := clampGridIndex(colF)
	if !okR || !okC {
		return CellID{}, false
	}
	id := CellID{Col: col, Row: row}
	cx, cy, ok := cellCenter(row, col, m)
	if !ok {
		return CellID{}, false
	}
	lx := math.Abs(float64(x) - float64(cx))
	ly := math.Abs(float64(y) - float64(cy))
	hw := float64(m.HalfWidth)
	if lx <= hw && 0.5*lx+halfSqrt3*ly <= hw {
		return id, true
	}
	return CellID{}, false
}

// EdgeWeight returns the [0, 1] perimeter attenuation multiplier for a sample
// point (px, py) inside a width-by-height container. When noEdgeFade is true it
// returns 1 for any valid container.
func EdgeWeight(px, py, width, height float32, m HexMetrics, noEdgeFade bool) float32 {
	if !finitePositive32(width) || !finitePositive32(height) {
		return 0
	}
	if noEdgeFade {
		return 1
	}
	dx := min(px, width-px)
	dy := min(py, height-py)
	if dx <= 0 || dy <= 0 {
		return 0
	}
	fadeX := min(width*0.14, max(m.PitchX*0.95, 56))
	fadeY := min(height*0.14, max(m.PitchY*0.95, 48))
	if fadeX <= 0 || fadeY <= 0 {
		return 1
	}
	return smoothstep(dx/fadeX) * smoothstep(dy/fadeY)
}

func smoothstep(t float32) float32 {
	return kernelbase.Smoothstep32(0, 1, t)
}

// DecayIntensity returns the [0, 1] outer-rim highlight intensity for a cell
// last lit at litAt evaluated at time now with a quadratic ease-out tail.
func DecayIntensity(litAt, now time.Time, fadeDuration time.Duration) float32 {
	if fadeDuration <= 0 {
		return 0
	}
	dt := now.Sub(litAt)
	if dt <= 0 {
		return 1
	}
	if dt >= fadeDuration {
		return 0
	}
	rem := 1 - float32(dt)/float32(fadeDuration)
	return rem * rem
}

// CoreDecayIntensity returns the [0, 1] inner-tile fill intensity, settling
// back to the resting surface faster than the outer luminous rim (~45% of
// fadeDuration) so trailing cells transition from lit tiles into soft glowing
// hexagonal rings before disappearing.
func CoreDecayIntensity(litAt, now time.Time, fadeDuration time.Duration) float32 {
	if fadeDuration <= 0 {
		return 0
	}
	// Compute floor(fadeDuration * 9 / 20) without intermediate int64 overflow.
	coreDuration := (fadeDuration/20)*9 + (fadeDuration%20)*9/20
	if coreDuration <= 0 {
		return 0
	}
	return DecayIntensity(litAt, now, coreDuration)
}

// TrailEntry stores one currently lit or fading honeycomb cell.
type TrailEntry struct {
	ID    CellID
	LitAt time.Time
}

// Trail tracks the currently hovered cell and all cells fading back to rest.
// At rest (no decaying non-hovered cells) Prune reports needsFrame=false so the
// renderer requests zero idle animation frames.
type Trail struct {
	hovered    CellID
	hasHovered bool
	entries    []TrailEntry
}

// Clear drops all hover and trail state immediately.
func (t *Trail) Clear() {
	t.hasHovered = false
	t.hovered = CellID{}
	t.entries = t.entries[:0]
}

// HasHovered reports whether a cell is currently held lit under the pointer.
func (t *Trail) HasHovered() bool { return t.hasHovered }

// Hovered returns the currently hovered cell ID when HasHovered is true.
func (t *Trail) Hovered() CellID { return t.hovered }

// Entries returns the active lit and fading cells for painting.
func (t *Trail) Entries() []TrailEntry { return t.entries }

// SetHover updates the hovered cell at timestamp now. Leaving a hovered cell
// stamps its departure time so its full fade duration begins on exit.
func (t *Trail) SetHover(id CellID, ok bool, now time.Time) {
	if t.hasHovered && (!ok || t.hovered != id) {
		t.upsert(t.hovered, now)
	}
	if !ok {
		t.hasHovered = false
		t.hovered = CellID{}
		return
	}
	t.hasHovered = true
	t.hovered = id
	t.upsert(id, now)
}

// Prune removes expired trail entries at now and reports whether at least one
// non-hovered cell is still decaying and needs another paint frame.
func (t *Trail) Prune(now time.Time, fadeDuration time.Duration) (needsFrame bool) {
	if fadeDuration <= 0 {
		fadeDuration = DefaultFadeDuration
	}
	n := 0
	for i := range t.entries {
		e := t.entries[i]
		if t.hasHovered && e.ID == t.hovered {
			e.LitAt = now
			t.entries[n] = e
			n++
			continue
		}
		dt := now.Sub(e.LitAt)
		if dt < 0 {
			e.LitAt = now
			t.entries[n] = e
			n++
			needsFrame = true
			continue
		}
		if dt >= fadeDuration {
			continue
		}
		t.entries[n] = e
		n++
		needsFrame = true
	}
	t.entries = t.entries[:n]
	return needsFrame
}

func (t *Trail) upsert(id CellID, now time.Time) {
	for i := range t.entries {
		if t.entries[i].ID == id {
			t.entries[i].LitAt = now
			return
		}
	}
	if len(t.entries) < maxTrailEntries {
		t.entries = append(t.entries, TrailEntry{ID: id, LitAt: now})
		return
	}
	// Evict the oldest entry when full (existing IDs already returned above).
	evict := 0
	for i := 1; i < len(t.entries); i++ {
		if t.entries[i].LitAt.Before(t.entries[evict].LitAt) {
			evict = i
		}
	}
	t.entries[evict] = TrailEntry{ID: id, LitAt: now}
}

func finite32(v float32) bool {
	return v-v == 0
}

func finitePositive32(v float32) bool {
	return v > 0 && v-v == 0
}
