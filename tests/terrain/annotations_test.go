package terrain_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
	"testing"
)

func rectOverlap(a, b ui.Rect) bool {
	return a.W > 0 && a.H > 0 && b.W > 0 && b.H > 0 && min(a.X+a.W, b.X+b.W) > max(a.X, b.X) && min(a.Y+a.H, b.Y+b.H) > max(a.Y, b.Y)
}

// Annotations are checked where assistive technology and users observe them,
// rather than by exposing layout buffers through the public component API.
func TestTerrainAnnotationsStayInsideAndAvoidTheirActiveCap(t *testing.T) {
	for _, width := range []int{300, 390, 800} {
		for _, top := range []bool{false, true} {
			for _, cell := range []int{0, 23, 72, 99, 144, 167} {
				s := terrainFixture(t)
				s.TopView = top
				tt := ui.NewTester(func(c *ui.Context) {
					terrain.ActivityTerrain(c, s, terrain.ActivityTerrainOptions{Label: "Activity", Unit: "sessions", Height: 280, ReduceMotion: true})
				}, width, 440)
				tt.Frame()
				stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
				if !ok {
					t.Fatal("stage missing")
				}
				// Selection is a host fact; the inspector belongs to actual
				// pointer or keyboard focus. Reach it through native keys.
				for attempts := 0; attempts < 8 && !tt.Focused("活动地形舞台"); attempts++ {
					tt.Key(0, ui.KeyTab)
				}
				if !tt.Focused("活动地形舞台") {
					t.Fatal("native keyboard navigation did not reach the stage")
				}
				tt.Key(0, ui.KeyHome)
				for range cell / 24 {
					tt.Key(0, ui.KeyDown)
				}
				for range cell % 24 {
					tt.Key(0, ui.KeyRight)
				}
				h, _ := s.Hour(cell/24, cell%24)
				label := fmt.Sprintf("%s %02d:00 · %g sessions", s.Days[cell/24], cell%24, h.Value)
				readout, ok := tt.AccessByRole(ui.RoleStatus, label)
				if !ok {
					t.Fatalf("readout missing for %d at width %d", cell, width)
				}
				boxes := []ui.Rect{readout.Bounds}
				for _, name := range []string{s.Days[cell/24], fmt.Sprintf("%02d:00", cell%24)} {
					a, ok := tt.AccessByRole(ui.RoleText, name)
					if !ok {
						t.Fatalf("active annotation %q missing", name)
					}
					boxes = append(boxes, a.Bounds)
				}
				for i, b := range boxes {
					if b.X < stage.Bounds.X+7.9 || b.Y < stage.Bounds.Y+7.9 || b.X+b.W > stage.Bounds.X+stage.Bounds.W-7.9 || b.Y+b.H > stage.Bounds.Y+stage.Bounds.H-7.9 {
						t.Fatalf("annotation clipped: cell=%d width=%d box=%+v stage=%+v", cell, width, b, stage.Bounds)
					}
					for _, other := range boxes[:i] {
						if rectOverlap(b, other) {
							t.Fatalf("annotations collide: %+v / %+v", b, other)
						}
					}
				}
				// The top-view cap center is independent of height. A readout covering
				// it would obscure the very original hour it is supposed to describe.
				if top {
					fit := min((stage.Bounds.W-72)/24, (stage.Bounds.H-54)/7)
					x := stage.Bounds.X + stage.Bounds.W/2 + (float32(cell%24)-11.5)*fit
					y := stage.Bounds.Y + stage.Bounds.H/2 + (float32(cell/24)-3)*fit
					if rectOverlap(readout.Bounds, ui.Rect{X: x - .445*fit, Y: y - .445*fit, W: .89 * fit, H: .89 * fit}) {
						t.Fatal("readout covers active cap")
					}
				}
			}
		}
	}
}
