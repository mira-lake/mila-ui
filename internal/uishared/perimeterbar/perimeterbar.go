package perimeterbar

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	// DefaultWarnAt is the default percentage threshold (25%) at or below which
	// Classify enters TierWarn.
	DefaultWarnAt float64 = 25
	// DefaultDangerAt is the default percentage threshold (10%) at or below which
	// Classify enters TierDanger.
	DefaultDangerAt float64 = 10

	cubicKappa float32 = 0.55228475
)

// Tier classifies a percentage reading relative to warning and danger thresholds.
type Tier uint8

const (
	// TierNormal indicates a finite reading above the warning threshold.
	TierNormal Tier = iota
	// TierWarn indicates a finite reading at or below the warning threshold.
	TierWarn
	// TierDanger indicates a finite reading at or below the danger threshold.
	TierDanger
	// TierUnknown indicates an unavailable or non-finite reading.
	TierUnknown
)

// Spec holds resolved base-track and active-arc colors and stroke widths.
type Spec struct {
	// TrackColor is the resolved base perimeter track stroke color.
	TrackColor s.Color
	// TrackWidth is the resolved base perimeter track stroke width in DIPs.
	TrackWidth float32
	// ActiveColor is the resolved active progress arc stroke color.
	ActiveColor s.Color
	// ActiveWidth is the resolved active progress arc stroke width in DIPs.
	ActiveWidth float32
}

// Sample describes one reactive perimeter progress reading for WatchProgress.
type Sample struct {
	// Fraction is the target lit perimeter fraction on [0, 1].
	Fraction float32
	// Tier is the classified threshold tier for the current reading.
	Tier Tier
	// Enabled reports whether the perimeter progress border is active.
	Enabled bool
	// Reduced reports whether reduced motion suppresses smooth transitions.
	Reduced bool
}

// Progress smoothly animates a perimeter progress fraction across known,
// enabled updates while jumping immediately on initial mount, reduced motion,
// enable toggles, or transitions involving TierUnknown.
type Progress struct {
	anim *ui.Animated
}

type progressKey struct {
	fracBits uint32
	tier     Tier
	enabled  bool
	reduced  bool
}

// WatchProgress binds a Progress animator to sampleFn in the active reactive scope.
func WatchProgress(sampleFn func() Sample) *Progress {
	anim := ui.NewAnimated(0, ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut})
	if sampleFn == nil {
		return &Progress{anim: anim}
	}
	var (
		hasPrev bool
		prev    progressKey
	)
	readers.WatchAny(func() any {
		sample := sampleFn()
		return progressKey{
			fracBits: normFloat32(sample.Fraction),
			tier:     sample.Tier,
			enabled:  sample.Enabled,
			reduced:  sample.Reduced,
		}
	}, func(nextRaw, _ any) {
		cur := nextRaw.(progressKey)
		frac := math.Float32frombits(cur.fracBits)
		if hasPrev && prev.enabled && cur.enabled && !cur.reduced && cur.tier != TierUnknown && prev.tier != TierUnknown {
			anim.Set(frac)
		} else {
			anim.Jump(frac)
		}
		prev = cur
		hasPrev = true
	})
	return &Progress{anim: anim}
}

// Get reactively reads the current animated fraction for repaint effects.
func (p *Progress) Get() float32 {
	if p == nil || p.anim == nil {
		return 0
	}
	return p.anim.Get()
}

// Peek returns the current animated fraction clamped to [0, 1] without tracking.
func (p *Progress) Peek() float32 {
	if p == nil || p.anim == nil {
		return 0
	}
	return min(1, max(0, p.anim.Peek()))
}

func resolveThresholds(warnAt, dangerAt float64) (warn, danger float64) {
	warn = DefaultWarnAt
	if uimath.IsFinite(warnAt) && warnAt > 0 && warnAt <= 100 {
		warn = warnAt
	}
	danger = DefaultDangerAt
	if uimath.IsFinite(dangerAt) && dangerAt > 0 && dangerAt <= 100 {
		danger = dangerAt
	}
	if danger > warn {
		danger = warn
	}
	return warn, danger
}

