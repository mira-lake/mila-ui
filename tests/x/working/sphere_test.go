package working_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestParticleSphereLightAcrossTurns(t *testing.T) {
	for _, size := range []int{28, 144} {
		for _, phase := range []working.WorkingOrbPhase{working.OrbWorking, working.OrbThinking} {
			t.Run(fmt.Sprintf("%d/phase-%d", size, phase), func(t *testing.T) {
				view := func() {
					ui.Current().SetTheme(theme.Theme(true))
					working.ParticleOrb(true, working.ParticleOrbOptions{Size: float32(size), Phase: phaseOf(phase)})
				}
				speed := 2.8
				if phase == working.OrbThinking {
					speed = 1.6
				}
				speed *= 1 - .7*math.Min(math.Max(float64(size-28)/116, 0), 1)

				// Exercise both a geometric turn and the light/geometry common
				// period using the real public painter, not a ring surrogate.
				for _, angle := range []float64{2 * math.Pi, 10 * math.Pi} {
					turn := time.Duration((angle - .35) / speed * float64(time.Second))
					sampleTurn := func(offset time.Duration) []byte {
						tt := testkit.New(t, view, testkit.WithSize(float32(size), float32(size)), testkit.WithoutTheme())
						sampleAt(t, tt, tt.Now().Add(turn+offset))
						return tt.Image().Pix
					}
					before, after := sampleTurn(-time.Microsecond), sampleTurn(time.Microsecond)
					delta := 0
					for i, v := range after {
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
	sizeValue := ui.NewSignal(size)
	keys := ui.NewSignalFunc(order, nil)
	tt := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		ui.Row().Children(func() {
			ui.For(keys, func(k string) string { return k }, func(id string) {
				phase := working.OrbWorking
				if id == "resting" {
					phase = working.OrbResting
				}
				working.ParticleOrb(true, working.ParticleOrbOptions{Size: 71, Phase: phaseOf(phase)}).
					Style(st.Width(sizeValue), st.Height(sizeValue))
			})
		})
	}, 144, 72)
	capture := func(slot int) []byte {
		return encodeSubImage(t, tt.Image(), ui.Rect{X: float32(slot) * size, W: size, H: size})
	}
	reference := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		working.ParticleOrb(true, working.ParticleOrbOptions{Size: 71, Phase: phaseOf(working.OrbWorking)})
	}, 144, 72)
	initial := capture(0)
	still := capture(1)
	sampleAt(t, tt, tt.Now().Add(600*time.Millisecond))
	if bytes.Equal(initial, capture(0)) || !bytes.Equal(still, capture(1)) {
		t.Fatal("independent spheres did not keep separate motion")
	}
	order = []string{"resting", "moving"}
	keys.Set(order)
	tt.SetScale(1)
	sampleAt(t, reference, tt.Now())
	original := func() []byte { return encodeSubImage(t, reference.Image(), ui.Rect{W: 71, H: 71}) }
	if !bytes.Equal(still, capture(0)) || !bytes.Equal(original(), capture(1)) {
		t.Fatal("keyed reorder reset or exchanged sphere poses")
	}
	// Crossing the density threshold must not replace the numeric state.
	size = 72
	sizeValue.Set(size)
	tt.SetScale(1)
	size = 71
	sizeValue.Set(size)
	tt.SetScale(1)
	sampleAt(t, reference, tt.Now())
	if !bytes.Equal(still, capture(0)) || !bytes.Equal(original(), capture(1)) {
		t.Fatal("density change reset a sphere pose or modified shared points")
	}
	order = []string{"resting"}
	keys.Set(order)
	tt.Frame()
	tt.Advance(time.Second - refresh)
	if !bytes.Equal(still, capture(0)) || pending(tt) {
		t.Fatal("removed moving sphere retained a frame request or affected its sibling")
	}
	order = []string{"moving", "resting"}
	keys.Set(order)
	tt.Frame()
	if !bytes.Equal(initial, capture(0)) || !bytes.Equal(still, capture(1)) {
		t.Fatal("remount reused removed state or mutated shared point data")
	}
}

func TestParticleSphereSchedulingAndLongHiddenResume(t *testing.T) {
	for _, reason := range []string{"resting", "paused", "inactive", "instance-reduced", "system-reduced", "denied", "hidden", "window-hidden"} {
		t.Run(reason, func(t *testing.T) {
			active := ui.NewSignal(true)
			phase := ui.NewSignal(working.OrbWorking)
			policy := ui.NewSignal(motion.Policy{})
			hidden, builds := false, 0
			hiddenValue := ui.NewSignal(hidden)
			tt := newWindow(t, func() {
				builds++
				ui.Current().SetTheme(theme.Theme(true))
				motion.Adopt(policy)
				ui.Column().Hidden(hiddenValue).Children(func() {
					working.ParticleOrb(active, working.ParticleOrbOptions{Size: 144, Phase: phase.Get})
				})
			}, 144, 144)
			before := append([]byte(nil), tt.Image().Pix...)
			count := builds
			tt.Advance(600*time.Millisecond - refresh)
			if bytes.Equal(before, tt.Image().Pix) || builds != count {
				t.Fatal("active sphere failed paint-only motion")
			}
			// Window visibility changes force a frame; synchronize the held image.
			tt.Frame()
			held := append([]byte(nil), tt.Image().Pix...)
			switch reason {
			case "resting":
				phase.Set(working.OrbResting)
			case "paused":
				phase.Set(working.OrbPaused)
			case "inactive":
				tt.SetWindowActive(false)
			case "instance-reduced":
				policy.Set(motion.Policy{ReduceMotion: true})
			case "system-reduced":
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			case "denied":
				active.Set(false)
			case "hidden":
				hidden = true
			case "window-hidden":
				tt.SetWindowHidden(true)
			}
			hiddenValue.Set(hidden)
			tt.Frame()
			tt.Advance(350*time.Millisecond - refresh)
			stopped := append([]byte(nil), tt.Image().Pix...)
			count = builds
			tt.Advance(time.Second - refresh)
			if !bytes.Equal(stopped, tt.Image().Pix) || builds != count || pending(tt) {
				t.Fatal("quiet/hidden sphere did not stop requesting frames")
			}
			if reason == "hidden" || reason == "window-hidden" {
				hidden = false
				hiddenValue.Set(hidden)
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
			render := func(width, height int) *testkit.Harness {
				tt := newWindow(t, func() {
					ui.Current().SetTheme(theme.Theme(true))
					ui.Column().Style(st.Padding(padding)).Children(func() {
						working.ParticleOrb(false, working.ParticleOrbOptions{
							Size: float32(min(width, height)), Phase: phaseOf(working.OrbThinking),
						}).Style(st.Size(float32(width), st.Px(float32(height))))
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
	offsetValue := ui.NewSignal(offset)
	tt := newWindow(t, func() {
		builds++
		ui.Current().SetTheme(theme.Theme(true))
		ui.Box().Style(st.Size(size, size), st.Overflow(st.Clip)).Children(func() {
			working.ParticleOrb(true, working.ParticleOrbOptions{Size: size, Phase: phaseOf(working.OrbThinking)}).Style(st.Position(st.Absolute), st.Left(offsetValue), st.Top(0))
		})
	}, 180, size)
	reference := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		working.ParticleOrb(true, working.ParticleOrbOptions{Size: size, Phase: phaseOf(working.OrbThinking)})
	}, 180, size)
	tt.Advance(time.Second - refresh)
	offset = size / 2
	offsetValue.Set(offset)
	tt.SetScale(1)
	// Hold the last visible pose, including the partly clipped frame.
	sampleAt(t, reference, tt.Now())
	held := reference.Image().Pix
	partial := append([]byte(nil), tt.Image().Pix...)
	if !pending(tt) {
		t.Fatal("partial clipping stopped visible motion")
	}
	offset = size + 2
	offsetValue.Set(offset)
	tt.Frame()
	empty := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(true)) }, 180, size)
	clipped, count := append([]byte(nil), tt.Image().Pix...), builds
	if !bytes.Equal(clipped, empty.Image().Pix) || bytes.Equal(partial, clipped) {
		t.Fatal("the parent did not clip the sphere correctly")
	}
	tt.Advance(time.Second - refresh)
	if pending(tt) || builds != count || !bytes.Equal(clipped, tt.Image().Pix) {
		t.Fatal("the fully clipped sphere did not settle")
	}
	offset = 0
	offsetValue.Set(offset)
	tt.Frame()
	if !bytes.Equal(held, tt.Image().Pix) {
		t.Fatal("returning from the clip advanced or reset the held pose")
	}
	tt.Advance(time.Second - refresh)
	if bytes.Equal(held, tt.Image().Pix) {
		t.Fatal("the visible sphere did not resume animation")
	}
}

func TestParticleSphereRetainsLightWhenRunningResumes(t *testing.T) {
	for _, quietPhase := range []working.WorkingOrbPhase{working.OrbResting, working.OrbPaused} {
		for _, quiet := range []time.Duration{150 * time.Millisecond, 600 * time.Millisecond} {
			t.Run(fmt.Sprintf("phase-%d/%s", quietPhase, quiet), func(t *testing.T) {
				phase := ui.NewSignal(working.OrbWorking)
				tt := newWindow(t, func() {
					ui.Current().SetTheme(theme.Theme(true))
					working.ParticleOrb(true, working.ParticleOrbOptions{Size: 28, Phase: phase.Get})
				}, 28, 28)
				capture := func() []byte { return append([]byte(nil), tt.Image().Pix...) }
				setPhase := func(next working.WorkingOrbPhase, before []byte) {
					t.Helper()
					phase.Set(next)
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
				tt.Advance(time.Second - refresh)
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
				tt.Advance(60*time.Millisecond - refresh)
				tt.Frame()
				resuming := capture()
				if bytes.Equal(held, resuming) || !pending(tt) {
					t.Fatal("resumed sphere did not start moving")
				}
				setPhase(quietPhase, resuming)
				tt.Advance(350*time.Millisecond - refresh)
				if pending(tt) {
					t.Fatal("interrupted restart did not settle after the exit fade")
				}
			})
		}
	}
}
