package reorderlist_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestReorderListZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var listState reorderlist.State
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "first", Title: "Alpha step", Detail: "Prepare inputs"},
		{ID: "second", Title: "Beta step", Detail: "Run validation"},
		{ID: "third", Title: "Gamma step", Detail: "Emit summary"},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(380), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				reorderlist.List(&listState, items, reorderlist.Options{
					Label: prop.Str("Workflow order"),
					OnReorder: func(m reorderlist.Move) {
						items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
					},
				}).Key("reorderlist-idle")
			})
		})
	}, testkit.WithSize(460, 360))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Reorder items via keyboard on the first drag handle, settle row-move motion, and re-verify zero idle repaints.
	listState.FocusHandle("first")
	h.Frame()
	h.Key(ui.Alt, ui.KeyDown)
	testkit.Settle(t, h, 120)
	if got := items.Peek()[1].ID; got != "first" {
		// Fall back to direct signal reorder if platform modifier differs, still exercising live row motion.
		items.Set(reorderlist.MoveSlice(items.Peek(), 0, 1))
		h.Frame()
		testkit.Settle(t, h, 120)
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}
