package working_test

import (
	"bytes"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func saveParticleEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if dir := os.Getenv("PARTICLE_ORB_EVIDENCE"); dir != "" {
		file, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestParticleOrbNativeSamplesAndLifecycle(t *testing.T) {
	for _, ring := range []bool{false, true} {
		for _, size := range []int{28, 144} {
			for _, dark := range []bool{false, true} {
				for phase := workingcore.OrbWorking; phase <= workingcore.OrbPaused; phase++ {
					t.Run(fmt.Sprintf("ring-%v-size-%d-dark-%v-phase-%d", ring, size, dark, phase), func(t *testing.T) {
						builds, active := 0, true
						height := 72
						if size == 144 {
							height = 220
						}
						tt := ui.NewTester(func(c *ui.Context) {
							builds++
							c.SetTheme(theme.Theme(dark))
							status := [...]string{"Working", "Thinking", "Ready", "Paused"}[phase]
							ui.Column(c).Fill().Padding(16).AlignItems(ui.Center).Gap(14).Children(func() {
								if size == 28 {
									variant := workingcore.WorkingParticles
									if ring {
										variant = workingcore.WorkingParticleRing
									}
									ui.Row(c).FillWidth().Height(36).Padding(0, 10).AlignItems(ui.Center).Gap(7).Children(func() {
										workingcore.WorkingActivity(c, workingcore.WorkingActivityOptions{Variant: variant, OrbPhase: phase, Active: active})
										ui.Text(c, status)
									})
								} else {
									opts := workingcore.ParticleOrbOptions{Size: 144, Phase: phase, Active: active}
									if ring {
										workingcore.ParticleRing(c, opts)
									} else {
										workingcore.ParticleOrb(c, opts)
									}
									ui.Text(c, status).FontSize(theme.FontBody).Role(ui.RoleStatus)
								}
							})
						}, 320, height)
						initial := append([]byte(nil), tt.Image().Pix...)
						before, changed := builds, false
						frames := 60
						if phase == workingcore.OrbPaused || !ring && phase == workingcore.OrbResting {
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
							saveParticleEvidence(t, tt, fmt.Sprintf("particles-ring-%v-%d-dark-%v-phase-%d-%02d", ring, size, dark, phase, frame))
							tt.Advance(50 * time.Millisecond)
						}
						wantMotion := phase != workingcore.OrbPaused && (ring || phase != workingcore.OrbResting)
						if changed != wantMotion || builds != before {
							t.Fatal("particle motion failed or rebuilt the view")
						}
						active = false
						tt.Frame()
						tt.Advance(350 * time.Millisecond)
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
}

func TestParticleRingKeepsAnOpenCenter(t *testing.T) {
	for phase := workingcore.OrbWorking; phase <= workingcore.OrbPaused; phase++ {
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Padding(16).Children(func() {
				workingcore.ParticleRing(c, workingcore.ParticleRingOptions{Size: 144, Phase: phase, Active: true})
			})
		}, 176, 176)
		for range 10 {
			img := tt.Image()
			background := img.RGBAAt(0, 0)
			for y := 64; y < 112; y++ {
				for x := 64; x < 112; x++ {
					if img.RGBAAt(x, y) != background {
						t.Fatal("independent ring filled its center")
					}
				}
			}
			tt.Advance(100 * time.Millisecond)
		}
	}
}

func BenchmarkParticleOrbPaint(b *testing.B) {
	for _, size := range []int{28, 144} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				workingcore.ParticleOrb(c, workingcore.ParticleOrbOptions{Size: float32(size), Active: true})
			}, size, size)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(40 * time.Millisecond)
			}
		})
	}
}

func TestParticleOrbRestingStopsAndResumes(t *testing.T) {
	for _, size := range []int{28, 144} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			phase := workingcore.OrbResting
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				workingcore.ParticleOrb(c, workingcore.ParticleOrbOptions{Size: float32(size), Phase: phase, Active: true})
			}, size, size)
			held := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(time.Second)
			if !bytes.Equal(held, tt.Image().Pix) || tt.FramePending() {
				t.Fatal("resting sphere requested animation")
			}
			phase = workingcore.OrbWorking
			tt.Frame()
			for range 10 {
				tt.Advance(50 * time.Millisecond)
			}
			if bytes.Equal(held, tt.Image().Pix) {
				t.Fatal("working sphere did not restart")
			}
			phase = workingcore.OrbResting
			tt.Frame()
			tt.Advance(350 * time.Millisecond)
			held = append(held[:0], tt.Image().Pix...)
			tt.Advance(2 * time.Second)
			if !bytes.Equal(held, tt.Image().Pix) || tt.FramePending() {
				t.Fatal("working-to-resting transition did not settle")
			}
		})
	}
}

func TestParticleOrbWholeFieldGrayBlueBreath(t *testing.T) {
	for _, size := range []int{28, 144} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-dark-%v", size, dark), func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					workingcore.ParticleOrb(c, workingcore.ParticleOrbOptions{Size: float32(size), Phase: workingcore.OrbWorking, Active: true})
				}, size, size)
				blueEnergy := func() int {
					img := tt.Image()
					sum := 0
					for y := range size {
						for x := range size {
							v := img.RGBAAt(x, y)
							sum += max(0, int(v.B)-int(v.R))
						}
					}
					return sum
				}
				gray := blueEnergy()
				for range 20 {
					tt.Advance(50 * time.Millisecond)
				}
				blue := blueEnergy()
				if blue <= gray+size*4 {
					t.Fatalf("whole sphere did not shift from gray toward blue: %d -> %d", gray, blue)
				}
			})
		}
	}
}
