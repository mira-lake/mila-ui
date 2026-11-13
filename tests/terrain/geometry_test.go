package terrain_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"math"
	"testing"
	"time"
)

// Ray/axis-aligned-box intersection is an independent visibility oracle: it
// tests the projected painter order rather than comparing it to another sort.
func terrainRayPick(p terraincore.TerrainProjection, heights *[168]float32, x, y float32) int {
	sx, sy := float64((x-p.CenterX)/p.Fit), float64((y-p.CenterY)/p.Fit)
	world := func(rx, ry, depth float64) terraincore.TerrainVec {
		rz := ry*p.SinP + depth*p.CosP
		return terraincore.TerrainVec{X: rx*p.CosY + rz*p.SinY + float64(p.Camera.X), Y: -ry*p.CosP + depth*p.SinP + float64(p.Camera.Y), Z: -rx*p.SinY + rz*p.CosY + float64(p.Camera.Z)}
	}
	var origin, direction terraincore.TerrainVec
	if p.CosP < .0001 {
		origin = world(sx, sy, 1000)
		point := world(sx, sy, 999)
		direction = terraincore.TerrainVec{X: point.X - origin.X, Y: point.Y - origin.Y, Z: point.Z - origin.Z}
	} else {
		focal := 90 * (1 + .65*p.CosP) / p.CosP
		origin = world(0, 0, focal)
		point := world(sx, sy, 0)
		direction = terraincore.TerrainVec{X: point.X - origin.X, Y: point.Y - origin.Y, Z: point.Z - origin.Z}
	}
	nearest, cell := math.Inf(1), -1
	for i, h := range heights {
		cx, cz := float64(i%24)-11.5, float64(i/24)-3
		low := [3]float64{cx - .445, 0, cz - .445}
		high := [3]float64{cx + .445, float64(h), cz + .445}
		o, d := [3]float64{origin.X, origin.Y, origin.Z}, [3]float64{direction.X, direction.Y, direction.Z}
		entry, exit := float64(0), math.Inf(1)
		for axis := range 3 {
			if math.Abs(d[axis]) < 1e-10 {
				if o[axis] < low[axis] || o[axis] > high[axis] {
					exit = -1
				}
				continue
			}
			a, b := (low[axis]-o[axis])/d[axis], (high[axis]-o[axis])/d[axis]
			entry = max(entry, min(a, b))
			exit = min(exit, max(a, b))
		}
		if entry <= exit && exit >= 0 && entry < nearest {
			cell, nearest = i, entry
		}
	}
	return cell
}

// The native public transform maps each rectangle corner to the same visible
// face used by the independent ray/picking oracle. This also covers the GPU
// branch without using software inverse-mapped pixels as a GPU timing proxy.
func TestTerrainNativePlanesMatchVisiblePicking(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32((i*71+i*i)%101)/12
	}
	for _, yaw := range []float32{-2.7, -1.57, -.85, -.48, 0, .6, 1.57, 2.4} {
		for _, pitch := range []float32{.3, .78, 1.2, math.Pi / 2} {
			p := terraincore.NewTerrainProjection(terraincore.TerrainCamera{Yaw: yaw, Pitch: pitch, Zoom: 1}, 800, 420)
			p.FitHeights(&heights)
			scene := terraincore.TerrainSceneCache{Projection: p, Heights: heights, Faces: terraincore.TerrainScene(nil, p, &heights)}
			scene.PrepareNative()
			checked := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Children(func() {
					for _, face := range scene.Faces {
						box := ui.Box(c).Absolute().Left(0).Top(0).Size(64, 64).TransformOrigin(0, 0).Transform(face.Plane)
						if box.Bounds().W == 0 {
							continue
						}
						for j, v := range [4][2]float32{{0, 0}, {64, 0}, {64, 64}, {0, 64}} {
							x, y := box.LocalToWindow(v[0], v[1])
							want := face.Points[j]
							if math.Hypot(float64(x-want.X), float64(y-want.Y)) > .01 {
								t.Fatalf("yaw=%g pitch=%g cell=%d side=%d corner=%d: native=%g,%g picked=%+v", yaw, pitch, face.Cell, face.Side, j, x, y, want)
							}
							checked++
						}
					}
				})
			}, 800, 420)
			tt.Frame()
			if checked < len(scene.Faces)*4 {
				t.Fatal("native corners were not checked")
			}
		}
	}
}

