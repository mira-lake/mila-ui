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

func TestParticleSphereFitsLayoutAtDeviceScale(t *testing.T) {
	for _, bounds := range []struct{ width, height int }{{1, 1}, {4, 4}, {640, 8}, {8, 640}} {
		t.Run(fmt.Sprintf("%dx%d", bounds.width, bounds.height), func(t *testing.T) {
			const padding, scale = 16, 3
			render := func(width, height int) *ui.Tester {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Padding(padding).Children(func() {
						working.ParticleOrb(c, working.ParticleOrbOptions{
							Size: float32(min(width, height)), Phase: working.OrbThinking,
						}).Size(float32(width), float32(height))
					})
				}, width+2*padding, height+2*padding)
				tt.SetScale(scale)
				return tt
			}

			tt := render(bounds.width, bounds.height)
			img := tt.Image()
			background := img.RGBAAt(0, 0)
			left, top := padding*scale, padding*scale
			right, bottom := left+bounds.width*scale, top+bounds.height*scale
			painted := false
			for y := range img.Bounds().Dy() {
				for x := range img.Bounds().Dx() {
					if img.RGBAAt(x, y) == background {
						continue
					}
					if x < left || x >= right || y < top || y >= bottom {
						t.Fatalf("sphere painted outside its box at device pixel (%d,%d)", x, y)
					}
					painted = true
				}
			}
			if !painted {
				t.Fatal("sphere did not paint")
			}

			edge := min(bounds.width, bounds.height)
			square := render(edge, edge).Image()
			for y := range edge * scale {
				for x := range edge * scale {
					if img.RGBAAt((left+right-edge*scale)/2+x, (top+bottom-edge*scale)/2+y) != square.RGBAAt(left+x, top+y) {
						t.Fatalf("sphere differs from the centered %d-DIP square at (%d,%d)", edge, x, y)
					}
				}
			}
		})
	}
}

func TestParticleSphereStopsJustOutsideClipAndResumesHeldPose(t *testing.T) {
	const size = 80
	offset, builds := float32(0), 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Size(size, size).Clip().Children(func() {
			working.ParticleOrb(c, working.ParticleOrbOptions{Size: size, Phase: working.OrbThinking, Active: true}).
				Absolute().Left(offset).Top(0)
		})
	}, 180, size)
	tt.Advance(time.Second)
	tt.Frame()
	held := append([]byte(nil), tt.Image().Pix...)
	offset = size / 2
	tt.Frame()
	partial := append([]byte(nil), tt.Image().Pix...)
	if !tt.FramePending() {
		t.Fatal("partial clipping stopped visible motion")
	}
	offset = size + 2
	tt.Frame()
	empty := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(true)) }, 180, size)
	clipped, count := append([]byte(nil), tt.Image().Pix...), builds
	if !bytes.Equal(clipped, empty.Image().Pix) || bytes.Equal(partial, clipped) {
		t.Fatal("the parent did not clip the sphere correctly")
	}
	tt.Advance(time.Second)
	if tt.FramePending() || builds != count || !bytes.Equal(clipped, tt.Image().Pix) {
		t.Fatal("the fully clipped sphere did not settle")
	}
	offset = 0
	tt.Frame()
	if !bytes.Equal(held, tt.Image().Pix) {
		t.Fatal("returning from the clip advanced or reset the held pose")
	}
	tt.Advance(time.Second)
	if bytes.Equal(held, tt.Image().Pix) {
		t.Fatal("the visible sphere did not resume animation")
	}
}

func TestParticleSphereRetainsLightWhenRunningResumes(t *testing.T) {
	for _, quietPhase := range []working.WorkingOrbPhase{working.OrbResting, working.OrbPaused} {
		for _, quiet := range []time.Duration{150 * time.Millisecond, 600 * time.Millisecond} {
			t.Run(fmt.Sprintf("phase-%d/%s", quietPhase, quiet), func(t *testing.T) {
				phase := working.OrbWorking
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					working.ParticleOrb(c, working.ParticleOrbOptions{Size: 28, Phase: phase, Active: true})
				}, 28, 28)
				capture := func() []byte { return append([]byte(nil), tt.Image().Pix...) }
				setPhase := func(next working.WorkingOrbPhase, before []byte) {
					t.Helper()
					phase = next
					tt.Frame()
					delta := 0
					for i, v := range tt.Image().Pix {
						delta = max(delta, int(v)-int(before[i]), int(before[i])-int(v))
					}
					if delta != 0 {
						t.Fatalf("switching to phase %d at the same time changed a color channel by %d", next, delta)
					}
				}
				// Stop at the breath crest so a discontinuity is observable.
				tt.Advance(time.Second)
				tt.Frame()
				running := capture()
				setPhase(quietPhase, running)
				tt.Advance(quiet)
				tt.Frame()
				held := capture()
				if bytes.Equal(running, held) {
					t.Fatal("quiet light did not fade")
				}
				setPhase(working.OrbWorking, held)
				tt.Advance(60 * time.Millisecond)
				tt.Frame()
				resuming := capture()
				if bytes.Equal(held, resuming) || !tt.FramePending() {
					t.Fatal("resumed sphere did not start moving")
				}
				setPhase(quietPhase, resuming)
				tt.Advance(350 * time.Millisecond)
				if tt.FramePending() {
					t.Fatal("interrupted restart did not settle after the exit fade")
				}
			})
		}
	}
}
