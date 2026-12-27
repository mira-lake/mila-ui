package terrainnative_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/internal/uishared/terrainnative"
)

func projectMatrix(m ui.Matrix, x, y float32) (px, py float32, ok bool) {
	if m == (ui.Matrix{}) {
		return 0, 0, false
	}
	w := m.G*x + m.H*y + 1
	if w == 0 || math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) {
		return 0, 0, false
	}
	px = (m.A*x + m.C*y + m.X) / w
	py = (m.B*x + m.D*y + m.Y) / w
	if math.IsNaN(float64(px)) || math.IsInf(float64(px), 0) || math.IsNaN(float64(py)) || math.IsInf(float64(py), 0) {
		return 0, 0, false
	}
	return px, py, true
}

// The production native adapter must map every rectangle corner to the same
// numeric face protected by terraincore's independent ray/picking oracle.
func TestTerrainNativePlanesMatchVisiblePicking(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32((i*71+i*i)%101)/12
	}
	var sides [5]bool
	for _, yaw := range []float32{-2.7, -1.57, -.85, -.48, 0, .6, 1.57, 2.4} {
		for _, pitch := range []float32{.3, .78, 1.2, math.Pi / 2} {
			projection := terraincore.NewProjection(terraincore.Camera{Yaw: yaw, Pitch: pitch, Zoom: 1}, 800, 420)
			projection.FitHeights(&heights)
			faces := terraincore.Scene(nil, projection, &heights)
			planes := terrainnative.Faces(nil, terrainnative.View(projection), faces, &heights)
			if len(planes) != len(faces) {
				t.Fatalf("yaw=%g pitch=%g: %d native planes for %d numeric faces", yaw, pitch, len(planes), len(faces))
			}
			for _, face := range faces {
				sides[face.Side] = true
			}
			checked, err := planeCornerMismatch(planes, faces)
			if err != nil {
				t.Fatalf("yaw=%g pitch=%g: %v", yaw, pitch, err)
			}
			if checked < len(faces)*4 {
				t.Fatalf("yaw=%g pitch=%g: checked %d corners, want at least %d", yaw, pitch, checked, len(faces)*4)
			}
		}
	}
	for side, seen := range sides {
		if !seen {
			t.Fatalf("camera matrix did not exercise box side %d", side)
		}
	}
}

func planeCornerMismatch(planes []ui.Matrix, faces []terraincore.Face) (int, error) {
	checked := 0
	for i, face := range faces {
		if planes[i] == (ui.Matrix{}) {
			return checked, fmt.Errorf("face=%d cell=%d side=%d: degenerate zero ui.Matrix", i, face.Cell, face.Side)
		}
		for corner, local := range [4][2]float32{
			{0, 0},
			{terrainnative.LocalSize, 0},
			{terrainnative.LocalSize, terrainnative.LocalSize},
			{0, terrainnative.LocalSize},
		} {
			x, y, ok := projectMatrix(planes[i], local[0], local[1])
			if !ok {
				return checked, fmt.Errorf("face=%d cell=%d side=%d corner=%d: non-finite projection", i, face.Cell, face.Side, corner)
			}
			want := face.Points[corner]
			distance := math.Hypot(float64(x-want.X), float64(y-want.Y))
			if distance > .01 || math.IsNaN(distance) || math.IsInf(distance, 0) {
				return checked, fmt.Errorf("face=%d cell=%d side=%d corner=%d: native=%g,%g numeric=%+v", i, face.Cell, face.Side, corner, x, y, want)
			}
			checked++
		}
	}
	return checked, nil
}

