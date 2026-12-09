package chart

import (
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarChartCategory preserves host order and original identity through ranking.
type BarChartCategory struct{ ID, Label string }

// BarChartSeries supplies one value per category in snapshot order. Values
// use the original measurement units. NaN marks a missing observation.
type BarChartSeries = LineChartSeries

// BarChartTarget is a known reference for a category. Omit unknown targets.
type BarChartTarget struct {
	CategoryID, Label string
	Value             float64
}

// BarChartSnapshot pairs categories in host order with their measured series
// and optional targets. Each target names a distinct existing category and
// uses the same units as the series. Normalized bars cannot display targets.
type BarChartSnapshot struct {
	Categories []BarChartCategory
	Series     []BarChartSeries
	Targets    []BarChartTarget
}

type barMarkKey struct {
	pointID  string
	seriesID string
}

// String formats the bar mark key for diagnostics and automation.
func (k barMarkKey) String() string {
	return "bar-" + keyutil.KeyPart(k.pointID) + "|" + keyutil.KeyPart(k.seriesID)
}

type barEmptyKey struct {
	pointID string
}

// String formats the empty bar key for diagnostics and automation.
func (k barEmptyKey) String() string {
	return "bar-empty-" + keyutil.KeyPart(k.pointID)
}

type barTargetKey struct {
	pointID string
}

// String formats the bar target key for diagnostics and automation.
func (k barTargetKey) String() string {
	return "bar-target-" + keyutil.KeyPart(k.pointID)
}

type barMarkCoord struct {
	series int
	point  int
}

// BarChartState retains a detached category snapshot and local inspection.
// Keep one zero-initialized state per chart/window and update on the UI thread.
type BarChartState struct {
	trend         LineChartState
	revision      uint64
	categoriesRev uint64
	targets       []BarChartTarget
	targetIndex   map[string]int
	seriesIndex   map[string]int
	geometry      *areaChartGeometry
	stackEnds     []barStackEnds
	categories    barCategoryLayout
	barCacheRev   uint64
	barKeyCache   map[barMarkCoord]any
	barLabelCache map[barMarkCoord]string
	barTops       []barFootprint
}

func (s *BarChartState) clearBarCache(release bool) {
	s.barCacheRev = 0
	if release {
		s.barKeyCache = nil
		s.barLabelCache = nil
		s.barTops = nil
		return
	}
	if len(s.barKeyCache) > 0 {
		clear(s.barKeyCache)
	}
	if len(s.barLabelCache) > 0 {
		clear(s.barLabelCache)
	}
	if len(s.barTops) > 0 {
		clear(s.barTops)
		s.barTops = s.barTops[:0]
	}
}

func (s *BarChartState) syncBarCacheRevision() {
	rev := s.trend.revision
	if s.barCacheRev == rev {
		return
	}
	total := len(s.trend.data.Series) * len(s.trend.data.Points)
	release := total == 0 || (len(s.barKeyCache) > 256 && len(s.barKeyCache) > total*2)
	s.clearBarCache(release)
	s.barCacheRev = rev
}

func (s *BarChartState) barMarkKeyFor(seriesIdx, pointIdx int, pointID, seriesID string) any {
	coord := barMarkCoord{series: seriesIdx, point: pointIdx}
	if key, ok := s.barKeyCache[coord]; ok {
		return key
	}
	if s.barKeyCache == nil {
		s.barKeyCache = make(map[barMarkCoord]any)
	}
	key := any(barMarkKey{pointID: pointID, seriesID: seriesID})
	s.barKeyCache[coord] = key
	return key
}

func (s *BarChartState) barMarkDefaultLabelFor(seriesIdx, pointIdx int, pointLabel, seriesLabel string, value float64) string {
	coord := barMarkCoord{series: seriesIdx, point: pointIdx}
	if label, ok := s.barLabelCache[coord]; ok {
		return label
	}
	if s.barLabelCache == nil {
		s.barLabelCache = make(map[barMarkCoord]string)
	}
	label := pointLabel + ", " + seriesLabel + ": " + lineFormatValue(value)
	s.barLabelCache[coord] = label
	return label
}

type barCategoryLayout struct {
	band         chart.Band
	centers      []float32
	bottom, left []chart.Tick
}

func barCategories(points []LineChartPoint) barCategoryLayout {
	labels := make([]string, len(points))
	for i, p := range points {
		labels[i] = p.Label
	}
	band := chart.NewBand(labels...).Padding(.3, .18)
	ticks := band.Ticks()
	left := slices.Clone(ticks)
	centers := make([]float32, len(ticks))
	for i, tick := range ticks {
		centers[i] = tick.At
		left[i].At = 1 - tick.At
	}
	return barCategoryLayout{band: band, centers: centers, bottom: ticks, left: left}
}

// A zero end means that side has no nonempty segment. Other ends are
// one-based series indices, so a fresh slice also describes stack gaps.
type barStackEnds struct{ positive, negative int }

// Replace validates the whole update before adopting it. Reordering preserves
// inspection and legend visibility by original IDs, never by rank or label.
// Repeating a snapshot preserves animation progress.
func (s *BarChartState) Replace(data BarChartSnapshot) error {
	if s == nil {
		return nil
	}
	points := s.trend.data.Points
	revision := s.trend.revision
	sameCategories := revision != 0 && slices.EqualFunc(data.Categories, points, func(c BarChartCategory, p LineChartPoint) bool {
		return c.ID == p.ID && c.Label == p.Label
	})
	if !sameCategories {
		points = make([]LineChartPoint, len(data.Categories))
		for i, p := range data.Categories {
			points[i] = LineChartPoint{ID: p.ID, Label: p.Label, X: float64(i)}
		}
	}
	sameTargets := slices.EqualFunc(data.Targets, s.targets, func(a, b BarChartTarget) bool {
		return a.CategoryID == b.CategoryID && a.Label == b.Label && sameChartValue(a.Value, b.Value)
	})
	index := s.targetIndex
	if !sameCategories || !sameTargets {
		var err error
		index, err = barTargetIndex(points, data.Targets)
		if err != nil {
			return err
		}
	}
	if err := s.trend.Replace(LineChartSnapshot{Points: points, Series: data.Series}); err != nil {
		return fmt.Errorf("bar chart: %w", err)
	}
	if revision == s.trend.revision && sameTargets {
		return nil
	}
	s.revision++
	s.targetIndex = index
	if !sameTargets {
		s.targets = slices.Clone(data.Targets)
	}
	if !sameCategories || s.categoriesRev == 0 {
		s.categories = barCategories(points)
		s.categoriesRev++
	}
	if s.trend.revision != revision {
		s.geometry = nil
		s.stackEnds = nil
		total := len(s.trend.data.Series) * len(s.trend.data.Points)
		release := total == 0 || (len(s.barKeyCache) > 256 && len(s.barKeyCache) > total*2) || (cap(s.barTops) > 256 && len(s.trend.data.Points) < cap(s.barTops)/4)
		s.clearBarCache(release)
		idx := make(map[string]int, len(s.trend.data.Series))
		for i, series := range s.trend.data.Series {
			idx[series.ID] = i
		}
		s.seriesIndex = idx
	}
	return nil
}

func barTargetIndex(points []LineChartPoint, targets []BarChartTarget) (map[string]int, error) {
	if len(targets) == 0 {
		return nil, nil
	}
	ids := make(map[string]bool, len(points))
	for _, p := range points {
		ids[p.ID] = true
	}
	index := make(map[string]int, len(targets))
	for i, t := range targets {
		_, duplicate := index[t.CategoryID]
		if !ids[t.CategoryID] || duplicate || !lineFinite(t.Value) || math.Abs(t.Value) > math.MaxFloat64/8 {
			return nil, fmt.Errorf("bar chart: invalid target for %q", t.CategoryID)
		}
		index[t.CategoryID] = i
	}
	return index, nil
}

func (s *BarChartState) target(id string) (BarChartTarget, bool) {
	i, ok := s.targetIndex[id]
	if !ok {
		return BarChartTarget{}, false
	}
	return s.targets[i], true
}

func (s *BarChartState) barGeometry(mode BarChartMode) *areaChartGeometry {
	g := s.trend.areaGeometry(AreaChartMode(mode))
	if s.geometry == g {
		return g
	}
	s.geometry = g
	s.stackEnds = nil
	if mode == BarGrouped || !g.valid {
		return g
	}
	// Only the outermost nonempty segment on each side gets a rounded cap.
	// The shared bounds run from the baseline side toward the outside edge.
	s.stackEnds = make([]barStackEnds, len(g.complete))
	for k, series := range s.trend.data.Series {
		if s.trend.hidden[series.ID] {
			continue
		}
		for i, base := range g.low[k] {
			if !g.complete[i] {
				continue
			}
			edge := g.high[k][i]
			if edge > base {
				s.stackEnds[i].positive = k + 1
			} else if edge < base {
				s.stackEnds[i].negative = k + 1
			}
		}
	}
	return g
}

// SelectedID returns the original ID of the category under inspection, or an
// empty string if no category is under inspection.
func (s *BarChartState) SelectedID() string {
	if s == nil {
		return ""
	}
	return s.trend.SelectedID()
}

// Inspect sets the category under inspection by its original ID. An empty ID
// clears inspection. It returns false only for an unknown nonempty ID, which
// leaves the current inspection in place.
func (s *BarChartState) Inspect(id string) bool {
	if s == nil {
		return false
	}
	return s.trend.Inspect(id)
}

// SetSeriesVisible shows or hides a series by its original ID. It returns
// whether the series exists, even if its visibility was already as requested.
func (s *BarChartState) SetSeriesVisible(id string, visible bool) bool {
	if s == nil {
		return false
	}
	return s.trend.SetSeriesVisible(id, visible)
}

// SeriesVisible reports whether id names a series in the current snapshot
// that is enabled for display. New series are visible by default.
func (s *BarChartState) SeriesVisible(id string) bool {
	if s == nil {
		return false
	}
	return s.trend.SeriesVisible(id)
}

// SeriesColor returns the base display color BarChart resolves for id under t,
// honoring explicit series colors and stable automatic palette assignments.
// Hover dimming, selection attenuation and NegativeColor overrides apply on top
// of this base color during rendering. Returns zero ui.Color if id is absent.
func (s *BarChartState) SeriesColor(t *ui.Theme, id string) ui.Color {
	if s == nil {
		return ui.Color{}
	}
	i, ok := s.seriesIndex[id]
	if !ok || i < 0 || i >= len(s.trend.data.Series) {
		return ui.Color{}
	}
	tok := theme.TokensFor(t)
	return s.trend.lineColor(tok, s.trend.data.Series[i])
}
