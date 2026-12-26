package metercore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// WaveSampleCount is the fixed sample count along the quota pool liquid contour.
	WaveSampleCount = 29
	// RestingWavePhase is the idle liquid wave phase in radians.
	RestingWavePhase = 0.55
)

// PoolGeometry holds all concentric ring, interior basin, corner badge, and
// arc bounds for a compact quota pool indicator.
type PoolGeometry struct {
	Valid          bool
	Side           float32
	CX, CY, Half   float32
	RingStroke     float32
	RingR          float32
	InnerGap       float32
	InnerR         float32
	InnerRect      Rect
	RingRect       Rect
	HasCornerBadge bool
	BadgeCX        float32
	BadgeCY        float32
	BadgeR         float32
	BadgeHaloR     float32
	BadgeRect      Rect
	BadgeHaloRect  Rect
	BadgeIconRect  Rect
	LogoIconRect   Rect
	ArcStart       float64
	ArcSpan        float64
	CrestStroke    float32
	DepletedBarH   float32
}

// ComputePoolGeometry calculates the concentric ring, interior basin, and
// optional corner-badge clearance geometry within r.
func ComputePoolGeometry(r Rect, cornerBadge bool) PoolGeometry {
	if !IsFinite32(r.X) || !IsFinite32(r.Y) || !FinitePositive32(r.W) || !FinitePositive32(r.H) {
		return PoolGeometry{}
	}
	side := min(r.W, r.H)
	if side < 16 {
		return PoolGeometry{}
	}
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	half := side / 2

	ringStroke := kernelbase.Clamp32(side*0.052, 1.5, 3.0)
	ringR := half - ringStroke/2 - 0.5
	if ringR <= 4 {
		return PoolGeometry{}
	}
	innerGap := kernelbase.Clamp32(side*0.058, 1.8, 3.4)
	innerR := ringR - ringStroke/2 - innerGap
	if innerR <= 3 {
		return PoolGeometry{}
	}

	g := PoolGeometry{
		Valid:          true,
		Side:           side,
		CX:             cx,
		CY:             cy,
		Half:           half,
		RingStroke:     ringStroke,
		RingR:          ringR,
		InnerGap:       innerGap,
		InnerR:         innerR,
		InnerRect:      Rect{X: cx - innerR, Y: cy - innerR, W: innerR * 2, H: innerR * 2},
		RingRect:       Rect{X: cx - half + 0.5, Y: cy - half + 0.5, W: side - 1, H: side - 1},
		HasCornerBadge: cornerBadge,
		ArcStart:       -math.Pi / 2,
		ArcSpan:        2 * math.Pi,
		CrestStroke:    kernelbase.Clamp32(side*0.022, 0.75, 1.25),
		DepletedBarH:   kernelbase.Clamp32(innerR*0.18, 2.0, 3.8),
	}

	logoSide := kernelbase.Clamp32(innerR*1.12, 11, 36)
	g.LogoIconRect = Rect{
		X: cx - logoSide/2,
		Y: cy - logoSide/2,
		W: logoSide,
		H: logoSide,
	}

	if cornerBadge {
		badgeR := kernelbase.Clamp32(side*0.215, 5.8, 17.5)
		maxDist := (half - badgeR - 0.35) / float32(math.Sqrt2*0.5)
		dist := min(ringR*0.92, maxDist)
		badgeCX := cx + dist*float32(math.Cos(-math.Pi/4))
		badgeCY := cy + dist*float32(math.Sin(-math.Pi/4))

		clearance := float64(badgeR + ringStroke*0.5 + kernelbase.Clamp32(side*0.05, 1.6, 3.2))
		gapHalf := math.Asin(min(0.82, clearance/max(1.0, float64(ringR))))
		gapHalf = max(0.56, min(0.84, gapHalf))

		isoStroke := kernelbase.Clamp32(side*0.042, 1.2, 2.2)
		haloR := badgeR + isoStroke
		iconSide := badgeR * 1.24

		g.BadgeCX = badgeCX
		g.BadgeCY = badgeCY
		g.BadgeR = badgeR
		g.BadgeHaloR = haloR
		g.BadgeRect = Rect{X: badgeCX - badgeR, Y: badgeCY - badgeR, W: badgeR * 2, H: badgeR * 2}
		g.BadgeHaloRect = Rect{X: badgeCX - haloR, Y: badgeCY - haloR, W: haloR * 2, H: haloR * 2}
		g.BadgeIconRect = Rect{X: badgeCX - iconSide/2, Y: badgeCY - iconSide/2, W: iconSide, H: iconSide}
		g.ArcStart = -math.Pi/4 + gapHalf
		g.ArcSpan = 2*math.Pi - 2*gapHalf
	}

	return g
}

