package terrain_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"math"
	"testing"
)

func TestTerrainAnnotationsStayInsideAndAvoidTheirActiveCap(t *testing.T) {
	s := &terraincore.ActivityTerrainState{}
	var hours []terraincore.TerrainHour
	for i := range 168 {
		hours = append(hours, terraincore.TerrainHour{ID: fmt.Sprint(i), Day: i / 24, Hour: i % 24, Value: float64((i * 71) % 101)})
	}
	if err := s.Replace([7]string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}, hours); err != nil {
		t.Fatal(err)
	}
	for _, width := range []float32{300, 390, 800} {
		for _, yaw := range []float32{-1.2, -.48, .6} {
			for _, pitch := range []float32{.3, .78, math.Pi / 2} {
				p := terraincore.NewTerrainProjection(terraincore.TerrainCamera{Yaw: yaw, Pitch: pitch, Zoom: 1}, width, 280)
				var heights [168]float32
				for i, h := range hours {
					heights[i] = .045 + float32(h.Value)*.08
				}
				p.FitHeights(&heights)
				scene := &terraincore.TerrainSceneCache{Projection: p, Heights: heights}
				ui.NewTester(func(c *ui.Context) {
					for _, cell := range []int{-1, 0, 23, 72, 99, 144, 167} {
						a := terraincore.LayoutTerrainAnnotations(c, s, terraincore.ActivityTerrainOptions{Unit: "sessions"}, scene, cell)
						boxes := []ui.Rect{a.Day, a.Hour, a.Readout}
						for _, tick := range a.Days {
							if tick.Text != "" {
								boxes = append(boxes, tick.Box)
							}
						}
						for _, tick := range a.Hours {
							if tick.Text != "" {
								boxes = append(boxes, tick.Box)
							}
						}
						for i, b := range boxes {
							if b.W == 0 {
								continue
							}
							if b.X < 8 || b.Y < 8 || b.X+b.W > width-7.9 || b.Y+b.H > 272.1 {
								t.Fatalf("annotation clipped: cell=%d camera=%g/%g width=%g box=%+v", cell, yaw, pitch, width, b)
							}
							for _, other := range boxes[:i] {
								if terraincore.TerrainOverlap(b, other, 0) > 0 {
									t.Fatalf("annotations collide: cell=%d camera=%g/%g width=%g: %+v / %+v", cell, yaw, pitch, width, b, other)
								}
							}
						}
						if cell >= 0 && terraincore.TerrainOverlap(a.Readout, terraincore.TerrainCapBox(p, cell, heights[cell]), 0) > 0 {
							t.Fatalf("readout covers active cap: cell=%d camera=%g/%g width=%g", cell, yaw, pitch, width)
						}
					}
					ui.Box(c).Fill()
				}, int(width), 280)
			}
		}
	}
}
