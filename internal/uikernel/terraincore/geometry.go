package terraincore

import (
	"github.com/egoist/mygo/ui"
	"math"
	"slices"
	"time"
)

// Box face construction, projection, grid ordering and hit testing for the activity terrain.

type TerrainVec struct{ X, Y, Z float64 }
type terrainPoint struct{ X, Y float32 }
type TerrainCamera struct{ Yaw, Pitch, Zoom, X, Y, Z float32 }

type terrainFace struct {
	Points [4]terrainPoint
	Cell   int
	shade  float32
	top    bool
	Side   int
	Plane  ui.Transform
}

const terrainHalf = .445

// Integer local bounds avoid snapping sub-DIP world coordinates before their
// transform. Native projected rectangles bypass changing vector-mask atlases.
var terrainLocalRect = ui.Rect{W: 64, H: 64}
var terrainFaceRotation = [5]ui.Transform{{}, ui.RotationY(-90), ui.RotationY(180), ui.RotationY(90), ui.RotationX(90)}

type TerrainSceneCache struct {
	valid, settled, reduced bool
	native                  bool
	Camera                  TerrainCamera
	Width, Height           float32
	Revision                uint64
	At                      time.Time
	Projection              TerrainProjection
	Heights                 [168]float32
	Faces                   []terrainFace
	floor                   ui.Transform
	rows                    [7]ui.Transform
}

// One bounded derived scene is shared by picking and painting. A settled hover
// never projects/sorts the grid again; a moving frame computes it only once.
func (m *TerrainMotion) Scene(width, height float32, now time.Time, reduced bool) *TerrainSceneCache {
	c := &m.render
	settled := reduced || now.Sub(m.Started) >= 800*time.Millisecond
	if c.valid && c.reduced == reduced && c.Camera == m.Camera && c.Width == width && c.Height == height && c.Revision == m.Revision && ((settled && c.settled) || c.At.Equal(now)) {
		return c
	}
	c.valid, c.settled, c.Camera, c.Width, c.Height, c.Revision, c.At = true, settled, m.Camera, width, height, m.Revision, now
	c.reduced = reduced
	c.native = false
	c.Projection = NewTerrainProjection(m.Camera, width, height)
	c.Projection.FitHeights(&m.To)
	c.Heights = m.Heights(now, reduced)
	c.Faces = TerrainScene(c.Faces, c.Projection, &c.Heights)
	return c
}

func (c *TerrainSceneCache) PrepareNative() {
	if c.native {
		return
	}
	c.native = true
	view := c.Projection.transform()
	c.floor = terrainPlane(view, 4, -12, 0, -3.5, 24, 7)
	for day := range c.rows {
		c.rows[day] = terrainPlane(view, 4, -12, 0, float32(day)-3.5, 24, 1)
	}
	for i := range c.Faces {
		f := &c.Faces[i]
		x, z := float32(f.Cell%24)-11.5, float32(f.Cell/24)-3
		h := c.Heights[f.Cell]
		origins := [5][3]float32{{x - terrainHalf, 0, z - terrainHalf}, {x + terrainHalf, 0, z - terrainHalf}, {x + terrainHalf, 0, z + terrainHalf}, {x - terrainHalf, 0, z + terrainHalf}, {x - terrainHalf, h, z - terrainHalf}}
		if f.top {
			h = 2 * terrainHalf
		}
		o := origins[f.Side]
		f.Plane = terrainPlane(view, f.Side, o[0], o[1], o[2], 2*terrainHalf, h)
	}
}

type TerrainProjection struct {
	Camera             TerrainCamera
	Width, Height, Fit float32
	CenterX, CenterY   float32
	SinY, CosY         float64
	SinP, CosP         float64
}

func NewTerrainProjection(camera TerrainCamera, width, height float32) TerrainProjection {
	sy, cy := math.Sincos(float64(camera.Yaw))
	sp, cp := math.Sincos(float64(camera.Pitch))
	// A fixed envelope prevents the camera from pumping as the data or angle changes.
	fit := min((width-56)/27, (height-72)/17) * camera.Zoom
	return TerrainProjection{Camera: camera, Width: width, Height: height, Fit: max(1, fit), CenterX: width / 2, CenterY: height * .57, SinY: sy, CosY: cy, SinP: sp, CosP: cp}
}

// Fit the final geometry, not the rising wave. This keeps the initial image at
// its settled scale while allowing edge peaks and narrow containers to fit.
func (p *TerrainProjection) FitHeights(heights *[168]float32) {
	unit := *p
	unit.Camera.X, unit.Camera.Y, unit.Camera.Z = 0, 0, 0
	unit.Fit, unit.CenterX, unit.CenterY = 1, 0, 0
	left, right, top, bottom := float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.Inf(1)), float32(math.Inf(-1))
	for i, h := range heights {
		for _, y := range []float64{0, float64(h)} {
			for _, dx := range []float64{-.5, .5} {
				for _, dz := range []float64{-.5, .5} {
					point := unit.Point(TerrainVec{float64(i%24) - 11.5 + dx, y, float64(i/24) - 3 + dz})
					left, right = min(left, point.X), max(right, point.X)
					top, bottom = min(top, point.Y), max(bottom, point.Y)
				}
			}
		}
	}
	p.Fit = max(1, min((p.Width-72)/(right-left), (p.Height-54)/(bottom-top))) * p.Camera.Zoom
	p.CenterX, p.CenterY = p.Width/2-(left+right)/2*p.Fit, p.Height/2-(top+bottom)/2*p.Fit
}

