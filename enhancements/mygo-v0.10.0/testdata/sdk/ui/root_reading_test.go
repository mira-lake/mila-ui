package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"testing"
	"time"
)

func TestRootMomentumRetainsActionAcrossConsumers(t *testing.T) {
	var outer, inner ScrollState
	var out, in []ConsumedScroll
	tt := coreNewTester(func(c *context) {
		outer.UserScroll = func(e ConsumedScroll) { out = append(out, e) }
		inner.UserScroll = func(e ConsumedScroll) { in = append(in, e) }
		coreScroll(c).Size(300, 250).TrackScroll(&outer).Children(func() {
			coreColumn(c).Children(func() {
				coreScroll(c).Size(180, 100).TrackScroll(&inner).Children(func() { coreBox(c).Size(180, 300) })
				coreBox(c).Size(280, 1400)
			})
		})
	}, 350, 300)
	tt.Scroll(250, 160, 0, 20)
	if len(out) != 1 {
		t.Fatal("missing prior main action")
	}
	previous := out[0].Sequence
	outer.ScrollTo(0, 0, Animation{})
	tt.Frame()
	tt.Scroll(80, 40, 0, 120)
	tt.send(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 80, Y: 40, Precise: true})
	for i := 0; i < 2; i++ {
		tt.send(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 80, Y: 40, DY: 120, Precise: true, Momentum: true})
	}
	if len(in) < 2 || len(out) < 2 {
		t.Fatalf("missing routed events inner=%+v outer=%+v", in, out)
	}
	if in[0].Sequence == previous || out[len(out)-1].Sequence != in[0].Sequence {
		t.Fatalf("tail lost original action across consumer change inner=%+v outer=%+v", in, out)
	}
}

func TestRootOtherScrollCannotRelabelWheelContinuation(t *testing.T) {
	var outer, inner ScrollState
	var out, in []ConsumedScroll
	tt := coreNewTester(func(c *context) {
		outer.UserScroll = func(e ConsumedScroll) { out = append(out, e) }
		inner.UserScroll = func(e ConsumedScroll) { in = append(in, e) }
		coreScroll(c).Size(300, 250).TrackScroll(&outer).Children(func() {
			coreColumn(c).Children(func() {
				coreScroll(c).Size(180, 100).TrackScroll(&inner).Children(func() { coreBox(c).Size(180, 400) })
				coreBox(c).Size(280, 1400)
			})
		})
	}, 350, 300)
	tt.Wheel(250, 160, 0, 200)
	tt.Scroll(80, 40, 0, 20)
	tt.Advance(60 * time.Millisecond)
	if len(out) < 2 || len(in) != 1 {
		t.Fatalf("missing wheel/inner fixture outer=%+v inner=%+v", out, in)
	}
	for _, e := range out {
		if e.Sequence != out[0].Sequence {
			t.Fatalf("wheel continuation relabeled %+v", out)
		}
	}
	if in[0].Sequence <= out[0].Sequence {
		t.Fatal("new direct action not monotonic")
	}
}
