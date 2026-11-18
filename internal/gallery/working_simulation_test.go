package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestWorkingSimulationUpdatesOriginalDetailAndResumesWithoutCatchup(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1000)
	d := &s.WorkingBars.Forms[4]
	if !d.Live || d.Tick != 0 {
		t.Fatal("live readings did not start at the seed")
	}
	source := d.source(4, "zh-Hans")
	ref := d.fixture.Ref
	mustClick(t, tt, "详情")
	tt.Advance(3200 * time.Millisecond)
	if d.Tick != 3 || !tt.HasText("87.000 s") || !tt.HasText("24,925 Token") || d.fixture.Ref != ref {
		t.Fatalf("original detail did not receive live readings: tick=%d", d.Tick)
	}
	if d.source(4, "zh-Hans") != source {
		t.Fatal("clock tick rewrote usage source")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, workCopy("zh-Hans", "AutoUpdate"))
	tick := d.Tick
	tt.Advance(2100 * time.Millisecond)
	before := builds
	tt.Advance(2 * time.Second)
	if d.Tick != tick || builds != before {
		t.Fatal("frozen simulation continued rebuilding")
	}
	mustClick(t, tt, workCopy("zh-Hans", "AutoUpdate"))
	tt.Advance(time.Second)
	if d.Tick != tick+1 {
		t.Fatal("resume caught up frozen time instead of continuing")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(time.Second)
	if d.Tick != tick+2 {
		t.Fatal("reduced motion froze measurement updates")
	}
	tt.SetWindowActive(false)
	tt.Advance(5 * time.Second)
	if d.Tick != tick+2 {
		t.Fatal("inactive window kept the simulation running")
	}
	tt.SetWindowActive(true)
	tt.Advance(time.Second)
	if d.Tick != tick+3 {
		t.Fatal("window resume caught up inactive time")
	}
	tick = d.Tick
	tt.SetWindowHidden(true)
	tt.Advance(5 * time.Second)
	if d.Tick != tick {
		t.Fatal("hidden window kept the simulation running")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if d.Tick != tick+1 {
		t.Fatal("window resume caught up hidden time")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tick = d.Tick
	tt.Advance(5 * time.Second)
	if d.Tick != tick {
		t.Fatal("hidden retained detail advanced")
	}
	s.RestoreBrowserLocation("#components/Working-02")
	tt.Frame()
	tt.Advance(time.Second)
	if d.Tick != tick+1 {
		t.Fatal("return lost the original simulation or caught up hidden time")
	}
	mustClick(t, tt, workCopy("zh-Hans", "DataSettings"))
	mustClick(t, tt, workCopy("zh-Hans", "ResetReadings"))
	if d.Tick != 0 || d.Updated {
		t.Fatal("reset did not restore the seed")
	}
	if s.WorkingBars.Previews[4].Tick != 0 {
		t.Fatal("directory preview shared the live clock")
	}
}

func TestWorkingSimulationStateModuleAndDisposal(t *testing.T) {
	s := New()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-01")
	tt := ui.NewTester(s.View, 1280, 1000)
	d := &s.WorkingBars.Forms[5]
	tt.Advance(2 * time.Second)
	if d.Tick != 2 {
		t.Fatal("state example did not simulate")
	}
	for _, label := range []string{"Waiting", "Completed", "Empty"} {
		mustClick(t, tt, workCopy("zh-Hans", label))
		tick := d.Tick
		tt.Advance(2 * time.Second)
		if d.Tick != tick {
			t.Fatalf("%s advanced readings", label)
		}
	}
	mustClick(t, tt, workCopy("zh-Hans", "Running"))
	tt.Advance(time.Second)
	if d.Tick != 1 {
		t.Fatal("state resume did not continue the original clock")
	}
	s.RestoreBrowserLocation("#components/module/working-bar")
	tt.Frame()
	tt.Advance(2 * time.Second)
	if s.WorkingBars.Modules[4].Tick != 2 || s.WorkingBars.Modules[5].Tick != 2 || d.Tick != 1 {
		t.Fatal("module clocks and retained detail clocks were not isolated")
	}
	s.Close()
	tt.Advance(3 * time.Second)
	if s.WorkingBars.Modules[4].Tick != 2 {
		t.Fatal("closed gallery kept mutating demo state")
	}
}

func TestWorkingSimulationKeepsSourceCacheIndependentOfReadings(t *testing.T) {
	d := workingBarDemo{Live: true}
	source := d.source(4, "zh-Hans")
	if n := testing.AllocsPerRun(30, func() { d.Tick++; d.source(4, "zh-Hans") }); n != 0 {
		t.Fatalf("clock tick invalidated cached usage: %v allocations", n)
	}
	if d.source(4, "zh-Hans") != source {
		t.Fatal("source changed with live values")
	}
}

func TestWorkingOrbPhaseControlsKeepOriginalReadings(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	tt := ui.NewTester(s.View, 1280, 1000)
	d := &s.WorkingBars.Forms[4]
	d.Activity = "working-orb"
	tt.Frame()
	clickPhase := func(label string) {
		t.Helper()
		button, ok := tt.AccessByRole(ui.RoleButton, workCopy("zh-Hans", label))
		if !ok {
			t.Fatalf("missing phase control %s", label)
		}
		tt.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
	}
	tt.Advance(time.Second)
	clickPhase("Thinking")
	tt.Advance(time.Second)
	if d.Mode != 1 || d.Tick != 2 {
		t.Fatal("thinking phase stopped the observation clock")
	}
	clickPhase("Waiting")
	tt.Advance(3 * time.Second)
	if d.Mode != 2 || d.Tick != 2 {
		t.Fatal("paused phase continued the observation clock")
	}
	clickPhase("Running")
	mustClick(t, tt, "详情")
	ref := d.fixture.Ref
	tt.Advance(time.Second)
	if d.Tick != 3 || d.fixture.Ref != ref || !tt.HasText("87.000 s") {
		t.Fatal("orb resume lost the original readings or open detail")
	}
	if !strings.Contains(d.source(4, "zh-Hans"), "OrbPhase: working.OrbWorking") {
		t.Fatal("usage did not follow phase selection")
	}
	tt.Key(0, ui.KeyEscape)
	clickPhase("Completed")
	if d.Mode != 3 || !strings.Contains(d.source(4, "zh-Hans"), "OrbPhase: working.OrbResting") {
		t.Fatal("completed phase lost its resting material")
	}
}

func TestParticleGalleryPhaseAndObservationOwnership(t *testing.T) {
	for _, index := range []int{9, 10, 11, 12} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + workingIDs[index])
		tt := ui.NewTester(s.View, 1280, 1000)
		button, ok := tt.AccessByRole(ui.RoleButton, workCopy("zh-Hans", "Thinking"))
		if !ok {
			t.Fatal("missing particle phase control")
		}
		tt.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
		d := &s.WorkingBars.Forms[index]
		if d.Mode != 1 || !strings.Contains(d.source(index, "zh-Hans"), "working.OrbThinking") {
			t.Fatal("particle phase and usage diverged")
		}
		tt.Advance(time.Second)
		if workingHasReadings(index) {
			if d.Tick != 1 {
				t.Fatal("compact thinking state stopped host readings")
			}
			mustClick(t, tt, "详情")
			if !tt.HasText("85.000 s") {
				t.Fatal("particle bar lost original readings")
			}
		} else if d.Tick != 0 || s.WorkingBars.Forms[9].Tick != 0 {
			t.Fatal("large orb started an unrelated observation clock")
		}
		s.Close()
	}
}