// Verify that our 4x4 composition agrees with MyGo 1.0's native ui.Transforms
// pipeline (LocalToWindow) AND Painter.Transform pixel rasterization.
func TestTerrainNativeMatchesMyGoTransformsAndPainter(t *testing.T) {
	ui.TakeTurn(t)
	var heights [168]float32
	for i := range heights {
		heights[i] = .2 + float32(i%11)/3
	}
	projection := terraincore.NewProjection(terraincore.Camera{Yaw: -.48, Pitch: .78, Zoom: 1}, 800, 420)
	projection.FitHeights(&heights)
	faces := terraincore.Scene(nil, projection, &heights)
	view := terrainnative.View(projection)
	planes := terrainnative.Faces(nil, view, faces, &heights)

	// Pick one visible side face and one visible top face with large projected area.
	var picked []int
	var wantSide, wantTop bool
	for i, f := range faces {
		if !f.Top && !wantSide && heights[f.Cell] > 2 {
			picked = append(picked, i)
			wantSide = true
		}
		if f.Top && !wantTop && heights[f.Cell] > 2 {
			picked = append(picked, i)
			wantTop = true
		}
		if wantSide && wantTop {
			break
		}
	}
	if len(picked) < 2 {
		t.Fatal("expected at least one tall side face and one top face")
	}

	faceSteps := [5]s.Transform{
		{},
		{RotateY: -90},
		{RotateY: 180},
		{RotateY: 90},
		{RotateX: 90},
	}
	viewSteps := []s.Transform{
		{X: -projection.Camera.X, Y: -projection.Camera.Y, Z: -projection.Camera.Z},
		{ScaleX: 1, ScaleY: -1},
		{RotateY: -projection.Camera.Yaw * 180 / math.Pi},
		{RotateX: -projection.Camera.Pitch * 180 / math.Pi},
		{Perspective: float32(90 * (1 + .65*projection.CosP) / projection.CosP)},
		{ScaleX: projection.Fit, ScaleY: projection.Fit},
		{X: projection.CenterX, Y: projection.CenterY},
	}

	boxes := make([]ui.Element, len(picked))
	fill := s.RGB(255, 0, 0)
	bg := s.RGB(0, 0, 0)
	localRect := ui.Rect{W: terrainnative.LocalSize, H: terrainnative.LocalSize}

	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(bg)).Draw(func(p *ui.Painter, _ ui.Rect) {
			for _, idx := range picked {
				p.Transform(planes[idx], func() {
					p.Fill(localRect, fill, 0)
				})
			}
		}).Children(func() {
			for k, idx := range picked {
				face := faces[idx]
				x, z := float32(face.Cell%24)-11.5, float32(face.Cell/24)-3
				colH := heights[face.Cell]
				const half = terraincore.Half
				origins := [5][3]float32{
					{x - half, 0, z - half},
					{x + half, 0, z - half},
					{x + half, 0, z + half},
					{x - half, 0, z + half},
					{x - half, colH, z - half},
				}
				if face.Top {
					colH = 2 * half
				}
				o := origins[face.Side]
				steps := append([]s.Transform{
					{ScaleX: 2 * half / terrainnative.LocalSize, ScaleY: colH / terrainnative.LocalSize},
					faceSteps[face.Side],
					{X: o[0], Y: o[1], Z: o[2]},
				}, viewSteps...)
				boxes[k] = ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(0), s.Top(0),
					s.Width(terrainnative.LocalSize), s.Height(terrainnative.LocalSize),
					s.Origin(0, 0),
					ui.Transforms(steps),
				)
			}
		})
	}, 800, 420)
	t.Cleanup(func() {
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("untracked reads: %v", got)
		}
		if got := tt.OwnedWrites(); len(got) > 0 {
			t.Errorf("owned writes: %v", got)
		}
		if got := tt.StaticEffects(); len(got) > 0 {
			t.Errorf("static effects: %v", got)
		}
		tt.Close()
	})

	img := tt.Image()
	for k, idx := range picked {
		face := faces[idx]
		var cx, cy float32
		for corner, local := range [4][2]float32{
			{0, 0},
			{terrainnative.LocalSize, 0},
			{terrainnative.LocalSize, terrainnative.LocalSize},
			{0, terrainnative.LocalSize},
		} {
			lx, ly := boxes[k].LocalToWindow(local[0], local[1])
			mx, my, ok := projectMatrix(planes[idx], local[0], local[1])
			if !ok {
				t.Fatalf("face %d corner %d failed matrix projection", idx, corner)
			}
			if dist := math.Hypot(float64(lx-mx), float64(ly-my)); dist > .02 {
				t.Fatalf("face %d corner %d: ui.Transforms LocalToWindow=(%g,%g) vs ui.Matrix=(%g,%g) dist=%g",
					idx, corner, lx, ly, mx, my, dist)
			}
			cx += face.Points[corner].X / 4
			cy += face.Points[corner].Y / 4
		}
		if got := img.RGBAAt(int(math.Round(float64(cx))), int(math.Round(float64(cy)))); got != (color.RGBA{R: 255, A: 255}) {
			t.Fatalf("face %d centroid (%v,%v) pixel = %v, want red fill", idx, cx, cy, got)
		}
	}
	if got := img.RGBAAt(4, 4); got != (color.RGBA{A: 255}) {
		t.Fatalf("corner background pixel = %v, want black", got)
	}
}

