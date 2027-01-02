package chartcore

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// AreaMode chooses baseline overlay fills, signed stacking, or 0..1 normalized shares.
type AreaMode uint8

const (
	// AreaOverlay fills each series independently against the zero baseline.
	AreaOverlay AreaMode = iota
	// AreaStacked stacks positive series upward from zero and negative series downward.
	AreaStacked
	// AreaNormalized stacks nonnegative series as fractions of each point's visible total.
	AreaNormalized
)

// TrendPoint locates one observation along a strictly increasing finite X axis.
type TrendPoint struct {
	ID, Label string
	X         float64
}

// TrendSeries stores one data series aligned with TrendSnapshot.Points.
type TrendSeries struct {
	ID, Label string
	Values    []float64
}

// TrendSnapshot pairs strictly increasing X positions with aligned series observations.
type TrendSnapshot struct {
	Points []TrendPoint
	Series []TrendSeries
}

// SameTrendPoint reports whether a and b have identical ID, label, and bit-exact X.
func SameTrendPoint(a, b TrendPoint) bool {
	return SameValue(a.X, b.X) && a.ID == b.ID && a.Label == b.Label
}

// Equal reports whether two snapshots match in point positions, labels, IDs,
// nil-versus-empty value slices, and bit-exact observation values.
func (a TrendSnapshot) Equal(b TrendSnapshot) bool {
	if len(a.Points) != len(b.Points) || len(a.Series) != len(b.Series) {
		return false
	}
	for i, series := range a.Series {
		other := b.Series[i]
		if series.ID != other.ID || series.Label != other.Label ||
			(series.Values == nil) != (other.Values == nil) || len(series.Values) != len(other.Values) {
			return false
		}
		for j, v := range series.Values {
			if !SameValue(v, other.Values[j]) {
				return false
			}
		}
	}
	for i, pt := range a.Points {
		if !SameTrendPoint(pt, b.Points[i]) {
			return false
		}
	}
	return true
}

// TrendState retains a detached trend snapshot, stable palette slot assignments,
// series visibility, active inspection index, and cached stacked area geometry.
type TrendState struct {
	data          TrendSnapshot
	revision      uint64
	labelsRev     uint64
	xGeomRev      uint64
	geometryRev   uint64
	structRev     uint64
	textStructRev uint64
	xs            []float32
	xRegular      bool
	extent        ValueExtent
	hasValues     []bool
	selected      int
	ready         bool
	hidden        map[string]bool
	colors        map[string]int
	nextColor     int
	retiredColors map[string]int
	visibility    uint64
	area          *AreaGeometry
}

// EnsureReady initializes the selected index to -1 on a zero-valued state.
func (s *TrendState) EnsureReady() {
	if !s.ready {
		s.selected, s.ready = -1, true
	}
}

