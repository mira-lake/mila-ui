package selectionbar_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
)

func TestSelectionBarZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	count := ui.NewSignal(0)
	actions := []selectionbar.Action{
		{ID: "archive", Label: "Archive", Icon: icons.Archive(), OnClick: func() {}},
		{ID: "delete", Label: "Delete", Icon: icons.Trash2(), Destructive: true, OnClick: func() {}},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				selectionbar.Bar(count, actions, selectionbar.Options{
					Total:      func() int { return 12 },
					Noun:       prop.Str("item"),
					NounPlural: prop.Str("items"),
					OnClear:    func() { count.Set(0) },
				}).Key("selectionbar-idle")
			})
		})
	}, testkit.WithSize(640, 240))
	h.SetLocale("en")

	// Hidden (count=0) settles with zero idle repaints.
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Show bar (count=3), settle entrance motion, and verify zero idle repaints while visible.
	count.Set(3)
	h.Frame()
	testkit.Settle(t, h, 120)
	if !h.HasText("Archive") {
		t.Fatal("SelectionBar did not appear when count > 0")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Update count, settle, re-verify zero idle repaints, then unmount while visible.
	count.Set(6)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
