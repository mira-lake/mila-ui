package toolcall_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestToolCallDisabledContracts(t *testing.T) {
	t.Run("ToolCall/disclosure", func(t *testing.T) {
		var open, busy *ui.Signal[bool]
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				open = ui.NewSignal(false)
				busy = ui.NewSignal(false)
				ui.Watch(open.Get, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return toolcall.ToolCall(open, toolcall.Options{
					Style:     toolcall.Outlined,
					Name:      prop.Str("Edit"),
					Summary:   prop.Str("main.go"),
					Status:    prop.Str("Done"),
					Icon:      icons.FilePenLine(),
					Busy:      busy.Get,
					Succeeded: func() bool { return !busy.Get() },
					Detail:    func() { ui.Text("Diff") },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickRole(ui.RoleDisclosure, "Edit main.go Done")
			},
			Fires: func() int { return toggles },
		})
	})

	t.Run("ToolCall/summary_and_trailing_actions", func(t *testing.T) {
		var open *ui.Signal[bool]
		clicks := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				open = ui.NewSignal(false)
				return toolcall.ToolCall(open, toolcall.Options{
					Style:            toolcall.Outlined,
					Name:             prop.Str("Edit"),
					Summary:          prop.Str("main.go"),
					Status:           prop.Str("Done"),
					Icon:             icons.FilePenLine(),
					Succeeded:        prop.True,
					OpenSummaryLabel: prop.Str("Open main.go"),
					OnOpenSummary:    func() { clicks++ },
					TrailingAction: func() *toolcall.Action {
						return &toolcall.Action{
							Icon:    icons.FileDiff(),
							Label:   "Open diff",
							OnClick: func() { clicks++ },
						}
					},
					Detail: func() { ui.Text("Diff") },
				})
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickRole(ui.RoleButton, "Open main.go")
				h.MustClickRole(ui.RoleButton, "Open diff")
			},
			Fires: func() int { return clicks },
		})
	})

	t.Run("Group/disclosure_and_filters", func(t *testing.T) {
		var state *toolcall.GroupState
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				state = toolcall.NewGroupState()
				ui.Watch(state.IsOpen, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return toolcall.Group(state, toolcall.GroupOptions{
					Header: toolcall.Options{
						Name:      prop.Str("Process"),
						Summary:   prop.Str("2 calls"),
						Status:    prop.Str("Done"),
						Succeeded: prop.True,
					},
					Filters: func() []toolcall.GroupFilter {
						return []toolcall.GroupFilter{{ID: "read", Label: "Read", Count: 2}}
					},
					Rows: func() { ui.Text("Row") },
				})
			},
			Trigger: func(h *testkit.Harness) {
				r := h.MustAccessByRole(ui.RoleDisclosure, "Process 2 calls Done").Bounds
				h.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H/2})
			},
			Fires: func() int { return toggles },
		})
	})

	t.Run("Recap/disclosure", func(t *testing.T) {
		var state *toolcall.RecapState
		var busy *ui.Signal[bool]
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				state = toolcall.NewRecapState()
				busy = ui.NewSignal(false)
				ui.Watch(state.IsExpanded, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return toolcall.Recap(state, toolcall.Options{
					Name:    prop.Str("/recap"),
					Summary: prop.Str("Summary"),
					Status:  prop.Str("Done"),
					Busy:    busy.Get,
					Detail:  func() { ui.Text("Recap body") },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				busy.Set(true)
				h.Frame()
				busy.Set(false)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickRole(ui.RoleDisclosure, "/recap Summary Done")
			},
			Fires: func() int { return toggles },
		})
	})
}
