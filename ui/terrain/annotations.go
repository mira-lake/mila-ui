package terrain

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type terrainTick struct {
	Text  string
	Box   ui.Rect
	Inset bool
}

type terrainAnnotations struct {
	Cell               int
	Day, Hour, Readout ui.Rect
	label              string
	Days               [7]terrainTick
	Hours              [8]terrainTick
}

func (m *terrainMotion) annotationCell(unavailable bool) int {
	if unavailable || m.pressing {
		return -1
	}
	if m.Highlight >= 0 {
		return m.Highlight
	}
	return m.Fly
}

type terrainTickMetricsKey struct {
	valid     bool
	days      [7]string
	wideTicks bool
	tokStamp  uint64
	font      string
	caption   float32
	hasSys    bool
	textGen   uint64
}

type terrainTextStyleKey struct {
	tokStamp uint64
	font     string
	caption  float32
	hasSys   bool
	textGen  uint64
}

// The camera moves every frame. Axis tick measurements depend only on day
// labels, tick width class, typography, text-system generation, and theme;
// active-hour badge and readout measurements invalidate independently.
type terrainAnnotationCache struct {
	tickKey  terrainTickMetricsKey
	dayText  [7]string
	hourText [8]string
	daySize  [7]terraincore.Size
	hourSize [8]terraincore.Size

	labelValid   bool
	labelRev     uint64
	labelCell    int
	labelUnit    string
	labelDay     string
	labelHour    TerrainHour
	labelSignbit bool
	labelText    string

	activeStyle   terrainTextStyleKey
	dayBadgeValid bool
	dayBadgeText  string
	dayBadgeSize  terraincore.Size

	hourBadgeValid bool
	hourBadgeValue int
	hourBadgeSize  terraincore.Size

	readoutValid bool
	readoutLabel string
	readoutWidth float32
	readoutSize  terraincore.Size
}

func (cache *terrainAnnotationCache) layout(c *ui.Context, tok *theme.Tokens, s *ActivityTerrainState, o ActivityTerrainOptions, scene *terrainSceneCache, cell int, unit string, controls ui.Rect) terrainAnnotations {
	var (
		hasSys  bool
		textGen uint64
	)
	if c != nil {
		if sys := c.TextSystem(); sys != nil {
			hasSys = true
			textGen = sys.Generation()
		}
	}
	stamp := paintutil.TokenStamp(tok)
	textStyle := terrainTextStyleKey{
		tokStamp: stamp,
		font:     tok.Typography.UIFont,
		caption:  tok.Typography.Caption,
		hasSys:   hasSys,
		textGen:  textGen,
	}
	tickKey := terrainTickMetricsKey{
		valid:     true,
		days:      s.adopted.days,
		wideTicks: scene.Width >= 560,
		tokStamp:  stamp,
		font:      textStyle.font,
		caption:   textStyle.caption,
		hasSys:    hasSys,
		textGen:   textGen,
	}
	if cache.tickKey != tickKey {
		cache.measureTicks(tok, s.adopted.days, scene.Width)
		cache.tickKey = tickKey
	}

	a := terrainAnnotations{Cell: cell}
	metrics := terraincore.AnnotationMetrics{
		Days:  cache.daySize,
		Hours: cache.hourSize,
	}
	for day := range a.Days {
		a.Days[day].Text = cache.dayText[day]
	}
	for i := range a.Hours {
		a.Hours[i].Text = cache.hourText[i]
	}

	if cell >= 0 {
		a.label, metrics.Day, metrics.Hour, metrics.Readout = cache.measureActive(tok, textStyle, s, o, scene.Width, cell, unit)
	}

	layout := terraincore.LayoutAnnotations(scene.Projection, &scene.heights, metrics, cell)
	initial := placeAnnotations(a, layout)
	if cell < 0 || controls.Empty() || initial.Day.Intersect(controls).Empty() && initial.Hour.Intersect(controls).Empty() && initial.Readout.Intersect(controls).Empty() {
		return initial
	}
	// If an active label meets the toolbar, fit the annotations below it.
	// Translate the projection into that area without changing the camera,
	// so the kernel still avoids the same cap and the other labels.
	inset := controls.Y + controls.H
	p := scene.Projection
	p.Height -= inset
	p.CenterY -= inset
	layout = terraincore.LayoutAnnotations(p, &scene.heights, metrics, cell)
	layout.Day.Y += inset
	layout.Hour.Y += inset
	layout.Readout.Y += inset
	for i := range layout.Days {
		layout.Days[i].Y += inset
	}
	for i := range layout.Hours {
		layout.Hours[i].Y += inset
	}
	return placeAnnotations(a, layout)
}

func shapeTerrainText(tok *theme.Tokens, text string, weight int, width float32) (float32, float32) {
	l := ui.ShapeText(text, style.Of(style.Font(tok.Typography.UIFont), style.FontSize(tok.Typography.Caption), style.FontWeight(style.Weight(weight))), width)
	return l.Width, l.Height
}

