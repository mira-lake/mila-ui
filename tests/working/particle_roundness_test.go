package working_test

import (
	"bytes"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func TestParticleOrbSphericalSilhouetteAndSilentHold(t *testing.T) {
	for phase := workingcore.OrbWorking; phase <= workingcore.OrbPaused; phase++ {
		t.Run(fmt.Sprint(phase), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Padding(16).Children(func() {
					workingcore.ParticleOrb(c, workingcore.ParticleOrbOptions{Size: 144, Phase: phase, Active: true})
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
			if phase == workingcore.OrbResting && !bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("silent sphere moved instead of holding its pose")
			}
		})
	}
}
