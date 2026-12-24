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

// The camera moves every frame. Text measurements change only with
// the labels, available width, current cell or typography.
type terrainAnnotationCache struct {
	tokStamp uint64
	revision uint64
	unit     string
	width    float32
	hasSys   bool
	textGen  uint64
	metrics  terraincore.AnnotationMetrics
	text     terrainAnnotations
}

func (cache *terrainAnnotationCache) layout(c *ui.Context, tok *theme.Tokens, s *ActivityTerrainState, o ActivityTerrainOptions, scene *terrainSceneCache, cell int, unit string) terrainAnnotations {
	if cell < 0 {
		unit = ""
	}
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
	if cache.tokStamp != stamp || cache.revision != s.dataRevision || cache.width != scene.Width || cache.text.Cell != cell || cache.unit != unit || cache.hasSys != hasSys || cache.textGen != textGen {
		cache.tokStamp, cache.revision, cache.width = stamp, s.dataRevision, scene.Width
		cache.unit = unit
		cache.hasSys, cache.textGen = hasSys, textGen
		cache.text, cache.metrics = measureTerrainAnnotations(tok, s, o, scene.Width, cell, unit)
	}
	a := cache.text
	layout := terraincore.LayoutAnnotations(scene.Projection, &scene.heights, cache.metrics, cell)
	return placeAnnotations(a, layout)
}

func measureTerrainAnnotations(tok *theme.Tokens, s *ActivityTerrainState, o ActivityTerrainOptions, width float32, cell int, unit string) (terrainAnnotations, terraincore.AnnotationMetrics) {
	a := terrainAnnotations{Cell: cell}
	measure := func(text string, weight int, width float32) (float32, float32) {
		l := ui.ShapeText(text, style.Of(style.Font(tok.Typography.UIFont), style.FontSize(tok.Typography.Caption), style.FontWeight(style.Weight(weight))), width)
		return l.Width, l.Height
	}
	var metrics terraincore.AnnotationMetrics
	if cell >= 0 {
		dw, dh := measure(s.adopted.days[cell/24], 600, 0)
		metrics.Day = terraincore.Size{W: min(124, float32(math.Ceil(float64(dw)))+20), H: float32(math.Ceil(float64(dh))) + 6}
		hw, hh := measure(fmt.Sprintf("%02d:00", cell%24), 600, 0)
		metrics.Hour = terraincore.Size{W: max(56, float32(math.Ceil(float64(hw)))+18), H: float32(math.Ceil(float64(hh))) + 6}
		a.label = terrainHourLabel(s, cell, o, unit)
		w, _ := measure(a.label, 500, 0)
		w = min(max(1, width-16), min(240, max(80, float32(math.Ceil(float64(w)))+22)))
		_, h := measure(a.label, 500, max(1, w-22))
		_, line := measure("M", 500, 0)
		metrics.Readout = terraincore.Size{W: w, H: min(h, 2*line) + 16}
	}
	for day, label := range s.adopted.days {
		if cell >= 0 && day == cell/24 {
			continue
		}
		runes := []rune(label)
		if len(runes) > 7 {
			label = string(runes[:6]) + "…"
		}
		a.Days[day].Text = label
		w, h := measure(label, 400, 0)
		metrics.Days[day] = terraincore.Size{W: w, H: h}
	}
	for i := range a.Hours {
		hour := i * 3
		if cell >= 0 && hour == cell%24 {
			continue
		}
		label := terrainHourTick(hour, width)
		a.Hours[i].Text = label
		w, h := measure(label, 400, 0)
		metrics.Hours[i] = terraincore.Size{W: w, H: h}
	}
	return a, metrics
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
