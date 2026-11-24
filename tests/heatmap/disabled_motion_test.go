package heatmap_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/heatmap"
)

func TestActivityHeatmapUnavailableMidWaveSettlesImmediately(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ancestor bool
		disabled bool
		loading  bool
		errText  string
	}{
		{"option disabled", false, true, false, ""},
		{"ancestor disabled", true, false, false, ""},
		{"loading", false, false, true, ""},
		{"error", false, false, false, "Offline"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s heatmap.ActivityHeatmapState
			if err := s.Replace("2025-01-01", "2025-03-31", []heatmap.HeatmapDay{
				{Date: "2025-01-10", Value: 12},
				{Date: "2025-02-14", Value: 48},
			}); err != nil {
				t.Fatal(err)
			}
			active := false
			tt := ui.NewTester(func(c *ui.Context) {
				o := heatmap.ActivityHeatmapOptions{Unit: "events"}
				if active {
					o.Disabled = tc.disabled
					o.Loading = tc.loading
					o.Error = tc.errText
				}
				ui.Column(c).Fill().Disabled(active && tc.ancestor).Children(func() {
					heatmap.ActivityHeatmap(c, &s, o)
				})
			}, 560, 260)
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("expected active wave before making heatmap unavailable")
			}
			active = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatalf("heatmap (%s) kept scheduling frames while unavailable", tc.name)
			}
			snap := bytes.Clone(tt.Image().Pix)
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() || !bytes.Equal(snap, tt.Image().Pix) {
				t.Fatalf("heatmap (%s) continued animating while unavailable", tc.name)
			}
		})
	}
}