func TestParticleSphereStatesKeepExecutionAndDecorationSeparate(t *testing.T) {
	for _, index := range []int{9, 10} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + workingIDs[index])
		tt := ui.NewTester(s.View, 1280, 1000)
		d := &s.WorkingBars.Forms[index]
		labels := []string{"Thinking", "Waiting", "Completed", "Running"}
		if index == 10 {
			labels = []string{"Thinking", "Resting", "Running"}
		}
		for _, label := range labels {
			mustClick(t, tt, workCopy("zh-Hans", label))
			o := d.options(index, "zh-Hans")
			if !o.AnimateActivity {
				t.Fatal("logical state incorrectly disabled animation permission")
			}
			if label == "Waiting" && o.Snapshot.Terminal {
				t.Fatal("waiting manufactured a terminal observation")
			}
			if label == "Completed" && !o.Snapshot.Terminal {
				t.Fatal("completed demo lost its authoritative ending")
			}
			tick := d.Tick
			tt.Advance(time.Second)
			if (label == "Waiting" || label == "Completed" || label == "Resting") && d.Tick != tick {
				t.Fatal("quiet state advanced readings")
			}
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, workCopy("zh-Hans", "Paused")); ok {
			t.Fatal("default states offered a fabricated resumable pause")
		}
		s.Close()
	}
}
