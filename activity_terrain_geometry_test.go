package mila

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Ray/axis-aligned-box intersection is an independent visibility oracle: it
// tests the projected painter order rather than comparing it to another sort.
func terrainRayPick(p terrainProjection, heights *[168]float32, x, y float32) int {
	sx, sy := float64((x-p.centerX)/p.fit), float64((y-p.centerY)/p.fit)
	world := func(rx, ry, depth float64) terrainVec {
		rz := ry*p.sinP + depth*p.cosP
		return terrainVec{rx*p.cosY + rz*p.sinY + float64(p.camera.x), -ry*p.cosP + depth*p.sinP + float64(p.camera.y), -rx*p.sinY + rz*p.cosY + float64(p.camera.z)}
	}
	var origin, direction terrainVec
	if p.cosP < .0001 {
		origin = world(sx, sy, 1000)
		point := world(sx, sy, 999)
		direction = terrainVec{point.x - origin.x, point.y - origin.y, point.z - origin.z}
	} else {
		focal := 90 * (1 + .65*p.cosP) / p.cosP
		origin = world(0, 0, focal)
		point := world(sx, sy, 0)
		direction = terrainVec{point.x - origin.x, point.y - origin.y, point.z - origin.z}
	}
	nearest, cell := math.Inf(1), -1
	for i, h := range heights {
		cx, cz := float64(i%24)-11.5, float64(i/24)-3
		low := [3]float64{cx - .445, 0, cz - .445}
		high := [3]float64{cx + .445, float64(h), cz + .445}
		o, d := [3]float64{origin.x, origin.y, origin.z}, [3]float64{direction.x, direction.y, direction.z}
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
			p := newTerrainProjection(terrainCamera{yaw: yaw, pitch: pitch, zoom: 1}, 800, 420)
			p.fitHeights(&heights)
			scene := terrainSceneCache{projection: p, heights: heights, faces: terrainScene(nil, p, &heights)}
			scene.prepareNative()
			checked := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Children(func() {
					for _, face := range scene.faces {
						box := ui.Box(c).Absolute().Left(0).Top(0).Size(64, 64).TransformOrigin(0, 0).Transform(face.plane)
						if box.Bounds().W == 0 {
							continue
						}
						for j, v := range [4][2]float32{{0, 0}, {64, 0}, {64, 64}, {0, 64}} {
							x, y := box.LocalToWindow(v[0], v[1])
							want := face.points[j]
							if math.Hypot(float64(x-want.x), float64(y-want.y)) > .01 {
								t.Fatalf("yaw=%g pitch=%g cell=%d side=%d corner=%d: native=%g,%g picked=%+v", yaw, pitch, face.cell, face.side, j, x, y, want)
							}
							checked++
						}
					}
				})
			}, 800, 420)
			tt.Frame()
			if checked < len(scene.faces)*4 {
				t.Fatal("native corners were not checked")
			}
		}
	}
}

func TestTerrainDragFollowsGrabOncePerInput(t *testing.T) {
	s := &ActivityTerrainState{}
	if err := s.Replace([7]string{"M", "T", "W", "T", "F", "S", "S"}, nil); err != nil {
		t.Fatal(err)
	}
	m := &terrainMotion{target: terrainDefaultCamera(false), highlight: -1, fly: -1, sized: true}
	tt := ui.NewTester(func(c *ui.Context) { terrainStage(c, s, ActivityTerrainOptions{}, m, false, false, false) }, 800, 500)
	tt.Advance(time.Second)
	before := m.target
	tt.Press(300, 200)
	tt.Move(400, 220)
	if m.target.yaw >= before.yaw || m.target.pitch <= before.pitch {
		t.Fatalf("right/down grab moved camera against the pointer: before=%+v after=%+v", before, m.target)
	}
	held := m.target
	for range 5 {
		tt.Frame()
	}
	if m.target != held {
		t.Fatal("extra build passes reapplied the drag")
	}
	tt.Release(400, 220)
	if m.target.yaw > held.yaw || m.target.pitch < held.pitch {
		t.Fatal("release velocity reversed the grab")
	}
	released := m.target
	for range 5 {
		tt.Frame()
	}
	if m.target != released {
		t.Fatal("release velocity was applied repeatedly")
	}
	tt.Press(300, 200)
	tt.Move(350, 200)
	held = m.target
	tt.CancelPress()
	tt.Advance(time.Second)
	if m.target != held || m.dragging {
		t.Fatal("canceled grab kept dragging or flung the camera")
	}
}

func TestTerrainSceneCacheInvalidatesPresentationInputs(t *testing.T) {
	now := time.Unix(1, 0)
	m := &terrainMotion{camera: terrainDefaultCamera(false), started: now}
	m.to[0] = 8
	c := m.scene(800, 420, now, false)
	if c.heights[0] != 0 {
		t.Fatal("wave did not start at the old height")
	}
	c = m.scene(800, 420, now, true)
	if c.heights[0] != 8 {
		t.Fatal("same-time reduced-motion toggle reused a wave scene")
	}
	c = m.scene(800, 420, now.Add(time.Second), false)
	settledAt := c.at
	m.scene(800, 420, now.Add(2*time.Second), false)
	if c.at != settledAt {
		t.Fatal("settled scene was recomputed for hover time alone")
	}
	m.camera.yaw += .2
	c = m.scene(800, 420, now.Add(2*time.Second), false)
	if c.camera != m.camera {
		t.Fatal("camera change reused stale geometry")
	}
	m.revision++
	m.to[0] = 4
	c = m.scene(390, 280, now.Add(2*time.Second), false)
	if c.heights[0] != 4 || c.width != 390 || c.height != 280 || c.revision != m.revision {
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
			p := newTerrainProjection(terrainCamera{yaw: yaw, pitch: pitch, zoom: 1}, 800, 340)
			faces := terrainScene(nil, p, &heights)
			if len(faces) < 168 || len(faces) > 504 {
				t.Fatalf("unexpected visible surfaces: %d", len(faces))
			}
			for y := float32(31.37); y < 315; y += 9.1 {
				for x := float32(29.73); x < 770; x += 11.2 {
					got := terrainPick(faces, x, y)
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
	p := newTerrainProjection(terrainCamera{pitch: math.Pi / 2, zoom: 1}, 390, 280)
	faces := terrainScene(nil, p, &heights)
	if len(faces) != 168 {
		t.Fatalf("top view has %d surfaces, want 168", len(faces))
	}
	for i := range heights {
		point := p.point(terrainVec{float64(i%24) - 11.5, float64(heights[i]), float64(i/24) - 3})
		if cell := terrainPick(faces, point.x, point.y); cell != i {
			t.Fatalf("top view original coordinate %d picked %d", i, cell)
		}
	}
}
