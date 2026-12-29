package treetable_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestRemovedBulkBarReturnsToRows(t *testing.T) {
	tree, err := treetable.NewState([]treetable.Row{
		{ID: "a", Label: "Alpha", Children: []treetable.Row{}},
		{ID: "b", Label: "Beta", Children: []treetable.Row{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tree.Close)
	tree.SetChecked("a", true)
	h := testkit.New(t, func() {
		treetable.CollectionView(tree, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
			Title:     prop.Str("Archived"),
			BatchMode: ui.NewSignal(true),
			BulkActions: func() []selectionbar.Action {
				if tree.CheckedLeafCount() == 0 {
					return nil
				}
				return []selectionbar.Action{{ID: "restore", Label: "Restore", Icon: icons.RotateCcw(), OnClick: func() {}}}
			},
			Tree: treetable.Options{Label: prop.Str("Archived")},
		}).Style(s.Height(480))
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)

	clickTreeRow(t, h.Tester, "Alpha")
	if tree.CurrentID() != "a" {
		t.Fatal("expected initial cursor on Alpha")
	}
	h.MustFocus("Clear selection")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)
	h.Key(0, ui.KeyDown)
	if got := tree.CurrentID(); got != "b" {
		t.Fatalf("Down after clear moved to %q, want b", got)
	}
}

func TestBulkActionBlurBeforeRemoval(t *testing.T) {
	tree, err := treetable.NewState([]treetable.Row{{ID: "a", Label: "Alpha", Children: []treetable.Row{}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tree.Close)
	tree.SetChecked("a", true)
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		treetable.CollectionView(tree, []ui.TableColumn{{ID: "name", Title: "Name"}}, nil, treetable.CollectionOptions{
			BatchMode: ui.NewSignal(true),
			BulkActions: func() []selectionbar.Action {
				if tree.CheckedLeafCount() == 0 {
					return nil
				}
				return []selectionbar.Action{{ID: "restore", Label: "Restore", Icon: icons.RotateCcw(), OnClick: func() {
					c.Blur()
					tree.SetChecked("a", false)
				}}}
			},
			Tree: treetable.Options{Label: prop.Str("Archived")},
		}).Style(s.Height(480))
	}, testkit.WithSize(640, 640), testkit.WithReduceMotion(true))
	h.SettleFrames(4)
	h.MustFocus("Restore")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)
	if tree.CheckedLeafCount() != 0 {
		t.Fatal("bulk action did not run")
	}
	if ui.Untrack(c.Root().FocusWithin) {
		t.Fatal("removing the bar overrode host blur")
	}
}
