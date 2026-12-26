package notificationcenter_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestTriggerFocusRoundTrip(t *testing.T) {
	for _, mode := range []string{"host", "popover"} {
		t.Run(mode, func(t *testing.T) {
			state := notificationcenter.NewState()
			var bell ui.Element
			clicks, leaves := 0, 0
			tt := tester(t, func() {
				if mode == "popover" {
					bell = notificationcenter.Center(state, notificationcenter.Options{})
					return
				}
				bell = notificationcenter.BellButton(1, notificationcenter.BellButtonOptions{OnClick: func() { clicks++ }}).OnFocusLeave(func() { leaves++ })
				ui.ButtonBase().Label("Next").Style(s.Size(44)).OnClick(func() {})
			}, 640, 720, true)
			point := bell.Bounds().Center()
			if mode == "popover" {
				tt.ClickAt(point)
				if !state.Open.Peek() {
					t.Fatal("popover not open")
				}
			}
			tt.Press(point, 0)
			tt.Key(0, ui.KeyTab)
			if bell.Focused() {
				t.Fatal("focus did not leave bell")
			}
			tt.Key(ui.Shift, ui.KeyTab)
			if !bell.Focused() {
				t.Fatal("focus did not return to bell")
			}
			tt.Release(point)
			if mode == "popover" && !state.Open.Peek() {
				t.Fatal("old press closed popover")
			}
			if mode == "host" && (clicks != 0 || leaves != 1) {
				t.Fatalf("clicks %d leaves %d", clicks, leaves)
			}
		})
	}
}

func TestModifiedRepeatReachesAncestor(t *testing.T) {
	var bell ui.Element
	repeats := 0
	tt := tester(t, func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Repeat && k.Mods == ui.Shift {
				repeats++
				return true
			}
			return false
		}).Children(func() { bell = notificationcenter.BellButton(1, notificationcenter.BellButtonOptions{}) })
	}, 640, 720, true)
	bell.Focus()
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.KeyPress(ui.Shift, key)
		tt.KeyRepeat(ui.Shift, key)
		tt.KeyRelease(ui.Shift, key)
	}
	if repeats != 2 {
		t.Fatalf("ancestor saw %d modified repeats", repeats)
	}
}

func TestRowTraversalAcrossUnmountedRows(t *testing.T) {
	for _, mode := range []string{"forward", "reverse", "expanded"} {
		t.Run(mode, func(t *testing.T) {
			items := capacityItems()[:20]
			for i := range items {
				items[i].Title = "Item " + items[i].ID
				items[i].Preview = "Preview " + items[i].ID
			}
			items[8].Detail = strings.Repeat("More information about this update. ", 80)
			state := notificationcenter.NewState()
			if err := state.SetItems(items); err != nil {
				t.Fatal(err)
			}
			state.SetOpen(true)
			tt := tester(t, func() { notificationcenter.Center(state, notificationcenter.Options{}) }, 320, 360, true)
			tt.Advance(time.Second)
			start, step, mods := 0, 1, ui.Modifiers(0)
			if mode == "reverse" {
				start, step, mods = 19, -1, ui.Shift
			}
			if mode == "expanded" {
				start = 8
			}
			if err := tt.Focus(items[start].Preview); err != nil {
				t.Fatal(err)
			}
			if mode == "expanded" {
				tt.Key(0, ui.KeyEnter)
				tt.Advance(time.Second)
				if b, ok := tt.AccessByRole(ui.RoleButton, items[start].Title); !ok || !b.Expanded {
					t.Fatal("row not expanded")
				}
			}
			for i := start + step; i >= 0 && i < len(items); i += step {
				tt.Key(mods, ui.KeyTab)
				if b, ok := tt.AccessByRole(ui.RoleButton, items[i].Title); !ok || !b.Focused {
					t.Fatalf("missed %s", items[i].Title)
				}
			}
		})
	}
}

func TestCompactAnchorAndHint(t *testing.T) {
	state := notificationcenter.NewState()
	if err := state.SetItems(capacityItems()[:2]); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() {
		ui.Column().Style(s.PaddingTop(140)).Children(func() {
			notificationcenter.Center(state, notificationcenter.Options{OnIntent: func(notificationcenter.Intent) {}, Labels: notificationcenter.Labels{MarkAll: prop.Str("Read everything")}})
		})
	}, 320, 320, true)
	click(t, tt, "通知，2 条未读")
	if b, ok := tt.AccessByRole(ui.RoleScroll, "通知"); !ok || b.Bounds.H < 46 {
		t.Errorf("list clipped %+v", b.Bounds)
	}
	tt.MoveTo(buttonPoint(t, tt, "Read everything"))
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Read everything"); !ok {
		t.Error("missing icon action hint")
	}
}

func TestBellSuppressedReleaseUnderOverlay(t *testing.T) {
	ignore := ui.NewSignal(false)
	var bell ui.Element
	clicks := 0
	tt := tester(t, func() {
		ui.Row().Style(s.Size(160, 48)).IgnoreInput(ignore).Children(func() {
			bell = notificationcenter.BellButton(1, notificationcenter.BellButtonOptions{OnClick: func() { clicks++ }})
			ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(32767)).PassThrough(false)
		})
	}, 320, 360, true)
	p := bell.Bounds().Center()
	tt.Press(p, 0)
	if !bell.Focused() {
		t.Fatal("bell did not get press focus")
	}
	ignore.Set(true)
	ui.Flush()
	tt.Release(p)
	if clicks != 0 {
		t.Fatal("suppressed release activated the bell")
	}
}

func TestScrollRevealsExistingRowsInPlace(t *testing.T) {
	items := capacityItems()
	items[32].Title = "Earlier update"
	state := notificationcenter.NewState()
	if err := state.SetItems(items); err != nil {
		t.Fatal(err)
	}
	state.SetOpen(true)
	tt := tester(t, func() { notificationcenter.Center(state, notificationcenter.Options{}) }, 640, 720)
	tt.Advance(time.Second)
	viewport, _ := tt.AccessByRole(ui.RoleScroll, "通知")
	tt.Scroll(viewport.Bounds.Center(), 0, 1850)
	tt.Frame()
	tt.Frame()
	b, ok := tt.AccessByRole(ui.RoleButton, items[32].Title)
	if !ok || b.Offscreen {
		t.Fatal("row did not mount")
	}
	tt.Advance(time.Second)
	settled, _ := tt.AccessByRole(ui.RoleButton, items[32].Title)
	if b.Bounds.Y != settled.Bounds.Y {
		t.Errorf("row moved from %v to %v after scroll", b.Bounds.Y, settled.Bounds.Y)
	}
}
