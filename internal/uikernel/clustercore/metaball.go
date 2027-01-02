package clustercore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Circle describes a 2D disc in DIPs.
type Circle struct {
	CX, CY, R float64
}

// Bridge holds the four circle-attachment points and four cubic Bezier control
// points that form a smooth concave liquid bridge between two circles.
//
// The two concave arcs are:
//   - P1A -> P2A with controls (H1A, H2A)
//   - P2B -> P1B with controls (H2B, H1B)
//
// Tension lies in (0, 1] and decays smoothly to zero as the circles approach
// separation, allowing strokes along the concave arcs to taper before snap-off.
type Bridge struct {
	Valid   bool
	P1A     Point
	P1B     Point
	P2A     Point
	P2B     Point
	H1A     Point
	H2A     Point
	H2B     Point
	H1B     Point
	Tension float64
}

const (
	// DefaultBridgeSpread controls the base attachment angle ratio along each
	// circle's outer tangents.
	DefaultBridgeSpread = 0.52
	// DefaultHandleLenRate scales cubic Bezier handle lengths for concave necks.
	DefaultHandleLenRate = 2.35
)

// ComputeBridge calculates a smooth tangent-continuous Bezier metaball bridge
// connecting circle a and circle b when their center distance is below maxDist.
// Returns Bridge{Valid: false} when either circle is degenerate, one contains
// the other, or the gap exceeds maxDist.
func ComputeBridge(a, b Circle, maxDist, spread, handleRate float64) Bridge {
	if !isFinite(a.CX) || !isFinite(a.CY) || !isFinite(a.R) ||
		!isFinite(b.CX) || !isFinite(b.CY) || !isFinite(b.R) {
		return Bridge{}
	}
	r1, r2 := a.R, b.R
	if r1 <= 0.5 || r2 <= 0.5 {
		return Bridge{}
	}
	if !isFinite(spread) || spread <= 0 || spread >= 1 {
		spread = DefaultBridgeSpread
	}
	if !isFinite(handleRate) || handleRate <= 0 {
		handleRate = DefaultHandleLenRate
	}
	sumR := r1 + r2
	if !isFinite(sumR) {
		return Bridge{}
	}
	if !isFinite(maxDist) || maxDist <= 0 {
		maxDist = sumR * 1.48
	} else if maxDist <= sumR {
		return Bridge{}
	}

	dx := b.CX - a.CX
	dy := b.CY - a.CY
	d := math.Hypot(dx, dy)
	// Skip when one circle completely encloses the other or they are too far.
	if d <= math.Abs(r1-r2)+1e-3 || d >= maxDist {
		return Bridge{}
	}

	var u1, u2 float64
	if d < sumR {
		cos1 := clamp((r1*r1+d*d-r2*r2)/(2*r1*d), -1, 1)
		cos2 := clamp((r2*r2+d*d-r1*r1)/(2*r2*d), -1, 1)
		u1 = math.Acos(cos1)
		u2 = math.Acos(cos2)
	}

	// Smoothly taper neck width to zero across the separation span [sumR, maxDist]
	// so the bridge thins into a thread before snapping instead of popping out.
	tension := 1.0
	if d > sumR {
		tension = 1.0 - kernelbase.Smoothstep64(sumR, maxDist, d)
		if tension <= 1e-3 {
			return Bridge{}
		}
	}

	angleCenter := math.Atan2(dy, dx)
	maxSpread := math.Acos(clamp((r1-r2)/d, -1, 1))
	vEff := spread * tension

	theta1 := u1 + (maxSpread-u1)*vEff
	theta2 := u2 + (math.Pi-u2-maxSpread)*vEff

	a1a := angleCenter + theta1
	a1b := angleCenter - theta1
	a2a := angleCenter + math.Pi - theta2
	a2b := angleCenter - math.Pi + theta2

	p1a := pointOnCircle(a, a1a)
	p1b := pointOnCircle(a, a1b)
	p2a := pointOnCircle(b, a2a)
	p2b := pointOnCircle(b, a2b)

	chord := math.Hypot(p1a.X-p2a.X, p1a.Y-p2a.Y)
	d2 := math.Min(vEff*handleRate, chord/sumR)
	d2 *= math.Min(1.0, (2.0*d)/sumR)
	// Prevent handle loops during the final thin-filament phase.
	maxHandle := chord * 0.48
	len1 := math.Min(r1*d2, maxHandle)
	len2 := math.Min(r2*d2, maxHandle)

	// Bound inward-pointing tangent handles so each concave Bezier arc stays
	// strictly on its own side of the center-to-center axis as the neck thins.
	if sn1, cs1 := math.Sincos(theta1); cs1 > 0 {
		len1 = math.Min(len1, (r1*sn1)/cs1)
	}
	if sn2, cs2 := math.Sincos(theta2); cs2 > 0 {
		len2 = math.Min(len2, (r2*sn2)/cs2)
	}

	h1a := offsetPolar(p1a, a1a-math.Pi/2, len1)
	h2a := offsetPolar(p2a, a2a+math.Pi/2, len2)
	h2b := offsetPolar(p2b, a2b-math.Pi/2, len2)
	h1b := offsetPolar(p1b, a1b+math.Pi/2, len1)

	if !isFinite(tension) ||
		!pointFinite(p1a) || !pointFinite(p1b) || !pointFinite(p2a) || !pointFinite(p2b) ||
		!pointFinite(h1a) || !pointFinite(h2a) || !pointFinite(h2b) || !pointFinite(h1b) {
		return Bridge{}
	}

	return Bridge{
		Valid:   true,
		P1A:     p1a,
		P1B:     p1b,
		P2A:     p2a,
		P2B:     p2b,
		H1A:     h1a,
		H2A:     h2a,
		H2B:     h2b,
		H1B:     h1b,
		Tension: tension,
	}
}

