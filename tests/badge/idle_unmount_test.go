package badge_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestBadgeZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	count := ui.NewSignal(5)
	invisible := ui.NewSignal(false)
	presence := ui.NewSignal(badge.PresenceOnline)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(16), s.Padding(20)).Children(func() {
			ui.Show(mounted, func() {
				ui.Row().Style(s.Gap(20), s.Align(s.Center)).Children(func() {
					badge.Box(count.Get, badge.Options{
						Invisible: invisible.Get,
						Tone:      func() badge.Tone { return badge.Accent },
					}, func() {
						ui.Icon(icons.Mail()).Style(s.Width(24), s.Height(24)).Label("Inbox")
					}).Key("badge-box-idle")

					badge.Count(count.Get, badge.Options{
						Tone: func() badge.Tone { return badge.Danger },
					}).Key("badge-count-idle")

					badge.Text("BETA", badge.Options{
						Subtle: true,
						Tone:   func() badge.Tone { return badge.Brand },
					}).Key("badge-text-idle")

					badge.StatusBadge("Online", badge.Options{
						Presence: presence.Get,
					}).Key("badge-status-idle")

					badge.PresenceAvatar("Alex", badge.PresenceAvatarOptions{
						Presence: presence.Get,
						Shape:    badge.AvatarCircle,
					}).Key("badge-avatar-idle")
				})
			})
		})
	}, testkit.WithSize(480, 220))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Trigger count update, visibility spring, and presence update; verify settling back to zero idle repaints.
	count.Set(128)
	invisible.Set(true)
	presence.Set(badge.PresenceBusy)
	h.Frame()
	testkit.Settle(t, h, 120)
	invisible.Set(false)
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("99+") {
		t.Fatal("Badge overflow text did not update after count change")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Unmount mid visibility transition to verify clean spring teardown.
	invisible.Set(true)
	h.SettleFrames(2)
	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestBadgeUnchangedVisualRefreshZeroAllocs(t *testing.T) {
	tone := ui.NewSignal(badge.Brand)
	reads := 0
	h := testkit.New(t, func() {
		badge.Badge(badge.Options{Dot: true, Tone: func() badge.Tone {
			reads++
			return tone.Get()
		}})
	})
	testkit.Settle(t, h, 120)
	reads = 0
	const runs = 32
	if n := testing.AllocsPerRun(runs, func() {
		tone.Notify()
		h.Frame()
	}); n != 0 {
		t.Fatalf("unchanged badge visual allocated %v times per frame", n)
	}
	if reads != runs+1 {
		t.Fatalf("tone sampled %d times, want one per notification including warmup", reads)
	}
}
