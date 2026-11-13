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

func TestCodexDotFootprintCycleAndNativeSamples(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			ref := workingcore.MetricsRef{Round: "4", Window: "sample"}
			o := workingcore.WorkingBarOptions{Visible: true, Status: "Working", AnimateActivity: true, Activity: workingcore.WorkingCodex,
				MetricsOptions: workingcore.MetricsOptions{Slot: ref, Snapshot: workingcore.MetricsSnapshot{Ref: ref, Metrics: []workingcore.Metric{
					{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Known: true},
					{ID: "total", Label: "Total", Value: "24.8k Token", Known: true},
				}}},
			}
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(16).Children(func() {
					ui.Row(c).FillWidth().Height(36).Padding(0, 10).AlignItems(ui.Center).Gap(7).Children(func() {
						workingcore.WorkingActivity(c, workingcore.WorkingActivityOptions{Variant: o.Activity, Active: o.AnimateActivity, ReduceMotion: o.ReduceMotion})
						ui.Text(c, o.Status)
					})
				})
			}, 480, 72)
			initial := append([]byte(nil), tt.Image().Pix...)
			before := builds
			changed := false
			for frame := range 40 {
				img := tt.Image()
				changed = changed || !bytes.Equal(initial, img.Pix)
				for y := range 72 {
					for x := range 480 {
						if x >= 36 && x < 44 && y >= 30 && y < 38 {
							continue
						}
						i := img.PixOffset(x, y)
						if !bytes.Equal(initial[i:i+4], img.Pix[i:i+4]) {
							t.Fatalf("dot changed its footprint or neighboring content at (%d,%d)", x, y)
						}
					}
				}
				saveDotSample(t, tt, fmt.Sprintf("dot-dark-%v-%02d", dark, frame))
				tt.Advance(50 * time.Millisecond)
			}
			if !changed || builds != before {
				t.Fatalf("paint-only dot did not animate independently: changed=%v builds=%d/%d", changed, before, builds)
			}
			if !bytes.Equal(initial, tt.Image().Pix) {
				t.Fatal("two-second cycle did not return to the original frame")
			}
			o.ReduceMotion = true
			tt.Frame()
			saveDotSample(t, tt, fmt.Sprintf("dot-dark-%v-static", dark))
			still := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(2500 * time.Millisecond)
			if !bytes.Equal(still, tt.Image().Pix) || tt.FramePending() {
				t.Fatal("reduced motion did not remain static")
			}
		})
	}
}

func saveDotSample(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if dir := os.Getenv("WORKING_DOT_EVIDENCE"); dir != "" {
		file, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := png.Encode(file, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}
