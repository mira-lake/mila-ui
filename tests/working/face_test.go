package working_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
	"time"
)

func TestWorkingFaceTransitionRetainsGeometryAndDetails(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var handle ui.Handle
		ref := workingcore.MetricsRef{Round: "1", Window: "face"}
		o := workingcore.WorkingBarOptions{Visible: true, Status: "Working", AnimateActivity: true, MetricsOptions: workingcore.MetricsOptions{Slot: ref, Snapshot: workingcore.MetricsSnapshot{Ref: ref, Metrics: []workingcore.Metric{{ID: "total", Label: "Total", Value: "42", Known: true}}}}}
		tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(theme.Theme(dark)); workingcore.WorkingBar(c, o).Bind(&handle) }, 390, 72)
		button, ok := tt.AccessByRole(ui.RoleButton, "详情")
		if !ok {
			t.Fatal("missing detail")
		}
		bounds := button.Bounds
		active := tt.Image().RGBAAt(0, 18)
		o.AnimateActivity = false
		o.Status = "上一轮"
		o.Snapshot.Terminal = true
		tt.Frame()
		if tt.Image().RGBAAt(0, 18) != active {
			t.Fatal("face snapped instead of transitioning")
		}
		tt.Advance(150 * time.Millisecond)
		middle := tt.Image().RGBAAt(0, 18)
		tt.Advance(250 * time.Millisecond)
		quiet := tt.Image().RGBAAt(0, 18)
		if quiet == active || middle == active || middle == quiet {
			t.Fatal("active-to-quiet border did not progress continuously")
		}
		next, _ := tt.AccessByRole(ui.RoleButton, "详情")
		if next.Bounds != bounds || tt.FramePending() {
			t.Fatal("quiet transition moved detail or failed to settle")
		}
		tt.ClickAt(next.Bounds.X+next.Bounds.W/2, next.Bounds.Y+next.Bounds.H/2)
		if !tt.HasText("42") {
			t.Fatal("quiet face lost the original details")
		}
	}
}
