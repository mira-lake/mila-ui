package paintutil

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ValueScale maps normalized [0, 1] activity values and discrete 0..4 intensity
// levels between a neutral resting Base color and a resolved Accent color.
// Canvas supplies the surrounding backdrop so flat resting surfaces can be
// distinguished from elevated neutral bases via contrast rather than mode flags.
type ValueScale struct {
	// Base is the resolved neutral zero-activity fill color.
	Base s.Color
	// Canvas is the resolved surrounding backdrop color behind Base.
	Canvas s.Color
	// Accent is the resolved peak intensity color.
	Accent s.Color
}

// NewValueScale resolves Base, Canvas, and Accent against native (when non-nil),
// falling back to defaultAccent when Accent is unset or transparent.
func NewValueScale(native *ui.Theme, base, canvas, accent, defaultAccent s.Color) ValueScale {
	accent = Color(native, accent)
	if !accent.IsSet() || accent.A == 0 {
		accent = Color(native, defaultAccent)
	}
	return ValueScale{
		Base:   Color(native, base),
		Canvas: Color(native, canvas),
		Accent: accent,
	}
}

// IsDarkBase reports whether Base sits on the dark half of the luminance range.
func (v ValueScale) IsDarkBase() bool {
	return theme.RelativeLuminance(v.Base) < 0.5
}

// FlatBase reports whether Base cannot be visually distinguished from Canvas
// without a perimeter hairline (for example, flat pure-black resting surfaces).
func (v ValueScale) FlatBase() bool {
	return v.Canvas.IsSet() && v.Canvas.A > 0 && theme.ContrastRatio(v.Base, v.Canvas) < 1.01
}

func (v ValueScale) floorWeight() float32 {
	if v.IsDarkBase() {
		if v.FlatBase() {
			return 0.26
		}
		return 0.18
	}
	return 0.24
}

// Value maps a normalized activity value in [0, 1] onto the shared scale.
// Nonpositive and nonfinite values return Base; values >= 1 return Accent.
func (v ValueScale) Value(norm float32) s.Color {
	if !(norm > 0) || math.IsNaN(float64(norm)) {
		return v.Base
	}
	if norm >= 1 {
		return v.Accent
	}
	floor := v.floorWeight()
	return v.Base.Mix(v.Accent, floor+(1-floor)*norm)
}

// Level maps a discrete 0..4 intensity level onto the shared scale by sampling
// Value at level/4. Level 0 returns Base and level 4 returns Accent.
func (v ValueScale) Level(level int) s.Color {
	if level <= 0 {
		return v.Base
	}
	if level >= 4 {
		return v.Accent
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

// Shade darkens a facet fill according to its lighting factor in [0, 1], mixing
// toward whichever of Base and darkEdge has lower relative luminance so side
// facets darken on both light and dark bases.
func (v ValueScale) Shade(fill, darkEdge s.Color, shade float32) s.Color {
	if shade >= 1 || math.IsNaN(float64(shade)) {
		return fill
	}
	if shade < 0 {
		shade = 0
	}
	target := v.Base
	strength := float32(0.20)
	if darkEdge.IsSet() && darkEdge.A > 0 && theme.RelativeLuminance(darkEdge) < theme.RelativeLuminance(v.Base) {
		target = darkEdge
		strength = 0.22
	}
	return fill.Mix(target, (1-shade)*strength)
}
