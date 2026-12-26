package paintutil

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ValueScale maps normalized [0, 1] activity values and discrete 0..4 intensity
// levels between a resolved neutral Base color and a resolved accent color.
// Appearance-driven roles and blend parameters are precomputed once in
// NewValueScale from tok.ValueScale() so hot paint loops only normalize values
// and mix colors.
type ValueScale struct {
	// Base is the resolved neutral zero-activity fill color.
	Base s.Color
	// EmptyFacet is the resolved neutral fill color for known-zero or empty facets.
	EmptyFacet s.Color
	// LegendZeroBorder is the optional resolved perimeter border color for the
	// zero-level legend swatch; zero alpha means no border.
	LegendZeroBorder s.Color
	// ZeroOutline reports whether zero-activity cells require a perimeter hairline
	// on flat resting surfaces.
	ZeroOutline bool

	accent        s.Color
	floorWeight   float32
	shadeTarget   s.Color
	shadeStrength float32
}

// NewValueScale resolves the theme's ValueScale recipe and optional accent
// against native (when non-nil), falling back to defaultAccent when accent is
// unset or transparent.
func NewValueScale(tok *theme.Tokens, native *ui.Theme, accent, defaultAccent s.Color) ValueScale {
	if tok == nil {
		tok = theme.TokensPtrFor(native)
	}
	if native == nil {
		native = tok.Native
	}
	spec := tok.ValueScale()
	resolvedAccent := Color(native, accent)
	if !resolvedAccent.IsSet() || resolvedAccent.A == 0 {
		resolvedAccent = Color(native, defaultAccent)
	}
	return ValueScale{
		Base:             Color(native, spec.Base),
		EmptyFacet:       Color(native, spec.EmptyFacet),
		LegendZeroBorder: Color(native, spec.LegendZeroBorder),
		ZeroOutline:      spec.ZeroOutline,
		accent:           resolvedAccent,
		floorWeight:      spec.FloorWeight,
		shadeTarget:      Color(native, spec.ShadeTarget),
		shadeStrength:    spec.ShadeStrength,
	}
}

// Value maps a normalized activity value onto the shared scale.
// NaN and nonpositive values return Base; +Inf and values >= 1 return Accent.
func (v ValueScale) Value(norm float32) s.Color {
	if !(norm > 0) {
		return v.Base
	}
	if norm >= 1 {
		return v.accent
	}
	return v.Base.Mix(v.accent, v.floorWeight+(1-v.floorWeight)*norm)
}

// Level maps a discrete 0..4 intensity level onto the shared scale by sampling
// Value at level/4. Level 0 returns Base and level 4 returns Accent.
func (v ValueScale) Level(level int) s.Color {
	if level <= 0 {
		return v.Base
	}
	if level >= 4 {
		return v.accent
	}
	return v.Value(float32(level) / 4)
}

// Levels returns the five discrete intensity colors for levels 0 through 4.
func (v ValueScale) Levels() [5]s.Color {
	var out [5]s.Color
	for i := range out {
		out[i] = v.Level(i)
	}
	return out
}

// Shade darkens a facet fill according to its lighting factor in [0, 1],
// mixing toward the precomputed shade target. NaN and values >= 1 return fill.
func (v ValueScale) Shade(fill s.Color, shade float32) s.Color {
	if !(shade < 1) {
		return fill
	}
	if shade < 0 {
		shade = 0
	}
	return fill.Mix(v.shadeTarget, (1-shade)*v.shadeStrength)
}
