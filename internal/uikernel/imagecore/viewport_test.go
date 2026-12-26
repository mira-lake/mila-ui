package imagecore

import (
	"math"
	"testing"
)

func TestInputBeforeUpgradeLayout(t *testing.T) {
	type viewport struct {
		scale, x, y float32
		immediate   bool
	}
	for _, action := range []string{"wheel", "double click", "pan", "shrink pan", "shrink zoom", "no overflow", "footer wheel"} {
		t.Run(action, func(t *testing.T) {
			run := func(layoutFirst bool) viewport {
				var s State
				req := s.Open(Origin{})
				old := StageInput{WindowW: 800, WindowH: 600, ImageW: 40, ImageH: 25, HasImage: true}
				next := old
				next.ImageW, next.ImageH = 1600, 1000
				if action == "footer wheel" {
					old = next
					old.ImageH = 1200
					next = old
					next.HasTitle = true
				}
				shrink := action == "shrink pan" || action == "shrink zoom" || action == "no overflow"
				if shrink {
					old = next
					next.ImageH = 600
					if action == "no overflow" {
						old.ImageW = 400
						next.ImageW, next.ImageH = 400, 250
					}
					s.ActualSize()
				}
				l := s.ResolveStage(old)
				if shrink {
					s.PanBy(0, 240, old.ImageW, old.ImageH, l, false)
				}
				if !s.ApplyUpgrade(req, req.Origin, old.ImageW, old.ImageH, next.ImageW, next.ImageH) {
					t.Fatal("upgrade rejected")
				}
				if action == "footer wheel" {
					s.UpdateFooter(next)
					s.ZoomIn()
				} else if !shrink {
					s.ActualSize()
				}
				if layoutFirst {
					l = s.ResolveStage(next)
				}
				switch action {
				case "wheel", "footer wheel":
					s.ApplyScroll(500, 360, 0, -120, false, false, next.ImageW, next.ImageH, l)
				case "double click":
					s.TogglePointZoom(400, 320, next.ImageW, next.ImageH, l)
				case "shrink zoom":
					s.ZoomAround(400, 360, 1.2, true, next.ImageW, next.ImageH, l)
				default:
					s.PanBy(10, -20, next.ImageW, next.ImageH, l, true)
				}
				x, y := s.Pan()
				l = s.ResolveStage(next)
				if xx, yy := s.Pan(); xx != x || yy != y {
					t.Errorf("pan changed on layout: (%g,%g) -> (%g,%g)", x, y, xx, yy)
				}
				return viewport{l.Scale, x, y, s.Immediate()}
			}
			if got, want := run(false), run(true); got != want {
				t.Fatalf("without layout %+v, with layout %+v", got, want)
			}
		})
	}
}

func TestActualSizeSurvivesQueuedPairs(t *testing.T) {
	var s State
	s.Open(Origin{})
	s.ActualSize()
	for range 32 {
		s.ZoomIn()
		s.ZoomOut()
	}
	l := s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 1504, ImageH: 1000, HasImage: true})
	if l.Scale != 1 {
		t.Fatalf("scale after 32 pairs = %g, want 1", l.Scale)
	}
}

func TestFittedImageRounding(t *testing.T) {
	var s State
	s.Open(Origin{})
	l := s.ResolveStage(StageInput{WindowW: 1012, WindowH: 800, ImageW: 1920, ImageH: 1080, HasImage: true})
	if l.CanPan || l.ImageOverflows(l.FitW, l.FitH) || l.ImageOverflows(l.FitW, l.FitW*(l.ImageH/l.ImageW)) || !l.ImageOverflows(l.FitW+1, l.FitH) {
		t.Fatalf("inconsistent overflow at fit: %+v", l)
	}
}

func TestBackdropReleaseCoordinates(t *testing.T) {
	var s State
	s.Open(Origin{})
	for _, v := range []float32{1, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		s.PointerDown(1, 1, 1, false)
		if !s.PointerUp(v, 1, false) || s.DragActive() || s.BackdropTap() != (v == 1) {
			t.Errorf("release at %v: drag=%v tap=%v", v, s.DragActive(), s.BackdropTap())
		}
	}
}

func TestLargeImagePointZoom(t *testing.T) {
	var s State
	s.Open(Origin{})
	l := s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 8000, ImageH: 5000, HasImage: true})
	s.ZoomAround(400, 320, 1.1, true, 8000, 5000, l)
	if s.IsFitted() || !s.TogglePointZoom(400, 320, 8000, 5000, l) || !s.IsFitted() {
		t.Fatalf("double click failed to restore fit, scale=%g", s.EffectiveScale())
	}
}

