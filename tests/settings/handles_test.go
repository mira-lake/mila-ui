package settings_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/settings"
)

func TestSubNavRemountPreservesLifecycleAndCallerScroll(t *testing.T) {
	for _, tc := range []struct {
		name     string
		height   float32
		useState bool
	}{
		{name: "unbounded"},
		{name: "bounded", height: 180},
		{name: "caller scroll", height: 180, useState: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var callerScroll *ui.ScrollState
			if tc.useState {
				callerScroll = ui.NewScrollState()
			}
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					settings.SubNavLayout(nil, []settings.SubNavItem{{ID: "general", Label: "General"}},
						settings.SubNavOptions{ViewportHeight: tc.height, Scroll: callerScroll}, func(string) {
							ui.Box().Style(s.Width(s.Fill), s.Height(400))
						})
				}, func() {
					if callerScroll != nil {
						ui.ScrollView().Style(s.Height(100)).TrackScroll(callerScroll).Children(func() {
							ui.Box().Style(s.Width(s.Fill), s.Height(400))
						})
					}
				})
			}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
			h.SettleFrames(2)

			if callerScroll != nil {
				callerScroll.ScrollTo(0, 60)
				h.SettleFrames(2)
			}

			for i := range 12 {
				mounted.Set(false)
				h.SettleFrames(2)
				if h.HasText("General") {
					t.Fatalf("cycle %d: navigation stayed mounted", i+1)
				}
				mounted.Set(true)
				h.SettleFrames(2)
				if !h.HasText("General") {
					t.Fatalf("cycle %d: navigation failed to remount", i+1)
				}
				if callerScroll != nil && callerScroll.Y() != 60 {
					t.Fatalf("cycle %d: restored scroll offset = %v, want 60", i+1, callerScroll.Y())
				}
				if h.FrameRequested() || h.Timers() != 0 {
					t.Fatalf("cycle %d: remount left active work: frame=%v timers=%d", i+1, h.FrameRequested(), h.Timers())
				}
			}
		})
	}
}