func (cache *terrainAnnotationCache) measureTicks(tok *theme.Tokens, days [7]string, width float32) {
	for day, label := range days {
		runes := []rune(label)
		if len(runes) > 7 {
			label = string(runes[:6]) + "…"
		}
		cache.dayText[day] = label
		w, h := shapeTerrainText(tok, label, 400, 0)
		cache.daySize[day] = terraincore.Size{W: w, H: h}
	}
	for i := range cache.hourText {
		label := terrainHourTick(i*3, width)
		cache.hourText[i] = label
		w, h := shapeTerrainText(tok, label, 400, 0)
		cache.hourSize[i] = terraincore.Size{W: w, H: h}
	}
}

func (cache *terrainAnnotationCache) resolveActiveLabel(s *ActivityTerrainState, o ActivityTerrainOptions, cell int, unit string) string {
	dayText := s.adopted.days[cell/24]
	hour := s.adopted.hours[cell]
	signbit := math.Signbit(hour.Value)
	if cache.labelValid && cache.labelCell == cell && cache.labelUnit == unit {
		if cache.labelRev == s.dataRevision {
			return cache.labelText
		}
		if cache.labelDay == dayText && cache.labelHour == hour && cache.labelSignbit == signbit {
			cache.labelRev = s.dataRevision
			return cache.labelText
		}
	}
	label := terrainHourLabel(s, cell, o, unit)
	cache.labelValid = true
	cache.labelRev = s.dataRevision
	cache.labelCell = cell
	cache.labelUnit = unit
	cache.labelDay = dayText
	cache.labelHour = hour
	cache.labelSignbit = signbit
	cache.labelText = label
	return label
}

func (cache *terrainAnnotationCache) measureActive(
	tok *theme.Tokens,
	textStyle terrainTextStyleKey,
	s *ActivityTerrainState,
	o ActivityTerrainOptions,
	width float32,
	cell int,
	unit string,
) (string, terraincore.Size, terraincore.Size, terraincore.Size) {
	styleChanged := cache.activeStyle != textStyle
	if styleChanged {
		cache.activeStyle = textStyle
		cache.dayBadgeValid = false
		cache.hourBadgeValid = false
		cache.readoutValid = false
	}

	dayText := s.adopted.days[cell/24]
	if !cache.dayBadgeValid || cache.dayBadgeText != dayText {
		dw, dh := shapeTerrainText(tok, dayText, 600, 0)
		cache.dayBadgeValid = true
		cache.dayBadgeText = dayText
		cache.dayBadgeSize = terraincore.Size{
			W: min(124, float32(math.Ceil(float64(dw)))+20),
			H: float32(math.Ceil(float64(dh))) + 6,
		}
	}

	hour := cell % 24
	if !cache.hourBadgeValid || cache.hourBadgeValue != hour {
		hw, hh := shapeTerrainText(tok, fmt.Sprintf("%02d:00", hour), 600, 0)
		cache.hourBadgeValid = true
		cache.hourBadgeValue = hour
		cache.hourBadgeSize = terraincore.Size{
			W: max(56, float32(math.Ceil(float64(hw)))+18),
			H: float32(math.Ceil(float64(hh))) + 6,
		}
	}

	label := cache.resolveActiveLabel(s, o, cell, unit)
	if !cache.readoutValid || cache.readoutLabel != label || cache.readoutWidth != width {
		w, _ := shapeTerrainText(tok, label, 500, 0)
		w = min(max(1, width-16), min(240, max(80, float32(math.Ceil(float64(w)))+22)))
		_, h := shapeTerrainText(tok, label, 500, max(1, w-22))
		_, line := shapeTerrainText(tok, "M", 500, 0)
		cache.readoutValid = true
		cache.readoutLabel = label
		cache.readoutWidth = width
		cache.readoutSize = terraincore.Size{W: w, H: min(h, 2*line) + 16}
	}

	return label, cache.dayBadgeSize, cache.hourBadgeSize, cache.readoutSize
}

func placeAnnotations(a terrainAnnotations, layout terraincore.AnnotationLayout) terrainAnnotations {
	a.Day, a.Hour, a.Readout = ui.Rect(layout.Day), ui.Rect(layout.Hour), ui.Rect(layout.Readout)
	for i, box := range layout.Days {
		a.Days[i].Box, a.Days[i].Inset = ui.Rect(box), layout.InsetDays[i]
		if box.W == 0 {
			a.Days[i].Text = ""
		}
	}
	for i, box := range layout.Hours {
		a.Hours[i].Box, a.Hours[i].Inset = ui.Rect(box), layout.InsetHours[i]
		if box.W == 0 {
			a.Hours[i].Text = ""
		}
	}
	return a
}
