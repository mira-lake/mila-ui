package treetable_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableExpandModeOption(t *testing.T) {
	t.Run("default-single-click-expands", func(t *testing.T) {
		st := treeState(t)
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil,
				treetable.Options{Label: prop.Str("Tree")}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
		clickTreeRow(t, h.Tester, "Platform")
		if !st.IsExpanded("platform") {
			t.Fatal("default ExpandOnRowClick did not expand branch on single row click")
		}
		clickTreeRow(t, h.Tester, "Platform")
		if st.IsExpanded("platform") {
			t.Fatal("default ExpandOnRowClick did not collapse branch on second single row click")
		}
	})

	t.Run("chevron-or-double-click-only", func(t *testing.T) {
		st := treeState(t)
		h := testkit.New(t, func() {
			treetable.TreeTable(st, []ui.TableColumn{{ID: "name", Title: "Name", Width: 260}}, nil,
				treetable.Options{
					Label:      prop.Str("Tree"),
					ExpandMode: treetable.ExpandOnChevronOrDoubleClick,
				}).Style(s.Size(s.Fill, s.Fill))
		}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))
		// Single-clicking row text selects the row without toggling expansion.
		clickTreeRow(t, h.Tester, "Platform")
		if st.IsExpanded("platform") {
			t.Fatal("ExpandOnChevronOrDoubleClick expanded branch on single row click")
		}
		if st.CurrentID() != "platform" {
			t.Fatalf("single click did not select row: current=%q", st.CurrentID())
		}
		// Keyboard Enter still expands the focused branch.
		h.Key(0, ui.KeyEnter)
		if !st.IsExpanded("platform") {
			t.Fatal("Enter did not expand branch in ExpandOnChevronOrDoubleClick mode")
		}
		// Clicking the disclosure chevron collapses it.
		row, ok := h.AccessByRole(ui.RoleRow, "Platform")
		if !ok {
			t.Fatal("missing Platform tree row")
		}
		h.ClickAt(ui.Point{X: row.Bounds.X + 18, Y: row.Bounds.Y + row.Bounds.H/2})
		if st.IsExpanded("platform") {
			t.Fatal("disclosure chevron click did not collapse branch in ExpandOnChevronOrDoubleClick mode")
		}
	})
}
