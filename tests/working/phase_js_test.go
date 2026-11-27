package working_test

import (
	"bytes"
	"fmt"
	"syscall/js"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/working"
)

func TestWorkingActivityEquivalentPhases(t *testing.T) {
	// Tester starts at the host's wall clock. Bind the browser clock to a real
	// Date only for construction; Advance drives the painter from then on.
	date := js.Global().Get("Date")
	prototype := date.Get("prototype")
	getTime := prototype.Get("getTime")
	start := func(t *testing.T, at time.Time, variant working.WorkingActivityVariant) *ui.Tester {
		t.Helper()
		prototype.Set("getTime", getTime.Call("bind", date.New(at.UnixMilli())))
		defer prototype.Set("getTime", getTime)
		tt := ui.NewTester(func(c *ui.Context) {
			working.WorkingActivity(c, working.WorkingActivityOptions{Variant: variant, Active: true})
		}, 28, 28)
		if !tt.Now().Equal(at) {
			t.Fatalf("painter clock started at %v, want %v", tt.Now(), at)
		}
		return tt
	}
	// 48 seconds is a whole number of cycles for every wall-clock marker.
	for variant := working.WorkingCodex; variant <= working.WorkingRaster; variant++ {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			before := start(t, time.Unix(-1, 0), variant)
			after := start(t, time.Unix(47, 0), variant)
			future := start(t, time.Date(2500, 1, 1, 0, 0, 47, 0, time.UTC), variant)
			for _, delta := range []time.Duration{0, 387 * time.Millisecond, 613*time.Millisecond - 1, 1, 200 * time.Millisecond} {
				for _, tt := range []*ui.Tester{before, after, future} {
					tt.Advance(delta)
					tt.Frame()
				}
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
