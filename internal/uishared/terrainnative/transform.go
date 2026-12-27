package terrainnative

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
)

// LocalSize is the integer local edge used by native projected rectangles.
// Transforming integer corners preserves sub-DIP world coordinates without
// rounding the geometry before applying the projection.
const LocalSize float32 = 64

// mat4 is a row-major 4x4 projective transform acting on column vectors
// (x, y, z, 1), matching MyGo's 3D transform composition conventions.
type mat4 [16]float64

func identity4() mat4 { return mat4{0: 1, 5: 1, 10: 1, 15: 1} }

// mul returns a·b, where b is applied first.
func (a mat4) mul(b mat4) mat4 {
	var p mat4
	for i := range 4 {
		for j := range 4 {
			p[4*i+j] = a[4*i]*b[j] + a[4*i+1]*b[4+j] + a[4*i+2]*b[8+j] + a[4*i+3]*b[12+j]
		}
	}
	return p
}

// then returns m followed by next (next·m).
func (m mat4) then(next mat4) mat4 { return next.mul(m) }

func translation4(x, y, z float64) mat4 {
	m := identity4()
	m[3], m[7], m[11] = x, y, z
	return m
}

func scaling4(x, y float64) mat4 {
	m := identity4()
	m[0], m[5] = x, y
	return m
}

func rotationX4(radians float64) mat4 {
	s, c := math.Sincos(radians)
	m := identity4()
	m[5], m[6], m[9], m[10] = c, -s, s, c
	return m
}

func rotationY4(radians float64) mat4 {
	s, c := math.Sincos(radians)
	m := identity4()
	m[0], m[2], m[8], m[10] = c, s, -s, c
	return m
}

func perspective4(cosPitch float64) mat4 {
	m := identity4()
	// Match Projection.Point continuously through vertical pitch.
	m[14] = -cosPitch / (90 * (1 + .65*cosPitch))
	return m
}

// flat projects the z = 0 plane of m into a 2D projective ui.Matrix.
// Degenerate or non-finite projections return the zero ui.Matrix.
func (m mat4) flat() ui.Matrix {
	k := m[15]
	if k == 0 || math.IsNaN(k) || math.IsInf(k, 0) {
		return ui.Matrix{}
	}
	v := [8]float64{
		m[0] / k, m[4] / k,
		m[1] / k, m[5] / k,
		m[3] / k, m[7] / k,
		m[12] / k, m[13] / k,
	}
	if singular(&v) {
		return ui.Matrix{}
	}
	for i, n := range v {
		if math.IsNaN(n) || math.Abs(n) > math.MaxFloat32 {
			return ui.Matrix{}
		}
		// Test the coefficients that the painter actually receives.
		v[i] = float64(float32(n))
	}
	if singular(&v) {
		return ui.Matrix{}
	}
	return ui.Matrix{
		A: float32(v[0]), B: float32(v[1]),
		C: float32(v[2]), D: float32(v[3]),
		X: float32(v[4]), Y: float32(v[5]),
		G: float32(v[6]), H: float32(v[7]),
	}
}

// A projection must retain rank both before and after conversion to float32.
func singular(v *[8]float64) bool {
	return v[0]*(v[3]-v[5]*v[7])-v[2]*(v[1]-v[5]*v[6])+v[4]*(v[1]*v[7]-v[3]*v[6]) == 0
}

// Axis rotations for the five visible box faces (four sides and top).
var faceRotation = [5]mat4{
	identity4(),
	{0: 0, 2: -1, 5: 1, 8: 1, 10: 0, 15: 1}, // RotateY(-90°)
	{0: -1, 5: 1, 10: -1, 15: 1},            // RotateY(180°)
	{0: 0, 2: 1, 5: 1, 8: -1, 10: 0, 15: 1}, // RotateY(90°)
	{0: 1, 5: 0, 6: -1, 9: 1, 10: 0, 15: 1}, // RotateX(90°)
}

// ViewMatrix holds a 3D world-to-viewport camera projection matrix ready to
// compose with box-face planes via Plane and Faces.
type ViewMatrix struct {
	m mat4
}

// View converts the numeric projection's world target, radian camera angles,
// perspective and viewport fit into a 3D ViewMatrix matching MyGo's transform
// composition conventions. At a top-view pitch the projection becomes
// orthographic.
func View(p terraincore.Projection) ViewMatrix {
	view := translation4(-float64(p.Camera.X), -float64(p.Camera.Y), -float64(p.Camera.Z)).
		then(scaling4(1, -1)).
		then(rotationY4(-float64(p.Camera.Yaw))).
		then(rotationX4(-float64(p.Camera.Pitch))).
		then(perspective4(p.CosP)).
		then(scaling4(float64(p.Fit), float64(p.Fit))).
		then(translation4(float64(p.CenterX), float64(p.CenterY), 0))
	return ViewMatrix{m: view}
}

// Plane maps a LocalSize square to a box face at its world-space origin as a
// projective ui.Matrix for Painter.Transform. Side follows terraincore's four
// side faces (0–3) and top face (4), in the same corner order as Face.Points.
// The supplied view is applied last.
func Plane(view ViewMatrix, side int, x, y, z, width, height float32) ui.Matrix {
	if side < 0 || side >= len(faceRotation) {
		return ui.Matrix{}
	}
	plane := scaling4(float64(width)/float64(LocalSize), float64(height)/float64(LocalSize)).
		then(faceRotation[side]).
		then(translation4(float64(x), float64(y), float64(z))).
		then(view.m)
	return plane.flat()
}

// Faces writes one projective ui.Matrix per numeric face in the identical slice
// order. Each plane uses that face's original cell, side and adopted column
// height; sorting or substituting an index here would detach painting from
// picking. Storage in dst is reused when its capacity is sufficient.
func Faces(dst []ui.Matrix, view ViewMatrix, faces []terraincore.Face, heights *[168]float32) []ui.Matrix {
	if cap(dst) < len(faces) {
		dst = make([]ui.Matrix, len(faces))
	} else {
		dst = dst[:len(faces)]
	}
	for i, face := range faces {
		if heights == nil || face.Cell < 0 || face.Cell >= len(heights) || face.Side < 0 || face.Side >= len(faceRotation) {
			dst[i] = ui.Matrix{}
			continue
		}
		x, z := float32(face.Cell%24)-11.5, float32(face.Cell/24)-3
		h := heights[face.Cell]
		const half = terraincore.Half
		origins := [5][3]float32{
			{x - half, 0, z - half},
			{x + half, 0, z - half},
			{x + half, 0, z + half},
			{x - half, 0, z + half},
			{x - half, h, z - half},
		}
		if face.Top {
			h = 2 * half
		}
		o := origins[face.Side]
		dst[i] = Plane(view, face.Side, o[0], o[1], o[2], 2*half, h)
	}
	return dst
}
