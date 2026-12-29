package statusbar_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
)

func TestInspectionDismissAfterFocusReturns(t *testing.T) {
	var insp statusbar.Inspection
	host := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(20), s.Padding(12)).OnShortcut(0, ui.KeyEscape, func() { host++ }).Children(func() {
			for _, name := range []string{"A", "B"} {
				statusbar.Bar([]statusbar.Segment{{ID: name, Label: "Period-" + name, Status: statusbar.Degraded}}, statusbar.Options{Label: prop.Str(name), Inspection: &insp})
			}
			statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{Inspection: &insp})
		})
	}, testkit.WithSize(480, 200), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	insp.SetPinned(statusbar.Degraded)
	h.Frame()
	p := h.MustAccessByRole(ui.RoleGroup, "A").Bounds.Center()
	h.MoveTo(p)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	h.Key(ui.Shift, ui.KeyTab)
	h.SettleFrames(2)
	if tip := h.MustAccessByRole(ui.RoleTooltip, ""); !strings.Contains(tip.Name, "Period-A") {
		t.Fatal(tip.Name)
	}
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(2)
	if tip, ok := h.AccessByRole(ui.RoleTooltip, ""); ok ||
		insp.Pinned() != statusbar.Degraded || host != 0 {
		t.Fatalf("first Escape: %q pin=%q host=%d", tip.Name, insp.Pinned(), host)
	}
	p.X++
	h.MoveTo(p)
	h.SettleFrames(2)
	_, reopened := h.AccessByRole(ui.RoleTooltip, "")
	h.Key(0, ui.KeyEscape)
	pin := insp.Pinned()
	h.Key(0, ui.KeyEscape)
	if reopened || pin != "" || host != 1 {
		t.Fatalf("reopened=%v pinAfterSecond=%q hostAfterThird=%d", reopened, pin, host)
	}
}
