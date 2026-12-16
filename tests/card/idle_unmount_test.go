package card_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCardZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	cardOpen := ui.NewSignal(false)
	callOpen := ui.NewSignal(false)
	groupState := card.NewToolGroupState()
	t.Cleanup(groupState.Dismiss)
	recapState := card.NewRecapState()

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					card.ExpandableCard(cardOpen, card.ExpandableCardOptions{
						Title: prop.Str("Release notes"),
					}, func() {
						ui.Text("All integration checks passed.")
					}).Key("expandable-idle")

					card.ToolCall(callOpen, card.ToolCallOptions{
						Name:      prop.Str("Read"),
						Summary:   prop.Str("router.go"),
						Status:    prop.Str("Done"),
						Icon:      icons.FileCode(),
						Succeeded: prop.True,
						Detail: func() {
							ui.Text("Loaded 142 lines.")
						},
					}).Key("toolcall-idle")

					card.ToolGroup(groupState, card.ToolGroupOptions{
						Header: card.ToolCallOptions{
							Name:      prop.Str("Checks"),
							Summary:   prop.Str("2 steps"),
							Status:    prop.Str("Done"),
							Succeeded: prop.True,
						},
						Rows: func() {
							ui.Text("Step 1 completed")
						},
					}).Key("toolgroup-idle")

					card.Recap(recapState, card.ToolCallOptions{
						Name:      prop.Str("Summary"),
						Summary:   prop.Str("3 files inspected"),
						Status:    prop.Str("Done"),
						Succeeded: prop.True,
						Detail: func() {
							ui.Text("Recap details ready.")
						},
					}).Key("recap-idle")
				})
			})
		})
	}, testkit.WithSize(560, 520))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Expand cards, settle disclosure animations, and verify zero idle repaints.
	h.MustClick("Release notes")
	callOpen.Set(true)
	groupState.SetOpen(true)
	recapState.SetExpanded(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	if !cardOpen.Peek() || !h.HasText("All integration checks passed.") || !h.HasText("Loaded 142 lines.") {
		t.Fatalf("cards did not expand cleanly: open=%t texts=%v", cardOpen.Peek(), h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
	groupState.Dismiss()
}

func TestCardBusyToolCallCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	callOpen := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				card.ToolCall(callOpen, card.ToolCallOptions{
					Name:    prop.Str("Build"),
					Summary: prop.Str("Compiling packages"),
					Status:  prop.Str("Running"),
					Busy:    prop.True,
				}).Key("busy-toolcall")
			})
		})
	}, testkit.WithSize(480, 160))

	// Step several frames while the busy outline/spinner ticks, then unmount cleanly.
	h.SettleFrames(10)
	testkit.AssertCleanUnmount(t, h, mounted)
}
