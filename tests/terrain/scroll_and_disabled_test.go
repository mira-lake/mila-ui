package terrain_test

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func TestActivityTerrainNonFiniteScrollDYIgnored(t *testing.T) {
	s := terrainFixture(t)
	tt := ui.NewTester(func(c *ui.Context) {
		terrain.ActivityTerrain(c, s, terrain.ActivityTerrainOptions{Label: "Activity", ReduceMotion: true})
	}, 720, 520)
	tt.Frame()
	stage, ok := tt.AccessByRole(ui.RoleGroup, "活动地形舞台")
	if !ok {
		t.Fatal("missing terrain stage")
	}
	cx, cy := stage.Bounds.X+stage.Bounds.W/2, stage.Bounds.Y+stage.Bounds.H/2
	tt.Move(cx, cy)
	tt.Frame()
	baseline := bytes.Clone(tt.Image().Pix)

	for _, badDY := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		tt.Wheel(cx, cy, 0, badDY)
		tt.Frame()
		if !bytes.Equal(baseline, tt.Image().Pix) {
			t.Fatalf("non-finite wheel scroll DY=%v mutated terrain camera or poisoned render", badDY)
		}
	}

	// Normal wheel scroll still zooms cleanly after non-finite events were rejected.
	tt.Wheel(cx, cy, 0, -120)
	tt.Frame()
	if bytes.Equal(baseline, tt.Image().Pix) {
		t.Fatal("normal wheel scroll stopped working after non-finite scroll events")
	}
}

func TestActivityTerrainUnavailableMidWaveSettlesImmediately(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ancestor bool
		disabled bool
		loading  bool
		errText  string
	}{
		{"option disabled", false, true, false, ""},
		{"ancestor disabled", true, false, false, ""},
		{"loading", false, false, true, ""},
		{"error", false, false, false, "Refresh failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := terrainFixture(t)
			active := false
			tt := ui.NewTester(func(c *ui.Context) {
				o := terrain.ActivityTerrainOptions{Label: "Activity"}
				if active {
					o.Disabled = tc.disabled
					o.Loading = tc.loading
					o.Error = tc.errText
				}
				ui.Column(c).Fill().Disabled(active && tc.ancestor).Children(func() {
					terrain.ActivityTerrain(c, s, o)
				})
			}, 720, 520)
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected active mount wave before making terrain unavailable")
			}
			active = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("terrain (%s) kept scheduling frames while unavailable", tc.name)
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("terrain (%s) continued animating while unavailable", tc.name)
			}
		})
	}
}
