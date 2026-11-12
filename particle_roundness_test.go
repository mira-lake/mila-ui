package mila_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestParticleOrbSphericalSilhouetteAndSilentHold(t *testing.T) {
	for phase := mila.OrbWorking; phase <= mila.OrbPaused; phase++ {
		t.Run(fmt.Sprint(phase), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(mila.Theme(true))
				ui.Column(c).Fill().Padding(16).Children(func() {
					mila.ParticleOrb(c, mila.ParticleOrbOptions{Size: 144, Phase: phase, Active: true})
				})
			}, 176, 176)
			before := append([]byte(nil), tt.Image().Pix...)
			for range 20 {
				img := tt.Image()
				background := img.RGBAAt(0, 0)
				left, top, right, bottom := 176, 176, 0, 0
				for y := range 176 {
					for x := range 176 {
						if img.RGBAAt(x, y) != background {
							left, top, right, bottom = min(left, x), min(top, y), max(right, x), max(bottom, y)
						}
					}
				}
				width, height := right-left+1, bottom-top+1
				if width-height > 2 || height-width > 2 {
					t.Fatalf("sphere became noncircular: width=%d height=%d phase=%d", width, height, phase)
				}
				tt.Advance(50 * time.Millisecond)
			}
			if phase == mila.OrbResting && !bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("silent sphere moved instead of holding its pose")
			}
		})
	}
}
