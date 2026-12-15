package list_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestListZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st list.State
	selected := ui.NewSignal("item-1")
	expanded := ui.NewSignal(false)
	items := ui.NewSignalFunc([]list.Item{
		{ID: "item-1", Title: "Gateway started", Context: "us-west", Time: "10:00", Icon: icons.Sparkles()},
		{ID: "item-2", Title: "Schema migrated", Context: "primary", Time: "10:05", Icon: icons.Terminal()},
		{ID: "item-3", Title: "Cache warmed", Context: "edge", Time: "10:12"},
		{ID: "item-4", Title: "Check complete", Context: "cluster", Time: "10:15"},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				list.List(&st, items, list.Options{
					Label:            prop.Str("Activity"),
					SelectedID:       selected.Get,
					Timeline:         true,
					Bordered:         true,
					Limit:            prop.IntVal(2),
					Expanded:         expanded.Get,
					MoreLabel:        prop.Str("Show all"),
					LessLabel:        prop.Str("Show fewer"),
					OnSelect:         selected.Set,
					OnExpandedChange: expanded.Set,
				}).Key("list-idle")
			})
		})
	}, testkit.WithSize(480, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Expand truncated items and move selection, then verify zero idle repaints.
	expanded.Set(true)
	selected.Set("item-3")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