func TestScrollAtBounds(t *testing.T) {
	var s State
	s.Open(Origin{})
	l := s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 400, ImageH: 250, HasImage: true})
	for range 100 {
		if consumed, changed := s.ApplyScroll(400, 320, 0, 1, false, true, 400, 250, l); !consumed || changed || s.Immediate() {
			t.Fatalf("pan at fit: consumed=%v changed=%v immediate=%v", consumed, changed, s.Immediate())
		}
	}
	s.ZoomAround(400, 320, 8, false, 400, 250, l)
	if consumed, changed := s.ApplyScroll(400, 320, 0, -1, false, false, 400, 250, l); !consumed || changed || s.Immediate() {
		t.Fatalf("wheel at limit: consumed=%v changed=%v immediate=%v", consumed, changed, s.Immediate())
	}
}

func BenchmarkViewportInput(b *testing.B) {
	var s State
	s.Open(Origin{})
	in := StageInput{WindowW: 800, WindowH: 600, ImageW: 1600, ImageH: 1000, HasImage: true}
	s.ActualSize()
	for b.Loop() {
		l := s.ResolveStage(in)
		s.PanBy(1, -1, 1600, 1000, l, true)
		s.PanBy(-1, 1, 1600, 1000, l, true)
	}
}

func TestInputAfterReturningToLayoutScale(t *testing.T) {
	type viewport struct {
		scale, x, y float32
		immediate   bool
	}
	for _, action := range []string{"pan", "scroll", "zoom", "double click"} {
		t.Run(action, func(t *testing.T) {
			run := func(layoutFirst bool) viewport {
				var s State
				s.Open(Origin{})
				in := StageInput{WindowW: 800, WindowH: 600, ImageW: 1600, ImageH: 1000, HasImage: true}
				if action == "double click" {
					in.ImageW, in.ImageH = 700, 400
				}
				s.ActualSize()
				l := s.ResolveStage(in)
				s.ZoomIn()
				s.PanBy(824, 0, in.ImageW, in.ImageH, l, true)
				if action == "scroll" {
					s.ActualSize()
				} else {
					s.ZoomOut()
				}
				if layoutFirst {
					l = s.ResolveStage(in)
				}
				switch action {
				case "pan":
					s.PanBy(-20, 0, in.ImageW, in.ImageH, l, true)
				case "scroll":
					s.ApplyScroll(400, 320, 20, 0, false, true, in.ImageW, in.ImageH, l)
				case "zoom":
					s.ZoomAround(400, 320, 1.5, true, in.ImageW, in.ImageH, l)
				case "double click":
					s.TogglePointZoom(400, 320, in.ImageW, in.ImageH, l)
				}
				x, y := s.Pan()
				return viewport{s.EffectiveScale(), x, y, s.Immediate()}
			}
			if got, want := run(false), run(true); got != want {
				t.Fatalf("without layout %+v, with layout %+v", got, want)
			}
		})
	}
}

func TestAdoptVisibleViewportSupersedesQueuedZoom(t *testing.T) {
	for _, zoom := range []bool{false, true} {
		var s State
		s.Open(Origin{})
		in := StageInput{WindowW: 800, WindowH: 600, ImageW: 1600, ImageH: 1000, HasImage: true}
		l := s.ResolveStage(in)
		in.HasTitle = true
		s.UpdateFooter(in)
		s.ActualSize()
		s.ZoomIn()
		if !s.AdoptVisibleViewport(0.75, 20, 0, in.ImageW, in.ImageH, l) {
			t.Fatal("adoption failed")
		}
		wantScale, wantX := float32(0.75), float32(20)
		if zoom {
			s.ZoomAround(400, 302, 2, true, in.ImageW, in.ImageH, l)
			wantScale, wantX = 1.5, 40
		}
		l = s.ResolveStage(in)
		if x, y := s.Pan(); l.Scale != wantScale || x != wantX || y != 0 || !s.Immediate() {
			t.Errorf("zoom=%v scale=%g pan=(%g,%g) immediate=%v", zoom, l.Scale, x, y, s.Immediate())
		}
	}
}

func TestUpdateFooterRejectsUnavailableImageStatus(t *testing.T) {
	var s State
	s.UpdateFooter(StageInput{HasTitle: true})
	if s.footerH != 0 {
		t.Error("footer changed while closed")
	}
	s.Open(Origin{})
	for _, in := range []StageInput{
		{HasImage: true, Loading: true},
		{HasImage: true, ImageW: 400, ImageH: float32(math.NaN()), HasError: true},
	} {
		s.UpdateFooter(in)
		height := s.footerH
		l := s.ResolveStage(in)
		if height != 0 || l.HasFooter {
			t.Errorf("unavailable image: updated height=%g, layout footer=%v", height, l.HasFooter)
		}
	}
}
