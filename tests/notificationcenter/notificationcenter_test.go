package notificationcenter_test

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing button %q", label)
	}
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Advance(time.Second)
}

func TestCenterLabelsFollowLocale(t *testing.T) {
	var state notificationcenter.State
	titleLabel := ui.NewSignal("")
	unreadLabel := ui.NewSignal("")
	summaryLabel := ui.NewSignal("")
	readCountLabel := ui.NewSignal("")
	options := notificationcenter.Options{Labels: notificationcenter.Labels{
		Title:     titleLabel.Get,
		Unread:    unreadLabel.Get,
		Summary:   summaryLabel.Get,
		ReadCount: readCountLabel.Get,
	}}
	items := []notificationcenter.Item{
		{ID: "a", Title: "First update"},
		{ID: "b", Title: "Second update", Read: true},
		{ID: "c", Title: "Third update"},
	}
	setItems := func(items []notificationcenter.Item) {
		t.Helper()
		if err := state.SetItems(items); err != nil {
			t.Fatal(err)
		}
	}
	setItems(items[:2])
	tt := tester(t, func() {
		notificationcenter.Center(&state, options)
	}, 640, 720, true)

	for _, tc := range []struct {
		locale, title, trigger, one, many, read, caughtUp, empty, close string
	}{
		{"zh-Hans", "通知", "通知，1 条未读", "1 条未读更新", "2 条未读更新", "1 条已读", "已全部处理", "暂无通知", "关闭通知"},
		{"en", "Notifications", "Notifications, 1 Unread", "One update waiting for you", "2 updates waiting for you", "1 read", "You're all caught up", "No notifications", "Close notifications"},
	} {
		setItems(items[:2])
		tt.SetLocale(tc.locale)
		click(t, tt, tc.trigger)
		if _, ok := tt.AccessByRole(ui.RolePopup, tc.title); !ok || !tt.HasText(tc.one) || !tt.HasText(tc.read) {
			t.Fatalf("%s: missing panel title, summary or read count: %q", tc.locale, tt.Texts())
		}
		setItems(items)
		tt.Frame()
		if !tt.HasText(tc.many) {
			t.Fatalf("%s: missing plural summary %q", tc.locale, tc.many)
		}
		setItems(nil)
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.HasText(tc.caughtUp) || !tt.HasText(tc.empty) {
			t.Fatalf("%s: missing empty state: %q", tc.locale, tt.Texts())
		}
		click(t, tt, tc.close)
	}

	setItems(items)
	titleLabel.Set("收件箱")
	unreadLabel.Set("待处理消息")
	summaryLabel.Set("待复核 {count} 条（共 {count} 条）")
	readCountLabel.Set("归档 {count} 条")
	tt.SetLocale("zh-Hans")
	click(t, tt, "收件箱，2 条待处理消息")
	if !tt.HasText("待复核 2 条（共 2 条）") || !tt.HasText("归档 1 条") {
		t.Fatalf("custom counts were not rendered: %q", tt.Texts())
	}
}

