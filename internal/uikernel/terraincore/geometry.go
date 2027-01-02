package terraincore

import (
	"math"
	"sort"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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

var (
	sideShades = [5]float32{.76, .61, .65, .83, 1}
	boxFaces   = [5][4]int{{0, 1, 5, 4}, {1, 2, 6, 5}, {2, 3, 7, 6}, {3, 0, 4, 7}, {4, 5, 6, 7}}
)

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
	camera = Camera{
		Yaw:   kernelbase.FiniteOrZero32(camera.Yaw),
		Pitch: kernelbase.FiniteOrZero32(camera.Pitch),
		Zoom:  kernelbase.FiniteOrZero32(camera.Zoom),
		X:     kernelbase.FiniteOrZero32(camera.X),
		Y:     kernelbase.FiniteOrZero32(camera.Y),
		Z:     kernelbase.FiniteOrZero32(camera.Z),
	}
	width = kernelbase.NonNegFinite32(width)
	height = kernelbase.NonNegFinite32(height)
	sy, cy := math.Sincos(float64(camera.Yaw))
	sp, cp := math.Sincos(float64(camera.Pitch))
	// A fixed envelope prevents the camera from pumping as the data or angle changes.
	fit := min((width-56)/27, (height-72)/17) * camera.Zoom
	if !kernelbase.IsFinite32(fit) {
		fit = kernelbase.Saturate32(min((float64(width)-56)/27, (float64(height)-72)/17) * float64(camera.Zoom))
	}
	return Projection{Camera: camera, Width: width, Height: height, Fit: max(1, fit), CenterX: width / 2, CenterY: height * .57, SinY: sy, CosY: cy, SinP: sp, CosP: cp}
}

// FitHeights fits final geometry, not the rising wave. This keeps the initial image at
// its settled scale while allowing edge peaks and narrow containers to fit.
func (p *Projection) FitHeights(heights *[168]float32) {
	if p == nil || heights == nil {
		return
	}
	unit := *p
	unit.Camera.X, unit.Camera.Y, unit.Camera.Z = 0, 0, 0
	unit.Fit, unit.CenterX, unit.CenterY = 1, 0, 0
	left, right, Top, bottom := float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.Inf(1)), float32(math.Inf(-1))
	for i, h := range heights {
		if !kernelbase.IsFinite32(h) {
			h = 0
		}
		for _, y := range [2]float64{0, float64(h)} {
			for _, dx := range [2]float64{-.5, .5} {
				for _, dz := range [2]float64{-.5, .5} {
					point := unit.Point(Vec{float64(i%24) - 11.5 + dx, y, float64(i/24) - 3 + dz})
					if !kernelbase.IsFinite32(point.X) || !kernelbase.IsFinite32(point.Y) {
						continue
					}
					left, right = min(left, point.X), max(right, point.X)
					Top, bottom = min(Top, point.Y), max(bottom, point.Y)
				}
			}
		}
	}
	if !kernelbase.IsFinite32(left) || !kernelbase.IsFinite32(right) || right <= left ||
		!kernelbase.IsFinite32(Top) || !kernelbase.IsFinite32(bottom) || bottom <= Top {
		return
	}
	fit := max(1, min((p.Width-72)/(right-left), (p.Height-54)/(bottom-Top))) * p.Camera.Zoom
	cx := p.Width/2 - (left+right)/2*fit
	cy := p.Height/2 - (Top+bottom)/2*fit
	if !kernelbase.PosFinite32(fit) || !kernelbase.IsFinite32(cx) || !kernelbase.IsFinite32(cy) {
		return
	}
	p.Fit = fit
	p.CenterX, p.CenterY = cx, cy
}

// Point projects a world position through the camera and viewport envelope.
func (p Projection) Point(v Vec) Point {
	vx, vy, vz := kernelbase.FiniteOrZero64(v.X), kernelbase.FiniteOrZero64(v.Y), kernelbase.FiniteOrZero64(v.Z)
	x, z := vx-float64(kernelbase.FiniteOrZero32(p.Camera.X)), vz-float64(kernelbase.FiniteOrZero32(p.Camera.Z))
	rx, rz := x*p.CosY-z*p.SinY, x*p.SinY+z*p.CosY
	y := vy - float64(kernelbase.FiniteOrZero32(p.Camera.Y))
	ry := rz*p.SinP - y*p.CosP
	depth := rz*p.CosP + y*p.SinP
	// A long focal length keeps the grid calm; it smoothly becomes orthographic
	// at the Top, so the same surfaces become a legible flat heatmap.
	perspective := 1 + .65*p.CosP
	denom := perspective - depth/90*p.CosP
	if !kernelbase.IsFinite64(denom) || denom < 1e-3 {
		denom = 1e-3
	}
	factor := perspective / denom
	px := p.CenterX + float32(rx*factor)*p.Fit
	if !kernelbase.IsFinite32(px) {
		px = kernelbase.Saturate32(float64(kernelbase.FiniteOrZero32(p.CenterX)) + rx*factor*float64(kernelbase.FiniteOrZero32(p.Fit)))
	}
	py := p.CenterY + float32(ry*factor)*p.Fit
	if !kernelbase.IsFinite32(py) {
		py = kernelbase.Saturate32(float64(kernelbase.FiniteOrZero32(p.CenterY)) + ry*factor*float64(kernelbase.FiniteOrZero32(p.Fit)))
	}
	return Point{px, py}
}

