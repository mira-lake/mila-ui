package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHoverCardZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var scope hovercard.Scope
	t.Cleanup(scope.Dismiss)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			ui.Show(mounted, func() {
				trigger := ui.Button("service.go").Key("hc-trigger")
				hovercard.HoverCard(trigger, hovercard.Options{
					ID:    "service-preview",
					Scope: &scope,
				}, func() {
					hovercard.Summary(hovercard.SummaryOptions{
						Icon:      icons.FileCode(),
						Title:     prop.Str("service.go"),
						Subtitle:  prop.Str("internal/app/service.go"),
						Monospace: true,
						Body:      prop.Str("Coordinates request lifecycle and clean shutdown."),
					})
				})
			})
		})
	}, testkit.WithSize(640, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Hover the trigger past the open delay to reveal the popup, settle, and verify zero idle repaints.
	info := h.MustAccessByRole(ui.RoleButton, "service.go")
	h.MoveTo(testkit.AccessCenter(info))
	h.Advance(hovercard.DefaultOpenDelay + 40*time.Millisecond)
	testkit.Settle(t, h, 120)
	if !scope.IsOpen() || !h.HasText("internal/app/service.go") {
		t.Fatalf("HoverCard did not open: open=%t texts=%v", scope.IsOpen(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Unmount while the hovercard popup is open.
	testkit.AssertCleanUnmount(t, h, mounted)
	scope.Dismiss()
}
