package notificationexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
)

// CenterModel holds host-owned notification center state and accepted items.
type CenterModel struct {
	Center notificationcenter.State
	Items  *ui.Signal[[]notificationcenter.Item]
}

// NotificationCenter01 demonstrates a host-owned notification center inbox synced
// from an items signal with explicit intent and action callbacks.
//
//mila:example NotificationCenter-01
func NotificationCenter01(
	model *CenterModel,
	reportSnapshotError func(error),
	applyNotificationIntent func(notificationcenter.Intent),
	openNotificationObject func(string),
) {
	// Retain model.Center and model.Items (ui.NewSignalFunc(initialItems, nil)) on the window model.
	ui.WatchFunc(model.Items.Get, func(next, _ []notificationcenter.Item) {
		if err := model.Center.SetItems(next); err != nil {
			// Rejected snapshots keep the last accepted inbox intact; report and return.
			reportSnapshotError(err)
			return
		}
	}, nil)
	notificationcenter.Center(&model.Center, notificationcenter.Options{
		OnIntent: func(intent notificationcenter.Intent) {
			// Apply intent.IDs to authoritative data, then adopt the accepted snapshot.
			applyNotificationIntent(intent)
		},
		OnAction: func(id string) { openNotificationObject(id) },
	})
}
