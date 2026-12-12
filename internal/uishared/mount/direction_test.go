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
