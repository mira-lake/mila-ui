package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"testing"
	"time"
)

func TestReviewHorizontalKeepsVerticalAnchor(t *testing.T) {
	var s ScrollState
	var h Handle
	before := float32(100)
	calls := 0
	tt := NewTester(func(c *Context) {
		s.UserScroll = func(e ConsumedScroll) { calls++; t.Logf("horizontal callback %+v", e) }
		ScrollBoth(c).Size(250, 200).TrackScroll(&s).Children(func() {
			Column(c).Width(800).Children(func() { Box(c).Height(before); Text(c, "exact row").Bind(&h); Box(c).Height(700) })
		})
	}, 300, 250)
	s.ReadAnchor = &ScrollReadAnchor{Target: h, Offset: 30}
	tt.Frame()
	old := s.Y
	tt.Scroll(80, 80, 60, 0)
	before += 100
	tt.Frame()
	if s.ReadAnchor == nil || s.Y != old+100 {
		t.Fatalf("horizontal input discarded vertical anchor: callbacks=%d anchor=%v Y=%g expected=%g", calls, s.ReadAnchor, s.Y, old+100)
	}
}
func TestReviewMomentumSingleSequence(t *testing.T) {
	var s ScrollState
	var events []ConsumedScroll
	tt := coreNewTester(func(c *context) {
		s.UserScroll = func(e ConsumedScroll) { events = append(events, e) }
		coreScroll(c).Size(250, 200).TrackScroll(&s).Children(func() { coreBox(c).Size(200, 1200) })
	}, 300, 250)
	tt.Scroll(80, 80, 0, 100)
	tt.send(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 80, Y: 80, DY: 50, Precise: true, Momentum: true})
	tt.send(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 80, Y: 80, DY: 25, Precise: true, Momentum: true})
	t.Logf("finger + momentum events: %+v", events)
	for _, e := range events[1:] {
		if e.Sequence != events[0].Sequence {
			t.Fatalf("one trackpad gesture has distinct pagination sequences: %+v", events)
		}
	}
}
func TestReviewProgramAndNestedAnchorNegative(t *testing.T) {
	var s, inner ScrollState
	var h Handle
	events := 0
	hidden := false
	tt := NewTester(func(c *Context) {
		s.UserScroll = func(e ConsumedScroll) { events++ }
		Scroll(c).TrackScroll(&s).Size(250, 200).Children(func() {
			Column(c).Children(func() {
				Scroll(c).TrackScroll(&inner).Size(200, 100).Hidden(hidden).Children(func() { Text(c, "nested target").Bind(&h); Box(c).Height(500) })
				Box(c).Height(1500)
			})
		})
	}, 300, 250)
	s.ReadAnchor = &ScrollReadAnchor{Target: h}
	tt.Frame()
	if s.ReadAnchor.Found {
		t.Fatal("nested target accepted")
	}
	hidden = true
	tt.Frame()
	if s.ReadAnchor.Found {
		t.Fatal("hidden nested accepted")
	}
	s.ReadAnchor = nil
	s.ScrollTo(0, 500, Smooth)
	tt.Frame()
	tt.Advance(time.Second)
	if events != 0 || s.Y < 499.5 || s.Y > 500.5 {
		t.Fatalf("programmatic animation events=%d Y=%g", events, s.Y)
	}
}
func TestReviewWheelContinuationSequences(t *testing.T) {
	var s ScrollState
	var es []ConsumedScroll
	tt := NewTester(func(c *Context) {
		s.UserScroll = func(e ConsumedScroll) { es = append(es, e) }
		Scroll(c).Size(250, 200).TrackScroll(&s).Children(func() { Box(c).Size(200, 1200) })
	}, 300, 250)
	tt.Wheel(80, 80, 0, 200)
	tt.Advance(50 * time.Millisecond)
	tt.Advance(50 * time.Millisecond)
	tt.Advance(100 * time.Millisecond)
	if s.Y != 200 {
		t.Fatalf("wheel final %g", s.Y)
	}
	for _, e := range es {
		if e.Sequence != es[0].Sequence {
			t.Fatalf("sequence %+v", es)
		}
	}
	t.Logf("wheel events %+v", es)
}
func TestReviewMomentumPagesOnce(t *testing.T) {
	var s ScrollState
	height := float32(1200)
	var last uint64
	pages := 0
	tt := coreNewTester(func(c *context) {
		s.UserScroll = func(e ConsumedScroll) {
			if e.ToY < e.FromY && e.Y <= 0 && e.Sequence != last {
				last = e.Sequence
				pages++
				height += 100
				s.Y = 100
			}
		}
		coreScroll(c).Size(250, 200).TrackScroll(&s).Children(func() { coreBox(c).Size(200, height) })
	}, 300, 250)
	tt.Scroll(80, 80, 0, -2000)
	tt.send(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 80, Y: 80, DY: -120, Precise: true, Momentum: true})
	tt.send(platform.SurfaceEvent{Kind: platform.PointerScroll, X: 80, Y: 80, DY: -120, Precise: true, Momentum: true})
	if pages != 1 {
		t.Fatalf("single finger action plus two Momentum=true packets issued %d pages", pages)
	}
}
func TestReviewExactAnchorHideVariableHeightClamp(t *testing.T) {
	var s ScrollState
	var h Handle
	before := float32(150)
	hidden := false
	tt := NewTester(func(c *Context) {
		Scroll(c).Size(250, 200).TrackScroll(&s).Children(func() {
			Column(c).Children(func() {
				Box(c).Height(before)
				Text(c, "identical").Key("original").Bind(&h).Hidden(hidden)
				Text(c, "identical").Key("other")
				Box(c).Height(900)
			})
		})
	}, 300, 250)
	a := &ScrollReadAnchor{Target: h, Offset: 25}
	s.ReadAnchor = a
	tt.Frame()
	if !a.Found || s.Y != 125 {
		t.Fatalf("initial %+v Y=%g", a, s.Y)
	}
	before = 300
	tt.Frame()
	if !a.Found || s.Y != 275 {
		t.Fatal("variable-height lost exact offset")
	}
	hidden = true
	tt.Frame()
	if a.Found {
		t.Fatal("hidden original matched duplicate")
	}
	hidden = false
	tt.Frame()
	if !a.Found || s.Y != 275 {
		t.Fatal("visible identity did not recover")
	}
	a.Offset = 1000
	tt.Frame()
	if s.Y != 0 {
		t.Fatal("negative offset not clamped")
	}
}
