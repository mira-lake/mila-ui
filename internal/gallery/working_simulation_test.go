package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestWorkingSimulationUpdatesOriginalDetailAndResumesWithoutCatchup(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	builds := 0
	tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 1000)
	d := &s.WorkingBars.Forms[5]
	if !d.Live || d.Tick != 0 {
		t.Fatal("live readings did not start at the seed")
	}
	source := s.workingBarSections(5).resolveCode()
	ref := d.fixture.Ref
	mustClick(t, tt, "详情")
	tt.Advance(3200 * time.Millisecond)
	if d.Tick != 3 || !tt.HasText("1m 27s") || !tt.HasText("24,929 Token") || d.fixture.Ref != ref {
		t.Fatalf("original detail did not receive live readings: tick=%d", d.Tick)
	}
	if s.workingBarSections(5).resolveCode() != source || source != compiledExample("Working-02") {
		t.Fatal("clock tick rewrote compiled usage source")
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
	if s.WorkingBars.Previews[5].Tick != 0 {
		t.Fatal("directory preview shared the live clock")
	}
}

func TestWorkingSimulationStateModuleAndDisposal(t *testing.T) {
	s := New()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	tt := newGalleryTester(t, s.View, 1280, 1000)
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
	s.RestoreBrowserLocation("#components/module/working-state")
	tt.Frame()
	revealWorkingSection(t, tt, "Working-02")
	tt.Advance(2 * time.Second)
	if s.WorkingBars.Modules[5].Tick != 2 || d.Tick != 1 {
		t.Fatal("module clocks and retained detail clocks were not isolated")
	}
	s.Close()
	tt.Advance(3 * time.Second)
	if s.WorkingBars.Modules[5].Tick != 2 {
		t.Fatal("closed gallery kept mutating demo state")
	}
}

func TestWorkingSimulationKeepsSourceCacheIndependentOfReadings(t *testing.T) {
	s := New()
	defer s.Close()
	d := &s.WorkingBars.Forms[5]
	source := s.workingBarSections(5).resolveCode()
	if n := testing.AllocsPerRun(30, func() { d.Tick++; _ = compiledExample("Working-02") }); n != 0 {
		t.Fatalf("compiled example lookup allocated: %v allocations", n)
	}
	if s.workingBarSections(5).resolveCode() != source {
		t.Fatal("source changed with live values")
	}
}

func TestWorkingOrbPhaseControlsKeepOriginalReadings(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-02")
	d := &s.WorkingBars.ensure().Forms[5]
	d.Activity = "working-orb"
	tt := newGalleryTester(t, s.View, 1280, 1000)
	clickPhase := func(label string) {
		t.Helper()
		button, ok := tt.AccessByRole(ui.RoleButton, workCopy("zh-Hans", label))
		if !ok {
			t.Fatalf("missing phase control %s", label)
		}
		tt.ClickAt(button.Bounds.Center())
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
	if d.Tick != 3 || d.fixture.Ref != ref || !tt.HasText("1m 27s") {
		t.Fatal("orb resume lost the original readings or open detail")
	}
	if d.options(5, "zh-Hans").OrbPhase != working.OrbWorking {
		t.Fatal("live orb phase did not follow phase selection")
	}
	tt.Key(0, ui.KeyEscape)
	clickPhase("Completed")
	if d.Mode != 3 || d.options(5, "zh-Hans").OrbPhase != working.OrbResting {
		t.Fatal("completed phase lost its resting material")
	}
}

func TestParticleGalleryPhaseAndObservationOwnership(t *testing.T) {
	for _, index := range []int{9, 10, 11, 12} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + codeForKeyForTest(workingIDs[index]))
		tt := newGalleryTester(t, s.View, 1280, 1000)
		button, ok := tt.AccessByRole(ui.RoleButton, workCopy("zh-Hans", "Thinking"))
		if !ok {
			t.Fatal("missing particle phase control")
		}
		tt.ClickAt(button.Bounds.Center())
		d := &s.WorkingBars.Forms[index]
		if d.Mode != 1 || d.options(index, "zh-Hans").OrbPhase != working.OrbThinking {
			t.Fatal("particle phase did not switch to thinking")
		}
		tt.Advance(time.Second)
		if workingHasReadings(index) {
			if d.Tick != 1 {
				t.Fatal("compact thinking state stopped host readings")
			}
			mustClick(t, tt, "详情")
			if !tt.HasText("1m 25s") {
				t.Fatal("particle bar lost original readings")
			}
		} else if d.Tick != 0 || s.WorkingBars.Forms[9].Tick != 0 {
			t.Fatal("large orb started an unrelated observation clock")
		}
		tt.Close()
		s.Close()
	}
}