// Replace atomically validates and adopts data. When forceChange is false and
// the snapshot matches the current snapshot bit-for-bit, Replace returns
// changed=false without incrementing the revision counter.
func (s *TrendState) Replace(data TrendSnapshot, forceChange bool) (bool, error) {
	if s.revision != 0 && !forceChange && s.data.Equal(data) {
		return false, nil
	}
	ids := make(map[string]bool, len(data.Points))
	oldPts := s.data.Points
	nPts := len(data.Points)
	sameLenPts := nPts == len(oldPts)
	sameLabels := sameLenPts
	samePointIDs := sameLenPts
	sameXLayout := sameLenPts
	var loNew, loOld float64
	if sameXLayout && nPts >= 2 {
		loNew, loOld = data.Points[0].X, oldPts[0].X
		sameXLayout = (data.Points[nPts-1].X - loNew) == (oldPts[nPts-1].X - loOld)
	}
	for i, p := range data.Points {
		if p.ID == "" || ids[p.ID] || math.IsNaN(p.X) || math.IsInf(p.X, 0) || (i > 0 && p.X <= data.Points[i-1].X) {
			return false, fmt.Errorf("line chart: invalid point at %d", i)
		}
		ids[p.ID] = true
		if sameLenPts {
			prev := oldPts[i]
			if p.ID != prev.ID {
				samePointIDs = false
			}
			if p.Label != prev.Label {
				sameLabels = false
			}
			if sameXLayout && nPts >= 2 {
				if (p.X-loNew) != (prev.X-loOld) || (i > 0 && (p.X-data.Points[i-1].X) != (prev.X-oldPts[i-1].X)) {
					sameXLayout = false
				}
			}
		}
	}
	ids = make(map[string]bool, len(data.Series))
	oldSeries := s.data.Series
	sameSeriesIDs := len(data.Series) == len(oldSeries)
	sameSeriesLabels := sameSeriesIDs
	sameGeometry := samePointIDs && sameXLayout && sameSeriesIDs
	var extent ValueExtent
	hasValues := make([]bool, len(data.Series))
	for i, series := range data.Series {
		if series.ID == "" || ids[series.ID] || len(series.Values) != len(data.Points) {
			return false, fmt.Errorf("line chart: invalid series at %d", i)
		}
		ids[series.ID] = true
		if sameSeriesIDs && series.ID != oldSeries[i].ID {
			sameSeriesIDs = false
		}
		if sameSeriesLabels && (series.ID != oldSeries[i].ID || series.Label != oldSeries[i].Label) {
			sameSeriesLabels = false
		}
		for j, v := range series.Values {
			sameGeometry = sameGeometry && SameValue(v, oldSeries[i].Values[j])
			if math.IsInf(v, 0) || math.Abs(v) > MaxDrawableValue {
				return false, fmt.Errorf("line chart: value exceeds drawable range in series %q", series.ID)
			}
			if !math.IsNaN(v) {
				extent.Include(v)
				hasValues[i] = true
			}
		}
	}
	if len(data.Points) > 1 && math.IsInf(data.Points[len(data.Points)-1].X-data.Points[0].X, 0) {
		return false, fmt.Errorf("line chart: x range exceeds numerical limits")
	}
	selected := s.SelectedID()
	var nextPoints []TrendPoint
	if data.Points != nil {
		nextPoints = make([]TrendPoint, len(data.Points))
		copy(nextPoints, data.Points)
	}
	var nextSeries []TrendSeries
	if data.Series != nil {
		nextSeries = make([]TrendSeries, len(data.Series))
		copy(nextSeries, data.Series)
	}
	next := TrendSnapshot{Points: nextPoints, Series: nextSeries}
	colors, hidden := make(map[string]int, len(data.Series)), make(map[string]bool, len(data.Series))
	for i := range next.Series {
		v := &next.Series[i]
		v.Values = cloneFloat64s(v.Values)
		color, ok := s.colors[v.ID]
		if !ok {
			color, ok = s.retiredColors[v.ID]
			if !ok {
				color = s.nextColor
				s.nextColor++
			}
		}
		colors[v.ID], hidden[v.ID] = color, s.hidden[v.ID]
	}
	// Keep a bounded history for series temporarily omitted by a filter.
	if !sameSeriesIDs {
		for id, slot := range s.colors {
			if _, exists := colors[id]; exists {
				continue
			}
			if s.retiredColors == nil || len(s.retiredColors) >= 1024 {
				s.retiredColors = make(map[string]int)
			}
			s.retiredColors[id] = slot
		}
	}
	s.data, s.colors, s.hidden = next, colors, hidden
	if !sameGeometry || !sameSeriesIDs || s.geometryRev == 0 {
		s.geometryRev++
	}
	if !sameLabels || s.labelsRev == 0 {
		s.labelsRev++
	}
	if !sameXLayout || s.xGeomRev == 0 {
		s.xs = nil
		s.xGeomRev++
	}
	if !samePointIDs || !sameSeriesIDs || s.structRev == 0 {
		s.structRev++
	}
	if !samePointIDs || !sameLabels || !sameSeriesLabels || s.textStructRev == 0 {
		s.textStructRev++
	}
	s.extent, s.hasValues = extent, hasValues
	s.selected, s.ready = -1, true
	for i, p := range next.Points {
		if p.ID == selected {
			s.selected = i
			break
		}
	}
	s.revision++
	s.area = nil
	return true, nil
}

