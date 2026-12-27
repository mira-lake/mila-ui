package chartcore

import (
	"fmt"
	"math"
	"math/big"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// PieStatusKind classifies whether a pie composition can render sectors or must
// show a placeholder ring and status message.
type PieStatusKind uint8

const (
	// PieStatusOK indicates a complete composition with a positive total.
	PieStatusOK PieStatusKind = iota
	// PieStatusAllHidden indicates every item is currently hidden via the legend.
	PieStatusAllHidden
	// PieStatusUnknown indicates at least one visible item has a NaN observation.
	PieStatusUnknown
	// PieStatusZero indicates every visible item is zero.
	PieStatusZero
)

// PieItem represents one nonnegative category in clockwise order from twelve o'clock.
type PieItem struct {
	ID, Label string
	Value     float64
}

// PieGeometry caches sector angles, visible ordering, and completeness for one
// revision, visibility generation, and donut setting.
type PieGeometry struct {
	Revision, Visibility uint64
	Donut                bool
	Total                float64
	Complete             bool
	Visible              []string
	IDs                  []string
	Indices              []int
	Slices               []Slice
}

// PieState retains detached pie items, legend visibility, local inspection, and
// cached composition geometry.
type PieState struct {
	Legend    TrendState
	inspected string
	geometry  *PieGeometry
}

// PieSumExceedsLimit compares the exact sum of positive items with MaxDrawableValue.
func PieSumExceedsLimit(items []PieItem) bool {
	// Every finite binary64 is a multiple of 2^-1074 below 2^1024.
	// Allow one carry bit for the addition that first crosses the limit.
	const precision = 1074 + 1024 + 1
	total, next := new(big.Float).SetPrec(precision), new(big.Float).SetPrec(precision)
	var value big.Float
	limit := big.NewFloat(MaxDrawableValue)
	for _, item := range items {
		if item.Value > 0 && kernelbase.IsFinite64(item.Value) {
			next.Add(total, value.SetFloat64(item.Value))
			if next.Cmp(limit) > 0 {
				return true
			}
			total, next = next, total
		}
	}
	return false
}

// Replace validates and adopts items while preserving inspection and
// visibility by ID. When forceChange is true, identical item values still refresh
// revision and geometry caches (for example when explicit display colors changed).
func (s *PieState) Replace(items []PieItem, forceChange bool) (bool, error) {
	sameItems := false
	if !forceChange && s.Legend.Revision() != 0 {
		existing := s.Legend.Series()
		sameItems = len(items) == len(existing)
		if sameItems {
			for i, item := range items {
				series := existing[i]
				if item.ID != series.ID || item.Label != series.Label || len(series.Values) == 0 || !SameValue(item.Value, series.Values[0]) {
					sameItems = false
					break
				}
			}
		}
	}
	changed := false
	if !sameItems {
		if err := s.replaceLegend(items, forceChange); err != nil {
			return false, err
		}
		s.geometry = nil
		changed = true
	}
	if s.inspected != "" && !s.ItemVisible(s.inspected) {
		s.inspected = ""
	}
	return changed, nil
}

func (s *PieState) replaceLegend(items []PieItem, forceChange bool) error {
	next := TrendSnapshot{Series: make([]TrendSeries, 0, len(items))}
	if len(items) > 0 {
		next.Points = []TrendPoint{{ID: "composition"}}
	}
	upper := 0.0
	for _, item := range items {
		if !math.IsNaN(item.Value) {
			if item.Value < 0 || item.Value > MaxDrawableValue || math.IsInf(item.Value, 0) {
				return fmt.Errorf("pie chart: unsupported value for %q", item.ID)
			}
			if item.Value > 0 {
				upper = math.Nextafter(upper+item.Value, math.Inf(1))
			}
		}
		next.Series = append(next.Series, TrendSeries{ID: item.ID, Label: item.Label, Values: []float64{item.Value}})
	}
	// The rounded-up bound handles ordinary data. Near the limit, compare the
	// exact sum so adding a tiny value to a large one cannot depend on order.
	if upper > MaxDrawableValue && PieSumExceedsLimit(items) {
		return fmt.Errorf("pie chart: sum exceeds supported range")
	}
	if _, err := s.Legend.Replace(next, forceChange); err != nil {
		return fmt.Errorf("pie chart: %w", err)
	}
	return nil
}

// InspectedID returns the ID of the currently inspected category, or empty.
func (s *PieState) InspectedID() string {
	return s.inspected
}

// SetInspectedID updates the inspected category ID directly after hit-testing or navigation.
func (s *PieState) SetInspectedID(id string) {
	s.inspected = id
}

// SanitizeInspection clears inspection if the inspected item is no longer visible.
func (s *PieState) SanitizeInspection() {
	if s.inspected != "" && !s.ItemVisible(s.inspected) {
		s.inspected = ""
	}
}

// Inspect selects a visible category by ID, or clears inspection for an empty ID.
func (s *PieState) Inspect(id string) bool {
	if id != "" && !s.ItemVisible(id) {
		return false
	}
	s.inspected = id
	return true
}

// SetItemVisible shows or hides category id, clearing inspection if hidden.
func (s *PieState) SetItemVisible(id string, visible bool) bool {
	if !s.Legend.SetSeriesVisible(id, visible) {
		return false
	}
	if !visible && s.inspected == id {
		s.inspected = ""
	}
	return true
}

// ItemVisible reports whether category id exists and is visible.
func (s *PieState) ItemVisible(id string) bool {
	return s.Legend.SeriesVisible(id)
}

// Item returns a series and index. Its Values slice is borrowed read-only.
func (s *PieState) Item(id string) (TrendSeries, int, bool) {
	for i, item := range s.Legend.Series() {
		if item.ID == id {
			return item, i, true
		}
	}
	return TrendSeries{}, -1, false
}

// ActiveItemID resolves the emphasized category ID in priority order:
// legend hover/focus, inspected category, then visible host-selected ID.
func (s *PieState) ActiveItemID(legendHighlight, selectedID string) string {
	if legendHighlight != "" && s.ItemVisible(legendHighlight) {
		return legendHighlight
	}
	if s.inspected != "" {
		return s.inspected
	}
	if selectedID != "" && s.ItemVisible(selectedID) {
		return selectedID
	}
	return ""
}

// Composition returns borrowed read-only geometry until the next change. It computes and caches slice geometry for the current visible items.
func (s *PieState) Composition(donut bool) *PieGeometry {
	if g := s.geometry; g != nil && g.Revision == s.Legend.Revision() && g.Visibility == s.Legend.Visibility() && g.Donut == donut {
		return g
	}
	g := &PieGeometry{
		Revision:   s.Legend.Revision(),
		Visibility: s.Legend.Visibility(),
		Donut:      donut,
		Complete:   true,
	}
	n := len(s.Legend.Series())
	g.Visible = make([]string, 0, n)
	g.IDs = make([]string, 0, n)
	g.Indices = make([]int, 0, n)
	values := make([]float64, 0, n)
	var total compensatedSum
	for i, item := range s.Legend.Series() {
		if s.Legend.SeriesHidden(item.ID) {
			continue
		}
		g.Visible = append(g.Visible, item.ID)
		v := item.Values[0]
		if math.IsNaN(v) {
			g.Complete = false
		} else {
			total.add(v)
			if v > 0 {
				g.IDs = append(g.IDs, item.ID)
				g.Indices = append(g.Indices, i)
				values = append(values, v)
			}
		}
	}
	g.Total = total.value()
	if g.Complete {
		// Solid pies have inner radius 0, where angular padding creates tapered
		// V-shaped cracks. Keep solid pies flush and seamless; reserve parallel
		// geometric gaps for donuts where inner > 0 produces uniform-width
		// breathing space against the enclosing surface, capped for tiny slices.
		pad := 0.0
		if donut && len(values) > 1 {
			minShare := values[0]
			for _, v := range values[1:] {
				minShare = min(minShare, v)
			}
			pad = min(0.028, (minShare/g.Total)*2*math.Pi*0.25)
		}
		g.Slices = Pie(values, pad)
	} else {
		// Unknown categories have no known fraction of the whole.
		g.IDs = nil
		g.Indices = nil
	}
	s.geometry = g
	return g
}

// PieStatus determines the placeholder status for composition g.
func PieStatus(g *PieGeometry) PieStatusKind {
	if g == nil || len(g.Visible) == 0 {
		return PieStatusAllHidden
	}
	if !g.Complete {
		return PieStatusUnknown
	}
	if g.Total == 0 {
		return PieStatusZero
	}
	return PieStatusOK
}

// FormatPieItem formats a pie category's value (with optional unit) and percentage share.
func FormatPieItem(g *PieGeometry, v float64, format func(float64) string, unit, missingText string) (value, share string) {
	if math.IsNaN(v) {
		return missingText, "—"
	}
	value, share = format(v), "—"
	if unit != "" {
		value += " " + unit
	}
	if g != nil && g.Complete && g.Total > 0 {
		share = fmt.Sprintf("%.1f%%", v/g.Total*100)
	}
	return value, share
}

// FormatPieReading formats the accessible summary line for one pie item.
func FormatPieReading(label string, g *PieGeometry, v float64, format func(float64) string, unit, missingText string) string {
	value, share := FormatPieItem(g, v, format, unit, missingText)
	return label + "  " + value + " · " + share
}

// Pie divides a full circle clockwise from twelve o'clock among positive finite values.
// Non-positive, NaN, and infinite values receive zero sweep; pad is clamped to fit.
func Pie(values []float64, pad float64) []Slice {
	return PieInto(nil, values, pad)
}

// PieInto populates dst[:0] with pie slices for values and angular padding pad.
func PieInto(dst []Slice, values []float64, pad float64) []Slice {
	if len(values) == 0 {
		return dst[:0]
	}
	var n, largest float64
	for _, v := range values {
		if v > 0 && kernelbase.IsFinite64(v) {
			n++
			largest = max(largest, v)
		}
	}
	var sum compensatedSum
	for _, v := range values {
		if v > 0 && kernelbase.IsFinite64(v) {
			sum.add(v / largest)
		}
	}
	if !kernelbase.IsFinite64(pad) {
		pad = 0
	}
	pad = max(0, min(pad, 2*math.Pi/max(n, 1)))
	available := 2*math.Pi - n*pad
	dst = ResizeSlice(dst, len(values))
	a := 0.0
	for i, v := range values {
		if !(v > 0 && kernelbase.IsFinite64(v)) {
			dst[i] = Slice{Start: a, End: a}
			continue
		}
		end := min(2*math.Pi, a+pad+available*((v/largest)/sum.value()))
		n--
		if n == 0 {
			end = 2 * math.Pi
		}
		dst[i] = Slice{Start: a, End: end, Pad: pad}
		a = end
	}
	return dst
}

// Polar converts polar coordinates (radius r, clockwise angle from twelve o'clock)
// around center (cx, cy) into Cartesian coordinates.
func Polar(cx, cy, r float32, angle float64) (x, y float32) {
	return cx + r*float32(math.Sin(angle)), cy - r*float32(math.Cos(angle))
}

// PieOuterRadius computes the resting outer radius for a pie inscribed in r.
func PieOuterRadius(r Rect) float32 {
	return max(float32(0), min(r.W, r.H)/2-10)
}

// PieDonutCenterMetrics describes how center summary text fits inside a donut hole.
type PieDonutCenterMetrics struct {
	Show      bool
	ShowLabel bool
	ShowMeta  bool
	MaxWidth  float32
	ValueSize float32
	LabelSize float32
	Gap       float32
}

// PieDonutCenterLayout sizes and progressively trims donut center content to
// fit strictly inside the inner ring diameter without overlapping sectors.
func PieDonutCenterLayout(plotW, plotH, innerRatio, microSize float32) PieDonutCenterMetrics {
	if !kernelbase.PosFinite32(plotW) || !kernelbase.PosFinite32(plotH) || !kernelbase.PosFinite32(innerRatio) {
		return PieDonutCenterMetrics{}
	}
	if !kernelbase.PosFinite32(microSize) {
		microSize = 11
	}
	outer := PieOuterRadius(Rect{W: plotW, H: plotH})
	inner := outer * innerRatio
	safeR := inner - max(float32(4), inner*0.1)
	if safeR < 14 {
		return PieDonutCenterMetrics{}
	}
	labelSize := max(float32(10), min(microSize, safeR*0.24))
	valueSize := max(float32(12), min(float32(26), safeR*0.40))
	gap := float32(2)
	if safeR < 36 {
		gap = 1
	}
	lineH := func(sz float32) float32 { return sz * 1.25 }
	chord := func(halfH float32) float32 {
		if halfH >= safeR {
			return 0
		}
		return 2 * float32(math.Sqrt(float64(safeR*safeR-halfH*halfH)))
	}

	h3 := 2*lineH(labelSize) + lineH(valueSize) + 2*gap
	if h3/2 < safeR*0.85 {
		if w := chord(h3 / 2); w >= 48 {
			return PieDonutCenterMetrics{
				Show: true, ShowLabel: true, ShowMeta: true,
				MaxWidth: min(float32(120), w), ValueSize: valueSize, LabelSize: labelSize, Gap: gap,
			}
		}
	}
	h2 := lineH(labelSize) + lineH(valueSize) + gap
	if h2/2 < safeR*0.85 {
		if w := chord(h2 / 2); w >= 40 {
			return PieDonutCenterMetrics{
				Show: true, ShowLabel: true, ShowMeta: false,
				MaxWidth: min(float32(120), w), ValueSize: valueSize, LabelSize: labelSize, Gap: gap,
			}
		}
	}
	h1 := lineH(valueSize)
	if h1/2 < safeR*0.90 {
		if w := chord(h1 / 2); w >= 24 {
			return PieDonutCenterMetrics{
				Show: true, ShowLabel: false, ShowMeta: false,
				MaxWidth: min(float32(120), w), ValueSize: valueSize, LabelSize: labelSize, Gap: gap,
			}
		}
	}
	return PieDonutCenterMetrics{}
}

// BuildSectorPath emits cubic Bezier curves for a pie wedge or donut sector into sink.
func BuildSectorPath(sink PathSink, cx, cy, inner, outer float32, s Slice) {
	if sink == nil || !kernelbase.IsFinite64(float64(cx)) || !kernelbase.IsFinite64(float64(cy)) || !kernelbase.PosFinite32(outer) || s.End <= s.Start || !kernelbase.IsFinite64(s.Start) || !kernelbase.IsFinite64(s.End) {
		return
	}
	if !kernelbase.IsFinite64(float64(inner)) {
		inner = 0
	}
	inner = max(0, min(inner, outer))
	pad := s.Pad
	if !kernelbase.IsFinite64(pad) || pad < 0 {
		pad = 0
	}
	end := min(s.End, s.Start+2*math.Pi)
	gap := pad * math.Sqrt(float64(inner*inner+outer*outer))
	angles := func(r float32) (a0, a1 float64) {
		a0, a1 = s.Start, end
		if gap > 0 && r > 0 {
			d := math.Asin(min(1, gap/2/float64(r)))
			if a1-a0 > 2*d {
				return a0 + d, a1 - d
			}
			m := (a0 + a1) / 2
			return m, m
		}
		return a0, a1
	}
	a0, a1 := angles(outer)
	x, y := Polar(cx, cy, outer, a0)
	sink.MoveTo(x, y)
	emitArc(sink, cx, cy, outer, a0, a1)
	if inner > 0 {
		b0, b1 := angles(inner)
		x, y = Polar(cx, cy, inner, b1)
		sink.LineTo(x, y)
		emitArc(sink, cx, cy, inner, b1, b0)
	} else {
		sink.LineTo(cx, cy)
	}
	sink.Close()
}

func emitArc(sink PathSink, cx, cy, r float32, a0, a1 float64) {
	n := int(math.Ceil(math.Abs(a1-a0) / (math.Pi / 2)))
	if n == 0 {
		return
	}
	step := (a1 - a0) / float64(n)
	k := float32(4.0 / 3 * math.Tan(step/4))
	for i := range n {
		b0, b1 := a0+float64(i)*step, a0+float64(i+1)*step
		x0, y0 := Polar(cx, cy, r, b0)
		x1, y1 := Polar(cx, cy, r, b1)
		t0x, t0y := float32(math.Cos(b0)), float32(math.Sin(b0))
		t1x, t1y := float32(math.Cos(b1)), float32(math.Sin(b1))
		sink.CubeTo(x0+k*r*t0x, y0+k*r*t0y, x1-k*r*t1x, y1-k*r*t1y, x1, y1)
	}
}

// PieMotionState manages smooth angle transitions across same-topology pie updates
// while snapping on visibility or category reordering.
type PieMotionState struct {
	Geometry      *PieGeometry
	From, Current []Slice
	Started       time.Time
	Enter         bool
}

// Progress returns cubic ease-out progress in [0, 1].
func (m *PieMotionState) Progress(now time.Time, duration time.Duration) float64 {
	if m.Started.IsZero() || duration <= 0 {
		return 1
	}
	q := min(1, max(0, float64(now.Sub(m.Started))/float64(duration)))
	return 1 - (1-q)*(1-q)*(1-q)
}

// StopMotion settles any in-flight pie transition immediately.
func (m *PieMotionState) StopMotion() {
	m.Started = time.Time{}
}

// Angles returns interpolated angles borrowed until the next motion update.
func (m *PieMotionState) Angles(q float64) []Slice {
	if m.Geometry == nil {
		return nil
	}
	target := m.Geometry.Slices
	if q >= 1 || m.Enter || len(m.From) != len(target) {
		return target
	}
	m.Current = ResizeSlice(m.Current, len(target))
	for i, b := range target {
		a := m.From[i]
		m.Current[i] = Slice{
			Start: a.Start + (b.Start-a.Start)*q,
			End:   a.End + (b.End-a.End)*q,
			Pad:   a.Pad + (b.Pad-a.Pad)*q,
		}
	}
	return m.Current
}

// Prepare retargets pie angle animation for a non-nil geometry snapshot.
func (m *PieMotionState) Prepare(now time.Time, duration time.Duration, g *PieGeometry, reduced bool) bool {
	changed := false
	if old := m.Geometry; old != g {
		switch {
		case old == nil:
			changed = true
			m.Enter, m.Started = true, now
		case old.Visibility != g.Visibility || !kernelbase.StringsEqual(old.Visible, g.Visible) || !kernelbase.StringsEqual(old.IDs, g.IDs):
			m.Enter, m.Started = false, time.Time{}
			m.From, m.Current = nil, nil
		case !pieSlicesEqual(old.Slices, g.Slices):
			m.From = append(m.From[:0], m.Angles(m.Progress(now, duration))...)
			m.Current = append(m.Current[:0], g.Slices...)
			changed = true
			m.Enter, m.Started = false, now
		}
		m.Geometry = g
	}
	if reduced {
		m.Started = time.Time{}
	}
	return changed
}

func pieSlicesEqual(a, b []Slice) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
