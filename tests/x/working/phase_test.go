package working_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestWorkingActivityEquivalentPhases(t *testing.T) {
	// Each window starts at the specified presentation time.
	start := func(t *testing.T, at time.Time, variant working.ActivityVariant) *testkit.Harness {
		t.Helper()
		tt := testkit.New(t, func() {
			working.Activity(true, working.ActivityOptions{Variant: variant})
		}, testkit.WithSize(28, 28), testkit.WithoutTheme(), testkit.WithNow(at.Add(-refresh)))
		if !tt.Now().Equal(at) {
			t.Fatalf("painter clock started at %v, want %v", tt.Now(), at)
		}
		return tt
	}
	// 48 seconds is a whole number of cycles for every wall-clock marker.
	for variant := working.ActivityCodex; variant <= working.ActivityRaster; variant++ {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			windows := []*testkit.Harness{
				start(t, time.Unix(-1, 0), variant),
				start(t, time.Unix(47, 0), variant),
				start(t, time.Date(2500, 1, 1, 0, 0, 47, 0, time.UTC), variant),
			}
			for _, delta := range []time.Duration{0, 387 * time.Millisecond, 613*time.Millisecond - 1, 1, 200 * time.Millisecond} {
				for i, tt := range windows {
					switch {
					case delta >= 2*refresh:
						sampleAt(t, tt, tt.Now().Add(delta))
					case delta > 0:
						// A nanosecond step straddles the epoch. Start an
						// independent frame at that exact wall-clock phase.
						windows[i] = start(t, tt.Now().Add(delta), variant)
					}
				}
				before, after, future := windows[0], windows[1], windows[2]
				if !bytes.Equal(after.Image().Pix, future.Image().Pix) {
					t.Fatalf("unequal marker pixels at equivalent phases %v and %v", after.Now(), future.Now())
				}
				if !bytes.Equal(before.Image().Pix, after.Image().Pix) {
					t.Fatalf("unequal marker pixels at equivalent phases %v and %v", before.Now(), after.Now())
				}
			}
		})
	}
}