// Points returns the retained detached points slice. Callers must treat it as read-only.
func (s *TrendState) Points() []TrendPoint { return s.data.Points }

// SameSeriesValues reports whether the retained series match n series supplied
// by at in ID, label, nil-versus-empty value slices, and bit-exact values.
func (s *TrendState) SameSeriesValues(n int, at func(i int) (id, label string, values []float64)) bool {
	seriesList := s.data.Series
	if n != len(seriesList) {
		return false
	}
	for i, cur := range seriesList {
		id, label, values := at(i)
		if id != cur.ID || label != cur.Label || (values == nil) != (cur.Values == nil) || len(values) != len(cur.Values) {
			return false
		}
		for j, v := range values {
			if !SameValue(v, cur.Values[j]) {
				return false
			}
		}
	}
	return true
}

// SamePoints reports whether the retained points match n points supplied by at
// in ID, label, and bit-exact X coordinate.
func (s *TrendState) SamePoints(n int, at func(i int) (id, label string, x float64)) bool {
	points := s.data.Points
	if n != len(points) {
		return false
	}
	for i, cur := range points {
		id, label, x := at(i)
		if id != cur.ID || label != cur.Label || !SameValue(x, cur.X) {
			return false
		}
	}
	return true
}

// Series returns the retained detached series slice. Callers must treat it as read-only.
func (s *TrendState) Series() []TrendSeries { return s.data.Series }

// Revision returns the monotonic snapshot revision counter.
func (s *TrendState) Revision() uint64 { return s.revision }

// LabelsRev returns the monotonic counter incremented when point labels change.
func (s *TrendState) LabelsRev() uint64 { return s.labelsRev }

// GeometryRev changes when mark identities, positions or values change.
func (s *TrendState) GeometryRev() uint64 { return s.geometryRev }

// XGeomRev returns the monotonic counter incremented when normalized X spacing changes.
func (s *TrendState) XGeomRev() uint64 { return s.xGeomRev }

// StructRev returns the monotonic counter incremented when point or series IDs change.
func (s *TrendState) StructRev() uint64 { return s.structRev }

// TextStructRev returns the monotonic counter incremented when point or series IDs or labels change.
func (s *TrendState) TextStructRev() uint64 { return s.textStructRev }

// Visibility returns the monotonic counter incremented when series visibility changes.
func (s *TrendState) Visibility() uint64 { return s.visibility }

// SelectedIndex returns the inspected point index, or -1 when none is selected.
func (s *TrendState) SelectedIndex() int {
	if !s.ready || s.selected < 0 || s.selected >= len(s.data.Points) {
		return -1
	}
	return s.selected
}

// SetSelectedIndex sets the inspected point index, clamping out-of-range indices to -1.
func (s *TrendState) SetSelectedIndex(i int) {
	s.ready = true
	if i < 0 || i >= len(s.data.Points) {
		s.selected = -1
		return
	}
	s.selected = i
}

// SelectedID returns the original ID of the inspected point, or empty when none.
func (s *TrendState) SelectedID() string {
	if s.ready && s.selected >= 0 && s.selected < len(s.data.Points) {
		return s.data.Points[s.selected].ID
	}
	return ""
}

// Inspect selects a point by its original ID, or clears inspection for an empty ID.
func (s *TrendState) Inspect(id string) bool {
	if id == "" {
		s.selected, s.ready = -1, true
		return true
	}
	for i, p := range s.data.Points {
		if p.ID == id {
			s.selected, s.ready = i, true
			return true
		}
	}
	return false
}