func TestHostAdoptionAndIntentSnapshots(t *testing.T) {
	var s notificationcenter.State
	items := []notificationcenter.Item{{ID: "a", Title: "Alpha", Preview: "Preview", Detail: "Full detail", Action: "View object"}, {ID: "b", Title: "Beta", Read: true}}
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	var intents []notificationcenter.Intent
	var target string
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
			notificationcenter.Center(&s, notificationcenter.Options{OnIntent: func(i notificationcenter.Intent) { intents = append(intents, i) }, OnAction: func(id string) { target = id }})
		})
	}, 640, 720, true)
	click(t, tt, "通知，1 条未读")
	click(t, tt, "Alpha")
	click(t, tt, "View object")
	if target != "a" || s.UnreadCount() != 1 {
		t.Fatal("navigation changed read facts")
	}
	click(t, tt, "标为已读")
	if len(intents) != 1 || !slices.Equal(intents[0].IDs, []string{"a"}) || !intents[0].Read || s.UnreadCount() != 1 {
		t.Fatal("unadopted intent changed facts")
	}
	click(t, tt, "全部标为已读")
	snapshot := intents[len(intents)-1]
	items = append([]notificationcenter.Item{{ID: "new", Title: "New"}}, items...)
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(snapshot.IDs, []string{"a"}) || s.UnreadCount() != 2 {
		t.Fatal("new message joined old bulk snapshot")
	}
	for i := range items {
		if slices.Contains(snapshot.IDs, items[i].ID) {
			items[i].Read = true
		}
	}
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	click(t, tt, "未读")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Alpha"); ok {
		t.Fatal("read row remained in unread projection")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "New"); !ok {
		t.Fatal("new unread row absent")
	}
	click(t, tt, "全部")
	if a, ok := tt.AccessByRole(ui.RoleButton, "Alpha"); !ok || !a.Expanded {
		t.Fatal("same-ID adoption lost expansion")
	}
	click(t, tt, "清除已读")
	clear := intents[len(intents)-1]
	if !clear.Remove || !slices.Equal(clear.IDs, []string{"a", "b"}) {
		t.Fatalf("clear: %+v", clear)
	}
	clear.IDs[0] = "edited by host"
	click(t, tt, "清除已读")
	if next := intents[len(intents)-1]; !next.Remove || !slices.Equal(next.IDs, []string{"a", "b"}) {
		t.Fatalf("editing returned intent changed the accepted read projection: %+v", next)
	}
	if err := s.SetItems(nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	if s.UnreadCount() != 0 {
		t.Fatal("empty snapshot count")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if s.Open.Peek() {
		t.Fatal("Escape did not close")
	}
	if tt.FrameRequested() {
		t.Fatal("closed center schedules frames")
	}
}

func TestInvalidSnapshotsAreAtomicAndCopied(t *testing.T) {
	var s notificationcenter.State
	items := []notificationcenter.Item{{ID: "one"}}
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	items[0].Read = true
	if s.UnreadCount() != 1 {
		t.Fatal("retained mutable host slice")
	}
	for _, bad := range [][]notificationcenter.Item{{{}}, {{ID: "a"}, {ID: "a"}}, make([]notificationcenter.Item, notificationcenter.MaxItems+1)} {
		if s.SetItems(bad) == nil || s.UnreadCount() != 1 {
			t.Fatal("invalid snapshot partially adopted")
		}
	}
	max := make([]notificationcenter.Item, notificationcenter.MaxItems)
	for i := range max {
		max[i].ID = fmt.Sprint(i)
	}
	if err := s.SetItems(max); err != nil || s.UnreadCount() != len(max) {
		t.Fatal("explicit capacity unsupported")
	}
}

func TestFocusRemovalDisableUnmountAndMultipleInstances(t *testing.T) {
	var a, b notificationcenter.State
	if err := a.SetItems([]notificationcenter.Item{{ID: "a", Title: "Alpha"}}); err != nil {
		t.Fatal(err)
	}
	if err := b.SetItems([]notificationcenter.Item{{ID: "b", Title: "Beta"}}); err != nil {
		t.Fatal(err)
	}
	disabled, visible := ui.NewSignal(false), ui.NewSignal(true)
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
			ui.Show(visible, func() {
				notificationcenter.Center(&a, notificationcenter.Options{Labels: notificationcenter.Labels{Title: prop.Str("First")}}).Disabled(disabled)
			})
			notificationcenter.Center(&b, notificationcenter.Options{Labels: notificationcenter.Labels{Title: prop.Str("Second")}})
		})
	}, 640, 720, true)
	click(t, tt, "First，1 条未读")
	click(t, tt, "Alpha")
	if err := a.SetItems(nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	if f, ok := tt.AccessByRole(ui.RoleButton, "全部"); !ok || !f.Focused {
		t.Fatal("removing focused row did not focus view switch")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if a.Open.Peek() || b.Open.Peek() {
		t.Fatal("Escape leaked instance state")
	}
	if f, ok := tt.AccessByRole(ui.RoleButton, "First，0 条未读"); !ok || !f.Focused {
		t.Fatal("Escape failed to return focus")
	}
	click(t, tt, "Second，1 条未读")
	if a.Open.Peek() || !b.Open.Peek() {
		t.Fatal("instances share open state")
	}
	b.Open.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if f, _ := tt.AccessByRole(ui.RoleButton, "Second，1 条未读"); !f.Focused {
		t.Fatal("external close lost trigger focus")
	}
	click(t, tt, "First，0 条未读")
	disabled.Set(true)
	tt.Frame()
	if a.Open.Peek() {
		t.Fatal("disabled trigger kept panel")
	}
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "First，0 条未读")
	visible.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if a.Open.Peek() {
		t.Fatal("unmounted trigger retained open state")
	}
	if tt.FrameRequested() {
		t.Fatal("static hidden panel still requests frames")
	}
}

