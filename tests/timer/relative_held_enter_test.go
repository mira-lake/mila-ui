package timer_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestRelativeTimeHeldEnterKeepsPopoverOpen(t *testing.T) {
	event := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	now := event.Add(5 * time.Minute)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			timer.RelativeTime(constTime(event), constTime(now), timer.RelativeTimeOptions{
				Label: prop.Str("Updated"),
			})
		})
	}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	h.MustFocus("Updated")
	h.KeyPress(0, ui.KeyEnter)
	if trig := h.MustAccessByRole(ui.RoleButton, "Updated"); !trig.Expanded {
		t.Fatal("RelativeTime Enter press did not open detail popover")
	}
	h.Advance(400 * time.Millisecond)
	h.KeyRepeat(0, ui.KeyEnter)
	if trig := h.MustAccessByRole(ui.RoleButton, "Updated"); !trig.Expanded {
		t.Fatal("RelativeTime first held Enter repeat toggled detail popover back closed")
	}
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)

	trig := h.MustAccessByRole(ui.RoleButton, "Updated")
	if !trig.Expanded {
		t.Fatal("RelativeTime held Enter toggled detail popover back closed")
	}

	// Fresh Enter after release closes the popover.
	h.Key(0, ui.KeyEnter)
	trig = h.MustAccessByRole(ui.RoleButton, "Updated")
	if trig.Expanded {
		t.Fatal("RelativeTime fresh Enter after release did not close detail popover")
	}
}
