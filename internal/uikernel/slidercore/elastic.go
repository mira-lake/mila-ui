package slidercore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Elastic rubber-band stretch constants in DIP.
const (
	ElasticMaxPullDIP   float64 = 12
	ElasticPullScaleDIP float64 = 48
)

// ElasticMetrics groups the bar height, width, clearance, and Gaussian wave
// parameters for standard or slim elastic slider presets.
type ElasticMetrics struct {
	EmptyH           float32
	FilledH          float32
	CursorBoost      float32
	HoverPeakH       float32
	WakeMaxBoost     float32
	MaxBarH          float32
	MarkerH          float32
	MarkerHoverBoost float32
	PressBoost       float32
	MaxBarW          float32
	MinBarW          float32
	WidthRatio       float32
	MinPitch         float32
	MarkerExtraW     float32
	CursorSigma2     float64
	HoverSigma2      float64
}

// ElasticPresetMetrics returns the layout and wave metrics for standard or
// slim elastic slider density.
func ElasticPresetMetrics(slim bool) ElasticMetrics {
	if slim {
		return ElasticMetrics{
			EmptyH:           13,
			FilledH:          18,
			CursorBoost:      3.5,
			HoverPeakH:       25,
			WakeMaxBoost:     7.5,
			MaxBarH:          28,
			MarkerH:          36,
			MarkerHoverBoost: 2,
			PressBoost:       2,
			MaxBarW:          3.0,
			MinBarW:          1.1,
			WidthRatio:       0.38,
			MinPitch:         3.0,
			MarkerExtraW:     0.5,
			CursorSigma2:     4.2,
			HoverSigma2:      16.5,
		}
	}
	return ElasticMetrics{
		EmptyH:           16,
		FilledH:          22,
		CursorBoost:      4,
		HoverPeakH:       29,
		WakeMaxBoost:     9,
		MaxBarH:          33,
		MarkerH:          40,
		MarkerHoverBoost: 2,
		PressBoost:       2,
		MaxBarW:          4.2,
		MinBarW:          1.5,
		WidthRatio:       0.40,
		MinPitch:         3.6,
		MarkerExtraW:     0.6,
		CursorSigma2:     3.6,
		HoverSigma2:      11.5,
	}
}

// ElasticRubberBandPull maps pointer overshoot outside [0, width] to a bounded
// asymptotic rubber-band stretch within [-12, +12] DIP. Non-finite localX
// values preserve sign at the 12 DIP asymptote for infinities and return 0 for NaN.
func ElasticRubberBandPull(localX, width float32) float32 {
	if !IsFinite32(width) || width <= 0 {
		return 0
	}
	fx := float64(localX)
	if math.IsNaN(fx) {
		return 0
	}
	if math.IsInf(fx, 0) {
		return float32(math.Copysign(ElasticMaxPullDIP, fx))
	}
	clamped := max(float32(0), min(width, localX))
	outside := fx - float64(clamped)
	if outside == 0 {
		return 0
	}
	stretch := ElasticMaxPullDIP * (1 - ElasticPullScaleDIP/(ElasticPullScaleDIP+math.Abs(outside)))
	return float32(math.Copysign(stretch, outside))
}

// ElasticFrameInput carries the per-frame layout and animation channels needed
// to advance an elastic slider's wake and compute its painted bars.
type ElasticFrameInput struct {
	Now      time.Time
	Rect     Rect
	Segments int
	Metrics  ElasticMetrics
	At       float32
	Pointer  float32
	Bloom    float32
	Hold     float32
	Pull     float32
	RTL      bool
	Disabled bool
	Still    bool
}

// ElasticBar describes one visible tick bar computed for an elastic slider frame.
type ElasticBar struct {
	Rect         Rect
	Rounding     float32
	Alpha        float32
	RestCrest    float32
	LitFrac      float32
	UnfilledGlow float32
	FilledGlow   float32
}

