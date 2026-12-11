package heatmap_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
					Unit:         "events",
					DisabledFunc: func() bool { return activeSig.Get() && tc.disabled },
					LoadingFunc:  func() bool { return activeSig.Get() && tc.loading },
					ErrorFunc: func() string {
						if activeSig.Get() {
							return tc.errText
						}
						return ""
					},
				}
				ui.Column().Style(s.Size(s.Fill)).Disabled(func() bool { return activeSig.Get() && tc.ancestor }).Children(func() {
					heatmap.ActivityHeatmap(&st, o)
				})
			}, testkit.WithSize(560, 260))
			h.Frame()
			if !framePending(h) {
				t.Fatal("expected active wave before making heatmap unavailable")
			}
			activeSig.Set(true)
			h.Frame()
			if framePending(h) {
				t.Fatalf("heatmap (%s) kept scheduling frames while unavailable", tc.name)
			}
			snap := bytes.Clone(h.Image().Pix)
			h.Advance(300 * time.Millisecond)
			if framePending(h) || !bytes.Equal(snap, h.Image().Pix) {
				t.Fatalf("heatmap (%s) continued animating while unavailable", tc.name)
			}
		})
	}
}