func TestParticleSphereStatesKeepExecutionAndDecorationSeparate(t *testing.T) {
	for _, index := range []int{9, 10} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + codeForKeyForTest(workingIDs[index]))
		tt := newGalleryTester(t, s.View, 1280, 1000)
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
		tt.Close()
		s.Close()
	}
}

func TestWorkingSimulationFollowsVisibleSlot(t *testing.T) {
	family := new(workingBarFamily).ensure()
	demo := &family.Forms[5]
	scroll := ui.NewScrollState()
	mounted, hidden := ui.NewSignal(true), ui.NewSignal(false)
	tt := newGalleryTester(t, func() {
		ui.ScrollView().Scrollbars(false).Style(style.Width(style.Fill), style.Height(100)).TrackScroll(scroll).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Hidden(hidden).Style(style.Width(style.Fill)).Children(func() {
					bar := renderWorkingBar(5, demo)
					demo.bindSimulation(bar, mounted.Peek)
				})
			})
			ui.Column().Style(style.Height(300), style.NoShrink(true))
		})
	}, 820, 140, ui.TesterOptions{ReduceMotion: true})
	tt.Frame()
	if tt.Timers() != 1 {
		t.Fatalf("visible bar scheduled %d deadlines", tt.Timers())
	}
	mustClick(t, tt, "详情")
	tt.Advance(3200 * time.Millisecond)
	if demo.Tick != 3 || !tt.HasText("24,929 Token") || !tt.HasText("1m 27s") {
		t.Fatalf("open details lost observations at tick %d", demo.Tick)
	}
	tt.Key(0, ui.KeyEscape)
	for _, phase := range []struct {
		name         string
		stop, resume func()
	}{
		{"clipped", func() { scroll.ScrollTo(0, 80) }, func() { scroll.ScrollTo(0, 0) }},
		{"hidden", func() { hidden.Set(true) }, func() { hidden.Set(false) }},
		{"background", func() { tt.SetWindowActive(false) }, func() { tt.SetWindowActive(true) }},
		{"minimized", func() { tt.SetWindowHidden(true) }, func() { tt.SetWindowHidden(false) }},
		{"unmounted", func() { mounted.Set(false) }, func() { mounted.Set(true) }},
	} {
		tick := demo.Tick
		phase.stop()
		tt.Frame()
		if tt.Timers() != 0 {
			t.Fatalf("%s retained %d deadlines", phase.name, tt.Timers())
		}
		tt.Advance(5 * time.Second)
		if demo.Tick != tick || workingFramesPending(tt) {
			t.Fatalf("%s continued updating", phase.name)
		}
		phase.resume()
		tt.Frame()
		tt.Advance(800 * time.Millisecond)
		if demo.Tick != tick || tt.Timers() != 1 {
			t.Fatalf("resume from %s lost the full-second delay", phase.name)
		}
		tt.Advance(200 * time.Millisecond)
		if demo.Tick != tick+1 || tt.Timers() != 1 {
			t.Fatalf("resume from %s did not advance once", phase.name)
		}
	}
}

