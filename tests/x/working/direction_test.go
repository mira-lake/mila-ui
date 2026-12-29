package working_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestDiagnosticBorderAncestorDirection(t *testing.T) {
	mountView := func() (*testkit.Harness, ui.Element) {
		ref := working.MetricsRef{Session: "s", Thread: "t", Round: "4", Window: "tone"}
		snap := working.MetricsSnapshot{Ref: ref, Terminal: true, Outcome: "Completed", Metrics: []working.Metric{{ID: "hit", Label: "Cache hit", Value: "18", Unit: "%", Known: true, Tone: working.MetricToneWarning, AlertNote: "Idle gap"}}}
		var parent ui.Element
		h := testkit.New(t, func() {
			parent = ui.Column().Style(s.Size(s.Fill))
			parent.Children(func() { working.RoundMetrics(snapOf(snap), refOf(ref), working.MetricsOptions{}) })
		}, testkit.WithSize(820, 510), testkit.WithReduceMotion(true))
		h.SettleFrames(3)
		h.SetLocale("en")
		h.Frame()
		h.MustClick("Details")
		h.SettleFrames(3)
		h.MustFind("Idle gap")
		return h, parent
	}
	local, parent := mountView()
	window, _ := mountView()
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		window.SetDirection(dir)
		local.SettleFrames(3)
		window.SettleFrames(3)
		if n := testkit.DiffPixels(local.Image(), window.Image()); n != 0 {
			t.Fatalf("%v local and window rendering differ by %d pixels", dir, n)
		}
	}
}
