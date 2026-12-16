package heatmap_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestActivityHeatmapUnavailableMidWaveSettlesImmediately(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ancestor bool
		disabled bool
		loading  bool
		errText  string
	}{
		{"root disabled", false, true, false, ""},
		{"ancestor disabled", true, false, false, ""},
		{"loading", false, false, true, ""},
		{"error", false, false, false, "Offline"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st heatmap.ActivityHeatmapState
			if err := st.Replace("2025-01-01", "2025-03-31", []heatmap.HeatmapDay{
				{Date: "2025-01-10", Value: 12},
				{Date: "2025-02-14", Value: 48},
			}); err != nil {
				t.Fatal(err)
			}
			activeSig := ui.NewSignal(false)
			h := testkit.New(t, func() {
				o := heatmap.ActivityHeatmapOptions{
					Unit:    prop.Str("events"),
					Loading: func() bool { return activeSig.Get() && tc.loading },
					Error: func() string {
						if activeSig.Get() {
							return tc.errText
						}
						return ""
					},
				}
				ui.Column().Style(s.Size(s.Fill)).Disabled(func() bool { return activeSig.Get() && tc.ancestor }).Children(func() {
					heatmap.ActivityHeatmap(&st, o).Disabled(func() bool { return activeSig.Get() && tc.disabled })
				})
			}, testkit.WithSize(560, 260))
			h.Frame()
			if !testkit.MotionPending(h) {
				t.Fatal("expected active wave before making heatmap unavailable")
			}
			activeSig.Set(true)
			h.Frame()
			if h.Animating() || h.Timers() > 0 {
				t.Fatalf("heatmap (%s) kept animating/timers while unavailable", tc.name)
			}
			h.Frame()
			if testkit.MotionPending(h) {
				t.Fatalf("heatmap (%s) kept scheduling frames while unavailable", tc.name)
			}
			snap := bytes.Clone(h.Image().Pix)
			h.Advance(300 * time.Millisecond)
			if testkit.MotionPending(h) || !bytes.Equal(snap, h.Image().Pix) {
				t.Fatalf("heatmap (%s) continued animating while unavailable", tc.name)
			}
		})
	}
}

func TestActivityHeatmapDisabledContract(t *testing.T) {
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			var st heatmap.ActivityHeatmapState
			mustReplace(t, &st, "2025-01-01", "2025-01-14", []heatmap.HeatmapDay{
				{Date: "2025-01-05", Value: 4},
			})
			return heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
				Label: prop.Str("Activity"),
				OnSelect: func(heatmap.HeatmapDay) {
					fires++
				},
			})
		},
		Trigger: func(h *testkit.Harness) {
			if cell, ok := h.AccessByRole(ui.RoleButton, "2025-01-05 · 4"); ok && cell.Bounds.W > 0 && cell.Bounds.H > 0 {
				h.ClickAt(testkit.AccessCenter(cell))
			}
		},
		Fires: func() int { return fires },
	})
}
