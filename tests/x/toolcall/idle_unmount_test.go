package toolcall_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestToolCallZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	callOpen := ui.NewSignal(false)
	groupState := toolcall.NewGroupState()
	t.Cleanup(groupState.Dismiss)
	recapState := toolcall.NewRecapState()

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					toolcall.ToolCall(callOpen, toolcall.Options{
						Name:      prop.Str("Read"),
						Summary:   prop.Str("router.go"),
						Status:    prop.Str("Done"),
						Icon:      icons.FileCode(),
						Succeeded: prop.True,
						Detail: func() {
							ui.Text("Loaded 142 lines.")
						},
					}).Key("toolcall-idle")

					toolcall.Group(groupState, toolcall.GroupOptions{
						Header: toolcall.Options{
							Name:      prop.Str("Checks"),
							Summary:   prop.Str("2 steps"),
							Status:    prop.Str("Done"),
							Succeeded: prop.True,
						},
						Rows: func() {
							ui.Text("Step 1 completed")
						},
					}).Key("toolgroup-idle")

					toolcall.Recap(recapState, toolcall.Options{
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

	// Expand rows, settle disclosure animations, and verify zero idle repaints.
	callOpen.Set(true)
	groupState.SetOpen(true)
	recapState.SetExpanded(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("Loaded 142 lines.") {
		t.Fatalf("tool call did not expand cleanly: texts=%v", h.Texts())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
	groupState.Dismiss()
}

func TestBusyToolCallCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	callOpen := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				toolcall.ToolCall(callOpen, toolcall.Options{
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
