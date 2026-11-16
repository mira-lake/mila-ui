package working_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestParticleSphereLightAcrossTurns(t *testing.T) {
	for _, size := range []int{28, 144} {
		for _, phase := range []working.WorkingOrbPhase{working.OrbWorking, working.OrbThinking} {
			t.Run(fmt.Sprintf("%d/phase-%d", size, phase), func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					working.ParticleOrb(c, working.ParticleOrbOptions{Size: float32(size), Phase: phase, Active: true})
				}, size, size)
				speed := 2.8
				if phase == working.OrbThinking {
					speed = 1.6
				}
				speed *= 1 - .7*math.Min(math.Max(float64(size-28)/116, 0), 1)
				start := tt.Now()
				// Exercise both a geometric turn and the light/geometry common
				// period using the real public painter, not a ring surrogate.
				for _, angle := range []float64{2 * math.Pi, 10 * math.Pi} {
					turn := start.Add(time.Duration((angle - .35) / speed * float64(time.Second)))
					tt.Advance(turn.Add(-time.Microsecond).Sub(tt.Now()))
					tt.Frame()
					before := append([]byte(nil), tt.Image().Pix...)
					tt.Advance(2 * time.Microsecond)
					tt.Frame()
					delta := 0
					for i, v := range tt.Image().Pix {
						delta = max(delta, int(v)-int(before[i]), int(before[i])-int(v))
					}
					if delta > 2 {
						t.Errorf("sphere light jumped across angle %.6f: max channel delta=%d, want <=2", angle, delta)
					}
				}
			})
		}
	}
}

func TestParticleSphereKeyedMountsAndDensityChanges(t *testing.T) {
	order := []string{"moving", "resting"}
	size := float32(71)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Children(func() {
			for _, id := range order {
				c.Key(id)
				phase := working.OrbWorking
				if id == "resting" {
					phase = working.OrbResting
				}
				working.ParticleOrb(c, working.ParticleOrbOptions{Size: size, Phase: phase, Active: true})
			}
		})
	}, 144, 72)
	capture := func(slot int) []byte {
		return encodeSubImage(t, tt.Image(), ui.Rect{X: float32(slot) * size, W: size, H: size})
	}
	initial := capture(0)
	still := capture(1)
	tt.Advance(600 * time.Millisecond)
	// Flush the current instant before comparing against a forced rebuild.
	tt.Frame()
	moving := capture(0)
	if bytes.Equal(initial, moving) || !bytes.Equal(still, capture(1)) {
		t.Fatal("independent spheres did not keep separate motion")
	}
	order = []string{"resting", "moving"}
	tt.Frame()
	if !bytes.Equal(still, capture(0)) || !bytes.Equal(moving, capture(1)) {
		t.Fatal("keyed reorder reset or exchanged sphere poses")
	}
	// Crossing the immutable point-set threshold must not replace numeric state.
	size = 72
	tt.Frame()
	size = 71
	tt.Frame()
	if !bytes.Equal(still, capture(0)) || !bytes.Equal(moving, capture(1)) {
		t.Fatal("density change reset a sphere pose or modified shared points")
	}
	order = []string{"resting"}
	tt.Frame()
	tt.Advance(time.Second)
	if !bytes.Equal(still, capture(0)) || tt.FramePending() {
		t.Fatal("removed moving sphere retained a frame request or affected its sibling")
	}
	order = []string{"moving", "resting"}
	tt.Frame()
	if !bytes.Equal(initial, capture(0)) || !bytes.Equal(still, capture(1)) {
		t.Fatal("remount reused removed state or mutated shared point data")
	}
}

func TestParticleSphereSchedulingAndLongHiddenResume(t *testing.T) {
	for _, reason := range []string{"resting", "paused", "inactive", "instance-reduced", "system-reduced", "denied", "hidden", "window-hidden"} {
		t.Run(reason, func(t *testing.T) {
			o := working.ParticleOrbOptions{Size: 144, Active: true}
			hidden, builds := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Hidden(hidden).Children(func() { working.ParticleOrb(c, o) })
			}, 144, 144)
			before := append([]byte(nil), tt.Image().Pix...)
			count := builds
			tt.Advance(600 * time.Millisecond)
			if bytes.Equal(before, tt.Image().Pix) || builds != count {
				t.Fatal("active sphere failed paint-only motion")
			}
			// Window visibility changes force a frame; synchronize the held image.
			tt.Frame()
			held := append([]byte(nil), tt.Image().Pix...)
			switch reason {
			case "resting":
				o.Phase = working.OrbResting
			case "paused":
				o.Phase = working.OrbPaused
			case "inactive":
				tt.SetWindowActive(false)
			case "instance-reduced":
				o.ReduceMotion = true
			case "system-reduced":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "denied":
				o.Active = false
			case "hidden":
				hidden = true
			case "window-hidden":
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			tt.Advance(350 * time.Millisecond)
			stopped := append([]byte(nil), tt.Image().Pix...)
			count = builds
			tt.Advance(time.Second)
			if !bytes.Equal(stopped, tt.Image().Pix) || builds != count || tt.FramePending() {
				t.Fatal("quiet/hidden sphere did not stop requesting frames")
			}
			if reason == "hidden" || reason == "window-hidden" {
				hidden = false
				tt.SetWindowHidden(false)
				tt.Frame()
				if !bytes.Equal(held, tt.Image().Pix) {
					t.Fatal("long hidden interval changed retained sphere pose/light")
				}
			}
		})
	}
}