func TestWorkingSimulationDeadlinesAndSettings(t *testing.T) {
	family := new(workingBarFamily).ensure()
	d := &family.Forms[5]
	builds := 0
	tt := newGalleryTester(t, func() {
		builds++
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			bar := renderWorkingBar(5, d)
			d.bindSimulation(bar, bar.Valid)
			d.settings(5)
		})
	}, 820, 900, ui.TesterOptions{ReduceMotion: true})
	tt.Frame()
	click := func(key string) {
		t.Helper()
		mustClick(t, tt, workCopy("zh-Hans", key))
	}
	tt.Advance(550 * time.Millisecond)
	click("ReduceMotion")
	if !d.Reduced {
		t.Fatal("live demo lost the local motion choice")
	}
	before := builds
	tt.Advance(450 * time.Millisecond)
	if d.Tick != 1 || builds != before || !tt.HasText("1m 25s") {
		t.Fatal("motion choice reset the clock or a tick rebuilt the example")
	}
	click("DataSettings")
	tt.Frame()
	click("UnknownMetrics")
	click("AllMetrics")
	click("UpdateReadings")
	opts := d.options(5, "zh-Hans")
	if !d.Unknown || !d.All || !d.Updated || len(opts.IDs) == 0 || opts.Snapshot.Metrics[4].Known {
		t.Fatal("advanced settings did not update live readings")
	}
	click("ResetReadings")
	if d.Tick != 0 || d.Updated || !tt.HasText("1m 24s") {
		t.Fatal("reset lost the seed")
	}
	tt.Advance(880 * time.Millisecond)
	if d.Tick != 0 {
		t.Fatal("the previous deadline fired after reset")
	}
	tt.Advance(130 * time.Millisecond)
	if d.Tick != 1 {
		t.Fatal("reset failed to restart the clock")
	}
	for _, pair := range [][2]string{{"Disconnected", "Connected"}, {"AutoUpdate", "AutoUpdate"}, {"Waiting", "Thinking"}, {"Completed", "BeginRound"}, {"Empty", "Running"}} {
		click(pair[0])
		tick := d.Tick
		if tt.Timers() != 0 {
			t.Fatalf("%s retained %d deadlines", pair[0], tt.Timers())
		}
		tt.Advance(3 * time.Second)
		if d.Tick != tick {
			t.Fatalf("%s advanced observations", pair[0])
		}
		click(pair[1])
		if pair[0] == "Completed" || pair[0] == "Empty" {
			tick = 0
		}
		tt.Advance(time.Second)
		if d.Tick != tick+1 || tt.Timers() != 1 {
			t.Fatalf("%s resumed at tick %d with %d timers", pair[1], d.Tick, tt.Timers())
		}
	}
}

func TestWorkingSimulationIndependentClocksAndClose(t *testing.T) {
	f := new(workingBarFamily).ensure()
	form, module, preview := &f.Forms[5], &f.Modules[5], &f.Previews[5]
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(style.Fill)).Children(func() {
			for _, d := range []*workingBarDemo{form, module, preview} {
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					bar := renderWorkingBar(5, d)
					if d != preview {
						d.bindSimulation(bar, bar.Valid)
					}
				})
			}
		})
	}, 820, 180, ui.TesterOptions{ReduceMotion: true})
	tt.Advance(1200 * time.Millisecond)
	if form.Tick != 1 || module.Tick != 1 || preview.Tick != 0 || tt.Timers() != 2 {
		t.Fatal("live stages did not own separate deadlines")
	}
	form.setMode(2)
	tt.Advance(1500 * time.Millisecond)
	if form.Tick != 1 || module.Tick != 2 || preview.Tick != 0 || tt.Timers() != 1 {
		t.Fatal("pausing the form affected another clock")
	}
	form.setMode(0)
	tt.Advance(500 * time.Millisecond)
	if form.Tick != 1 || module.Tick != 3 || tt.Timers() != 2 {
		t.Fatal("resuming the form replaced the module deadline")
	}
	f.close()
	f.close()
	if tt.Timers() != 0 {
		t.Fatalf("close retained %d deadlines before unmount", tt.Timers())
	}
	tt.Advance(3 * time.Second)
	if form.Tick != 1 || module.Tick != 3 || preview.Tick != 0 || !form.Live || !module.Live || workingFramesPending(tt) {
		t.Fatal("close changed readings, settings or left a live clock")
	}
}
