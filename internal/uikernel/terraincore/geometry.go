package terraincore

import (
	"math"
	"sort"
)

// Vec is a world-space position in the fixed seven-by-24 grid.
type Vec struct{ X, Y, Z float64 }

// Point is a projected position in device-independent pixels.
type Point struct{ X, Y float32 }

// Camera is the numeric orbit, zoom and world-space target of one projection.
type Camera struct{ Yaw, Pitch, Zoom, X, Y, Z float32 }

// Face is a visible numeric quadrilateral in painter order.
type Face struct {
	Points [4]Point
	Cell   int
	Shade  float32
	Top    bool
	Side   int
}

const Half = .445

// Projection maps world coordinates into one fixed viewport and camera.
type Projection struct {
	Camera             Camera
	Width, Height, Fit float32
	CenterX, CenterY   float32
	SinY, CosY         float64
	SinP, CosP         float64
}

// NewProjection creates a stable initial envelope; FitHeights fits adopted data.
func NewProjection(camera Camera, width, height float32) Projection {
	sy, cy := math.Sincos(float64(camera.Yaw))
	sp, cp := math.Sincos(float64(camera.Pitch))
	// A fixed envelope prevents the camera from pumping as the data or angle changes.
	fit := min((width-56)/27, (height-72)/17) * camera.Zoom
	return Projection{Camera: camera, Width: width, Height: height, Fit: max(1, fit), CenterX: width / 2, CenterY: height * .57, SinY: sy, CosY: cy, SinP: sp, CosP: cp}
}

// FitHeights fits final geometry, not the rising wave. This keeps the initial image at
// its settled scale while allowing edge peaks and narrow containers to fit.
func (p *Projection) FitHeights(heights *[168]float32) {
	unit := *p
	unit.Camera.X, unit.Camera.Y, unit.Camera.Z = 0, 0, 0
	unit.Fit, unit.CenterX, unit.CenterY = 1, 0, 0
	left, right, Top, bottom := float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.Inf(1)), float32(math.Inf(-1))
	for i, h := range heights {
		for _, y := range []float64{0, float64(h)} {
			for _, dx := range []float64{-.5, .5} {
				for _, dz := range []float64{-.5, .5} {
					point := unit.Point(Vec{float64(i%24) - 11.5 + dx, y, float64(i/24) - 3 + dz})
					left, right = min(left, point.X), max(right, point.X)
					Top, bottom = min(Top, point.Y), max(bottom, point.Y)
				}
			}
		}
	}
	p.Fit = max(1, min((p.Width-72)/(right-left), (p.Height-54)/(bottom-Top))) * p.Camera.Zoom
	p.CenterX, p.CenterY = p.Width/2-(left+right)/2*p.Fit, p.Height/2-(Top+bottom)/2*p.Fit
}

// Point projects a world position through the camera and viewport envelope.
func (p Projection) Point(v Vec) Point {
	x, z := v.X-float64(p.Camera.X), v.Z-float64(p.Camera.Z)
	rx, rz := x*p.CosY-z*p.SinY, x*p.SinY+z*p.CosY
	y := v.Y - float64(p.Camera.Y)
	ry := rz*p.SinP - y*p.CosP
	depth := rz*p.CosP + y*p.SinP
	// A long focal length keeps the grid calm; it smoothly becomes orthographic
	// at the Top, so the same surfaces become a legible flat heatmap.
	perspective := 1 + .65*p.CosP
	factor := perspective / (perspective - depth/90*p.CosP)
	return Point{p.CenterX + float32(rx*factor)*p.Fit, p.CenterY + float32(ry*factor)*p.Fit}
}

func cross(a, b, c Point) float32 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func (f Face) contains(x, y float32) bool {
	left, right, Top, bottom := f.Points[0].X, f.Points[0].X, f.Points[0].Y, f.Points[0].Y
	for _, point := range f.Points[1:] {
		left, right = min(left, point.X), max(right, point.X)
		Top, bottom = min(Top, point.Y), max(bottom, point.Y)
	}
	if x < left || x > right || y < Top || y > bottom || right-left < .001 || bottom-Top < .001 {
		return false
	}
	point := Point{x, y}
	positive, negative := false, false
	for i, a := range f.Points {
		b := f.Points[(i+1)%4]
		cross := cross(a, b, point)
		positive = positive || cross > .00001
		negative = negative || cross < -.00001
	}
	return !(positive && negative)
}

// Scene returns visible faces in a correct order for separated vertical columns.
// Camera-space order follows the ground footprint, independent of column height:
// a tall distant column must never paint over a nearer column's front surface.
// The pitch stays above the ground and only Top/camera-facing side faces exist.
func Scene(dst []Face, projection Projection, heights *[168]float32) []Face {
	type column struct {
		Cell  int
		depth float64
	}
	var order [168]column
	for i := range order {
		x, z := float64(i%24)-11.5, float64(i/24)-3
		order[i] = column{i, x*projection.SinY + z*projection.CosY}
	}
	sort.SliceStable(order[:], func(_i, _j int) bool {
		return func(a, b column) int {
			if a.depth < b.depth {
				return -1
			}
			if a.depth > b.depth {
				return 1
			}
			return 0
		}(order[:][_i], order[:][_j]) < 0
	},
	)
	dst = dst[:0]
	for _, item := range order {
		i := item.Cell
		x, z := float64(i%24)-11.5, float64(i/24)-3
		h := float64(heights[i])
		// Inset footprints leave a stable narrow gap between adjacent columns.
		const half = Half
		vertices := [8]Vec{
			{x - half, 0, z - half}, {x + half, 0, z - half}, {x + half, 0, z + half}, {x - half, 0, z + half},
			{x - half, h, z - half}, {x + half, h, z - half}, {x + half, h, z + half}, {x - half, h, z + half},
		}
		// Independent front/rear/left/right/top box faces. The floor
		// is not drawn: it cannot be seen from an above-ground terrain camera.
		faces := [5][4]int{{0, 1, 5, 4}, {1, 2, 6, 5}, {2, 3, 7, 6}, {3, 0, 4, 7}, {4, 5, 6, 7}}
		var projected [8]Point
		for j, v := range vertices {
			projected[j] = projection.Point(v)
		}
		for side, indices := range faces {
			f := Face{Cell: i, Top: side == 4, Side: side, Shade: []float32{.76, .61, .65, .83, 1}[side]}
			for j, v := range indices {
				f.Points[j] = projected[v]
			}
			if cross(f.Points[0], f.Points[1], f.Points[2]) <= .001 {
				continue
			}
			dst = append(dst, f)
		}
	}
	return dst
}

// Pick returns the nearest visible column in painter order, or -1 for a gap.
func Pick(faces []Face, x, y float32) int {
	if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) || math.IsNaN(float64(y)) || math.IsInf(float64(y), 0) {
		return -1
	}
	for i := len(faces) - 1; i >= 0; i-- {
		if faces[i].contains(x, y) {
			return faces[i].Cell
		}
	}
	return -1
}
