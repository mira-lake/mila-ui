package notificationcenter_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestBatchGestureConsumedBeforeRefresh(t *testing.T) {
	for _, mode := range []string{"repeat", "space-enter", "space-pointer", "pointer-space"} {
		t.Run(mode, func(t *testing.T) {
			a := notificationcenter.Item{ID: "a", Title: "Alpha"}
			f := newActionCenter(t, a, notificationcenter.Item{ID: "b", Title: "Beta", Read: true})
			tt := f.tester
			pt := buttonPoint(t, tt, "清除已读")
			if err := tt.Focus("清除已读"); err != nil {
				t.Fatal(err)
			}
			if mode == "repeat" {
				tt.KeyPress(0, ui.KeyEnter)
			} else {
				tt.KeyPress(0, ui.KeySpace)
				switch mode {
				case "space-enter":
					tt.Key(0, ui.KeyEnter)
				case "space-pointer":
					tt.ClickAt(pt)
				case "pointer-space":
					tt.Press(pt, 0)
					tt.KeyRelease(0, ui.KeySpace)
				}
			}
			a.Read = true
			f.adopt(t, a)
			tt.Frame()
			switch mode {
			case "repeat":
				tt.KeyRepeat(0, ui.KeyEnter)
				tt.KeyRelease(0, ui.KeyEnter)
			case "pointer-space":
				tt.Release(pt)
			default:
				tt.KeyRelease(0, ui.KeySpace)
			}
			if len(f.intents) != 1 || f.intents[0].IDs[0] != "b" {
				t.Fatalf("unexpected removals %+v", f.intents)
			}
		})
	}
}

func TestReadPressCancelled(t *testing.T) {
	for _, mode := range []string{"repeat", "blur", "roundtrip"} {
		t.Run(mode, func(t *testing.T) {
			a := notificationcenter.Item{ID: "a", Title: "Alpha"}
			b := notificationcenter.Item{ID: "b", Title: "Beta", Read: true}
			f := newActionCenter(t, a, b)
			tt := f.tester
			click(t, tt, "Alpha")
			pt := buttonPoint(t, tt, "标为已读")
			if mode == "blur" {
				tt.Press(pt, 0)
				tt.Key(0, ui.KeyTab)
			} else {
				tt.Key(0, ui.KeyTab)
				tt.KeyPress(0, ui.KeySpace)
			}
			a.Read = true
			f.adopt(t, a, b)
			tt.Frame()
			switch mode {
			case "blur":
				tt.Release(pt)
			case "repeat":
				tt.KeyRepeat(0, ui.KeySpace)
				tt.KeyRelease(0, ui.KeySpace)
			case "roundtrip":
				a.Read = false
				f.adopt(t, a, b)
				tt.Frame()
				tt.KeyRelease(0, ui.KeySpace)
			}
			if len(f.intents) != 0 {
				t.Fatalf("stale read intent %+v", f.intents)
			}
		})
	}
}

func TestBellPressRetired(t *testing.T) {
	for _, mode := range []string{"hidden", "window", "space", "repeat"} {
		t.Run(mode, func(t *testing.T) {
			hidden := ui.NewSignal(false)
			n := 0
			tt := tester(t, func() {
				notificationcenter.BellButton(1, notificationcenter.BellButtonOptions{Label: prop.Str("Bell"), OnClick: func() { n++ }}).Hidden(hidden)
			}, 640, 720, true)
			pt := buttonPoint(t, tt, "Bell")
			if err := tt.Focus("Bell"); err != nil {
				t.Fatal(err)
			}
			if mode == "repeat" {
				tt.KeyPress(0, ui.KeyEnter)
				tt.KeyRepeat(0, ui.KeyEnter)
				tt.KeyRelease(0, ui.KeyEnter)
				if n != 1 {
					t.Fatalf("Enter fired %d times", n)
				}
				return
			}
			if mode == "space" {
				tt.KeyPress(0, ui.KeySpace)
			} else {
				tt.Press(pt, 0)
			}
			for _, off := range []bool{true, false} {
				if mode == "hidden" {
					hidden.Set(off)
				} else {
					tt.SetWindowHidden(off)
				}
				tt.Frame()
			}
			if mode == "space" {
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				tt.Release(pt)
			}
			if n != 0 {
				t.Fatal("retired press activated")
			}
			tt.ClickAt(pt)
			if n != 1 {
				t.Fatal("fresh press lost")
			}
		})
	}
}

