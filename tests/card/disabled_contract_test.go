package card_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCardDisabledContracts(t *testing.T) {
	t.Run("ExpandableCard/framed", func(t *testing.T) {
		var open *ui.Signal[bool]
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				open = ui.NewSignal(false)
				ui.Watch(open.Get, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return card.ExpandableCard(open, card.ExpandableCardOptions{
					Title: prop.Str("Settings"),
				}, func() { ui.Text("Body") })
			},
			ChurnInternal: func(h *testkit.Harness) {
				open.Set(!open.Peek())
				h.Frame()
				open.Set(!open.Peek())
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickRole(ui.RoleDisclosure, "Settings")
			},
			Fires: func() int { return toggles },
		})
	})

	t.Run("ExpandableCard/flat", func(t *testing.T) {
		var open *ui.Signal[bool]
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				open = ui.NewSignal(false)
				ui.Watch(open.Get, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return card.ExpandableCard(open, card.ExpandableCardOptions{
					Title:             prop.Str("Files"),
					Flat:              true,
					LeadingDisclosure: true,
				}, func() { ui.Text("List") })
			},
			Trigger: func(h *testkit.Harness) {
				h.MustClickRole(ui.RoleDisclosure, "Files")
			},
			Fires: func() int { return toggles },
		})
	})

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
				return card.ToolCall(open, card.ToolCallOptions{
					Style:     card.ToolCallOutlined,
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
				return card.ToolCall(open, card.ToolCallOptions{
					Style:            card.ToolCallOutlined,
					Name:             prop.Str("Edit"),
					Summary:          prop.Str("main.go"),
					Status:           prop.Str("Done"),
					Icon:             icons.FilePenLine(),
					Succeeded:        prop.True,
					OpenSummaryLabel: prop.Str("Open main.go"),
					OnOpenSummary:    func() { clicks++ },
					TrailingAction: func() *card.ToolCallAction {
						return &card.ToolCallAction{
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

	t.Run("ToolGroup/disclosure_and_filters", func(t *testing.T) {
		var state *card.ToolGroupState
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				state = card.NewToolGroupState()
				ui.Watch(state.IsOpen, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return card.ToolGroup(state, card.ToolGroupOptions{
					Header: card.ToolCallOptions{
						Name:      prop.Str("Process"),
						Summary:   prop.Str("2 calls"),
						Status:    prop.Str("Done"),
						Succeeded: prop.True,
					},
					Filters: func() []card.ToolGroupFilter {
						return []card.ToolGroupFilter{{ID: "read", Label: "Read", Count: 2}}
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
		var state *card.RecapState
		var busy *ui.Signal[bool]
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				state = card.NewRecapState()
				busy = ui.NewSignal(false)
				ui.Watch(state.IsExpanded, func(next, prev bool) {
					if next != prev {
						toggles++
					}
				})
				return card.Recap(state, card.ToolCallOptions{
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
