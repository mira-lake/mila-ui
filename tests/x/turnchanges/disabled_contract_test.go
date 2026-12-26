package turnchanges_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/turnchanges"
)

func TestTurnChangesDisabledContract(t *testing.T) {
	var state *turnchanges.State
	toggles := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			state = &turnchanges.State{}
			files := []turnchanges.FileChange{
				{
					ID:    "a",
					Path:  "pkg/alpha.go",
					Kind:  turnchanges.FileModified,
					Stats: diffviewer.DiffCounts{Added: 3, Deleted: 1, Status: diffviewer.StatsComplete},
				},
			}
			return turnchanges.Card(state, files, turnchanges.Options{
				Title: prop.Str("Changed files"),
			})
		},
		Trigger: func(h *testkit.Harness) {
			before := state != nil && state.Expanded
			if hdr, ok := h.AccessByRole(ui.RoleButton, "Changed files"); ok && !hdr.Bounds.Empty() {
				h.ClickRect(hdr.Bounds)
				h.SettleFrames(1)
			}
			if state != nil && state.Expanded != before {
				toggles++
			}
		},
		Fires: func() int { return toggles },
	})
}
