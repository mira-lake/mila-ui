package mila_test

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestParticleOrbNativeSamplesAndLifecycle(t *testing.T) {
	for _, size := range []int{28, 144} {
		for _, dark := range []bool{false, true} {
			for phase := mila.OrbWorking; phase <= mila.OrbPaused; phase++ {
				t.Run(fmt.Sprintf("size-%d-dark-%v-phase-%d", size, dark, phase), func(t *testing.T) {
					builds, active := 0, true
					height := 72
					if size == 144 {
						height = 220
					}
					tt := ui.NewTester(func(c *ui.Context) {
						builds++
						c.SetTheme(mila.Theme(dark))
						status := [...]string{"Working", "Thinking", "Ready", "Paused"}[phase]
						ui.Column(c).Fill().Padding(16).AlignItems(ui.Center).Gap(14).Children(func() {
							if size == 28 {
								mila.WorkingBar(c, mila.WorkingBarOptions{Visible: true, Status: status, Activity: mila.WorkingParticles, OrbPhase: phase, AnimateActivity: active})
							} else {
								mila.ParticleOrb(c, mila.ParticleOrbOptions{Size: 144, Phase: phase, Active: active})
								ui.Text(c, status).FontSize(mila.FontBody).Role(ui.RoleStatus)
							}
						})
					}, 320, height)
					initial := append([]byte(nil), tt.Image().Pix...)
					before, changed := builds, false
					frames := 60
					if phase >= mila.OrbResting {
						frames = 1
					}
					for frame := range frames {
						img := tt.Image()
						changed = changed || !bytes.Equal(initial, img.Pix)
						for y := range height {
							for x := range 320 {
								inside := x >= 26 && x < 54 && y >= 20 && y < 48
								if size == 144 {
									inside = x >= 88 && x < 232 && y >= 16 && y < 160
								}
								if inside {
									continue
								}
								i := img.PixOffset(x, y)
								if !bytes.Equal(initial[i:i+4], img.Pix[i:i+4]) {
									t.Fatalf("particle field escaped its slot at (%d,%d)", x, y)
								}
							}
						}
						if dir := os.Getenv("PARTICLE_ORB_EVIDENCE"); dir != "" {
							file, err := os.Create(filepath.Join(dir, fmt.Sprintf("particles-%d-dark-%v-phase-%d-%02d.png", size, dark, phase, frame)))
							if err != nil {
								t.Fatal(err)
							}
							err = png.Encode(file, img)
							file.Close()
							if err != nil {
								t.Fatal(err)
							}
						}
						tt.Advance(50 * time.Millisecond)
					}
					if phase < mila.OrbResting && !changed || builds != before {
						t.Fatal("particle motion failed or rebuilt the view")
					}
					active = false
					tt.Frame()
					still, count := append([]byte(nil), tt.Image().Pix...), builds
					tt.Advance(2 * time.Second)
					if !bytes.Equal(still, tt.Image().Pix) || builds != count || tt.FramePending() {
						t.Fatal("stopped particle field did not settle")
					}
					active = true
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
					tt.Frame()
					still = append([]byte(nil), tt.Image().Pix...)
					tt.Advance(time.Second)
					if !bytes.Equal(still, tt.Image().Pix) || tt.FramePending() {
						t.Fatal("reduced motion kept animating")
					}
				})
			}
		}
	}
}

func TestParticleOrbNativeSphereToOrbit(t *testing.T) {
	for _, dark := range []bool{false, true} {
		phase := mila.OrbWorking
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(mila.Theme(dark))
			ui.Column(c).Fill().Padding(16).Children(func() {
				mila.ParticleOrb(c, mila.ParticleOrbOptions{Phase: phase, Active: true})
			})
		}, 176, 176)
		before := append([]byte(nil), tt.Image().Pix...)
		fieldHeight := func() int {
			background := tt.Image().RGBAAt(0, 0)
			first, last := 176, 0
			for y := range 176 {
				for x := range 176 {
					if tt.Image().RGBAAt(x, y) != background {
						first, last = min(first, y), max(last, y)
					}
				}
			}
			return last - first + 1
		}
		sphereHeight := fieldHeight()
		phase = mila.OrbThinking
		tt.Frame()
		if !bytes.Equal(before, tt.Image().Pix) {
			t.Fatal("phase change jumped away from the existing sphere")
		}
		for frame := range 40 {
			if dir := os.Getenv("PARTICLE_ORB_EVIDENCE"); dir != "" {
				file, err := os.Create(filepath.Join(dir, fmt.Sprintf("morph-dark-%v-%02d.png", dark, frame)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(file, tt.Image())
				file.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			tt.Advance(25 * time.Millisecond)
		}
		if fieldHeight()*4 >= sphereHeight*3 {
			t.Fatal("native points did not contract from a sphere into a tilted orbit")
		}
	}
}

func BenchmarkParticleOrbPaint(b *testing.B) {
	for _, size := range []int{28, 144} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(true))
				mila.ParticleOrb(c, mila.ParticleOrbOptions{Size: float32(size), Active: true})
			}, size, size)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(40 * time.Millisecond)
			}
		})
	}
}
