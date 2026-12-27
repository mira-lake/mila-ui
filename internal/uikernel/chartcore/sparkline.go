package chartcore

import (
	"fmt"
	"math"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// SparklineKind selects line-curve versus micro-bar sparkline marks.
type SparklineKind uint8

const (
	// SparklineLine draws a compact continuous trend curve with optional wash.
	SparklineLine SparklineKind = iota
	// SparklineBar draws baseline-anchored micro-columns.
	SparklineBar
)

// SparklineCurve selects line interpolation style for a sparkline.
type SparklineCurve uint8

const (
	// SparklineSmooth uses monotone cubic interpolation without overshoot.
	SparklineSmooth SparklineCurve = iota
	// SparklineLinear connects defined points with straight segments.
	SparklineLinear
	// SparklineStep holds each value horizontally until the next observation.
	SparklineStep
)

// SparklineMorphMode selects how a sparkline line transitions between snapshots.
type SparklineMorphMode uint8

const (
	// SparklineMorphPoints morphs matching point positions directly by ID.
	SparklineMorphPoints SparklineMorphMode = iota
	// SparklineMorphResample resamples both curves on a dense union grid.
	SparklineMorphResample
	// SparklineMorphCrossfade fades out the outgoing path while fading in the new path.
	SparklineMorphCrossfade
)

// SparklineCurveToCore converts a SparklineCurve option into a core Curve.
func SparklineCurveToCore(c SparklineCurve) Curve {
	switch c {
	case SparklineLinear:
		return CurveLinear
	case SparklineStep:
		return CurveStepAfter
	default:
		return CurveMonotone
	}
}

// SparklinePoint represents one ordered sparkline sample.
type SparklinePoint struct {
	ID, Label string
	Value     float64
}

// SameSparklinePoints compares two point slices bit-for-bit from the latest sample backward.
func SameSparklinePoints(a, b []SparklinePoint) bool {
	if len(a) != len(b) {
		return false
	}
	// A live series often changes only its latest sample.
	for i := len(a) - 1; i >= 0; i-- {
		p, q := a[i], b[i]
		if !SameValue(p.Value, q.Value) || p.ID != q.ID || p.Label != q.Label {
			return false
		}
	}
	return true
}

// SparklineState retains detached sample data and active inspection index for one sparkline.
type SparklineState struct {
	points   []SparklinePoint
	revision uint64
	selected int
	ready    bool
}

// EnsureReady initializes the selected index to -1 on a zero-valued state.
func (s *SparklineState) EnsureReady() {
	if !s.ready {
		s.selected, s.ready = -1, true
	}
}

// Replace atomically validates and copies points, preserving inspection by ID.
// When forceChange is true, the caller has already checked snapshot equality.
func (s *SparklineState) Replace(points []SparklinePoint, forceChange bool) (bool, error) {
	if !forceChange && s.revision != 0 && SameSparklinePoints(s.points, points) {
		return false, nil
	}
	var ids map[string]struct{}
	if len(points) > 64 {
		ids = make(map[string]struct{}, len(points))
	}
	for i, p := range points {
		if p.ID == "" {
			return false, fmt.Errorf("sparkline: invalid or duplicate point ID at %d", i)
		}
		if ids != nil {
			if _, dup := ids[p.ID]; dup {
				return false, fmt.Errorf("sparkline: invalid or duplicate point ID at %d", i)
			}
			ids[p.ID] = struct{}{}
		} else {
			for j := range i {
				if points[j].ID == p.ID {
					return false, fmt.Errorf("sparkline: invalid or duplicate point ID at %d", i)
				}
			}
		}
		if math.IsInf(p.Value, 0) || (!math.IsNaN(p.Value) && math.Abs(p.Value) > MaxDrawableValue) {
			return false, fmt.Errorf("sparkline: value exceeds drawable range at %q", p.ID)
		}
	}
	selected := s.SelectedID()
	if len(points) <= maxRetainedSparklineGridCap && cap(s.points) > maxRetainedSparklineGridCap {
		s.points = nil
	}
	s.points = ResizeSlice(s.points, len(points))
	copy(s.points, points)
	s.selected, s.ready = -1, true
	if selected != "" {
		s.selected = indexSparklinePoint(s.points, selected)
	}
	s.revision++
	return true, nil
}

func indexSparklinePoint(points []SparklinePoint, id string) int {
	for i, p := range points {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// Points returns the retained detached points slice. Callers must treat it as read-only.
func (s *SparklineState) Points() []SparklinePoint { return s.points }

// Revision returns the monotonic snapshot revision counter.
func (s *SparklineState) Revision() uint64 { return s.revision }

// SelectedIndex returns the inspected sample index, or -1 when resting.
func (s *SparklineState) SelectedIndex() int {
	if s == nil || !s.ready || s.selected < 0 || s.selected >= len(s.points) {
		return -1
	}
	return s.selected
}

// SetSelectedIndex updates the inspected index, clamping invalid indices to -1.
func (s *SparklineState) SetSelectedIndex(i int) {
	if s == nil {
		return
	}
	s.ready = true
	if i < 0 || i >= len(s.points) {
		s.selected = -1
		return
	}
	s.selected = i
}

// SelectedID returns the original ID of the inspected sample, or empty when resting.
func (s *SparklineState) SelectedID() string {
	if s != nil && s.ready && s.selected >= 0 && s.selected < len(s.points) {
		return s.points[s.selected].ID
	}
	return ""
}

// Inspect selects sample id, or clears inspection when id is empty.
func (s *SparklineState) Inspect(id string) bool {
	if s == nil {
		return false
	}
	if id == "" {
		s.selected, s.ready = -1, true
		return true
	}
	if i := indexSparklinePoint(s.points, id); i >= 0 {
		s.selected, s.ready = i, true
		return true
	}
	return false
}

// SparklineDefaultDimensions resolves default width, height, and readout width
// for inline, headered, or bare sparklines.
func SparklineDefaultDimensions(width, height, readoutW float32, inline, showHeader bool) (plotW, plotH, outReadoutW float32) {
	plotH = height
	if !kernelbase.PosFinite32(plotH) {
		switch {
		case inline:
			plotH = 24
		case showHeader:
			plotH = 48
		default:
			plotH = 32
		}
	}
	plotW = width
	if !kernelbase.PosFinite32(plotW) {
		if inline {
			plotW = 88
		} else {
			plotW = 0
		}
	}
	outReadoutW = readoutW
	if !kernelbase.PosFinite32(outReadoutW) {
		outReadoutW = 0
	}
	return plotW, plotH, outReadoutW
}

// SparklinePlotRect computes the inner padded plot rectangle inside container r.
func SparklinePlotRect(r Rect, kind SparklineKind, inline bool) Rect {
	var padX, padY float32
	if kind == SparklineBar {
		padX = min(1.5, r.W*0.08)
		padY = min(2.0, r.H*0.12)
	} else if inline || r.H <= 28 {
		padX = min(4.0, r.W*0.15)
		padY = min(3.8, r.H*0.18)
	} else {
		padX = min(6.0, r.W*0.15)
		padY = min(6.5, r.H*0.18)
	}
	return Rect{
		X: r.X + padX,
		Y: r.Y + padY,
		W: max(0, r.W-2*padX),
		H: max(0, r.H-2*padY),
	}
}

// SparklineGeomCache caches normalized X coordinates, Y scale, zero baseline,
// and diverging-sign detection across frames without allocations on cache hits.
type SparklineGeomCache struct {
	Valid       bool
	Revision    uint64
	Kind        SparklineKind
	IncludeZero bool
	HasRange    bool
	RangeMin    float64
	RangeMax    float64
	Xs          []float32
	YScale      Linear
	Base        float32
	Diverging   bool
}

// Compute returns cached or freshly computed sparkline coordinates, scale, baseline, and diverging flag.
func (g *SparklineGeomCache) Compute(s *SparklineState, kind SparklineKind, includeZero bool, domain Range, hasRange bool) ([]float32, Linear, float32, bool) {
	if s == nil || !ValidRange(domain, hasRange) {
		*g = SparklineGeomCache{}
		return nil, NewLinear(0, 1), 0, false
	}
	var rMin, rMax float64
	if hasRange {
		rMin, rMax = domain.Min, domain.Max
	}
	incZero := includeZero || kind == SparklineBar
	points := s.Points()
	if g.Valid &&
		g.Revision == s.Revision() &&
		g.Kind == kind &&
		g.IncludeZero == incZero &&
		g.HasRange == hasRange &&
		(!hasRange || (g.RangeMin == rMin && g.RangeMax == rMax)) &&
		len(g.Xs) == len(points) {
		return g.Xs, g.YScale, g.Base, g.Diverging
	}

	n := len(points)
	g.Xs = shrinkOversizedFloat32(g.Xs, n, maxRetainedSparklineGridCap)
	xs := ResizeSlice(g.Xs, n)
	if n == 1 {
		xs[0] = 0.5
	} else if kind == SparklineBar {
		for i := range n {
			xs[i] = (float32(i) + 0.5) / float32(n)
		}
	} else if n > 1 {
		for i := range n {
			xs[i] = float32(i) / float32(n-1)
		}
	}

	lo, hi, known := 0.0, 0.0, false
	for _, p := range points {
		if !kernelbase.IsFinite64(p.Value) {
			continue
		}
		if !known {
			lo, hi, known = p.Value, p.Value, true
		} else {
			lo, hi = min(lo, p.Value), max(hi, p.Value)
		}
	}

	switch {
	case hasRange:
		lo, hi = rMin, rMax
	case !known:
		lo, hi = 0, 1
	case lo == hi:
		if lo == 0 {
			lo, hi = 0, 1
		} else if incZero {
			if lo > 0 {
				lo, hi = 0, lo*1.12
			} else {
				lo, hi = lo*1.12, 0
			}
		} else {
			pad := max(1.0, math.Abs(lo)*0.15)
			lo, hi = lo-pad, hi+pad
		}
	default:
		if incZero {
			lo = min(lo, 0)
			hi = max(hi, 0)
		}
		pad := (hi - lo) * 0.08
		if !(incZero && lo == 0) {
			lo -= pad
		}
		if !(incZero && hi == 0) {
			hi += pad
		}
	}

	y := NewLinear(lo, hi)
	base := kernelbase.Clamp01(y.At(0))
	hasDiverging := known && y.Lo < 0 && y.Hi > 0
	*g = SparklineGeomCache{
		Valid:       true,
		Revision:    s.Revision(),
		Kind:        kind,
		IncludeZero: incZero,
		HasRange:    hasRange,
		RangeMin:    rMin,
		RangeMax:    rMax,
		Xs:          xs,
		YScale:      y,
		Base:        base,
		Diverging:   hasDiverging,
	}
	return xs, y, base, hasDiverging
}

// SparklineBarMark holds projected pixel geometry for one sparkline bar column.
type SparklineBarMark struct {
	Index          int
	Rect           Rect
	Radius         float32
	Negative       bool
	Dimmed         bool
	IsZeroHairline bool
}

// SparklineBarLayout holds the projected baseline, slot geometry, optional
// selected slot highlight, and bar marks for one sparkline bar frame.
type SparklineBarLayout struct {
	BaselineY     float32
	HasHighlight  bool
	HighlightRect Rect
	Marks         []SparklineBarMark
}

// ProjectSparklineBars computes pixel geometry for every visible sparkline bar
// into dst[:0] without heap allocations when dst has sufficient capacity.
func ProjectSparklineBars(dst []SparklineBarMark, m *SparklineMotionState, r, plot Rect, selected int, dq float32) SparklineBarLayout {
	dst = dst[:0]
	n := len(m.To)
	if n == 0 || plot.W <= 0 || plot.H <= 0 {
		return SparklineBarLayout{Marks: dst}
	}
	curBase := m.InterpolateBase(dq)
	layout := SparklineBarLayout{
		BaselineY: PlotY(plot, kernelbase.Clamp01(curBase)),
	}

	m.Samples.Xs = ResizeSlice(m.Samples.Xs, n)
	slotW := plot.W / float32(n)
	gap := min(4.0, max(1.2, slotW*0.26))
	if slotW <= 2.5 {
		gap = max(0.4, slotW*0.15)
	}
	barW := max(1.0, slotW-gap)
	if n == 1 {
		barW = min(14.0, plot.W*0.36)
	}

	for i := range n {
		pt := MixTrendPoint(m.From[i], m.To[i], dq)
		m.Samples.Xs[i] = pt.X
		cx := PlotX(plot, pt.X)
		bx := cx - barW/2
		if selected == i {
			layout.HasHighlight = true
			layout.HighlightRect = Rect{X: cx - slotW/2, Y: r.Y, W: slotW, H: r.H}
		}
		raw := m.Raw[i]
		if math.IsNaN(raw) || math.IsNaN(float64(pt.Y)) {
			continue
		}
		// An interval wholly outside or only tangent to an explicit window has
		// no mark. True zero stays visible whenever zero lies inside [Lo, Hi].
		if raw == 0 {
			if (dq >= 1 && (m.Lo > 0 || m.Hi < 0)) ||
				(m.Lo > 0 && pt.Base <= 0 && pt.Y <= 0) ||
				(m.Hi < 0 && pt.Base >= 1 && pt.Y >= 1) {
				continue
			}
		} else {
			barLo, barHi := min(0.0, raw), max(0.0, raw)
			targetVisible := barHi > m.Lo && barLo < m.Hi
			if (dq >= 1 && !targetVisible) ||
				(!targetVisible && (max(pt.Base, pt.Y) <= 0 || min(pt.Base, pt.Y) >= 1)) {
				continue
			}
		}

		bFrac := kernelbase.Clamp01(pt.Base)
		yFrac := kernelbase.Clamp01(pt.Y)
		yBase := PlotY(plot, bFrac)
		yVal := PlotY(plot, yFrac)
		delta := yVal - yBase

		isNeg := yFrac < bFrac-1e-4 || (math.Abs(float64(yFrac-bFrac)) <= 1e-4 && raw < 0)
		dimmed := selected >= 0 && selected != i

		// True zero renders a 1 DIP baseline hairline so zero never looks missing.
		if raw == 0 && math.Abs(float64(delta)) <= 0.6 {
			dst = append(dst, SparklineBarMark{
				Index:          i,
				Rect:           Rect{X: bx, Y: yBase - 0.6, W: barW, H: 1.2},
				Radius:         0.5,
				Negative:       isNeg,
				Dimmed:         dimmed,
				IsZeroHairline: true,
			})
			continue
		}

		var top, h float32
		switch {
		case delta < -0.05:
			h = max(1.8, -delta)
			top = yBase - h
		case delta > 0.05:
			h = max(1.8, delta)
			top = yBase
		case dq >= 1 && raw < 0:
			h = 1.8
			top = yBase
		case dq >= 1 && raw > 0:
			h = 1.8
			top = yBase - h
		default:
			h = 1.2
			top = yBase - 0.6
		}
		radius := min(2.6, min(barW*0.36, h*0.5))
		dst = append(dst, SparklineBarMark{
			Index:    i,
			Rect:     Rect{X: bx, Y: top, W: barW, H: h},
			Radius:   radius,
			Negative: isNeg,
			Dimmed:   dimmed,
		})
	}
	layout.Marks = dst
	return layout
}

// SparklineDeltaSign classifies a formatted delta caption as positive (+1),
// negative (-1), or neutral/zero (0).
func SparklineDeltaSign(change string) int {
	s := strings.TrimSpace(change)
	if s == "" {
		return 0
	}
	hasNonZero := false
	for _, r := range s {
		if r >= '1' && r <= '9' {
			hasNonZero = true
			break
		}
	}
	if !hasNonZero {
		return 0
	}
	switch {
	case strings.HasPrefix(s, "+"), strings.HasPrefix(s, "↑"), strings.HasPrefix(s, "▲"):
		return 1
	case strings.HasPrefix(s, "-"), strings.HasPrefix(s, "−"), strings.HasPrefix(s, "↓"), strings.HasPrefix(s, "▼"):
		return -1
	default:
		return 0
	}
}

// SparklineLatestFinite returns the most recent non-NaN observation in points.
func SparklineLatestFinite(points []SparklinePoint) (float64, bool) {
	for i := len(points) - 1; i >= 0; i-- {
		if !math.IsNaN(points[i].Value) {
			return points[i].Value, true
		}
	}
	return 0, false
}

// SparklineReadoutConfig supplies host display overrides for sparkline readout formatting.
type SparklineReadoutConfig struct {
	Label       string
	Value       string
	Change      string
	Unit        string
	ShowValue   bool
	MissingText string
	EmptyText   string
}

// SparklineReadoutStrings resolves the primary value text, secondary label/delta,
// rolling numeric value, missing flag, and active inspection flag.
func SparklineReadoutStrings(s *SparklineState, cfg SparklineReadoutConfig, format func(float64) string) (primary, secondary string, numeric float64, missing, inspecting bool) {
	numeric = math.NaN()
	if s == nil {
		s = &SparklineState{}
	}
	if format == nil {
		format = FormatValue
	}
	points := s.Points()
	selected := s.SelectedIndex()
	if selected >= 0 && selected < len(points) {
		p := points[selected]
		inspecting = true
		secondary = p.Label
		if math.IsNaN(p.Value) {
			primary = cfg.MissingText
			missing = true
		} else {
			primary = FormatSparklineUnit(format(p.Value), cfg.Unit)
			numeric = p.Value
		}
		return
	}

	if val, ok := SparklineLatestFinite(points); ok {
		numeric = val
	}
	if cfg.Value != "" {
		primary = cfg.Value
		secondary = cfg.Change
		return
	}
	if !math.IsNaN(numeric) {
		primary = FormatSparklineUnit(format(numeric), cfg.Unit)
		secondary = cfg.Change
		return
	}
	if len(points) > 0 {
		primary = cfg.MissingText
		missing = true
		return
	}
	if cfg.ShowValue || cfg.Label != "" || cfg.Change != "" {
		primary = "—"
		missing = true
	}
	return
}

// SparklinePointReading formats the accessible reading for one sparkline point.
func SparklinePointReading(p SparklinePoint, format func(float64) string, unit, missingText string) string {
	val := missingText
	if !math.IsNaN(p.Value) {
		val = FormatSparklineUnit(format(p.Value), unit)
	}
	if p.Label != "" {
		return p.Label + ": " + val
	}
	return val
}

// SparklineSummaryReading formats the resting accessible summary for a sparkline.
func SparklineSummaryReading(points []SparklinePoint, cfg SparklineReadoutConfig, format func(float64) string) string {
	if cfg.Value != "" {
		if cfg.Change != "" {
			return cfg.Value + " (" + cfg.Change + ")"
		}
		return cfg.Value
	}
	if v, ok := SparklineLatestFinite(points); ok {
		out := FormatSparklineUnit(format(v), cfg.Unit)
		if cfg.Change != "" {
			out += " (" + cfg.Change + ")"
		}
		return out
	}
	if len(points) == 0 {
		return cfg.EmptyText
	}
	return cfg.MissingText
}
