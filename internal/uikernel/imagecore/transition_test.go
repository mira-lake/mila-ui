package imagecore

import (
	"math"
	"testing"
	"time"
)

func TestBackdropPressAcrossViewportChanges(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*State, StageInput)
	}{
		{"upgrade", func(s *State, in StageInput) { s.ApplyUpgrade(s.Request(), Origin{}, 400, 100, 1600, 400) }},
		{"footer", func(s *State, in StageInput) { in.HasCaption = true; s.UpdateFooter(in) }},
		{"resize", func(s *State, in StageInput) { in.WindowW++; s.ResolveStage(in) }},
		{"toolbar", func(s *State, in StageInput) { in.ToolbarClearance = 100; s.ResolveStage(in) }},
		{"adopt", func(s *State, in StageInput) { s.AdoptVisibleViewport(2, 0, 0, 400, 100, s.ResolveStage(in)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s State
			s.Open(Origin{})
			in := StageInput{WindowW: 800, WindowH: 600, HasImage: true, ImageW: 400, ImageH: 100}
			s.ResolveStage(in)
			s.PointerDown(5, 300, 1, false)
			tc.change(&s, in)
			if !s.PointerUp(5, 300, false) || s.BackdropTap() {
				t.Fatal("viewport change left the backdrop press eligible")
			}
		})
	}
}

func TestQueuedZoomCancelsBackdropBeforeReplay(t *testing.T) {
	for _, cmd := range []Command{CommandZoomIn, CommandZoomOut, CommandActualSize} {
		var s State
		req := s.Open(Origin{})
		in := StageInput{WindowW: 800, WindowH: 600, HasImage: true, ImageW: 400, ImageH: 100}
		s.ResolveStage(in)
		s.PointerDown(5, 300, 1, false)
		s.ApplyUpgrade(req, Origin{}, 400, 100, 1600, 400)
		s.ApplyCommand(cmd)
		s.PointerUp(5, 300, false)
		if s.BackdropTap() {
			t.Errorf("command %d dismissed before replay", cmd)
		}
		// A fresh press after the upgrade must also be canceled on enqueue.
		s.PointerDown(5, 300, 1, false)
		s.ApplyCommand(cmd)
		s.PointerUp(5, 300, false)
		if s.BackdropTap() {
			t.Errorf("command %d did not cancel fresh press", cmd)
		}
	}
}

func TestEnterFlightStartsAtTriggerAfterQueuedActualSize(t *testing.T) {
	var s State
	s.Open(Origin{})
	s.ActualSize()
	l := s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, HasImage: true, ImageW: 1600, ImageH: 1000})
	trigger := Rect{40, 50, 188, 117.5}
	for _, pan := range []float32{0, 48} {
		f := l.FlightMotion(l.TargetW, l.TargetH, pan, -pan, trigger)
		got := l.ScreenImageRect(l.TargetW, l.TargetH, pan, -pan, f.EnterX, f.EnterY, f.EnterScale, 1)
		if !almostEqual32(got.X, trigger.X, 1e-4) || !almostEqual32(got.Y, trigger.Y, 1e-4) || got.W != trigger.W || got.H != trigger.H {
			t.Errorf("pan=%v: start=%+v want %+v", pan, got, trigger)
		}
	}
}

func TestThumbnailWaitsForReplacementPaint(t *testing.T) {
	var s State
	s.Open(Origin{Item: "first"})
	s.AdvancePaint(time.Time{}, false, false, time.Second)
	req := s.Open(Origin{Item: "second"})
	if s.IsThumbnailLifted(true, true, req.Origin) {
		t.Error("replacement lifted before paint")
	}
	step := s.AdvancePaint(time.Time{}, false, false, time.Second)
	if !step.NeedInvalidate || !s.IsThumbnailLifted(true, true, req.Origin) {
		t.Errorf("missing lift notification: %+v", step)
	}
	if s.AdvancePaint(time.Time{}, false, false, time.Second).NeedInvalidate {
		t.Error("repeated invalidation")
	}
}