// Classify clamps percent to [0, 100], converts it to a [0, 1] fraction, and
// assigns its threshold Tier. Non-finite values or unknown=true return (0, TierUnknown).
func Classify(percent float64, unknown bool, warnAt, dangerAt float64) (frac float32, tier Tier) {
	if unknown || !uimath.IsFinite(percent) {
		return 0, TierUnknown
	}
	clamped := min(100, max(0, percent))
	warn, danger := resolveThresholds(warnAt, dangerAt)
	switch {
	case clamped <= danger:
		tier = TierDanger
	case clamped <= warn:
		tier = TierWarn
	default:
		tier = TierNormal
	}
	return float32(clamped / 100), tier
}

// Paint strokes the perimeter track (when unknown, partially filled, or the
// active color is transparent) and the active clockwise remaining arc ending
// at the top-left corner tangent. Callers reuse path across frames to avoid
// per-frame allocations.
func Paint(p *ui.Painter, path *ui.Path, r ui.Rect, radius float32, spec Spec, known bool, frac float32) {
	if p == nil || path == nil || r.W <= 2 || r.H <= 2 || !paintutil.VisibleOverlap(r, p.Visible()) {
		return
	}
	v := min(1, max(0, frac))
	if !known || v < 1 || spec.ActiveColor.A == 0 {
		strokePerimeter(p, path, r, radius, spec.TrackWidth, spec.TrackColor, 1)
	}
	if known {
		strokePerimeter(p, path, r, radius, spec.ActiveWidth, spec.ActiveColor, v)
	}
}

// buildPerimeterPath populates path with the inset-aligned rounded or sharp
// perimeter rectangle, trimmed to the trailing clockwise fraction when frac < 1.
func buildPerimeterPath(path *ui.Path, r ui.Rect, radius, width, frac float32) bool {
	if path == nil || width <= 0 || frac <= 0 {
		return false
	}
	half := width * 0.5
	x0, y0 := r.X+half, r.Y+half
	x1, y1 := r.X+r.W-half, r.Y+r.H-half
	if x1 <= x0 || y1 <= y0 {
		return false
	}
	cr := max(float32(0), radius-half)
	cr = min(cr, min((x1-x0)*0.5, (y1-y0)*0.5))

	path.Reset()
	if cr <= 0 {
		path.Cap(ui.ButtCap).Join(ui.MiterJoin)
		path.MoveTo(x0, y0).LineTo(x1, y0).LineTo(x1, y1).LineTo(x0, y1).Close()
	} else {
		path.Cap(ui.RoundCap).Join(ui.RoundJoin)
		k := cr * cubicKappa
		path.MoveTo(x0+cr, y0)
		path.LineTo(x1-cr, y0)
		path.CubeTo(x1-cr+k, y0, x1, y0+cr-k, x1, y0+cr)
		path.LineTo(x1, y1-cr)
		path.CubeTo(x1, y1-cr+k, x1-cr+k, y1, x1-cr, y1)
		path.LineTo(x0+cr, y1)
		path.CubeTo(x0+cr-k, y1, x0, y1-cr+k, x0, y1-cr)
		path.LineTo(x0, y0+cr)
		path.CubeTo(x0, y0+cr-k, x0+cr-k, y0, x0+cr, y0)
		path.Close()
	}
	if frac < 1 {
		path.Trim(1-frac, 1)
	}
	return true
}

func strokePerimeter(p *ui.Painter, path *ui.Path, r ui.Rect, radius, width float32, col s.Color, frac float32) {
	if p == nil || col.A == 0 {
		return
	}
	if !buildPerimeterPath(path, r, radius, width, frac) {
		return
	}
	p.StrokePath(path, width, col)
}

func normFloat32(v float32) uint32 {
	if math.IsNaN(float64(v)) {
		return math.Float32bits(float32(math.NaN()))
	}
	if v == 0 {
		return 0
	}
	return math.Float32bits(v)
}
