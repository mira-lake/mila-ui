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

// Axis rotations for the five visible box faces (four sides and top).
var faceRotation = [5]ui.Transform{{}, ui.RotationY(-90), ui.RotationY(180), ui.RotationY(90), ui.RotationX(90)}

// View converts the numeric projection's world target, radian camera angles,
// perspective and viewport fit to MyGo's transform composition conventions.
// At a top-view pitch the projection becomes orthographic.
func View(p terraincore.Projection) ui.Transform {
	view := ui.Translation3D(-p.Camera.X, -p.Camera.Y, -p.Camera.Z).
		Then(ui.Scaling(1, -1)).
		Then(ui.RotationY(-p.Camera.Yaw * 180 / math.Pi)).
		Then(ui.RotationX(-p.Camera.Pitch * 180 / math.Pi))
	if p.CosP > .0001 {
		view = view.Then(ui.Perspective(float32(90 * (1 + .65*p.CosP) / p.CosP)))
	}
	return view.Then(ui.Scaling(p.Fit, p.Fit)).Then(ui.Translation(p.CenterX, p.CenterY))
}

// Plane maps a LocalSize square to a box face at its world-space origin. Side
// follows terraincore's four side faces (0–3) and top face (4), in the same
// corner order as Face.Points. The supplied view is applied last.
func Plane(view ui.Transform, side int, x, y, z, width, height float32) ui.Transform {
	return ui.Scaling(width/LocalSize, height/LocalSize).
		Then(faceRotation[side]).Then(ui.Translation3D(x, y, z)).Then(view)
}

// Faces writes one native plane per numeric face in the identical slice order.
// Each plane uses that face's original cell, side and adopted column height;
// sorting or substituting an index here would detach painting from picking.
// Storage in dst is reused when its capacity is sufficient.
func Faces(dst []ui.Transform, view ui.Transform, faces []terraincore.Face, heights *[168]float32) []ui.Transform {
	if cap(dst) < len(faces) {
		dst = make([]ui.Transform, len(faces))
	} else {
		dst = dst[:len(faces)]
	}
	for i, face := range faces {
		x, z := float32(face.Cell%24)-11.5, float32(face.Cell/24)-3
		h := heights[face.Cell]
		const half = terraincore.Half
		origins := [5][3]float32{{x - half, 0, z - half}, {x + half, 0, z - half}, {x + half, 0, z + half}, {x - half, 0, z + half}, {x - half, h, z - half}}
		if face.Top {
			h = 2 * half
		}
		o := origins[face.Side]
		dst[i] = Plane(view, face.Side, o[0], o[1], o[2], 2*half, h)
	}
	return dst
}