func TestMotionSettlesAndPanelFitsShortWindow(t *testing.T) {
	for _, size := range [][2]int{{640, 720}, {320, 360}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			var s notificationcenter.State
			items := []notificationcenter.Item{{ID: "a", Title: "A very long notification title that must not push actions out", Detail: "A long detail with enough content to wrap across multiple lines in a narrow panel. A long detail with enough content to wrap across multiple lines in a narrow panel."}, {ID: "b", Title: "Beta"}}
			if err := s.SetItems(items); err != nil {
				t.Fatal(err)
			}
			tt := tester(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(16)).Children(func() {
					notificationcenter.Center(&s, notificationcenter.Options{OnIntent: func(i notificationcenter.Intent) {
						for j := range items {
							if slices.Contains(i.IDs, items[j].ID) {
								items[j].Read = i.Read
							}
						}
						if err := s.SetItems(items); err != nil {
							t.Fatal(err)
						}
					}})
				})
			}, float32(size[0]), float32(size[1]))
			click(t, tt, "通知，2 条未读")
			popup, ok := tt.AccessByRole(ui.RolePopup, "通知")
			if !ok {
				t.Fatal("missing popup")
			}
			if popup.Bounds.X < 0 || popup.Bounds.Y < 0 || popup.Bounds.X+popup.Bounds.W > float32(size[0])+1 || popup.Bounds.Y+popup.Bounds.H > float32(size[1])+1 {
				t.Fatalf("popup overflow: %+v", popup.Bounds)
			}
			a, _ := tt.AccessByRole(ui.RoleButton, items[0].Title)
			tt.ClickAt(ui.Point{X: a.Bounds.X + 12, Y: a.Bounds.Y + a.Bounds.H/2})
			tt.Advance(time.Second)
			if !tt.HasText(items[0].Detail) {
				viewport, _ := tt.AccessByRole(ui.RoleScroll, "通知")
				tt.Scroll(ui.Point{X: viewport.Bounds.X + viewport.Bounds.W/2, Y: viewport.Bounds.Y + viewport.Bounds.H/2}, 0, 400)
				if !tt.HasText(items[0].Detail) {
					t.Fatal("long details cannot be reached by inner scrolling")
				}
			}
			tt.Advance(2 * time.Second)
			if tt.FrameRequested() {
				t.Fatal("stationary panel schedules frames")
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(2 * time.Second)
			if tt.FrameRequested() {
				t.Fatal("closed animated panel schedules frames")
			}
		})
	}
}

func TestEscapeDoesNotCloseParentDialog(t *testing.T) {
	var s notificationcenter.State
	dialog := ui.NewSignal(true)
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.DialogBase(dialog, func(back, panel ui.Element) {
			panel.Style(st.Direction(st.Vertical)).Style(st.Size(500, 400)).Children(func() { notificationcenter.Center(&s, notificationcenter.Options{}) })
		})
	}, 640, 720, true)
	click(t, tt, "通知，0 条未读")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if s.Open.Peek() || !dialog.Peek() {
		t.Fatal("Escape closed parent dialog")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if dialog.Peek() {
		t.Fatal("parent dialog could not handle subsequent Escape")
	}
}

func TestRowActionsRemainAvailableAfterCollapse(t *testing.T) {
	var s notificationcenter.State
	if err := s.SetItems([]notificationcenter.Item{{ID: "a", Title: "Alpha", Detail: "Full details", Action: "View object"}}); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(16)).Children(func() { notificationcenter.Center(&s, notificationcenter.Options{OnAction: func(string) {}}) })
	}, 640, 720)
	click(t, tt, "通知，1 条未读")
	click(t, tt, "Alpha")
	if _, ok := tt.AccessByRole(ui.RoleButton, "View object"); !ok {
		t.Fatal("expanded action absent")
	}
	a, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	if _, ok := tt.AccessByRole(ui.RoleButton, "View object"); !ok {
		t.Fatal("collapsing detail hid the independent row action")
	}
	click(t, tt, "全部")
	if _, ok := tt.AccessByRole(ui.RoleButton, "View object"); ok {
		t.Fatal("inactive row exposes hidden toolbar")
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Fatal("closed details retain animation work")
	}
}

