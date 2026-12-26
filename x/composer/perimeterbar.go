package composer

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const cubicKappa float32 = 0.55228475

// usageTier classifies a percentage reading relative to warning and danger thresholds.
type usageTier uint8

const (
	// usageNormal indicates a finite reading above the warning threshold.
	usageNormal usageTier = iota
	// usageWarn indicates a finite reading at or below the warning threshold.
	usageWarn
	// usageDanger indicates a finite reading at or below the danger threshold.
	usageDanger
	// usageUnknown indicates an unavailable or non-finite reading.
	usageUnknown
)

// usageSpec holds resolved base-track and active-arc colors and stroke widths.
type usageSpec struct {
	// TrackColor is the resolved base perimeter track stroke color.
	TrackColor s.Color
	// TrackWidth is the resolved base perimeter track stroke width in DIPs.
	TrackWidth float32
	// ActiveColor is the resolved active progress arc stroke color.
	ActiveColor s.Color
	// ActiveWidth is the resolved active progress arc stroke width in DIPs.
	ActiveWidth float32
}

// Retarget from the current interpolated fraction, even between paints.
type usageProgress struct {
	firstPaint   bool
	from, target float32
	started      time.Time
	known        bool
}

func (v *usageProgress) value(now time.Time) (float32, bool) {
	if v.started.IsZero() {
		return v.target, false
	}
	t := float32(now.Sub(v.started)) / float32(theme.DurationNormal)
	if t >= 1 {
		return v.target, false
	}
	return v.from + (v.target-v.from)*ui.EaseOut(max(0, t)), true
}

func (v *usageProgress) update(now time.Time, target float32, known, reduced bool) {
	if !known || !v.known || reduced {
		v.started = time.Time{}
	} else if target != v.target {
		v.from, _ = v.value(now)
		if v.from == target {
			v.started = time.Time{}
		} else {
			v.started = now
			v.firstPaint = true
		}
	}
	v.target, v.known = target, known
}

func resolveThresholds(warnAt, dangerAt float64) (warn, danger float64) {
	warn = DefaultUsageWarnAt
	if uimath.IsFinite(warnAt) && warnAt > 0 && warnAt <= 100 {
		warn = warnAt
	}
	danger = DefaultUsageDangerAt
	if uimath.IsFinite(dangerAt) && dangerAt > 0 && dangerAt <= 100 {
		danger = dangerAt
	}
	if danger > warn {
		danger = warn
	}
	return warn, danger
}

// classifyUsage clamps percent to [0, 100], converts it to a [0, 1] fraction, and
// assigns its threshold usageTier. Non-finite values or unknown=true return (0, usageUnknown).
func classifyUsage(percent float64, unknown bool, warnAt, dangerAt float64) (frac float32, tier usageTier) {
	if unknown || !uimath.IsFinite(percent) {
		return 0, usageUnknown
	}
	clamped := min(100, max(0, percent))
	warn, danger := resolveThresholds(warnAt, dangerAt)
	switch {
	case clamped <= danger:
		tier = usageDanger
	case clamped <= warn:
		tier = usageWarn
	default:
		tier = usageNormal
	}
	return float32(clamped / 100), tier
}

// paintPerimeter strokes the perimeter track (when unknown, partially filled, or the
// active color is transparent) and the active clockwise remaining arc ending
// at the top-left corner tangent. Callers reuse path across frames to avoid
// per-frame allocations.
func paintPerimeter(p *ui.Painter, path *ui.Path, r ui.Rect, radius float32, spec usageSpec, known bool, frac float32) {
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
	if width == theme.BorderWidthBase {
		x0 = float32(math.Round(float64(r.X))) + half
		y0 = float32(math.Round(float64(r.Y))) + half
		x1 = float32(math.Round(float64(r.X+r.W))) - half
		y1 = float32(math.Round(float64(r.Y+r.H))) - half
	}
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
