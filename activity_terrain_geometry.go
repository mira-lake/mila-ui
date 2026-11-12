package mila

import (
	"math"
	"sort"
	"time"

	"github.com/egoist/mygo/ui"
)

// Box face construction, projection, grid ordering and hit testing for the activity terrain.

type terrainVec struct{ x, y, z float64 }
type terrainPoint struct{ x, y float32 }
type terrainCamera struct{ yaw, pitch, zoom, x, y, z float32 }

type terrainFace struct {
	points [4]terrainPoint
	cell   int
	shade  float32
	top    bool
}

type terrainProjection struct {
	camera             terrainCamera
	width, height, fit float32
	centerX, centerY   float32
	sinY, cosY         float64
	sinP, cosP         float64
}

func newTerrainProjection(camera terrainCamera, width, height float32) terrainProjection {
	sy, cy := math.Sincos(float64(camera.yaw))
	sp, cp := math.Sincos(float64(camera.pitch))
	// A fixed envelope prevents the camera from pumping as the data or angle changes.
	fit := min((width-56)/27, (height-72)/17) * camera.zoom
	return terrainProjection{camera: camera, width: width, height: height, fit: max(1, fit), centerX: width / 2, centerY: height * .57, sinY: sy, cosY: cy, sinP: sp, cosP: cp}
}

// Fit the final geometry, not the rising wave. This keeps the initial image at
// its settled scale while allowing edge peaks and narrow containers to fit.
func (p *terrainProjection) fitHeights(heights *[168]float32) {
	unit := *p
	unit.camera.x, unit.camera.y, unit.camera.z = 0, 0, 0
	unit.fit, unit.centerX, unit.centerY = 1, 0, 0
	left, right, top, bottom := float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.Inf(1)), float32(math.Inf(-1))
	for i, h := range heights {
		for _, y := range []float64{0, float64(h)} {
			for _, dx := range []float64{-.5, .5} {
				for _, dz := range []float64{-.5, .5} {
					point := unit.point(terrainVec{float64(i%24) - 11.5 + dx, y, float64(i/24) - 3 + dz})
					left, right = min(left, point.x), max(right, point.x)
					top, bottom = min(top, point.y), max(bottom, point.y)
				}
			}
		}
	}
	p.fit = max(1, min((p.width-72)/(right-left), (p.height-54)/(bottom-top))) * p.camera.zoom
	p.centerX, p.centerY = p.width/2-(left+right)/2*p.fit, p.height/2-(top+bottom)/2*p.fit
}

func (p terrainProjection) point(v terrainVec) terrainPoint {
	x, z := v.x-float64(p.camera.x), v.z-float64(p.camera.z)
	rx, rz := x*p.cosY-z*p.sinY, x*p.sinY+z*p.cosY
	y := v.y - float64(p.camera.y)
	ry := rz*p.sinP - y*p.cosP
	depth := rz*p.cosP + y*p.sinP
	// A long focal length keeps the grid calm; it smoothly becomes orthographic
	// at the top, so the same surfaces become a legible flat heatmap.
	perspective := 1 + .65*p.cosP
	factor := perspective / (perspective - depth/90*p.cosP)
	return terrainPoint{p.centerX + float32(rx*factor)*p.fit, p.centerY + float32(ry*factor)*p.fit}
}

func terrainCross(a, b, c terrainPoint) float32 {
	return (b.x-a.x)*(c.y-a.y) - (b.y-a.y)*(c.x-a.x)
}

func (f terrainFace) contains(x, y float32) bool {
	left, right, top, bottom := f.points[0].x, f.points[0].x, f.points[0].y, f.points[0].y
	for _, point := range f.points[1:] {
		left, right = min(left, point.x), max(right, point.x)
		top, bottom = min(top, point.y), max(bottom, point.y)
	}
	if x < left || x > right || y < top || y > bottom || right-left < .001 || bottom-top < .001 {
		return false
	}
	point := terrainPoint{x, y}
	positive, negative := false, false
	for i, a := range f.points {
		b := f.points[(i+1)%4]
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
func terrainScene(dst []terrainFace, projection terrainProjection, heights *[168]float32) []terrainFace {
	type column struct {
		cell  int
		depth float64
	}
	var order [168]column
	for i := range order {
		x, z := float64(i%24)-11.5, float64(i/24)-3
		order[i] = column{i, x*projection.sinY + z*projection.cosY}
	}
	sort.SliceStable(order[:], func(i, j int) bool { return order[i].depth < order[j].depth })
	dst = dst[:0]
	for _, item := range order {
		i := item.cell
		x, z := float64(i%24)-11.5, float64(i/24)-3
		h := float64(heights[i])
		// Inset footprints leave a stable narrow gap between adjacent columns.
		const half = .445
		vertices := [8]terrainVec{
			{x - half, 0, z - half}, {x + half, 0, z - half}, {x + half, 0, z + half}, {x - half, 0, z + half},
			{x - half, h, z - half}, {x + half, h, z - half}, {x + half, h, z + half}, {x - half, h, z + half},
		}
		// Independent front/rear/left/right/top box faces. The floor
		// is not drawn: it cannot be seen from an above-ground terrain camera.
		faces := [5][4]int{{0, 1, 5, 4}, {1, 2, 6, 5}, {2, 3, 7, 6}, {3, 0, 4, 7}, {4, 5, 6, 7}}
		for side, indices := range faces {
			f := terrainFace{cell: i, top: side == 4, shade: []float32{.76, .61, .65, .83, 1}[side]}
			for j, v := range indices {
				f.points[j] = projection.point(vertices[v])
			}
			if terrainCross(f.points[0], f.points[1], f.points[2]) <= .001 {
				continue
			}
			dst = append(dst, f)
		}
	}
	return dst
}

func terrainPick(faces []terrainFace, x, y float32) int {
	for i := len(faces) - 1; i >= 0; i-- {
		if faces[i].contains(x, y) {
			return faces[i].cell
		}
	}
	return -1
}

func terrainPath(points [4]terrainPoint, dx, dy float32) ui.Path {
	var path ui.Path
	path.MoveTo(points[0].x+dx, points[0].y+dy)
	for _, v := range points[1:] {
		path.LineTo(v.x+dx, v.y+dy)
	}
	path.Close()
	return path
}
