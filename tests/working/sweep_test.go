//go:build mila_enhanced

package working_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image"
	"testing"
	"time"
)

func TestWorkingSweepVisitsStatusBeforeReadingsWithoutRebuilds(t *testing.T) {
	ref := workingcore.MetricsRef{Round: "4", Window: "one-light"}
	o := workingcore.WorkingBarOptions{Visible: true, AnimateActivity: true, Execution: workingcore.ExecutionWorking, MetricsOptions: workingcore.MetricsOptions{Slot: ref, Snapshot: workingcore.MetricsSnapshot{Ref: ref, Metrics: []workingcore.Metric{{ID: "total", Label: "Total", Value: "24.8k", Unit: "Token", Known: true}}}}}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) { builds++; c.SetTheme(theme.Theme(true)); workingcore.WorkingBar(c, o) }, 700, 60)
	status, _ := tt.Find("Working")
	metric, ok := tt.AccessByRole(ui.RoleGroup, "Total 24.8k Token")
	if !ok {
		t.Fatal("missing reading group")
	}
	baseline := image.NewRGBA(tt.Image().Bounds())
	copy(baseline.Pix, tt.Image().Pix)
	changed := func(r ui.Rect) bool {
		img := tt.Image()
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				i := img.PixOffset(x, y)
				if !bytes.Equal(img.Pix[i:i+4], baseline.Pix[i:i+4]) {
					return true
				}
			}
		}
		return false
	}
	firstStatus, firstMetric := time.Duration(0), time.Duration(0)
	count := builds
	for i := 1; i <= 76; i++ {
		tt.Advance(50 * time.Millisecond)
		if firstStatus == 0 && changed(status) {
			firstStatus = time.Duration(i) * 50 * time.Millisecond
		}
		if firstMetric == 0 && changed(metric.Bounds) {
			firstMetric = time.Duration(i) * 50 * time.Millisecond
		}
	}
	if firstStatus == 0 || firstMetric < firstStatus+300*time.Millisecond || builds != count {
		t.Fatalf("sweep did not traverse the shared row: status=%s metric=%s builds=%d/%d", firstStatus, firstMetric, builds, count)
	}
	o.Execution = workingcore.ExecutionWaiting
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("held sweep kept scheduling frames after its fade")
	}
}
