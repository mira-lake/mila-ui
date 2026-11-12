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

func TestWorkingOrbNativeStatesAndFootprint(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for phase := mila.OrbWorking; phase <= mila.OrbPaused; phase++ {
			t.Run(fmt.Sprintf("dark-%v-phase-%d", dark, phase), func(t *testing.T) {
				builds := 0
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					c.SetTheme(mila.Theme(dark))
					ui.Column(c).Fill().Padding(16).Children(func() {
						ui.Row(c).FillWidth().Height(36).Padding(0, 10).AlignItems(ui.Center).Gap(7).Children(func() {
							mila.WorkingActivity(c, mila.WorkingActivityOptions{Variant: mila.WorkingOrb, OrbPhase: phase, Active: true})
							ui.Text(c, [...]string{"Working", "Thinking", "Ready", "Paused"}[phase])
						})
					})
				}, 320, 72)
				initial := append([]byte(nil), tt.Image().Pix...)
				background := tt.Image().RGBAAt(58, 34)
				haloVisible := false
				for y := 20; y < 48; y++ {
					for x := 26; x < 54; x++ {
						dx, dy := float64(x)+.5-40, float64(y)+.5-34
						if dx*dx+dy*dy > 121 && tt.Image().RGBAAt(x, y) != background {
							haloVisible = true
						}
					}
				}
				if !haloVisible {
					t.Fatal("orb has no visible light outside its fixed 20-DIP core")
				}
				count, changed := builds, false
				frames := 60
				if phase >= mila.OrbResting {
					frames = 1
				}
				for frame := range frames {
					img := tt.Image()
					changed = changed || !bytes.Equal(initial, img.Pix)
					for y := range 72 {
						for x := range 320 {
							if x >= 26 && x < 54 && y >= 20 && y < 48 {
								continue
							}
							i := img.PixOffset(x, y)
							if !bytes.Equal(initial[i:i+4], img.Pix[i:i+4]) {
								t.Fatalf("orb changed surrounding pixels at (%d,%d)", x, y)
							}
						}
					}
					if dir := os.Getenv("WORKING_ORB_EVIDENCE"); dir != "" {
						name := fmt.Sprintf("orb-dark-%v-phase-%d-%02d.png", dark, phase, frame)
						file, err := os.Create(filepath.Join(dir, name))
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
				if phase < mila.OrbResting && !changed || builds != count {
					t.Fatalf("paint-only motion failed: changed=%v builds=%d/%d", changed, count, builds)
				}
				if phase >= mila.OrbResting {
					tt.Advance(2 * time.Second)
					if !bytes.Equal(initial, tt.Image().Pix) || tt.FramePending() {
						t.Fatal("static phase kept requesting frames")
					}
				}
			})
		}
	}
}

func BenchmarkWorkingActivityPaint(b *testing.B) {
	for _, variant := range []mila.WorkingActivityVariant{mila.WorkingCodex, mila.WorkingOrb} {
		b.Run(fmt.Sprint(variant), func(b *testing.B) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(true))
				mila.WorkingActivity(c, mila.WorkingActivityOptions{Variant: variant, Active: true})
			}, 28, 28)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(40 * time.Millisecond)
			}
		})
	}
}
