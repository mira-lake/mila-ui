package working_test

import (
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
)

// A Tester ends each input and Advance with a 16 ms frame.
const refresh = 16 * time.Millisecond

func newWindow(t testing.TB, view func(), width, height int, opts ...testkit.Option) *testkit.Harness {
	t.Helper()
	options := []testkit.Option{testkit.WithSize(float32(width), float32(height)), testkit.WithoutTheme()}
	tt := testkit.New(t, view, append(options, opts...)...)
	// Size bindings receive their first value after layout. Run at most
	// one requested frame to apply it, without waiting for motion to settle.
	if tt.FrameRequested() {
		tt.Frame()
	}
	return tt
}

func pending(tt *testkit.Harness) bool {
	return tt.FrameRequested() || tt.Animating() || tt.Timers() != 0
}

// sampleAt forces a full repaint on the exact target frame, even when
// the regular cadence would leave the display at its preceding deadline.
func sampleAt(t testing.TB, tt *testkit.Harness, target time.Time) {
	t.Helper()
	d := target.Sub(tt.Now())
	if d >= 2*refresh {
		tt.Advance(d - 2*refresh)
	}
	tt.SetScale(1)
	if at := tt.Now(); !at.Equal(target) {
		t.Fatalf("sample at %v, want %v", at, target)
	}
}