func TestExpandingDetailsDoesNotOverlapNextRow(t *testing.T) {
	var s notificationcenter.State
	if err := s.SetItems([]notificationcenter.Item{{ID: "a", Title: "Alpha", Detail: "Details wrap over several lines to exercise the growing layout and the row below it.", Action: "View object"}, {ID: "b", Title: "Beta"}}); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(16)).Children(func() { notificationcenter.Center(&s, notificationcenter.Options{OnAction: func(string) {}}) })
	}, 640, 720)
	click(t, tt, "通知，2 条未读")
	a, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	for i := 0; i < 12; i++ {
		tt.Advance(20 * time.Millisecond)
		next, ok := tt.AccessByRole(ui.RoleButton, "Beta")
		if !ok {
			t.Fatal("next row absent")
		}
		row, visible := tt.AccessByRole(ui.RoleGroup, "Alpha")
		if !visible {
			t.Fatal("expanded notification group absent")
		}
		if row.Bounds.Y+row.Bounds.H > next.Bounds.Y+1 {
			t.Fatalf("overlap at step %d: row %+v, next %+v", i, row.Bounds, next.Bounds)
		}
	}
}

func TestCompletedBulkActionReturnsFocusToViewSwitch(t *testing.T) {
	var s notificationcenter.State
	items := []notificationcenter.Item{{ID: "a", Title: "Alpha"}}
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(16)).Children(func() {
			notificationcenter.Center(&s, notificationcenter.Options{OnIntent: func(i notificationcenter.Intent) {
				if i.Remove {
					items = nil
				} else {
					items[0].Read = i.Read
				}
				if err := s.SetItems(items); err != nil {
					t.Fatal(err)
				}
			}})
		})
	}, 640, 720, true)
	click(t, tt, "通知，1 条未读")
	click(t, tt, "全部标为已读")
	if a, _ := tt.AccessByRole(ui.RoleButton, "全部"); !a.Focused {
		t.Fatal("completed mark-all left focus on disabled action")
	}
	click(t, tt, "清除已读")
	if a, _ := tt.AccessByRole(ui.RoleButton, "全部"); !a.Focused {
		t.Fatal("completed clear left focus on disabled action")
	}
}

func TestExpansionRevealsDetailsOnlyInsidePanel(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprint(reduced), func(t *testing.T) {
			var s notificationcenter.State
			hostScroll := ui.NewScrollState()
			items := []notificationcenter.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta", Detail: "Useful detail", Action: "View Beta"}, {ID: "c", Title: "Gamma"}, {ID: "d", Title: "Delta"}}
			if err := s.SetItems(items); err != nil {
				t.Fatal(err)
			}
			tt := tester(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				ui.ScrollView().Style(st.Width(st.Fill), st.Height(st.Fill)).TrackScroll(hostScroll).Children(func() {
					ui.Column().Style(st.Width(st.Fill)).Style(st.MinHeight(1000)).Style(st.Padding(16)).Children(func() {
						notificationcenter.Center(&s, notificationcenter.Options{OnAction: func(string) {}})
					})
				})
			}, 640, 420, reduced)
			click(t, tt, "通知，4 条未读")
			viewport, _ := tt.AccessByRole(ui.RoleScroll, "通知")
			if hostScroll.Y() != 0 {
				t.Fatal("opening scrolled host")
			}
			click(t, tt, "Beta")
			viewport, _ = tt.AccessByRole(ui.RoleScroll, "通知")
			action, ok := tt.AccessByRole(ui.RoleButton, "View Beta")
			if !ok || action.Bounds.Y < viewport.Bounds.Y || action.Bounds.Y+action.Bounds.H > viewport.Bounds.Y+viewport.Bounds.H+1 {
				t.Fatalf("expanded action remains clipped: action %+v viewport %+v", action.Bounds, viewport.Bounds)
			}
			if hostScroll.Y() != 0 {
				t.Fatal("expansion scrolled outer host")
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Fatal("one-shot reveal keeps requesting frames")
			}
		})
	}
}

