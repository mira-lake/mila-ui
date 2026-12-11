package chart

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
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
	updates       changes
	targetLabels  *ui.Signal[uint64]
	core          chartcore.BarState
	seriesColors  []style.Color
	uiCatRev      uint64
	uiCatLeft     []chart.Tick
	uiCatBottom   []chart.Tick
	barCacheRev   uint64
	barKeyCache   map[barMarkCoord]any
	barLabelCache map[barMarkCoord]string
}

func (s *BarChartState) uiCategoryTicks() (left, bottom []chart.Tick) {
	if s.uiCatRev != s.core.CategoriesRev {
		s.uiCatLeft = toUITicks(s.core.Categories.Left)
		s.uiCatBottom = toUITicks(s.core.Categories.Bottom)
		s.uiCatRev = s.core.CategoriesRev
	}
	return s.uiCatLeft, s.uiCatBottom
}

func (s *BarChartState) clearBarCache(release bool) {
	s.barCacheRev = 0
	if release {
		s.barKeyCache = nil
		s.barLabelCache = nil
		return
	}
	if len(s.barKeyCache) > 0 {
		clear(s.barKeyCache)
	}
	if len(s.barLabelCache) > 0 {
		clear(s.barLabelCache)
	}
}

func (s *BarChartState) syncBarCacheRevision() {
	rev := s.core.Trend.Revision()
	if s.barCacheRev == rev {
		return
	}
	total := len(s.core.Trend.Series()) * len(s.core.Trend.Points())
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
	label := pointLabel + ", " + seriesLabel + ": " + chartcore.FormatValue(value)
	s.barLabelCache[coord] = label
	return label
}

func (s *BarChartState) sameSnapshot(data BarChartSnapshot) bool {
	if len(data.Targets) != len(s.core.Targets) || !sameSeriesColors(data.Series, s.seriesColors) {
		return false
	}
	if !s.core.Trend.SamePoints(len(data.Categories), func(i int) (string, string, float64) {
		c := data.Categories[i]
		return c.ID, c.Label, float64(i)
	}) {
		return false
	}
	for i, t := range data.Targets {
		cur := s.core.Targets[i]
		if t.CategoryID != cur.CategoryID || t.Label != cur.Label || !chartcore.SameValue(t.Value, cur.Value) {
			return false
		}
	}
	return s.core.Trend.SameSeriesValues(len(data.Series), func(i int) (string, string, []float64) {
		ser := data.Series[i]
		return ser.ID, ser.Label, ser.Values
	})
}

// Replace validates the whole update before adopting it. Reordering preserves
// inspection and legend visibility by original IDs, never by rank or label.
// Repeating a snapshot preserves animation progress.
func (s *BarChartState) Replace(data BarChartSnapshot) error {
	if s == nil {
		return nil
	}
	if s.core.Revision != 0 && s.sameSnapshot(data) {
		return nil
	}
	sameColors := sameSeriesColors(data.Series, s.seriesColors)
	cats := make([]chartcore.BarCategory, len(data.Categories))
	for i, c := range data.Categories {
		cats[i] = chartcore.BarCategory{ID: c.ID, Label: c.Label}
	}
	series := make([]chartcore.TrendSeries, len(data.Series))
	for i, ser := range data.Series {
		series[i] = chartcore.TrendSeries{ID: ser.ID, Label: ser.Label, Values: ser.Values}
	}
	targets := make([]chartcore.BarTarget, len(data.Targets))
	for i, t := range data.Targets {
		targets[i] = chartcore.BarTarget{CategoryID: t.CategoryID, Label: t.Label, Value: t.Value}
	}
	// A spelling change in a target only changes labels and readings.
	labelsOnly := len(targets) == len(s.core.Targets)
	for i, t := range targets {
		if !labelsOnly || t.CategoryID != s.core.Targets[i].CategoryID || !chartcore.SameValue(t.Value, s.core.Targets[i].Value) {
			labelsOnly = false
			break
		}
	}
	prevTrendRev := s.core.Trend.Revision()
	changed, err := s.core.Replace(cats, series, targets, !sameColors)
	if err != nil {
		return err
	}
	if changed && s.core.Trend.Revision() != prevTrendRev {
		colors := make([]style.Color, len(data.Series))
		for i, ser := range data.Series {
			colors[i] = ser.Color
		}
		s.seriesColors = colors
		s.syncBarCacheRevision()
	}
	if changed && labelsOnly && s.core.Trend.Revision() == prevTrendRev {
		notify(s.targetLabels)
	} else if changed {
		notify(s.updates.data)
	}
	return nil
}

// SelectedID returns the original ID of the category under inspection, or an
// empty string if no category is under inspection.
func (s *BarChartState) SelectedID() string {
	if s == nil {
		return ""
	}
	return s.core.Trend.SelectedID()
}

// Inspect sets the category under inspection by its original ID. An empty ID
// clears inspection. It returns false only for an unknown nonempty ID, which
// leaves the current inspection in place.
func (s *BarChartState) Inspect(id string) bool {
	if s == nil {
		return false
	}
	before := s.inspectionID()
	ok := s.core.Trend.Inspect(id)
	if before != s.inspectionID() {
		notify(s.updates.cursor)
	}
	return ok
}

// SetSeriesVisible shows or hides a series by its original ID. It returns
// whether the series exists, even if its visibility was already as requested.
func (s *BarChartState) SetSeriesVisible(id string, visible bool) bool {
	if s == nil {
		return false
	}
	before := s.SeriesVisible(id)
	ok := s.core.Trend.SetSeriesVisible(id, visible)
	if ok && before != visible {
		notify(s.updates.data)
	}
	return ok
}

// SeriesVisible reports whether id names a series in the current snapshot
// that is enabled for display. New series are visible by default.
func (s *BarChartState) SeriesVisible(id string) bool {
	if s == nil {
		return false
	}
	return s.core.Trend.SeriesVisible(id)
}

// SeriesColor returns the base display color BarChart resolves for id under t,
// honoring explicit series colors and stable automatic palette assignments.
// Hover dimming, selection attenuation and NegativeColor overrides apply on top
// of this base color during rendering. Returns zero style.Color if id is absent.
func (s *BarChartState) SeriesColor(t *ui.Theme, id string) style.Color {
	if s == nil {
		return style.Color{}
	}
	i, ok := s.core.SeriesIndexOf(id)
	if !ok {
		return style.Color{}
	}
	tok := theme.TokensFor(t)
	color := seriesColorAt(&s.core.Trend, s.seriesColors, tok, i)
	if t != nil {
		return t.Resolve(color)
	}
	return color
}