func TestTerrainDragFollowsGrabOncePerInput(t *testing.T) {
	s := &terraincore.ActivityTerrainState{}
	if err := s.Replace([7]string{"M", "T", "W", "T", "F", "S", "S"}, nil); err != nil {
		t.Fatal(err)
	}
	m := &terraincore.TerrainMotion{Target: terraincore.TerrainDefaultCamera(false), Highlight: -1, Fly: -1, Sized: true}
	tt := ui.NewTester(func(c *ui.Context) {
		terraincore.TerrainStage(c, s, terraincore.ActivityTerrainOptions{}, m, false, false, false)
	}, 800, 500)
	tt.Advance(time.Second)
	before := m.Target
	tt.Press(300, 200)
	tt.Move(400, 220)
	if m.Target.Yaw >= before.Yaw || m.Target.Pitch <= before.Pitch {
		t.Fatalf("right/down grab moved camera against the pointer: before=%+v after=%+v", before, m.Target)
	}
	held := m.Target
	for range 5 {
		tt.Frame()
	}
	if m.Target != held {
		t.Fatal("extra build passes reapplied the drag")
	}
	tt.Release(400, 220)
	if m.Target.Yaw > held.Yaw || m.Target.Pitch < held.Pitch {
		t.Fatal("release velocity reversed the grab")
	}
	released := m.Target
	for range 5 {
		tt.Frame()
	}
	if m.Target != released {
		t.Fatal("release velocity was applied repeatedly")
	}
	tt.Press(300, 200)
	tt.Move(350, 200)
	held = m.Target
	tt.CancelPress()
	tt.Advance(time.Second)
	if m.Target != held || m.Dragging {
		t.Fatal("canceled grab kept dragging or flung the camera")
	}
}

func TestTerrainSceneCacheInvalidatesPresentationInputs(t *testing.T) {
	now := time.Unix(1, 0)
	m := &terraincore.TerrainMotion{Camera: terraincore.TerrainDefaultCamera(false), Started: now}
	m.To[0] = 8
	c := m.Scene(800, 420, now, false)
	if c.Heights[0] != 0 {
		t.Fatal("wave did not start at the old height")
	}
	c = m.Scene(800, 420, now, true)
	if c.Heights[0] != 8 {
		t.Fatal("same-time reduced-motion toggle reused a wave scene")
	}
	c = m.Scene(800, 420, now.Add(time.Second), false)
	settledAt := c.At
	m.Scene(800, 420, now.Add(2*time.Second), false)
	if c.At != settledAt {
		t.Fatal("settled scene was recomputed for hover time alone")
	}
	m.Camera.Yaw += .2
	c = m.Scene(800, 420, now.Add(2*time.Second), false)
	if c.Camera != m.Camera {
		t.Fatal("camera change reused stale geometry")
	}
	m.Revision++
	m.To[0] = 4
	c = m.Scene(390, 280, now.Add(2*time.Second), false)
	if c.Heights[0] != 4 || c.Width != 390 || c.Height != 280 || c.Revision != m.Revision {
		t.Fatal("snapshot/size change reused stale geometry")
	}
}

func TestTerrainVisibleFacesMatchRayIntersection(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32((i*71+i*i)%101)/12
	}
	for _, yaw := range []float32{-2.7, -1.57, -.85, -.48, 0, .6, 1.57, 2.4} {
		for _, pitch := range []float32{.3, .78, 1.2, math.Pi / 2} {
			p := terraincore.NewTerrainProjection(terraincore.TerrainCamera{Yaw: yaw, Pitch: pitch, Zoom: 1}, 800, 340)
			faces := terraincore.TerrainScene(nil, p, &heights)
			if len(faces) < 168 || len(faces) > 504 {
				t.Fatalf("unexpected visible surfaces: %d", len(faces))
			}
			for y := float32(31.37); y < 315; y += 9.1 {
				for x := float32(29.73); x < 770; x += 11.2 {
					got := terraincore.TerrainPick(faces, x, y)
					want := terrainRayPick(p, &heights, x, y)
					if got != want {
						t.Fatalf("yaw=%g pitch=%g at %g,%g: painted %d but nearest ray hit %d", yaw, pitch, x, y, got, want)
					}
				}
			}
		}
	}
}

func TestTerrainTopViewKeepsCoordinateAndMissingFootprints(t *testing.T) {
	var heights [168]float32
	for i := range heights {
		heights[i] = .045 + float32(i%9)/2
	}
	p := terraincore.NewTerrainProjection(terraincore.TerrainCamera{Pitch: math.Pi / 2, Zoom: 1}, 390, 280)
	faces := terraincore.TerrainScene(nil, p, &heights)
	if len(faces) != 168 {
		t.Fatalf("top view has %d surfaces, want 168", len(faces))
	}
	for i := range heights {
		point := p.Point(terraincore.TerrainVec{X: float64(i%24) - 11.5, Y: float64(heights[i]), Z: float64(i/24) - 3})
		if cell := terraincore.TerrainPick(faces, point.X, point.Y); cell != i {
			t.Fatalf("top view original coordinate %d picked %d", i, cell)
		}
	}
}
