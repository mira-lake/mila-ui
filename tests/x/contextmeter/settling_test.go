package contextmeter_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestMeterRollStop(t *testing.T) {
	for _, form := range []string{"percent", "summary"} {
		t.Run(form, func(t *testing.T) {
			testkit.AssertMeterRollStop(t, motion.SpringNumericMetric.Spring.SettleTime(), func(used *ui.Signal[float64]) ui.Element {
				snap := func() contextmeter.ContextSnapshot {
					return contextmeter.ContextSnapshot{
						Used:   contextmeter.ContextAmount{Known: true, Amount: used.Get()},
						Window: contextmeter.ContextAmount{Known: true, Amount: 100},
					}
				}

				if form == "percent" {
					return contextmeter.ContextPercent(snap)
				}
				return contextmeter.ContextUsage(snap, nil)
			})
		})
	}
}

func TestMeterStaticReadingChanges(t *testing.T) {
	t.Run("percent", func(t *testing.T) {
		s := windowSnapshot(false)
		v := ui.NewSignalFunc(s, nil)
		h := testkit.New(t, func() { contextmeter.ContextPercent(v.Get) })
		tt := h.Tester
		tt.Frame()
		s.Used.Amount++
		v.Set(s)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "same rounded digits")
		s.Used.Amount *= 2
		v.Set(s)
		tt.Frame()
		if !tt.Animating() {
			t.Fatal("missing roll before format change")
		}
		s.Percent = "custom"
		v.Set(s)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "format only")
		if !tt.HasText("custom") {
			t.Fatal("missing host format")
		}
		s.Used.Known = false
		v.Set(s)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "unknown")
		s.Used.Known = true
		v.Set(s)
		tt.Frame()
		testkit.RequireMeterIdle(t, tt, "first known")
	})
}
