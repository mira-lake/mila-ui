package meter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/meter"
)

func TestMeterZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := meter.NewContextCapacityState(meter.ContextSnapshot{
		Readable:             true,
		Scope:                "Session",
		Basis:                "Confirmed snapshot",
		At:                   "12:00 UTC",
		Used:                 meter.ContextAmount{Amount: 64000, Known: true, Text: "64K"},
		Window:               meter.ContextAmount{Amount: 200000, Known: true, Text: "200K"},
		Remaining:            meter.ContextAmount{Amount: 136000, Known: true, Text: "136K"},
		Percent:              "32%",
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "system", Name: "System", Percent: "7%", Value: meter.ContextAmount{Amount: 14000, Known: true, Text: "14K"}},
			{ID: "messages", Name: "Messages", Percent: "25%", Value: meter.ContextAmount{Amount: 50000, Known: true, Text: "50K"}},
		},
	})
	t.Cleanup(st.Dismiss)

	segments := []meter.UsageSegment{
		{ID: "code", Label: "Code", Value: 42},
		{ID: "docs", Label: "Docs", Value: 18},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Gap(16), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
					meter.ContextCapacity(st, meter.ContextCapacityOptions{}).Key("context-capacity-idle")
					meter.UsageMeter(60.0, 100.0, meter.UsageMeterOptions{
						Label:    prop.Str("Storage usage"),
						Unit:     prop.Str("GB"),
						Segments: func() []meter.UsageSegment { return segments },
					}).Key("usage-meter-idle")
				})
			})
		})
	}, testkit.WithSize(520, 480))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open the context capacity breakdown popover, verify it is visible and settles with zero idle repaints, then unmount while open.
	st.SetOpen(true)
	st.SetExpanded(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	if !st.Open() || !h.HasText("64K") || !h.HasText("System") {
		t.Fatalf("ContextCapacity popover did not open before idle/unmount check: open=%t texts=%v", st.Open(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Dismiss()
}
