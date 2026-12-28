package tabscore

import (
	"strconv"
	"testing"
	"time"
)

func TestArmedHoverTracksNetMotion(t *testing.T) {
	var p PluckedState
	now := time.Unix(1, 0)
	move := func(x float32) bool { return p.OnPointerMove(x, 5, now, testPluckedTimings.VelWindow) }
	move(10)
	p.BeginFrame(now, 0, false, false, testPluckedTimings)
	p.EndFrame(0, true, true)
	for _, x := range []float32{10.2, 9.8, 10, 10.2} {
		if move(x) {
			t.Errorf("jitter at %v woke hover", x)
		}
	}
	if !move(10.4) || move(10.6) {
		t.Fatal("slow movement must wake hover once")
	}
	if !p.BeginFrame(now, 0, false, false, testPluckedTimings).PointerMoved {
		t.Fatal("missing move in frame")
	}
}

func TestPluckedReleaseWithoutSelection(t *testing.T) {
	var p PluckedState
	now := time.Unix(1, 0)
	fc := p.BeginFrame(now, 0, false, false, testPluckedTimings)
	st := p.PrepareItem("a", false)
	p.UpdateItem(st, false, false, true, false, false, false, Rect{}, Rect{}, false, 12, &fc)
	fc = p.BeginFrame(now.Add(time.Second), 0, false, false, testPluckedTimings)
	if !st.VisibleAt(fc.Now, false, false) {
		t.Fatal("press did not reveal string")
	}
	p.UpdateItem(st, false, false, false, false, false, false, Rect{}, Rect{}, false, 12, &fc)
	if st.VisibleAt(fc.Now.Add(time.Second), false, false) {
		t.Fatal("unselected string stayed visible after release")
	}
}

func TestPluckedFocusRecovery(t *testing.T) {
	for _, drag := range []bool{true, false} {
		var p PluckedState
		st := p.PrepareItem("a", false)
		if drag {
			p.StepDraggingItem(st, true, false, true)
		} else {
			p.BeginDisabledFrame()
		}
		for i := range 2 {
			fc := p.BeginFrame(time.Unix(1, 0), 0, false, false, testPluckedTimings)
			p.UpdateItem(st, false, false, false, true, false, false, Rect{}, Rect{}, false, 12, &fc)
			if !st.VisibleAt(fc.Now, false, false) || !st.ringStart.IsZero() {
				t.Errorf("drag=%t frame=%d expected steady focus underline", drag, i)
			}
		}
	}
}

func pruneAfterSpike(peak int) *PluckedState {
	var p PluckedState
	for i := range peak {
		p.PrepareItem(strconv.Itoa(i), false)
	}
	p.gen++
	for i := range 100 {
		p.PrepareItem(strconv.Itoa(i), false)
	}
	p.Prune(100)
	return &p
}

func TestPruneAfterSpike(t *testing.T) {
	p := pruneAfterSpike(4096)
	if p.peakStrings != 100 || len(p.strings) != 100 {
		t.Fatalf("peak %d live %d", p.peakStrings, len(p.strings))
	}
	if got := testing.AllocsPerRun(20, func() { p.Prune(100) }); got != 0 {
		t.Fatalf("steady prune allocations %v", got)
	}
}

func BenchmarkPruneAfterSpike(b *testing.B) {
	p := pruneAfterSpike(50000)
	b.ReportAllocs()
	for b.Loop() {
		p.Prune(100)
	}
}

func TestPluckedSampleEdges(t *testing.T) {
	for _, tc := range []struct {
		name                                 string
		hover, press, focus, on, armed, want bool
	}{
		{"idle", false, false, false, false, false, false},
		{"hover", true, false, false, false, false, true},
		{"armed", true, false, false, false, true, true},
		{"press", false, true, false, false, false, true},
		{"focus", false, false, true, false, false, true},
		{"select", false, false, false, true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p PluckedState
			now := time.Unix(1, 0)
			p.OnPointerMove(12, 12, now, testPluckedTimings.VelWindow)
			fc := p.BeginFrame(now, 0, false, false, testPluckedTimings)
			st := p.PrepareItem("a", false)
			st.armedHover, st.wasHovered = tc.armed, tc.armed
			sample := p.NeedsInputSample(st, tc.hover, tc.press, tc.focus, tc.on, &fc)
			box := Rect{W: 120, H: 36}
			p.UpdateItem(st, false, tc.hover, tc.press, tc.focus, false, tc.on, box, box, sample, 12, &fc)
			if sample != tc.want || st.ringStart.Equal(now) != tc.want {
				t.Fatalf("sample=%t ring=%v want trigger=%t", sample, st.ringStart, tc.want)
			}
		})
	}
}

func TestPluckedDragRecoveryArmsHoverForSubsequentMove(t *testing.T) {
	box := Rect{X: 0, Y: 0, W: 140, H: 36}

	t.Run("normal motion arms hover without immediate pluck", func(t *testing.T) {
		var p PluckedState
		t0 := time.Unix(10, 0)
		st := p.PrepareItem("b", false)
		p.StepDraggingItem(st, true, false, false)

		fc1 := p.BeginFrame(t0, 0, false, false, testPluckedTimings)
		armed := p.UpdateItem(st, false, true, false, false, false, false, box, box, true, 12, &fc1)
		p.EndFrame(1, armed, true)
		if !armed {
			t.Fatal("expected unselected hovered tab after drag recovery to arm hover")
		}
		if st.VisibleAt(t0, false, false) || !st.ringStart.IsZero() {
			t.Fatal("recovery frame should not immediately reveal or pluck")
		}

		// Subsequent real pointer movement inside the tab wakes and triggers hover feedback.
		t1 := t0.Add(20 * time.Millisecond)
		woke1 := p.OnPointerMove(40, 18, t1, testPluckedTimings.VelWindow)
		woke2 := p.OnPointerMove(46, 18, t1.Add(5*time.Millisecond), testPluckedTimings.VelWindow)
		if !woke1 && !woke2 {
			t.Fatal("subsequent pointer movement inside tab after drag recovery did not wake armed hover")
		}
		fc2 := p.BeginFrame(t1.Add(10*time.Millisecond), 0, false, false, testPluckedTimings)
		if !fc2.PointerMoved {
			t.Fatal("expected PointerMoved after waking armed hover")
		}
		p.UpdateItem(st, false, true, false, false, false, false, box, box, true, 12, &fc2)
		if !st.VisibleAt(t1.Add(30*time.Millisecond), false, false) || st.ringStart.IsZero() {
			t.Fatalf("subsequent move inside tab did not restore hover pluck: ring=%v", st.ringStart)
		}
	})

	t.Run("reduced motion shows static hover without animation", func(t *testing.T) {
		var p PluckedState
		t0 := time.Unix(10, 0)
		st := p.PrepareItem("b", false)
		p.StepDraggingItem(st, true, false, false)

		fc := p.BeginFrame(t0, 0, false, true, testPluckedTimings)
		armed := p.UpdateItem(st, false, true, false, false, false, false, box, box, true, 12, &fc)
		if armed {
			t.Fatal("reduced motion should not arm hover animation")
		}
		if !st.VisibleAt(t0, false, true) {
			t.Fatal("reduced motion drag recovery did not restore static hover indicator")
		}
		stroke := EvalPluckedStroke(box, 12, false, false, st, t0, false, true)
		if !stroke.Draw || stroke.NeedFrame {
			t.Fatalf("reduced motion recovery stroke = %+v, want static draw without frames", stroke)
		}
	})
}