func TestRollingUnreadBadgeNeverHasBlankFrame(t *testing.T) {
	var s notificationcenter.State
	adopt := func(n int) {
		items := make([]notificationcenter.Item, n)
		for i := range items {
			items[i].ID = fmt.Sprint(i)
		}
		if err := s.SetItems(items); err != nil {
			t.Fatal(err)
		}
	}
	adopt(3)
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() { notificationcenter.Center(&s, notificationcenter.Options{}) })
	}, 640, 420)
	for _, n := range []int{4, 2, 10, 9, 100, 0, 2} {
		adopt(n)
		tt.Frame()
		if n == 0 {
			tt.Advance(time.Second)
			if tt.FrameRequested() {
				t.Fatal("hidden badge retains animation")
			}
			continue
		}
		for frame := 0; frame < 22; frame++ {
			tt.Advance(8 * time.Millisecond)
			trigger, ok := tt.AccessByRole(ui.RoleButton, fmt.Sprintf("通知，%d 条未读", n))
			if !ok {
				t.Fatal("latest accepted count missing from accessible name")
			}
			img := tt.Image()
			dark, ink := badgeInteriorPixels(img, trigger.Bounds, false)
			if dark == 0 || ink == 0 {
				t.Fatalf("empty numeral for %d, frame %d (dark=%d ink=%d)", n, frame, dark, ink)
			}
		}
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("counter never settles")
	}
}

func TestHoverIconsEmitIndependentIntentsAndCenterTime(t *testing.T) {
	var s notificationcenter.State
	item := notificationcenter.Item{ID: "a", Title: "Alpha", Preview: "Two lines", Detail: "Details", Time: "2m", Action: "View object"}
	if err := s.SetItems([]notificationcenter.Item{item}); err != nil {
		t.Fatal(err)
	}
	var intents []notificationcenter.Intent
	var target string
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
			notificationcenter.Center(&s, notificationcenter.Options{OnIntent: func(i notificationcenter.Intent) { intents = append(intents, i) }, OnAction: func(id string) { target = id }})
		})
	}, 640, 720, true)
	click(t, tt, "通知，1 条未读")
	if _, ok := tt.AccessByRole(ui.RoleButton, "标为已读"); ok {
		t.Fatal("idle toolbar is accessible")
	}
	row, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
	tt.MoveTo(ui.Point{X: row.Bounds.X + 12, Y: row.Bounds.Y + row.Bounds.H/2})
	for _, label := range []string{"标为已读", "移除通知", "View object"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, label); !ok {
			t.Fatalf("hover action missing: %s", label)
		}
	}
	stamp, ok := tt.Find("2m")
	if !ok {
		t.Fatal("time not rendered")
	}
	delta := (stamp.Y + stamp.H/2) - (row.Bounds.Y + row.Bounds.H/2)
	if delta > 1 || delta < -1 {
		t.Fatalf("time is not centered on row: delta %f", delta)
	}
	click(t, tt, "标为已读")
	if len(intents) != 1 || !intents[0].Read || !slices.Equal(intents[0].IDs, []string{"a"}) || s.UnreadCount() != 1 {
		t.Fatal("read intent bypassed host adoption")
	}
	if r, _ := tt.AccessByRole(ui.RoleButton, "Alpha"); r.Expanded {
		t.Fatal("read icon also expanded row")
	}
	item.Read = true
	if err := s.SetItems([]notificationcenter.Item{item}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	click(t, tt, "标为未读")
	if intents[len(intents)-1].Read {
		t.Fatal("read fact did not switch icon intent")
	}
	click(t, tt, "View object")
	if target != "a" {
		t.Fatal("view icon lost stable object ID")
	}
	click(t, tt, "移除通知")
	last := intents[len(intents)-1]
	if !last.Remove || !slices.Equal(last.IDs, []string{"a"}) {
		t.Fatal("dismiss emitted wrong intent")
	}
	if r, ok := tt.AccessByRole(ui.RoleButton, "Alpha"); !ok || r.Expanded {
		t.Fatal("unadopted dismiss removed or expanded the row")
	}
	if err := s.SetItems(nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a, _ := tt.AccessByRole(ui.RoleButton, "全部"); !a.Focused {
		t.Fatal("accepted dismissal lost focus fallback")
	}
}

func TestKeyboardFocusRevealsRowIconsWithoutExpanding(t *testing.T) {
	var s notificationcenter.State
	if err := s.SetItems([]notificationcenter.Item{{ID: "a", Title: "Alpha", Action: "View object"}}); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
			notificationcenter.Center(&s, notificationcenter.Options{OnIntent: func(notificationcenter.Intent) {}, OnAction: func(string) {}})
		})
	}, 640, 720, true)
	click(t, tt, "通知，1 条未读")
	found := false
	for i := 0; i < 12; i++ {
		tt.Key(0, ui.KeyTab)
		a, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
		if a.Focused {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("row cannot be reached by Tab")
	}
	for _, label := range []string{"标为已读", "移除通知", "View object"} {
		tt.Key(0, ui.KeyTab)
		a, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || !a.Focused {
			t.Fatalf("keyboard action unavailable: %s", label)
		}
	}
	if a, _ := tt.AccessByRole(ui.RoleButton, "Alpha"); a.Expanded {
		t.Fatal("focus reveal expanded details")
	}
}

