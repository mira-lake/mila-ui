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

func TestDotFootprintCycleAndNativeSamples(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			ref := working.MetricsRef{Round: "4", Window: "sample"}
			o := working.BarOptions{Visible: true, Status: "Working", AnimateActivity: true, Activity: working.ActivityCodex,
				MetricsOptions: working.MetricsOptions{Slot: ref, Snapshot: working.MetricsSnapshot{Ref: ref, Metrics: []working.Metric{
					{ID: "elapsed", Label: "Elapsed", Value: "1m 24s", Known: true},
					{ID: "total", Label: "Total", Value: "24.8k Token", Known: true},
				}}},
			}
			builds := 0

			observe := func() working.ActivityOptions {
				return working.ActivityOptions{Variant: o.Activity, Active: o.AnimateActivity, ReduceMotion: o.ReduceMotion}
			}
			data := ui.NewSignalFunc(observe(), nil)
			tt := newWindow(t, func() {
				builds++
				ui.Current().SetTheme(theme.Theme(dark))
				ui.Column().Style(st.Size(st.Fill), st.Padding(16)).Children(func() {
					ui.Row().Style(st.Width(st.Fill), st.Height(36)).Style(st.Padding(0, 10), st.Align(st.Center)).Style(st.Gap(7)).Children(func() {
						working.WorkingActivity(data)
						ui.Text(o.Status)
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
				sampleAt(t, tt, tt.Now().Add(50*time.Millisecond))
			}
			if !changed || builds != before {
				t.Fatalf("paint-only dot did not animate independently: changed=%v builds=%d/%d", changed, before, builds)
			}
			// The exact cycle endpoint can fall between paced paint deadlines.
			// Preserve the paint-only assertion above, then sample that instant.

			if !bytes.Equal(initial, tt.Image().Pix) {
				t.Fatal("two-second cycle did not return to the original frame")
			}
			o.ReduceMotion = true
			data.Set(observe())
			tt.Frame()
			saveDotSample(t, tt, fmt.Sprintf("dot-dark-%v-static", dark))
			still := append([]byte(nil), tt.Image().Pix...)
			tt.Advance(2500*time.Millisecond - refresh)
			if !bytes.Equal(still, tt.Image().Pix) || pending(tt) {
				t.Fatal("reduced motion did not remain static")
			}
		})
	}
}

func saveDotSample(t *testing.T, tt *testkit.Harness, name string) {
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
