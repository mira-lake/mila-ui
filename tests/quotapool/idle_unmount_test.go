package quotapool_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/quotapool"
)

func TestQuotaPoolZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st quotapool.RailState
	t.Cleanup(st.Close)

	pools := samplePools()
	poolsSig := ui.NewSignalFunc(pools, nil)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
					quotapool.Rail(&st, poolsSig, quotapool.RailOptions{
						Label: prop.Str("Subscription pools"),
					}).Key("quotapool-rail-idle")
					quotapool.Indicator(staticPool(pools[0]), quotapool.IndicatorOptions{
						Label: prop.Str("Aurora pool"),
					}).Key("quotapool-indicator-idle")
				})
			})
		})
	}, testkit.WithSize(520, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Open a detail card, verify it is visible and settles with zero idle repaints, then unmount while open.
	st.Open("aurora")
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("5-hour window") {
		t.Fatal("QuotaPool detail card did not open before idle/unmount check")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Close()
}
