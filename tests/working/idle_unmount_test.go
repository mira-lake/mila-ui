package working_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("settled-and-inactive-zero-idle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		ref := working.MetricsRef{Session: "s1", Thread: "t1", Round: "r1", Window: "w1"}
		barData := ui.NewSignalFunc(working.BarData{
			Visible:         true,
			Execution:       working.ExecutionCompleted,
			AnimateActivity: false,
			Slot:            ref,
			Snapshot: working.MetricsSnapshot{
				Ref: ref,
				Metrics: []working.Metric{
					{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "1.4s", Known: true},
					{ID: working.MetricIDTotal, Label: "Total", Value: "2.1K", Known: true},
				},
			},
		}, nil)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(480), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						working.Activity(false, working.ActivityOptions{Variant: working.ActivityOrb}).Key("activity-idle")
						working.ParticleOrb(false, working.ParticleOrbOptions{}).Key("orb-idle")
						working.ParticleRing(false, working.ParticleRingOptions{}).Key("ring-idle")
						working.Bar(barData.Get, working.BarOptions{Activity: working.ActivityOrb}).Key("bar-idle")
					})
				})
			})
		}, testkit.WithSize(560, 320))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Update settled bar data, re-settle, and verify zero idle repaints.
		next := barData.Peek()
		next.Execution = working.ExecutionReady
		barData.Set(next)
		h.Frame()
		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("reduced-motion-active-zero-idle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		ref := working.MetricsRef{Session: "s1", Thread: "t1", Round: "r2", Window: "w1"}
		data := working.BarData{
			Visible:         true,
			Execution:       working.ExecutionWorking,
			AnimateActivity: true,
			Slot:            ref,
			Snapshot: working.MetricsSnapshot{
				Ref: ref,
				Metrics: []working.Metric{
					{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "3.2s", Known: true},
				},
			},
		}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(480), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Show(mounted, func() {
					working.Activity(true, working.ActivityOptions{Variant: working.ActivityOrb}).Key("activity-reduced")
					working.ParticleOrb(true, working.ParticleOrbOptions{}).Key("orb-reduced")
					working.Bar(func() working.BarData { return data }, working.BarOptions{Activity: working.ActivityOrb}).Key("bar-reduced")
				})
			})
		}, testkit.WithSize(560, 260), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}

func TestWorkingActiveAnimationCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	ref := working.MetricsRef{Session: "s1", Thread: "t1", Round: "r3", Window: "w1"}
	data := working.BarData{
		Visible:         true,
		Execution:       working.ExecutionWorking,
		AnimateActivity: true,
		Slot:            ref,
		Snapshot: working.MetricsSnapshot{
			Ref: ref,
			Metrics: []working.Metric{
				{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "4.5s", Known: true},
			},
		},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				working.Activity(true, working.ActivityOptions{Variant: working.ActivityOrb}).Key("activity-active")
				working.ParticleOrb(true, working.ParticleOrbOptions{}).Key("orb-active")
				working.ParticleRing(true, working.ParticleRingOptions{}).Key("ring-active")
				working.Bar(func() working.BarData { return data }, working.BarOptions{Activity: working.ActivityParticles}).Key("bar-active")
			})
		})
	}, testkit.WithSize(560, 320))
	h.SetLocale("en")

	// Step several frames while continuous animations actively tick, then verify clean unmount stops all timers/frames.
	h.SettleFrames(12)
	testkit.AssertCleanUnmount(t, h, mounted)
}
