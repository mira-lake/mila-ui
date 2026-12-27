package toolbar

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
)

func TestBadgeBoxTargetLifetime(t *testing.T) {
	ui.TakeTurn(t)
	item := ui.NewSignal(badge.Item{Count: 1, Max: 9})
	disabled := ui.NewSignal(false)
	mounts := 0
	tt := ui.NewTester(func() {
		mountToolbarBadgeBox(item.Get, disabled.Get, func() {
			mounts++
			ui.Text("Target")
		})
	}, 320, 120)
	defer tt.Close()
	tt.Frame()
	item.Set(badge.Item{Count: 2, Max: 9})
	disabled.Set(true)
	tt.Frame()
	if target, ok := tt.AccessNamed("Target"); !ok || !target.Disabled || mounts != 1 {
		t.Fatalf("live update: target present=%v disabled=%v mounts=%d", ok, target.Disabled, mounts)
	}
	item.Set(badge.Item{Count: 2, Max: 99})
	tt.Frame()
	if target, ok := tt.AccessNamed("Target"); !ok || !target.Disabled || mounts != 2 {
		t.Fatalf("changed maximum: target present=%v disabled=%v mounts=%d", ok, target.Disabled, mounts)
	}
}