// SetSeriesVisible toggles visibility for an existing series ID.
func (s *TrendState) SetSeriesVisible(id string, visible bool) bool {
	if _, ok := s.colors[id]; !ok {
		return false
	}
	if s.hidden[id] != !visible {
		s.visibility++
	}
	s.hidden[id] = !visible
	return true
}

// SeriesVisible reports whether id exists in the current snapshot and is visible.
func (s *TrendState) SeriesVisible(id string) bool {
	_, exists := s.colors[id]
	return exists && !s.hidden[id]
}

// SeriesHidden reports whether id is currently marked hidden.
func (s *TrendState) SeriesHidden(id string) bool {
	return s.hidden[id]
}

// ColorSlot returns the stable palette slot assigned to series id.
func (s *TrendState) ColorSlot(id string) int {
	return s.colors[id]
}

// VisibleCount returns the number of currently visible series.
func (s *TrendState) VisibleCount() int {
	n := 0
	for _, series := range s.data.Series {
		if !s.hidden[series.ID] {
			n++
		}
	}
	return n
}

// HasVisibleAndKnown reports whether at least one series is visible and whether
// at least one visible series contains a finite observation.
func (s *TrendState) HasVisibleAndKnown() (visible, known bool) {
	for i, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		visible = true
		if i < len(s.hasValues) && s.hasValues[i] {
			known = true
			return true, true
		}
	}
	return visible, known
}

// XPositions lazily computes and returns normalized X coordinates and whether spacing is regular.
func (s *TrendState) XPositions() ([]float32, bool) {
	if s.xs == nil {
		s.xs = LineXPositions(s.data.Points)
		s.xRegular = IsRegularX(s.data.Points)
	}
	return s.xs, s.xRegular
}

// FooterStatus selects the trend footer message key and reports whether any drawable mark exists.
// For stacked and normalized area geometries, at least one point must have a complete stack.
func (s *TrendState) FooterStatus(g *AreaGeometry) (messageKey string, hasMarks bool) {
	visible := false
	anyKnown := false
	for i, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		visible = true
		if i < len(s.hasValues) && s.hasValues[i] {
			anyKnown = true
		}
	}
	if !visible {
		return "lineAllHidden", false
	}
	if g != nil && g.Mode != AreaOverlay {
		if !g.HasComplete() {
			return "lineAllMissing", false
		}
		if g.Mode == AreaNormalized {
			return "areaNormalizedHelp", true
		}
		return "lineInspectHelp", true
	}
	if anyKnown {
		return "lineInspectHelp", true
	}
	return "lineAllMissing", false
}

// LineScale computes the Y axis scale and ticks for a line chart, including
// finite threshold values inside the auto-scaled extent.
func (s *TrendState) LineScale(domain Range, hasDomain bool, thresholdValues []float64, format func(float64) string) (Linear, []Tick) {
	extent := s.extent
	for _, tv := range thresholdValues {
		if kernelbase.IsFinite64(tv) && math.Abs(tv) <= MaxDrawableValue {
			extent.Include(tv)
		}
	}
	lo, hi := extent.Lo, extent.Hi
	if !extent.Known {
		lo, hi = 0, 1
	} else if lo == hi {
		pad := max(1, math.Abs(lo)*0.1)
		lo, hi = lo-pad, hi+pad
	} else {
		pad := (hi - lo) * 0.12
		lo, hi = lo-pad, hi+pad
	}
	return FinishLinearScale(lo, hi, domain, hasDomain, format)
}

// AreaGeometry caches stacked or overlay band boundaries, per-point totals, and
// stack completeness for a given snapshot revision, visibility, and mode.
type AreaGeometry struct {
	Revision   uint64
	Visibility uint64
	Mode       AreaMode
	Low, High  [][]float64
	Total      []float64
	Complete   []bool
	Lo, Hi     float64
	Valid      bool
}