// SecondaryArcKind selects how the outer secondary cycle ring is stroked.
type SecondaryArcKind uint8

const (
	// SecondaryArcNone draws no filled secondary arc (only the base track).
	SecondaryArcNone SecondaryArcKind = iota
	// SecondaryArcDashedUnknown draws a dashed unknown-state ring.
	SecondaryArcDashedUnknown
	// SecondaryArcFullCircle draws a closed 360-degree stroke.
	SecondaryArcFullCircle
	// SecondaryArcPartial draws an open arc from StartAngle to EndAngle.
	SecondaryArcPartial
	// SecondaryArcDepletedDanger draws a minimal alert stub for depleted danger pools.
	SecondaryArcDepletedDanger
)

// SecondaryArcSpec describes the resolved angle range and kind for the outer cycle ring.
type SecondaryArcSpec struct {
	Kind       SecondaryArcKind
	StartAngle float64
	EndAngle   float64
}

// ResolveSecondaryArc determines how to render the outer secondary cycle arc.
func ResolveSecondaryArc(arcStart, arcSpan float64, frac float32, tier HealthTier, cornerBadge bool) SecondaryArcSpec {
	if tier == HealthUnknown {
		if cornerBadge {
			return SecondaryArcSpec{Kind: SecondaryArcDashedUnknown, StartAngle: arcStart, EndAngle: arcStart + arcSpan}
		}
		return SecondaryArcSpec{Kind: SecondaryArcDashedUnknown, StartAngle: -math.Pi / 2, EndAngle: 1.5 * math.Pi}
	}
	f := Clamp01Float32(frac)
	if !cornerBadge && f >= 0.996 {
		return SecondaryArcSpec{Kind: SecondaryArcFullCircle, StartAngle: arcStart, EndAngle: arcStart + arcSpan}
	}
	if f > 0.004 {
		return SecondaryArcSpec{
			Kind:       SecondaryArcPartial,
			StartAngle: arcStart,
			EndAngle:   arcStart + arcSpan*float64(f),
		}
	}
	if tier == HealthDanger {
		stub := 0.26
		if cornerBadge {
			stub = 0.24
		}
		return SecondaryArcSpec{
			Kind:       SecondaryArcDepletedDanger,
			StartAngle: arcStart,
			EndAngle:   arcStart + stub,
		}
	}
	return SecondaryArcSpec{Kind: SecondaryArcNone}
}

// SampleArc samples polyline vertices for a circular arc from startAngle to
// endAngle into dst, reusing dst capacity to avoid per-frame allocations.
func SampleArc(dst [][2]float32, cx, cy, radius float32, startAngle, endAngle float64, dashed bool) [][2]float32 {
	dst = dst[:0]
	if !IsFinite32(cx) || !IsFinite32(cy) || !FinitePositive32(radius) || !IsFinite(startAngle) || !IsFinite(endAngle) {
		return dst
	}
	span := endAngle - startAngle
	if span <= 0 {
		return dst
	}
	if span > 2*math.Pi {
		span = 2 * math.Pi
	}
	minSteps := 6
	if dashed {
		minSteps = 8
	}
	steps := max(minSteps, int(math.Ceil(span/(2*math.Pi)*96)))
	if cap(dst) < steps+1 {
		dst = make([][2]float32, 0, steps+1)
	}
	for i := 0; i <= steps; i++ {
		angle := startAngle + span*float64(i)/float64(steps)
		x := cx + radius*float32(math.Cos(angle))
		y := cy + radius*float32(math.Sin(angle))
		dst = append(dst, [2]float32{x, y})
	}
	return dst
}

const (
	emptyLiquidLevel = 0.001
	fullLiquidLevel  = 0.985
)

