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

func TestWorkingOrbNativeStatesAndFootprint(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for phase := working.OrbWorking; phase <= working.OrbPaused; phase++ {
			t.Run(fmt.Sprintf("dark-%v-phase-%d", dark, phase), func(t *testing.T) {
				builds := 0
				tt := newWindow(t, func() {
					builds++
					ui.Current().SetTheme(theme.Theme(dark))
					ui.Column().Style(st.Size(st.Fill), st.Padding(16)).Children(func() {
						ui.Row().Style(st.Width(st.Fill), st.Height(36)).Style(st.Padding(0, 10), st.Align(st.Center)).Style(st.Gap(7)).Children(func() {
							working.WorkingActivity(true, working.ActivityOptions{Variant: working.ActivityOrb, OrbPhase: phaseOf(phase)})
							ui.Text([...]string{"Working", "Thinking", "Ready", "Paused"}[phase])
						})
					})
				}, 320, 72)
				initial := append([]byte(nil), tt.Image().Pix...)
				base := tt.Image()
				background := base.RGBAAt(58, 34)
				haloVisible := false
				for y := 20; y < 48; y++ {
					for x := 26; x < 54; x++ {
						dx, dy := float64(x)+.5-40, float64(y)+.5-34
						if dx*dx+dy*dy > 121 && base.RGBAAt(x, y) != background {
							haloVisible = true
						}
					}
				}
				if !haloVisible {
					t.Fatal("orb has no visible light outside its fixed 20-DIP core")
				}
				count, changed := builds, false
				frames := 60
				if phase >= working.OrbResting {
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
					tt.Advance(50*time.Millisecond - refresh)
				}
				if phase < working.OrbResting && !changed || builds != count {
					t.Fatalf("paint-only motion failed: changed=%v builds=%d/%d", changed, count, builds)
				}
				if phase >= working.OrbResting {
					tt.Advance(2*time.Second - refresh)
					if !bytes.Equal(initial, tt.Image().Pix) || pending(tt) {
						t.Fatal("static phase kept requesting frames")
					}
				}
			})
		}
	}
}

func BenchmarkWorkingActivityPaint(b *testing.B) {
	for _, variant := range []working.ActivityVariant{working.ActivityCodex, working.ActivityOrb} {
		b.Run(fmt.Sprint(variant), func(b *testing.B) {
			tt := newWindow(b, func() {
				ui.Current().SetTheme(theme.Theme(true))
				working.WorkingActivity(true, working.ActivityOptions{Variant: variant})
			}, 28, 28)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(40*time.Millisecond - refresh)
			}
		})
	}
}

// A single turn of the front fold is only a partial turn of the rear fold
// and halo highlights. Compare consecutive paints across that first seam.
func TestWorkingOrbPaintIsContinuousAcrossFrontFoldTurn(t *testing.T) {
	builds := 0
	tt := newWindow(t, func() {
		builds++
		ui.Current().SetTheme(theme.Theme(true))
		working.WorkingBar(barData(working.BarData{
			Visible: true, Status: "Working", Execution: working.ExecutionWorking,
			AnimateActivity: true,
		}), working.BarOptions{Activity: working.ActivityOrb})
	}, 320, 72)
	// The orb starts at -28 degrees and reaches 360 at 8.435 seconds.
	tt.Advance(8350*time.Millisecond - refresh)
	count := builds
	previous := append([]byte(nil), tt.Image().Pix...)
	var changes [3]int
	for i := range changes {
		tt.Advance(50*time.Millisecond - refresh)
		img := tt.Image()
		// Restrict the comparison to the marker slot, independent of the word wave.
		for y := 4; y < 32; y++ {
			for x := 9; x < 37; x++ {
				index := img.PixOffset(x, y)
				for _, channel := range []int{0, 1, 2} {
					delta := int(img.Pix[index+channel]) - int(previous[index+channel])
					changes[i] += max(delta, -delta)
				}
			}
		}
		copy(previous, img.Pix)
	}
	if builds != count {
		t.Fatal("the marker rebuilt its host while turning")
	}
	if changes[0] == 0 || changes[2] == 0 || changes[1] > 3*max(changes[0], changes[2]) {
		t.Fatalf("uneven RGB changes across the orb's first turn: %v", changes)
	}
	t.Logf("orb RGB changes across first turn: %v", changes)
}

func TestOLEDWorkingHighlights(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	for _, variant := range []working.ActivityVariant{working.ActivityOrb, working.ActivityCodex} {
		tt := newWindow(t, func() {
			theme.AdoptAppearance(app)
			ui.Box().Style(st.Size(st.Fill), st.Background(app.Theme.Background)).Style(st.Align(st.Center), st.Justify(st.Center)).Children(func() {
				working.WorkingActivity(false, working.ActivityOptions{Variant: variant})
			})
		}, 40, 40, testkit.WithReduceMotion(true))
		img := tt.Image()
		if variant == working.ActivityCodex {
			// Symmetric core samples isolate the upper-left sheen from the base ink.
			lit, unlit := img.RGBAAt(18, 18), img.RGBAAt(21, 21)
			if lit.R <= unlit.R {
				t.Errorf("dot highlight %v is no brighter than its opposite face %v", lit, unlit)
			}
			continue
		}
		var brightest uint8
		for y := 13; y < 27; y++ {
			for x := 13; x < 27; x++ {
				brightest = max(brightest, img.RGBAAt(x, y).R)
			}
		}
		if brightest < 170 {
			t.Errorf("orb reflection peaks at %d on black", brightest)
		}
	}
}
