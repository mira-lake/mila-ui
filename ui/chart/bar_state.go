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
type BarChartCategory struct {
	// ID uniquely identifies this category within a snapshot and across updates.
	ID string
	// Label is the display text shown on the category axis and inspection readout.
	Label string
}

// BarChartSeries supplies one value per category in snapshot order. Values
// use the original measurement units. NaN marks a missing observation.
type BarChartSeries = LineChartSeries

// BarChartTarget is a known reference for a category. Omit unknown targets.
type BarChartTarget struct {
	// CategoryID identifies the existing BarChartCategory this target belongs to.
	CategoryID string
	// Label names the target entry in the legend and category readout.
	Label string
	// Value sets the reference mark position in series measurement units.
	Value float64
}

// BarChartSnapshot pairs categories in host order with their measured series
// and optional targets. Each target names a distinct existing category and
// uses the same units as the series. Normalized bars cannot display targets.
type BarChartSnapshot struct {
	// Categories lists the ordered discrete categories for the snapshot.
	Categories []BarChartCategory
	// Series lists the measured series aligned one-to-one with Categories.
	Series []BarChartSeries
	// Targets lists optional per-category reference marks for grouped and stacked modes.
	Targets []BarChartTarget
}

type barMarkCoord struct {
	series int
	point  int
}

type barLabelEntry struct {
	value float64
	label string
}

// BarChartState retains a detached category snapshot and local inspection.
// Keep one zero-initialized state per chart/window and update on the UI thread.
type BarChartState struct {
	updates        changes
	targetLabels   *ui.Signal[uint64]
	targetGeometry uint64
	core           chartcore.BarState
	seriesColors   []style.Color
	uiCatRev       uint64
	uiCatLeft      []chart.Tick
	uiCatBottom    []chart.Tick
	barKeyRev      uint64
	barLabelRev    uint64
	barKeyCache    map[barMarkCoord]string
	barLabelCache  map[barMarkCoord]barLabelEntry
}

func (s *BarChartState) uiCategoryTicks() (left, bottom []chart.Tick) {
	if s.uiCatRev != s.core.CategoriesRev {
		s.uiCatLeft = toUITicks(s.core.Categories.Left)
		s.uiCatBottom = toUITicks(s.core.Categories.Bottom)
		s.uiCatRev = s.core.CategoriesRev
	}
	return s.uiCatLeft, s.uiCatBottom
}

func (s *BarChartState) syncBarCacheRevision() {
	keyRev := s.core.Trend.StructRev()
	labelRev := s.core.Trend.TextStructRev()
	total := len(s.core.Trend.Series()) * len(s.core.Trend.Points())
	if s.barKeyRev != keyRev || total == 0 {
		if total == 0 || (len(s.barKeyCache) > 256 && len(s.barKeyCache) > total*2) {
			s.barKeyCache = nil
		} else if len(s.barKeyCache) > 0 {
			clear(s.barKeyCache)
		}
		s.barKeyRev = keyRev
	}
	if s.barLabelRev != labelRev || total == 0 {
		if total == 0 || (len(s.barLabelCache) > 256 && len(s.barLabelCache) > total*2) {
			s.barLabelCache = nil
		} else if len(s.barLabelCache) > 0 {
			clear(s.barLabelCache)
		}
		s.barLabelRev = labelRev
	}
}

func (s *BarChartState) barMarkKeyFor(seriesIdx, pointIdx int, pointID, seriesID string) string {
	coord := barMarkCoord{series: seriesIdx, point: pointIdx}
	if key, ok := s.barKeyCache[coord]; ok {
		return key
	}
	if s.barKeyCache == nil {
		s.barKeyCache = make(map[barMarkCoord]string)
	}
	key := "bar-" + keyutil.KeyPart(pointID) + "|" + keyutil.KeyPart(seriesID)
	s.barKeyCache[coord] = key
	return key
}