// VisualLiquidFraction enforces the 9% minimum visible reserve floor for tiny
// non-zero values and reports whether the liquid surface is partially open.
func VisualLiquidFraction(frac float32) (visualFrac float32, partial bool) {
	visualFrac = Clamp01Float32(frac)
	if visualFrac > emptyLiquidLevel && visualFrac < 0.09 {
		visualFrac = 0.09
	}
	return visualFrac, visualFrac < fullLiquidLevel
}

// WaveAmplitude computes the damped liquid wave amplitude from inner basin
// radius, visual fill fraction, and transient ripple energy.
func WaveAmplitude(innerR, visualFrac, waveEnergy float32) float32 {
	if !FinitePositive32(innerR) {
		return 0
	}
	vf := Clamp01Float32(visualFrac)
	energy := Clamp01Float32(waveEnergy)
	envelope := float32(math.Sin(math.Pi * float64(vf)))
	baseAmp := kernelbase.Clamp32(innerR*0.095, 0.9, 2.8) * envelope
	return baseAmp * (0.65 + 0.55*energy)
}

// SampleWave populates samples with the dual-harmonic liquid surface contour
// inside box without allocating.
func SampleWave(samples *[WaveSampleCount][2]float32, box Rect, frac float32, phase float64, amp float32) {
	waterY := box.Y + box.H*(1-frac)
	left, width := box.X-2, box.W+4
	for i := range samples {
		u := float64(i) / float64(len(samples)-1)
		x := left + width*float32(u)
		wave := math.Sin(u*2*math.Pi+phase)*0.78 + math.Sin(u*4*math.Pi-phase*0.7+0.6)*0.22
		samples[i] = [2]float32{x, waterY + amp*float32(wave)}
	}
}

// WaveClosePoints returns the bottom-right and bottom-left closing vertices for
// a liquid wave polygon inside box.
func WaveClosePoints(box Rect) (bottomRight, bottomLeft [2]float32) {
	left, width, bottom := box.X-2, box.W+4, box.Y+box.H+2
	return [2]float32{left + width, bottom}, [2]float32{left, bottom}
}

// RippleState manages the bounded transient wave ripple triggered by level
// changes or pointer entry on a quota pool indicator.
type RippleState struct {
	Initialized   bool
	LastPrimary   float32
	LastSecondary float32
	WasHovered    bool
	RippleStart   time.Time
}

// Settle snaps RippleState to rest with zero active animation.
func (s *RippleState) Settle(primary, secondary float32, hovered bool) {
	*s = RippleState{
		Initialized:   true,
		LastPrimary:   primary,
		LastSecondary: secondary,
		WasHovered:    hovered,
	}
}

// Step advances the transient ripple at now over rippleDuration and returns the
// phase increment, normalized wave energy [0, 1], and whether another frame is needed.
func (s *RippleState) Step(now time.Time, rippleDuration time.Duration, primary, secondary float32, hovered, primaryUnknown bool) (phaseDelta float64, energy float32, active bool) {
	if !s.Initialized || primaryUnknown {
		s.Settle(primary, secondary, hovered)
		return 0, 0, false
	}
	changed := math.Abs(float64(primary-s.LastPrimary)) > 0.002 || math.Abs(float64(secondary-s.LastSecondary)) > 0.002
	// These are target levels. A transition across a visibility boundary
	// can still show liquid while the displayed level catches up.
	partial := primary < fullLiquidLevel
	visible := primary > emptyLiquidLevel && partial
	crossed := (primary > emptyLiquidLevel) != (s.LastPrimary > emptyLiquidLevel) || partial != (s.LastPrimary < fullLiquidLevel)
	if visible && hovered && !s.WasHovered || changed && (visible || crossed) {
		s.RippleStart = now
	}
	if changed {
		s.LastPrimary, s.LastSecondary = primary, secondary
	}
	s.WasHovered = hovered
	if s.RippleStart.IsZero() || rippleDuration <= 0 {
		s.RippleStart = time.Time{}
		return 0, 0, false
	}
	elapsed := now.Sub(s.RippleStart)
	if elapsed < 0 || elapsed >= rippleDuration {
		s.RippleStart = time.Time{}
		return 0, 0, false
	}
	remain := 1 - elapsed.Seconds()/rippleDuration.Seconds()
	// The resting surface has nonzero amplitude, so ease the phase back
	// to its resting value along with the energy.
	energy = float32(remain * remain)
	return elapsed.Seconds() * 5.2 * remain * remain, energy, true
}
