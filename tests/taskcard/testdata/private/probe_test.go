package taskcard

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHostProbeCoalescesReverseSampleInFlight(t *testing.T) {
	mode := ui.NewSignal(theme.AppearanceLight)
	var probe *hostProbe
	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		host := ui.Box()
		probe = attachHostProbe(ui.Current(), host, nil)
	}, 200, 100)
	t.Cleanup(tt.Close)
	tt.Frame()

	dark := *theme.Theme(true)
	probe.recordSample(true, true, dark)
	if !probe.pending {
		t.Fatal("expected in-flight post after divergent sample")
	}
	probe.recordSample(false, false, ui.Theme{})
	if probe.pending {
		t.Fatal("expected A->B->A reverse sample to cancel in-flight post")
	}
	tt.Frame()
	if probe.Disabled().Peek() || probe.palette.Override.Peek() != nil {
		t.Fatalf("stale in-flight sample committed: dis=%v ov=%v", probe.Disabled().Peek(), probe.palette.Override.Peek())
	}
}