// HasComplete reports whether at least one point has finite observations across
// every visible series so a stacked or normalized mark can be drawn.
func (g *AreaGeometry) HasComplete() bool {
	if g == nil {
		return false
	}
	for _, ok := range g.Complete {
		if ok {
			return true
		}
	}
	return false
}

// Clone returns a deep detached copy whose slices may be freely mutated by the caller.
func (g *AreaGeometry) Clone() *AreaGeometry {
	if g == nil {
		return nil
	}
	cp := &AreaGeometry{
		Revision:   g.Revision,
		Visibility: g.Visibility,
		Mode:       g.Mode,
		Valid:      g.Valid,
		Lo:         g.Lo,
		Hi:         g.Hi,
		Complete:   cloneBools(g.Complete),
		Total:      cloneFloat64s(g.Total),
		Low:        make([][]float64, len(g.Low)),
		High:       make([][]float64, len(g.High)),
	}
	for k := range g.Low {
		cp.Low[k] = cloneFloat64s(g.Low[k])
		cp.High[k] = cloneFloat64s(g.High[k])
	}
	return cp
}

func cloneFloat64s(src []float64) []float64 {
	if src == nil {
		return nil
	}
	out := make([]float64, len(src))
	copy(out, src)
	return out
}

func cloneBools(src []bool) []bool {
	if src == nil {
		return nil
	}
	out := make([]bool, len(src))
	copy(out, src)
	return out
}

// HasCachedGeometry reports whether cached area geometry is currently retained.
func (s *TrendState) HasCachedGeometry() bool {
	return s.area != nil
}

// StackFraction divides part by total directly so subnormal totals do not
// overflow an intermediate reciprocal.
func StackFraction(part, total float64) float64 {
	// A reciprocal can overflow for subnormal totals. Dividing directly
	// also keeps large observations bounded before scaling to a percentage.
	if part == 0 && total > 0 {
		return 0
	}
	return part / total
}

// Keep the rounding residual so a small series can still contribute to
// later boundaries when adjacent cumulative values round to the same float.
type compensatedSum struct{ sum, residual float64 }

func (s *compensatedSum) add(v float64) {
	next := s.sum + v
	if math.Abs(s.sum) >= math.Abs(v) {
		s.residual += (s.sum - next) + v
	} else {
		s.residual += (v - next) + s.sum
	}
	s.sum = next
}
func (s compensatedSum) value() float64 { return s.sum + s.residual }

// AreaGeometry returns borrowed read-only bounds. Overlay highs alias series values.
func (s *TrendState) AreaGeometry(mode AreaMode) *AreaGeometry {
	if g := s.area; g != nil && g.Revision == s.revision && g.Visibility == s.visibility && g.Mode == mode {
		return g
	}
	n := len(s.data.Points)
	series := s.data.Series
	g := &AreaGeometry{Revision: s.revision, Visibility: s.visibility, Mode: mode, Low: make([][]float64, len(series)), High: make([][]float64, len(series)), Total: make([]float64, n), Complete: make([]bool, n), Valid: mode <= AreaNormalized}
	visible := s.VisibleCount() > 0
	var up, down []compensatedSum
	if mode != AreaOverlay {
		up = make([]compensatedSum, n)
		down = make([]compensatedSum, n)
	}
	for i := range n {
		g.Complete[i] = visible
	}
	for k, row := range series {
		g.Low[k] = make([]float64, n)
		if mode == AreaOverlay {
			g.High[k] = row.Values
		} else {
			g.High[k] = make([]float64, n)
		}
		hidden := s.hidden[row.ID]
		for i, v := range row.Values {
			if hidden {
				v = 0
			}
			if math.IsNaN(v) {
				g.Complete[i] = false
				continue
			}
			if mode == AreaOverlay {
				g.Total[i] += v
				g.Lo = min(g.Lo, v)
				g.Hi = max(g.Hi, v)
				continue
			}
			side := &up[i]
			if v < 0 {
				side = &down[i]
				if mode == AreaNormalized {
					g.Valid = false
				}
			}
			g.Low[k][i] = side.value()
			side.add(v)
			g.High[k][i] = side.value()
		}
	}
	if mode != AreaOverlay {
		for i := range n {
			hi, lo := up[i].value(), down[i].value()
			g.Total[i] = (up[i].sum + down[i].sum) + (up[i].residual + down[i].residual)
			if !g.Complete[i] {
				for k := range series {
					g.Low[k][i], g.High[k][i] = math.NaN(), math.NaN()
				}
				continue
			}
			if !(hi <= MaxDrawableValue && lo >= -MaxDrawableValue) {
				g.Valid = false
			}
			if mode != AreaNormalized {
				g.Lo = min(g.Lo, lo)
				g.Hi = max(g.Hi, hi)
			} else if g.Total[i] > 0 {
				for k := range series {
					g.Low[k][i] /= g.Total[i]
					g.High[k][i] /= g.Total[i]
				}
			}
		}
	}
	s.area = g
	return g
}

