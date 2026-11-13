package terrainnative_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/internal/uishared/terrainnative"
)

// The production native adapter must map every rectangle corner to the same
// numeric face protected by terraincore's independent ray/picking oracle.
// Native LocalToWindow exercises MyGo's actual transform composition without
// requiring GPU timing or exposing terrain's private rendering model.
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
			checked, err := nativeCornerMismatch(planes, faces)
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

func nativeCornerMismatch(planes []ui.Transform, faces []terraincore.Face) (int, error) {
	checked := 0
	seen := make([]bool, len(faces))
	var mismatch error
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			for i, face := range faces {
				box := ui.Box(c).Absolute().Left(0).Top(0).
					Size(terrainnative.LocalSize, terrainnative.LocalSize).
					TransformOrigin(0, 0).Transform(planes[i])
				if box.Bounds().W == 0 {
					continue
				}
				seen[i] = true
				for corner, local := range [4][2]float32{{0, 0}, {terrainnative.LocalSize, 0}, {terrainnative.LocalSize, terrainnative.LocalSize}, {0, terrainnative.LocalSize}} {
					x, y := box.LocalToWindow(local[0], local[1])
					want := face.Points[corner]
					distance := math.Hypot(float64(x-want.X), float64(y-want.Y))
					if (distance > .01 || math.IsNaN(distance) || math.IsInf(distance, 0)) && mismatch == nil {
						mismatch = fmt.Errorf("face=%d cell=%d side=%d corner=%d: native=%g,%g numeric=%+v", i, face.Cell, face.Side, corner, x, y, want)
					}
					checked++
				}
			}
		})
	}, 800, 420)
	tt.Frame()
	for i, present := range seen {
		if !present && mismatch == nil {
			mismatch = fmt.Errorf("face=%d cell=%d side=%d: native rectangle had no observable corners", i, faces[i].Cell, faces[i].Side)
		}
	}
	return checked, mismatch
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
	if _, err := nativeCornerMismatch(planes, faces); err != nil {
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
	wrongSide[side] = ui.RotationY(180).Then(wrongSide[side])
	if _, err := nativeCornerMismatch(wrongSide, faces); err == nil {
		t.Fatal("native corner oracle accepted a reversed side basis")
	}
	wrongOrder := slices.Clone(planes)
	wrongOrder[0], wrongOrder[1] = wrongOrder[1], wrongOrder[0]
	if _, err := nativeCornerMismatch(wrongOrder, faces); err == nil {
		t.Fatal("native corner oracle accepted another face's transform")
	}
}