func TestGroupHeadersFollowVisibleProjectionAndTones(t *testing.T) {
	var s notificationcenter.State
	items := []notificationcenter.Item{
		{ID: "group-0-Today", Group: "Today", Tone: notificationcenter.Success, Title: "Build succeeded", Preview: "main #402", Detail: "All checks green"},
		{ID: "b", Group: "Today", Tone: notificationcenter.Warning, Title: "Quota warning"},
		{ID: "c", Group: "Earlier", Tone: notificationcenter.Danger, Title: "Webhook retry", Read: true},
		{ID: "d", Group: "Today", Title: "Pinned follow-up", Read: true},
	}
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	dark := ui.NewSignal(false)
	tt := tester(t, func() {
		c := ui.Current()
		ui.Watch(dark.Get, func(b, _ bool) { c.SetTheme(theme.Theme(b)) })
		ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
			notificationcenter.Center(&s, notificationcenter.Options{})
		})
	}, 640, 720, true)
	click(t, tt, "通知，2 条未读")
	if !tt.HasText("Today") || !tt.HasText("Earlier") {
		t.Fatal("missing section group headers in All projection")
	}
	click(t, tt, "未读")
	if !tt.HasText("Today") {
		t.Fatal("Today group with unread items disappeared")
	}
	if tt.HasText("Earlier") {
		t.Fatal("read-only group header remained visible in Unread projection")
	}
	dark.Set(true)
	for i := range items {
		items[i].Read = true
	}
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("Today") || !tt.HasText("已全部处理") {
		t.Fatal("caught-up Unread projection retained stale group header or missed caught-up message")
	}
	if tt.FrameRequested() {
		t.Fatal("grouped caught-up state schedules frames")
	}
}

func TestNotificationCenterSemanticColors(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/high-contrast=%t", mode, highContrast), func(t *testing.T) {
				app := theme.NewAppearance(theme.AppearanceOptions{
					Mode: mode, HighContrast: highContrast, PanelMaterial: theme.PanelTranslucent,
				})
				tok := app.Tokens()
				var s notificationcenter.State
				items := []notificationcenter.Item{
					{ID: "neutral", Title: "New update"},
					{ID: "success", Title: "Export complete", Tone: notificationcenter.Success, Detail: "File is ready"},
					{ID: "warning", Title: "Quota warning", Tone: notificationcenter.Warning},
					{ID: "danger", Title: "Build failed", Tone: notificationcenter.Danger},
				}
				if err := s.SetItems(items); err != nil {
					t.Fatal(err)
				}
				backdrop := st.RGB(190, 212, 232)
				tt := tester(t, func() {
					theme.AdoptAppearance(app)
					ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Style(st.Align(st.End)).Style(st.Background(backdrop)).Children(func() {
						notificationcenter.Center(&s, notificationcenter.Options{})
					})
				}, 640, 560, true)
				tt.SetPreferences(ui.Preferences{ReduceTransparency: mode != theme.AppearanceBlack})
				click(t, tt, "通知，4 条未读")
				tt.MoveTo(ui.Point{X: 1, Y: 1})
				popup, ok := tt.AccessByRole(ui.RolePopup, "通知")
				if !ok {
					t.Fatal("missing native popover")
				}
				face := tok.Surface.Overlay
				face.A = 255
				edge := tok.Border.Floating
				if mode != theme.AppearanceBlack && highContrast {
					edge = tok.Border.Strong
				}
				r := popup.Bounds
				x, y := int(r.X+r.W/2), int(r.Y)
				img := tt.Image()
				assertCenterPixel(t, img, x, y+5, face, "popover surface")
				assertCenterPixel(t, img, x, y, theme.Composite(edge, face), "popover perimeter")
				if mode == theme.AppearanceBlack {
					assertCenterPixel(t, img, x, y+2, st.RGB(0, 0, 0), "OLED inside edge")
					assertCenterPixel(t, img, x, y-2, backdrop, "OLED outside edge")
				}
				tones := []theme.Tone{tok.Status.Neutral, tok.Status.Success, tok.Status.Warning, tok.Status.Danger}
				for i, item := range items {
					row, ok := tt.AccessByRole(ui.RoleButton, item.Title)
					if !ok {
						t.Fatalf("missing notification %q", item.Title)
					}
					r := row.Bounds
					wellX, wellY := int(r.X), int(r.Y+r.H/2)
					well := theme.Composite(tones[i].Surface, face)
					assertCenterPixel(t, img, wellX+4, wellY, well, item.Title+" well")
					assertCenterPixel(t, img, wellX, wellY, theme.Composite(tones[i].Border, well), item.Title+" well perimeter")
				}

				click(t, tt, "Export complete")
				if !tt.HasText("File is ready") {
					t.Fatal("opening the themed row did not reveal its detail")
				}
				click(t, tt, "未读")
				for i := range items {
					items[i].Read = true
				}
				if err := s.SetItems(items); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if !tt.HasText("已全部处理") || tt.HasText("Export complete") {
					t.Fatal("Unread did not update to the caught-up state")
				}
			})
		}
	}
}