// Scale computes the Y axis scale and ticks for an area chart in mode.
func (g *AreaGeometry) Scale(mode AreaMode, domain Range, hasDomain bool, thresholdValues []float64, format func(float64) string) (Linear, []Tick) {
	if mode == AreaNormalized {
		return NormalizedScale()
	}
	lo, hi := g.Lo, g.Hi
	for _, tv := range thresholdValues {
		if kernelbase.IsFinite64(tv) && math.Abs(tv) <= MaxDrawableValue {
			lo, hi = min(lo, tv), max(hi, tv)
		}
	}
	if lo == hi {
		hi = lo + 1
	} else {
		pad := (hi - lo) * 0.1
		if lo < 0 {
			lo -= pad
		}
		if hi > 0 {
			hi += pad
		}
	}
	return FinishLinearScale(lo, hi, domain, hasDomain, format)
}

// AreaBudgetTicks returns Y-axis ticks computed across all series regardless of
// visibility, alongside empty-visible ticks, so callers can reserve a visibility-
// invariant axis width when deciding whether threshold badges fit inside the plot.
func (s *TrendState) AreaBudgetTicks(mode AreaMode, domain Range, hasDomain bool, thresholdValues []float64, format func(float64) string) ([]Tick, []Tick) {
	if mode == AreaNormalized {
		_, ticks := NormalizedScale()
		return ticks, nil
	}
	n := len(s.data.Points)
	series := s.data.Series
	var lo, hi float64
	if mode == AreaOverlay {
		for _, row := range series {
			for _, v := range row.Values {
				if !math.IsNaN(v) {
					lo = min(lo, v)
					hi = max(hi, v)
				}
			}
		}
	} else {
		for i := range n {
			var up, down compensatedSum
			for _, row := range series {
				v := row.Values[i]
				if math.IsNaN(v) {
					continue
				}
				if v < 0 {
					down.add(v)
				} else {
					up.add(v)
				}
			}
			lo = min(lo, down.value())
			hi = max(hi, up.value())
		}
	}
	finish := func(a, b float64) []Tick {
		for _, tv := range thresholdValues {
			if kernelbase.IsFinite64(tv) && math.Abs(tv) <= MaxDrawableValue {
				a, b = min(a, tv), max(b, tv)
			}
		}
		if a == b {
			b = a + 1
		} else {
			pad := (b - a) * 0.1
			if a < 0 {
				a -= pad
			}
			if b > 0 {
				b += pad
			}
		}
		_, ticks := FinishLinearScale(a, b, domain, hasDomain, format)
		return ticks
	}
	return finish(lo, hi), finish(0, 0)
}

