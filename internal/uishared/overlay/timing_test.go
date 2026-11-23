package overlay

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLeaveGraceLifecycleAndScheduling(t *testing.T) {
	var grace LeaveGrace
	held := true
	open := true
	delay := HoverPanelCloseDelay

	tt := ui.NewTester(func(c *ui.Context) {
		if !open {
			return
		}
		if held {
			grace.Reset()
			return
		}
		if !grace.Hold(c, c.Now(), delay) {
			open = false
		}
	}, 200, 120)

	if grace.Active() || !open {
		t.Fatalf("expected inactive grace while held: active=%v open=%v", grace.Active(), open)
	}

	// Leaving starts the grace countdown and keeps open until the deadline.
	held = false
	tt.Frame()
	if !open || !grace.Active() {
		t.Fatalf("expected active grace on leave: active=%v open=%v", grace.Active(), open)
	}

	tt.Advance(delay - 10*time.Millisecond)
	if !open || !grace.Active() {
		t.Fatalf("expired before delay: active=%v open=%v", grace.Active(), open)
	}

	// Returning before expiry resets the countdown cleanly.
	held = true
	tt.Frame()
	if !open || grace.Active() {
		t.Fatalf("reentry did not reset grace: active=%v open=%v", grace.Active(), open)
	}
	tt.Advance(delay * 2)
	if !open || tt.FramePending() {
		t.Fatalf("reentered state unexpectedly closed or kept frames pending: open=%v pending=%v", open, tt.FramePending())
	}

	// Leaving for the full duration closes on deadline and stops scheduling frames.
	held = false
	tt.Frame()
	tt.Advance(delay - time.Millisecond)
	if !open {
		t.Fatal("closed 1ms early")
	}
	tt.Advance(2 * time.Millisecond)
	if open || grace.Active() {
		t.Fatalf("did not close cleanly at deadline: active=%v open=%v", grace.Active(), open)
	}
	if tt.FramePending() {
		t.Fatal("settled close left a frame pending")
	}
}

func TestLeaveGraceZeroAndNegativeDelay(t *testing.T) {
	now := time.Unix(100, 0)
	var g LeaveGrace
	if g.Hold(nil, now, 0) || g.Active() {
		t.Fatal("zero delay should expire immediately")
	}
	if g.Hold(nil, now, -10*time.Millisecond) || g.Active() {
		t.Fatal("negative delay should expire immediately")
	}
	if g.Expired(now, HoverPreviewCloseDelay) {
		t.Fatal("inactive grace reported expired")
	}
	if !g.Hold(nil, now, HoverPreviewCloseDelay) {
		t.Fatal("positive delay should hold")
	}
	if g.Expired(now.Add(HoverPreviewCloseDelay-time.Millisecond), HoverPreviewCloseDelay) {
		t.Fatal("reported expired before delay")
	}
	if !g.Expired(now.Add(HoverPreviewCloseDelay), HoverPreviewCloseDelay) {
		t.Fatal("did not report expired at delay")
	}
}

func TestUnifiedTimingHierarchy(t *testing.T) {
	if HoverPreviewCloseDelay >= HoverPanelCloseDelay {
		t.Fatalf("read-only preview grace (%v) must be shorter than enterable panel grace (%v)",
			HoverPreviewCloseDelay, HoverPanelCloseDelay)
	}
	if HoverOpenDelay <= 0 || HoverWarmWindow <= HoverOpenDelay || ExitDuration <= 0 {
		t.Fatalf("unexpected timing baseline: open=%v warm=%v exit=%v",
			HoverOpenDelay, HoverWarmWindow, ExitDuration)
	}
}
