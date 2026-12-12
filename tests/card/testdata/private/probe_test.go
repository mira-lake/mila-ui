package card

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHostProbeCoalescesReverseSampleInFlight(t *testing.T) {
	var (
		probe       *hostProbe
		ovChanges   int
		lastHasOv   bool
		darkNative  = *theme.Theme(true)
		lightNative = *theme.Theme(false)
	)
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		root := ui.Box()
		probe = attachHostProbe(root, nil)
		ui.Watch(probe.overrideSig.Get, func(v, _ *ui.Theme) {
			ovChanges++
			lastHasOv = v != nil
		})
	}, 200, 100)
	defer tt.Close()

	// Reset change counter after initial Watch run.
	ovChanges = 0

	// Simulate A -> B -> A while c.Post is in flight by verifying recordThemeSample
	// updates latestHasOv / latestOv BEFORE early-return when pending.
	probe.recordThemeSample(true, darkNative)
	if !probe.pending {
		t.Fatal("expected first diverging sample to arm pending post")
	}
	// Reverse sample back to A while post is still pending.
	probe.recordThemeSample(false, lightNative)
	if probe.latestHasOv {
		t.Fatalf("reverse sample did not update latest snapshot: latestHasOv=%v", probe.latestHasOv)
	}
	// Flush posted callbacks via tester frame.
	tt.Frame()
	if probe.pending {
		t.Fatal("pending flag did not clear after frame")
	}
	if probe.overrideSig.Peek() != nil {
		t.Fatalf("A->B->A coalescing committed stale intermediate B: ov=%v", probe.overrideSig.Peek())
	}
	if ovChanges != 0 || lastHasOv {
		t.Fatalf("A->B->A coalescing triggered spurious commits: ovChanges=%d", ovChanges)
	}
}
