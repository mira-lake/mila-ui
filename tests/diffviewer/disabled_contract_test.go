package diffviewer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestDiffViewerDisabledContract(t *testing.T) {
	t.Run("DiffViewer", func(t *testing.T) {
		changes := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				d := &editor.DiffState{
					Old: editor.NewBuffer("alpha\nbeta\n"),
					New: editor.NewBuffer("alpha\ngamma\n"),
				}
				return diffviewer.DiffViewer(d, diffviewer.Options{
					Height:         120,
					Controls:       true,
					OnLayoutChange: func(editor.DiffLayout) { changes++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				for _, name := range []string{"Unified view", "统一视图"} {
					if btn, ok := h.AccessByRole(ui.RoleButton, name); ok && !btn.Bounds.Empty() {
						h.ClickRect(btn.Bounds)
						return
					}
				}
			},
			Fires: func() int { return changes },
		})
	})

	t.Run("DiffStatsBar", func(t *testing.T) {
		opened := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return diffviewer.DiffStats(diffviewer.DiffCounts{
					Added:   4,
					Deleted: 2,
					Status:  diffviewer.StatsComplete,
				}, diffviewer.DiffStatsOptions{
					Variant: diffviewer.StatsBar,
					Label:   prop.Str("Diff summary"),
				})
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Diff summary"); ok && !btn.Bounds.Empty() {
					wasOpen := btn.Expanded
					h.ClickRect(btn.Bounds)
					h.SettleFrames(1)
					if after, ok := h.AccessByRole(ui.RoleButton, "Diff summary"); ok && after.Expanded != wasOpen {
						opened++
					}
				}
			},
			Fires: func() int { return opened },
		})
	})

	t.Run("DiffStatsCompact", func(t *testing.T) {
		opened := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return diffviewer.DiffStats(diffviewer.DiffCounts{
					Added:   1234,
					Deleted: 567,
					Status:  diffviewer.StatsComplete,
				}, diffviewer.DiffStatsOptions{
					Variant: diffviewer.StatsCompact,
					Label:   prop.Str("Compact summary"),
				})
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Compact summary"); ok && !btn.Bounds.Empty() {
					wasOpen := btn.Expanded
					h.ClickRect(btn.Bounds)
					h.SettleFrames(1)
					if after, ok := h.AccessByRole(ui.RoleButton, "Compact summary"); ok && after.Expanded != wasOpen {
						opened++
					}
				}
			},
			Fires: func() int { return opened },
		})
	})

	t.Run("TurnChanges", func(t *testing.T) {
		var state *diffviewer.TurnChangesState
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				state = &diffviewer.TurnChangesState{}
				files := []diffviewer.FileChange{
					{
						ID:    "a",
						Path:  "pkg/alpha.go",
						Kind:  diffviewer.FileModified,
						Stats: diffviewer.DiffCounts{Added: 3, Deleted: 1, Status: diffviewer.StatsComplete},
					},
				}
				return diffviewer.TurnChanges(state, files, diffviewer.TurnChangesOptions{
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
	})
}
