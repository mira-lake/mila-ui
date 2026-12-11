package working_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestParticleRingLightIsContinuousAcrossATurn(t *testing.T) {
	for _, sample := range []struct {
		name string
		size int
		bar  bool
	}{{"compact", 28, false}, {"standalone", 144, false}, {"working-bar", 28, true}} {
		t.Run(sample.name, func(t *testing.T) {
			width := sample.size
			if sample.bar {
				width = 240
			}
			view := func() {
				ui.Current().SetTheme(theme.Theme(true))
				if sample.bar {
					working.WorkingBar(working.BarOptions{Visible: true, Activity: working.ActivityParticleRing, Execution: working.ExecutionWorking, AnimateActivity: true})
				} else {
					working.ParticleRing(working.ParticleRingOptions{Size: float32(sample.size), Phase: working.OrbWorking, Active: true})
				}
			}
			// Working starts at .35 rad and moves at .7 rad/s. Sample the
			// light just either side of a full geometric turn, not two
			// ordinary frames whose dots have visibly moved.
			turnSeconds := (2*math.Pi - .35) / .7
			turn := time.Duration(turnSeconds * float64(time.Second))
			sampleTurn := func(offset time.Duration) []byte {
				tt := newWindow(t, view, width, max(sample.size, 36))
				sampleAt(t, tt, tt.Now().Add(turn+offset))
				return tt.Image().Pix
			}
			before, after := sampleTurn(-time.Microsecond), sampleTurn(time.Microsecond)
			maxDelta := 0
			for i, v := range after {
				maxDelta = max(maxDelta, int(v)-int(before[i]), int(before[i])-int(v))
			}
			if maxDelta > 2 {
				t.Fatalf("ring light jumped across a turn in 2µs: maximum channel change %d", maxDelta)
			}
		})
	}
}

func TestParticleRingKeyedMountsKeepIndependentPoses(t *testing.T) {
	order := []string{"ready", "paused", "working"}
	builds := 0
	keys := ui.NewSignalFunc(order, nil)
	view := func(keys *ui.Signal[[]string]) func() {
		return func() {
			builds++
			ui.Current().SetTheme(theme.Theme(true))
			ui.Row().Children(func() {
				ui.For(keys, func(k string) string { return k }, func(key string) {
					phase := working.OrbWorking
					if key == "ready" {
						phase = working.OrbResting
					} else if key == "paused" {
						phase = working.OrbPaused
					}
					working.ParticleRing(working.ParticleRingOptions{Size: 72, Phase: phase, Active: true})
				})
			})
		}
	}
	tt := newWindow(t, view(keys), 216, 72)
	reference := newWindow(t, view(ui.NewSignalFunc(order, nil)), 216, 72)
	before := make([][]byte, 3)
	for i := range before {
		before[i] = encodeSubImage(t, tt.Image(), ui.Rect{X: float32(i * 72), W: 72, H: 72})
	}
	count := builds
	tt.Advance(time.Second - refresh)
	for i := range before {
		after := encodeSubImage(t, tt.Image(), ui.Rect{X: float32(i * 72), W: 72, H: 72})
		if changed := !bytes.Equal(before[i], after); changed != (i != 1) {
			t.Fatalf("%s motion changed=%v; independent pose was not retained", order[i], changed)
		}
		before[i] = after
	}
	if builds != count {
		t.Fatal("ring animation rebuilt its host")
	}
	// Match against the original order at the same presentation instant.
	order = []string{"working", "ready", "paused"}
	keys.Set(order)
	tt.SetScale(1)
	sampleAt(t, reference, tt.Now())
	for i := range before {
		before[i] = encodeSubImage(t, reference.Image(), ui.Rect{X: float32(i * 72), W: 72, H: 72})
	}
	for i, original := range []int{2, 0, 1} {
		after := encodeSubImage(t, tt.Image(), ui.Rect{X: float32(i * 72), W: 72, H: 72})
		if !bytes.Equal(before[original], after) {
			t.Fatalf("reordering %s reset or exchanged its pose", order[i])
		}
	}
	order = nil
	keys.Set(order)
	tt.Frame()
	count = builds
	tt.Advance(time.Second - refresh)
	if pending(tt) || builds != count {
		t.Fatal("removed rings retained animation requests")
	}
	order = []string{"working"}
	keys.Set(order)
	tt.Frame()
	fresh := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		working.ParticleRing(working.ParticleRingOptions{Size: 72, Phase: working.OrbWorking, Active: true})
	}, 72, 72)
	if !bytes.Equal(encodeSubImage(t, tt.Image(), ui.Rect{W: 72, H: 72}), encodeSubImage(t, fresh.Image(), ui.Rect{W: 72, H: 72})) {
		t.Fatal("a new mount reused the removed ring's pose")
	}
}

func TestParticleRingResizeKeepsPoseAcrossPointDensities(t *testing.T) {
	size := float32(28)
	sizeValue := ui.NewSignal(size)
	view := func(resizing bool) func() {
		return func() {
			ui.Current().SetTheme(theme.Theme(true))
			working.ParticleRing(func() working.ParticleOrbOptions {
				current := float32(144)
				if resizing {
					current = sizeValue.Get()
				}

				return working.ParticleRingOptions{Size: current, Phase: working.OrbThinking, Active: true}
			})
		}
	}
	resized, reference := newWindow(t, view(true), 144, 144), newWindow(t, view(false), 144, 144)
	for _, next := range []float32{144, 71, 72, 28, 144} {
		resized.Advance(time.Second - refresh)
		reference.Advance(time.Second - refresh)
		size = next
		sizeValue.Set(size)
		resized.SetScale(1)
		reference.SetScale(1)
		if size != 144 {
			continue
		}
		if !bytes.Equal(resized.Image().Pix, reference.Image().Pix) {
			t.Fatalf("resize/density change reset or corrupted the retained pose at %g DIP", next)
		}
	}
}

