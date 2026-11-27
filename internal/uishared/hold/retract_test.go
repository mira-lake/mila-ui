package hold

import (
	"math"
	"testing"
	"time"
)

func TestRetractTrackerLifecycle(t *testing.T) {
	const base, extra = 100 * time.Millisecond, 40 * time.Millisecond
	start := time.Unix(10, 0)
	var r RetractTracker
	sync := func(at time.Time) bool { return r.Sync(at, true, false, base, extra) }
	if sync(start) {
		t.Fatal("zero tracker retracted")
	}
	r.TrackActive(start, time.Second)
	released := start.Add(time.Second / 2)
	if !sync(released) {
		t.Fatal("half-complete hold did not retract")
	}
	at, dur, from := r.RetractTiming()
	if !at.Equal(released) || dur != 120*time.Millisecond || from != 0.5 {
		t.Fatalf("retract window = (%v, %v, %v)", at, dur, from)
	}
	if !sync(at.Add(dur-1)) || sync(at.Add(dur)) {
		t.Fatal("retract did not end at its deadline")
	}
	for _, stop := range []string{"new hold", "disallowed", "immediate cancellation", "clear"} {
		r.TrackActive(start, time.Second)
		if !sync(released) {
			t.Fatalf("%s: expected an active retract", stop)
		}
		switch stop {
		case "new hold":
			r.TrackActive(released, time.Second)
		case "disallowed":
			r.Sync(released, false, false, base, extra)
		case "immediate cancellation":
			r.Sync(released, true, true, base, extra)
		case "clear":
			r.Clear()
		}
		if at, _, _ := r.RetractTiming(); !at.IsZero() {
			t.Errorf("%s left the old retract active", stop)
		}
	}
}

func TestRetractTrackerIgnoresEmptyProgress(t *testing.T) {
	at := time.Unix(10, 0)
	for _, tc := range []struct{ length, elapsed time.Duration }{
		{0, time.Second}, {-time.Second, time.Second}, {time.Second, -1}, {time.Second, 10 * time.Millisecond},
	} {
		var r RetractTracker
		r.TrackActive(at, tc.length)
		if r.Sync(at.Add(tc.elapsed), true, false, DefaultRetractBase, DefaultRetractExtra) {
			t.Errorf("retracting after %v of a %v hold", tc.elapsed, tc.length)
		}
	}
}

func TestRetractSampleAndSmoothstep(t *testing.T) {
	for _, tc := range []struct{ from, elapsed, fraction, fill, edge float32 }{
		{2, -1, 1, 1, 1}, {-1, 0, 0, 1, 1}, {0.8, 0.5, 0.145, 0.75, 0.25}, {1, 2, 0, 0, 0},
	} {
		fraction, fill, edge := RetractSample(tc.from, tc.elapsed)
		if math.Abs(float64(fraction-tc.fraction)) > 1e-6 || fill != tc.fill || edge != tc.edge {
			t.Errorf("RetractSample(%v, %v) = (%v, %v, %v), want (%v, %v, %v)", tc.from, tc.elapsed, fraction, fill, edge, tc.fraction, tc.fill, tc.edge)
		}
	}
	for input, want := range map[float32]float32{-1: 0, 0: 0, 0.25: 0.15625, 1: 1, 2: 1} {
		if got := Smoothstep(input); got != want {
			t.Errorf("Smoothstep(%v) = %v, want %v", input, got, want)
		}
	}
}
