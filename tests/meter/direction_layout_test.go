package meter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
)

func TestCompactionPulseTracksPaintedPrefixInRTL(t *testing.T) {
	v := windowSnapshot(false)
	v.Compaction = meter.ContextCompaction{
		Phase:   meter.ContextCompactionRunning,
		Targets: []meter.ContextCompactionTarget{{CategoryID: "messages", Amount: 10000}},
	}
	st := meter.NewContextCapacityState(v)
	st.SetWindowExpanded(false)
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(s.Fill), s.Overflow(s.ScrollBoth)).
			TrackScroll(scroll).Scrollbars(false).Children(func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Width(420), s.NoShrink(true)).Children(func() {
				meter.ContextWindow(st, meter.ContextWindowOptions{})
			})
		})
	}, testkit.WithSize(120, 120))
	// Messages moves to the right, but its compaction strip still starts
	// at the physical left edge of the segment.
	for _, x := range []float32{100, 300, 100} {
		scroll.ScrollTo(x, 0)
		h.Frame()
		if got, want := hasPendingWork(h.Tester), x == 100; got != want {
			t.Fatalf("scroll x=%v: pulse active=%v, want %v", scroll.X(), got, want)
		}
	}
}
