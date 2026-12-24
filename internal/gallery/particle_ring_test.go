package gallery

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestActivityIndicatorStageTitles(t *testing.T) {
	s := New()
	defer s.Close()
	s.locale = "en"
	for _, code := range []string{"ActivityIndicator-01", "ActivityIndicator-02"} {
		entry, _ := LookupCatalogCode(code)
		if got := entry.sections(s).Stages[0].Title; got != "Activity indicator" {
			t.Errorf("%s stage title = %q", code, got)
		}
	}
}

func TestParticleRingCallersSeparateReadyDriftFromQuietExecution(t *testing.T) {
	for _, sample := range []struct {
		code, label string
		index       int
		drift       bool
	}{{"ActivityIndicator-02", "Resting", 12, true}, {"Working-10", "Waiting", 11, false}} {
		t.Run(sample.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + sample.code)
			builds := 0
			tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 1000, ui.TesterOptions{Preferences: ui.Preferences{AlwaysShowScrollbars: true}})
			mustClick(t, tt, workCopy("zh-Hans", sample.label))
			tt.Advance(400 * time.Millisecond)
			d := &s.WorkingBars.Forms[sample.index]
			if d.Mode != 2 || d.options(sample.index, "zh-Hans").OrbPhase != working.OrbResting {
				t.Fatal("ring caller lost the selected resting material")
			}
			if detail := s.workingBarSections(sample.index); detail.BuildCode != nil || detail.resolveCode() != compiledExample(sample.code) {
				t.Fatalf("%s expected static compiled example, dynamic=%v", sample.code, detail.BuildCode != nil)
			}
			before, count, tick := append([]byte(nil), tt.Image().Pix...), builds, d.Tick
			tt.Advance(time.Second)
			if changed := !bytes.Equal(before, tt.Image().Pix); changed != sample.drift {
				t.Fatalf("Ready drift=%v, got changed=%v", sample.drift, changed)
			}
			if builds != count || d.Tick != tick {
				t.Fatal("decorative ring changed host builds or observation readings")
			}
			mustClick(t, tt, workCopy("zh-Hans", "ReduceMotion"))
			if !d.Reduced {
				t.Fatal("motion setting did not reach the ring")
			}
			// Let the settings checkbox spring settle before verifying the reduced-motion ring stays static.
			tt.Advance(time.Second)
			before, count = append(before[:0], tt.Image().Pix...), builds
			tt.Advance(time.Second)
			if !bytes.Equal(before, tt.Image().Pix) || builds != count || workingFramesPending(tt) {
				t.Fatal("reduced-motion ring caller did not settle")
			}
		})
	}
}

func TestParticleRingWorking10SettlesAfterEndingAndStartsNewRound(t *testing.T) {
	const index = 11
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/Working-10")
	builds := 0
	tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 1000)
	d := &s.WorkingBars.Forms[index]

	for _, label := range []string{"Completed", "Stopped"} {
		tt.Advance(400 * time.Millisecond)
		ref := d.fixture.Ref
		if label == "Completed" {
			mustClick(t, tt, workCopy("zh-Hans", label))
		} else {
			// This form offers a completion button. Supply an explicit stop
			// through the same observation path to exercise the other ending.
			d.setMode(4)
			tt.Frame()
		}
		wantExec := working.ExecutionCompleted
		if label == "Stopped" {
			wantExec = working.ExecutionStopped
		}
		if d.fixture.Ref != ref || !d.fixture.Terminal || d.options(index, "zh-Hans").Execution != wantExec {
			t.Fatalf("%s did not present the original round's terminal observation", label)
		}
		tt.Advance(time.Second)
		before, count := append([]byte(nil), tt.Image().Pix...), builds
		tt.Advance(time.Second)
		if workingFramesPending(tt) || builds != count || d.Tick != 0 || !bytes.Equal(before, tt.Image().Pix) {
			t.Fatalf("%s left the Working-10 form animating", label)
		}
		mustClick(t, tt, workCopy("zh-Hans", "Running"))
		if d.fixture.Terminal || d.fixture.Ref == ref || d.Tick != 0 {
			t.Fatalf("%s leaked into the next round", label)
		}
	}
}
