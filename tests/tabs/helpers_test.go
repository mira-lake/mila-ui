package tabs_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func framePending(h *testkit.Harness) bool {
	if h.Animating() || h.FrameRequested() {
		return true
	}
	if d, ok := h.NextTimer(); ok && d <= 40*time.Millisecond {
		return true
	}
	return false
}

func assertZeroComponentTimersAndIdle(t *testing.T, h *testkit.Harness, baselineTimers int) {
	t.Helper()
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("expected immediate idle state without animation/frame request: %s", framePendingDesc(h))
	}
	if got := h.Timers(); got > baselineTimers {
		t.Fatalf("component leaked timers above baseline: timers=%d baseline=%d (%s)", got, baselineTimers, framePendingDesc(h))
	}
	before := h.Stats().Frames
	h.Advance(2 * time.Second)
	if after := h.Stats().Frames; after != before || h.Animating() || h.FrameRequested() || h.Timers() > baselineTimers {
		t.Fatalf("expected zero frames across 2s advance: frames=%d timers=%d baseline=%d (%s)",
			after-before, h.Timers(), baselineTimers, framePendingDesc(h))
	}
}

func framePendingDesc(h *testkit.Harness) string {
	d, ok := h.NextTimer()
	return fmt.Sprintf("anim=%v req=%v timers=%d nextTimer=(%v,%v)", h.Animating(), h.FrameRequested(), h.Timers(), d, ok)
}

func tabPixel(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func moveSliceItem[T any](items []T, from, to int) []T {
	if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
		return items
	}
	next := slices.Clone(items)
	item := next[from]
	next = append(next[:from], next[from+1:]...)
	next = append(next[:to], append([]T{item}, next[to:]...)...)
	return next
}

func indexOfString(items []string, target string) int {
	for i, v := range items {
		if v == target {
			return i
		}
	}
	return -1
}

func tabCenter(t *testing.T, h *testkit.Harness, label string) (float32, float32, ui.Rect) {
	t.Helper()
	info, ok := h.AccessByRole(ui.RoleTab, label)
	if !ok {
		t.Fatalf("missing tab %q", label)
	}
	b := info.Bounds
	return b.X + b.W/2, b.Y + b.H/2, b
}

func rectContains(outer, inner ui.Rect, tol float32) bool {
	return inner.X >= outer.X-tol &&
		inner.Y >= outer.Y-tol &&
		inner.X+inner.W <= outer.X+outer.W+tol &&
		inner.Y+inner.H <= outer.Y+outer.H+tol
}

func accessInRect(h *testkit.Harness, container ui.Rect, role ui.AccessRole, name string) (ui.AccessInfo, bool) {
	for _, a := range h.AccessAll() {
		if a.Role == role && a.Name == name && a.Bounds.W > 0 && a.Bounds.H > 0 && rectContains(container, a.Bounds, 1) {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func clickAccess(h *testkit.Harness, a ui.AccessInfo) {
	h.ClickAt(pt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2))
}

func assertNoScrollArrows(t *testing.T, h *testkit.Harness) {
	t.Helper()
	if _, ok := h.AccessByRole(ui.RoleButton, "Scroll to earlier tabs"); ok {
		t.Fatal("unexpected backward scroll arrow in TabOverflowCompress mode")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Scroll to later tabs"); ok {
		t.Fatal("unexpected forward scroll arrow in TabOverflowCompress mode")
	}
}

func assertNoIdleFrames(t *testing.T, h *testkit.Harness) {
	t.Helper()
	h.Advance(200 * time.Millisecond)
	before := h.Stats().Frames
	h.Advance(2 * time.Second)
	if after := h.Stats().Frames; after != before || framePending(h) {
		t.Fatalf("expected zero idle frames, got %d frames (%s)", after-before, framePendingDesc(h))
	}
}