// ElasticFrameLayout holds the computed track, marker, and animation state for
// one painted elastic slider frame.
type ElasticFrameLayout struct {
	Valid        bool
	DrawSegments int
	TrackX       float32
	TrackW       float32
	MarkerRect   Rect
	MarkerRadius float32
	FocusRect    Rect
	Animating    bool
}

// ComputeElasticFrame advances wake (when non-nil) and appends all visible
// tick bars for the frame into dst, reusing caller capacity with zero heap
// allocations.
func ComputeElasticFrame(in ElasticFrameInput, wake *ElasticWake, dst []ElasticBar) (ElasticFrameLayout, []ElasticBar) {
	r := in.Rect
	if !IsFinite32(r.X) || !IsFinite32(r.Y) || !IsFinite32(r.W) || !IsFinite32(r.H) ||
		!IsFinite32(r.X+r.W) || !IsFinite32(r.Y+r.H) || !IsFinite32(r.W+float32(ElasticMaxPullDIP)) ||
		r.W <= 0 || r.H <= 0 {
		return ElasticFrameLayout{}, dst
	}
	segments := max(1, min(ElasticMaxSegments, in.Segments))
	m := in.Metrics
	drawSegments := ElasticDrawSegments(segments, r.W, m.MinPitch)
	count := float32(drawSegments)

	at := kernelbase.Clamp01(in.At)
	pointer := kernelbase.Clamp01(in.Pointer)
	drawBloom := kernelbase.Clamp01(in.Bloom)
	drawHold := kernelbase.Clamp01(in.Hold)
	drawPull := kernelbase.FiniteOrZero32(in.Pull)
	maxPull := float32(ElasticMaxPullDIP)
	drawPull = max(-maxPull, min(maxPull, drawPull))

	restPitch := r.W / count
	barW := min(m.MaxBarW, max(m.MinBarW, restPitch*m.WidthRatio))
	if maxAllowed := restPitch - 1; maxAllowed < barW {
		barW = max(float32(0), maxAllowed)
	}
	rounding := barW / 2

	trackX := r.X + min(float32(0), drawPull)
	trackW := r.W + max(drawPull, -drawPull)
	pitch := trackW / count
	markerW := min(r.W, barW+m.MarkerExtraW)
	markerX := trackX + max(markerW/2, min(trackW-markerW/2, at*trackW))
	midY := r.Y + float32(math.Floor(float64(r.H/2)))

	densityScale := float64(drawSegments) / float64(segments)
	scaledCursorSigma2 := max(1.0, m.CursorSigma2*densityScale*densityScale)
	scaledHoverSigma2 := max(1.5, m.HoverSigma2*densityScale*densityScale)
	cursorIdx := at*count - 0.5
	pointerIdx := pointer*count - 0.5
	snapCenter := drawPull == 0 && pitch >= barW+1.5
	touchDist := (markerW + barW) / 2
	fullGap := min(float32(0.4), max(float32(0.15), (pitch-markerW-barW)*0.45))
	const hideGap float32 = -0.5

	animating := false
	if wake != nil {
		animating = wake.Advance(in.Now, drawSegments, trackX, trackW, pitch, markerW, markerX, in.RTL, in.Still)
	}

	if barW > 0 {
		for i := range drawSegments {
			rawCX := trackX + (float32(i)+0.5)*pitch
			edgeGap := max(rawCX-markerX, markerX-rawCX) - touchDist
			if edgeGap <= hideGap {
				continue
			}
			cx := rawCX
			if snapCenter && edgeGap >= fullGap {
				cx = float32(math.Round(float64(rawCX)))
			}
			vis := float32(1)
			if edgeGap < fullGap {
				t := (edgeGap - hideGap) / (fullGap - hideGap)
				vis = t * t * (3 - 2*t)
			}
			cDist := float64(float32(i) - cursorIdx)
			restCrest := float32(math.Exp(-cDist * cDist / scaledCursorSigma2))
			hDist := float64(float32(i) - pointerIdx)
			hoverWave := drawBloom * float32(math.Exp(-hDist*hDist/scaledHoverSigma2))
			glow := float32(0)
			if hoverWave > 0 && !in.Disabled {
				glow = float32(math.Pow(float64(max(float32(0), min(float32(1), hoverWave))), 1.3))
			}

			var litFrac, wakeAmt float32
			if wake != nil {
				litFrac = wake.Lit(i)
				wakeAmt = wake.Wake(i)
			} else {
				litFrac = ElasticBarTargetLit(i, trackX, pitch, markerX, in.RTL)
			}
			if in.Disabled {
				wakeAmt = 0
			}

			unfilledGlow := max(glow, wakeAmt*0.32)
			filledGlow := max(glow, wakeAmt*0.55)

			baseH := m.EmptyH + (m.FilledH-m.EmptyH)*litFrac
			restH := baseH + m.CursorBoost*restCrest
			hoverLift := max(float32(0), m.HoverPeakH-restH) * hoverWave
			wakeLift := m.WakeMaxBoost * wakeAmt
			lift := max(hoverLift, wakeLift) + 0.35*min(hoverLift, wakeLift) + m.PressBoost*drawHold
			targetH := min(m.MaxBarH, restH+lift)

			dst = append(dst, ElasticBar{
				Rect: Rect{
					X: cx - barW/2,
					Y: midY - targetH/2,
					W: barW,
					H: targetH,
				},
				Rounding:     rounding,
				Alpha:        vis,
				RestCrest:    restCrest,
				LitFrac:      litFrac,
				UnfilledGlow: unfilledGlow,
				FilledGlow:   filledGlow,
			})
		}
	}

	mDist := float64(cursorIdx - pointerIdx)
	markerWave := drawBloom * float32(math.Exp(-mDist*mDist/scaledHoverSigma2))
	valueH := m.MarkerH + m.MarkerHoverBoost*markerWave + m.PressBoost*drawHold

	layout := ElasticFrameLayout{
		Valid:        true,
		DrawSegments: drawSegments,
		TrackX:       trackX,
		TrackW:       trackW,
		MarkerRect: Rect{
			X: markerX - markerW/2,
			Y: midY - valueH/2,
			W: markerW,
			H: valueH,
		},
		MarkerRadius: markerW / 2,
		FocusRect: Rect{
			X: trackX,
			Y: r.Y,
			W: trackW,
			H: r.H,
		},
		Animating: animating,
	}
	return layout, dst
}

