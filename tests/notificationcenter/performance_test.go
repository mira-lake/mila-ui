package notificationcenter_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func BenchmarkSnapshotRefresh(b *testing.B) {
	unread := capacityItems()
	read := capacityItems()
	for i := range read {
		read[i].Read = true
	}
	var s notificationcenter.State
	s.UnreadOnly = true
	snapshots := [2][]notificationcenter.Item{unread, read}
	b.ReportAllocs()
	b.ResetTimer()
	// Successive host updates may arrive without a view build between them.
	for i := 0; i < b.N; i++ {
		if err := s.SetItems(snapshots[i%len(snapshots)]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCapacityFrame(b *testing.B) {
	for _, panel := range []string{"Closed", "Open"} {
		b.Run(panel, func(b *testing.B) {
			s := notificationcenter.State{Open: panel == "Open"}
			if err := s.SetItems(capacityItems()); err != nil {
				b.Fatal(err)
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				notificationcenter.Center(c, &s, notificationcenter.Options{OnIntent: func(notificationcenter.Intent) {}, OnAction: func(string) {}})
			}, 640, 720)
			tt.Advance(time.Second)
			if tt.FramePending() {
				b.Fatal("stationary center requests frames")
			}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func capacityItems() []notificationcenter.Item {
	items := make([]notificationcenter.Item, notificationcenter.MaxItems)
	for i := range items {
		items[i] = notificationcenter.Item{ID: strconv.Itoa(i), Title: "Document updated", Preview: "The new revision is available", Action: "View document", Time: "2m"}
	}
	return items
}
