package treetable_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

func TestTreeTableZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("ExpandSelectSettleAndUnmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		st := treeState(t)
		t.Cleanup(st.Close)

		cols := []ui.TableColumn{
			{ID: "name", Title: "Node", Width: 240, Sortable: true},
			{ID: "id", Title: "Key", Width: 140},
		}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				ui.Show(mounted, func() {
					treetable.TreeTable(st, cols, func(id string, col int) {
						if col == 0 {
							ui.Text(func() string { return st.Label(id) })
						} else {
							ui.Text(id)
						}
					}, treetable.Options{
						Label:      prop.Str("Service hierarchy"),
						Selectable: prop.True,
					}).Style(s.Height(260)).Key("treetable-idle")
				})
			})
		}, testkit.WithSize(520, 360))
		h.SetLocale("en")

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)

		// Expand branch and cascade selection, settle, and verify return to zero idle repaints.
		st.SetExpanded("platform", true)
		st.SetChecked("prod", true)
		h.Frame()
		testkit.Settle(t, h, 120)
		if !h.HasText("API") {
			t.Fatal("TreeTable did not render expanded child row")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
		st.Close()
	})

	t.Run("UnmountWhileLazyLoading", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		st := treeState(t)
		t.Cleanup(st.Close)

		cols := []ui.TableColumn{
			{ID: "name", Title: "Node", Width: 240},
		}

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				ui.Show(mounted, func() {
					treetable.TreeTable(st, cols, func(id string, _ int) {
						ui.Text(func() string { return st.Label(id) })
					}, treetable.Options{
						Label:      prop.Str("Lazy hierarchy"),
						Selectable: prop.True,
						OnLoad:     func(treetable.TreeTableRequest) {},
					}).Style(s.Height(240)).Key("treetable-lazy-active")
				})
			})
		}, testkit.WithSize(420, 320))
		h.SetLocale("en")

		// Expand unloaded branch to start lazy-load spinner, step frames, then unmount cleanly.
		st.SetExpanded("legacy", true)
		_, _ = st.RequestChildren("legacy")
		h.SettleFrames(8)
		testkit.AssertCleanUnmount(t, h, mounted)
		st.Close()
	})
}