func TestStageIntersectsSmallWindow(t *testing.T) {
	for _, in := range []StageInput{{WindowW: 800, WindowH: 60}, {WindowW: 800, WindowH: 120, ToolbarClearance: 130}, {WindowW: 10, WindowH: 600}} {
		var s State
		r := s.ResolveStage(in).stage
		if !r.valid() || r.X < 0 || r.Y < 0 || r.X+r.W > in.WindowW || r.Y+r.H > in.WindowH {
			t.Errorf("stage %+v outside %+v", r, in)
		}
	}
}

func TestInvalidScrollDoesNotChangeGestureIntent(t *testing.T) {
	var s State
	s.Open(Origin{})
	l := s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, HasImage: true, ImageW: 1600, ImageH: 1000})
	for _, v := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		if !s.ObserveScrollGesture(true, true, false, ScrollMoved, 0, v) {
			t.Error("invalid movement allowed animation adoption")
		}
		if s.ObserveScrollGesture(false, true, false, ScrollMoved, 1, 1) {
			t.Error("pan suppressed after invalid movement")
		}
		if _, changed := s.ApplyScroll(1, 1, v, -10, true, true, l.ImageW, l.ImageH, l); changed {
			t.Error("zoomed on invalid delta")
		}
		s.ObserveScrollGesture(true, true, false, ScrollBegan, 0, 0)
		s.ObserveScrollGesture(false, true, false, ScrollEnded, v, v)
		if s.ObserveScrollGesture(false, true, false, ScrollMoved, 1, 1) {
			t.Error("invalid end did not release intent")
		}
	}
}

func TestExtremeFiniteZoomAndImageSpans(t *testing.T) {
	var s State
	s.Open(Origin{})
	in := StageInput{WindowW: 800, WindowH: 600, HasImage: true, ImageW: 1600, ImageH: 1000}
	l := s.ResolveStage(in)
	s.ZoomAround(400, 320, 2, false, in.ImageW, in.ImageH, l)
	if !s.ZoomAround(400, 320, math.MaxFloat32, true, in.ImageW, in.ImageH, l) || s.EffectiveScale() != maxManualScale {
		t.Errorf("relative zoom reached %g", s.EffectiveScale())
	}
	s.Open(Origin{})
	in.ImageW, in.ImageH = math.MaxFloat32, math.SmallestNonzeroFloat32
	s.ActualSize()
	s.ZoomIn()
	l = s.ResolveStage(in)
	if !ValidImageSize(l.TargetW, l.TargetH) || !ValidImageSize(l.FitW, l.FitH) || !s.PanBy(20, 0, in.ImageW, in.ImageH, l, true) {
		t.Errorf("unusable layout %+v", l)
	}
	if !l.PaintedImageRect(l.TargetW, l.TargetH, 0, 0, 2).valid() {
		t.Error("invalid painted image")
	}
}

func TestRasterCacheRespectsPixelLimit(t *testing.T) {
	w, h := SVGRasterSize(3000, 3000, 1, 5000, 5000, true)
	if w > MaxSVGRasterPixels || h > MaxSVGRasterPixels {
		t.Errorf("oversized raster %dx%d", w, h)
	}
}

func TestScalePercentReuseWithinRoundedValue(t *testing.T) {
	var s State
	i := 0
	if n := testing.AllocsPerRun(100, func() {
		i++
		if s.ScalePercent(true, 0.751+float32(i%2)*0.001) != "75%" {
			t.Fatal("wrong percentage")
		}
	}); n != 0 {
		t.Errorf("allocations per update: %g", n)
	}
}

func BenchmarkScalePercentVarying(b *testing.B) {
	var s State
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s.ScalePercent(true, 0.751+float32(i%2)*0.001)
	}
}
