package settings_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisclosureResetReturnsToTrigger(t *testing.T) {
	expanded := ui.NewSignal(false)
	h := testkit.New(t, func() {
		modified := ui.NewSignal(true)
		settings.DisclosureRow(expanded, settings.DisclosureRowOptions{
			Title:      prop.Str("Advanced"),
			Modified:   modified.Get,
			ResetLabel: prop.Str("Reset"),
			OnReset:    func() { modified.Set(false) },
		}, func() { ui.Text("body") })
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Advanced · Reset")
	h.KeyPress(0, ui.KeyEnter)
	h.SettleFrames(3)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.SettleFrames(4)
	if !h.Focused("Advanced") || expanded.Peek() {
		t.Fatal("expected focus on Advanced")
	}
}

func TestTintResetReturnsToSlider(t *testing.T) {
	h := testkit.New(t, func() {
		settings.TintRow(nil, ui.NewSignal(theme.TintPercent(60)), settings.TintRowOptions{
			Title:      prop.Str("Tint"),
			ResetLabel: prop.Str("Reset"),
		})
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	h.MustFocus("Tint · Reset")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)
	if !h.Focused("Tint") {
		t.Fatal("expected focus on Tint")
	}
}
