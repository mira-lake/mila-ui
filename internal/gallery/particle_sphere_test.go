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
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(true))
				renderWorkingBar(c, index, &d)
			}, 320, 220)
			snapshot := d.fixture
			before := append([]byte(nil), tt.Image().Pix...)
			count := builds
			tt.Advance(500 * time.Millisecond)
			if bytes.Equal(before, tt.Image().Pix) || builds != count {
				t.Fatal("actual sphere caller failed paint-only motion")
			}
			speed := 2.8
			usage := "working.ActivityParticles"
			if index == 10 {
				speed *= .3
				usage = "working.ParticleOrb"
			}
			if !strings.Contains(d.source(index, "zh-Hans"), usage) {
				t.Fatal("caller usage lost its sphere entrypoint")
			}
			turn := time.Duration((2*math.Pi-.35)/speed*float64(time.Second)) - 500*time.Millisecond
			tt.Advance(turn - time.Microsecond)
			tt.Frame()
			before = append(before[:0], tt.Image().Pix...)
			tt.Advance(2 * time.Microsecond)
			tt.Frame()
			delta := 0
			for i, v := range tt.Image().Pix {
				delta = max(delta, int(v)-int(before[i]), int(before[i])-int(v))
			}
			if delta > 2 {
				t.Fatalf("actual sphere caller light jumped at turn: max channel delta=%d", delta)
			}
			if d.Tick != 0 || !reflect.DeepEqual(snapshot, d.fixture) {
				t.Fatal("decorative sphere advanced host observations")
			}
			d.Mode = 2 // Waiting in Working-09; Resting in ActivityIndicator-01.
			tt.Frame()
			tt.Advance(350 * time.Millisecond)
			before = append(before[:0], tt.Image().Pix...)
			count = builds
			tt.Advance(time.Second)
			if !bytes.Equal(before, tt.Image().Pix) || builds != count || tt.FramePending() {
				t.Fatal("quiet sphere caller kept painting or rebuilding")
			}
			if d.fixture.Terminal || d.Tick != 0 {
				t.Fatal("quiet sphere manufactured an ending or reading")
			}
			d.Mode, d.Reduced = 0, true
			tt.Frame()
			status := d.options(index, "zh-Hans").Status
			if !tt.HasText(status) {
				t.Fatalf("reduced motion lost truthful status %q", status)
			}
			before = append(before[:0], tt.Image().Pix...)
			tt.Advance(time.Second)
			if !bytes.Equal(before, tt.Image().Pix) || tt.FramePending() {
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
			tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1000)
			d := &s.WorkingBars.Forms[route.index]
			assertQuiet := func(label string) {
				t.Helper()
				tt.Advance(time.Second)
				before, count := append([]byte(nil), tt.Image().Pix...), builds
				tt.Advance(time.Second)
				if tt.FramePending() || builds != count || d.Tick != 0 || !bytes.Equal(before, tt.Image().Pix) {
					t.Fatalf("%s did not settle", label)
				}
			}
			assertRunning := func() {
				t.Helper()
				// Let the host's status transition and input feedback settle.
				tt.Advance(450 * time.Millisecond)
				before, count := append([]byte(nil), tt.Image().Pix...), builds
				tt.Advance(500 * time.Millisecond)
				if !tt.FramePending() || builds != count || d.Tick != 0 || bytes.Equal(before, tt.Image().Pix) {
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
