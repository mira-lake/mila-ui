package ui

import (
	"testing"
	"time"
)

func TestCandidateConsumedRoutes(t *testing.T) {
	var s ScrollState
	var events []ConsumedScroll
	tt := NewTester(func(c *Context) {
		s.UserScroll = func(e ConsumedScroll) { events = append(events, e) }
		Scroll(c).TrackScroll(&s).Size(250, 200).KeepScrollbars(true).Children(func() { Box(c).Size(200, 1800) })
	}, 300, 250)
	tt.Wheel(80, 80, 0, 180)
	tt.Advance(300 * time.Millisecond)
	if len(events) < 2 || events[0].Source != "wheel" || s.Y <= 0 {
		t.Fatalf("wheel %+v y%g", events, s.Y)
	}
	events = nil
	s.ScrollTo(0, 500, Smooth)
	tt.Frame()
	tt.Advance(time.Second)
	if len(events) > 0 {
		t.Fatal("ScrollTo misclassified")
	}
	tt.Move(80, 80)
	tt.Key(0, KeyPageUp)
	if len(events) != 1 || events[0].Source != "keyboard" {
		t.Fatal("keyboard missing")
	}
	events = nil
	var st *state
	for _, v := range tt.rt.states {
		if v.track == &s {
			st = v
		}
	}
	if st == nil {
		t.Fatal("state missing")
	}
	g := scrollBars(Rect{st.x, st.y, st.w, st.h}, st.barInset, float32(st.contentW), float32(st.contentH), float32(st.scrollX), float32(st.scrollY), st.flags, st.barWidth, st.rtl)
	x, y := g.v.X+g.v.W/2, g.v.Y+g.v.H/2
	tt.Press(x, y)
	tt.Move(x, y+30)
	tt.Release(x, y+30)
	if len(events) == 0 || events[0].Source != "scrollbar" {
		t.Fatalf("scrollbar missing: g%+v events%+v", g, events)
	}
	events = nil
	s.Y = 0
	tt.Frame()
	tt.Scroll(80, 80, 0, -50)
	if len(events) != 1 || events[0].Source != "wheel-boundary" {
		t.Fatal("boundary retry missing")
	}
}
func TestCandidateAnchorIdentity(t *testing.T) {
	var s ScrollState
	var row Handle
	before := float32(100)
	removed := false
	tt := NewTester(func(c *Context) {
		Scroll(c).TrackScroll(&s).Size(250, 200).Children(func() {
			Column(c).Children(func() {
				Box(c).Height(before)
				if !removed {
					c.Key("exact")
					Text(c, "same text").Bind(&row)
				}
				Text(c, "same text")
				Box(c).Height(600)
			})
		})
	}, 300, 250)
	s.ReadAnchor = &ScrollReadAnchor{Target: row, Offset: 30}
	tt.Frame()
	if !s.ReadAnchor.Found {
		t.Fatal("missing anchor")
	}
	old := s.Y
	before += 85
	tt.Frame()
	if s.Y != old+85 {
		t.Fatalf("prepend %g -> %g", old, s.Y)
	}
	tt.SetSize(180, 250)
	tt.Frame()
	if !s.ReadAnchor.Found {
		t.Fatal("resize lost anchor")
	}
	removed = true
	tt.Frame()
	if s.ReadAnchor.Found {
		t.Fatal("matched duplicate text")
	}
}
