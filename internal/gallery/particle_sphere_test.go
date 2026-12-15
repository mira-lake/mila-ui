package gallery

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestParticleSphereCallersKeepContinuousLightAndQuietState(t *testing.T) {
	for _, index := range []int{9, 10} {
		t.Run(workingIDs[index], func(t *testing.T) {
			d := workingBarDemo{}
			builds := 0
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				builds++
				c.SetTheme(theme.Theme(true))
				renderWorkingBar(index, &d)
			}, 320, 220)
			snapshot := d.fixture
			before := append([]byte(nil), tt.Image().Pix...)
			count, stats := builds, tt.Stats()
			tt.Advance(500 * time.Millisecond)
			after := tt.Stats()
			if bytes.Equal(before, tt.Image().Pix) || builds != count || after.Made != stats.Made || after.Measured != stats.Measured || after.Arranged != stats.Arranged {
				t.Fatal("actual sphere caller failed paint-only motion")
			}
			speed := 2.8
			usage := "working.ActivityParticles"
			if index == 10 {
				speed *= .3
				usage = "working.ParticleOrb"
			}
			if !strings.Contains(compiledExample(workingFormCodes[index]), usage) {
				t.Fatal("caller usage lost its sphere entrypoint")
			}
			turn := time.Duration((2*math.Pi - .35) / speed * float64(time.Second))
			// Advance and SetScale each finish with a 16 ms frame. Use paired
			// clocks to force full paints only two microseconds apart.
			sample := func(offset time.Duration) []byte {
				var demo workingBarDemo
				window := newGalleryTester(t, func() {
					ui.Current().SetTheme(theme.Theme(true))
					renderWorkingBar(index, &demo)
				}, 320, 220)
				window.Advance(turn + offset - 32*time.Millisecond)
				window.SetScale(1)
				return window.Image().Pix
			}
			left, right := sample(-time.Microsecond), sample(time.Microsecond)
			delta := 0
			for i, v := range right {
				delta = max(delta, int(v)-int(left[i]), int(left[i])-int(v))
			}
			if delta > 2 {
				t.Fatalf("actual sphere caller light jumped at turn: max channel delta=%d", delta)
			}
			if d.Tick != 0 || !reflect.DeepEqual(snapshot, d.fixture) {
				t.Fatal("decorative sphere advanced host observations")
			}
			d.setMode(2) // Waiting in Working-09; Resting in ActivityIndicator-01.
			tt.Frame()
			tt.Advance(350 * time.Millisecond)
			before = append(before[:0], tt.Image().Pix...)
			count = builds
			tt.Advance(time.Second)
			if !bytes.Equal(before, tt.Image().Pix) || builds != count || workingFramesPending(tt) {
				t.Fatal("quiet sphere caller kept painting or rebuilding")
			}
			if d.fixture.Terminal || d.Tick != 0 {
				t.Fatal("quiet sphere manufactured an ending or reading")
			}
			d.Reduced = true
			d.setMode(0)
			tt.Frame()
			status := d.options(index, "zh-Hans").Status
			if !tt.HasText(status) {
				t.Fatalf("reduced motion lost truthful status %q", status)
			}
			before = append(before[:0], tt.Image().Pix...)
			tt.Advance(time.Second)
			if !bytes.Equal(before, tt.Image().Pix) || workingFramesPending(tt) {
				t.Fatalf("reduced motion did not settle caller %d", index)
			}
		})
	}
}

func TestParticleSphereRoutesSettleAndResumeAfterQuietObservations(t *testing.T) {
	for _, route := range []struct {
		code  string
		index int
		quiet []string
	}{
		{"Working-09", 9, []string{"Waiting", "Completed", "Stopped"}},
		{"ActivityIndicator-01", 10, []string{"Resting"}},
	} {
		t.Run(route.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + route.code)
			builds := 0
			tt := newGalleryTester(t, func() { builds++; s.View() }, 1280, 1000)
			d := &s.WorkingBars.Forms[route.index]
			assertQuiet := func(label string) {
				t.Helper()
				tt.Advance(time.Second)
				before, count := append([]byte(nil), tt.Image().Pix...), builds
				tt.Advance(time.Second)
				if workingFramesPending(tt) || builds != count || d.Tick != 0 || !bytes.Equal(before, tt.Image().Pix) {
					t.Fatalf("%s did not settle", label)
				}
			}
			assertRunning := func() {
				t.Helper()
				// Let the host's status transition and input feedback settle.
				tt.Advance(450 * time.Millisecond)
				before, count := append([]byte(nil), tt.Image().Pix...), builds
				tt.Advance(500 * time.Millisecond)
				if !workingFramesPending(tt) || builds != count || d.Tick != 0 || bytes.Equal(before, tt.Image().Pix) {
					t.Fatal("Running did not sustain paint-only motion")
				}
			}
			assertRunning()
			for _, label := range route.quiet {
				ref := d.fixture.Ref
				if label == "Stopped" {
					// Supply the stopped observation through the host's phase path.
					d.setMode(4)
					tt.Frame()
				} else {
					mustClick(t, tt, workCopy("zh-Hans", label))
				}
				terminal := label == "Completed" || label == "Stopped"
				if d.fixture.Ref != ref || d.fixture.Terminal != terminal {
					t.Fatalf("%s rewrote the current round's identity or terminal state", label)
				}
				assertQuiet(label)
				mustClick(t, tt, workCopy("zh-Hans", "Running"))
				if d.fixture.Terminal || (d.fixture.Ref != ref) != terminal {
					t.Fatalf("Running after %s did not adopt the expected round", label)
				}
				assertRunning()
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			assertQuiet("reduced motion")
			tt.SetPreferences(ui.Preferences{})
			assertRunning()
		})
	}
}
