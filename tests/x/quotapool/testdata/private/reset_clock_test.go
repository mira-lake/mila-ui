package quotapool

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestResetColumnUpdatesMonotonicToWallClock(t *testing.T) {
	ui.TakeTurn(t)
	base := time.Now()
	rMono := base.Add(20 * time.Minute)
	rWall := rMono.Round(0)
	if !rMono.Equal(rWall) || rMono == rWall {
		t.Fatalf("precondition failed: mono=%v wall=%v", rMono, rWall)
	}
	winSig := ui.NewSignal(Window{ID: "a", Label: "Day", Remaining: 24, ResetsAt: rMono})
	clockCalls := 0
	clock := func() resetClock {
		clockCalls++
		return resetClock{column: true, now: base}
	}
	tt := ui.NewTester(func() {
		c := ui.Current()
		root := ui.Box()
		card := &detail{
			root:     root,
			visible:  ui.NewSignal(true),
			resetTip: ui.NewSignal[uint64](0),
			c:        c,
			host:     observeHost(root),
			pool:     source(nil),
		}
		card.resetSelected = ui.NewSelector(card.resetTip)
		root.Children(func() {
			card.resetColumn(root, winSig.Get, clock, s.Attr{})
		})
	}, 200, 60)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()

	before := clockCalls
	winSig.Set(Window{ID: "a", Label: "Day", Remaining: 25, ResetsAt: rWall})
	tt.Frame()
	if clockCalls == before {
		t.Fatalf("resetColumn retained stale monotonic ResetsAt across Round(0) update (clockCalls stayed %d)", clockCalls)
	}

	afterWall := clockCalls
	winSig.Set(Window{ID: "a", Label: "Day", Remaining: 26, ResetsAt: rWall})
	tt.Frame()
	if clockCalls != afterWall {
		t.Fatalf("identical ResetsAt recomputed countdown: clockCalls=%d, want %d", clockCalls, afterWall)
	}
}