func assertCenterPixel(t *testing.T, img *image.RGBA, x, y int, want st.Color, role string) {
	t.Helper()
	got := img.RGBAAt(x, y)
	for _, delta := range []int{int(got.R) - int(want.R), int(got.G) - int(want.G), int(got.B) - int(want.B)} {
		if delta < -1 || delta > 1 {
			t.Fatalf("%s at (%d, %d) = %v, want %v", role, x, y, got, want)
		}
	}
}

func TestNotificationCenterTrailingOverlaysMirrorInRTL(t *testing.T) {
	for _, stamp := range []string{"", "8:15 AM"} {
		t.Run(fmt.Sprintf("timestamp=%q", stamp), func(t *testing.T) {
			s := notificationcenter.State{Open: ui.NewSignal(true)}
			if err := s.SetItems([]notificationcenter.Item{{ID: "a", Title: "Update", Time: stamp, Detail: "Details", Action: "View update"}}); err != nil {
				t.Fatal(err)
			}
			tt := tester(t, func() {
				ui.Column().Style(st.Padding(20)).Children(func() {
					notificationcenter.Center(&s, notificationcenter.Options{
						OnAction: func(string) {}, OnIntent: func(notificationcenter.Intent) {},
					})
				})
			}, 720, 650, true)
			tt.SetLocale("en")
			var detailInset float32
			for _, rtl := range []bool{false, true} {
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				trigger, found := tt.AccessByRole(ui.RoleButton, "Notifications, 1 Unread")
				count, countOK := tt.Find("1")
				if !found || !countOK || (count.X+count.W/2 < trigger.Bounds.X+trigger.Bounds.W/2) != rtl {
					t.Fatalf("rtl=%v: unread count is not at the trailing corner: %+v trigger=%+v", rtl, count, trigger.Bounds)
				}
				for _, expanded := range []bool{false, true} {
					if expanded {
						click(t, tt, "Update")
					}
					row, ok := tt.AccessByRole(ui.RoleButton, "Update")
					if !ok {
						t.Fatal("missing disclosure row")
					}
					r := row.Bounds
					if expanded {
						detail, ok := tt.Find("Details")
						if !ok {
							t.Fatal("missing details")
						}
						if !rtl {
							detailInset = detail.X - r.X
						} else if delta := r.X + r.W - detail.X - detail.W - detailInset; delta < -1 || delta > 1 {
							t.Fatalf("detail start inset changed by %.1f", delta)
						}
					}
					tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
					action, ok := tt.AccessByRole(ui.RoleButton, "View update")
					if !ok || (action.Bounds.X+action.Bounds.W/2 < r.X+r.W/2) != rtl {
						t.Fatalf("rtl=%v expanded=%v: action is not on the trailing half: %+v row=%+v", rtl, expanded, action.Bounds, r)
					}
					if stamp != "" {
						timeBox, ok := tt.Find(stamp)
						a := action.Bounds
						if !ok || (!rtl && timeBox.X < a.X+a.W) || (rtl && timeBox.X+timeBox.W > a.X) {
							t.Fatalf("timestamp overlaps the action at rtl=%v: stamp=%+v action=%+v", rtl, timeBox, a)
						}
					}
				}
				click(t, tt, "Update")
			}
		})
	}
}

