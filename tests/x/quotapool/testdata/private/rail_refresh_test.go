package quotapool

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

func TestUnmountCancelsPendingRailItem(t *testing.T) {
	ui.TakeTurn(t)
	show := ui.NewSignal(true)
	key := snapshot([]Pool{{ID: "one"}}).rows[0].Key
	r := &rail{state: &RailState{}, shown: ui.NewSignal(metercore.RailSource{}), selected: ui.NewSelector(ui.NewSignal(""))}
	tt := ui.NewTester(func() {
		r.c = ui.Current()
		ui.Show(show.Get, func() {
			item := &railItem{rail: r, key: key, id: "one"}
			item.bind(ui.Button("One"), ui.NewSignal(true), ui.NewSignal(false))
			r.pendingItem = item
			r.state.core.PendingRefresh = metercore.RailRefresh{Key: key}
		})
	}, 200, 120)
	defer tt.Close()
	show.Set(false)
	tt.Frame()
	if r.pendingItem != nil || r.state.core.PendingRefresh.Key.Present {
		t.Fatal("unmounted item retained its refresh")
	}
}
