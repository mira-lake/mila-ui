package card_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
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
}
