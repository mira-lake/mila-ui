package terrain_test

import (
	"bytes"
	"image"
	"image/draw"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestUnitChangeRetainsInspectorAndUpdatesMeasurements(t *testing.T) {
	var state terrain.ActivityTerrainState
	days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	if err := state.Replace(days, []terrain.TerrainHour{
		{ID: "start", Value: 12}, {ID: "later", Hour: 1, Value: 5, Label: "Hour supplied by host"},
	}); err != nil {
		t.Fatal(err)
	}
	unit := ui.NewSignal("ms")
	mounts := 0
	tt := newPlotTester(t, func() {
		terrain.ActivityTerrain(&state, terrain.ActivityTerrainOptions{
			Unit: "unused", UnitFunc: unit.Get, ShowSummary: true, ReduceMotion: true,
			LeadingControls: func() { mounts++ },
		})
	}, 1200, 680)

	const stage = "活动地形舞台"
	for range 12 {
		if tt.Focused(stage) {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	surface := func() []byte {
		t.Helper()
		group, ok := tt.AccessByRole(ui.RoleGroup, stage)
		if !ok || group.Bounds.W < 300 || group.Bounds.H < 200 {
			t.Fatalf("missing terrain surface: %+v", group)
		}
		// Keep the inspector label and controls outside the sample.
		center := group.Bounds.Center()
		patch := image.NewRGBA(image.Rect(0, 0, 250, 120))
		draw.Draw(patch, patch.Bounds(), tt.Image(), image.Pt(int(center.X)-125, int(center.Y)-45), draw.Src)
		return patch.Pix
	}
	initial := surface()
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	rotated := surface()
	if bytes.Equal(initial, rotated) {
		t.Fatal("the camera did not rotate")
	}
	initialMounts := mounts
	check := func(name string) float32 {
		t.Helper()
		if !bytes.Equal(surface(), rotated) {
			t.Fatalf("changing the unit to %q moved the camera", name)
		}
		if !tt.Focused(stage) || mounts != initialMounts || initialMounts == 0 {
			t.Fatal("changing the unit replaced the controls or lost the inspector")
		}
		if !tt.HasText(name) || !tt.HasText("17 "+name) || tt.HasText("unused") {
			t.Fatalf("total or busiest day has the wrong unit %q", name)
		}
		label := "Mon 00:00 · 12 " + name
		for _, text := range []string{label, "Hour supplied by host"} {
			if _, ok := tt.AccessByRole(ui.RoleToggleButton, text); !ok {
				t.Fatalf("missing peak %q", text)
			}
		}
		info, ok := tt.AccessByRole(ui.RoleStatus, label)
		if !ok {
			t.Fatalf("missing stage readout %q", label)
		}
		return info.Bounds.W
	}
	before := check(unit.Peek())
	unit.Set("milliseconds")
	tt.Frame()
	tt.Frame()
	if width := check(unit.Peek()); width <= before {
		t.Fatalf("readout width did not follow the unit: %g to %g", before, width)
	}
	unit.Set("ms")
	tt.Frame()
	tt.Frame()
	if width := check(unit.Peek()); width != before || pending(tt) {
		t.Fatalf("return to initial unit: width %g, want %g, pending %v", width, before, pending(tt))
	}
}