func TestNativeCornerOracleRejectsWrongSideAndFaceIndex(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32(i%17)/2
	}
	projection := terraincore.NewProjection(terraincore.Camera{Yaw: .6, Pitch: .78, Zoom: 1}, 800, 420)
	projection.FitHeights(&heights)
	faces := terraincore.Scene(nil, projection, &heights)
	planes := terrainnative.Faces(nil, terrainnative.View(projection), faces, &heights)
	if len(faces) < 2 || len(planes) != len(faces) {
		t.Fatal("counterexamples need matching native planes for at least two faces")
	}
	if _, err := planeCornerMismatch(planes, faces); err != nil {
		t.Fatalf("uncorrupted adapter: %v", err)
	}
	// Reversing a side's local X basis is the same corner-order failure caused
	// by a reversed side rotation. It must not disappear in a top-only test.
	wrongSide := slices.Clone(planes)
	side := -1
	for i, face := range faces {
		if !face.Top {
			side = i
			break
		}
	}
	if side < 0 {
		t.Fatal("counterexample needs a visible side face")
	}
	wrongSide[side] = ui.Scaling(-1, 1).Then(ui.Translation(terrainnative.LocalSize, 0)).Then(wrongSide[side])
	if _, err := planeCornerMismatch(wrongSide, faces); err == nil {
		t.Fatal("native corner oracle accepted a reversed side basis")
	}
	wrongOrder := slices.Clone(planes)
	wrongOrder[0], wrongOrder[1] = wrongOrder[1], wrongOrder[0]
	if _, err := planeCornerMismatch(wrongOrder, faces); err == nil {
		t.Fatal("native corner oracle accepted another face's transform")
	}
	// Out-of-range side returns the zero matrix cleanly without panicking.
	if got := terrainnative.Plane(terrainnative.View(projection), 99, 0, 0, 0, 1, 1); got != (ui.Matrix{}) {
		t.Fatalf("out-of-range side returned %+v, want zero Matrix", got)
	}
}

func TestNearVerticalPlanesMatchPicking(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32((i*71+i*i)%101)/12
	}
	for _, offset := range []float32{.000101, .000099, 0} {
		p := terraincore.NewProjection(terraincore.Camera{Pitch: math.Pi/2 - offset, Zoom: 1}, 7680, 4224)
		p.FitHeights(&heights)
		faces := terraincore.Scene(nil, p, &heights)
		planes := terrainnative.Faces(nil, terrainnative.View(p), faces, &heights)
		if checked, err := planeCornerMismatch(planes, faces); err != nil || checked < 4*len(heights) {
			t.Errorf("offset=%g checked=%d: %v", offset, checked, err)
		}
	}
}