func (p TerrainProjection) Point(v TerrainVec) terrainPoint {
	x, z := v.X-float64(p.Camera.X), v.Z-float64(p.Camera.Z)
	rx, rz := x*p.CosY-z*p.SinY, x*p.SinY+z*p.CosY
	y := v.Y - float64(p.Camera.Y)
	ry := rz*p.SinP - y*p.CosP
	depth := rz*p.CosP + y*p.SinP
	// A long focal length keeps the grid calm; it smoothly becomes orthographic
	// at the top, so the same surfaces become a legible flat heatmap.
	perspective := 1 + .65*p.CosP
	factor := perspective / (perspective - depth/90*p.CosP)
	return terrainPoint{p.CenterX + float32(rx*factor)*p.Fit, p.CenterY + float32(ry*factor)*p.Fit}
}

func (p TerrainProjection) transform() ui.Transform {
	view := ui.Translation3D(-p.Camera.X, -p.Camera.Y, -p.Camera.Z).
		Then(ui.Scaling(1, -1)).
		Then(ui.RotationY(-p.Camera.Yaw * 180 / math.Pi)).
		Then(ui.RotationX(-p.Camera.Pitch * 180 / math.Pi))
	if p.CosP > .0001 {
		view = view.Then(ui.Perspective(float32(90 * (1 + .65*p.CosP) / p.CosP)))
	}
	return view.Then(ui.Scaling(p.Fit, p.Fit)).Then(ui.Translation(p.CenterX, p.CenterY))
}

func terrainPlane(view ui.Transform, side int, x, y, z, width, height float32) ui.Transform {
	return ui.Scaling(width/64, height/64).Then(terrainFaceRotation[side]).Then(ui.Translation3D(x, y, z)).Then(view)
}

func terrainFloorPoints(p TerrainProjection, near, far float64) [4]terrainPoint {
	return [4]terrainPoint{p.Point(TerrainVec{-12, 0, near}), p.Point(TerrainVec{12, 0, near}), p.Point(TerrainVec{12, 0, far}), p.Point(TerrainVec{-12, 0, far})}
}

func terrainCross(a, b, c terrainPoint) float32 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func (f terrainFace) contains(x, y float32) bool {
	left, right, top, bottom := f.Points[0].X, f.Points[0].X, f.Points[0].Y, f.Points[0].Y
	for _, point := range f.Points[1:] {
		left, right = min(left, point.X), max(right, point.X)
		top, bottom = min(top, point.Y), max(bottom, point.Y)
	}
	if x < left || x > right || y < top || y > bottom || right-left < .001 || bottom-top < .001 {
		return false
	}
	point := terrainPoint{x, y}
	positive, negative := false, false
	for i, a := range f.Points {
		b := f.Points[(i+1)%4]
		cross := terrainCross(a, b, point)
		positive = positive || cross > .00001
		negative = negative || cross < -.00001
	}
	return !(positive && negative)
}

func terrainWave(now, started time.Time, cell int, reduced bool) float32 {
	if reduced {
		return 1
	}
	delay := time.Duration((cell%24)*8+(cell/24)*18) * time.Millisecond
	k := float32(now.Sub(started)-delay) / float32(480*time.Millisecond)
	return ui.EaseOut(max(0, min(1, k)))
}

// scene returns visible faces in a correct order for separated vertical columns.
// Camera-space order follows the ground footprint, independent of column height:
// a tall distant column must never paint over a nearer column's front surface.
// The pitch stays above the ground and only top/camera-facing side faces exist.
func TerrainScene(dst []terrainFace, projection TerrainProjection, heights *[168]float32) []terrainFace {
	type column struct {
		Cell  int
		depth float64
	}
	var order [168]column
	for i := range order {
		x, z := float64(i%24)-11.5, float64(i/24)-3
		order[i] = column{i, x*projection.SinY + z*projection.CosY}
	}
	slices.SortStableFunc(order[:], func(a, b column) int {
		if a.depth < b.depth {
			return -1
		}
		if a.depth > b.depth {
			return 1
		}
		return 0
	})
	dst = dst[:0]
	for _, item := range order {
		i := item.Cell
		x, z := float64(i%24)-11.5, float64(i/24)-3
		h := float64(heights[i])
		// Inset footprints leave a stable narrow gap between adjacent columns.
		const half = terrainHalf
		vertices := [8]TerrainVec{
			{x - half, 0, z - half}, {x + half, 0, z - half}, {x + half, 0, z + half}, {x - half, 0, z + half},
			{x - half, h, z - half}, {x + half, h, z - half}, {x + half, h, z + half}, {x - half, h, z + half},
		}
		// Independent front/rear/left/right/top box faces. The floor
		// is not drawn: it cannot be seen from an above-ground terrain camera.
		faces := [5][4]int{{0, 1, 5, 4}, {1, 2, 6, 5}, {2, 3, 7, 6}, {3, 0, 4, 7}, {4, 5, 6, 7}}
		var projected [8]terrainPoint
		for j, v := range vertices {
			projected[j] = projection.Point(v)
		}
		for side, indices := range faces {
			f := terrainFace{Cell: i, top: side == 4, Side: side, shade: []float32{.76, .61, .65, .83, 1}[side]}
			for j, v := range indices {
				f.Points[j] = projected[v]
			}
			if terrainCross(f.Points[0], f.Points[1], f.Points[2]) <= .001 {
				continue
			}
			dst = append(dst, f)
		}
	}
	return dst
}

func TerrainPick(faces []terrainFace, x, y float32) int {
	for i := len(faces) - 1; i >= 0; i-- {
		if faces[i].contains(x, y) {
			return faces[i].Cell
		}
	}
	return -1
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