func TestReverseRowFocus(t *testing.T) {
	f := newActionCenter(t, notificationcenter.Item{ID: "a", Title: "Alpha", Action: "Go Alpha"}, notificationcenter.Item{ID: "b", Title: "Beta", Read: true, Action: "Go Beta"})
	tt := f.tester
	tt.MoveTo(ui.Point{X: 600, Y: 680})
	if err := tt.Focus("清除已读"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Go Beta", "移除通知", "标为未读", "Beta", "Go Alpha", "移除通知", "标为已读", "Alpha"} {
		tt.Key(ui.Shift, ui.KeyTab)
		if a, ok := tt.AccessByRole(ui.RoleButton, name); !ok || !a.Focused {
			t.Fatalf("missed %s", name)
		}
	}
}

func TestReadDisclosureDescription(t *testing.T) {
	f := newActionCenter(t, notificationcenter.Item{ID: "a", Title: "Alpha"}, notificationcenter.Item{ID: "b", Title: "Beta", Read: true})
	if b, ok := f.tester.AccessByRole(ui.RoleButton, "Beta"); !ok || b.Description == "标为未读" {
		t.Fatalf("read disclosure description %q", b.Description)
	}
}

func TestCompactPanel(t *testing.T) {
	for _, size := range [][2]float32{{640, 720}, {640, 212}, {280, 300}, {320, 360}} {
		s := notificationcenter.NewState()
		title := strings.Repeat("甲", 100)
		if err := s.SetItems([]notificationcenter.Item{{ID: "a", Title: title, Time: "2m", Action: "View"}}); err != nil {
			t.Fatal(err)
		}
		s.SetOpen(true)
		labels := notificationcenter.Labels{MarkAll: prop.Str("Mark all read")}
		if size[1] == 720 {
			labels.All = prop.Str("All updates in your inbox")
			labels.Unread = prop.Str("Only unread notifications")
		}
		tt := tester(t, func() {
			notificationcenter.Center(s, notificationcenter.Options{Labels: labels, OnIntent: func(notificationcenter.Intent) {}, OnAction: func(string) {}})
		}, size[0], size[1], true)
		tt.Advance(time.Second)
		if b, ok := tt.AccessByRole(ui.RoleButton, "Mark all read"); !ok || b.Bounds.W < 24 {
			t.Errorf("%v batch action clipped %+v", size, b.Bounds)
		}
		if v, ok := tt.AccessByRole(ui.RoleScroll, "通知"); !ok || v.Bounds.H < 50 {
			t.Errorf("%v viewport %+v", size, v.Bounds)
		}
		if size[0] == 320 {
			row, _ := tt.AccessByRole(ui.RoleButton, title)
			tt.ClickAt(ui.Point{X: row.Bounds.X + 8, Y: row.Bounds.Y + 15})
			tt.Advance(time.Second)
			if b, _ := tt.AccessByRole(ui.RoleButton, title); !b.Expanded {
				t.Fatal("failed to expand long title")
			}
			if b, ok := tt.AccessByRole(ui.RoleButton, "View"); !ok || b.Bounds.H < 23 {
				t.Errorf("expanded action clipped %+v", b.Bounds)
			}
		}
	}
}

func TestBellPaintUsesSampledActive(t *testing.T) {
	n := ui.NewSignal(1)
	calls := 0
	tt := tester(t, func() {
		notificationcenter.BellButton(n.Get, notificationcenter.BellButtonOptions{Active: func() bool { calls++; return false }})
	}, 640, 720)
	n.Set(2)
	tt.Frame()
	calls = 0
	for range 25 {
		tt.Advance(16 * time.Millisecond)
	}
	if calls > 2 {
		t.Fatalf("active sampled %d times during animation", calls)
	}
}

func TestFilterMovesKeyboardBoundary(t *testing.T) {
	items := capacityItems()
	for i := range items {
		items[i].Read = i > 80
		items[i].Title = "Item " + items[i].ID
		items[i].Action = "View " + items[i].ID
	}
	s := notificationcenter.NewState()
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	s.SetOpen(true)
	tt := tester(t, func() {
		notificationcenter.Center(s, notificationcenter.Options{OnIntent: func(notificationcenter.Intent) {}, OnAction: func(string) {}})
	}, 640, 720, true)
	click(t, tt, "未读")
	if err := tt.Focus("清除已读"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Advance(time.Second)
	if b, ok := tt.AccessByRole(ui.RoleButton, "View 80"); !ok || !b.Focused || b.Offscreen {
		t.Fatalf("last unread action missed: %+v", b.Bounds)
	}
	for _, want := range []string{"移除通知", "标为已读", "Item 80", "View 79"} {
		tt.Key(ui.Shift, ui.KeyTab)
		if b, ok := tt.AccessByRole(ui.RoleButton, want); !ok || !b.Focused {
			t.Fatalf("missed %q", want)
		}
	}
	click(t, tt, "全部")
	if b, ok := tt.AccessByRole(ui.RoleButton, "Item 0"); !ok || b.Offscreen {
		t.Fatal("filter did not reset scroll")
	}
}
