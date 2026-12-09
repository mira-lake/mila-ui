package terrain

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type terrainTick struct {
	Text string
	Box  ui.Rect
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

func layoutTerrainAnnotations(c *ui.Context, s *ActivityTerrainState, o ActivityTerrainOptions, scene *terrainSceneCache, cell int) terrainAnnotations {
	tok := theme.TokensOf(c)
	a := terrainAnnotations{Cell: cell}
	measure := func(text string, weight int, width float32) (float32, float32) {
		return c.MeasureText(width, ui.Span{Text: text, Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Weight: weight})
	}
	var metrics terraincore.AnnotationMetrics
	if cell >= 0 {
		dw, dh := measure(s.adopted.days[cell/24], 600, 0)
		metrics.Day = terraincore.Size{W: min(124, float32(math.Ceil(float64(dw)))+20), H: float32(math.Ceil(float64(dh))) + 6}
		hw, hh := measure(fmt.Sprintf("%02d:00", cell%24), 600, 0)
		metrics.Hour = terraincore.Size{W: max(56, float32(math.Ceil(float64(hw)))+18), H: float32(math.Ceil(float64(hh))) + 6}
		a.label = terrainHourLabel(s, cell, o)
		w, _ := measure(a.label, 500, 0)
		w = min(max(1, scene.Projection.Width-16), min(240, max(80, float32(math.Ceil(float64(w)))+22)))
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
		label := terrainHourTick(hour, scene.Projection.Width)
		a.Hours[i].Text = label
		w, h := measure(label, 400, 0)
		metrics.Hours[i] = terraincore.Size{W: w, H: h}
	}
	layout := terraincore.LayoutAnnotations(scene.Projection, &scene.heights, metrics, cell)
	a.Day, a.Hour, a.Readout = ui.Rect(layout.Day), ui.Rect(layout.Hour), ui.Rect(layout.Readout)
	for i, box := range layout.Days {
		a.Days[i].Box = ui.Rect(box)
		if box.W == 0 {
			a.Days[i].Text = ""
		}
	}
	for i, box := range layout.Hours {
		a.Hours[i].Box = ui.Rect(box)
		if box.W == 0 {
			a.Hours[i].Text = ""
		}
	}
	return a
}
