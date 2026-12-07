package treetable_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableExpandModeOption(t *testing.T) {
	t.Run("default-single-click-expands", func(t *testing.T) {
		s := treeState(t)
		tt := ui.NewTester(func(c *ui.Context) {
			treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil,
				treetable.Options{Label: "Tree", ReduceMotion: true}).Fill()
		}, 400, 300)
		clickTreeRow(t, tt, "Platform")
		if !s.IsExpanded("platform") {
			t.Fatal("default ExpandOnRowClick did not expand branch on single row click")
		}
		clickTreeRow(t, tt, "Platform")
		if s.IsExpanded("platform") {
			t.Fatal("default ExpandOnRowClick did not collapse branch on second single row click")
		}
	})

	t.Run("chevron-or-double-click-only", func(t *testing.T) {
		s := treeState(t)
		tt := ui.NewTester(func(c *ui.Context) {
			treetable.TreeTable(c, s, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil,
				treetable.Options{
					Label:        "Tree",
					ExpandMode:   treetable.ExpandOnChevronOrDoubleClick,
					ReduceMotion: true,
				}).Fill()
		}, 400, 300)
		// Single-clicking row text selects the row without toggling expansion.
		clickTreeRow(t, tt, "Platform")
		if s.IsExpanded("platform") {
			t.Fatal("ExpandOnChevronOrDoubleClick expanded branch on single row click")
		}
		if s.CurrentID() != "platform" {
			t.Fatalf("single click did not select row: current=%q", s.CurrentID())
		}
		// Keyboard Enter still expands the focused branch.
		tt.Key(0, ui.KeyEnter)
		if !s.IsExpanded("platform") {
			t.Fatal("Enter did not expand branch in ExpandOnChevronOrDoubleClick mode")
		}
		// Clicking the disclosure chevron collapses it.
		row, ok := tt.AccessByRole(ui.RoleTreeItem, "Platform")
		if !ok {
			t.Fatal("missing Platform tree item")
		}
		tt.ClickAt(row.Bounds.X+18, row.Bounds.Y+row.Bounds.H/2)
		if s.IsExpanded("platform") {
			t.Fatal("disclosure chevron click did not collapse branch in ExpandOnChevronOrDoubleClick mode")
		}
	})
}