// ElasticCommit tracks deferred commit and cancel-rollback semantics for an
// elastic slider drag preview. The zero value is idle and ready for use.
type ElasticCommit struct {
	active bool
	start  float64
	last   float64
}

// isActive reports whether a pointer drag preview is currently open.
func (c *ElasticCommit) isActive() bool {
	return c.active
}

// Begin starts tracking a new drag preview from startValue.
func (c *ElasticCommit) Begin(startValue float64) {
	c.active = true
	c.start = startValue
	c.last = startValue
}

// Preview records the latest live drag preview value when a gesture is active.
func (c *ElasticCommit) Preview(value float64) {
	if c.active {
		c.last = value
	}
}

// Clear retires any open preview without committing or rolling back.
func (c *ElasticCommit) Clear() {
	c.active = false
}

// Release finishes an open drag preview on pointer release, returning true if
// the host value still matches the previewed value and differs from drag start.
func (c *ElasticCommit) Release(current float64) bool {
	if !c.active {
		return false
	}
	shouldCommit := c.last != c.start && current == c.last
	c.active = false
	return shouldCommit
}

// Abort cancels an open drag preview. If current still matches the previewed
// value and differs from drag start, it returns (start, true) so the host can
// restore the pre-drag value; external host writes are preserved untouched.
func (c *ElasticCommit) Abort(current float64) (restore float64, canceled bool) {
	if !c.active {
		return current, false
	}
	changed := current == c.last && c.last != c.start
	restore = c.start
	c.active = false
	if !changed {
		return current, false
	}
	return restore, true
}
