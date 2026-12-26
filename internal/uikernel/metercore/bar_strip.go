package metercore

import "math"

const (
	// DefaultBarStripHeight is the default vertical bar track height in DIPs.
	DefaultBarStripHeight float32 = 38

	// DefaultBarStripBarWidth is the default vertical bar track width in DIPs.
	DefaultBarStripBarWidth float32 = 16

	// DefaultBarStripMinTileWidth is the default minimum tile width in DIPs.
	DefaultBarStripMinTileWidth float32 = 52

	// DefaultBarStripMaxTileWidth is the default maximum tile width in DIPs.
	DefaultBarStripMaxTileWidth float32 = 96

	// MinBarStripPositiveShare keeps small strictly positive bars visually distinct from zero.
	MinBarStripPositiveShare float32 = 0.08
)

// BarStripDimensions holds normalized vertical bar and tile dimensions in DIPs.
type BarStripDimensions struct {
	BarHeight    float32
	BarWidth     float32
	MinTileWidth float32
	MaxTileWidth float32
}

// ResolveBarStripDimensions normalizes optional dimensions to positive defaults
// and ensures MaxTileWidth is never smaller than MinTileWidth.
func ResolveBarStripDimensions(barHeight, minTileWidth, maxTileWidth float32) BarStripDimensions {
	dims := BarStripDimensions{
		BarHeight:    PositiveOr(barHeight, DefaultBarStripHeight),
		BarWidth:     DefaultBarStripBarWidth,
		MinTileWidth: PositiveOr(minTileWidth, DefaultBarStripMinTileWidth),
		MaxTileWidth: PositiveOr(maxTileWidth, DefaultBarStripMaxTileWidth),
	}
	if dims.MaxTileWidth < dims.MinTileWidth {
		dims.MaxTileWidth = dims.MinTileWidth
	}
	return dims
}

// BarStripSample holds the numeric observation and optional projection for one tile.
type BarStripSample struct {
	Value      float64
	Projection float64
	Unknown    bool
}

// BarStripShare holds normalized [0, 1] observed and projected vertical fill ratios.
type BarStripShare struct {
	Observed  float32
	Projected float32
	Known     bool
}

// BarStripScale resolves the shared positive denominator across samples.
// When explicitScale is finite and strictly positive, it is returned directly.
// Otherwise it returns the largest finite positive known Value or any finite
// positive Projection, including projections for unknown observations, or 0.
func BarStripScale(samples []BarStripSample, explicitScale float64) float64 {
	if FinitePositive(explicitScale) {
		return explicitScale
	}
	high := 0.0
	for i := range samples {
		s := samples[i]
		if !s.Unknown && FinitePositive(s.Value) && s.Value > high {
			high = s.Value
		}
		if FinitePositive(s.Projection) && s.Projection > high {
			high = s.Projection
		}
	}
	return high
}

// ComputeBarStripShare normalizes one sample against scale into [0, 1] vertical
// shares. Unknown, negative, or non-finite values yield Observed=0 and Known=false.
// Strictly positive values receive at least MinBarStripPositiveShare when scale
// is positive. Valid projections strictly taller than the observed share extend
// the bar upward, even when the observation itself is unknown.
func ComputeBarStripShare(sample BarStripSample, scale float64) BarStripShare {
	known := !sample.Unknown && IsFinite(sample.Value) && sample.Value >= 0
	if !FinitePositive(scale) {
		return BarStripShare{Known: known}
	}
	ratioOf := func(v float64) float32 {
		if v >= scale {
			return 1
		}
		return max(MinBarStripPositiveShare, float32(Clamp01(v/scale)))
	}
	var out BarStripShare
	out.Known = known
	if known && sample.Value > 0 {
		out.Observed = ratioOf(sample.Value)
	}
	if FinitePositive(sample.Projection) {
		if !known || sample.Projection > sample.Value {
			proj := ratioOf(sample.Projection)
			if proj > out.Observed {
				out.Projected = proj
			}
		}
	}
	return out
}

// BarStripFillHeights computes pixel-safe observed and projected fill heights
// inside a vertical track of height trackH.
func BarStripFillHeights(share BarStripShare, trackH float32) (observedH, projectedH float32) {
	if !FinitePositive32(trackH) {
		return 0, 0
	}
	if share.Observed > 0 {
		observedH = float32(math.Min(float64(trackH), float64(trackH*share.Observed)))
	}
	if share.Projected > share.Observed {
		projectedH = float32(math.Min(float64(trackH), float64(trackH*share.Projected)))
	}
	return observedH, projectedH
}
