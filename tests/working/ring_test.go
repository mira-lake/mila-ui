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
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				if sample.bar {
					working.WorkingBar(c, working.WorkingBarOptions{Visible: true, Activity: working.WorkingParticleRing, Execution: working.ExecutionWorking, AnimateActivity: true})
				} else {
					working.ParticleRing(c, working.ParticleRingOptions{Size: float32(sample.size), Phase: working.OrbWorking, Active: true})
				}
			}, width, max(sample.size, 36))
			// Working starts at .35 rad and moves at .7 rad/s. Sample the
			// light just either side of a full geometric turn, not two
			// ordinary frames whose dots have visibly moved.
			turnSeconds := (2*math.Pi - .35) / .7
			turn := time.Duration(turnSeconds * float64(time.Second))
			tt.Advance(turn - time.Microsecond)
			tt.Frame()
			before := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(2 * time.Microsecond)
			tt.Frame()
			maxDelta := 0
			for i, v := range tt.Image().Pix {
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
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Row(c).Children(func() {
			for _, key := range order {
				c.Key(key)
				phase := working.OrbWorking
				if key == "ready" {
					phase = working.OrbResting
				} else if key == "paused" {
					phase = working.OrbPaused
				}
				working.ParticleRing(c, working.ParticleRingOptions{Size: 72, Phase: phase, Active: true})
			}
		})
	}, 216, 72)
	before := make([][]byte, 3)
	for i := range before {
		before[i] = encodeSubImage(t, tt.Image(), ui.Rect{X: float32(i * 72), W: 72, H: 72})
	}
	count := builds
	tt.Advance(time.Second)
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
	// Sample the same presentation instant before and after the forced rebuild.
	// A paced repaint may leave Image at the previous deadline after Advance.
	tt.Frame()
	for i := range before {
		before[i] = encodeSubImage(t, tt.Image(), ui.Rect{X: float32(i * 72), W: 72, H: 72})
	}
	order = []string{"working", "ready", "paused"}
	tt.Frame()
	for i, original := range []int{2, 0, 1} {
		after := encodeSubImage(t, tt.Image(), ui.Rect{X: float32(i * 72), W: 72, H: 72})
		if !bytes.Equal(before[original], after) {
			t.Fatalf("reordering %s reset or exchanged its pose", order[i])
		}
	}
	order = nil
	tt.Frame()
	count = builds
	tt.Advance(time.Second)
	if tt.FramePending() || builds != count {
		t.Fatal("removed rings retained animation requests")
	}
	order = []string{"working"}
	tt.Frame()
	fresh := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		working.ParticleRing(c, working.ParticleRingOptions{Size: 72, Phase: working.OrbWorking, Active: true})
	}, 72, 72)
	if !bytes.Equal(encodeSubImage(t, tt.Image(), ui.Rect{W: 72, H: 72}), encodeSubImage(t, fresh.Image(), ui.Rect{W: 72, H: 72})) {
		t.Fatal("a new mount reused the removed ring's pose")
	}
}

func TestParticleRingResizeKeepsPoseAcrossPointDensities(t *testing.T) {
	size := float32(28)
	view := func(resizing bool) func(*ui.Context) {
		return func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			current := float32(144)
			if resizing {
				current = size
			}
			c.Key("ring")
			working.ParticleRing(c, working.ParticleRingOptions{Size: current, Phase: working.OrbThinking, Active: true})
		}
	}
	resized, reference := ui.NewTester(view(true), 144, 144), ui.NewTester(view(false), 144, 144)
	for _, next := range []float32{144, 71, 72, 28, 144} {
		resized.Advance(time.Second)
		reference.Advance(time.Second)
		size = next
		resized.Frame()
		if size != 144 {
			continue
		}
		reference.Frame()
		if !bytes.Equal(resized.Image().Pix, reference.Image().Pix) {
			t.Fatalf("resize/density change reset or corrupted the retained pose at %g DIP", next)
		}
	}
}

func TestParticleRingFitsSmallAndWideBoundsAtDeviceScale(t *testing.T) {
	for _, size := range []struct{ width, height int }{{4, 4}, {640, 8}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			const padding, scale = 16, 3
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Padding(padding).Children(func() {
					working.ParticleRing(c, working.ParticleRingOptions{Size: float32(size.height), Phase: working.OrbThinking}).
						Width(float32(size.width))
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
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Box(c).Size(size, size).Clip().Children(func() {
			working.ParticleRing(c, working.ParticleRingOptions{Size: size, Phase: working.OrbThinking, Active: true}).
				Absolute().Left(offset).Top(0)
		})
	}, 180, size)
	region := ui.Rect{W: size, H: size}
	tt.Advance(time.Second)
	tt.Frame()
	held := encodeSubImage(t, tt.Image(), region)
	offset = size / 2
	tt.Frame()
	partial := append([]byte(nil), tt.Image().Pix...)
	offset = size + 2
	tt.Frame()
	clipped, count := append([]byte(nil), tt.Image().Pix...), builds
	empty := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(true)) }, 180, size)
	if !bytes.Equal(clipped, empty.Image().Pix) || bytes.Equal(partial, clipped) {
		t.Fatal("the parent did not clip the ring correctly")
	}
	tt.Advance(time.Second)
	if tt.FramePending() || builds != count || !bytes.Equal(clipped, tt.Image().Pix) {
		t.Fatal("the fully clipped ring did not settle")
	}
	offset = 0
	tt.Frame()
	if !bytes.Equal(held, encodeSubImage(t, tt.Image(), region)) {
		t.Fatal("returning from the clip advanced or reset the held pose")
	}
	tt.Advance(time.Second)
	if bytes.Equal(held, encodeSubImage(t, tt.Image(), region)) {
		t.Fatal("the visible ring did not resume animation")
	}
}

func TestParticleRingRemainsCircularAndOpenInEveryPhase(t *testing.T) {
	for _, size := range []int{28, 71, 72, 144} {
		for phase := working.OrbWorking; phase <= working.OrbPaused; phase++ {
			t.Run(fmt.Sprintf("%d/%d", size, phase), func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					working.ParticleRing(c, working.ParticleRingOptions{Size: float32(size), Phase: phase, Active: true})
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
					tt.Advance(100 * time.Millisecond)
				}
			})
		}
	}
}
