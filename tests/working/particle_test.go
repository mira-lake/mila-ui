package working_test

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/working"
)

func saveParticleEvidence(t *testing.T, tt *testkit.Harness, name string) {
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
				for phase := working.OrbWorking; phase <= working.OrbPaused; phase++ {
					t.Run(fmt.Sprintf("ring-%v-size-%d-dark-%v-phase-%d", ring, size, dark, phase), func(t *testing.T) {
						builds, active := 0, true
						height := 72
						if size == 144 {
							height = 220
						}
						activeValue := ui.NewSignal(active)
						tt := newWindow(t, func() {
							builds++
							ui.Current().SetTheme(theme.Theme(dark))
							status := [...]string{"Working", "Thinking", "Ready", "Paused"}[phase]
							ui.Column().Style(st.Size(st.Fill), st.Padding(16)).Style(st.Align(st.Center), st.Gap(14)).Children(func() {
								if size == 28 {
									variant := working.ActivityParticles
									if ring {
										variant = working.ActivityParticleRing
									}
									ui.Row().Style(st.Width(st.Fill), st.Height(36)).Style(st.Padding(0, 10), st.Align(st.Center)).Style(st.Gap(7)).Children(func() {
										working.WorkingActivity(func() working.ActivityOptions {
											return working.ActivityOptions{Variant: variant, OrbPhase: phase, Active: activeValue.Get()}
										})
										ui.Text(status)
									})
								} else {
									opts := func() working.ParticleOrbOptions {
										return working.ParticleOrbOptions{Size: 144, Phase: phase, Active: activeValue.Get()}
									}
									if ring {
										working.ParticleRing(opts)
									} else {
										working.ParticleOrb(opts)
									}
									ui.Text(status).Style(st.FontSize(theme.TokensOf().Peek().Typography.Body)).Role(ui.RoleStatus)
								}
							})
						}, 320, height)
						initial := append([]byte(nil), tt.Image().Pix...)
						before, changed := builds, false
						frames := 60
						if phase == working.OrbPaused || !ring && phase == working.OrbResting {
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
							tt.Advance(50*time.Millisecond - refresh)
						}
						wantMotion := phase != working.OrbPaused && (ring || phase != working.OrbResting)
						if changed != wantMotion || builds != before {
							t.Fatal("particle motion failed or rebuilt the view")
						}
						active = false
						activeValue.Set(active)
						tt.Frame()
						tt.Advance(350*time.Millisecond - refresh)
						still, count := append([]byte(nil), tt.Image().Pix...), builds
						tt.Advance(2*time.Second - refresh)
						if !bytes.Equal(still, tt.Image().Pix) || builds != count || pending(tt) {
							t.Fatal("stopped particle field did not settle")
						}
						active = true
						activeValue.Set(active)
						tt.SetPreferences(ui.Preferences{ReduceMotion: true})
						tt.Frame()
						still = append([]byte(nil), tt.Image().Pix...)
						tt.Advance(time.Second - refresh)
						if !bytes.Equal(still, tt.Image().Pix) || pending(tt) {
							t.Fatal("reduced motion kept animating")
						}
					})
				}
			}
		}
	}
}

func TestParticleRingKeepsAnOpenCenter(t *testing.T) {
	for phase := working.OrbWorking; phase <= working.OrbPaused; phase++ {
		tt := newWindow(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			ui.Column().Style(st.Size(st.Fill), st.Padding(16)).Children(func() {
				working.ParticleRing(working.ParticleRingOptions{Size: 144, Phase: phase, Active: true})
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
			tt.Advance(100*time.Millisecond - refresh)
		}
	}
}

func BenchmarkParticleOrbPaint(b *testing.B) {
	for _, size := range []int{28, 144} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			tt := newWindow(b, func() {
				ui.Current().SetTheme(theme.Theme(true))
				working.ParticleOrb(working.ParticleOrbOptions{Size: float32(size), Active: true})
			}, size, size)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(40*time.Millisecond - refresh)
			}
		})
	}
}

func TestParticleOrbRestingStopsAndResumes(t *testing.T) {
	for _, size := range []int{28, 144} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			phase := working.OrbResting
			observe := func() working.ParticleOrbOptions {
				return working.ParticleOrbOptions{Size: float32(size), Phase: phase, Active: true}
			}
			data := ui.NewSignalFunc(observe(), nil)
			tt := newWindow(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				working.ParticleOrb(data)
			}, size, size)
			held := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(time.Second - refresh)
			if !bytes.Equal(held, tt.Image().Pix) || pending(tt) {
				t.Fatal("resting sphere requested animation")
			}
			phase = working.OrbWorking
			data.Set(observe())
			tt.Frame()
			for range 10 {
				tt.Advance(50*time.Millisecond - refresh)
			}
			if bytes.Equal(held, tt.Image().Pix) {
				t.Fatal("working sphere did not restart")
			}
			phase = working.OrbResting
			data.Set(observe())
			tt.Frame()
			tt.Advance(350*time.Millisecond - refresh)
			held = append(held[:0], tt.Image().Pix...)
			tt.Advance(2*time.Second - refresh)
			if !bytes.Equal(held, tt.Image().Pix) || pending(tt) {
				t.Fatal("working-to-resting transition did not settle")
			}
		})
	}
}

func TestParticleOrbWholeFieldGrayBlueBreath(t *testing.T) {
	for _, size := range []int{28, 144} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-dark-%v", size, dark), func(t *testing.T) {
				tt := newWindow(t, func() {
					ui.Current().SetTheme(theme.Theme(dark))
					working.ParticleOrb(working.ParticleOrbOptions{Size: float32(size), Phase: working.OrbWorking, Active: true})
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
					tt.Advance(50*time.Millisecond - refresh)
				}
				blue := blueEnergy()
				if blue <= gray+size*4 {
					t.Fatalf("whole sphere did not shift from gray toward blue: %d -> %d", gray, blue)
				}
			})
		}
	}
}