func TestParticleRingFitsSmallAndWideBoundsAtDeviceScale(t *testing.T) {
	for _, size := range []struct{ width, height int }{{4, 4}, {640, 8}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			const padding, scale = 16, 3
			tt := newWindow(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				ui.Column().Style(st.Padding(padding)).Children(func() {
					working.ParticleRing(working.ParticleRingOptions{Size: float32(size.height), Phase: working.OrbThinking}).
						Style(st.Width(float32(size.width)))
				})
			}, size.width+2*padding, size.height+2*padding)
			tt.SetScale(scale)
			img := tt.Image()
			background := img.RGBAAt(0, 0)
			left, top := padding*scale, padding*scale
			right, bottom := left+size.width*scale, top+size.height*scale
			centerX, centerY := (left+right)/2, (top+bottom)/2
			if img.RGBAAt(centerX, centerY) != background {
				t.Error("dots filled the ring's center")
			}
			count := 0
			for y := range img.Bounds().Dy() {
				for x := range img.Bounds().Dx() {
					if img.RGBAAt(x, y) == background {
						continue
					}
					count++
					if x < left || x >= right || y < top || y >= bottom {
						t.Fatalf("ring painted outside its bounds at device pixel (%d,%d)", x, y)
					}
				}
			}
			if count == 0 {
				t.Fatal("the ring did not paint")
			}
		})
	}
}

func TestParticleRingStopsJustOutsideClipAndResumesHeldPose(t *testing.T) {
	const size = 80
	offset, builds := float32(0), 0
	offsetValue := ui.NewSignal(offset)
	tt := newWindow(t, func() {
		builds++
		ui.Current().SetTheme(theme.Theme(true))
		ui.Box().Style(st.Size(size, size), st.Overflow(st.Clip)).Children(func() {
			working.ParticleRing(working.ParticleRingOptions{Size: size, Phase: working.OrbThinking, Active: true}).Style(st.Position(st.Absolute), st.Left(offsetValue), st.Top(0))
		})
	}, 180, size)
	region := ui.Rect{W: size, H: size}
	reference := newWindow(t, func() {
		ui.Current().SetTheme(theme.Theme(true))
		working.ParticleRing(working.ParticleOrbOptions{Size: size, Phase: working.OrbThinking, Active: true})
	}, 180, size)
	tt.Advance(time.Second - refresh)
	offset = size / 2
	offsetValue.Set(offset)
	tt.SetScale(1)
	// Hold the last visible pose, including the partly clipped frame.
	sampleAt(t, reference, tt.Now())
	held := encodeSubImage(t, reference.Image(), region)
	partial := append([]byte(nil), tt.Image().Pix...)
	offset = size + 2
	offsetValue.Set(offset)
	tt.Frame()
	clipped, count := append([]byte(nil), tt.Image().Pix...), builds
	empty := newWindow(t, func() { ui.Current().SetTheme(theme.Theme(true)) }, 180, size)
	if !bytes.Equal(clipped, empty.Image().Pix) || bytes.Equal(partial, clipped) {
		t.Fatal("the parent did not clip the ring correctly")
	}
	tt.Advance(time.Second - refresh)
	if pending(tt) || builds != count || !bytes.Equal(clipped, tt.Image().Pix) {
		t.Fatal("the fully clipped ring did not settle")
	}
	offset = 0
	offsetValue.Set(offset)
	tt.Frame()
	if !bytes.Equal(held, encodeSubImage(t, tt.Image(), region)) {
		t.Fatal("returning from the clip advanced or reset the held pose")
	}
	tt.Advance(time.Second - refresh)
	if bytes.Equal(held, encodeSubImage(t, tt.Image(), region)) {
		t.Fatal("the visible ring did not resume animation")
	}
}

func TestParticleRingRemainsCircularAndOpenInEveryPhase(t *testing.T) {
	for _, size := range []int{28, 71, 72, 144} {
		for phase := working.OrbWorking; phase <= working.OrbPaused; phase++ {
			t.Run(fmt.Sprintf("%d/%d", size, phase), func(t *testing.T) {
				tt := newWindow(t, func() {
					ui.Current().SetTheme(theme.Theme(true))
					working.ParticleRing(working.ParticleRingOptions{Size: float32(size), Phase: phase, Active: true})
				}, size, size)
				for range 12 {
					img := tt.Image()
					background := img.RGBAAt(0, 0)
					left, top, right, bottom := size, size, -1, -1
					for y := range size {
						for x := range size {
							if img.RGBAAt(x, y) != background {
								left, top, right, bottom = min(left, x), min(top, y), max(right, x), max(bottom, y)
								if x >= size*2/5 && x < size*3/5 && y >= size*2/5 && y < size*3/5 {
									t.Fatalf("phase %d filled the ring's center", phase)
								}
							}
						}
					}
					if width, height := right-left+1, bottom-top+1; width < size*2/3 || height < size*2/3 || width-height > 2 || height-width > 2 {
						t.Fatalf("phase %d lost its circular silhouette: (%d,%d)-(%d,%d)", phase, left, top, right, bottom)
					}
					tt.Advance(100*time.Millisecond - refresh)
				}
			})
		}
	}
}