func (s *BarChartState) barMarkDefaultLabelFor(seriesIdx, pointIdx int, pointLabel, seriesLabel string, value float64) string {
	coord := barMarkCoord{series: seriesIdx, point: pointIdx}
	if entry, ok := s.barLabelCache[coord]; ok && chartcore.SameValue(entry.value, value) {
		return entry.label
	}
	if s.barLabelCache == nil {
		s.barLabelCache = make(map[barMarkCoord]barLabelEntry)
	}
	label := pointLabel + ", " + seriesLabel + ": " + chartcore.FormatValue(value)
	s.barLabelCache[coord] = barLabelEntry{value: value, label: label}
	return label
}

func (s *BarChartState) sameTargets(targets []BarChartTarget) bool {
	if len(targets) != len(s.core.Targets) {
		return false
	}
	for i, t := range targets {
		cur := s.core.Targets[i]
		if t.CategoryID != cur.CategoryID || t.Label != cur.Label || !chartcore.SameValue(t.Value, cur.Value) {
			return false
		}
	}
	return true
}

func (s *BarChartState) sameTrendData(data BarChartSnapshot) bool {
	if !s.core.Trend.SamePoints(len(data.Categories), func(i int) (string, string, float64) {
		c := data.Categories[i]
		return c.ID, c.Label, float64(i)
	}) {
		return false
	}
	return sameTrendSeries(&s.core.Trend, data.Series)
}

// Replace validates the whole update before adopting it. Reordering preserves
// inspection and legend visibility by original IDs, never by rank or label.
// Repeating a snapshot preserves animation progress.
func (s *BarChartState) Replace(data BarChartSnapshot) error {
	if s == nil {
		return nil
	}
	sameColors := sameSeriesColors(data.Series, s.seriesColors)
	sameTargets := s.sameTargets(data.Targets)
	sameTrend := s.core.Revision != 0 && s.sameTrendData(data)
	if s.core.Revision != 0 && sameColors && sameTargets && sameTrend {
		return nil
	}
	cats := make([]chartcore.BarCategory, len(data.Categories))
	for i, c := range data.Categories {
		cats[i] = chartcore.BarCategory{ID: c.ID, Label: c.Label}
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
	before := s.inspectionID()
	changed, err := s.core.Replace(cats, trendSeries(data.Series), targets, !sameTrend || !sameColors)
	if err != nil {
		return err
	}
	if s.uiCatRev != s.core.CategoriesRev {
		s.uiCatLeft = nil
		s.uiCatBottom = nil
		if len(s.core.Categories.Left) == 0 {
			s.uiCatRev = s.core.CategoriesRev
		}
	}
	if changed && (!sameColors || s.core.Trend.Revision() != prevTrendRev) {
		s.seriesColors = cloneSeriesColors(data.Series)
		s.syncBarCacheRevision()
	}
	if changed && !labelsOnly {
		s.targetGeometry++
	}
	if changed && sameColors && labelsOnly && s.core.Trend.Revision() == prevTrendRev {
		notify(s.targetLabels)
	} else if changed {
		if !sameTargets {
			notify(s.targetLabels)
		}
		s.updates.replaced(before, s.inspectionID())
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
	if ok {
		s.updates.host++
	}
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

// SeriesColor returns the base display color BarChart resolves for id under tok,
// honoring explicit series colors and stable automatic palette assignments.
// When tok is nil, it falls back to default Light tokens.
// Hover dimming, selection attenuation and NegativeColor overrides apply on top
// of this base color during rendering. Returns zero style.Color if id is absent.
func (s *BarChartState) SeriesColor(tok *theme.Tokens, id string) style.Color {
	if s == nil {
		return style.Color{}
	}
	i, ok := s.core.SeriesIndexOf(id)
	if !ok {
		return style.Color{}
	}
	if tok == nil {
		tok = theme.TokensPtrFor(nil)
	}
	color := seriesColorAt(&s.core.Trend, s.seriesColors, tok, i)
	if tok.Native != nil {
		return tok.Native.Resolve(color)
	}
	return color
}

func (s *BarChartState) layoutRevision() uint64 {
	return s.core.Trend.StructRev() + s.core.Trend.Visibility()
}
