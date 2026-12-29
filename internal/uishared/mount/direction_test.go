package mount

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDirectionFollowsWindowAndHonorsLocalOverride(t *testing.T) {
	var local ui.Reader[ui.Direction]
	var rtl *ui.Signal[bool]
	var changes []bool
	tt := newTester(t, func() {
		c := ui.Current()
		local = WatchDirection(c, ui.Row().Direction(ui.LeftToRight))
		rtl = WatchRTL(c, ui.Row(), func(next bool) {
			if next != rtl.Peek() {
				t.Error("direction callback ran before the signal changed")
			}
			changes = append(changes, next)
		})
	})
	tt.Frame()
	if rtl.Peek() || len(changes) != 0 {
		t.Fatalf("unexpected initial state %t, changes %v", rtl.Peek(), changes)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if local.Peek() != ui.LeftToRight || !rtl.Peek() {
		t.Fatalf("local direction %v, inherited RTL %t", local.Peek(), rtl.Peek())
	}
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()
	if !slices.Equal(changes, []bool{true, false}) {
		t.Fatalf("direction changes %v", changes)
	}
}

func TestDirectionFollowsLocalChanges(t *testing.T) {
	var parent, el ui.Element
	var dir ui.Reader[ui.Direction]
	var rtl *ui.Signal[bool]
	var changes []bool
	tt := newTester(t, func() {
		parent = ui.Column()
		parent.Children(func() { el = ui.Row() })
		dir = WatchDirection(ui.Current(), el)
		rtl = WatchRTL(ui.Current(), el, func(next bool) {
			changes = append(changes, next)
		})
	})
	for i, target := range []ui.Element{parent, el, el, el} {
		next := ui.RightToLeft
		if i%2 != 0 {
			next = ui.LeftToRight
		}
		target.Direction(next)
		tt.Frame()
		if dir.Peek() != next || rtl.Peek() != (next == ui.RightToLeft) {
			t.Fatalf("want %v, got %v and RTL %t", next, dir.Peek(), rtl.Peek())
		}
	}
	if !slices.Equal(changes, []bool{true, false, true, false}) {
		t.Fatalf("direction changes %v", changes)
	}
}

func TestDirectionTracksElementAndReparenting(t *testing.T) {
	var left, right, el ui.Element
	var dir ui.Reader[ui.Direction]
	var memo *ui.Memo[ui.Direction]
	var rtl *ui.Signal[bool]
	var changes []bool
	var observed []ui.Direction
	tt := newTester(t, func() {
		c := ui.Current()
		left = ui.Column()
		right = ui.Column().Direction(ui.RightToLeft)
		right.Children(func() {
			el = ui.Row()
			dir = WatchDirection(c, el)
			rtl = WatchRTL(c, el, func(next bool) { changes = append(changes, next) })
			memo = ui.NewMemo(func() ui.Direction { return Direction(c, el) })
			ui.Watch(func() ui.Direction { return Direction(c, el) }, func(next, _ ui.Direction) {
				observed = append(observed, next)
			})
			if dir.Peek() != ui.RightToLeft || !rtl.Peek() || len(changes) != 0 {
				t.Fatal("initial direction was not seeded silently")
			}
		})
	})
	check := func(want ui.Direction) {
		t.Helper()
		tt.Frame()
		if dir.Peek() != want || rtl.Peek() != (want == ui.RightToLeft) || memo.Peek() != want || observed[len(observed)-1] != want {
			t.Errorf("want %v, got dir=%v rtl=%v memo=%v watch=%v", want, dir.Peek(), rtl.Peek(), memo.Peek(), observed)
		}
	}
	check(ui.RightToLeft)
	for range 2 {
		right.Direction(ui.LeftToRight)
		check(ui.LeftToRight)
		right.Direction(ui.RightToLeft)
		check(ui.RightToLeft)
	}
	if !el.ReparentTo(left) {
		t.Fatal("move to left failed")
	}
	check(ui.LeftToRight)
	if !el.ReparentTo(right) {
		t.Fatal("move to right failed")
	}
	check(ui.RightToLeft)
	el.Direction(ui.LeftToRight)
	check(ui.LeftToRight)
	if !slices.Equal(changes, []bool{false, true, false, true, false, true, false}) {
		t.Fatalf("direction changes %v", changes)
	}
}

func TestDirectionImmediateReads(t *testing.T) {
	var btn ui.Element
	var event, drawn ui.Direction
	tt := newTester(t, func() {
		c := ui.Current()
		btn = ui.Button("Act").Direction(ui.RightToLeft)
		if PeekDirection(c, btn) != ui.RightToLeft {
			t.Fatal("initial sample ignored local direction")
		}
		btn.OnClick(func() { event = PeekDirection(c, btn) })
		btn.DrawOver(func(p *ui.Painter, r ui.Rect) { drawn = PeekDirection(c, btn) })
	})
	tt.ClickAt(btn.Bounds().Center())
	if event != ui.RightToLeft || drawn != ui.RightToLeft {
		t.Fatalf("event=%v draw=%v", event, drawn)
	}
}
