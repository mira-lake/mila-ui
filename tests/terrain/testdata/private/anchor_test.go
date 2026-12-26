package terrain

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestKeepAnchorVisibleGuardsNearTopPitch(t *testing.T) {
	// Verify exact TopView pitch rounds above pi/2 in float32, yielding a tiny negative CosP.
	topProj := terraincore.NewProjection(terrainCamera{Pitch: math.Pi / 2, Zoom: 1}, 640, 280)
	if topProj.CosP >= 0 {
		t.Fatalf("float32(math.Pi/2) CosP = %g, expected negative value", topProj.CosP)
	}

	// One ULP below float32(math.Pi/2) produces a tiny positive CosP (~7.55e-8)
	// that passes CosP <= 0 but would divide by a near-zero factor if the anchor
	// projects outside the stage.
	nearTop := math.Nextafter32(float32(math.Pi/2), 0)
	nearProj := terraincore.NewProjection(terrainCamera{Pitch: nearTop, Zoom: 1}, 640, 280)
	if nearProj.CosP <= 0 || nearProj.CosP >= 1e-4 {
		t.Fatalf("near-top pitch CosP = %g, expected in (0, 1e-4)", nearProj.CosP)
	}

	var m terrainMotion
	m.render.Width, m.render.Height = 640, 1e-6
	m.anchor = 0
	m.To[0] = 0.045
	for i := 1; i < len(m.To); i++ {
		m.To[i] = 8.045
	}
	m.Target = terrainCamera{
		Yaw:   -0.48,
		Pitch: nearTop,
		Zoom:  3,
		X:     -11.5,
		Y:     4.8,
		Z:     -3,
	}

	// Confirm the anchor actually projects outside [0, h] before calling keepAnchorVisible.
	p := terraincore.NewProjection(m.Target, m.render.Width, m.render.Height)
	p.FitHeights(&m.To)
	y := p.Point(terrainVec{X: float64(m.Target.X), Y: float64(m.To[m.anchor]), Z: float64(m.Target.Z)}).Y
	if y >= 0 && y <= m.render.Height {
		t.Fatalf("test setup did not place anchor outside tiny stage: y=%g h=%g", y, m.render.Height)
	}

	beforeY := m.Target.Y
	m.keepAnchorVisible()
	if m.Target.Y != beforeY {
		t.Fatalf("keepAnchorVisible moved Target.Y from %g to %g at near-top CosP=%g", beforeY, m.Target.Y, nearProj.CosP)
	}
	if math.IsNaN(float64(m.Target.Y)) || math.IsInf(float64(m.Target.Y), 0) || math.Abs(float64(m.Target.Y)) > 20 {
		t.Fatalf("keepAnchorVisible produced extreme Target.Y = %g", m.Target.Y)
	}
}

func TestAnnotationCacheSeparatesTicksFromActiveReadout(t *testing.T) {
	var st ActivityTerrainState
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	hours := make([]TerrainHour, 168)
	for i := range hours {
		hours[i] = TerrainHour{ID: fmt.Sprintf("h-%d", i), Day: i / 24, Hour: i % 24, Value: float64(i % 17)}
	}
	if err := st.Replace(days, hours); err != nil {
		t.Fatal(err)
	}

	tok := theme.Resolve(theme.AppearanceLight, false)
	var m terrainMotion
	m.Target = terrainDefaultCamera(false)
	m.Camera = m.Target
	for i := range m.To {
		m.To[i] = 1
	}
	scene := m.scene(640, 280, m.Started, true)

	var cache terrainAnnotationCache
	var opts ActivityTerrainOptions
	_ = cache.layout(nil, tok, &st, opts, scene, -1, "sessions", ui.Rect{})
	tickKeyAfterInit := cache.tickKey
	daySizesAfterInit := cache.daySize
	hourSizesAfterInit := cache.hourSize

	// Changing an hour value without changing day labels must not invalidate tick cache.
	hours[0].Value = 99
	if err := st.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	allocs := testing.AllocsPerRun(50, func() {
		_ = cache.layout(nil, tok, &st, opts, scene, -1, "sessions", ui.Rect{})
	})
	if allocs != 0 {
		t.Fatalf("idle annotation layout after hourly value change allocated %g allocs/op, want 0", allocs)
	}
	if cache.tickKey != tickKeyAfterInit || cache.daySize != daySizesAfterInit || cache.hourSize != hourSizesAfterInit {
		t.Fatal("hourly value change invalidated static tick cache")
	}

	// Activating cell 0 measures only the active readout and badges; updating an unrelated hour stays 0 allocs.
	ann := cache.layout(nil, tok, &st, opts, scene, 0, "sessions", ui.Rect{})
	if ann.label != "Mon 00:00 · 99 sessions" {
		t.Fatalf("active label = %q, want %q", ann.label, "Mon 00:00 · 99 sessions")
	}
	hours[10].Value = 50
	if err := st.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	allocs = testing.AllocsPerRun(50, func() {
		_ = cache.layout(nil, tok, &st, opts, scene, 0, "sessions", ui.Rect{})
	})
	if allocs != 0 {
		t.Fatalf("unrelated hourly update with active cell allocated %g allocs/op, want 0", allocs)
	}

	// Changing a day label invalidates the tick cache.
	days[0] = "Monday"
	if err := st.Replace(days, hours); err != nil {
		t.Fatal(err)
	}
	_ = cache.layout(nil, tok, &st, opts, scene, -1, "sessions", ui.Rect{})
	if cache.tickKey == tickKeyAfterInit || cache.dayText[0] != "Monday" {
		t.Fatalf("day label change did not refresh tick cache: dayText[0]=%q", cache.dayText[0])
	}
}