// AppendOrderedSeriesIndices appends visible series indices at point index into dst.
// When reverseStack is true, positive values appear top-down in reverse series order,
// followed by non-positive and missing values in forward order.
func (s *TrendState) AppendOrderedSeriesIndices(dst []int, index int, reverseStack bool) []int {
	if index < 0 || index >= len(s.data.Points) {
		return dst
	}
	if reverseStack {
		for k := len(s.data.Series) - 1; k >= 0; k-- {
			series := s.data.Series[k]
			if !s.hidden[series.ID] {
				if v := series.Values[index]; !math.IsNaN(v) && v > 0 {
					dst = append(dst, k)
				}
			}
		}
		for k, series := range s.data.Series {
			if !s.hidden[series.ID] {
				if v := series.Values[index]; math.IsNaN(v) || v <= 0 {
					dst = append(dst, k)
				}
			}
		}
		return dst
	}
	for k, series := range s.data.Series {
		if !s.hidden[series.ID] {
			dst = append(dst, k)
		}
	}
	return dst
}

// TrendLocale carries localized fallback labels required to format trend readings
// without coupling chartcore to a UI i18n layer.
type TrendLocale struct {
	Missing      string
	ShareUnknown string
	Total        string
}

// FormatSeriesValue formats one series value at point index, appending share
// percentage when g is in normalized mode.
func FormatSeriesValue(value float64, g *AreaGeometry, index int, format func(float64) string, loc TrendLocale) string {
	if math.IsNaN(value) {
		return loc.Missing
	}
	text := format(value)
	if g != nil && g.Mode == AreaNormalized && index >= 0 && index < len(g.Complete) {
		if !g.Complete[index] {
			return text + " · " + loc.ShareUnknown
		}
		if g.Total[index] == 0 {
			return text + " · —"
		}
		return text + fmt.Sprintf(" · %.1f%%", 100*StackFraction(value, g.Total[index]))
	}
	return text
}

// FormatStackTotal formats the stacked total at point index, or returns loc.Missing
// when any visible component is missing.
func FormatStackTotal(g *AreaGeometry, index int, format func(float64) string, loc TrendLocale) string {
	if g != nil && index >= 0 && index < len(g.Complete) && g.Complete[index] {
		return format(g.Total[index])
	}
	return loc.Missing
}

// FormatCompositionReading formats the accessible reading string for an area chart point.
func FormatCompositionReading(s *TrendState, g *AreaGeometry, index int, format func(float64) string, unit string, loc TrendLocale) string {
	if index < 0 || index >= len(s.data.Points) {
		return ""
	}
	var b strings.Builder
	b.WriteString(s.data.Points[index].Label)
	for _, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		v := series.Values[index]
		var reading string
		if math.IsNaN(v) {
			reading = loc.Missing
		} else {
			reading = WithUnit(format(v), unit)
			if g != nil && g.Mode == AreaNormalized && index < len(g.Complete) {
				if !g.Complete[index] {
					reading += " · " + loc.ShareUnknown
				} else if g.Total[index] == 0 {
					reading += " · —"
				} else {
					reading += fmt.Sprintf(" · %.1f%%", 100*StackFraction(v, g.Total[index]))
				}
			}
		}
		writeReading(&b, series.Label, reading)
	}
	if g != nil && g.Mode != AreaOverlay {
		totalText := FormatStackTotal(g, index, format, loc)
		if index < len(g.Complete) && g.Complete[index] {
			totalText = WithUnit(totalText, unit)
		}
		writeReading(&b, loc.Total, totalText)
	}
	return b.String()
}

// FormatLineReading formats the accessible reading string for a line chart point.
func FormatLineReading(s *TrendState, index int, format func(float64) string, unit string, missing string) string {
	if index < 0 || index >= len(s.data.Points) {
		return ""
	}
	var out strings.Builder
	out.WriteString(s.data.Points[index].Label)
	for _, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		value := missing
		if v := series.Values[index]; !math.IsNaN(v) {
			value = WithUnit(format(v), unit)
		}
		writeReading(&out, series.Label, value)
	}
	return out.String()
}

