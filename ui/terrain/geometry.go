package terrain

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/internal/uishared/terrainnative"
	"time"
)

// Box face construction, projection, grid ordering and hit testing for the activity terrain.

type terrainVec = terraincore.Vec
type terrainPoint = terraincore.Point
type terrainCamera = terraincore.Camera
type terrainFace = terraincore.Face
type terrainProjection = terraincore.Projection

// Integer local bounds avoid snapping sub-DIP world coordinates before their
// transform. Native projected rectangles bypass changing vector-mask atlases.
var terrainLocalRect = ui.Rect{W: terrainnative.LocalSize, H: terrainnative.LocalSize}

type terrainSceneCache struct {
	valid, settled, reduced bool
	native                  bool
	Camera                  terrainCamera
	Width, Height           float32
	Revision                uint64
	At                      time.Time
	Projection              terrainProjection
	heights                 [168]float32
	Faces                   []terrainFace
	floor                   ui.Transform
	rows                    [7]ui.Transform
	planes                  []ui.Transform
}

// One bounded derived scene is shared by picking and painting. A settled hover
// never projects/sorts the grid again; a moving frame computes it only once.
func (m *terrainMotion) scene(width, height float32, now time.Time, reduced bool) *terrainSceneCache {
	c := &m.render
	settled := reduced || now.Sub(m.Started) >= terrainWaveDuration
	if c.valid && c.reduced == reduced && c.Camera == m.Camera && c.Width == width && c.Height == height && c.Revision == m.Revision && ((settled && c.settled) || c.At.Equal(now)) {
		return c
	}
	c.valid, c.settled, c.Camera, c.Width, c.Height, c.Revision, c.At = true, settled, m.Camera, width, height, m.Revision, now
	c.reduced = reduced
	c.native = false
	c.Projection = terraincore.NewProjection(m.Camera, width, height)
	c.Projection.FitHeights(&m.To)
	c.heights = m.heights(now, reduced)
	c.Faces = terraincore.Scene(c.Faces, c.Projection, &c.heights)
	return c
}

func (c *terrainSceneCache) prepareNative() {
	if c.native {
		return
	}
	c.native = true
	view := terrainTransform(c.Projection)
	c.floor = terrainPlane(view, 4, -12, 0, -3.5, 24, 7)
	for day := range c.rows {
		c.rows[day] = terrainPlane(view, 4, -12, 0, float32(day)-3.5, 24, 1)
	}
	c.planes = terrainnative.Faces(c.planes, view, c.Faces, &c.heights)
}

func terrainTransform(p terrainProjection) ui.Transform {
	return terrainnative.View(p)
}

func terrainPlane(view ui.Transform, side int, x, y, z, width, height float32) ui.Transform {
	return terrainnative.Plane(view, side, x, y, z, width, height)
}

func terrainFloorPoints(p terrainProjection, near, far float64) [4]terrainPoint {
	return [4]terrainPoint{p.Point(terrainVec{X: -12, Y: 0, Z: near}), p.Point(terrainVec{X: 12, Y: 0, Z: near}), p.Point(terrainVec{X: 12, Y: 0, Z: far}), p.Point(terrainVec{X: -12, Y: 0, Z: far})}
}

const terrainWaveDuration = 800 * time.Millisecond

func terrainWave(now, started time.Time, cell int, reduced bool) float32 {
	if reduced {
		return 1
	}
	delay := time.Duration((cell%24)*8+(cell/24)*18) * time.Millisecond
	k := float32(now.Sub(started)-delay) / float32(480*time.Millisecond)
	return ui.EaseOut(max(0, min(1, k)))
}

func terrainPath(points [4]terrainPoint, dx, dy float32) ui.Path {
	var path ui.Path
	path.MoveTo(points[0].X+dx, points[0].Y+dy)
	for _, v := range points[1:] {
		path.LineTo(v.X+dx, v.Y+dy)
	}
	path.Close()
	return path
}
