package mila

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTerrainAnnotationsStayInsideAndAvoidTheirActiveCap(t *testing.T) {
	s := &ActivityTerrainState{}
	var hours []TerrainHour
	for i := range 168 {
		hours = append(hours, TerrainHour{ID: fmt.Sprint(i), Day: i / 24, Hour: i % 24, Value: float64((i * 71) % 101)})
	}
	if err := s.Replace([7]string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}, hours); err != nil {
		t.Fatal(err)
	}
	for _, width := range []float32{300, 390, 800} {
		for _, yaw := range []float32{-1.2, -.48, .6} {
			for _, pitch := range []float32{.3, .78, math.Pi / 2} {
				p := newTerrainProjection(terrainCamera{yaw: yaw, pitch: pitch, zoom: 1}, width, 280)
				var heights [168]float32
				for i, h := range hours {
					heights[i] = .045 + float32(h.Value)*.08
				}
				p.fitHeights(&heights)
				scene := &terrainSceneCache{projection: p, heights: heights}
				ui.NewTester(func(c *ui.Context) {
					for _, cell := range []int{-1, 0, 23, 72, 99, 144, 167} {
						a := layoutTerrainAnnotations(c, s, ActivityTerrainOptions{Unit: "sessions"}, scene, cell)
						boxes := []ui.Rect{a.day, a.hour, a.readout}
						for _, tick := range a.days {
							if tick.text != "" {
								boxes = append(boxes, tick.box)
							}
						}
						for _, tick := range a.hours {
							if tick.text != "" {
								boxes = append(boxes, tick.box)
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
								if terrainOverlap(b, other, 0) > 0 {
									t.Fatalf("annotations collide: cell=%d camera=%g/%g width=%g: %+v / %+v", cell, yaw, pitch, width, b, other)
								}
							}
						}
						if cell >= 0 && terrainOverlap(a.readout, terrainCapBox(p, cell, heights[cell]), 0) > 0 {
							t.Fatalf("readout covers active cap: cell=%d camera=%g/%g width=%g", cell, yaw, pitch, width)
						}
					}
					ui.Box(c).Fill()
				}, int(width), 280)
			}
		}
	}
}