func cross(a, b, c Point) float32 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func cross64(a, b, c Point) float64 {
	return (float64(b.X)-float64(a.X))*(float64(c.Y)-float64(a.Y)) -
		(float64(b.Y)-float64(a.Y))*(float64(c.X)-float64(a.X))
}

func (f Face) contains(x, y float32) bool {
	left, right, Top, bottom := f.Points[0].X, f.Points[0].X, f.Points[0].Y, f.Points[0].Y
	for _, point := range f.Points[1:] {
		left, right = min(left, point.X), max(right, point.X)
		Top, bottom = min(Top, point.Y), max(bottom, point.Y)
	}
	if !(x >= left && x <= right && y >= Top && y <= bottom && right-left >= .001 && bottom-Top >= .001) {
		return false
	}
	for _, point := range f.Points {
		if !kernelbase.IsFinite32(point.X) || !kernelbase.IsFinite32(point.Y) {
			return false
		}
	}
	pt := Point{x, y}
	positive, negative := false, false
	for i, a := range f.Points {
		b := f.Points[(i+1)%4]
		det := cross64(a, b, pt)
		positive = positive || det > .00001
		negative = negative || det < -.00001
	}
	return !(positive && negative)
}

// Scene returns visible faces in a correct order for separated vertical columns.
// Camera-space order follows the ground footprint, independent of column height:
// a tall distant column must never paint over a nearer column's front surface.
// The pitch stays above the ground and only Top/camera-facing side faces exist.
func Scene(dst []Face, projection Projection, heights *[168]float32) []Face {
	dst = dst[:0]
	if heights == nil {
		return dst
	}
	type column struct {
		Cell  int
		depth float64
	}
	var order [168]column
	for i := range order {
		x, z := float64(i%24)-11.5, float64(i/24)-3
		order[i] = column{i, x*projection.SinY + z*projection.CosY}
	}
	sort.SliceStable(order[:], func(i, j int) bool {
		return order[i].depth < order[j].depth
	})
	for _, item := range order {
		i := item.Cell
		x, z := float64(i%24)-11.5, float64(i/24)-3
		hf := heights[i]
		if !kernelbase.IsFinite32(hf) {
			hf = 0
		}
		h := float64(hf)
		// Inset footprints leave a stable narrow gap between adjacent columns.
		const half = Half
		vertices := [8]Vec{
			{x - half, 0, z - half}, {x + half, 0, z - half}, {x + half, 0, z + half}, {x - half, 0, z + half},
			{x - half, h, z - half}, {x + half, h, z - half}, {x + half, h, z + half}, {x - half, h, z + half},
		}
		// Independent front/rear/left/right/top box face ordering. The floor
		// is not drawn: it cannot be seen from an above-ground terrain camera.
		var projected [8]Point
		for j, v := range vertices {
			projected[j] = projection.Point(v)
		}
		for side, indices := range boxFaces {
			f := Face{Cell: i, Top: side == 4, Side: side, Shade: sideShades[side]}
			for j, v := range indices {
				f.Points[j] = projected[v]
			}
			c := cross(f.Points[0], f.Points[1], f.Points[2])
			if kernelbase.IsFinite32(c) {
				if c <= .001 {
					continue
				}
			} else {
				det := cross64(f.Points[0], f.Points[1], f.Points[2])
				if !kernelbase.IsFinite64(det) || det <= .001 {
					continue
				}
			}
			dst = append(dst, f)
		}
	}
	return dst
}

// Pick returns the nearest visible column in painter order, or -1 for a gap.
func Pick(faces []Face, x, y float32) int {
	if !kernelbase.IsFinite32(x) || !kernelbase.IsFinite32(y) {
		return -1
	}
	for i := len(faces) - 1; i >= 0; i-- {
		if faces[i].contains(x, y) {
			return faces[i].Cell
		}
	}
	return -1
}