// VisibleThreshold describes one finite threshold inside the displayed Y domain.
type VisibleThreshold struct {
	Index int
	Value float64
	Label string
}

// FilterThresholds appends finite thresholds inside [scale.Lo, scale.Hi] into dst[:0],
// formatted and stably sorted from highest value to lowest.
func FilterThresholds(dst []VisibleThreshold, values []float64, labels []string, scale Linear, format func(float64) string) []VisibleThreshold {
	dst = dst[:0]
	n := min(len(values), len(labels))
	for i := range n {
		v := values[i]
		if !kernelbase.IsFinite64(v) || v < scale.Lo || v > scale.Hi {
			continue
		}
		dst = append(dst, VisibleThreshold{
			Index: i,
			Value: v,
			Label: labels[i] + " · " + format(v),
		})
	}
	sort.SliceStable(dst, func(i, j int) bool {
		return dst[i].Value > dst[j].Value
	})
	return dst
}

// LayoutThresholds computes non-overlapping vertical badge positions inside a
// plot of size (plotW, plotH). It populates tops in place and returns the right-side
// reserved strip width and whether badges should spill below the plot.
func LayoutThresholds(
	tops []float32,
	values []float64,
	widths, heights []float32,
	scale Linear,
	plotW, plotH, gap, inset, readoutMinW, readoutInset float32,
) (strip float32, below bool) {
	n := len(values)
	if n == 0 || len(tops) < n || len(widths) < n || len(heights) < n {
		return 0, false
	}
	if !kernelbase.PosFinite32(plotW) || !kernelbase.PosFinite32(plotH) {
		clear(tops[:n])
		return 0, true
	}
	var next, widest float32
	for i := range n {
		h := heights[i]
		y := scale.At(values[i])
		if !kernelbase.PosFinite32(h) || !kernelbase.PosFinite32(widths[i]) || !kernelbase.IsFinite64(float64(y)) {
			clear(tops[:n])
			return 0, true
		}
		tops[i] = max(next, (1-y)*plotH-h)
		next = tops[i] + h + gap
		widest = max(widest, widths[i])
	}
	bottom := plotH
	for i := n - 1; i >= 0; i-- {
		tops[i] = min(tops[i], bottom-heights[i])
		bottom = tops[i] - gap
	}
	strip = widest + 2*inset
	below = !(tops[0] >= 0 && plotW-strip >= readoutMinW+2*readoutInset)
	if below {
		strip = 0
	}
	return strip, below
}

// CrosshairAvoidSegments appends vertical crosshair Y segments into dst[:0],
// splitting around right-aligned threshold badges that intersect column x.
func CrosshairAvoidSegments(dst []Span, x float32, plot Rect, tops, widths, heights []float32, inset, pad float32) []Span {
	dst = dst[:0]
	if plot.H <= 0 {
		return dst
	}
	y1 := plot.Y + plot.H
	n := min(len(tops), min(len(widths), len(heights)))
	if n == 0 {
		return append(dst, Span{Lo: plot.Y, Hi: y1})
	}
	cur := plot.Y
	for i := range n {
		w, h := widths[i], heights[i]
		if w <= 0 || h <= 0 {
			continue
		}
		bx := plot.X + plot.W - inset - w
		if x < bx-pad || x > bx+w+pad {
			continue
		}
		by := plot.Y + tops[i]
		segEnd := min(y1, by-pad)
		if segEnd > cur {
			dst = append(dst, Span{Lo: cur, Hi: segEnd})
		}
		cur = max(cur, by+h+pad)
	}
	if y1 > cur {
		dst = append(dst, Span{Lo: cur, Hi: y1})
	}
	return dst
}

func writeReading(b *strings.Builder, label, value string) {
	if b.Len() > 0 {
		b.WriteString(", ")
	}
	b.WriteString(label)
	b.WriteString(": ")
	b.WriteString(value)
}
