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
	s := notificationcenter.NewState()
	s.UnreadOnly.Set(true)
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
			s := notificationcenter.State{Open: ui.NewSignal(panel == "Open")}
			if err := s.SetItems(capacityItems()); err != nil {
				b.Fatal(err)
			}
			tt := tester(b, func() {
				ui.Current().SetTheme(theme.Theme(false))
				notificationcenter.Center(&s, notificationcenter.Options{OnIntent: func(notificationcenter.Intent) {}, OnAction: func(string) {}})
			}, 640, 720)
			tt.Advance(time.Second)
			if tt.FrameRequested() {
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

func BenchmarkCapacityChanges(b *testing.B) {
	for _, mode := range []string{"Open", "Filter", "Same", "Title"} {
		b.Run(mode, func(b *testing.B) {
			items := capacityItems()
			for i := range items {
				items[i].Read = true
			}
			s := notificationcenter.NewState()
			if err := s.SetItems(items); err != nil {
				b.Fatal(err)
			}
			s.SetOpen(mode != "Open")
			s.SetUnreadOnly(mode == "Filter")
			tt := tester(b, func() {
				ui.Current().SetTheme(theme.Theme(false))
				notificationcenter.Center(s, notificationcenter.Options{OnIntent: func(notificationcenter.Intent) {}, OnAction: func(string) {}})
			}, 640, 720)
			tt.Advance(time.Second)
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				switch mode {
				case "Open":
					s.SetOpen(true)
				case "Filter":
					s.SetUnreadOnly(false)
				default:
					if mode == "Title" {
						items[0].Title = []string{"Update", "Revision"}[i%2]
					}
					if err := s.SetItems(items); err != nil {
						b.Fatal(err)
					}
				}
				tt.Frame()
				if mode == "Open" || mode == "Filter" {
					b.StopTimer()
					tt.Advance(time.Second)
					if mode == "Open" {
						s.SetOpen(false)
					} else {
						s.SetUnreadOnly(true)
					}
					tt.Frame()
					tt.Advance(time.Second)
					b.StartTimer()
				}
			}
		})
	}
}

func TestCapacityMountsNearbyRows(t *testing.T) {
	items := capacityItems()
	for i := range items {
		items[i].Title = "Item " + items[i].ID
	}
	s := notificationcenter.NewState()
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	s.SetOpen(true)
	tt := tester(t, func() { notificationcenter.Center(s, notificationcenter.Options{}) }, 640, 720, true)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Item 100"); ok {
		t.Fatal("mounted distant row on open")
	}
	view, _ := tt.AccessByRole(ui.RoleScroll, "通知")
	tt.Scroll(view.Bounds.Center(), 0, 20000)
	tt.Advance(time.Second)
	if last, ok := tt.AccessByRole(ui.RoleButton, "Item 199"); !ok || last.Offscreen {
		t.Fatalf("last row unreachable: %+v", last.Bounds)
	}
}

func TestIdenticalSnapshotDoesNotAllocate(t *testing.T) {
	s := notificationcenter.NewState()
	items := capacityItems()
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	if got := testing.AllocsPerRun(10, func() {
		if err := s.SetItems(items); err != nil {
			t.Fatal(err)
		}
	}); got != 0 {
		t.Fatalf("identical snapshot allocated %v times", got)
	}
}