func pointFinite(p Point) bool {
	return isFinite(p.X) && isFinite(p.Y)
}

const settledBridgeGapFactor = 0.70

func pairBridgeLimit(baseLimit float64, settledA, settledB Circle) float64 {
	sumR := settledA.R + settledB.R
	d := distCircles(settledA, settledB)
	if !isFinite(sumR) || !isFinite(d) || d <= sumR+1e-6 {
		return 0
	}
	limit := sumR + (d-sumR)*settledBridgeGapFactor
	if isFinite(baseLimit) && baseLimit > 0 && baseLimit < limit {
		limit = baseLimit
	}
	if limit <= sumR+1e-6 {
		return 0
	}
	return limit
}

// BridgePairsInto appends all active liquid bridges into dst[:0], reusing the
// backing array to avoid per-frame allocations during animated paints.
// When settledItems matches items in length and settledTrigger.R > 0, each
// participating pair's detachment distance is capped against its settled
// target circles so bridges thin and detach smoothly before items come to rest.
// Fan and corner layouts bridge each item to the trigger and also allow brief
// neighbor merging while circles emerge together; line layouts chain bridges
// sequentially along the drop column (trigger -> item[0] -> item[1] -> ...).
func BridgePairsInto(dst []Bridge, trigger Circle, items []Circle, settledTrigger Circle, settledItems []Circle, isLine bool, maxDist float64) []Bridge {
	bridges := dst[:0]
	if len(items) == 0 {
		return bridges
	}
	hasSettled := len(settledItems) == len(items) && settledTrigger.R > 0
	add := func(a, b Circle, targetA, targetB Circle, limit float64) {
		if hasSettled {
			limit = pairBridgeLimit(limit, targetA, targetB)
			if limit <= 0 {
				return
			}
		}
		if br := ComputeBridge(a, b, limit, DefaultBridgeSpread, DefaultHandleLenRate); br.Valid {
			bridges = append(bridges, br)
		}
	}

	if isLine {
		for i, it := range items {
			var curT Circle
			if hasSettled {
				curT = settledItems[i]
			}
			if i == 0 {
				add(trigger, it, settledTrigger, curT, maxDist)
				continue
			}
			var prevT Circle
			if hasSettled {
				prevT = settledItems[i-1]
			}
			add(items[i-1], it, prevT, curT, maxDist)
			if distCircles(trigger, it) < distCircles(items[i-1], it) {
				add(trigger, it, settledTrigger, curT, maxDist)
			}
		}
		return bridges
	}

	neighborMax := maxDist * 0.88
	for i, it := range items {
		var curT Circle
		if hasSettled {
			curT = settledItems[i]
		}
		add(trigger, it, settledTrigger, curT, maxDist)
		if i > 0 {
			var prevT Circle
			if hasSettled {
				prevT = settledItems[i-1]
			}
			add(items[i-1], it, prevT, curT, neighborMax)
		}
	}
	return bridges
}

func distCircles(a, b Circle) float64 {
	return math.Hypot(b.CX-a.CX, b.CY-a.CY)
}

func pointOnCircle(c Circle, angle float64) Point {
	sn, cs := math.Sincos(angle)
	return Point{
		X: c.CX + c.R*cs,
		Y: c.CY + c.R*sn,
	}
}

func offsetPolar(p Point, angle, dist float64) Point {
	sn, cs := math.Sincos(angle)
	return Point{
		X: p.X + dist*cs,
		Y: p.Y + dist*sn,
	}
}
