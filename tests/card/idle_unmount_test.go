package card_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCardZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	cardOpen := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					card.ExpandableCard(cardOpen, card.ExpandableCardOptions{
						Title: prop.Str("Release notes"),
					}, func() {
						ui.Text("All integration checks passed.")
					}).Key("expandable-idle")
				})
			})
		})
	}, testkit.WithSize(560, 260))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Expand card, settle disclosure animation, and verify zero idle repaints.
	h.MustClick("Release notes")
	h.Frame()
	testkit.Settle(t, h, 120)
	if !cardOpen.Peek() || !h.HasText("All integration checks passed.") {
		t.Fatalf("card did not expand cleanly: open=%t texts=%v", cardOpen.Peek(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}