func TestAbsentCenterState(t *testing.T) {
	var state *notificationcenter.State
	if state.SetItems(nil) == nil || state.UnreadCount() != 0 {
		t.Fatal("missing state accepted a snapshot or reported unread items")
	}
}

func TestCenterGroupHeaderAndRowKeysDoNotCollide(t *testing.T) {
	state := notificationcenter.State{Open: ui.NewSignal(true)}
	items := []notificationcenter.Item{
		{ID: "a", Group: "Today", Title: "Alpha notice", Preview: "First item", Detail: "Alpha detail", Action: "Open Alpha"},
		{ID: "group:a", Group: "Today", Title: "Prefixed notice", Preview: "Second item", Detail: "Prefixed detail", Action: "Open Prefixed"},
	}
	if err := state.SetItems(items); err != nil {
		t.Fatal(err)
	}
	var activated []string
	tt := tester(t, func() {
		ui.Row().Style(st.Width(st.Fill)).Style(st.Padding(16)).Style(st.Justify(st.End)).Children(func() {
			notificationcenter.Center(&state, notificationcenter.Options{
				OnAction: func(id string) { activated = append(activated, id) },
			})
		})
	}, 520, 480, true)
	tt.SetLocale("en")
	if !tt.HasText("Alpha notice") || !tt.HasText("Prefixed notice") {
		t.Fatalf("missing rows when IDs are \"a\" and \"group:a\": texts=%v", tt.Texts())
	}
	click(t, tt, "Alpha notice")
	if !tt.HasText("Alpha detail") {
		t.Fatalf("expanding \"a\" failed: texts=%v", tt.Texts())
	}
	click(t, tt, "Open Alpha")
	click(t, tt, "Prefixed notice")
	if !tt.HasText("Prefixed detail") {
		t.Fatalf("expanding \"group:a\" failed: texts=%v", tt.Texts())
	}
	click(t, tt, "Open Prefixed")
	if len(activated) != 2 || activated[0] != "a" || activated[1] != "group:a" {
		t.Fatalf("actions = %v, want [a group:a]", activated)
	}
}

func TestEmptyInboxReplacesRemovedRowsWithoutOverprint(t *testing.T) {
	state := notificationcenter.NewState()
	items := unreadSnapshot(9)
	for i := range items {
		items[i].Read = true
		items[i].Group = "Today"
		items[i].Preview = "The latest changes are ready to review."
	}
	if err := state.SetItems(items); err != nil {
		t.Fatal(err)
	}
	state.SetOpen(true)
	tt := tester(t, func() { notificationcenter.Center(state, notificationcenter.Options{}) }, 640, 720)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if err := state.SetItems(nil); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	label, ok := tt.Find("No notifications")
	if !ok {
		t.Fatal("missing empty state")
	}
	first := tt.Image()
	tt.Advance(time.Second)
	settled := tt.Image()
	for y := int(label.Y) - 50; y < int(label.Y+label.H); y++ {
		for x := int(label.Center().X) - 145; x < int(label.Center().X)+145; x++ {
			if first.RGBAAt(x, y) != settled.RGBAAt(x, y) {
				t.Fatalf("old row painted over empty label at %d,%d", x, y)
			}
		}
	}
}

func TestGroupDividerFollowsSurvivingRow(t *testing.T) {
	state := notificationcenter.NewState()
	items := []notificationcenter.Item{
		{ID: "a", Group: "Today", Title: "Current report"},
		{ID: "b", Group: "Yesterday", Title: "Previous report"},
		{ID: "c", Group: "Yesterday", Title: "Earlier report"},
	}
	if err := state.SetItems(items); err != nil {
		t.Fatal(err)
	}
	state.SetOpen(true)
	tt := tester(t, func() { notificationcenter.Center(state, notificationcenter.Options{}) }, 640, 720)
	tt.Advance(time.Second)
	gap := func() float32 {
		header, h := tt.Find("Yesterday")
		row, r := tt.Find("Previous report")
		if !h || !r {
			t.Fatal("missing group or row")
		}
		return row.Y - header.Y - header.H
	}
	before := gap()
	if err := state.SetItems(items[1:]); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	if got := gap(); got > before+8 || got < before-8 {
		t.Fatalf("divider moved away from its row during removal: gap %v, was %v", got, before)
	}
}
